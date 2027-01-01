import io, json, gzip, hashlib, tarfile
from pathlib import Path
import ui2base as ref
from ui2base import check
from fork import VERSION, REPO, UPSTREAM, version_fields

work = Path("work")
sources = json.loads((work/'sources.json').read_text())
machines = {'aarch64':(2,1,183),'armv7':(1,1,40),'mipsel':(1,1,8),'mips':(1,2,8),'riscv64':(2,1,243),'x86_64':(2,1,62)}
def sha(data):
    return hashlib.sha256(data).hexdigest()

def extract(data,arch):
    with tarfile.open(fileobj=io.BytesIO(data),mode='r:') as tf:
        check(tf.extractfile('usr/share/bloom/arch').read().strip().decode()==arch,arch)
        f=tf.getmember('usr/bin/bloom')
        check(f.isfile() and f.mode & 0o111,'mode')
        elf=tf.extractfile(f).read()
        cl,endian,machine=machines[arch]
        check(elf[:6]==b'\x7fELF'+bytes((cl,endian)) and int.from_bytes(elf[18:20],'little' if endian==1 else 'big')==machine,'ELF '+arch)
        return f.offset_data,elf

template=(work/'ui2/bloom').read_bytes()
blobs={}
for name in ['app.js','index.html','i18n/en.json']:
    p,s,raw=ref.original[name]
    old=ref.before[p:p+s]
    new=template[p:p+s]
    check(old!=new and gzip.decompress(new)==(work/'ui2/ui'/name).read_bytes(),name)
    blobs[name]=(old,new)
(work/'before/ui').mkdir(parents=True,exist_ok=True)
(work/'before/ui/app.js').write_bytes(ref.original['app.js'][2])

def services(archive):
    # Keep replacements inside their original blocks. The two platforms
    # install different helpers and share only the uninstaller.
    ndm = "usr/share/bloom/entware/wan.sh"
    wan = Path("entware/wan.sh").read_bytes()
    check(wan.startswith(b"#!/bin/sh\n") and b"\r" not in wan, ndm)
    helpers = {name: Path("openwrt", name).read_bytes()
               for name in ("ip", "nft", "boot-guard", "bootstrap", "uplink", "killall")}
    for name, body in helpers.items():
        check(body.startswith(b"#!/bin/sh\n") and b"\r" not in body, "OpenWrt " + name)
    with tarfile.open(fileobj=io.BytesIO(archive), mode="r:") as tf:
        init = tf.getmember("etc/init.d/bloom")
        script = tf.extractfile(init).read()
        before = b"\tprocd_open_instance\n"
        check(script.count(before) == 1, "unexpected procd setup")
        script = script.replace(before, b'\t"$BIN/uplink" start\n\t"$BIN/bootstrap" start || :\n' + before +
                                b'\tprocd_set_param env PATH="$BIN:/usr/sbin:/usr/bin:/sbin:/bin"\n')
        # rc.common's disable and Bloom's uninstall both remove S??bloom.
        # Recreate the early link on every enable, including a manual re-enable.
        start = b"start_service() {"
        park = b'\t"$PROG" park'
        check(script.count(start) == script.count(park) == 1, "unexpected init script")
        script = script.replace(start, b'BIN=/usr/share/bloom/route-bin\n'
                                b'if [ "$action" = enable ]; then\n'
                                b'\tln -sf "$BIN/boot-guard" "$IPKG_INSTROOT/etc/rc.d/S18bloom" || exit 1\n'
                                b'fi\n\n' + start)
        script = script.replace(park, b'\t"$BIN/bootstrap" stop\n\tPATH="$BIN:$PATH" "$PROG" park')
        hook = tf.getmember("etc/hotplug.d/iface/90-bloom")
        original = tf.extractfile(hook).read()
        reload = b'/etc/init.d/bloom reload'
        check(sha(original) == 'f0718659fa847212f2cdf1757727a15b21d75e8c16db31b2b2a30d2f47d4c172'
              and original.count(reload) == 1, "unexpected hotplug hook")
        # A transient route or socket change can abort guarded recovery.
        # Do not acknowledge that event or trust a cached fingerprint until
        # the worker has recorded the current address. Keep the three passes.
        cached = b'[ "$new" = "$(cat "$fp" 2>/dev/null)" ]'
        dispatch = cached + b' && break\n\t\t' + reload + b' >/dev/null 2>&1 || break'
        check(original.count(dispatch) == 1, "unexpected hotplug dispatch")
        event = original.replace(dispatch, b'up=/usr/share/bloom/route-bin/uplink\n\t\t' +
                                 cached + b' && "$up" synced && break\n'
                                 b'\t\t"$up" change || break\n'
                                 b'\t\t"$up" synced || continue')
        # A recovery can take longer than the stock 15-second lock timeout.
        since = b'since=$(cat "$lock/ts"'
        check(event.count(since) == 1, "unexpected hotplug lock")
        event = event.replace(since, b'pid=$(cat /var/run/bloom-wan4.pid 2>/dev/null)\n'
                              b'\t\t[ -n "$pid" ] && tr "\\000" " " <"/proc/$pid/cmdline" 2>/dev/null | '
                              b'grep -qF /route-bin/uplink && exit 0\n\t\t' + since)
        # A WAN change while disconnected should only refresh the baseline.
        idle = b'/etc/bloom/selection.json && exit 0'
        check(event.count(idle) == 1, "unexpected VPN-off check")
        event = event.replace(idle, b'/etc/bloom/selection.json && '
                              b'{ /usr/share/bloom/route-bin/uplink start; exit 0; }')
        entware = tf.getmember("usr/share/bloom/entware/S99bloom")
        service = tf.extractfile(entware).read()
        start = b'\trm -f "$STOPPING"\n'
        check(service.count(start) == 1, "unexpected S99bloom start")
        service = service.replace(start, start + b'\twan=/opt/etc/ndm/wan.d/90-bloom.sh\n'
                                  b'\t[ ! -x "$wan" ] || "$wan" init\n')
        uninstall = tf.getmember("usr/share/bloom/uninstall.sh")
        removal = tf.extractfile(uninstall).read()
        netfilter = b'/opt/etc/ndm/netfilter.d/90-bloom.sh'
        check(removal.count(netfilter) == 1 and ndm not in tf.getnames(), "unexpected NDM files")
        removal = removal.replace(netfilter, netfilter + b' /opt/etc/ndm/wan.d/90-bloom.sh'
                                  b' /opt/etc/ndm/ifipchanged.d/90-bloom.sh')
        changes = sorted([(hook, event), (init, script), (entware, service), (uninstall, removal)],
                         key=lambda item: item[0].offset)
        end = tf.offset
        check(not any(archive[end:]), "unexpected tar trailer")
        names = tf.getnames()
        check(not any(n.startswith("usr/share/bloom/route-bin") for n in names), "unexpected helper")
    packaged = io.BytesIO(archive)
    for member, body in changes:
        blocks = (member.size + 511) // 512
        check(member.offset_data == member.offset + 512 and
              blocks == (len(body) + 511) // 512, member.name + " block size")
        member.size = len(body)
        packaged.seek(member.offset)
        packaged.write(member.tobuf(tarfile.USTAR_FORMAT))
        packaged.write(body.ljust(blocks * 512, b"\0"))
    packaged.seek(0)
    directory = "usr/share/bloom/route-bin"
    with tarfile.open(fileobj=packaged, mode="a:", format=tarfile.USTAR_FORMAT) as tf:
        entries = [(directory, tarfile.DIRTYPE, b"")]
        entries.extend((directory + "/" + key, tarfile.REGTYPE, data) for key, data in helpers.items())
        entries.append((ndm, tarfile.REGTYPE, wan))
        for name, kind, body in entries:
            entry = tarfile.TarInfo(name)
            entry.type, entry.mode, entry.mtime, entry.size = kind, 0o755, init.mtime, len(body)
            tf.addfile(entry, io.BytesIO(body))
    packed = packaged.getvalue()
    with tarfile.open(fileobj=io.BytesIO(packed), mode="r:") as tf:
        check(tf.getnames() == names + [name for name, _, _ in entries], "package entries")
        cursor = 0
        for member, body in changes:
            check(tf.extractfile(member.name).read() == body, member.name)
            check(packed[cursor:member.offset] == archive[cursor:member.offset], "unexpected tar change")
            cursor = member.offset_data + (member.size + 511) // 512 * 512
        check(packed[cursor:end] == archive[cursor:end], "unexpected change outside service scripts")
        check(tf.extractfile(ndm).read() == wan, ndm)
        for key, data in helpers.items():
            check(tf.extractfile(directory + "/" + key).read() == data, key)
    return packed

def build(arch):
    src=(work/f'bloom-{arch}.tar.gz').read_bytes()
    check(sha(src)==sources[arch]['sha256'],'source '+arch)
    tar=gzip.decompress(src)
    base,elf=extract(tar,arch)
    output=bytearray(tar)
    slots={}
    for name,(old,new) in blobs.items():
        check(elf.count(old)==1,name)
        i=elf.index(old)
        slots[name]=i
        output[base+i:base+i+len(old)]=new
    fields=list(version_fields(arch,elf))
    for i,old,new in fields:
        check(len(new)==len(old) and output[base+i:base+i+len(old)]==old,
              f'{arch}: unexpected version bytes at {i:#x}')
        output[base+i:base+i+len(old)]=new
    target=ref.out/f'bloom-{arch}-0.1.1-ui2.tar.gz'
    restored=bytearray(output)
    b,after=extract(restored,arch)
    for name,i in slots.items():
        old,new=blobs[name]
        check(after[i:i+len(old)]==new,name)
        restored[b+i:b+i+len(old)]=old
    check(after.count(REPO)==1 and UPSTREAM not in after,'updater repository')
    for i,old,new in fields:
        check(after[i:i+len(old)]==new,f'{arch}: version at {i:#x}')
        restored[b+i:b+i+len(old)]=old
    check(restored==tar,'changes outside UI, version or updater repository')
    packed=services(output)
    target.write_bytes(gzip.compress(packed,compresslevel=9,mtime=0))
    archive=target.read_bytes()
    check(gzip.decompress(archive)==packed,arch)
    (work/arch).mkdir(exist_ok=True)
    (work/arch/'bloom').write_bytes(after)
    print(arch,sha(archive),len(archive),flush=True)
    return dict(name=target.name,version=VERSION,sha256=sha(archive),size=len(archive),elf=sha(after),offsets=slots,original=sha(src))
check(set(sources)==set(machines),'architectures')
results={arch:build(arch) for arch in machines}
(work/'packages.json').write_text(json.dumps(results,indent=2))
(ref.out/'SHA256SUMS-ui2.txt').write_bytes(''.join(f"{r['sha256']}  {r['name']}\n" for r in results.values()).encode())

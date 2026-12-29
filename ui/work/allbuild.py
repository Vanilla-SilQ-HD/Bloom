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
    target.write_bytes(gzip.compress(output,compresslevel=9,mtime=0))
    archive=target.read_bytes()
    restored=bytearray(gzip.decompress(archive))
    check(restored==output,arch)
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
    (work/arch).mkdir(exist_ok=True)
    (work/arch/'bloom').write_bytes(after)
    print(arch,sha(archive),len(archive),flush=True)
    return dict(name=target.name,version=VERSION,sha256=sha(archive),size=len(archive),elf=sha(after),offsets=slots,original=sha(src))
check(set(sources)==set(machines),'architectures')
results={arch:build(arch) for arch in machines}
(work/'packages.json').write_text(json.dumps(results,indent=2))
(ref.out/'SHA256SUMS-ui2.txt').write_bytes(''.join(f"{r['sha256']}  {r['name']}\n" for r in results.values()).encode())

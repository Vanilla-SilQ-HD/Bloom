from ui2base import *
folder=Path('work/ui2')
data=bytearray(tar)
edited=['app.js','index.html','i18n/en.json']
for name in edited:
    pos,size,old=original[name]
    raw=(folder/'ui'/name).read_bytes()
    blob=(folder/(Path(name).name+'.gz')).read_bytes()
    # Pad the optional gzip comment, never the served payload or any adjacent data.
    gap=size-len(blob)
    check(gap>=2 and blob[3]==0,'size')
    blob=blob[:3]+b'\x10'+blob[4:10]+b'Bloom UI 2'[:gap-1].ljust(gap-1)+b'\0'+blob[10:]
    check(len(blob)==size and gzip.decompress(blob)==raw,name)
    data[base+pos:base+pos+size]=blob
target.write_bytes(gzip.compress(data,compresslevel=9,mtime=0))
actual=gzip.decompress(target.read_bytes())
with tarfile.open(target,'r:gz') as f:
    binary=f.extractfile('usr/bin/bloom').read()
result=table(binary)
check(result.keys()==original.keys(),'files')
check(sorted(k for k in result if result[k]!=original[k])==sorted(edited),"asset diff")
restored=bytearray(actual)
for name in edited:
    pos,size,content=result[name]
    check(content==(folder/'ui'/name).read_bytes(),name)
    check((pos,size)==original[name][:2],'mapping')
    restored[base+pos:base+pos+size]=tar[base+pos:base+pos+size]
check(restored==tar,'archive or executable changed outside of UI')
(folder/'bloom').write_bytes(binary)
with zipfile.ZipFile(out/'bloom-ui-0.1.1-ui2.zip','w') as archive:
    for name,(pos,size,content) in result.items():
        dest=folder/'ui'/name
        dest.parent.mkdir(parents=True,exist_ok=True)
        dest.write_bytes(content)
        archive.writestr(zipfile.ZipInfo(name),content,compress_type=zipfile.ZIP_DEFLATED)
h=hashlib.sha256(target.read_bytes()).hexdigest()
(out/'bloom-mips-0.1.1-ui2.sha256').write_text(h+'  '+target.name+'\n',encoding='ascii')
print('verified',len(result),'resources, changes limited to',edited,'SHA256',h)

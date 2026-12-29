import gzip
import json
import hashlib
from pathlib import Path
import struct
import tarfile
import io
import zlib
import zipfile

src = Path("work/bloom-mips.tar.gz")
out = Path("outputs")
out.mkdir(exist_ok=True)
target = out / "bloom-mips-0.1.1-ui2.tar.gz"
orig_sha = "64227464a54d32a0f82b6dce3bd7afbec8f21e1992c1f4f159e114ba4ad3af91"
path = 'i18n/en.json'

def check(ok, what):
    if not ok:
        raise ValueError(what)

def table(elf):
    check(elf[:6] == b'\x7fELF\x01\x02', "Expected 32-bit big-endian ELF")
    # Only for the verified release. Resolve addresses through its load segments.
    header = struct.unpack_from('>16s2H5I6H',elf)
    segs = [struct.unpack_from('>8I',elf,header[5]+i*header[9]) for i in range(header[10])]
    def offset(va, length):
        for kind, base, start, _, size, *_ in segs:
            if kind==1 and start <= va and va+length <= start+size:
                return base + va - start
        raise ValueError('Resource outside segment')
    result = {}
    for i in range(256):
        name,nlen,mime,mlen,flag,addr,size = struct.unpack_from('>7I',elf,15224200+28*i)
        p = offset(name,nlen)
        key = elf[p:p+nlen].decode()
        check(key not in result and all(x not in ('','.','..') for x in key.split('/')) and '\\' not in key and ':' not in key, "Invalid name")
        pos = offset(addr,size)
        data = elf[pos:pos+size]
        check(flag in (0,1<<24),key)
        result[key] = (pos,size,gzip.decompress(data) if flag else data)
    return result

source=src.read_bytes()
check(hashlib.sha256(source).hexdigest()==orig_sha, "Wrong release")
tar=gzip.decompress(source)
with tarfile.open(fileobj=io.BytesIO(tar),mode='r:') as tf:
    member=tf.getmember('usr/bin/bloom')
    base=member.offset_data
    before=tf.extractfile(member).read()
original=table(before)

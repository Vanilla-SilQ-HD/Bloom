"""Build local Bloom UI 2 archives from pinned upstream packages."""
from pathlib import Path
import hashlib, json, os, subprocess, sys
from urllib.request import urlopen
os.chdir(Path(__file__).resolve().parent.parent)
for arch,source in json.loads(Path("work/sources.json").read_text()).items():
    path=Path(f"work/bloom-{arch}.tar.gz")
    if not path.exists():
        print('Downloading',source['url'],flush=True)
        with urlopen(source["url"],timeout=150) as resp:
            body=resp.read(20000000)
        if hashlib.sha256(body).hexdigest()!=source['sha256']:
            raise ValueError(f'Unexpected SHA-256 for {arch}')
        path.write_bytes(body)
    if hashlib.sha256(path.read_bytes()).hexdigest()!=source['sha256']:
        raise ValueError(f'Unexpected SHA-256 for {path}')
for step in ('local2','pack2','allbuild'):
    subprocess.run([sys.executable,'work/'+step+'.py'],check=True)

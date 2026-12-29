from pathlib import Path
import json, os, subprocess, sys
os.chdir(Path(__file__).resolve().parent.parent)
for arch in json.loads(Path("work/sources.json").read_text()):
    print('Testing',arch,flush=True)
    subprocess.run(['node','work/run-multi.cjs',arch],check=True)
    subprocess.run(['node','work/extra-multi.cjs',arch],check=True)
    subprocess.run(['node','--expose-internals','work/check-multi.cjs',arch],check=True)
subprocess.run([sys.executable,'work/report-multi.py'],check=True)

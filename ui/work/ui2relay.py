from pathlib import Path
import json, subprocess, sys, secrets, time, base64, http.client, gzip, hashlib, re
lang=sys.argv[1]
assert lang in ("ru","en")
Path('/etc/openwrt_release').write_text('DISTRIB_RELEASE=24.10.2\n')
Path('/etc/bloom/settings.json').write_text(json.dumps({'language':lang,'autoUpdate':False}))
assert set(l.split(':')[0].strip() for l in Path('/proc/net/dev').read_text().splitlines()[2:])=={'lo'}
version=subprocess.check_output(['/qemu','/bloom','version']).decode().strip()
secret=json.loads(sys.stdin.readline())['testpass']
subprocess.run(['/qemu','/bloom','passwd'], input=(secret+'\n'+secret+'\n').encode(),check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
p=subprocess.Popen(['/qemu','/bloom','daemon'],stdin=subprocess.DEVNULL,stdout=subprocess.DEVNULL,stderr=sys.stderr)
def get(path,enc):
    conn=http.client.HTTPConnection('127.0.0.1',8090,timeout=5)
    conn.request('GET',path,headers={'Accept-Encoding':enc})
    r=conn.getresponse()
    headers={k.lower():v for k,v in r.getheaders()}
    data=r.read()
    conn.close()
    return r.status,headers,data
try:
    for i in range(100):
        if p.poll() is not None: raise RuntimeError("Service stopped")
        try:
            status,headers,body=get('/api/session','identity')
            break
        except ConnectionRefusedError:time.sleep(.07)
    session=json.loads(body)
    assert status==200 and session["language"]==lang and session['passwordRequired'] and not session['authenticated']
    print(json.dumps({'version':version,'session':session}))
    for req in sys.stdin:
        entry=json.loads(req)
        path=entry['url']
        method=entry.get('method','GET')
        assert re.fullmatch(r'/[a-zA-Z0-9_./?=&%-]*',path) and '..' not in path
        assert method=='GET' or (method=='POST' and path in ['/api/login','/api/logout']) or (method=='PUT' and path=='/api/settings' and json.loads(entry['body']) in [{'language':'ru'},{'language':'en'},{'autoUpdate':True},{'autoUpdate':False}])
        headers={'Accept-Encoding':'gzip','Origin':'http://127.0.0.1:8090','Referer':'http://127.0.0.1:8090/','Content-Type':'application/json'}
        if entry.get('cookie'):headers['Cookie']=entry['cookie']
        c=http.client.HTTPConnection('127.0.0.1',8090,timeout=60)
        c.request(method,path,entry.get('body','').encode() or None,headers)
        r=c.getresponse()
        h={k.lower():v for k,v in r.getheaders()}
        if path=='/api/events' and r.status==200:
            b=r.readline()
            while not b.endswith(b'\n\n') and len(b)<50000:
                more=r.readline()
                if not more:break
                b+=more
        else:b=r.read()
        c.close()
        plain=gzip.decompress(b) if h.get('content-encoding')=='gzip' else b
        result=dict(status=r.status,headers=h,sha=hashlib.sha256(plain).hexdigest())
        if not entry.get('hashOnly'):result['body']=base64.b64encode(plain).decode()
        print(json.dumps(result))
finally:
    p.terminate()
    try: p.wait(timeout=2)
    except subprocess.TimeoutExpired:p.kill()

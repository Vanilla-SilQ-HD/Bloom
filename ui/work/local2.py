from ui2base import *
import re
from collections import defaultdict, Counter
import zopfli.gzip
w=Path('work')
plan=json.loads((w/'plan.json').read_text('utf8'))
planned={x[0]:x for x in plan}
check(len(planned)==975,'review order')
applied=Counter()
skipped=set()
def pair(no):
    n,g,k,r,e,u,v,why,c,lang=planned[no]
    if c=='Проверить':
        skipped.add(no)
        return r,e
    if c!='Без изменений': applied[no]+=1
    return u,v
def jsstr(s):return "'"+s.replace('\\','\\\\').replace("'","\\'").replace('\n','\\n')+"'"
def encode(obj):return json.dumps(obj,ensure_ascii=False,separators=(',',':'))
def key(s):
    x=5381
    for ch in s:
        check(ord(ch)<65536,s)
        x=(x*33+ord(ch))&4294967295
    k=''
    while x:k='0123456789abcdefghijklmnopqrstuvwxyz'[x%36]+k;x//=36
    return k or '0'
def unpack(p):return original[p][2].decode()
en0=json.loads(unpack(path))
translations={}
def register(u,v):
    check(translations.setdefault(u,v)==v,'ambiguous '+u)
    return jsstr(u)
def text(no):return register(*pair(no))
js=unpack('app.js')
lines=js.splitlines(keepends=True)
changes=defaultdict(dict)
contexts={('353',2559):'D38',('353',3202):'D38',('399',2370):'D37',('728',3839):'D36'}
visits=defaultdict(list)
allowed={str(n).zfill(3):l for n,k,r,e,l in json.loads((w/'strings.json').read_text('utf8'))}
for n,g,k,r,e,u,v,why,c,lang in plan[:934]:
    check(en0[key(r)]==e,'Unexpected key '+n)
    for line in allowed[n]:
        which=contexts.get((n,line),n)
        if n=='571' and line!=3103: lit=register(r,e)
        else: lit=text(which)
        changes[line][jsstr(r)]=(lit,which)
for line,mapping in changes.items():
    def replace(m):
        replacement,no=mapping[m[0]]
        visits[no].append(line)
        return replacement
    pat='|'.join(map(re.escape,mapping))
    lines[line-1]=re.sub(pat,replace,lines[line-1])
    for lit,no in mapping.values():check(line in visits[no],(line,no))
js=''.join(lines)
# Localize values for rendering, leaving the actual service and provider records alone.
profile={planned['D%02d'%i][2].split(' · ')[1]:pair('D%02d'%i) for i in range(1,5)}

def swap(src,before,after,times=1):
    check(src.count(before)==times,(before,src.count(before)))
    return src.replace(before,after)
def t(no):return 't('+text('D%02d'%no)+')'
def cases(pairs):
    return '{'+','.join(jsstr(k)+':'+v for k,v in pairs)+'}'
def value_map(ids):
    return cases([(k,t(v)) for k,v in ids.items()])
profs=cases([(k,'t('+register(*v)+')') for k,v in profile.items()])
diags=cases([(k,t(i)) for k,i in [('internet',5),('time',7),('dns',10)]])
diagmsgs=[]
for i in [6,8,9]:
    n='D%02d'%i
    _,_,k,r,e,*_=planned[n]
    diagmsgs.append((k.split(' · ')[1],'['+jsstr(r)+','+jsstr(e)+'].includes(c.message)?'+t(i)+':c.message'))
pair('D12')
sources={'itdog':13,'tachyon':26,'forkop':27,'b4':28,'hagezi':31}
descs={'itdog:russia-inside':14,'itdog:russia-outside':16,'itdog:block':19,'itdog:geoblock':20,'itdog:hodca':22,'hagezi:light':32,'hagezi:pro.mini':33,'hagezi:pro.plus.mini':34,'hagezi:tif.mini':35}
titles={'itdog:russia-inside':15,'itdog:russia-outside':17,'itdog:ukraine-inside':18,'itdog:geoblock':21,'itdog:hodca':23,'b4:ru-blocked-community':29,'b4:ru-whitelist':30}
err=pair('D40')
err2=pair('D41')
errtpl=[s.replace('raw.githubusercontent.com','%s') for s in err]
check([s.replace('ghproxy.net','%s') for s in err2]==errtpl,'catalog errors')
extra="""
function displayProfile(p){
return p.builtIn&&!p.fromProvider?(%s[p.id]||p.name):p.name;
}
function displayCheck(c,checks=[]){
const title=%s[c.id]||c.title;
let message=%s[c.id]??c.message;
if(c.id==='dns'&&c.ok&&%s.includes(c.message)&&checks.some(v=>v.id==='vpn'&&v.ok&&['VPN выключен','VPN is off'].includes(v.message)))message=%s;
if(c.id==='memory'&&__i18n.lang()==='en'&&typeof message==='string')message=message.replace(/^Free ([0-9.,]+) MB$/,'$1 MB free');
return {...c,title,message};
}
function displayCatalog(cat){
const docs=%s,names=%s,sources=%s;
return {...cat,sources:cat.sources.map(s=>{
const failure=/^(?:Download failed: |Не удалось скачать: )([^\\s]+) — dns lookup failed$/.exec(s.error||'');
const error=failure?t(%s,failure[1]):s.error;
return {...s,error,desc:sources[s.id]||s.desc,groups:s.groups.map(g=>({...g,lists:g.lists.map(l=>{
let desc=docs[l.id];
if(s.id==='itdog'&&g.id==='services'){
if(%s.includes(l.desc))desc=%s;
if(%s.includes(l.desc))desc=%s;
}
return {...l,title:names[l.id]||l.title,desc:desc||l.desc};
})}))};
})};
}
"""%(profs,diags,cases(diagmsgs),encode(planned['D11'][3:5]),t(11),value_map(descs),value_map(titles),value_map(sources),register(*errtpl),encode(planned['D24'][3:5]),t(24),encode(planned['D25'][3:5]),t(25))
js=swap(js,'function profileRow(p,r){',extra+'function profileRow(p,r){')
js=swap(js,'live.name)','displayProfile(live))',2)
js=swap(js,'esc(p.name) }$'+'{live?', 'esc(displayProfile(p)) }$'+'{live?')
js=swap(js,"const checks=(d.checks||[]).map((c)=>c.warn","const checks=(d.checks||[]).map(c=>displayCheck(c,d.checks)).map((c)=>c.warn")
js=swap(js,"this.state.cat=cat;","this.state.cat=displayCatalog(cat);")
js=swap(js,"this.state.cat=await api.listsCatalog(true);","this.state.cat=displayCatalog(await api.listsCatalog(true));")
# Keep the fork version supplied by the daemon separate from its upstream base.
js=swap(js,"d.version||store.session.version||'—'),d.engineVersion",
        "d.version||store.session.version||'—'),R.kv('Bloom Router','0.1.1'),d.engineVersion")
js=swap(js,"let banner='';\nconst r=u.result;",
        """rows.push('<a class="row" href="https://github.com/Vanilla-SilQ-HD/Bloom/releases" target="_blank" rel="noopener noreferrer">'+icon('external-link')+text('Vanilla-SilQ-HD/Bloom')+icon('chevron-right','row__chev')+'</a>');
let banner='';
const r=u.result;""")
# A DNS save can trigger a deferred reconfiguration after its HTTP response.
# Keep manual and forced connects out of that window. Never queue a VPN start
# that could outlive logout or a later explicit disconnect.
busy=register('Настройки сети применяются. Повторите через несколько секунд.',
              'Network settings are being applied. Try again in a few seconds.')
js=swap(js,"async function request(method,path,body,opts={}){",
    """let changing=false,dnsUntil=0;
async function request(method,path,body,opts){
const dns=path==='/settings'&&method==='PUT'&&body?.dns;
if(!dns&&path!=='/connect')return send(method,path,body,opts);
if(changing||performance.now()<dnsUntil)throw new ApiError(409,'network_busy',t(%s));
changing=true;
try{return await send(method,path,body,opts);}
finally{if(dns)dnsUntil=performance.now()+1500;changing=false;}
}
async function send(method,path,body,opts={}){"""%busy)
# A running engine does not guarantee internet access through the tunnel.
health=(w/'health.js').read_text('utf8').splitlines()
health='\n'.join(line.strip() for line in health if not line.lstrip().startswith('//'))
js=swap(js, 'const __model=(()=>', health+'\nconst __model=(()=>')
js=swap(js, 'store.state=null;', 'store.state=null;vpnHealth.watch();')
js=swap(js, "netprobe:()=>request('GET','/netprobe')",
        "netprobe:()=>request('GET','/netprobe',undefined,{signal:window.AbortSignal?.timeout?.(8000)})")
js=swap(js, "const init={method,credentials:", "const init={method,signal:opts.signal,credentials:")
running=register('VPN включён','VPN on')
down=register('Сбой проверки VPN','VPN check failed')
unknown=register('Доступ через VPN не проверен','VPN access unverified')
js=swap(js, "st==='on'?`${esc(t('Подключено')) } ·",
        "st==='on'&&vpnHealth.status<0?esc(t("+down+")):st==='on'?`${esc(vpnHealth.status?t('Подключено'):t("+running+")) } ·")
js=swap(js, 'o.set(orbState(st),', "o.set(st==='on'&&vpnHealth.status<0?'error':orbState(st),")
js=swap(js, 'class="dk-chip" data-st="${esc(st) }"',
        'class="dk-chip" data-st="${st===\'on\'&&vpnHealth.status!==1?vpnHealth.status?\'error\':\'unknown\':esc(st) }"')
js=swap(js, "if(st==='on'&&ex&&ex.ip)", "if(st==='on'&&vpnHealth.status===1&&ex&&ex.ip)",2)
js=swap(js, "else if(st==='on')text=t('Нажмите, чтобы отключиться');",
        "else if(st==='on'){text=vpnHealth.status<0?t("+down+"):vpnHealth.status?t('Нажмите, чтобы отключиться'):t("+unknown+");if(vpnHealth.status<0)cls=' is-danger';}")
js=swap(js, "}else if(st==='on'||st==='connecting'||st==='reconnecting'){body=",
        """}else if(st==='on'){body=`<p class="dk-muted${vpnHealth.status<0?' is-danger':'' }">${esc(vpnHealth.status<0?t(%s):vpnHealth.status?t(%s):t(%s)) }</p>`;
}else if(st==='connecting'||st==='reconnecting'){body="""%(down,running,unknown))
ru,nojs=pair('D39')
html=swap(unpack('index.html'),planned['D39'][3],ru+'<br><span lang="en">'+nojs+'</span>')
check(len(applied)==554 and not skipped,(len(applied),skipped))
fallback={key(pair(n)[0]):pair(n)[1] for n in ('001','002','049','910','911','912','913','914','915','916','917')}
js=swap(js,"let dict=null;", "let dict=null;\nconst emergency="+encode(fallback)+";")
js=swap(js,"document.documentElement.lang=current;", """document.documentElement.lang=current;
try{localStorage.setItem('bloom.ui.lang',current);}catch{}""")
js=swap(js,"dict=r.ok?await r.json():{};","dict=r.ok?await r.json():emergency;")
js=swap(js,"catch{dict={};}","catch{dict=emergency;}")
js=swap(js,"async function boot(){await loadSprite();","""async function boot(){await loadSprite();
try{if(localStorage.getItem('bloom.ui.lang')==='en')await setLang('en');}catch{}""")
d={key(r):v for r,v in translations.items()}
check(len(d)==len(translations),'keys')
en=encode(dict(sorted(d.items(),key=lambda x:x[1]))).encode()
def token(b):return hashlib.sha256(b).hexdigest()[:10]
js=swap(js,'252549fa0b',token(en))
html=swap(html,'406ca0bf3f',token(js.encode()))
files={path:en,'app.js':js.encode(),'index.html':html.encode()}
folder=w/'ui2'
folder.mkdir(exist_ok=True)
(folder/'proof.json').write_text(encode(dict(applied=sorted(applied),skipped=sorted(skipped),visits=visits,translations=translations)),encoding='utf8')
for name,raw in files.items():
    p=folder/'ui'/name
    p.parent.mkdir(parents=True,exist_ok=True)
    p.write_bytes(raw)
    gz=zopfli.gzip.compress(raw,numiterations=12)
    print(name,len(raw),len(gz),original[name][1],original[name][1]-len(gz))
    (folder/(p.name+'.gz')).write_bytes(gz)

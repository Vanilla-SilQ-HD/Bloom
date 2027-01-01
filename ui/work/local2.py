from ui2base import *
import re
import subprocess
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
js=swap(js,"const checks=(d.checks||[]).map((c)=>c.warn","const checks=(d.checks||[]).map(c=>vpnHealth.check(displayCheck(c,d.checks))).map((c)=>c.warn")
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
const dnsStamp='bloom.dnsUntil';
function dnsBusy(){
if(changing||performance.now()<dnsUntil)return true;
try{
const left=Number(localStorage.getItem(dnsStamp))-Date.now();
return left>0&&left<=1500;
}catch{return false;}
}
function dnsWait(){
dnsUntil=performance.now()+1500;
try{localStorage.setItem(dnsStamp,String(Date.now()+1500));}catch{}
}
async function request(method,path,body,opts){
const dns=path==='/settings'&&method==='PUT'&&body?.dns;
const select=path==='/select'&&__store.store.state?.connection?.status==='on';
if(!dns&&!select&&path!=='/connect')return send(method,path,body,opts);
if(dnsBusy())throw new ApiError(409,'network_busy',t(%s));
changing=true;
if(dns)dnsWait();
try{return await send(method,path,body,opts);}
finally{if(dns)dnsWait();changing=false;}
}
async function send(method,path,body,opts={}){"""%busy)
# A running engine does not guarantee internet access through the tunnel.
health=(w/'health.js').read_text('utf8').splitlines()
health='\n'.join(line.strip() for line in health if not line.lstrip().startswith('//'))
js=swap(js, 'const __model=(()=>', health+'\nconst __model=(()=>')
js=swap(js, 'store.state=null;', 'store.state=null;vpnHealth.watch();')
# A pending start may finish after a later manual stop, or after sign-out.
js=swap(js, "async function toggleConnection(force=false){",
        "let switchId=0;\nasync function toggleConnection(force=false){")
js=swap(js, """store.pending=stop?'disconnecting':'connecting';
emit('state',store.state);
try{const s=stop?await api.disconnect():await api.connect(force);
store.pending=null;
setState(s);
return true;
}catch(e){store.pending=null;""",
        """const session=store.session,id=++switchId,action=stop?'disconnecting':'connecting';
const current=()=>switchId===id&&session===store.session&&store.pending===action&&store.state;
store.pending=action;
emit('state',store.state);
try{const s=stop?await vpnHealth.disconnect(current):await vpnHealth.connect(force);
if(!current())return false;
store.pending=null;
setState(s);
if(stop&&s?.connection?.status!=='off'){
toast(vpnHealth.word('stillOn'),'warning',true);
return false;
}
return true;
}catch(e){if(!current())return false;
store.pending=null;""")
js=swap(js, "netprobe:()=>request('GET','/netprobe')",
        "netprobe:()=>request('GET','/netprobe',undefined,{signal:window.AbortSignal?.timeout?.(8000)})")
js=swap(js, "const init={method,credentials:", "const init={method,signal:opts.signal,credentials:")
running=register('VPN включён','VPN on')
down=register('Сбой проверки VPN','VPN check failed')
unknown=register('Доступ через VPN не проверен','VPN access unverified')
js=swap(js, "st==='on'?`${esc(t('Подключено')) } ·",
        "st==='on'&&vpnHealth.status<0?esc(t("+down+")):st==='on'?`${esc(vpnHealth.status?t('Подключено'):vpnHealth.checking?vpnHealth.word('checking'):t("+running+")) } ·")
js=swap(js, 'o.set(orbState(st),', "o.set(st==='on'&&vpnHealth.status<0?'error':orbState(st),")
js=swap(js, 'class="dk-chip" data-st="${esc(st) }"',
        'class="dk-chip" data-st="${st===\'on\'&&vpnHealth.status!==1?vpnHealth.status?\'error\':\'unknown\':esc(st) }"')
js=swap(js, "if(st==='on'&&ex&&ex.ip)", "if(st==='on'&&vpnHealth.status===1&&ex&&ex.ip)",2)
js=swap(js, "else if(st==='on')text=t('Нажмите, чтобы отключиться');",
        """else if(st==='on'){
text=vpnHealth.status<0?t(%s):vpnHealth.status?vpnHealth.word('confirmed')+' · '+t('Нажмите, чтобы отключиться'):vpnHealth.checking?vpnHealth.word('checking'):t(%s);
if(vpnHealth.status<0)cls=' is-danger';
actions=`<div class="hint__acts">
<span class="t-foot" data-dns>${esc(vpnHealth.dns(__settings.dnsLabel))}</span>
<button type="button" class="link press" data-act="reconnect">${icon('refresh','i--16')}${esc(vpnHealth.word('retry'))}</button></div>`;
}"""%(down,unknown))
js=swap(js, "case'orb':return toggle();", "case'reconnect':return vpnHealth.reconnect();case'orb':return toggle();")
js=swap(js, "case'toggle':return toggleConnection();",
        "case'reconnect':return vpnHealth.reconnect();case'toggle':return toggleConnection();")
for field in ('text','hint'):
    js=swap(js, "else if(st==='reconnecting')"+field+"=t(",
            "else if(st==='reconnecting'&&store.pending!=='reconnecting')"+field+"=t(")
js=swap(js, 'return`<h2 class="dk-cc__title',
        """if(st==='on')acts+=`<button type="button" class="btn btn--secondary dk-btn press" data-act="reconnect">${icon('refresh','i--16')}${esc(vpnHealth.word('retry'))}</button>`;
return`<h2 class="dk-cc__title""")
js=swap(js, "}else if(st==='on'||st==='connecting'||st==='reconnecting'){body=",
        """}else if(st==='on'){body=`<p class="dk-muted${vpnHealth.status<0?' is-danger':'' }">${esc(vpnHealth.status<0?t(%s):vpnHealth.status?t(%s):vpnHealth.checking?vpnHealth.word('checking'):t(%s)) }</p>`;
}else if(st==='connecting'||st==='reconnecting'){body="""%(down,running,unknown))
js=swap(js, 'const dns=store.state.dnsNow;', 'const dns=vpnHealth.dns(dnsLabel,true);')
js=swap(js, '<span>DNS: ${esc(dnsLabel(dns)) }</span>${store.state.dnsActive?',
        '<span data-dns>${esc(dns) }</span>${store.settings?.dns?.interceptLan!==false&&store.state.dnsActive?')
# The same explicit opt-in belongs next to the fallback order. Never enable
# parallel queries just because someone added a second resolver.
parallel="R.sw({icon:'merge',title:t("+text('289')+"),sub:t("+text('290')+"),on:dns.parallel,act:'dnsPar'})"
js=swap(js, parallel, "parallelSwitch(dns)")
js=swap(js, "const SCREENS={root:", """function parallelSwitch(dns){
const available=dns.fallbacks?.length;
return R.sw({icon:'merge',title:t(%s),sub:available?t(%s):vpnHealth.word('noBackup'),
on:dns.parallel,disabled:!available&&!dns.parallel,act:'dnsPar'});
}
const SCREENS={root:"""%(text('289'),text('290')))
toggle="dnsPar(){save({dns:{...store.settings.dns,parallel:!store.settings.dns.parallel}});},"
js=swap(js, "act:{qUp(el)", "act:{"+toggle+"qUp(el)")
js=swap(js, "active=store.state.dnsActive||dns.remote;", "active=vpnHealth.resolvers();")
js=swap(js, "const now=(a)=>(a===active?", "const now=(a)=>(active.includes(a)?")
js=swap(js, "return sec('',rows,t("+text('309')+"))",
        "return sec('',rows,dns.parallel&&list.length?'':t("+text('309')+"))"
        "+(dns.interceptLan&&list.length?sec('',[parallelSwitch(dns)]):'')")
js=swap(js, "qDel(el){save({dns:{...store.settings.dns,fallbacks:store.settings.dns.fallbacks.filter((_,i)=>i!==+el.dataset.v)}});",
        """qDel(el){const dns=store.settings.dns,fallbacks=dns.fallbacks.filter((_,i)=>i!==+el.dataset.v);
save({dns:{...dns,fallbacks,parallel:!!fallbacks.length&&dns.parallel}});""")
js=swap(js, "if(act&&w.message.length>60)",
        "const why=vpnHealth.explain(w.code,w.message);if(act&&(w.code==='vpn_unreachable'||why.length>60))")
js=swap(js, "if(dismissed.includes(w.code))continue;",
        "if(dismissed.includes(w.code)||(w.code==='vpn_unreachable'&&vpnHealth.status===1))continue;")
js=swap(js, "esc(w.message) }</p>", "esc(why) }</p>")
js=swap(js, "text(np.last.text,", "text(vpnHealth.explain(np.last.verdict),")
js=swap(js, "np.events.slice(0,8)", "vpnHealth.history(np?.events)")
js=swap(js, "text(e.text,[dateTime(e.at)", "text(vpnHealth.explain(e.verdict),[dateTime(e.at)")
# Keep the original translation order while letting history render on timeout.
events=next(line for line in js.splitlines() if line.startswith("const ev=vpnHealth.history("))
section="(ev.length?sec(t("+text('803')+"),ev,''):'')"
js=swap(js,events,"function eventRows(){"+events+"return ev;}")
js=swap(js,'+'+section+';', '+recentFailures();function recentFailures(){const ev=eventRows();return '+section+';}')
js=swap(js,"function netprobeSec(np){if(!np||!np.last)return'';",
        "function netprobeSec(np){if(!np?.last)return recentFailures();")
ru,nojs=pair('D39')
html=swap(unpack('index.html'),planned['D39'][3],ru+'<br><span lang="en">'+nojs+'</span>')
# Allow subscription values to wrap. Keep Reconnect clear of the fixed picker.
html=swap(html,'</head>',"""<style>
.stats{align-items:start;gap:8px}
.stat strong{white-space:normal}
.hint,.hint__acts{max-width:min(360px,100%)}
.hint [data-dns]{max-width:100%;overflow:hidden;white-space:nowrap;text-overflow:ellipsis}
.home:has(.hb){gap:12px}
.home:has(.hb) .status{padding-top:8px}
.home:has(.hb) .orb-wrap{padding:10px 0;gap:12px}
.home:has(.hb) #orb{height:160px;transform:scale(.7)}
@media(max-width:389px){
.home .hb__t{font-size:14px;line-height:18px}
}
@media(max-height:820px){
.home:has(.hb) .orb-wrap:has([data-dns]){flex-direction:column-reverse;order:-1}
#hb{order:-2}
}
@media(max-height:720px){
.home .status{padding-top:12px}
.home .orb-wrap{padding:10px 0;gap:12px}
#orb{height:160px;transform:scale(.7)}
.hint__acts{gap:4px;margin-top:8px}
.home:has(.hb) .orb-wrap:has([data-dns]){flex-direction:row;justify-content:center}
.home:has(.hb) .orb-wrap:has([data-dns]) #orb{width:98px;height:110px;transform:scale(.42)}
.hint{min-width:0}
}
.home:has(.hb:nth-child(3)) .orb-wrap:has([data-dns]){order:-3}
</style>
</head>""")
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
# The embedded gzip slots have fixed lengths. Shorten local bindings only.
# Keep the named boundaries used to test the actual packaged modules in a VM.
js=subprocess.run(['node','node_modules/terser/bin/terser','--keep-fnames',
                   '--mangle','reserved=[__i18n,__api,__store,__model,vpnHealth,t]'],
                  input=js.encode(),stdout=subprocess.PIPE,check=True).stdout.decode().rstrip()
html=swap(html,'406ca0bf3f',token(js.encode()))
files={path:en,'app.js':js.encode(),'index.html':html.encode()}
folder=w/'ui2'
folder.mkdir(exist_ok=True)
(folder/'proof.json').write_text(encode(dict(applied=sorted(applied),skipped=sorted(skipped),visits=visits,translations=translations)),encoding='utf8')
for name,raw in files.items():
    p=folder/'ui'/name
    p.parent.mkdir(parents=True,exist_ok=True)
    p.write_bytes(raw)
    gz=zopfli.gzip.compress(raw,numiterations=25 if name=='index.html' else 12)
    print(name,len(raw),len(gz),original[name][1],original[name][1]-len(gz))
    (folder/(p.name+'.gz')).write_bytes(gz)

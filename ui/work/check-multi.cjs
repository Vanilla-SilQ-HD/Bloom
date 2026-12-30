const fs=require('node:fs'),vm=require('node:vm'),assert=require('node:assert/strict');
const acorn=require('internal/deps/acorn/acorn/dist/acorn'),walk=require('internal/deps/acorn/acorn-walk/dist/walk');
process.chdir(__dirname);
const read=f=>fs.readFileSync(f,'utf8'),parse=f=>JSON.parse(read(f));
const rows=parse('plan.json'), en=parse('ui2/ui/i18n/en.json'),js=read('ui2/ui/app.js'),old=read('before/ui/app.js');
const orig=rows.slice(0,934),keyed=Object.fromEntries(rows.map(r=>[r[0],r])),byText=Object.fromEntries(orig.map(r=>[r[3],r]));
const expected=n=>{const r=keyed[n];return r[8]==='Проверить'?r.slice(3,5):r.slice(5,7)};
const overrides={2370:'D37',3839:'D36',2559:'D38',3202:'D38'};
const sourceCode=js.slice(js.indexOf('const __i18n'),js.indexOf('const __api'))+'const {t}=__i18n;\n'+js.slice(js.indexOf('function displayProfile'),js.indexOf('function profileRow('))+';this.loc=__i18n';
const env={document:{documentElement:{}},localStorage:{setItem(){}},fetch:async()=>({ok:true,json:async()=>en})};
vm.runInNewContext(sourceCode,env,{timeout:1000});
const decode=(s,l)=>{const a=acorn.parse(s,{ecmaVersion:'latest',sourceType:'module',locations:true});let result=[];
walk.full(a,n=>{if(n.type==='Literal'&&typeof n.value==='string'&&(/[\u0400-\u04ff]/.test(n.value)||Object.hasOwn(byText,n.value)))
 result.push([n.loc.start.line,n.value])});
return result};
const stripped=js.replace(js.slice(js.indexOf('function displayProfile'),js.indexOf('function profileRow(')),'');
const busy='Настройки сети применяются. Повторите через несколько секунд.';
const all=decode(stripped);
const added=new Map([[busy,1],['Сбой проверки VPN',3],['Доступ через VPN не проверен',2],['VPN включён',2]]);
for(const [text,n] of added)assert.equal(all.filter(([,s])=>s===text).length,n,text);
const before=decode(old),after=all.filter(([,s])=>!added.has(s));
assert.equal(before.length,after.length);
let seen=new Set(),cases=0;
for(let i=0;i<before.length;i++){
 const [l,s]=before[i],r=byText[s];
 if(!r){assert.equal(s,after[i][1]);continue}
 let n=r[0];if(overrides[l]&&keyed[overrides[l]][3]===s)n=overrides[l];
 if(n==='571'&&l!==3103){assert.equal(s,after[i][1]);continue}
 assert.equal(after[i][1],expected(n)[0],n+' line '+l);
 cases++;seen.add(n);
}
assert.equal(seen.size,937);
const templ=(s)=>{let i=0;return s.replace(/%(?:(\d+)\$)?s|%%/g,(m,p)=>m==='%%'?'%':'V'+(p||++i))};
async function checkNetworkRequests(lang){
 let now=0, finish;
 const sent=[],ok={ok:true,status:204};
 const ctx={document:{documentElement:{}},FormData,performance:{now:()=>now},fetch:(path,init)=>{
   if(path.startsWith('i18n/'))return {ok:true,json:async()=>en};
   sent.push(path);
   if(path==='/api/disconnect'||path==='/api/state')return ok;
   return new Promise(resolve=>{finish=resolve});
 }};
 vm.runInNewContext(js.slice(js.indexOf('const __i18n'),js.indexOf('const __store'))+
    ';this.api=__api.api;this.loc=__i18n',ctx,{timeout:1000});
 await ctx.loc.setLang(lang);
 const api=ctx.api, save=()=>api.putSettings({dns:{remote:'10.77.0.4'}});
 const blocked={code:'network_busy',status:409,message:lang==='ru'?busy:
    'Network settings are being applied. Try again in a few seconds.'};
 const saving=save();
 now=5000;
 await assert.rejects(api.connect(),blocked);
 await api.disconnect();
 await api.state();
 finish(ok);
 await saving;
 now+=1499;
 await assert.rejects(api.connect(true),blocked);
 assert.deepEqual(sent,['/api/settings','/api/disconnect','/api/state']);
 now++;
 const starting=api.connect(true);
 await assert.rejects(save(),blocked);
 finish({ok:false,status:503});
 await assert.rejects(starting,{status:503});
 const retry=api.connect();
 finish(ok);
 await retry;
 assert.equal(sent.filter(s=>s==='/api/connect').length,2);
 console.log(lang,'DNS and connect interlock OK')
}
async function checkVpnHealth(){
 const store={skew:3000}, reads=[], timers=new Set();
 const sandbox={
   Date:{now:()=>200000},
   setTimeout:fn=>{timers.add(fn);return fn},clearTimeout:fn=>timers.delete(fn),
   __store:{store,on(){},emit(){}},
   __api:{api:{netprobe:()=>new Promise((resolve,reject)=>reads.push({resolve,reject}))}}
 };
 vm.runInNewContext(js.slice(js.indexOf('const vpnHealth='),js.indexOf('const __model='))+
     ';this.health=vpnHealth',sandbox,{timeout:1000});
 const h=sandbox.health;
 function start(serverKey){
    store.state={connection:{status:'on',since:150000,serverKey},warnings:[]};
    h.watch();
 }
 function poll(){
    assert.equal(timers.size,1);
    const [next]=timers;
    timers.delete(next);
    next();
 }
 async function answer(vpn,at=202000,vpnCut=false){
    reads.shift().resolve({last:{sample:{at,vpn,vpnCut}}});
    await new Promise(setImmediate);
 }
 start('one');
 start('two');
 await answer(true);
 assert.equal(h.status,0,'ignore late result from previous server');
 assert.equal(timers.size,0);
 await answer(true,149999);
 assert.equal(h.status,0,'ignore a sample before connection');
 for(const [vpn,at,cut,expected] of [[true,204000,false,0],[null,202000,false,0],
   [true,202000,true,-1],[false,202000,false,-1],[true,202000,false,1]]){
    poll(); await answer(vpn,at,cut); assert.equal(h.status,expected);
 }
 for(const code of ['no_internet','vpn_unreachable','intercept_failed']){
    store.state.warnings=[{code}]; assert.equal(h.status,-1);
 }
 store.state.warnings=[];
 poll(); reads.shift().reject(new Error('offline')); await new Promise(setImmediate);
 assert.equal(h.status,0);
 poll(); store.state=null; h.watch();
 await answer(true);
 assert.equal(h.status,0); assert.equal(timers.size,0);
 console.log('VPN sample lifetime, late responses and router warnings OK');
}
(async()=>{
 await checkVpnHealth();
 for(const lang of ['ru','en']){
 await checkNetworkRequests(lang);
 const ix=lang==='ru'?0:1;
 await env.loc.setLang(lang);
 for(const n of seen){
    const pair=expected(n);
    assert.equal(env.loc.t(pair[0],'V1','V2','V3','V4','V5'),templ(pair[ix]),n+' '+lang)
 }
 const folder=process.argv[2]+'/qa-'+lang+'/';
 const prof=parse(folder+'routing.json').profiles;
 for(const n of ['D01','D02','D03','D04']){
   const p=prof.find(p=>p.id===keyed[n][2].split(' · ')[1]);
   assert.equal(env.displayProfile(p),expected(n)[ix]);
   assert.equal(env.displayProfile({...p,name:'Personal profile',fromProvider:true}), 'Personal profile')
 }
 const diag=parse(folder+'diagnostics.json').checks;
 for(const row of rows.slice(938,946)){
   const [_,id,field]=row[2].split(' · ');const c=diag.find(x=>x.id===id);
   let want=expected(row[0])[ix];
   if(row[0]==='D12')want=want.replace(/\d+/,c.message.match(/\d+/)[0]);
   assert.equal(env.displayCheck(c,diag)[field],want,row[0]+' '+lang)
 }
 const dns=diag.find(x=>x.id==='dns');
 for(const other of [[],[{id:'vpn',ok:true,message:'Connected'}],[{id:'vpn',ok:false,message:'VPN is off'}]]){
   assert.equal(env.displayCheck(dns,other).message,dns.message);
 }
 for(const changed of [{...dns,ok:false},{...dns,message:'dnsmasq'}]){
   assert.equal(env.displayCheck(changed,diag).message,changed.message);
 }
 assert.equal(env.displayCheck({id:'internet',message:'Other status'}).message,'Other status');
 const catalog=parse(folder+'catalog.json');
 const transformed=env.displayCatalog(catalog);
 for(const row of rows.filter(r=>/^D(1[3-9]|2\d|3[0-5]|4[01])$/.test(r[0]))){
 const get=v=>row[2].split(' · ').at(-1).split('.').reduce((a,k)=>a[k],v);
 let want=expected(row[0])[ix],actual=get(transformed);
 if(['D40','D41'].includes(row[0])){
    const domain=get(catalog).match(/: ([^ ]+) —/)[1];
    want=want.replace(/raw\.githubusercontent\.com|ghproxy\.net/,domain);
 }
 assert.equal(actual,want,row[0]+' '+lang);
 }
 assert(read('ui2/ui/index.html').includes(expected('D39')[ix]));
 const shown=fs.readdirSync(folder).filter(f=>f.endsWith('.txt')&&!f.startsWith('switch-'));
 for(const f of shown){let txt=read(folder+f);assert(!/%(?:\d+\$)?s/.test(txt),f);if(lang==='en')for(const line of txt.split('\n'))if(/[а-яё]/i.test(line)&&line!=='Русский')console.log(f,'Cyrillic',line.slice(0,120))}
 console.log(lang,'OK',seen.size,'static / split keys,',cases,'references, 38 other cases')
 }
})().catch(err=>{console.error(err);process.exitCode=1});

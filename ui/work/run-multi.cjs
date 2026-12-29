const {chromium}=require('playwright-core');
const cp=require('node:child_process'),fs=require('node:fs'),readline=require('node:readline'),crypto=require('node:crypto'),assert=require('node:assert/strict'),path=require('node:path');
process.chdir(__dirname);
const sha=data=>crypto.createHash('sha256').update(data).digest('hex');
const plan=JSON.parse(fs.readFileSync('plan.json','utf8')),byId=Object.fromEntries(plan.map(r=>[r[0],r]));
const arch=process.argv[2];assert(["aarch64","armv7","mips","mipsel","riscv64","x86_64"].includes(arch));
const base='ui2', origin='http://127.0.0.1:8090';
const version=fs.readFileSync('../../VERSION','ascii').trim();
const quick=false;
async function run(browser,lang){
 const dir=arch+'/qa-'+lang+'/'; fs.mkdirSync(dir,{recursive:true});
 const proc=cp.spawn('wsl.exe',['-d','Ubuntu','--exec','bash','multi.sh',arch,lang],{windowsHide:true,stdio:['pipe','pipe','inherit']});
 const it=readline.createInterface({input:proc.stdout,crlfDelay:Infinity})[Symbol.asyncIterator]();
 async function read(){const {value,done}=await it.next(); if(done)throw Error('Relay ended');return JSON.parse(value)}
 const log={lang,arch,binary:sha(fs.readFileSync(arch+'/bloom')),http:[],screens:{},errors:[]};
 const secret=crypto.randomBytes(24).toString('hex');
 const send=obj=>{proc.stdin.write(JSON.stringify(obj)+'\n');return read()};
 const label=(n,l=lang)=>{const a=byId[(''+n).padStart(3,'0')];return a[(a[8]==='Проверить'?3:5)+(l==='en'?1:0)]};
 const timeout=quick?5000:12000;
 let ctx,pg,closed=false;
 try{
 log.boot=await send({testpass:secret}); console.log(lang,log.boot.version);
 assert.equal(log.boot.session.version,version);
 assert.equal(log.boot.version.split(' ')[1],version);
 const assets=fs.readdirSync(base+'/ui',{recursive:true,withFileTypes:true}).filter(x=>x.isFile()).map(x=>path.relative(base+'/ui',path.join(x.parentPath,x.name)).split(path.sep).join('/'));
 assert.equal(assets.length,256);
 if(!quick){for(const k of assets){let r=await send({url:'/'+k,hashOnly:true});assert.equal(r.status,200,k);assert.equal(r.sha,sha(fs.readFileSync(base+'/ui/'+k)),k)} log.assets=assets.length}
 ctx=await browser.newContext({viewport:{width:1366,height:900},colorScheme:'light',locale:lang==='en'?'en-US':'ru-RU',serviceWorkers:'block'});
 await ctx.route('**/*',async route=>{
  try{
   const req=route.request(),u=new URL(req.url());
   if(closed||u.origin!==origin)return await route.abort()
   const url=u.pathname+u.search;
   const body=req.postData()||'';
   const headers=await req.allHeaders();
   if(closed)return;
   const r=await send({url,method:req.method(),cookie:headers.cookie||'',body});
   const data=Buffer.from(r.body,'base64');
   for(let h of ['content-length','content-encoding','connection','transfer-encoding'])delete r.headers[h];
   log.http.push([req.method(),url,r.status]);
   if(r.status>=400)console.log(lang,'http error',url,r.status);
   if(['/api/routing','/api/diagnostics','/api/lists/catalog'].includes(u.pathname))fs.writeFileSync(dir+u.pathname.split('/').pop()+'.json',data);
   await route.fulfill({status:r.status,headers:r.headers,body:data})
  }catch(e){if(!closed)log.errors.push(String(e))}
 });
 pg=await ctx.newPage();pg.setDefaultTimeout(timeout);pg.on('pageerror',err=>log.errors.push(err.stack||String(err)));
 await pg.addInitScript(()=>localStorage.setItem('bloom.firstRun','1'));
 async function shot(key,full=false){
    await pg.waitForTimeout(140);
    const tx=await pg.locator('body').innerText();
    fs.writeFileSync(dir+key+'.txt',tx);
    const dims=await pg.evaluate(()=>[innerWidth,document.documentElement.scrollWidth]);
    log.screens[key]={size:dims,chars:tx.length};
    assert(dims[0]>=dims[1],key+' overflow');
    await pg.screenshot({path:dir+key+'.png',fullPage:full,animations:'disabled'});
    return tx;
 }
 const shown=async(str,wait=timeout)=>pg.getByText(str,{exact:false}).first().waitFor({state:'visible',timeout:wait});
 const screen=async(page,id)=>{await pg.goto(origin+'/#/'+page);await pg.waitForFunction(t=>document.querySelector('.dk-title__t')?.textContent.trim()===t,label(id));await pg.waitForTimeout(250)};
 await pg.goto(origin+'/');
 assert.equal(await pg.locator('.login__sub').innerText(),label(910));
 assert.equal(await pg.locator('#pw').getAttribute('placeholder'),label(913));
 assert.equal(await pg.locator('#loginBtn').innerText(),label(914));
 assert.equal(await pg.locator('.login__ver').innerText(),'Bloom '+version);
 await shown(label(915)); await shot('login');
 await pg.setViewportSize({width:390,height:844});await shot('mobile');
 await pg.setViewportSize({width:1366,height:900});
 await pg.locator('#pw').fill(secret);await pg.locator('#loginBtn').click();
 await pg.locator('.dk-nav').waitFor();
 const forkLabel=label(737).replace('%s',version);
 assert((await pg.locator('.dk-side__foot').innerText()).includes(forkLabel));
 await shot('overview'); console.log(lang,'logged in');
 await screen('about',252);
 await shown(label(769));
 const about=await shot('about',true);
 assert(about.includes(label(774))&&about.includes('Bloom Router')&&about.includes('0.1.1'));
 assert.equal(await pg.locator('.about .t-sub').innerText(),forkLabel);
 assert(about.includes(label(689)));
 assert.equal(await pg.getByRole('link',{name:'Vanilla-SilQ-HD/Bloom'}).getAttribute('href'),
              'https://github.com/Vanilla-SilQ-HD/Bloom/releases');
 const toggle=pg.locator('[data-act=updAuto]');
 assert.equal(await toggle.getAttribute('aria-checked'),'false');
 for(const enabled of [true,false]){
   const saved=pg.waitForResponse(r=>r.url()===origin+'/api/settings'&&r.request().method()==='PUT');
   await toggle.click();
   assert.equal((await (await saved).json()).autoUpdate,enabled);
   const update=await pg.evaluate(async()=>await (await fetch('/api/update')).json());
   assert.equal(update.current,version);assert.equal(update.autoUpdate,enabled);
   assert.equal(await toggle.getAttribute('aria-checked'),String(enabled));
 }
 await pg.goto(origin+'/#/');
 await pg.setViewportSize({width:390,height:844});await pg.waitForTimeout(500);
 await pg.locator('[data-act=settings]').first().click();
 await pg.locator('[data-act=push][data-v=about]').first().click();
 await shown(label(769));await pg.waitForTimeout(300);
 assert((await shot('mobile-about',true)).includes('Vanilla-SilQ-HD/Bloom'));
 assert.equal(await pg.locator('.about .t-sub').innerText(),forkLabel);
 await pg.setViewportSize({width:1366,height:900});
 await pg.waitForTimeout(400);
 for(let [page,title,id] of [['routing',222,'D01'],['diagnostics',44,'D05'],['tunnel',868,280],['backup',869,708],['connection',218,266],['telegram',null,448],['zapret',null,404],['monitor',226,347],['appearance',242,243]]){
  if(title)await screen(page,title);else {await pg.goto(origin+'/#/'+page); await pg.waitForTimeout(450)}
  await shown(label(id));const tx=await shot(page);
  if(page==='routing')for(const s of ['D01','D02','D03','D04',497,505])assert(tx.includes(label(s)),s);
  if(page==='connection')assert(tx.includes(label(257))&&tx.includes(label(258)));
  if(page==='diagnostics')assert(tx.includes(label(399))&&tx.includes(label('D11'))&&tx.includes(label('D10')));
  console.log(lang,page,'ok')
 }
 const other=lang==='en'?'ru':'en';
 for(const l of [other,lang]){
    await pg.locator('[data-act=lang][data-v='+l+']').first().click();
    await pg.waitForFunction(lang=>document.documentElement.lang===lang,l);
    await shown(label(242,l));await pg.waitForTimeout(350);
    await shot('switch-'+l);
 }
 if(!quick){
    await pg.reload();await shown(label(242));
    await screen('lists',556);
    await shown(label('D15'),65000);
    const str=await shot('lists');
    assert(str.includes(label('D14')));assert(str.includes(label('D15')));
    for(let id of ['tachyon','forkop','b4','hagezi']){
        await pg.locator('[data-act=src][data-v='+id+']').first().click();
        await shot('lists-'+id)
    }
 }
 console.log(lang,'errors',log.errors);assert.deepEqual(log.errors,[]);
 assert(!log.http.some(r=>r[2]>=400));log.ok=true
 }catch(e){console.error(lang,e.message,log.http.slice(-10),log.errors.slice(-3));log.failure=e.message;process.exitCode=1;
 if(pg){console.log((await pg.locator('body').innerText()).slice(-800));await pg.screenshot({path:dir+'failure.png'})}
 }finally{closed=true;if(ctx) await ctx.close();proc.stdin.end();fs.writeFileSync(dir+'log.json',JSON.stringify(log,null,2))}
}
(async()=>{const browser=await chromium.launch({executablePath:'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe',headless:true,chromiumSandbox:true,args:['--disable-background-networking','--no-first-run']});try{await Promise.all((['en','ru']).map(l=>run(browser,l)))}finally{await browser.close()}})().catch(err=>{console.error(err);process.exitCode=1})

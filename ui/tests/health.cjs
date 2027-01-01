const assert = require('node:assert/strict');

// Keep the authenticated, packaged dashboard. Only the changing router data is simulated.
module.exports = async function checkHealth(page, lang, origin, shot) {
  const ru = lang === 'ru';
  const down = ru ? 'Сбой проверки VPN' : 'VPN check failed';
  const pending = ru ? 'Доступ через VPN не проверен' : 'VPN access unverified';
  const ok = ru ? 'Подключено' : 'Connected';
  const retry = ru ? 'Переподключить' : 'Reconnect';
  const recovering = ru ? 'Переподключение…' : 'Reconnecting…';
  const checking = ru ? 'Проверяем доступ…' : 'Checking access…';
  const fallback = ru ? 'Запасной DNS' : 'Backup DNS';
  const now = Date.now();
  const server = {key:'demo', name:'Lab', supported:true, ping:{state:'ok',ms:12}};
  const state = {
    now, activeSubscriptionId:'lab', subscriptions:[{id:'lab', name:'Test', kind:'single', serversCount:1}],
    connection:{status:'on', subscriptionId:'lab', serverKey:server.key, serverName:server.name, since:now-120000},
    dnsNow:'1.1.1.1', dnsActive:'1.1.1.1', warnings:[], exit:{ip:'192.0.2.7',countryCode:'NL'}, traffic:{}
  };
  let sample = null;
  let noResult = false;
  const settings = await page.evaluate(async ()=>(await fetch('/api/settings')).json());
  settings.dns = {interceptLan:true,remote:'9.9.9.9',fallbacks:['1.1.1.1'],parallel:false};
  const saves = [];
  // When the direct route is also down, the real router can report only
  // direct_broken. The failed VPN sample must still appear in the history.
  const events = ['ok','no_wan','ok','vpn_server_down','isp_down','vpn_cut','whitelist','direct_broken']
    .map((verdict,i)=>({verdict,at:now-i*60000,text:'untranslated event '+i}));
  let reconnects = 0;
  let release;
  let disconnected = false;
  let stops = 0, conflict = '';
  await page.route(origin+'/api/**', async route => {
    const path = new URL(route.request().url()).pathname;
    switch(path) {
      case '/api/state': {
        if(conflict==='changed'&&stops===1)state.connection.since++;
        return route.fulfill({json:state});
      }
      case '/api/subscriptions/lab/servers': return route.fulfill({json:{servers:[server],auto:false,selectedKey:'demo'}});
      case '/api/netprobe': return route.fulfill({json:noResult?{}:{last:sample && {sample,verdict:sample.vpn?'ok':'direct_broken'},events}});
      case '/api/settings':
        if(route.request().method()==='PUT'){
          const change=route.request().postDataJSON();
          saves.push(change);
          Object.assign(settings,change);
        }
        return route.fulfill({json:settings});
      case '/api/connect':
        assert.equal(route.request().method(),'POST');
        assert.deepEqual(route.request().postDataJSON(),{});
        reconnects++;
        await new Promise(resolve=>{release=resolve});
        if(conflict==='fast')state.connection.status='on';
        state.connection.since=state.now;
        state.dnsNow='9.9.9.9';
        state.dnsActive=null;
        return route.fulfill({json:state});
      case '/api/disconnect':
        assert.equal(route.request().method(),'POST');
        disconnected = true;
        stops++;
        if(conflict==='fast'&&stops===1){
          const connecting=page.waitForResponse(r=>r.url()===origin+'/api/connect');
          release();
          await (await connecting).finished();
        }
        if(conflict&&(stops===1||conflict==='stuck')){
          state.connection={...state.connection,status:'on',since:state.now};
          return route.fulfill({json:state});
        }
        return route.fulfill({json:{...state, connection:{status:'off'}}});
      default: return route.fallback();
    }
  });
  // Supply an event stream without unsolicited state changes from the empty sandbox.
  await page.addInitScript(() => {
    window.EventSource = class extends EventTarget { close(){} };
  });
  await page.clock.install({time:now});
  await page.goto(origin+'/?health');
  const chip = page.locator('.dk-chip');
  const show = async (selector, text) => page.locator(selector).filter({hasText:text}).first().waitFor({state:'visible'});
  await show('#ovExit',pending);
  await show('.dk-dns',ru?'запасной':'backup');
  await show('.dk-cc__acts [data-act="reconnect"]',retry);
  assert.equal(await chip.getAttribute('data-st'),'unknown');
  assert.equal(await page.getByText(state.exit.ip,{exact:true}).count(),0);
  const poll = async (vpn,age=0) => {
    sample = {vpn, at:await page.evaluate(()=>Date.now())-age};
    const done = page.waitForResponse(r=>r.url()===origin+'/api/netprobe');
    await page.clock.fastForward(16000);
    await done;
  };
  await poll(true);
  await show('.dk-chip',ok);
  await show('#ovExit',state.exit.ip);
  await poll(false);
  await show('.dk-chip',down);
  assert.equal(await chip.getAttribute('data-st'),'error');
  assert.equal(await chip.getByRole('switch').getAttribute('aria-checked'),'true');
  assert(!(await page.locator('#ovExit').innerText()).includes(state.exit.ip));
  // Let the canvas finish its colour transition before capturing the desktop.
  await page.clock.runFor(1500);
  await shot('health-down');
  await page.setViewportSize({width:390,height:844});
  await show('.hint__t',down);
  await show('[data-dns]',fallback);
  assert.equal(await page.locator('.result__ok').count(),0);
  await shot('health-mobile');
  async function checkPhones(){
    for(const [width,height] of [[320,568],[320,641],[360,720],[320,721],[320,781],[320,821],[390,844]]){
      await page.setViewportSize({width,height});
      const button=page.getByRole('button',{name:retry,exact:true});
      await button.waitFor();
      await page.evaluate(()=>window.scrollTo(0,0));
      const fit=await button.evaluate(el=>{
        const {x,y,width,height,bottom}=el.getBoundingClientRect();
        return {x,y,width,bottom,visible:el.contains(document.elementFromPoint(x+width/2,y+height/2)),
                limit:document.querySelector('.sbar').getBoundingClientRect().top};
      });
      assert(fit.x>=0&&fit.x+fit.width<=width&&fit.y>=0&&fit.bottom<=fit.limit&&fit.visible,
             'Reconnect at '+width+'px '+JSON.stringify(fit));
      assert(await page.locator('#orbBtn').evaluate(el=>{
        const {x,y,width,height,bottom}=el.getBoundingClientRect();
        return bottom<=document.querySelector('.sbar').getBoundingClientRect().top&&
               el.contains(document.elementFromPoint(x+width/2,y+height/2));
      }),'Manual disconnect at '+width+'px');
    }
  }
  await checkPhones();
  await poll(true,100000);
  await show('.hint__t',pending);
  await poll(true);
  await show('.result__text',state.exit.ip);
  state.now=await page.evaluate(()=>Date.now());
  sample={vpn:true,at:state.now-1000};
  const reconnect = async button => {
    release=null;
    await Promise.all([page.waitForRequest(r=>r.url()===origin+'/api/connect'),button.click()]);
    try {
      await show('body',recovering);
      assert.doesNotMatch(await page.locator('body').innerText(),/Соединение прервалось|The connection dropped/);
    } finally {release?.()}
  };
  await reconnect(page.getByRole('button',{name:retry,exact:true}));
  await show('.hint__t',checking);
  assert.equal(reconnects,1);
  assert.equal(disconnected,false);
  assert.equal(await page.locator('.result__ok').count(),0);
  await show('[data-dns]',ru?'Основной DNS':'Primary DNS');
  await poll(true);
  await show('.hint__t',ok);
  await page.setViewportSize({width:1366,height:900});
  await show('.dk-chip',ok);
  const section = async id => page.goto(origin+'/?health#/'+id);
  await section('diagnostics');
  await show('body',ru?'Недавние сбои сети':'Recent network problems');
  const diagnostics=await page.locator('body').innerText();
  const recent=diagnostics.split(ru?'Недавние сбои сети':'Recent network problems').at(-1);
  assert(recent.includes(ru?'Нет доступа через VPN':'No internet access through the VPN'),recent);
  for(const text of ru ? ['Проверьте WAN','VPN-сервер не отвечает','Проверьте связь с провайдером',
      'Попробуйте переподключиться','Передача данных через VPN обрывается'] :
      ['Check the WAN link','VPN server is unreachable','Check your ISP connection',
      'Try reconnecting','Data transfer through the VPN is interrupted'])assert(diagnostics.includes(text),text);
  assert.doesNotMatch(diagnostics,/untranslated event|только некоторые сайты|Only some sites/);
  // An absent diagnostic response may not erase known failures or reuse a success.
  await section('');
  await show('.dk-chip',ok);
  noResult=true;
  await section('diagnostics');
  await show('body',ru?'Недавние сбои сети':'Recent network problems');
  await show('body',ru?'VPN-сервер не отвечает':'VPN server is unreachable');
  noResult=false;
  await section('dnsQueue');
  const toggle=page.locator('[data-act="dnsPar"]:visible').first();
  await toggle.waitFor();
  assert.equal(await toggle.getAttribute('aria-checked'),'false');
  assert.match(await toggle.innerText(),ru?/Оба видят запросы/:/Both see your queries/);
  const save = async button => {
    const saved=page.waitForResponse(r=>r.url()===origin+'/api/settings'&&r.request().method()==='PUT');
    await button.click();
    assert.equal((await saved).status(),200);
    await page.clock.fastForward(2000);
  };
  await save(toggle);
  assert.equal(await toggle.getAttribute('aria-checked'),'true');
  const use=ru?'используется':'in use';
  for(const key of ['q-main','q-1.1.1.1'])await show('[data-key="'+key+'"]',use);
  await section('');
  await show('.dk-dns',ru?'DNS параллельно':'Parallel DNS');
  // On a fresh tab the user has not opened the settings screen yet.
  state.now=await page.evaluate(()=>Date.now());
  sample={vpn:true,at:state.now};
  await page.reload();
  await show('.dk-dns',ru?'DNS параллельно':'Parallel DNS');
  await section('dnsQueue');
  await save(page.locator('[data-act="qDel"]:visible').first());
  assert.deepEqual(saves,[{dns:{interceptLan:true,remote:'9.9.9.9',fallbacks:['1.1.1.1'],parallel:true}},
                          {dns:{interceptLan:true,remote:'9.9.9.9',fallbacks:[],parallel:false}}]);
  await section('tunnel');
  await toggle.waitFor();
  assert(await toggle.isDisabled());
  await section('');
  await show('.dk-chip',ok);
  state.now=await page.evaluate(()=>Date.now());
  await reconnect(page.locator('.dk-cc__acts [data-act="reconnect"]'));
  await show('.dk-chip',checking);
  assert.equal(reconnects,2);
  assert.equal(disconnected,false);
  await page.setViewportSize({width:390,height:844});
  await poll(false);
  await show('.hint__t',down);
  state.warnings=[{code:'vpn_unreachable',message:'VPN'},
    {code:'no_router_password',message:ru?
      'У роутера нет пароля. Любой в сети может открыть эту панель. Задайте пароль в разделе администрирования LuCI.':
      'The router has no password. Anyone on the network can open this panel. Set a password under Administration in LuCI.'}];
  state.now=await page.evaluate(()=>Date.now());
  sample={vpn:false,at:state.now};
  await page.reload();
  await show('.hint__t',down);
  assert.equal(await page.locator('#hb .hb').count(),2);
  await checkPhones();
  await page.clock.fastForward(1000);
  await poll(true);
  await show('.hint__t',ok);
  assert.equal(await page.locator('#hb .hb').count(),1,'only hide the outdated VPN warning');
  await poll(false);
  await show('.hint__t',down);
  assert.equal(await page.locator('#hb .hb').count(),2);
  await reconnect(page.getByRole('button',{name:retry,exact:true}));
  await show('.hint__t',down);
  assert.equal(reconnects,3);
  assert.equal(disconnected,false);
  state.warnings.push({code:'update_available',message:ru?'Есть обновление Bloom.':'A Bloom update is available.'});
  state.now=await page.evaluate(()=>Date.now());
  sample={vpn:false,at:state.now};
  await page.reload();
  await show('.hint__t',down);
  assert.equal(await page.locator('#hb .hb').count(),3);
  await checkPhones();
  await Promise.all([page.waitForResponse(r=>r.url()===origin+'/api/disconnect'),page.locator('.orb__btn').click()]);
  assert(disconnected,'the switch must disconnect a running but unreachable tunnel');
  const btn=page.locator('.orb__btn');
  const offLabel=ru?'Подключить':'Connect';
  const onLabel=ru?'Отключить':'Disconnect';
  await page.locator('.orb__btn[aria-label="'+offLabel+'"]:enabled').waitFor();
  assert.equal(stops,1);
  state.warnings=[];
  for(conflict of ['startup','changed','stuck','fast']){
    stops=0;
    state.connection={...state.connection,status:conflict==='fast'?'off':'connecting',since:null};
    await page.reload();
    if(conflict==='fast'){
      await page.locator('.orb__btn[aria-label="'+offLabel+'"]:enabled').waitFor();
      await Promise.all([page.waitForRequest(r=>r.url()===origin+'/api/connect'),btn.click()]);
    }
    await page.locator('.orb__btn[aria-label="'+onLabel+'"]:enabled').waitFor();
    await btn.click();
    if(conflict==='startup'||conflict==='fast'){
      await page.locator('.orb__btn[aria-label="'+offLabel+'"]:enabled').waitFor();
    }else{
      await show('.toast.is-warn',ru?'Отключение не подтверждено':'Disconnect not confirmed');
      assert.equal(await btn.getAttribute('aria-label'),onLabel);
    }
    assert.equal(stops,conflict==='changed'?1:2);
  }
  console.log(lang,'Manual off during startup, newer session, retry limit and rapid connect/stop OK');
  // The text can cross the column divider even when the page itself fits.
  Object.assign(state.subscriptions[0],{kind:'subscription',usage:{download:19750184101}});
  await page.reload();
  const stats=page.locator('.home .stats');
  await stats.waitFor();
  await page.evaluate(()=>document.fonts.ready);
  for(const width of [320,360,390,430]){
    await page.setViewportSize({width,height:844});
    const fits=await stats.evaluate(row=>{
      const [expiry,traffic]=[...row.querySelectorAll('strong')].map(node=>{
        const range=document.createRange();
        range.selectNodeContents(node);
        return range.getBoundingClientRect();
      });
      return expiry.width>0&&traffic.width>0&&expiry.left>=0&&expiry.right<traffic.left&&traffic.right<=innerWidth;
    });
    assert(fits,'Subscription values overlap or are clipped at '+width+'px');
  }
  console.log(lang,'Mobile subscription values fit both columns');
  console.log(lang,'VPN reachability and disconnect OK');
};

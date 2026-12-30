const assert = require('node:assert/strict');

// Keep the authenticated, packaged dashboard. Only the changing router data is simulated.
module.exports = async function checkHealth(page, lang, origin, shot) {
  const ru = lang === 'ru';
  const down = ru ? 'Сбой проверки VPN' : 'VPN check failed';
  const pending = ru ? 'Доступ через VPN не проверен' : 'VPN access unverified';
  const ok = ru ? 'Подключено' : 'Connected';
  const now = Date.now();
  const server = {key:'demo', name:'Lab', supported:true, ping:{state:'ok',ms:12}};
  const state = {
    now, activeSubscriptionId:'lab', subscriptions:[{id:'lab', name:'Test', kind:'single', serversCount:1}],
    connection:{status:'on', subscriptionId:'lab', serverKey:server.key, serverName:server.name, since:now-120000},
    warnings:[], exit:{ip:'192.0.2.7',countryCode:'NL'}, traffic:{}
  };
  let sample = null;
  let disconnected = false;
  await page.route(origin+'/api/**', route => {
    const path = new URL(route.request().url()).pathname;
    switch(path) {
      case '/api/state': return route.fulfill({json:state});
      case '/api/subscriptions/lab/servers': return route.fulfill({json:{servers:[server],auto:false,selectedKey:'demo'}});
      case '/api/netprobe': return route.fulfill({json:{last:sample && {sample}}});
      case '/api/disconnect':
        assert.equal(route.request().method(),'POST');
        disconnected = true;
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
  assert.equal(await page.locator('.result__ok').count(),0);
  await shot('health-mobile');
  await poll(true,100000);
  await show('.hint__t',pending);
  await poll(true);
  await show('.result__text',state.exit.ip);
  await poll(false);
  await show('.hint__t',down);
  await Promise.all([page.waitForResponse(r=>r.url()===origin+'/api/disconnect'),page.locator('.orb__btn').click()]);
  assert(disconnected,'the switch must disconnect a running but unreachable tunnel');
  console.log(lang,'VPN reachability and disconnect OK');
};

// Optional extension of lan.py. The app, provider and browser share only the lab network.
const assert = require('node:assert/strict');
const path = require('node:path');
const { createInterface } = require('node:readline');
const { chromium } = require('playwright-core');

async function run() {
  const input = createInterface({ input: process.stdin })[Symbol.asyncIterator]();
  const { key, feed } = JSON.parse((await input.next()).value);
  const origin = 'http://127.0.0.1:8765';
  const b = await chromium.launch({
    executablePath: process.env.BLOOM_TEST_BROWSER,
    chromiumSandbox: true,
    args: ['--disable-background-networking', '--no-first-run'],
  });
  try {
    const p = await b.newPage({
      locale: 'ru-RU',
      viewport: { width: 1380, height: 890 },
      reducedMotion: 'reduce',
    });
    const errors = [];
    p.on('pageerror', (e) => errors.push(e.name));
    await p.route('**/*', (route) => {
      if (new URL(route.request().url()).origin === origin) return route.continue();
      errors.push('off-site request');
      return route.abort();
    });
    const click = (id) => p.locator('#' + id).click();
    const wait = (txt) => p.getByText(txt, { exact: false }).first().waitFor();
    const shot = async (label) => {
      assert(await p.evaluate(() => document.documentElement.scrollWidth <= innerWidth), 'layout ' + label);
      if (process.env.BLOOM_TEST_SHOTS)
        await p.screenshot({
          path: path.join(process.env.BLOOM_TEST_SHOTS, label + '.png'),
          fullPage: !label.startsWith('schedule-') && !label.startsWith('routing-warning-'),
        });
    };
    p.setDefaultTimeout(10500);
    await p.goto(origin);
    await p.locator('#key').fill(key);
    await p.locator('#login button').click();
    await click('subscription');
    await p.locator('#link').fill(feed);
    await click('save');
    await wait('Добавлено — 3');
    await click('scheduleBtn');
    assert(!(await p.locator('#scheduleEnabled').isChecked()));
    assert.match(await p.locator('#sourceSchedules').textContent(), /Провайдер · 6 ч/);
    await click('scheduleEnabled');
    await shot('schedule-ru');
    await click('scheduleSave');
    await wait('Следующая проверка');
    await p.locator('#filter').selectOption('manual');
    await p.locator('#noMatch').waitFor();
    await p.locator('#filter').selectOption({ index: 2 });
    assert.equal(await p.locator('#serverList .entry').count(), 3);
    assert(
      await p.evaluate(
        ([key, feed]) =>
          ![document.body.textContent, JSON.stringify(sessionStorage), JSON.stringify(localStorage)].some(
            (x) =>
              x.includes(key) || x.includes(feed) || x.includes('/feed/private') || x.includes('&pbk='),
          ),
        [key, feed],
      ),
    );
    await click('powerBtn');
    await wait('Маршруты активны');
    await wait('Защита при запуске включена');
    console.log('conflict');
    assert.equal((await input.next()).value, 'reserved');
    await click('checkBtn');
    await wait('Защита сети не подтверждена');
    await wait('Настроенный DNS');
    assert.equal(await p.locator('#status').textContent(), 'Защита сети не подтверждена');
    assert(!(await p.locator('#dnsHint').textContent()).includes('проходят через VPN'));
    assert(!(await p.locator('body').evaluate((node) => node.classList.contains('running'))));
    await shot('routing-warning-ru');
    await click('en');
    await wait('LAN protection unverified');
    await wait('Configured DNS');
    assert(!(await p.locator('#routing').textContent()).includes('DNS over VLESS'));
    await shot('routing-warning-en');
    await p.setViewportSize({ width: 320, height: 780 });
    await shot('routing-warning-small');
    await p.setViewportSize({ width: 1380, height: 890 });
    await click('ru');
    console.log('verified');
    assert.equal((await input.next()).value, 'released');
    await click('checkBtn');
    await wait('Маршруты активны');
    await wait('Получен ответ по HTTPS');
    await wait('DNS через VLESS');
    assert(!(await p.locator('body').evaluate((node) => node.classList.contains('route-warning'))));
    await click('changeDNS');
    await p.locator('#dnsBackups').fill('198.51.100.53');
    await p.locator('#dnsForm [type=submit]').click();
    await wait('Проверьте IPv4');
    await p.locator('#dnsBackups').fill('198.51.100.54');
    await click('dnsParallel');
    await p.locator('#dnsForm [type=submit]').click();
    await wait('Настройки DNS сохранены.');
    await wait('Два одновременно');
    await click('reconnect');
    await wait('Соединение запущено заново');
    await p.locator('#serverList .entry').last().locator('.serverPrefs').click();
    await click('hideServer');
    await wait('Сервер скрыт.');
    await p.locator('#sourceList .choose').click();
    await wait('Подписка обновлена.');
    assert.equal(await p.locator('#serverList .entry').count(), 2);
    await p.locator('.showHidden').click();
    await wait('Обновите подписку, чтобы вернуть');
    await p.locator('#sourceList .choose').click();
    await wait('Подписка обновлена.');
    assert.equal(await p.locator('#serverList .entry').count(), 3);
    await p.locator('#serverList .entry').filter({ hasText: 'Lab-REALITY' }).locator('.choose').click();
    await p.locator('#name').filter({ hasText: 'Lab-REALITY' }).waitFor();
    await click('toggleRules');
    await p.locator('#ruleTarget').fill('ads.example.org');
    await p.locator('#ruleAction').selectOption('block');
    await click('addRule');
    await click('applyRules');
    await wait('Правила сохранены.');
    await p.locator('#region').selectOption('russia');
    await click('applyRules');
    await click('proceed');
    await wait('Профиль и правила сохранены.');
    assert.match(await p.locator('#summary').textContent(), /напрямую/);
    await click('auto');
    await p.waitForFunction(
      () =>
        document.querySelector('#auto:checked:enabled') &&
        document.querySelector('#recover:checked:disabled'),
    );
    await wait('HTTPS работает');
    await click('checkBtn');
    await wait('Получен ответ по HTTPS');
    assert(await p.locator('#sourceList .trash').isDisabled());
    await shot('lan-ru');
    await click('en');
    await wait('Startup protection is on');
    await shot('lan-en');
    await click('scheduleBtn');
    assert(await p.locator('#scheduleEnabled').isChecked());
    await shot('schedule-en');
    await p.setViewportSize({ width: 320, height: 780 });
    assert(await p.locator('#scheduleDialog').evaluate((el) => el.scrollWidth <= el.clientWidth));
    await p.locator('#sourceSchedules select').selectOption('-1');
    await click('scheduleSave');
    await wait('Manual only');
    await shot('lan-en-small');
    await click('changeDNS');
    await shot('lan-en-dns');
    await p.locator('#dnsForm [data-close]').click();
    await click('auto');
    await p.waitForFunction(() => document.querySelector('#recover:checked:enabled'));
    await click('recover');
    await p.waitForFunction(() => document.querySelector('#recover:enabled:not(:checked)'));
    console.log('crash');
    assert.equal((await input.next()).value, 'stopped');
    await p.reload();
    await wait('Forwarding blocked');
    await shot('lan-guard');
    await click('releaseGuard');
    await click('dismiss');
    await click('releaseGuard');
    await click('proceed');
    await wait('Routing off');
    await wait('Startup protection activates');
    await p.locator('#sourceList .trash').click();
    await click('proceed');
    await p.locator('#link').waitFor();
    await click('logout');
    await p.locator('#key').waitFor();
    assert.deepEqual(errors, []);
    console.log('passed');
  } finally {
    await b.close();
  }
}
run().catch((e) => {
  console.error(e.message.slice(0, 320));
  process.exitCode = 1;
});

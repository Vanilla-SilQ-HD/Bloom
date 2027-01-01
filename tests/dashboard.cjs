// Connect to a private, disposable Bloom process. No subscription or live server is needed.
const { spawn } = require('node:child_process');
const path = require('node:path');
const assert = require('node:assert/strict');
const { randomUUID } = require('node:crypto');
const { readFile } = require('node:fs/promises');
const { chromium } = require('playwright-core');

async function exercise(url, key, shots) {
  const b = await chromium.launch({
    executablePath:
      process.env.BLOOM_TEST_BROWSER ||
      (process.platform === 'win32'
        ? 'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe'
        : '/usr/bin/google-chrome'),
    chromiumSandbox: true,
    args: ['--disable-background-networking', '--no-first-run'],
  });
  try {
    const p = await b.newPage({
      viewport: { width: 1380, height: 890 },
      locale: 'ru-RU',
      reducedMotion: 'reduce',
    });
    const errors = [];
    p.on('pageerror', (e) => errors.push(e.name));
    p.on('console', (m) => {
      if (m.text().includes('Content Security Policy')) errors.push('CSP');
    });
    await p.route('**/*', (route) => {
      if (new URL(route.request().url()).origin === url) return route.continue();
      errors.push('off-site request to ' + new URL(route.request().url()).origin);
      return route.abort();
    });
    p.setDefaultTimeout(7500);
    const get = (s) => p.locator('#' + s),
      click = (s) => get(s).click();
    const layout = async (label) => {
      assert(
        await p.evaluate(() => document.documentElement.scrollWidth <= innerWidth),
        'overflow at ' + label,
      );
      if (shots)
        await p.screenshot({
          path: path.join(shots, label + '.png'),
          fullPage: !label.startsWith('migration-'),
        });
    };
    await p.goto(url);
    const messages = await p.evaluate(() => words);
    const ru = Object.keys(messages.ru).sort();
    assert.deepEqual(Object.keys(messages.en).sort(), ru, 'RU/EN labels');
    const slots = (text) => (text.match(/\{[\w]+\}/g) || []).sort();
    for (const id of ru) {
      assert(messages.ru[id].trim() && messages.en[id].trim(), id);
      assert.deepEqual(slots(messages.ru[id]), slots(messages.en[id]), id);
    }
    const labels = await p.locator('[data-i]').evaluateAll((nodes) => nodes.map((el) => el.dataset.i));
    for (const id of labels) assert(ru.includes(id), id);
    console.log(ru.length, 'RU/EN messages and placeholders matched');
    assert(
      await p.evaluate(() => {
        const ids = [...document.querySelectorAll('[id]')].map((e) => e.id);
        return new Set(ids).size === ids.length;
      }),
    );
    await layout('login');
    await get('key').fill('bad');
    await p.locator('#login button').click();
    await p.getByText('Неверный ключ.', { exact: false }).waitFor();
    await get('key').fill(key);
    await p.locator('#login button').click();
    await get('link').waitFor();
    await layout('empty');
    await click('subscription');
    await get('link').fill('https://127.0.0.1:8080/private-url');
    await click('save');
    await p.getByText('Нужен публичный HTTPS-адрес', { exact: false }).waitFor();
    assert.equal(await get('link').inputValue(), '');
    await click('single');
    const id = randomUUID();
    const paste = (field, raw) =>
      get(field).evaluate((input, value) => {
        input.select();
        const clipboardData = new DataTransfer();
        clipboardData.setData('text/plain', value);
        return !input.dispatchEvent(new ClipboardEvent('paste', { clipboardData, cancelable: true }));
      }, raw);
    const link =
      'vless://' +
      id +
      '@127.0.0.1:28443?type=tcp&encryption=none&security=tls&sni=gateway.test#Greenhouse%20%2F%2001';
    const legacyKey = 'vless|127.0.0.1|28443|' + id + '|tcp|gateway.test||||Greenhouse / 01';
    const legacy = Buffer.concat([
      Buffer.from('BLOOMRB1\0'),
      Buffer.from(
        JSON.stringify({
          app: '0.2.6',
          version: 1,
          format: 'bloom-router-backup',
          files: {
            'subscriptions.json': [
              {
                id: 'old',
                kind: 'single',
                servers: [{ rawLink: link }],
                favoriteServerKeys: [legacyKey],
                customServerNames: { [legacyKey]: 'Nord' },
              },
              {
                id: 'cached',
                kind: 'remote',
                url: 'https://feed.example.org/private-token',
                updateIntervalHours: 3,
                providerIntervalHours: 6,
                servers: [
                  {
                    rawLink: link
                      .replace('28443', '28444')
                      .replace('type=tcp', 'type=ws&path=%2Fstream-key'),
                  },
                  { rawLink: link.replace('type=tcp', 'type=unknown') },
                ],
              },
            ],
            'selection.json': { subscriptionId: 'missing', wantOn: true },
            'routing.json': { profileId: 'russia', userDirect: ['unused.test'] },
            'settings.json': {
              autoConnect: true,
              language: 'ru',
              password: 'private-panel-value',
              dns: { remote: '9.9.9.9', fallbacks: ['1.1.1.1'] },
            },
          },
        }),
      ),
    ]);
    const chooseLegacy = (buffer) =>
      get('legacyFile').setInputFiles({
        name: 'old.bloombackup',
        mimeType: 'application/octet-stream',
        buffer,
      });
    await click('migrateBtn');
    await chooseLegacy(Buffer.alloc(96));
    await click('legacySubmit');
    await get('legacyError').filter({ hasText: 'без пароля' }).waitFor();
    await chooseLegacy(legacy);
    await click('legacySubmit');
    await get('legacyReview').waitFor();
    assert(await get('legacySubmit').isDisabled());
    assert.match(await get('legacyWarnings').textContent(), /прямых исключений — 1/);
    assert.match(await get('legacyWarnings').textContent(), /Несовместимый транспорт — 1/);
    assert(!(await get('legacyCounts').textContent()).includes('unused.test'));
    assert((await get('legacyCounts').textContent()).includes('9.9.9.9, 1.1.1.1'));
    await layout('migration-ru');
    await click('legacyCancel');
    assert.equal(await p.locator('#serverList .entry').count(), 0);
    await click('en');
    await click('migrateBtn');
    await chooseLegacy(legacy);
    await click('legacyDirect');
    await click('legacySubmit');
    await get('legacyReview').waitFor();
    assert.match(await get('legacyResult').textContent(), /Direct rules · 1/);
    assert.match(await get('legacyWarnings').textContent(), /Incompatible transport — 1/);
    assert((await get('legacyCounts').textContent()).includes('unused.test'));
    await layout('migration-en');
    await p.setViewportSize({ width: 320, height: 640 });
    assert(await get('legacyDialog').evaluate((el) => el.scrollWidth <= el.clientWidth));
    await click('legacyCancel');
    await p.setViewportSize({ width: 1380, height: 890 });
    await click('ru');
    await click('migrateBtn');
    await chooseLegacy(legacy);
    await click('legacySubmit');
    await get('legacyReview').waitFor();
    await click('acceptPartial');
    await click('legacySubmit');
    await get('selectNotice').waitFor();
    assert(await get('powerBtn').isDisabled());
    assert(await get('migrateBtn').isHidden());
    await p.locator('#serverList .choose').first().click();
    await get('name').filter({ hasText: 'Nord' }).waitFor();
    assert(await p.locator('.favorite[aria-pressed=true]').isVisible());
    assert.equal(await p.locator('#legacyFile').inputValue(), '');
    assert(!(await p.locator('body').textContent()).includes('private-panel-value'));
    assert(!(await p.locator('body').textContent()).includes('private-token'));
    assert(!(await p.locator('body').textContent()).includes('stream-key'));
    assert.match(await get('sourceList').textContent(), /Несовместимый транспорт — 1/);
    await click('scheduleBtn');
    assert(!(await get('scheduleEnabled').isChecked()));
    const interval = p.locator('#sourceSchedules select');
    assert.equal(await interval.inputValue(), '3');
    await click('scheduleEnabled');
    await get('scheduleHours').selectOption('24');
    await interval.selectOption('-1');
    await click('scheduleSave');
    await get('planStatus').filter({ hasText: '24 ч' }).waitFor();
    await get('sourceList').filter({ hasText: 'Только вручную' }).waitFor();
    await click('scheduleBtn');
    assert.equal(await interval.inputValue(), '-1');
    await p.locator('#scheduleForm [data-close]').click();
    await p.locator('#sourceList .trash').click();
    await click('proceed');
    await get('feeds').waitFor({ state: 'hidden' });
    await click('clear');
    await click('proceed');
    await get('link').waitFor();
    await get('link').fill(link.replace('security=tls', 'security=none'));
    await p.locator('#import .submit').click();
    await p.getByText('Нужна ссылка', { exact: false }).waitFor();
    assert(await paste('link', link + '\n' + link));
    await get('notice').filter({ hasText: 'Скопировано несколько строк' }).waitFor();
    assert(await paste('link', link + 'x'.repeat(4096)));
    await get('notice').filter({ hasText: '4096 байт' }).waitFor();
    assert.equal(await get('link').inputValue(), '');
    await get('link').fill(link);
    await p.locator('#import .submit').click();
    await get('saved').waitFor();
    await click('addServer');
    await click('list');
    const reality =
      'vless://' +
      id +
      '@edge.test:443?security=reality&sni=site.test&sid=04aa&fp=chrome&flow=xtls-rprx-vision&pbk=KQpbt6A1Zguxnq6a-7FaSE7VnBX-1H4_ubEKtsneH1w#Helsinki%20%2F%2002';
    const third = link
      .replace('127.0.0.1:28443', 'relay.test:8443')
      .replace('type=tcp', 'type=xhttp&path=%2Fstream-key&mode=stream-up')
      .replace('Greenhouse%20%2F%2001', 'Amsterdam%20%2F%2003');
    assert(await paste('bulk', (third + '\r\n').repeat(24)));
    assert.equal(await get('bulk').inputValue(), (third + '\n').repeat(24));
    assert(await paste('bulk', 'x'.repeat(524289)));
    await get('notice').filter({ hasText: '512 КиБ' }).waitFor();
    assert.equal(await get('bulk').inputValue(), (third + '\n').repeat(24));
    await get('bulk').fill(['ss://unsupported', link.replace('type=tcp', 'type=ws&mode=gun')].join('\n'));
    await click('save');
    await get('skipSummary').filter({ hasText: 'Несовместимый транспорт — 1' }).waitFor();
    assert.equal(await p.locator('#serverList .entry').count(), 1);
    await get('bulk').fill([reality, third, link, 'ss://unsupported'].join('\n'));
    await click('save');
    await p.getByText('Добавлено — 2. Пропущено — 2.', { exact: true }).waitFor();
    assert.match(await get('skipSummary').textContent(), /Другой протокол — 1 · Повторы — 1/);
    assert(!(await p.locator('body').textContent()).includes('stream-key'));
    await get('transportFilter').selectOption('xhttp');
    assert.equal(await p.locator('#serverList .entry').count(), 1);
    assert.match(await get('serverList').textContent(), /XHTTP · TLS/);
    await get('search').fill('Helsinki');
    await get('noMatch').waitFor();
    await get('transportFilter').selectOption('');
    await get('search').fill('stream-up');
    assert.equal(await p.locator('#serverList .entry').count(), 1);
    await get('search').fill('');
    assert.equal(await get('bulk').inputValue(), '');
    assert.equal(await get('name').textContent(), 'Helsinki / 02');
    await get('search').fill('missing.test');
    await get('noMatch').waitFor();
    await get('search').fill('relay');
    assert.equal(await p.locator('#serverList .entry').count(), 1);
    await get('search').fill('');
    await p.locator('#serverList .entry.current .favorite').click();
    await get('filter').selectOption('favorites');
    assert.equal(await p.locator('#serverList .entry').count(), 1);
    await p.locator('#serverList .serverPrefs').click();
    await get('nickname').fill('Focus');
    await p.locator('#serverForm [type=submit]').click();
    await get('name').filter({ hasText: 'Focus' }).waitFor();
    await p.locator('#serverList .serverPrefs').click();
    await get('nickname').fill('');
    await p.locator('#serverForm [type=submit]').click();
    await get('name').filter({ hasText: 'Helsinki' }).waitFor();
    await get('filter').selectOption('');
    await click('powerBtn');
    await p.getByText('Прокси готов', { exact: true }).waitFor();
    await click('reconnect');
    await get('notice').filter({ hasText: 'Соединение запущено заново' }).waitFor();
    const selectServer = async (name) => {
      await p.locator('#serverList .entry').filter({ hasText: name }).locator('.choose').click();
      await get('name').filter({ hasText: name }).waitFor();
    };
    await selectServer('Greenhouse');
    await selectServer('Helsinki');
    await p.reload();
    await p.getByText('Прокси готов', { exact: true }).waitFor();
    assert.equal(await p.locator('#serverList .entry').count(), 3);
    assert(await get('auto').isDisabled());
    assert(await get('restore').isDisabled());
    assert(await get('recover').isChecked());
    await click('recover');
    await p.waitForFunction(() => document.querySelector('#recover:not(:checked):enabled'));
    await click('recover');
    await p.waitForFunction(() => document.querySelector('#recover:checked:enabled'));
    await click('toggleRules');
    assert.equal(await get('region').inputValue(), 'vpn');
    await get('region').selectOption('lists-only');
    await click('applyRules');
    await get('vpnListError').filter({ hasText: 'хотя бы один адрес' }).waitFor();
    const pasteList = (raw) => paste('vpnList', raw);
    const fullList = Array.from({ length: 4096 }, (_, i) => 'host' + i + '.test').join('\n') + '\n';
    assert(await pasteList(fullList.replaceAll('\n', '\r\n')));
    assert.equal(await get('vpnList').inputValue(), fullList);
    assert.equal(await get('vpnListCount').textContent(), '4096');
    for (const raw of [
      fullList + 'extra.test',
      ('x'.repeat(60) + '.org\n').repeat(4050),
      'я'.repeat(131073),
    ]) {
      assert(await pasteList(raw));
      await get('vpnListError').filter({ hasText: '4096' }).waitFor();
      assert.equal(await get('vpnList').inputValue(), fullList);
      assert(await get('confirm').isHidden());
    }
    await get('vpnList').evaluate((field) => {
      field.value = 'example.org\n'.repeat(4097);
      field.dispatchEvent(new Event('input'));
    });
    await click('applyRules');
    await get('vpnListError').filter({ hasText: '4096' }).waitFor();
    await get('vpnList').evaluate((field) => {
      field.value = '';
    });
    await get('vpnList').fill('https://bad.test');
    assert(await get('vpnListError').isHidden());
    await click('applyRules');
    await click('proceed');
    await get('vpnListError').filter({ hasText: 'Проверьте адреса' }).waitFor();
    assert.equal(await get('vpnList').getAttribute('aria-invalid'), 'true');
    await click('discardRules');
    assert.equal(await get('region').inputValue(), 'vpn');
    const addRule = async (kind, target, action) => {
      await get('ruleKind').selectOption(kind);
      await get('ruleTarget').fill(target);
      await get('ruleAction').selectOption(action);
      await click('addRule');
    };
    const rows = p.locator('.policyRow');
    await addRule('domain', 'Example.ORG.', 'block');
    await addRule('ip', '198.51.100.0/24', 'vpn');
    await addRule('device', '192.168.1.25', 'direct');
    await rows.first().locator('.down').click();
    await rows.last().locator('.up').click();
    await rows.nth(1).locator('.edit').click();
    await get('ruleTarget').fill('192.168.1.28');
    await click('addRule');
    await click('applyRules');
    await click('dismiss');
    assert(await get('applyRules').isVisible());
    await click('applyRules');
    await click('proceed');
    await p.getByText('Правила сохранены.').waitFor();
    await p.reload();
    await click('toggleRules');
    assert(await get('recover').isChecked());
    assert.deepEqual(await rows.locator('b').allTextContents(), [
      '198.51.100.0/24',
      '192.168.1.28',
      'example.org',
    ]);
    await addRule('domain', 'EXAMPLE.org', 'vpn');
    await click('applyRules');
    await click('proceed');
    await p.getByText('Такое условие уже есть.', { exact: false }).waitFor();
    await click('discardRules');
    assert.equal(await rows.count(), 3);
    await get('region').selectOption('russia-noads');
    if (await get('vpnList').isHidden()) await p.locator('#listBox summary').click();
    await get('vpnList').fill('*.keep.ru\n192.0.2.0/24\nKEEP.ru');
    await click('applyRules');
    await click('dismiss');
    assert.match(await get('activeRegion').textContent(), /Всё через VPN/);
    await click('applyRules');
    await click('proceed');
    await get('activeRegion').filter({ hasText: 'без рекламы' }).waitFor();
    assert.equal(await get('vpnList').inputValue(), 'keep.ru\n192.0.2.0/24');
    await layout('desktop-ru');
    assert.match(await get('appVersion').textContent(), /^\d+\.\d+\.\d+/);
    assert(await get('autoUpdate').isHidden());
    const pass = randomUUID();
    await click('exportBackup');
    await get('backupPass').fill(pass);
    await get('repeatPass').fill(pass + 'x');
    await click('backupSubmit');
    await get('backupError').filter({ hasText: 'Пароли не совпадают' }).waitFor();
    await get('repeatPass').fill(pass);
    const [download] = await Promise.all([p.waitForEvent('download'), click('backupSubmit')]);
    assert.match(download.suggestedFilename(), /\.bloom$/);
    const backup = await readFile(await download.path());
    assert(
      !backup.includes(id) &&
        !backup.includes(pass) &&
        !backup.includes('example.org') &&
        !backup.includes('stream-key'),
    );
    const chooseFile = (buffer) =>
      get('backupFile').setInputFiles({
        name: 'copy.bloom',
        mimeType: 'application/octet-stream',
        buffer,
      });
    await get('backupDialog').waitFor({ state: 'hidden' });
    await click('checkBtn');
    await p.getByText('SOCKS5 отвечает.', { exact: false }).waitFor();
    await click('en');
    await p.reload();
    await p.getByText('Proxy ready', { exact: true }).waitFor();
    await click('toggleRules');
    assert.equal(await get('region').inputValue(), 'russia-noads');
    assert.match(await get('regionHint').textContent(), /ads and trackers/);
    assert.equal(
      await rows
        .locator('.protocol')
        .allTextContents()
        .then((x) => x.join(',')),
      'Use VPN,Direct,Block',
    );
    await layout('desktop-en');
    await p.setViewportSize({ width: 390, height: 844 });
    await layout('mobile-en');
    await click('importBackup');
    const damaged = Buffer.from(backup);
    damaged[damaged.length - 1] ^= 1;
    await chooseFile(damaged);
    await get('backupPass').fill(pass);
    await click('backupSubmit');
    await get('backupError').filter({ hasText: 'damaged file' }).waitFor();
    await chooseFile(backup);
    await click('backupSubmit');
    await get('backupReview').waitFor();
    assert.match(await get('backupHelp').textContent(), /Direct rules · 1/);
    await layout('backup-en');
    assert(await get('restoreRegion').isVisible());
    await click('restoreRegion');
    await click('backupSubmit');
    await get('backupError').filter({ hasText: 'Disconnect the VPN' }).waitFor();
    await click('backupCancel');
    await click('ru');
    await p.setViewportSize({ width: 320, height: 714 });
    await layout('mobile-ru');
    for (let i = 0; i < 3; i++) await rows.last().locator('.remove').click();
    await get('region').selectOption('vpn');
    if (await get('vpnList').isHidden()) await p.locator('#listBox summary').click();
    await get('vpnList').fill('');
    await click('applyRules');
    await p.getByText('Правила сохранены.').waitFor();
    assert.equal(await rows.count(), 0);
    await click('powerBtn');
    await get('edit').waitFor();
    await click('importBackup');
    await chooseFile(backup);
    await get('backupPass').fill(pass + 'x');
    await click('backupSubmit');
    await get('backupError').filter({ hasText: 'Неверный пароль' }).waitFor();
    assert.equal(await rows.count(), 0);
    await get('backupPass').fill(pass);
    await click('backupSubmit');
    await get('backupReview').waitFor();
    assert.match(await get('backupHelp').textContent(), /Правила — 3/);
    await layout('backup-ru');
    assert(!(await get('restoreRegion').isChecked()));
    await click('restoreRegion');
    await click('backupSubmit');
    await p.getByText('Настройки восстановлены.', { exact: false }).waitFor();
    assert.equal(await get('region').inputValue(), 'russia-noads');
    assert.equal(await get('vpnListCount').textContent(), '2');
    assert.match(await get('serverList').textContent(), /XHTTP · TLS/);
    assert.equal(await rows.count(), 3);
    await p.waitForFunction(() => !document.querySelector('#backupPass').value);
    await click('edit');
    await click('cancel');
    await click('edit');
    await get('link').fill(reality.replace('Helsinki', 'Turku'));
    await click('save');
    await get('name').filter({ hasText: 'Turku' }).waitFor();
    await click('clear');
    await click('dismiss');
    assert.equal(await p.locator('#serverList .entry').count(), 3);
    for (let n = 3; n > 0; n--) {
      await click('clear');
      await click('proceed');
      await p.waitForFunction(
        (count) => document.querySelectorAll('#serverList .entry').length === count,
        n - 1,
      );
    }
    await get('link').waitFor();
    await click('list');
    const mixed = [
      link,
      reality,
      third,
      link
        .replace('type=tcp', 'type=grpc&serviceName=private-service&mode=multi')
        .replace('Greenhouse%20%2F%2001', 'Stockholm'),
      link.replace('type=tcp', 'type=ws&path=%2Fstream-key').replace('Greenhouse%20%2F%2001', 'Frankfurt'),
      link
        .replace('type=tcp', 'type=httpupgrade&host=private-origin.test')
        .replace('Greenhouse%20%2F%2001', 'Oslo'),
      link,
      link.replace('type=tcp', 'type=unsupported'),
      link.replace('security=tls', 'security=none'),
    ];
    await get('bulk').fill(Buffer.from(mixed.join('\n')).toString('base64'));
    await click('save');
    await get('saved').waitFor();
    assert.equal(await p.locator('#serverList .entry').count(), 6);
    assert.equal(await get('transportFilter').locator('option').count(), 6);
    await p.setViewportSize({ width: 1380, height: 890 });
    for (const lang of ['ru', 'en']) {
      await click(lang);
      await get('skipSummary')
        .filter({ hasText: lang === 'ru' ? 'Повторы — 1' : 'Duplicates — 1' })
        .waitFor();
      if (shots) {
        const clip = await p.evaluate(() => {
          const a = document.querySelector('#notice').getBoundingClientRect();
          const b = document.querySelector('#library').getBoundingClientRect();
          return {
            x: a.left - 18,
            y: a.top + window.scrollY - 18,
            width: a.width + 36,
            height: b.bottom - a.top + 36,
          };
        });
        await p.screenshot({ path: path.join(shots, 'transports-' + lang + '.png'), clip, fullPage: true });
      }
    }
    await get('transportFilter').selectOption('grpc');
    await p.locator('#serverList .entry .choose').click();
    await get('protocol').filter({ hasText: 'gRPC · TLS · multi' }).waitFor();
    await p.setViewportSize({ width: 320, height: 640 });
    await get('transportFilter').selectOption('');
    await layout('transports-mobile');
    await get('search').fill('websocket');
    assert.equal(await p.locator('#serverList .entry').count(), 1);
    for (const secret of ['private-origin.test', 'private-service', 'stream-key'])
      assert(!(await p.locator('body').textContent()).includes(secret));
    await click('ru');
    await click('logout');
    await get('key').waitFor();
    const secrets = await p.evaluate(
      ([id, key]) =>
        [document.body.textContent, JSON.stringify(sessionStorage), JSON.stringify(localStorage)].some(
          (x) => x.includes(id) || x.includes(key),
        ),
      [id, key],
    );
    assert(!secrets);
    assert.deepEqual(errors, []);
    console.log(
      'Passed sign-in, 0.2.x import, filters, skip reasons, 5 transports, TLS/REALITY, SOCKS5, reconnect, encrypted backup, restore, RU/EN, three widths and sign-out',
    );
  } finally {
    await b.close();
  }
}

async function main() {
  const engine = process.env.BLOOM_TEST_XRAY;
  assert(engine && path.isAbsolute(engine), 'Set BLOOM_TEST_XRAY to an absolute Xray path');
  const app = path.resolve(
    __dirname,
    '../dist',
    process.platform === 'win32' ? 'bloom-next-windows-x86_64.exe' : 'bloom-next-linux-x86_64',
  );
  const child = spawn(app, ['-port', '28562', '-socks', '28561', '-xray', engine], {
    windowsHide: true,
    stdio: ['ignore', 'pipe', 'inherit'],
  });
  try {
    const key = await new Promise((ok, bad) => {
      let data = '';
      const timer = setTimeout(() => bad(new Error('startup timed out')), 10000);
      child.on('error', bad);
      child.once('exit', () => {
        clearTimeout(timer);
        bad(new Error('Bloom exited'));
      });
      child.stdout.on('data', (d) => {
        data += d;
        const m = data.match(/Access key\s+([a-zA-Z0-9_-]{32})/);
        if (m) {
          clearTimeout(timer);
          ok(m[1]);
        }
      });
    });
    await exercise('http://127.0.0.1:28562', key, process.env.BLOOM_TEST_SHOTS);
  } finally {
    child.kill('SIGTERM');
  }
}
module.exports = exercise;
if (require.main === module)
  main().catch((e) => {
    console.error(
      e.message.slice(0, 320),
      e.stack
        ?.split('\n')
        .filter((l) => l.includes('dashboard.cjs:'))
        .slice(-2)
        .join('\n'),
    );
    process.exitCode = 1;
  });

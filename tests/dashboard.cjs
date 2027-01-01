// Connect to a private, disposable Bloom process. No subscription or live server is needed.
const { spawn } = require('node:child_process');
const path = require('node:path');
const assert = require('node:assert/strict');
const { randomUUID } = require('node:crypto');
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
      if (shots) await p.screenshot({ path: path.join(shots, label + '.png'), fullPage: true });
    };
    await p.goto(url);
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
    const id = randomUUID();
    const link =
      'vless://' +
      id +
      '@127.0.0.1:28443?type=tcp&encryption=none&security=tls&sni=gateway.test#Greenhouse%20%2F%2001';
    await get('link').fill(link.replace('security=tls', 'security=none'));
    await p.locator('#import .submit').click();
    await p.getByText('Нужна ссылка', { exact: false }).waitFor();
    await get('link').fill(link);
    await p.locator('#import .submit').click();
    await get('saved').waitFor();
    await click('powerBtn');
    await p.getByText('Прокси готов', { exact: true }).waitFor();
    await layout('desktop-ru');
    await click('checkBtn');
    await p.getByText('SOCKS5 отвечает.', { exact: false }).waitFor();
    await click('en');
    await p.reload();
    await p.getByText('Proxy ready', { exact: true }).waitFor();
    await layout('desktop-en');
    await p.setViewportSize({ width: 390, height: 844 });
    await layout('mobile-en');
    await click('ru');
    await p.setViewportSize({ width: 320, height: 714 });
    await layout('mobile-ru');
    await click('powerBtn');
    await get('edit').waitFor();
    await click('edit');
    await click('cancel');
    await click('clear');
    await get('link').waitFor();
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
      'Passed sign-in, profile import, real Xray, SOCKS5 handshake, RU/EN, three widths, disconnect and sign-out',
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
    console.error(e.message.slice(0, 320));
    process.exitCode = 1;
  });

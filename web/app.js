'use strict';
const $ = (id) => document.getElementById(id);
const words = {
  ru: {
    logout: 'Выйти',
    local: 'Только на этом устройстве',
    login: 'Панель управления',
    title: 'Локальный прокси',
    intro: 'Подключайте отдельные приложения через SOCKS5. Маршруты устройства останутся прежними.',
    signIn: 'Вход в Bloom',
    keyHint: 'Скопируйте ключ из строки Access key в терминале, где вы запустили Bloom.',
    access: 'Ключ доступа',
    enter: 'Войти',
    profile: 'Профиль',
    edit: 'Изменить',
    server: 'Сервер',
    protocol: 'Протокол',
    clear: 'Удалить профиль',
    cancel: 'Отмена',
    save: 'Применить профиль',
    importHint: 'Поддерживается один сервер VLESS с TCP и TLS. Вставьте ссылку на сервер целиком.',
    link: 'Ссылка VLESS',
    memory: 'Профиль хранится в памяти до остановки Bloom.',
    diagnostics: 'Диагностика',
    check: 'Проверить',
    engine: 'Ядро Xray',
    listener: 'Прокси SOCKS5',
    path: 'HTTPS через прокси',
    configured: 'Путь задан',
    missing: 'Нет пути',
    ready: 'Готов',
    inactive: 'Выключен',
    failed: 'Ошибка',
    pending: 'Нет проверки',
    unset: 'Адрес не задан',
    response: 'Сервер ответил',
    uptime: 'Время работы',
    copy: 'Скопировать адрес',
    copied: 'Адрес скопирован.',
    start: 'Подключить',
    stop: 'Отключить',
    loading: 'Подождите…',
    add: 'Нет профиля',
    off: 'Выключен',
    on: 'Прокси готов',
    addHint: 'Добавьте профиль, чтобы настроить локальное подключение.',
    offHint: 'Запустите прокси, затем укажите его адрес в настройках приложения.',
    onHint: 'В приложении выберите SOCKS5 и укажите адрес ниже. Включите DNS через прокси.',
    stoppedHint: 'При запуске задайте путь к Xray с помощью параметра -xray.',
    probeHint: 'Кнопка «Проверить» запросит {host} по HTTPS через прокси.',
    noProbe:
      'Проверяется только локальный порт SOCKS5. Для проверки внешнего соединения задайте -probe-url при запуске Bloom.',
    okLocal: 'SOCKS5 отвечает. Доступ через сервер не проверялся.',
    okHttps: 'Получен ответ по HTTPS через прокси.',
    saved: 'Профиль принят.',
    removed: 'Профиль удалён.',
    bad_key: 'Неверный ключ. Используйте ключ текущего запуска Bloom.',
    origin: 'Откройте панель по адресу из терминала.',
    login_required: 'Сеанс завершён. Войдите снова.',
    invalid_link: 'Проверьте UUID, адрес, порт и имя TLS в ссылке VLESS.',
    unsupported: 'Поддерживается только VLESS через TCP с TLS без дополнительных параметров транспорта.',
    tls_required: 'Нужна ссылка с параметром security=tls.',
    running: 'Сначала отключите прокси.',
    no_engine: 'Перезапустите Bloom с параметром -xray и полным путём к ядру.',
    no_profile: 'Сначала добавьте профиль.',
    busy_port: 'Порт SOCKS5 уже занят. Задайте другой порт через -socks.',
    engine_failed: 'Не удалось запустить Xray. Проверьте путь, версию и права на запуск.',
    engine_timeout: 'Xray не открыл порт за 5 секунд.',
    exited: 'Xray неожиданно завершил работу.',
    not_running: 'Сначала запустите прокси.',
    local_failed: 'Локальный SOCKS5 не ответил.',
    probe_failed: 'Проверка HTTPS не прошла. Проверьте профиль и доступность контрольного адреса.',
    unavailable: 'Нет связи с Bloom. Состояние неизвестно. Проверьте, запущена ли служба.',
    unknown: 'Нет связи',
    copy_failed: 'Скопируйте адрес вручную.',
    bad_request: 'Не удалось обработать запрос. Проверьте данные.',
    error: 'Действие не выполнено. Обновите страницу и повторите попытку.',
  },
  en: {
    logout: 'Sign out',
    local: 'Only on this device',
    login: 'Dashboard',
    title: 'Local proxy',
    intro: 'Route selected apps through SOCKS5. Your device keeps its existing routes.',
    signIn: 'Sign in to Bloom',
    keyHint: 'Copy the Access key printed in the terminal where you started Bloom.',
    access: 'Access key',
    enter: 'Sign in',
    profile: 'Profile',
    edit: 'Edit',
    server: 'Server',
    protocol: 'Protocol',
    clear: 'Remove profile',
    cancel: 'Cancel',
    save: 'Apply profile',
    importHint: 'Use one VLESS server with TCP and TLS. Paste the complete server link below.',
    link: 'VLESS link',
    memory: 'The profile stays in memory until Bloom stops.',
    diagnostics: 'Diagnostics',
    check: 'Check',
    engine: 'Xray core',
    listener: 'SOCKS5 proxy',
    path: 'HTTPS via proxy',
    configured: 'Path set',
    missing: 'Path missing',
    ready: 'Ready',
    inactive: 'Off',
    failed: 'Failed',
    pending: 'Not checked',
    unset: 'No URL set',
    response: 'Server responded',
    uptime: 'Uptime',
    copy: 'Copy address',
    copied: 'Address copied.',
    start: 'Connect',
    stop: 'Disconnect',
    loading: 'Please wait…',
    add: 'No profile',
    off: 'Off',
    on: 'Proxy ready',
    addHint: 'Add a profile to configure your local connection.',
    offHint: 'Start the proxy, then enter its address in your app.',
    onHint: 'Select SOCKS5 in your app and enter the address below. Enable DNS through the proxy.',
    stoppedHint: 'Set the Xray path with the -xray option when starting Bloom.',
    probeHint: 'Check will request {host} over HTTPS through the proxy.',
    noProbe:
      'Only the local SOCKS5 port will be tested. Set -probe-url at startup to check the remote connection.',
    okLocal: 'SOCKS5 responded. The remote connection has not been tested.',
    okHttps: 'Received an HTTPS response through the proxy.',
    saved: 'Profile accepted.',
    removed: 'Profile removed.',
    bad_key: 'Incorrect key. Use the key from the current Bloom process.',
    origin: 'Open the dashboard at the address printed in the terminal.',
    login_required: 'Your session has ended. Please sign in again.',
    invalid_link: 'Check the UUID, server address, port and TLS name in the VLESS link.',
    unsupported: 'Only VLESS over TCP with TLS and no extra transport options is supported.',
    tls_required: 'Use a link with security=tls.',
    running: 'Disconnect the proxy first.',
    no_engine: 'Restart Bloom with -xray and the full path to the executable.',
    no_profile: 'Add a profile first.',
    busy_port: 'The SOCKS5 port is in use. Choose another port with -socks.',
    engine_failed: 'Xray could not start. Check its path, version and executable permissions.',
    engine_timeout: 'Xray did not open the port within 5 seconds.',
    exited: 'Xray stopped unexpectedly.',
    not_running: 'Start the proxy first.',
    local_failed: 'The local SOCKS5 proxy did not respond.',
    probe_failed: 'HTTPS check failed. Verify the profile and test URL.',
    unavailable: 'Cannot reach Bloom. Status unknown. Check whether the service is running.',
    unknown: 'Unavailable',
    copy_failed: 'Copy the address manually.',
    bad_request: 'Cannot process the request. Check the input.',
    error: 'Action failed. Refresh the page and try again.',
  },
};

let language = navigator.language.startsWith('ru') ? 'ru' : 'en';
let auth = '';
try {
  const saved = localStorage.getItem('bloom.lang');
  if (['ru', 'en'].includes(saved)) language = saved;
  auth = sessionStorage.getItem('bloom.session') || '';
} catch {}
let state = null,
  editing = false,
  busy = '',
  offline = false,
  diagnostic = '',
  message = '',
  isError = false,
  received = 0,
  epoch = 0;
const t = (key) => words[language][key] || words[language].error;
const fill = (id, value) => {
  $(id).textContent = value;
};

function storeSession(value) {
  auth = value;
  try {
    if (value) sessionStorage.setItem('bloom.session', value);
    else sessionStorage.removeItem('bloom.session');
  } catch {}
  if (!value) {
    state = null;
    editing = offline = false;
    diagnostic = '';
    for (const id of ['name', 'serverAddr', 'sni', 'address', 'why']) fill(id, '');
    $('link').value = $('key').value = '';
  }
}

function announce(key, error = false) {
  message = key;
  isError = error;
  $('notice').hidden = !key;
  $('notice').classList.toggle('error', error);
  fill('notice', key ? t(key) : '');
}

function clock() {
  const s =
    state?.running && !offline ? state.uptime + Math.floor((performance.now() - received) / 1000) : -1;
  fill(
    'uptime',
    s < 0
      ? '—'
      : [Math.floor(s / 3600), Math.floor(s / 60) % 60, s % 60]
          .map((n) => String(n).padStart(2, '0'))
          .join(':'),
  );
}

function reading(id, key, good = false, bad = false) {
  fill(id, t(key));
  $(id).className = good ? 'good' : bad ? 'bad' : '';
}

function render() {
  document.documentElement.lang = language;
  for (const lang of ['en', 'ru']) $(lang).setAttribute('aria-pressed', String(lang === language));
  for (const node of document.querySelectorAll('[data-i]')) node.textContent = t(node.dataset.i);
  const inside = !!state;
  document.body.classList.toggle('inside', inside);
  document.body.classList.toggle('running', !!state?.running && !offline);
  for (const id of ['facts', 'logout', 'profileCard', 'diagnostics', 'powerBtn']) $(id).hidden = !inside;
  $('loginCard').hidden = $('welcome').hidden = inside;
  $('login').querySelector('button').disabled = !!busy;
  $('logout').disabled = !!busy;
  fill('mode', inside ? 'SOCKS5 · TCP' : t('login'));
  const notice = offline ? 'unavailable' : message || state?.failure || '';
  $('notice').hidden = !notice;
  $('notice').classList.toggle('error', offline || isError || (!message && !!state?.failure));
  fill('notice', notice ? t(notice) : '');
  if (!inside) {
    fill('status', t('title'));
    fill('summary', t('intro'));
    return;
  }
  const { profile, running, engine, proxy, probeHost } = state;
  const disabled = !!busy || offline;
  const importing = !profile || editing;
  $('import').hidden = !importing;
  $('saved').hidden = importing;
  $('edit').hidden = importing || running;
  $('clear').hidden = running;
  $('cancel').hidden = !profile;
  for (const node of $('profileCard').querySelectorAll('button')) node.disabled = disabled;
  if (profile) {
    fill('name', profile.name);
    fill(
      'serverAddr',
      (profile.address.includes(':') ? '[' + profile.address + ']' : profile.address) + ':' + profile.port,
    );
    fill('sni', profile.sni);
  } else {
    for (const id of ['name', 'serverAddr', 'sni']) fill(id, '');
  }
  fill('status', t(offline ? 'unknown' : running ? 'on' : profile ? 'off' : 'add'));
  fill(
    'summary',
    t(
      offline
        ? 'unavailable'
        : running
          ? 'onHint'
          : !profile
            ? 'addHint'
            : !engine
              ? 'stoppedHint'
              : 'offHint',
    ),
  );
  $('powerBtn').querySelector('span').textContent = t(
    ['connect', 'disconnect'].includes(busy) ? 'loading' : running ? 'stop' : 'start',
  );
  $('powerBtn').disabled = disabled || !engine || !profile || editing;
  $('checkBtn').disabled = disabled || !running;
  if (busy === 'diagnose') fill('checkBtn', t('loading'));
  fill('address', proxy);
  $('copy').title = t('copy');
  $('copy').setAttribute('aria-label', t('copy') + ' ' + proxy);
  clock();
  reading('engine', engine ? 'configured' : 'missing', engine);
  reading(
    'listener',
    offline ? 'unknown' : diagnostic === 'local_failed' ? 'failed' : running ? 'ready' : 'inactive',
    running && !offline && diagnostic !== 'local_failed',
    diagnostic === 'local_failed',
  );
  reading(
    'result',
    offline
      ? 'unknown'
      : !probeHost
        ? 'unset'
        : diagnostic === 'https'
          ? 'response'
          : diagnostic === 'probe_failed'
            ? 'failed'
            : 'pending',
    diagnostic === 'https' && !offline,
    diagnostic === 'probe_failed',
  );
  fill(
    'why',
    !engine ? t('no_engine') : probeHost ? t('probeHint').replace('{host}', probeHost) : t('noProbe'),
  );
}

async function request(action, body) {
  const read = action === 'state';
  const headers = {};
  if (auth) headers.Authorization = 'Bearer ' + auth;
  if (!read) headers['Content-Type'] = 'application/json';
  const response = await fetch('/api/' + action, {
    method: read ? 'GET' : 'POST',
    headers,
    body: read ? undefined : JSON.stringify(body || {}),
    signal: AbortSignal.timeout(14000),
    redirect: 'error',
    credentials: 'omit',
  });
  const data = await response.json();
  if (!response.ok) throw new Error(data.error || 'error');
  return data;
}

async function perform(action, body) {
  if (busy) return;
  const seq = ++epoch;
  if (action !== 'state') {
    busy = action;
    announce('');
    render();
  }
  try {
    let data = await request(action, body);
    if (seq !== epoch) return;
    offline = false;
    if (action === 'login') {
      storeSession(data.session);
      data = await request('state');
    }
    if (action === 'logout') {
      storeSession('');
      return;
    }
    if (!data.running || action === 'connect' || state?.uptime > data.uptime) diagnostic = '';
    if (data.failure && action === 'state') announce('');
    state = data;
    received = performance.now();
    if (action === 'diagnose') {
      diagnostic = data.diagnostic;
      announce(diagnostic === 'https' ? 'okHttps' : 'okLocal');
    }
    if (action === 'profile' || action === 'clear') {
      editing = false;
      $('link').value = '';
      announce(action === 'profile' ? 'saved' : 'removed');
    }
  } catch (e) {
    if (seq !== epoch) return;
    const key = Object.hasOwn(words.en, e.message) ? e.message : 'unavailable';
    if (key === 'login_required' || action === 'logout') storeSession('');
    if (action === 'diagnose') diagnostic = key;
    offline = key === 'unavailable' && !!state;
    if (!offline) announce(key, true);
  } finally {
    if (seq === epoch) {
      busy = '';
      render();
      if (isError && action !== 'state') $('notice').scrollIntoView({ block: 'nearest' });
    }
  }
}

for (const id of ['ru', 'en'])
  $(id).onclick = () => {
    language = id;
    try {
      localStorage.setItem('bloom.lang', id);
    } catch {}
    render();
  };
$('login').onsubmit = (e) => {
  e.preventDefault();
  const key = $('key').value.trim();
  $('key').value = '';
  perform('login', { key });
};
$('logout').onclick = () => perform('logout');
$('import').onsubmit = (e) => {
  e.preventDefault();
  const link = $('link').value.trim();
  $('link').value = '';
  perform('profile', { link });
};
$('edit').onclick = () => {
  editing = true;
  announce('');
  render();
  $('link').focus();
};
$('cancel').onclick = () => {
  editing = false;
  $('link').value = '';
  announce('');
  render();
};
$('clear').onclick = () => perform('clear');
$('powerBtn').onclick = () => perform(state.running ? 'disconnect' : 'connect');
$('checkBtn').onclick = () => perform('diagnose');
$('copy').onclick = async () => {
  try {
    await navigator.clipboard.writeText(state.proxy);
    announce('copied');
  } catch {
    announce('copy_failed', true);
  }
};

// Draw a rosette from line work. The rotating artwork is decorative only.
function svg(tag, attributes) {
  const node = document.createElementNS('http://www.w3.org/2000/svg', tag);
  for (const [k, v] of Object.entries(attributes)) node.setAttribute(k, v);
  return node;
}
for (let i = 0; i < 17; i++) {
  const radius = 187 - i * 5.8;
  $('leaf').append(
    svg('path', {
      d: `M 0 -18 C -95 -90 -30 -${radius} 0 -${radius} C 54 -${radius} 77 -56 0 -18Z`,
      transform: `rotate(${i * 1.65})`,
    }),
  );
}
for (let i = 0; i < 8; i++)
  $('flower').append(svg('use', { href: '#leaf', transform: `rotate(${i * 45})` }));
render();
if (auth) perform('state');
setInterval(clock, 1000);
setInterval(() => {
  if (!document.hidden && auth && !busy) perform('state');
}, 5000);

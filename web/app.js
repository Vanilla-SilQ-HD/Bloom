'use strict';
const $ = (id) => document.getElementById(id);
const words = {
  ru: {
    logout: 'Выйти',
    local: 'Локальная панель управления',
    login: 'Панель управления',
    title: 'Ваши серверы',
    intro: 'Управляйте серверами VLESS и подписками. Режим подключения задаётся при запуске Bloom.',
    signIn: 'Вход в Bloom',
    keyHint: 'Скопируйте ключ из строки Access key в терминале, где вы запустили Bloom.',
    access: 'Ключ доступа',
    enter: 'Войти',
    profile: 'Выбранный сервер',
    edit: 'Изменить',
    server: 'Сервер',
    protocol: 'Протокол',
    clear: 'Удалить сервер',
    cancel: 'Отмена',
    save: 'Сохранить',
    single: 'Ссылка',
    list: 'Список',
    subscription: 'Подписка',
    importHint: 'Вставьте полную ссылку VLESS. Поддерживаются TCP с TLS или REALITY и режим Vision.',
    listHint:
      'По одной ссылке VLESS на строку или список в Base64. Повторы и неподдерживаемые ссылки будут пропущены.',
    feedHint:
      'Bloom загрузит подписку напрямую по HTTPS. Добавляйте только доверенные источники. Обновление вручную.',
    listLabel: 'Список ссылок',
    subscriptionURL: 'Адрес подписки',
    subscribe: 'Загрузить',
    import: 'Импортировать',
    servers: 'Серверы',
    addServer: 'Добавить',
    editTitle: 'Заменить ссылку',
    newTitle: 'Добавить серверы',
    search: 'Название или адрес',
    all: 'Все источники',
    manual: 'Добавлены вручную',
    noMatch: 'По этим условиям ничего не найдено.',
    feeds: 'Подписки',
    from: 'Подписка · {source}',
    refreshed: 'Подписка обновлена.',
    refresh: 'Обновить',
    remove: 'Удалить',
    selected: 'Выбран',
    select: 'Выбрать',
    switch: 'Переключить',
    switched: 'Сервер выбран.',
    sourceInfo: 'Серверов — {count} · Пропущено — {skipped} · {date}',
    imported: 'Добавлено — {added}. Пропущено — {skipped}.',
    removeServer: 'Удалить сервер «{name}»?',
    removeFeed: 'Удалить подписку {name}?',
    removeText: 'Чтобы вернуть сервер, понадобится исходная ссылка.',
    removeFeedText:
      'Все серверы этой подписки будут удалены. Для повторного импорта понадобится адрес подписки.',
    lanOn: 'Маршруты активны',
    lanOff: 'Правила отключены',
    lanHint:
      'Внешний трафик TCP и UDP по IPv4 с {lan} идёт через VLESS. Прямая пересылка заблокирована, включая IPv6.',
    lanWarning:
      'При подключении внешний трафик TCP и UDP по IPv4 с {lan} пойдёт через сервер. Пересылка IPv6 будет заблокирована.',
    lanBlocked: 'Пересылка заблокирована',
    blockedHint:
      'Xray не работает. Подключитесь снова или снимите блокировку для возврата к обычным маршрутам.',
    releaseGuard: 'Снять блокировку',
    releaseTitle: 'Разрешить обычную маршрутизацию?',
    releaseText: 'Bloom удалит свои правила. Устройства в этой сети смогут выходить в интернет напрямую.',
    routing: 'Интерфейс {lan} · DNS через VLESS — {dns} · {firewall}',
    clean: 'Повторить очистку',
    disk: 'Ссылки сохранены на устройстве без шифрования.',
    link: 'Ссылка VLESS',
    memory: 'Ссылки хранятся в памяти до остановки Bloom.',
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
    removed: 'Запись удалена.',
    bad_key: 'Неверный ключ. Используйте ключ текущего запуска Bloom.',
    origin: 'Откройте панель по адресу из терминала.',
    login_required: 'Сеанс завершён. Войдите снова.',
    invalid_link: 'Проверьте UUID, адрес, порт и имя TLS в ссылке VLESS.',
    unsupported: 'Неподдерживаемые параметры. Выберите VLESS через TCP с TLS или REALITY.',
    tls_required: 'Нужна ссылка с параметром security=tls или security=reality.',
    invalid_reality: 'Проверьте параметры REALITY — pbk, sni, sid и spx.',
    invalid_feed: 'В списке нет подходящих ссылок VLESS. Проверьте формат.',
    invalid_url: 'Нужен публичный HTTPS-адрес подписки без логина и фрагмента.',
    feed_busy: 'Дождитесь загрузки текущей подписки.',
    feed_unavailable:
      'Не удалось загрузить подписку. Проверьте доступность адреса, сертификат и отсутствие перенаправлений.',
    limit: 'Превышен лимит. Допускается до 256 серверов, 16 подписок и 512 КиБ на список.',
    not_found: 'Запись недоступна. Обновите список.',
    duplicate: 'Такая запись уже есть.',
    active_changed:
      'Подписка больше не содержит активный сервер. Выберите другой или отключитесь перед обновлением.',
    switch_failed: 'Переключение не удалось. Предыдущий профиль запущен снова.',
    restore_failed: 'Не удалось перезапустить прежний профиль. Проверьте состояние подключения.',
    storage_failed: 'Не удалось сохранить список. Проверьте доступ к каталогу и свободное место.',
    route_failed: 'Правила не установлены. Проверьте интерфейс, права, TPROXY и конфликты маршрутизации.',
    cleanup_failed: 'Часть правил могла остаться. Повторите очистку и проверьте маршруты на роутере.',
    cancelled: 'Операция отменена.',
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
    local: 'Local dashboard',
    login: 'Dashboard',
    title: 'Your servers',
    intro: 'Manage VLESS servers and subscriptions. Choose how to route traffic when you start Bloom.',
    signIn: 'Sign in to Bloom',
    keyHint: 'Copy the Access key printed in the terminal where you started Bloom.',
    access: 'Access key',
    enter: 'Sign in',
    profile: 'Selected server',
    edit: 'Edit',
    server: 'Server',
    protocol: 'Protocol',
    clear: 'Remove server',
    cancel: 'Cancel',
    save: 'Save',
    single: 'Link',
    list: 'List',
    subscription: 'Subscription',
    importHint: 'Paste a complete VLESS link. Bloom supports TCP with TLS or REALITY, including Vision.',
    listHint:
      'Enter one VLESS link per line or paste a Base64 list. Bloom skips duplicates and unsupported links.',
    feedHint:
      'Bloom fetches the subscription directly over HTTPS. Only add trusted sources. Refresh manually.',
    listLabel: 'Server links',
    subscriptionURL: 'Subscription URL',
    subscribe: 'Load subscription',
    import: 'Import',
    servers: 'Servers',
    addServer: 'Add',
    editTitle: 'Replace link',
    newTitle: 'Add servers',
    search: 'Server name or address',
    all: 'All sources',
    manual: 'Added manually',
    noMatch: 'No servers match these filters.',
    feeds: 'Subscriptions',
    from: 'Subscription · {source}',
    refreshed: 'Subscription refreshed.',
    refresh: 'Refresh',
    remove: 'Remove',
    selected: 'Selected',
    select: 'Select',
    switch: 'Switch',
    switched: 'Server selected.',
    sourceInfo: 'Servers — {count} · Skipped — {skipped} · {date}',
    imported: 'Added — {added}. Skipped — {skipped}.',
    removeServer: 'Remove “{name}”?',
    removeFeed: 'Remove the subscription from {name}?',
    removeText: 'You will need the original link to add this server again.',
    removeFeedText:
      'This will remove every server in the subscription. You will need the subscription URL to import them again.',
    lanOn: 'Routing on',
    lanOff: 'Routing off',
    lanHint:
      'Outbound IPv4 TCP and UDP from {lan} use VLESS. Direct forwarding is blocked, including IPv6.',
    lanWarning:
      'Connecting will send outbound IPv4 TCP and UDP from {lan} through the server and block IPv6 forwarding.',
    lanBlocked: 'Forwarding blocked',
    blockedHint: 'Xray has stopped. Reconnect or remove the block to restore normal routing.',
    releaseGuard: 'Remove block',
    releaseTitle: 'Restore normal routing?',
    releaseText:
      'Bloom will remove its rules. Devices on this network may connect to the internet directly.',
    routing: 'Interface {lan} · DNS over VLESS — {dns} · {firewall}',
    clean: 'Retry cleanup',
    disk: 'Links are stored unencrypted on this device.',
    link: 'VLESS link',
    memory: 'Links stay in memory until Bloom stops.',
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
    removed: 'Entry removed.',
    bad_key: 'Incorrect key. Use the key from the current Bloom process.',
    origin: 'Open the dashboard at the address printed in the terminal.',
    login_required: 'Your session has ended. Please sign in again.',
    invalid_link: 'Check the UUID, server address, port and TLS name in the VLESS link.',
    unsupported: 'Unsupported options. Use VLESS over TCP with TLS or REALITY.',
    tls_required: 'Use a link with security=tls or security=reality.',
    invalid_reality: 'Check the REALITY options pbk, sni, sid and spx.',
    invalid_feed: 'No supported VLESS links found. Check the list format.',
    invalid_url: 'Use a public HTTPS subscription URL without credentials or a fragment.',
    feed_busy: 'Wait for the current subscription download to finish.',
    feed_unavailable: 'Could not load the subscription. Check the URL, certificate and redirects.',
    limit: 'Limit exceeded. Use up to 256 servers, 16 subscriptions and 512 KiB per list.',
    not_found: 'This entry is unavailable. Reload the list.',
    duplicate: 'This entry already exists.',
    active_changed:
      'The subscription no longer includes the active server. Switch or disconnect before refreshing.',
    switch_failed: 'Switch failed. The previous profile was restarted.',
    restore_failed: 'Could not restart the previous profile. Check the connection.',
    storage_failed: 'Could not save the list. Check directory permissions and available space.',
    route_failed:
      'Rules were not installed. Check the interface, permissions, TPROXY and routing conflicts.',
    cleanup_failed: 'Some rules may remain. Retry cleanup and check router routes.',
    cancelled: 'Action cancelled.',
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
  replacing = '',
  tab = 'single',
  totals = {},
  listVersion = '',
  busy = '',
  offline = false,
  diagnostic = '',
  message = '',
  isError = false,
  received = 0,
  epoch = 0;
const t = (key) => words[language][key] || words[language].error;
const format = (key, values) => t(key).replace(/\{(\w+)\}/g, (_, field) => values[field]);
const hostPort = (p) => (p.address.includes(':') ? '[' + p.address + ']' : p.address) + ':' + p.port;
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
    for (const id of [
      'name',
      'serverAddr',
      'sni',
      'address',
      'why',
      'protocol',
      'routing',
      'sourceName',
      'sourceList',
      'serverList',
      'filter',
      'confirmTitle',
      'confirmText',
    ])
      fill(id, '');
    $('link').value = $('key').value = $('bulk').value = $('search').value = '';
    listVersion = replacing = '';
    tab = 'single';
    $('confirm').close();
  }
}

function announce(key, error = false) {
  message = key;
  isError = error;
  $('notice').hidden = !key;
  $('notice').classList.toggle('error', error);
  fill('notice', key ? format(key, totals) : '');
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

function elem(tag, cls, text = '') {
  const node = document.createElement(tag);
  node.className = cls;
  node.textContent = text;
  return node;
}
function icon(id) {
  const node = svg('svg', { 'aria-hidden': 'true' });
  node.append(svg('use', { href: '#icon-' + id }));
  return node;
}

function confirmAction(action, entry) {
  const feed = action === 'unsubscribe',
    release = action === 'disconnect';
  const title = release ? 'releaseTitle' : feed ? 'removeFeed' : 'removeServer';
  fill('confirmTitle', format(title, { name: entry?.name || entry?.host }));
  fill('confirmText', t(release ? 'releaseText' : feed ? 'removeFeedText' : 'removeText'));
  fill('proceed', t(release ? 'releaseGuard' : 'remove'));
  $('proceed').onclick = () => {
    $('confirm').close();
    perform(action, entry ? { id: entry.key } : {});
  };
  $('confirm').showModal();
}

function showImport(mode, id = '') {
  tab = mode;
  editing = true;
  replacing = id;
  $('link').value = $('bulk').value = '';
  announce('');
  render();
  $('profileCard').scrollIntoView({ block: 'nearest' });
  $(tab === 'list' ? 'bulk' : 'link').focus();
}
function hideImport() {
  editing = false;
  replacing = '';
  tab = 'single';
  $('link').value = $('bulk').value = '';
}

function renderImport(disabled) {
  const { profile, running, sources, persistent } = state;
  const importing = !profile || editing;
  const list = tab === 'list',
    sub = tab === 'subscription';
  $('import').hidden = !importing;
  $('saved').hidden = importing;
  $('edit').hidden = importing || running || !!profile?.source;
  $('clear').hidden = running || !!profile?.source;
  $('sourceName').hidden = !profile?.source;
  $('cancel').hidden = !profile;
  $('choices').hidden = !!replacing;
  for (const node of $('choices').children) node.setAttribute('aria-pressed', String(tab === node.id));
  for (const node of $('profileCard').querySelectorAll('button')) node.disabled = disabled;
  $('bulk').hidden = !list;
  $('bulk').disabled = disabled || !list;
  $('bulk').required = list;
  $('link').hidden = list;
  $('link').disabled = disabled || list;
  $('link').placeholder = sub ? 'https://…' : 'vless://…';
  $('linkLabel').htmlFor = list ? 'bulk' : 'link';
  fill('profileTitle', t(!importing ? 'profile' : replacing ? 'editTitle' : 'newTitle'));
  fill('storage', t(persistent ? 'disk' : 'memory'));
  fill('importHint', t(list ? 'listHint' : sub ? 'feedHint' : 'importHint'));
  fill('linkLabel', t(list ? 'listLabel' : sub ? 'subscriptionURL' : 'link'));
  fill('save', t(busy ? 'loading' : list ? 'import' : sub ? 'subscribe' : 'save'));
  if (profile) {
    fill('name', profile.name);
    fill('serverAddr', hostPort(profile));
    fill('sni', profile.sni);
    fill('protocol', 'VLESS · ' + profile.security.toUpperCase() + (profile.flow ? ' · Vision' : ''));
    const source = sources.find((s) => s.key === profile.source);
    fill('sourceName', source ? format('from', { source: source.host }) : '');
  } else {
    for (const id of ['name', 'serverAddr', 'sni', 'protocol', 'sourceName']) fill(id, '');
  }
}

function renderLibrary() {
  const { servers, sources, profile, running } = state;
  $('library').hidden = !servers.length;
  const q = $('search').value.trim().toLowerCase();
  const filter = $('filter');
  const disabled = !!busy || offline || editing;
  const version = JSON.stringify([
    language,
    servers,
    sources,
    profile?.key,
    running,
    disabled,
    filter.value,
    q,
  ]);
  if (version === listVersion) return;
  listVersion = version;
  fill('total', servers.length);
  $('addServer').disabled = disabled;
  $('filters').hidden = servers.length < 2 && !q && !sources.length;
  $('search').placeholder = t('search');
  $('search').setAttribute('aria-label', t('search'));
  filter.setAttribute('aria-label', t('all'));
  filter.hidden = !sources.length;
  const previous = filter.value;
  filter.replaceChildren(new Option(t('all'), ''), new Option(t('manual'), 'manual'));
  for (const s of sources) filter.append(new Option(s.host, s.key));
  if (previous === 'manual' || sources.some((s) => s.key === previous)) filter.value = previous;
  const rows = [];
  for (const s of servers) {
    if (filter.value && filter.value !== (s.source || 'manual')) continue;
    if (![s.name, hostPort(s), s.sni, s.security].some((v) => v.toLowerCase().includes(q))) continue;
    const selected = s.key === profile?.key;
    const row = elem('div', 'entry' + (selected ? ' current' : ''));
    const details = elem('div', 'details');
    const name = elem('b', '', s.name);
    name.dir = 'auto';
    details.append(name, elem('small', '', hostPort(s)));
    const mark = elem('span', 'protocol', s.security.toUpperCase() + (s.flow ? ' · Vision' : ''));
    const label = t(selected ? 'selected' : running ? 'switch' : 'select');
    const choose = elem('button', 'choose', label);
    choose.setAttribute('aria-label', label + ' · ' + s.name);
    if (selected) choose.prepend(icon('check'));
    choose.disabled = selected || disabled;
    choose.onclick = () => perform('select', { id: s.key });
    row.append(details, mark, choose);
    if (!s.source) {
      const remove = elem('button', 'trash');
      remove.append(icon('trash'));
      remove.title = t('remove');
      remove.setAttribute('aria-label', t('remove') + ' · ' + s.name);
      remove.disabled = disabled || (running && selected);
      remove.onclick = () => confirmAction('remove', s);
      row.append(remove);
    }
    rows.push(row);
  }
  $('serverList').replaceChildren(...rows);
  $('noMatch').hidden = rows.length !== 0;
  $('feeds').hidden = !sources.length;
  $('sourceList').replaceChildren(
    ...sources.map((s) => {
      const row = elem('div', 'entry feed');
      const details = elem('div', 'details');
      const date = new Date(s.updated * 1000).toLocaleString(language, {
        dateStyle: 'short',
        timeStyle: 'short',
      });
      details.append(elem('b', '', s.host), elem('small', '', format('sourceInfo', { ...s, date })));
      const refresh = elem('button', 'choose', t('refresh'));
      refresh.prepend(icon('refresh'));
      refresh.disabled = disabled;
      refresh.onclick = () => perform('refresh', { id: s.key });
      const remove = elem('button', 'trash');
      remove.append(icon('trash'));
      remove.setAttribute('aria-label', t('remove') + ' · ' + s.host);
      remove.disabled = disabled || (running && profile?.source === s.key);
      remove.onclick = () => confirmAction('unsubscribe', s);
      row.append(details, refresh, remove);
      return row;
    }),
  );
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
  const gate = state?.gateway;
  $('hero').classList.toggle('router', !!gate);
  fill('mode', gate ? 'LAN · ' + gate.lan : inside ? 'SOCKS5 · TCP' : t('login'));
  fill('local', t('local'));
  $('library').hidden = !inside;
  $('releaseGuard').hidden = !gate || state.running || (!gate.guarded && !gate.pending);
  const notice = offline ? 'unavailable' : message || state?.failure || '';
  $('notice').hidden = !notice;
  $('notice').classList.toggle('error', offline || isError || (!message && !!state?.failure));
  fill('notice', notice ? format(notice, totals) : '');
  if (!inside) {
    fill('status', t('title'));
    fill('summary', t('intro'));
    return;
  }
  const { profile, running, engine, proxy, probeHost } = state;
  const disabled = !!busy || offline;
  renderImport(disabled);
  renderLibrary();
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
  $('routing').hidden = !gate;
  fill('routing', gate ? format('routing', gate) : '');
  if (gate && !offline) {
    const blocked = !running && gate.guarded;
    fill(
      'status',
      t(gate.pending ? 'clean' : blocked ? 'lanBlocked' : running ? 'lanOn' : profile ? 'lanOff' : 'add'),
    );
    fill(
      'summary',
      format(
        gate.pending ? 'cleanup_failed' : blocked ? 'blockedHint' : running ? 'lanHint' : 'lanWarning',
        gate,
      ),
    );
    fill('releaseGuard', t(gate.pending ? 'clean' : 'releaseGuard'));
    $('releaseGuard').disabled = disabled;
  }
  $('powerBtn').querySelector('span').textContent = t(
    ['connect', 'disconnect'].includes(busy) ? 'loading' : running ? 'stop' : 'start',
  );
  $('powerBtn').disabled = disabled || !engine || !profile || !!gate?.pending || (editing && !running);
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
    signal: AbortSignal.timeout(read ? 12000 : 34000),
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
    if (!data.running || ['select', 'connect'].includes(action) || state?.uptime > data.uptime)
      diagnostic = '';
    if (data.failure && data.failure !== state?.failure && action === 'state') announce('');
    state = data;
    received = performance.now();
    if (action === 'diagnose') {
      diagnostic = data.diagnostic;
      announce(diagnostic === 'https' ? 'okHttps' : 'okLocal');
    }
    if (['profile', 'replace', 'import', 'subscribe'].includes(action)) {
      hideImport();
      $('search').value = $('filter').value = '';
      totals = data.changed || {};
      announce(['import', 'subscribe'].includes(action) ? 'imported' : 'saved');
    }
    if (action === 'select') announce('switched');
    if (action === 'refresh') announce('refreshed');
    if (['remove', 'unsubscribe'].includes(action)) {
      $('search').value = $('filter').value = '';
      announce('removed');
    }
  } catch (e) {
    if (seq !== epoch) return;
    const key = Object.hasOwn(words.en, e.message) ? e.message : 'unavailable';
    if (key === 'login_required' || action === 'logout') storeSession('');
    if (action === 'diagnose') diagnostic = key;
    if (['select', 'connect', 'disconnect'].includes(action) && auth) {
      diagnostic = '';
      try {
        state = await request('state');
        received = performance.now();
      } catch {
        offline = true;
        return;
      }
    }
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
  const link = $(tab === 'list' ? 'bulk' : 'link').value.trim();
  $('link').value = $('bulk').value = '';
  const action = replacing
    ? 'replace'
    : tab === 'list'
      ? 'import'
      : tab === 'subscription'
        ? 'subscribe'
        : 'profile';
  perform(action, replacing ? { link, id: replacing } : { link });
};
for (const name of ['single', 'list', 'subscription'])
  $(name).onclick = () => {
    if (tab !== name) showImport(name);
  };
$('edit').onclick = () => showImport('single', state.profile.key);
$('addServer').onclick = () => showImport('single');
$('dismiss').onclick = () => $('confirm').close();
$('search').oninput = renderLibrary;
$('filter').onchange = renderLibrary;
$('cancel').onclick = () => {
  hideImport();
  announce('');
  render();
};
$('clear').onclick = () => confirmAction('remove', state.profile);
$('releaseGuard').onclick = () => confirmAction('disconnect');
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

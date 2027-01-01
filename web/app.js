'use strict';
const $ = (id) => document.getElementById(id);
const words = {
  ru: {
    regionTitle: 'Профиль маршрутизации',
    regionVPN: 'Всё через VPN',
    regionRU: 'Россия напрямую',
    regionClean: 'Россия напрямую, без рекламы',
    regionBlocked: 'Через VPN только заблокированное',
    regionLists: 'Через VPN только свои списки',
    regionVPNHint: 'Трафик устройств идёт через VPN, кроме заданных вами исключений.',
    regionRUHint: 'Российские домены и сети IPv4 идут напрямую. Остальные адреса идут через VPN.',
    regionCleanHint:
      'Реклама и трекеры из списка блокируются. Российские домены и сети IPv4 идут напрямую, остальной трафик через VPN.',
    regionBlockedHint:
      'Через VPN идут сайты и сети из списка блокировок, YouTube и Telegram. Остальной трафик идёт напрямую.',
    regionListsHint:
      'Через VPN идут только адреса из вашего списка и правила «Через VPN». Остальной трафик идёт напрямую.',
    regionDefaultDirect:
      'Если имя сайта скрыто или адреса нет в списке, трафик может пойти напрямую. Сайт увидит ваш внешний IP.',
    regionDirect:
      'Общие адреса могут совпасть с другими сайтами. При прямом подключении сайт увидит ваш внешний IP.',
    regionStatus: 'Профиль · {name}',
    regionInUse:
      '{lan} · {name}. Часть трафика идёт напрямую. DNS на порту 53 остаётся в VPN. Пересылка IPv6 заблокирована.',
    regionSources: 'Источники списков · {date}',
    regionSaved: 'Профиль и правила сохранены.',
    regionConfirm: 'Применить профиль «{name}»?',
    confirm_region: 'Отдельно подтвердите профиль с прямым доступом.',
    empty_vpn_list: 'Добавьте хотя бы один адрес в список VPN или создайте правило «Через VPN».',
    bad_region: 'Выберите профиль из списка.',
    listVPN: 'Мой список VPN',
    listHelp:
      'Один домен, адрес IPv4 или сеть на строку. До 4096 строк и 256 КиБ. Домены включают поддомены. Строки с # пропускаются.',
    bad_list:
      'Проверьте адреса в списке VPN. Укажите домены без https:// или IPv4 с маской сети либо без неё.',
    list_limit: 'Список VPN превышает 4096 строк или 256 КиБ.',
    reviewList: 'В списке VPN — {count}.',
    restoreRegion: 'Восстановить профиль «{name}» и разрешить прямые подключения.',
    legacyProfile: 'Прежний профиль',
    legacyRegion: 'После переноса выберите профиль заново. По умолчанию трафик идёт через VPN.',
    legacySchedule: 'Совместимые интервалы сохранены. Проверьте расписание и включите его отдельно.',
    schedule: 'Расписание',
    scheduleHeading: 'Обновление подписок',
    scheduleHint:
      'Bloom обращается к провайдерам по HTTPS напрямую с устройства, даже при выключенном VPN. Провайдер видит его внешний IP.',
    scheduleEnable: 'Обновлять автоматически',
    scheduleScope: 'Включая новые подписки. Для отдельных источников можно оставить ручное обновление.',
    defaultInterval: 'Общий интервал',
    eachHours: 'Каждые {hours} ч',
    feedAuto: 'по расписанию',
    feedProvider: 'Провайдер · {hours} ч',
    manualOnly: 'Только вручную',
    scheduleHintAuto:
      'В режиме «Авто» используется интервал провайдера от 1 до 168 часов. Если он не указан, действует общий интервал.',
    scheduleSaved: 'Расписание подписок сохранено.',
    planOn: 'Автообновление включено · {hours} ч по умолчанию',
    planOff: 'Автообновление выключено',
    autoInterval: 'Авто · {hint}',
    nextRefresh: 'Следующая проверка · {date}',
    retryRefresh: 'Повторная попытка · {date}',
    unknownDate: 'Дата неизвестна',
    refreshingNow: 'Обновление…',
    bad_schedule: 'Проверьте интервал и откройте расписание заново. Список подписок мог измениться.',
    confirm_schedule: 'Подтвердите автоматическое обновление подписок.',
    refreshHeld:
      'Список сохранён. Провайдер убрал или изменил выбранный сервер. Выберите другой сервер и обновите подписку вручную.',
    reconnect: 'Переподключить',
    reconnected: 'Соединение запущено заново. Проверьте доступ.',
    favorite: 'Добавить в избранное',
    unfavorite: 'Убрать из избранного',
    favorites: 'Избранное',
    rename: 'Настроить сервер',
    nickname: 'Название сервера',
    nicknameHint: 'Оставьте поле пустым, чтобы вернуть исходное название.',
    hideServer: 'Скрыть сервер',
    showHidden: 'Вернуть скрытые при обновлении ({count})',
    hiddenNow: 'Сервер скрыт. Вернуть его можно в разделе подписок.',
    unhidden: 'Обновите подписку, чтобы вернуть скрытые серверы.',
    cannot_hide: 'Выбранный или последний сервер подписки скрыть нельзя.',
    all_hidden: 'Все серверы в ответе скрыты. Текущий список сохранён.',
    bad_name: 'Введите короткое название без ссылок и данных доступа.',
    network: 'Сеть и DNS',
    editDNS: 'Изменить DNS',
    primaryDNS: 'Основной DNS',
    backupDNS: 'Запасные DNS',
    queryMode: 'Порядок запросов',
    dnsOne: 'Один сервер',
    dnsSequential: 'По очереди',
    dnsParallel: 'Два одновременно',
    noBackups: 'Нет',
    dnsStopped: 'Сейчас VPN выключен. Правила DNS применятся при подключении.',
    dnsHeld: 'Включена блокировка. До возобновления VPN запросы DNS устройств могут не проходить.',
    dnsVia: 'DNS-запросы устройств на порту 53 проходят через VPN.',
    lastDNS: 'Последний ответ от {dns}.',
    dnsHelp:
      'Укажите IPv4 основного DNS и до трёх запасных через запятую. Соединение ненадолго прервётся. При наличии запасных серверов Bloom отправляет запросы через VPN по TCP.',
    parallelDNS: 'Опрашивать два сервера сразу',
    parallelHelp:
      'Основной и первый запасной DNS получат каждый запрос. Bloom примет первый корректный ответ.',
    bad_dns: 'Проверьте IPv4-адреса и уберите повторы. Для параллельных запросов нужен запасной DNS.',
    dns_failed: 'Не удалось применить DNS. Проверьте соединение и предыдущие настройки.',
    dnsSaved: 'Настройки DNS сохранены.',
    blockQUIC: 'Блокировать UDP/443',
    quicInfo:
      'Отключает обычный QUIC для устройств LAN, включая прямые исключения. Изменение перезапустит соединение.',
    legacyTitle: 'Перенос из Bloom 0.2.x',
    legacyInfo:
      'Выберите копию .bloombackup без пароля. Файл содержит данные доступа. Открывайте панель локально или через SSH. Сначала Bloom покажет результат проверки.',
    legacyFile: 'Копия старой версии',
    legacyDirect: 'Перенести прямые исключения',
    legacyDirectHelp:
      'Для указанных доменов и адресов трафик сможет идти в обход VPN. Правила устройств с MAC-адресами переносятся через командную строку.',
    legacyPreview: 'Проверить файл',
    legacySubmit: 'Перенести данные',
    legacyDone: 'Перенос завершён. Проверьте сервер, DNS и правила перед подключением.',
    legacyAfter: 'VPN и автоматическое обновление подписок останутся выключенными.',
    legacyDNS: 'Проверьте DNS. Неподдерживаемые серверы, исключения и записи hosts пропущены.',
    legacyNetwork: 'Пересылка IPv6 заблокирована. Автоматические исключения пропущены.',
    legacyDevices:
      'Квоты, индивидуальные серверы и параметры DNS устройств не переносятся. По умолчанию используется VPN.',
    legacyLists: 'Неподдерживаемые профили, подключённые списки и секции пропущены.',
    legacyDisabled: 'Выключенные правила маршрутизации пропущены.',
    legacyGuard: 'При активной защите LAN потеря VPN блокирует пересылку трафика.',
    legacyAccess: 'Данные старого прокси, идентификатор устройства и параметры терминала пропущены.',
    legacyEngine: 'Настройки AntiDPI, мультиплексирования и обработки пакетов пропущены.',
    legacyJobs: 'Перезагрузка по расписанию, автообновление Bloom и автовыбор сервера отключены.',
    legacyNames: 'Проверьте названия, избранное и скрытые серверы. Часть настроек не удалось сопоставить.',
    chooseAgain:
      'Прежний выбор не удалось восстановить однозначно. Выберите сервер в списке перед подключением.',
    legacyDropped:
      'Пропущено серверов — {skippedServers}, подписок — {skippedSources}, правил — {skippedRules}, прямых исключений — {skippedDirect}.',
    legacyMAC:
      'Устройств без сопоставления с IP — {unmappedDevices}. Используйте -device-map при переносе через SSH.',
    acceptChanges: 'Перенести с указанными изменениями',
    favoritesCount: 'В избранном',
    hiddenCount: 'Скрыто',
    legacyAliases: 'Своих названий',
    legacyDirectCount: 'Пойдут напрямую',
    legacyDNSList: 'DNS для устройств',
    legacyParallel: 'Первые два DNS будут получать запросы одновременно.',
    legacyQUIC: 'Для устройств будет заблокирован UDP/443.',
    migration_not_empty: 'В панели уже есть данные. Для переноса нужна пустая установка.',
    migration_review: 'Снова откройте перенос и проверьте копию перед подтверждением.',
    migration_invalid:
      'Нужна копия .bloombackup без пароля из Bloom 0.2.x размером до 8 МиБ. Для копии с паролем используйте прежнюю версию Bloom.',
    migration_unsupported: 'Нет подходящих серверов VLESS или превышены ограничения каталога.',
    guardArmed:
      'Защита при запуске включена. При остановке службы пересылка и обычный DNS останутся заблокированы.',
    guardReady: 'Защита при запуске включится для соединения, которое Bloom должен возобновить.',
    guard_failed: 'Не удалось настроить защиту при запуске. Проверьте правила файрвола на роутере.',
    updates: 'Обновления',
    checkUpdate: 'Проверить обновления',
    doUpdate: 'Обновить',
    autoUpdate: 'Автообновление',
    updateTiming: 'Раз в сутки устанавливать стабильные выпуски Bloom.',
    updateIdle: 'Bloom проверит стабильные выпуски в репозитории Vanilla-SilQ-HD/Bloom на GitHub.',
    updateChecking: 'Проверяем выпуски на GitHub…',
    updateCurrent: 'Более новых совместимых стабильных выпусков нет.',
    updateAvailable: 'Доступен стабильный выпуск {version}.',
    updateManual: 'Для этой установки обновите программу вручную.',
    updateInstalling: 'Идёт обновление. После перезапуска войдите с новым ключом из access.key.',
    updateTitle: 'Установить Bloom {version}?',
    autoUpdateTitle: 'Включить автообновление?',
    updateWarning:
      'Установка перезапустит службу и прервёт соединения. Для входа потребуется новый ключ из access.key. Перед обновлением сохраните резервную копию.',
    enableUpdate: 'Включить',
    update_failed:
      'Не удалось проверить или установить выпуск. Проверьте доступ к GitHub, время, сертификаты и свободное место.',
    update_unavailable: 'Обновление недоступно. Проверьте выпуски повторно.',
    update_busy: 'Проверка или установка уже выполняется.',
    backupTitle: 'Резервная копия',
    backupInfo:
      'Сохраните серверы, подписки, правила и настройки восстановления в зашифрованном файле. Ключ панели, Xray и параметры службы в копию не входят.',
    exportBackup: 'Создать копию',
    importBackup: 'Восстановить',
    backupFile: 'Файл Bloom (.bloom)',
    chooseBackup: 'Выбрать файл',
    backupPass: 'Пароль копии',
    repeatPass: 'Повторите пароль',
    exportHelp:
      'Используйте уникальный пароль длиной от 12 символов. Без него восстановить копию не получится.',
    importHelp: 'Выберите зашифрованную копию Bloom next. Сначала вы сможете проверить её содержимое.',
    backupSummary: 'Серверы — {servers} · Подписки — {sources} · Правила — {rules} · Напрямую — {direct}',
    replaceHelp:
      'Данные будут заменены. VPN, автовыбор сервера и обновление подписок по расписанию останутся выключенными.',
    replaceMemory: 'Изменения сохранятся только до остановки Bloom.',
    downloadBackup: 'Скачать копию',
    previewBackup: 'Проверить копию',
    replaceCatalog: 'Заменить данные',
    downloaded: 'Зашифрованная копия готова к скачиванию.',
    backupRestored: 'Настройки восстановлены. Проверьте правила перед подключением.',
    backup_busy: 'Операция с резервной копией уже выполняется.',
    backup_password: 'Введите от 12 символов. Максимальная длина — 256 байт.',
    passMismatch: 'Пароли не совпадают.',
    backup_invalid: 'Неверный пароль, повреждённый файл или неподдерживаемый формат.',
    backup_failed: 'Не удалось создать резервную копию.',
    restore_running: 'Перед восстановлением отключите VPN и снимите блокировку пересылки.',
    recovery: 'Восстановление',
    recover: 'Перезапуск Xray',
    recoverText: 'Перезапускать Xray после сбоя или смены подключения WAN.',
    recoverLocal: 'Перезапускать Xray, если процесс неожиданно завершился.',
    restore: 'Подключение при запуске',
    restoreText: 'Возобновлять VPN при старте Bloom, если вы не отключили его вручную.',
    auto: 'Автовыбор сервера',
    autoText: 'После двух сбоев HTTPS искать рабочий сервер в том же источнике. Включает перезапуск Xray.',
    stats: 'Перезапуски — {restarts} · Смены сервера — {switches}',
    wanStats: 'Смены WAN — {wanChanges}',
    repairStats: 'Восстановлений правил — {repairs}',
    routeWarning: 'Защита сети не подтверждена',
    route_unverified:
      'Bloom не смог проверить или восстановить правила LAN. Возможен прямой выход в сеть. Проверьте файрвол и маршруты на роутере.',
    routeRetry:
      'Bloom повторяет проверку правил для {lan}. До восстановления приостановите передачу данных на устройствах этой сети.',
    dnsResetRisk: 'При сбросе файрвола DNS-запросы к роутеру могут временно уйти мимо VPN.',
    dnsUnknown: 'Не удалось подтвердить, что DNS-запросы устройств идут через VPN.',
    stopRetry: 'Отменить повторные попытки',
    interval: 'Проверка {host} каждые {seconds} с',
    retry: 'Повторный запуск',
    restored: 'VPN запущен',
    checking: 'Проверяем HTTPS',
    healthy: 'HTTPS работает',
    unreachable: 'Нет ответа по HTTPS',
    no_alternate: 'Нет запасного сервера',
    trying: 'Проверяем другой сервер',
    autoSwitched: 'Сервер сменён',
    need_probe: 'Для автовыбора задайте HTTPS-адрес через -probe-url при запуске.',
    need_state: 'Укажите каталог настроек через -state при запуске.',
    intent_failed:
      'Не удалось сохранить состояние VPN. При перезапуске может примениться предыдущее состояние.',
    rules: 'Маршрутизация',
    rulesIntro:
      'Сначала действуют ваши правила по порядку, затем список VPN и профиль. DNS на порту 53 идёт через VPN. Блокировка UDP/443 имеет приоритет.',
    ruleMode: 'Интерфейс {lan}. Правила действуют при включённом VPN.',
    noLAN:
      'В режиме локального прокси правила сохраняются. Чтобы применить их к сети, запустите Bloom с -lan.',
    expand: 'Открыть',
    collapse: 'Свернуть',
    kind: 'Условие',
    domain: 'Домен',
    ip: 'IP назначения',
    device: 'Устройство',
    target: 'Значение',
    action: 'Действие',
    vpn: 'Через VPN',
    block: 'Блокировать',
    direct: 'Напрямую',
    domainHelp:
      'Домен и поддомены. Имя должно быть видно в HTTP, TLS или QUIC. Скрытые имена могут не совпасть.',
    ipHelp: 'Укажите IPv4 или адрес сети с длиной префикса, например 198.51.100.0/24.',
    deviceHelp: 'Закрепите IPv4 за устройством в DHCP и укажите этот адрес.',
    up: 'Переместить выше',
    down: 'Переместить ниже',
    addRule: 'Добавить',
    apply: 'Применить',
    applyHint: 'Изменения вступят в силу после применения.',
    applyLive: 'Xray перезапустится. Активные соединения прервутся.',
    directTitle: 'Разрешить выход без VPN?',
    directText:
      'Для правил «Напрямую» сайты увидят внешний IP вашей сети. Трафик к ним пойдёт через провайдера.',
    rulesSaved: 'Правила сохранены.',
    bad_rule: 'Проверьте домен, адрес IPv4 или префикс сети.',
    duplicate_rule: 'Такое условие уже есть. Отредактируйте существующее правило.',
    rule_limit: 'Можно добавить до 256 правил.',
    rules_failed: 'Не удалось применить правила. Восстановлены предыдущие настройки.',
    logout: 'Выйти',
    local: 'Локальная панель управления',
    login: 'Панель управления',
    title: 'Ваши серверы',
    intro: 'Управляйте серверами VLESS и подписками. Режим подключения задаётся при запуске Bloom.',
    signIn: 'Вход в Bloom',
    keyHint: 'Введите ключ из строки Access key в терминале или из файла access.key установленной службы.',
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
    importHint:
      'Вставьте ссылку VLESS с TLS или REALITY. Доступны TCP, WebSocket, HTTPUpgrade, gRPC и XHTTP. Vision работает с TCP.',
    listHint:
      'По одной ссылке VLESS на строку или список в Base64. Повторы и неподдерживаемые ссылки будут пропущены.',
    feedHint:
      'Bloom загрузит подписку напрямую по HTTPS. Добавляйте только доверенные источники. Интервал обновления задаётся в расписании.',
    listLabel: 'Список ссылок',
    subscriptionURL: 'Адрес подписки',
    subscribe: 'Загрузить',
    import: 'Импортировать',
    servers: 'Серверы',
    addServer: 'Добавить',
    editTitle: 'Заменить ссылку',
    newTitle: 'Добавить серверы',
    search: 'Название, адрес или транспорт',
    transports: 'Все транспорты',
    skipProtocol: 'Другой протокол',
    skipSecurity: 'Нет TLS/REALITY или ошибка в настройках',
    linkLimit: 'Длина ссылки превышает 4096 байт. Проверьте, что скопировали одну ссылку целиком.',
    useList: 'Скопировано несколько строк. Для нескольких ссылок выберите «Список».',
    skipTransport: 'Несовместимый транспорт',
    skipOptions: 'Неподдерживаемые параметры',
    skipInvalid: 'Ошибка в ссылке',
    skipDuplicate: 'Повторы',
    skipHidden: 'Скрыты вами',
    skipSource: 'Пропущенный источник',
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
      'По умолчанию TCP и UDP по IPv4 с {lan} идут через VLESS. Действуют ваши правила маршрутизации. Пересылка IPv6 заблокирована.',
    lanWarning:
      'При подключении к трафику с {lan} применятся правила маршрутизации. Пересылка IPv6 будет заблокирована.',
    lanBlocked: 'Пересылка заблокирована',
    blockedHint:
      'Xray не работает. Подключитесь снова или снимите блокировку для возврата к обычным маршрутам.',
    releaseGuard: 'Снять блокировку',
    releaseTitle: 'Разрешить обычную маршрутизацию?',
    releaseText: 'Bloom удалит свои правила. Устройства в этой сети смогут выходить в интернет напрямую.',
    routing: 'Интерфейс {lan} · DNS через VLESS — {dns} · {firewall}',
    routingConfig: 'Интерфейс {lan} · Настроенный DNS — {dns} · {firewall}',
    guardReview: 'Защита при запуске включена. Проверьте действующие правила LAN.',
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
    unsupported:
      'Bloom не поддерживает один из параметров ссылки. Проверьте режим транспорта и дополнительные настройки.',
    unsupported_transport: 'Выберите транспорт TCP, WebSocket, HTTPUpgrade, gRPC или XHTTP.',
    invalid_transport: 'Проверьте параметры транспорта, включая путь, имя хоста и имя службы gRPC.',
    transport_flow: 'Для Vision нужен транспорт TCP. Проверьте значение flow в исходной ссылке.',
    transport_tls:
      'WebSocket и HTTPUpgrade работают только с TLS. Для REALITY выберите сервер с TCP, gRPC или XHTTP.',
    transport_alpn:
      'Проверьте ALPN. Для WebSocket и HTTPUpgrade нужен http/1.1, для gRPC и потоковых режимов XHTTP первым должен быть h2.',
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
    storage_failed: 'Не удалось сохранить настройки. Проверьте доступ к каталогу и свободное место.',
    dns_fence_failed:
      'Подключение отменено. Не удалось защитить DNS при сбросе файрвола. Проверьте поддержку правил по порту и конфликты с приоритетом 0.',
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
    regionTitle: 'Routing profile',
    regionVPN: 'All traffic through VPN',
    regionRU: 'Russia direct',
    regionClean: 'Russia direct with ad blocking',
    regionBlocked: 'VPN for blocked services only',
    regionLists: 'VPN for my lists only',
    regionVPNHint: 'Device traffic uses the VPN, subject to your rules.',
    regionRUHint: 'Russian domains and IPv4 networks connect directly. Other destinations use the VPN.',
    regionCleanHint:
      'Listed ads and trackers are blocked. Russian domains and IPv4 networks connect directly. Other traffic uses the VPN.',
    regionBlockedHint:
      'Listed domains and networks, YouTube and Telegram use the VPN. Other traffic connects directly.',
    regionListsHint:
      'Only destinations on your list and matches for your VPN rules use the VPN. Other traffic connects directly.',
    regionDefaultDirect:
      'If a name is hidden or an address is missing from the list, traffic may go directly to the site, exposing your public IP.',
    regionDirect: 'Shared addresses may match unrelated sites. Direct connections expose your public IP.',
    regionStatus: 'Profile · {name}',
    regionInUse:
      '{lan} · {name}. Some traffic connects directly. DNS on port 53 stays in the VPN. IPv6 forwarding is blocked.',
    regionSources: 'List sources · {date}',
    regionSaved: 'Profile and rules saved.',
    regionConfirm: 'Apply the “{name}” profile?',
    confirm_region: 'Confirm the profile that allows direct connections.',
    empty_vpn_list: 'Add at least one destination to the VPN list or create a VPN rule.',
    bad_region: 'Choose a routing profile.',
    listVPN: 'My VPN list',
    listHelp:
      'Enter one domain, IPv4 address or subnet per line. Up to 4,096 lines and 256 KiB. Domains include subdomains. Lines starting with # are skipped.',
    bad_list:
      'Check the VPN list. Use domains without https:// or IPv4 addresses with an optional network prefix.',
    list_limit: 'The VPN list exceeds 4,096 lines or 256 KiB.',
    reviewList: 'VPN list entries · {count}.',
    restoreRegion: 'Restore the “{name}” profile and allow direct connections.',
    legacyProfile: 'Previous profile',
    legacyRegion: 'Select a profile again after import. Traffic uses the VPN by default.',
    legacySchedule: 'Supported intervals are retained. Review the schedule and enable it separately.',
    schedule: 'Schedule',
    scheduleHeading: 'Subscription refresh',
    scheduleHint:
      'Bloom contacts providers directly over HTTPS from this device, even when the VPN is off. Providers see its public IP.',
    scheduleEnable: 'Refresh automatically',
    scheduleScope: 'Includes new subscriptions. Individual sources can stay on manual refresh.',
    defaultInterval: 'Default interval',
    eachHours: 'Every {hours} h',
    feedAuto: 'default',
    feedProvider: 'Provider · {hours} h',
    manualOnly: 'Manual only',
    scheduleHintAuto:
      'Auto uses the provider’s interval of 1–168 hours when available, otherwise the default interval.',
    scheduleSaved: 'Subscription schedule saved.',
    planOn: 'Automatic refresh is on · {hours} h by default',
    planOff: 'Automatic refresh is off',
    autoInterval: 'Auto · {hint}',
    nextRefresh: 'Next check · {date}',
    retryRefresh: 'Next attempt · {date}',
    unknownDate: 'Date unknown',
    refreshingNow: 'Refreshing…',
    bad_schedule: 'Check the interval and reopen the schedule. The subscriptions may have changed.',
    confirm_schedule: 'Confirm automatic subscription refresh.',
    refreshHeld:
      'The previous list was kept. The provider changed or removed the selected server. Choose another server and refresh manually.',
    reconnect: 'Reconnect',
    reconnected: 'Connection restarted. Check connectivity.',
    favorite: 'Add to favorites',
    unfavorite: 'Remove from favorites',
    favorites: 'Favorites',
    rename: 'Server preferences',
    nickname: 'Server name',
    nicknameHint: 'Leave this field empty to restore the original name.',
    hideServer: 'Hide server',
    showHidden: 'Show hidden servers on refresh ({count})',
    hiddenNow: 'Server hidden. You can show it again under Subscriptions.',
    unhidden: 'Refresh the subscription to restore hidden servers.',
    cannot_hide: 'You cannot hide the selected or last server in a subscription.',
    all_hidden: 'All returned servers are hidden. The current list was kept.',
    bad_name: 'Use a short name without links or credentials.',
    network: 'Network and DNS',
    editDNS: 'Edit DNS',
    primaryDNS: 'Primary DNS',
    backupDNS: 'Backup DNS servers',
    queryMode: 'Query mode',
    dnsOne: 'Single server',
    dnsSequential: 'Sequential',
    dnsParallel: 'Two at once',
    noBackups: 'None',
    dnsStopped: 'The VPN is off. DNS settings apply when you connect.',
    dnsHeld: 'Forwarding is blocked. Device DNS queries may fail until the VPN resumes.',
    dnsVia: 'Device DNS queries on port 53 go through the VPN.',
    lastDNS: 'Last reply from {dns}.',
    dnsHelp:
      'Enter the primary DNS IPv4 address and up to three comma-separated backups. The connection will briefly restart. With backups configured, Bloom sends queries over TCP through the VPN.',
    parallelDNS: 'Query two servers at once',
    parallelHelp: 'Both the primary and first backup see each query. Bloom uses the first valid answer.',
    bad_dns: 'Check the IPv4 addresses and remove duplicates. Parallel queries need a backup DNS server.',
    dns_failed: 'Could not apply DNS settings. Check the connection and previous settings.',
    dnsSaved: 'DNS settings saved.',
    blockQUIC: 'Block UDP/443',
    quicInfo:
      'Stops common QUIC traffic from the LAN, including direct exceptions. Changing this option restarts the connection.',
    legacyTitle: 'Import from Bloom 0.2.x',
    legacyInfo:
      'Choose a password-free .bloombackup file. It contains credentials. Use the local dashboard or an SSH tunnel. Bloom will show a preview first.',
    legacyFile: 'Legacy backup',
    legacyDirect: 'Include direct exceptions',
    legacyDirectHelp:
      'Matching domains and addresses may bypass the VPN. Use the command line to map device MAC addresses.',
    legacyPreview: 'Preview import',
    legacySubmit: 'Import data',
    legacyDone: 'Import complete. Review the server, DNS and rules before connecting.',
    legacyAfter: 'The VPN and automatic subscription refresh stay off.',
    legacyDNS: 'Check DNS settings. Unsupported resolvers, bypasses and hosts entries are excluded.',
    legacyNetwork: 'IPv6 forwarding is blocked. Automatic bypasses are excluded.',
    legacyDevices:
      'Device quotas, individual servers and device DNS settings are excluded. The default route uses the VPN.',
    legacyLists: 'Unsupported profiles, legacy lists and sections are excluded.',
    legacyDisabled: 'Disabled routing rules are excluded.',
    legacyGuard: 'While LAN protection is active, loss of the VPN blocks forwarding.',
    legacyAccess: 'Old proxy credentials, device IDs and shell access are excluded.',
    legacyEngine: 'Settings for AntiDPI, multiplexing and packet processing are excluded.',
    legacyJobs: 'Scheduled reboots, automatic Bloom updates and automatic server selection are disabled.',
    legacyNames: 'Check custom names, favorites and hidden servers. Some preferences could not be matched.',
    chooseAgain:
      'The previous selection could not be matched reliably. Select a server from the list before connecting.',
    legacyDropped:
      'Skipped {skippedServers} servers, {skippedSources} subscriptions, {skippedRules} rules and {skippedDirect} direct exceptions.',
    legacyMAC:
      'Devices without mapped IP addresses · {unmappedDevices}. Use -device-map when importing over SSH.',
    acceptChanges: 'Accept the listed changes',
    favoritesCount: 'Favorites',
    hiddenCount: 'Hidden',
    legacyAliases: 'Custom names',
    legacyDirectCount: 'Outside the VPN',
    legacyDNSList: 'Device DNS',
    legacyParallel: 'Both of the first two DNS servers will receive each query.',
    legacyQUIC: 'UDP/443 will be blocked for LAN devices.',
    migration_not_empty: 'This dashboard already has data. Import into an empty installation.',
    migration_review: 'Reopen the import and preview the file again before confirming.',
    migration_invalid:
      'Choose a password-free Bloom 0.2.x .bloombackup up to 8 MiB. Use the older Bloom version for password-protected backups.',
    migration_unsupported: 'No supported VLESS servers were found, or the catalog exceeds the limits.',
    guardArmed:
      'Startup protection is on. Forwarding and standard DNS will stay blocked if the service stops.',
    guardReady: 'Startup protection activates for a connection that Bloom will resume.',
    guard_failed: 'Could not set up startup protection. Check the router firewall rules.',
    updates: 'Updates',
    checkUpdate: 'Check for updates',
    doUpdate: 'Update',
    autoUpdate: 'Automatic updates',
    updateTiming: 'Install stable Bloom releases once a day.',
    updateIdle: 'Bloom checks stable releases from Vanilla-SilQ-HD/Bloom on GitHub.',
    updateChecking: 'Checking GitHub releases…',
    updateCurrent: 'No newer compatible stable release is available.',
    updateAvailable: 'Stable release {version} is available.',
    updateManual: 'Update the app manually for this installation.',
    updateInstalling: 'Installing the update. After restart, sign in with the new key from access.key.',
    updateTitle: 'Install Bloom {version}?',
    autoUpdateTitle: 'Enable automatic updates?',
    updateWarning:
      'Installation restarts the service and interrupts connections. You will need the new key from access.key to sign in. Save a backup first.',
    enableUpdate: 'Enable',
    update_failed:
      'Could not check or install the release. Check GitHub access, system time, certificates and free space.',
    update_unavailable: 'Update unavailable. Check for releases again.',
    update_busy: 'An update check or installation is already in progress.',
    backupTitle: 'Backup',
    backupInfo:
      'Save servers, subscriptions, rules and recovery settings in an encrypted file. The dashboard key, Xray and service configuration are excluded.',
    exportBackup: 'Create backup',
    importBackup: 'Restore',
    backupFile: 'Bloom file (.bloom)',
    chooseBackup: 'Choose file',
    backupPass: 'Backup password',
    repeatPass: 'Repeat password',
    exportHelp:
      'Use a unique password with at least 12 characters. You will need it to restore this backup.',
    importHelp: 'Choose an encrypted Bloom next backup. You can review its contents before restoring.',
    backupSummary:
      'Servers · {servers} / Subscriptions · {sources} / Rules · {rules} / Direct rules · {direct}.',
    replaceHelp:
      'This replaces your current data. The VPN, automatic selection and scheduled subscription refresh will stay off.',
    replaceMemory: 'Changes will only last until Bloom stops.',
    downloadBackup: 'Download backup',
    previewBackup: 'Review backup',
    replaceCatalog: 'Replace data',
    downloaded: 'Your encrypted backup is ready to download.',
    backupRestored: 'Settings restored. Review your rules before connecting.',
    backup_busy: 'A backup operation is already in progress.',
    backup_password: 'Use at least 12 characters and no more than 256 bytes.',
    passMismatch: 'The passwords do not match.',
    backup_invalid: 'Incorrect password, damaged file or unsupported format.',
    backup_failed: 'Could not create the backup.',
    restore_running: 'Disconnect the VPN and remove any forwarding block before restoring.',
    recovery: 'Recovery',
    recover: 'Restart Xray',
    recoverText: 'Restart Xray after a crash or a WAN connection change.',
    recoverLocal: 'Restart Xray if the process exits unexpectedly.',
    restore: 'Connect on startup',
    restoreText: 'Resume the VPN when Bloom starts unless you disconnected it manually.',
    auto: 'Automatic server selection',
    autoText: 'After two failed HTTPS checks, try another server from the same source. Also restarts Xray.',
    stats: 'Restarts · {restarts}  /  Server changes · {switches}',
    wanStats: 'WAN changes · {wanChanges}',
    repairStats: 'Rule repairs · {repairs}',
    routeWarning: 'LAN protection unverified',
    route_unverified:
      'Bloom could not verify or restore the LAN rules. Traffic may go directly to the internet. Check the router firewall and routes.',
    routeRetry:
      'Bloom is rechecking the rules for {lan}. Pause traffic on this network until protection is restored.',
    dnsResetRisk: 'A firewall reset may briefly send DNS queries to the router outside the VPN.',
    dnsUnknown: 'Bloom could not confirm that device DNS queries go through the VPN.',
    stopRetry: 'Stop retrying',
    interval: 'Check {host} every {seconds} s',
    retry: 'Retrying',
    restored: 'VPN started',
    checking: 'Checking HTTPS',
    healthy: 'HTTPS working',
    unreachable: 'HTTPS unreachable',
    no_alternate: 'No backup server',
    trying: 'Testing another server',
    autoSwitched: 'Server changed',
    need_probe: 'Set an HTTPS URL with -probe-url at startup to enable automatic selection.',
    need_state: 'Set a settings directory with -state at startup.',
    intent_failed: 'Could not save the connection state. Bloom may resume the previous state on startup.',
    rules: 'Routing',
    rulesIntro:
      'Your rules apply in order, followed by the VPN list and profile. DNS on port 53 stays in the VPN. UDP/443 blocking takes priority.',
    ruleMode: 'Interface {lan}. Rules apply while the VPN is on.',
    noLAN: 'Local proxy mode saves these rules. Start Bloom with -lan to apply them to your network.',
    expand: 'Show',
    collapse: 'Hide',
    kind: 'Match',
    domain: 'Domain',
    ip: 'Destination IP',
    device: 'Device',
    target: 'Value',
    action: 'Action',
    vpn: 'Use VPN',
    block: 'Block',
    direct: 'Direct',
    domainHelp:
      'Matches the domain and its subdomains when the name is visible in HTTP, TLS or QUIC. Hidden names may not match.',
    ipHelp: 'Enter an IPv4 address or a network prefix such as 198.51.100.0/24.',
    deviceHelp: 'Reserve a fixed IPv4 address for the device in DHCP and enter it here.',
    up: 'Move up',
    down: 'Move down',
    addRule: 'Add',
    apply: 'Apply',
    applyHint: 'Apply to save your changes.',
    applyLive: 'Xray will restart and close existing connections.',
    directTitle: 'Allow traffic outside the VPN?',
    directText:
      'Direct rules send matching traffic through your ISP. Sites will see your network’s public IP address.',
    rulesSaved: 'Rules saved.',
    bad_rule: 'Check the domain, IPv4 address or network prefix.',
    duplicate_rule: 'This condition already exists. Edit the existing rule.',
    rule_limit: 'You can add up to 256 rules.',
    rules_failed: 'Could not apply the rules. Previous settings restored.',
    logout: 'Sign out',
    local: 'Local dashboard',
    login: 'Dashboard',
    title: 'Your servers',
    intro: 'Manage VLESS servers and subscriptions. Choose how to route traffic when you start Bloom.',
    signIn: 'Sign in to Bloom',
    keyHint: 'Enter the access key from your terminal or the access.key file of the installed service.',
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
    importHint:
      'Paste a VLESS link with TLS or REALITY. Bloom supports TCP, WebSocket, HTTPUpgrade, gRPC and XHTTP. Vision requires TCP.',
    listHint:
      'Enter one VLESS link per line or paste a Base64 list. Bloom skips duplicates and unsupported links.',
    feedHint:
      'Bloom fetches the subscription directly over HTTPS. Only add trusted sources. Use Schedule to choose when to refresh.',
    listLabel: 'Server links',
    subscriptionURL: 'Subscription URL',
    subscribe: 'Load subscription',
    import: 'Import',
    servers: 'Servers',
    addServer: 'Add',
    editTitle: 'Replace link',
    newTitle: 'Add servers',
    search: 'Name, address or transport',
    transports: 'All transports',
    skipProtocol: 'Other protocols',
    skipSecurity: 'Missing or invalid TLS or REALITY',
    linkLimit: 'This link exceeds 4,096 bytes. Check that you copied one complete link.',
    useList: 'This text contains multiple lines. Choose List to add several links.',
    skipTransport: 'Incompatible transport',
    skipOptions: 'Unsupported options',
    skipInvalid: 'Invalid links',
    skipDuplicate: 'Duplicates',
    skipHidden: 'Hidden by you',
    skipSource: 'Skipped source',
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
      'IPv4 TCP and UDP from {lan} use VLESS by default. Your routing rules apply. IPv6 forwarding is blocked.',
    lanWarning: 'Connecting will apply your routing rules to traffic from {lan} and block IPv6 forwarding.',
    lanBlocked: 'Forwarding blocked',
    blockedHint: 'Xray has stopped. Reconnect or remove the block to restore normal routing.',
    releaseGuard: 'Remove block',
    releaseTitle: 'Restore normal routing?',
    releaseText:
      'Bloom will remove its rules. Devices on this network may connect to the internet directly.',
    routing: 'Interface {lan} · DNS over VLESS — {dns} · {firewall}',
    routingConfig: 'Interface {lan} · Configured DNS — {dns} · {firewall}',
    guardReview: 'Startup protection is on. Check the current LAN rules.',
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
    unsupported:
      'Bloom does not support one of the link options. Check the transport mode and extra settings.',
    unsupported_transport: 'Choose TCP, WebSocket, HTTPUpgrade, gRPC or XHTTP.',
    invalid_transport: 'Check the transport settings, including the path, host and gRPC service name.',
    transport_flow: 'Vision requires TCP. Check the flow setting in the original link.',
    transport_tls: 'WebSocket and HTTPUpgrade require TLS. For REALITY choose a TCP, gRPC or XHTTP server.',
    transport_alpn:
      'Check ALPN. WebSocket and HTTPUpgrade require http/1.1. gRPC and streaming XHTTP modes require h2 first.',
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
    storage_failed: 'Could not save settings. Check directory permissions and available space.',
    dns_fence_failed:
      'Connection cancelled. Bloom could not protect DNS across a firewall reset. Check port-based routing support and priority 0 conflicts.',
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
let pickedLanguage = false;
let auth = '';
try {
  const saved = localStorage.getItem('bloom.lang');
  if (['ru', 'en'].includes(saved)) {
    language = saved;
    pickedLanguage = true;
  }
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
const transportNames = {
  tcp: 'TCP',
  ws: 'WebSocket',
  httpupgrade: 'HTTPUpgrade',
  grpc: 'gRPC',
  xhttp: 'XHTTP',
};
const protocolLabel = (p) =>
  [transportNames[p.transport], p.security.toUpperCase(), p.flow && 'Vision'].filter(Boolean).join(' · ');
const skipLabels = {
  protocol: 'skipProtocol',
  security: 'skipSecurity',
  transport: 'skipTransport',
  options: 'skipOptions',
  invalid: 'skipInvalid',
  duplicate: 'skipDuplicate',
  hidden: 'skipHidden',
  source: 'skipSource',
};
function skipSummary(reasons) {
  return Object.entries(skipLabels)
    .filter(([key]) => reasons?.[key] > 0)
    .map(([key, label]) => t(label) + ' — ' + reasons[key])
    .join(' · ');
}
function showNotice(key) {
  $('notice').hidden = !key;
  fill('noticeTitle', key ? format(key, totals) : '');
  const extra = key && key === message ? skipSummary(totals.reasons) : '';
  $('skipSummary').hidden = !extra;
  fill('skipSummary', extra);
}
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
    for (const id of ['legacyDialog', 'serverDialog', 'dnsDialog', 'scheduleDialog']) $(id).close();
    resetLegacy();
    $('dnsForm').reset();
    $('sourceSchedules').replaceChildren();
    fill('activeRegion', '');
    fill('planStatus', '');
    $('serverForm').reset();
    $('backupDialog').close();
    clearBackup();
    $('proceed').onclick = null;
    resetRules();
    $('rulePanel').hidden = true;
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
      'ruleList',
      'recoveryInfo',
      'ruleMode',
      'healthState',
      'updateStatus',
      'appVersion',
      'activePrimary',
      'activeMode',
      'activeBackups',
      'dnsHint',
      'renameHost',
      'serverList',
      'filter',
      'transportFilter',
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

function announce(key, error = false, details = {}) {
  message = key;
  isError = error;
  totals = details;
  $('notice').classList.toggle('error', error);
  showNotice(key);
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
  $('selectNotice').hidden = !state.needsSelection;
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
    fill(
      'protocol',
      'VLESS · ' + protocolLabel(profile) + (profile.transportMode ? ' · ' + profile.transportMode : ''),
    );
    const source = sources.find((s) => s.key === profile.source);
    fill('sourceName', source ? format('from', { source: source.host }) : '');
  } else {
    for (const id of ['name', 'serverAddr', 'sni', 'protocol', 'sourceName']) fill(id, '');
  }
}

const feedDate = (time) =>
  time
    ? new Date(time * 1000).toLocaleString(language, { dateStyle: 'short', timeStyle: 'short' })
    : t('unknownDate');

function intervalChoices(select, selected, source) {
  select.replaceChildren();
  if (source) {
    const hint = source.providerHours
      ? format('feedProvider', { hours: source.providerHours })
      : t('feedAuto');
    select.add(new Option(format('autoInterval', { hint }), '0'));
    select.add(new Option(t('manualOnly'), '-1'));
  }
  for (const hours of [1, 3, 6, 12, 24])
    select.add(new Option(format('eachHours', { hours }), String(hours)));
  select.value = String(selected);
}
$('scheduleBtn').onclick = () => {
  if (!state || busy || offline) return;
  $('scheduleEnabled').checked = state.schedule.enabled;
  intervalChoices($('scheduleHours'), state.schedule.hours);
  $('sourceSchedules').replaceChildren(
    ...state.sources.map((s, i) => {
      const row = elem('label', 'period');
      const select = elem('select', '');
      select.dataset.source = s.key;
      intervalChoices(select, s.refreshHours, s);
      row.append(elem('span', '', String(i + 1) + ' · ' + s.host), select);
      return row;
    }),
  );
  fill('scheduleFoot', t('scheduleHintAuto') + (state.persistent ? '' : ' ' + t('replaceMemory')));
  $('scheduleDialog').showModal();
  $('scheduleDialog').scrollTop = 0;
};
$('scheduleDialog').onclose = () => $('sourceSchedules').replaceChildren();
$('scheduleForm').onsubmit = (e) => {
  e.preventDefault();
  if (busy || !state || offline) return;
  const intervals = Object.fromEntries(
    [...$('sourceSchedules').querySelectorAll('select')].map((el) => [el.dataset.source, Number(el.value)]),
  );
  const enabled = $('scheduleEnabled').checked;
  $('scheduleDialog').close();
  perform('schedule', {
    schedule: { enabled, hours: Number($('scheduleHours').value) },
    intervals,
    confirm: enabled,
  });
};

function renderLibrary() {
  const { servers, sources, profile, running } = state;
  $('library').hidden = !servers.length;
  const q = $('search').value.trim().toLowerCase();
  const filter = $('filter');
  const transport = $('transportFilter');
  const disabled = !!busy || offline || editing;
  const version = JSON.stringify([
    language,
    servers,
    sources,
    state.schedule,
    profile?.key,
    running,
    disabled,
    filter.value,
    transport.value,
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
  filter.hidden = !sources.length && !servers.some((s) => s.favorite);
  const previous = filter.value;
  filter.replaceChildren(new Option(t('all'), ''), new Option(t('manual'), 'manual'));
  for (const s of sources) filter.append(new Option(s.host, s.key));
  if (servers.some((s) => s.favorite)) filter.append(new Option(t('favorites'), 'favorites'));
  if ([...filter.options].some((o) => o.value === previous)) filter.value = previous;
  const networks = Object.keys(transportNames).filter((key) => servers.some((s) => s.transport === key));
  const chosen = transport.value;
  transport.hidden = networks.length < 2;
  transport.setAttribute('aria-label', t('transports'));
  transport.replaceChildren(
    new Option(t('transports'), ''),
    ...networks.map((k) => new Option(transportNames[k], k)),
  );
  if (!transport.hidden && networks.includes(chosen)) transport.value = chosen;
  const rows = [];
  for (const s of servers) {
    if (
      filter.value === 'favorites' ? !s.favorite : filter.value && filter.value !== (s.source || 'manual')
    )
      continue;
    if (transport.value && transport.value !== s.transport) continue;
    if (
      ![s.name, hostPort(s), s.sni, s.transport, protocolLabel(s), s.transportMode].some((v) =>
        v?.toLowerCase().includes(q),
      )
    )
      continue;
    const selected = s.key === profile?.key;
    const row = elem('div', 'entry' + (selected ? ' current' : ''));
    const details = elem('div', 'details');
    const name = elem('b', '', s.name);
    name.dir = 'auto';
    const identity = elem('div', 'identity');
    const star = elem('button', 'favorite');
    star.append(icon('star'));
    star.title = t(s.favorite ? 'unfavorite' : 'favorite');
    star.disabled = disabled;
    star.setAttribute('aria-label', star.title + ' · ' + s.name);
    star.setAttribute('aria-pressed', String(!!s.favorite));
    star.onclick = () => perform('favorite', { id: s.key, favorite: !s.favorite });
    const edit = elem('button', 'serverPrefs');
    edit.title = t('rename');
    edit.disabled = disabled;
    edit.setAttribute('aria-label', t('rename') + ' · ' + s.name);
    edit.onclick = () => editServer(s);
    edit.append(icon('edit'));
    identity.append(star, name, edit);
    details.append(identity, elem('small', '', hostPort(s)));
    const mark = elem('span', 'protocol', protocolLabel(s));
    if (s.transportMode) mark.title = s.transportMode;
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
  $('scheduleBtn').disabled = disabled;
  fill('planStatus', state.schedule.enabled ? format('planOn', state.schedule) : t('planOff'));
  $('sourceList').replaceChildren(
    ...sources.map((s) => {
      const row = elem('div', 'entry feed');
      const details = elem('div', 'details');
      const date = feedDate(s.updated);
      details.append(elem('b', '', s.host), elem('small', '', format('sourceInfo', { ...s, date })));
      const skipped = skipSummary(s.reasons);
      if (skipped) details.append(elem('small', 'skipInfo', skipped));
      if (s.refreshing) details.append(elem('small', 'feedNext', t('refreshingNow')));
      else if (s.nextRefresh) {
        if (s.lastError) {
          details.append(
            elem('small', 'failedFeed', t(s.lastError === 'active_changed' ? 'refreshHeld' : s.lastError)),
          );
          const reasons = skipSummary(s.failedReasons);
          if (reasons) details.append(elem('small', 'failedFeed', reasons));
        }
        details.append(
          elem(
            'small',
            'feedNext',
            format(s.lastError ? 'retryRefresh' : 'nextRefresh', { date: feedDate(s.nextRefresh) }),
          ),
        );
      } else if (state.schedule.enabled) details.append(elem('small', '', t('manualOnly')));
      if (s.hidden) {
        const show = elem('button', 'quiet showHidden', format('showHidden', { count: s.hidden }));
        show.onclick = () => perform('show-hidden', { id: s.key });
        show.disabled = disabled;
        details.append(show);
      }
      const refresh = elem('button', 'choose', t('refresh'));
      refresh.prepend(icon('refresh'));
      refresh.disabled = disabled || sources.some((src) => src.refreshing);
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

const optionNames = ['recover', 'restore', 'auto'];
function renderRecovery(disabled) {
  const { engine, options, monitor, persistent, probeHost, running } = state;
  for (const id of optionNames) {
    const implied = id === 'recover' && options.auto && !!probeHost;
    $(id).checked = implied || options[id];
    $(id).disabled =
      disabled ||
      implied ||
      (!options[id] && (!engine || (id === 'restore' && !persistent) || (id === 'auto' && !probeHost)));
  }
  fill('recoverText', t(state.gateway ? 'recoverText' : 'recoverLocal'));
  fill('restoreText', t(persistent ? 'restoreText' : 'need_state'));
  fill('autoText', t(probeHost ? 'autoText' : 'need_probe'));
  const code = offline
    ? 'unknown'
    : state.gateway?.routeError
      ? 'routeWarning'
      : !running && monitor.state !== 'retry'
        ? 'inactive'
        : monitor.state;
  fill('healthState', code ? t(code === 'switched' ? 'autoSwitched' : code) : '');
  $('healthState').hidden = !code;
  const info = [format('stats', monitor)];
  if (state.gateway) info.push(format('wanStats', monitor));
  if (state.gateway?.repairs) info.push(format('repairStats', state.gateway));
  if (options.auto && probeHost)
    info.push(format('interval', { host: probeHost, seconds: monitor.interval }));
  fill('recoveryInfo', info.join(' · '));
}
for (const id of optionNames)
  $(id).onchange = () => {
    const options = { ...state.options, [id]: $(id).checked };
    perform('options', { options });
  };

const regionKeys = {
  vpn: 'regionVPN',
  russia: 'regionRU',
  'russia-noads': 'regionClean',
  'blocked-only': 'regionBlocked',
  'lists-only': 'regionLists',
};
const regionTitle = (mode) => t(regionKeys[mode]);
const regionCaution = (mode) =>
  t(mode === 'lists-only' || mode === 'blocked-only' ? 'regionDefaultDirect' : 'regionDirect');
function listEntries() {
  return $('vpnList')
    .value.split(/\r?\n/)
    .map((x) => x.trim())
    .filter((x) => x && !x.startsWith('#'));
}
function listTooLarge(raw) {
  return (
    raw.length > 262144 ||
    new TextEncoder().encode(raw).length > 262144 ||
    raw.replace(/\n$/, '').split('\n').length > 4096
  );
}
function listProblem(key = '') {
  const field = $('vpnList');
  const hint = $('vpnListError');
  hint.hidden = !key;
  field.setAttribute('aria-invalid', String(!!key));
  if (!key) {
    delete hint.dataset.i;
    hint.textContent = '';
    return;
  }
  $('listBox').open = true;
  hint.dataset.i = key;
  hint.textContent = t(key);
  field.focus();
  hint.scrollIntoView({ block: 'nearest' });
}
function renderRegion(disabled) {
  if (draft === null) {
    $('region').value = state.region;
    const original = state.vpnList.join('\n');
    if ($('vpnList').value !== original) $('vpnList').value = original;
  }
  $('region').disabled = $('vpnList').disabled = disabled;
  const mode = $('region').value;
  fill('regionHint', t(regionKeys[mode] + 'Hint'));
  $('regionCaution').hidden = mode === 'vpn';
  fill('regionCaution', mode === 'vpn' ? '' : regionCaution(mode));
  $('regionSources').hidden = mode === 'vpn' || mode === 'lists-only';
  fill('regionSources', format('regionSources', { date: state.regionDate }));
  fill('vpnListCount', String(listEntries().length));
}
function editRegion() {
  listProblem();
  draft ??= state.rules.slice();
  if ($('region').value === 'lists-only' && !listEntries().length) $('listBox').open = true;
  renderRules(!!busy || offline);
}
$('region').onchange = editRegion;
$('vpnList').oninput = editRegion;
// Validate the full clipboard input before the browser can drop line breaks
// in a password field or spend time inserting thousands of paragraphs.
function pasteText(event) {
  const text = event.clipboardData?.getData('text/plain');
  if (!text) return;
  const field = event.currentTarget;
  const chunk = text.replace(/\r\n?/g, '\n');
  const next = field.value.slice(0, field.selectionStart) + chunk + field.value.slice(field.selectionEnd);
  if (field.id === 'vpnList' && listTooLarge(next)) {
    event.preventDefault();
    return listProblem('list_limit');
  }
  if (field.id !== 'vpnList' && !validImport(next, field.id === 'bulk')) {
    event.preventDefault();
    return;
  }
  if (field.id !== 'link' && chunk.length > 2048 && chunk.includes('\n')) {
    event.preventDefault();
    field.setRangeText(chunk, field.selectionStart, field.selectionEnd, 'end');
    field.dispatchEvent(new Event('input', { bubbles: true }));
  }
}
for (const name of ['vpnList', 'link', 'bulk']) $(name).onpaste = pasteText;

let draft = null,
  editingRule = -1,
  rulesVersion = '';
function resetRules(keepDraft = false) {
  listProblem();
  if (!keepDraft) {
    draft = null;
    $('vpnList').value = '';
    $('region').value = 'vpn';
    if (!state) $('listBox').open = false;
  }
  editingRule = -1;
  rulesVersion = '';
  $('ruleForm').reset();
}
function ruleInputs() {
  const kind = $('ruleKind').value;
  $('ruleTarget').placeholder = { domain: 'example.org', ip: '198.51.100.0/24', device: '192.168.1.25' }[
    kind
  ];
  fill('kindHelp', t(kind + 'Help'));
  fill('addRule', t(editingRule < 0 ? 'addRule' : 'save'));
}
function editRules(index, op) {
  const rules = draft ?? state.rules;
  if (op === 'edit') {
    const { kind, target, action } = rules[index];
    editingRule = index;
    $('ruleKind').value = kind;
    $('ruleTarget').value = target;
    $('ruleAction').value = action;
    $('ruleTarget').focus();
  } else {
    draft = rules.slice();
    const [item] = draft.splice(index, 1);
    if (op !== 'remove') draft.splice(index + (op === 'up' ? -1 : 1), 0, item);
    resetRules(true);
  }
  renderRules(false);
}
function renderRules(disabled) {
  const open = !$('rulePanel').hidden;
  const rules = draft ?? state.rules;
  $('toggleRules').setAttribute('aria-expanded', String(open));
  fill('toggleRules', t(open ? 'collapse' : 'expand'));
  fill('ruleCount', String(rules.length));
  fill('activeRegion', format('regionStatus', { name: regionTitle(state.region) }));
  $('activeRegion').classList.toggle('splitRoute', state.region !== 'vpn');
  if (!open) return;
  renderRegion(disabled);
  ruleInputs();
  $('rulesIntro').hidden = !state.gateway;
  fill('rulesIntro', state.gateway ? t('rulesIntro') : '');
  fill('ruleMode', state.gateway ? format('ruleMode', state.gateway) : t('noLAN'));
  fill('applyHint', t(state.gateway && state.running ? 'applyLive' : 'applyHint'));
  $('ruleActions').hidden = draft === null && editingRule < 0;
  for (const el of $('ruleForm').elements) el.disabled = disabled;
  $('discardRules').disabled = disabled;
  $('applyRules').disabled = disabled || draft === null || editingRule >= 0;
  const version = JSON.stringify([rules, language, disabled, editingRule]);
  if (version === rulesVersion) return;
  rulesVersion = version;
  $('ruleList').replaceChildren(
    ...rules.map(({ target, kind, action }, i) => {
      const row = elem('div', 'policyRow' + (editingRule === i ? ' current' : ''));
      const entry = elem('div', 'details');
      entry.append(elem('b', '', target), elem('small', '', t(kind)));
      const controls = elem('div', 'controls');
      for (const op of ['up', 'down', 'edit', 'remove']) {
        const button = elem('button', 'trash ' + op);
        button.title = t(op);
        button.setAttribute('aria-label', t(op) + ' · ' + target);
        button.append(icon(op === 'remove' ? 'trash' : op));
        button.disabled =
          disabled || editingRule >= 0 || (op === 'up' && !i) || (op === 'down' && i === rules.length - 1);
        button.onclick = () => editRules(i, op);
        controls.append(button);
      }
      row.append(
        elem('span', 'rank', String(i + 1)),
        entry,
        elem('span', 'protocol ' + action, t(action)),
        controls,
      );
      return row;
    }),
  );
}
$('toggleRules').onclick = () => {
  $('rulePanel').hidden = !$('rulePanel').hidden;
  renderRules(!!busy || offline);
};
$('ruleKind').onchange = ruleInputs;
$('ruleForm').onsubmit = (e) => {
  e.preventDefault();
  const rule = {
    kind: $('ruleKind').value,
    target: $('ruleTarget').value.trim(),
    action: $('ruleAction').value,
  };
  draft = (draft ?? state.rules).slice();
  draft[editingRule < 0 ? draft.length : editingRule] = rule;
  resetRules(true);
  renderRules(false);
};
$('discardRules').onclick = () => {
  resetRules(editingRule >= 0);
  announce('');
  render();
};
$('applyRules').onclick = () => {
  if (!draft) return;
  if (listTooLarge($('vpnList').value)) return listProblem('list_limit');
  const region = $('region').value,
    vpnList = listEntries();
  if (region === 'lists-only' && !vpnList.length && !draft.some((r) => r.action === 'vpn'))
    return listProblem('empty_vpn_list');
  listProblem();
  const regional = region !== 'vpn';
  const save = () => perform('rules', { rules: draft, region, vpnList, confirmDirect: regional });
  if (!regional && !draft.some((r) => r.action === 'direct')) return save();
  fill(
    'confirmTitle',
    regional ? format('regionConfirm', { name: regionTitle(region) }) : t('directTitle'),
  );
  fill(
    'confirmText',
    regional ? t(regionKeys[region] + 'Hint') + ' ' + regionCaution(region) : t('directText'),
  );
  fill('proceed', t('apply'));
  $('proceed').onclick = () => {
    $('confirm').close();
    save();
  };
  $('confirm').showModal();
};

let editedServer = '',
  legacyReview = null;
for (const btn of document.querySelectorAll('[data-close]'))
  btn.onclick = () => $(btn.dataset.close).close();
function editServer(s) {
  editedServer = s.key;
  fill('renameHost', hostPort(s));
  $('nickname').value = s.name;
  $('hideServer').hidden =
    !s.source ||
    s.key === state.profile?.key ||
    state.sources.find((src) => src.key === s.source)?.count <= 1;
  $('serverDialog').showModal();
  $('nickname').select();
}
$('serverForm').onsubmit = (e) => {
  e.preventDefault();
  const id = editedServer,
    name = $('nickname').value.trim();
  $('serverDialog').close();
  perform('rename', { id, name });
};
$('hideServer').onclick = () => {
  const id = editedServer;
  $('serverDialog').close();
  perform('hide', { id });
};
$('serverDialog').onclose = () => {
  $('serverForm').reset();
  fill('renameHost', '');
  editedServer = '';
};
function renderNetwork(disabled) {
  const g = state.gateway;
  $('reconnect').hidden = !state.running;
  $('reconnect').disabled = disabled || editing;
  if (!g) return;
  $('changeDNS').disabled = $('blockQUIC').disabled = disabled || g.pending;
  $('blockQUIC').checked = state.blockQUIC;
  fill('activePrimary', g.dns);
  fill('activeBackups', g.fallbacks?.join(', ') || t('noBackups'));
  fill('activeMode', t(g.parallel ? 'dnsParallel' : g.fallbacks?.length ? 'dnsSequential' : 'dnsOne'));
  fill(
    'dnsHint',
    g.routeError
      ? t('dnsUnknown')
      : t(state.running ? 'dnsVia' : g.armed || g.guarded ? 'dnsHeld' : 'dnsStopped') +
          (g.lastDNS ? ' ' + format('lastDNS', { dns: g.lastDNS }) : '') +
          ((g.guarded || g.armed) && !g.resetGuard ? ' ' + t('dnsResetRisk') : ''),
  );
}
$('reconnect').onclick = () => perform('reconnect');
$('blockQUIC').onchange = () => perform('quic', { blockQUIC: $('blockQUIC').checked });
$('changeDNS').onclick = () => {
  const g = state.gateway;
  $('dnsPrimary').value = g.dns;
  $('dnsBackups').value = g.fallbacks?.join(', ') || '';
  $('dnsParallel').checked = g.parallel;
  $('dnsWarning').hidden = true;
  $('dnsDialog').showModal();
};
$('dnsDialog').onclose = () => $('dnsForm').reset();
$('dnsForm').onsubmit = (e) => {
  e.preventDefault();
  const primary = $('dnsPrimary').value.trim(),
    fallbacks = $('dnsBackups')
      .value.trim()
      .split(/[,\s]+/)
      .filter(Boolean),
    parallel = $('dnsParallel').checked;
  const all = [primary, ...fallbacks];
  const valid = (ip) => {
    const fields = ip.split('.');
    return (
      fields.length === 4 &&
      fields.every((s) => /^(0|[1-9]\d{0,2})$/.test(s) && Number(s) <= 255) &&
      Number(fields[0]) > 0 &&
      Number(fields[0]) < 224 &&
      fields[0] !== '127' &&
      !ip.startsWith('169.254.')
    );
  };
  if (
    !all.every(valid) ||
    new Set(all).size !== all.length ||
    fallbacks.length > 3 ||
    (parallel && !fallbacks.length)
  ) {
    fill('dnsWarning', t('bad_dns'));
    $('dnsWarning').hidden = false;
    return;
  }
  $('dnsDialog').close();
  perform('dns', { dns: { primary, fallbacks, parallel } });
};

function resetLegacy() {
  legacyReview = null;
  $('legacyForm').reset();
  $('legacySubmit').disabled = false;
  $('legacyStart').hidden = false;
  $('legacyReview').hidden = $('legacyError').hidden = true;
  $('legacyFile').required = true;
  $('acceptPartial').required = false;
  for (const id of ['legacyCounts', 'legacyWarnings', 'legacyError', 'legacyResult', 'legacyAfter'])
    fill(id, '');
  fill('legacyName', t('chooseBackup'));
  fill('legacySubmit', t('legacyPreview'));
}
$('migrateBtn').onclick = () => {
  resetLegacy();
  $('legacyDialog').showModal();
};
$('legacyDialog').onclose = resetLegacy;
$('legacyDialog').oncancel = (e) => {
  if (busy) e.preventDefault();
};
$('legacyFile').onchange = () => fill('legacyName', $('legacyFile').files[0]?.name || t('chooseBackup'));
function reviewLegacy(response) {
  const s = response.summary;
  legacyReview = response;
  $('legacyStart').hidden = true;
  $('legacyReview').hidden = false;
  $('legacyFile').required = false;
  fill('legacyResult', format('backupSummary', s));
  for (const [label, val] of [
    ['favoritesCount', s.favorites],
    ['legacyAliases', s.renamed],
    ['legacyProfile', s.suggestedRegion && regionTitle(s.suggestedRegion)],
    ['hiddenCount', s.hidden],
    ['legacyDNSList', s.dns && [response.dns.primary, ...(response.dns.fallbacks || [])].join(', ')],
    ['legacyDirectCount', response.directTargets?.join(', ')],
  ]) {
    if (!val && val !== 0) continue;
    const item = elem('div', '');
    item.append(elem('dt', '', t(label)), elem('dd', '', val));
    $('legacyCounts').append(item);
  }
  const warnings = s.warnings.map(t);
  if (response.dns.parallel) warnings.push(t('legacyParallel'));
  if (response.blockQUIC) warnings.push(t('legacyQUIC'));
  if (s.requiresSelection) warnings.unshift(t('chooseAgain'));
  if (s.skippedServers + s.skippedSources + s.skippedRules + s.skippedDirect)
    warnings.push(format('legacyDropped', s));
  if (s.reasons) warnings.push(skipSummary(s.reasons));
  if (s.unmappedDevices) warnings.push(format('legacyMAC', s));
  if (s.direct) warnings.push(t('directText'));
  $('legacyWarnings').replaceChildren(...warnings.map((v) => elem('li', '', v)));
  $('legacyWarnings').hidden = !warnings.length;
  $('partialOption').hidden = !response.partial;
  $('acceptPartial').required = response.partial;
  fill('legacyAfter', t('legacyAfter') + (state.persistent ? '' : ' ' + t('replaceMemory')));
  $('legacyDialog').scrollTop = 0;
}
$('acceptPartial').onchange = () => {
  $('legacySubmit').disabled = !$('acceptPartial').checked;
};
$('legacyForm').onsubmit = async (e) => {
  e.preventDefault();
  if (busy) return;
  const file = $('legacyFile').files[0],
    direct = $('legacyDirect').checked;
  const reviewing = !legacyReview;
  const action = reviewing ? 'migrate-preview' : 'migrate';
  busy = action;
  epoch++;
  $('legacyError').hidden = true;
  for (const control of $('legacyForm').elements) control.disabled = true;
  fill('legacySubmit', t('loading'));
  try {
    if (!file || file.size > 8 * 1024 * 1024 || file.size < 57) throw new Error('migration_invalid');
    const body = { file: await readBackup(file), direct };
    if (!reviewing)
      Object.assign(body, {
        confirm: true,
        ticket: legacyReview.ticket,
        acceptPartial: $('acceptPartial').checked,
      });
    const result = await request(action, body);
    if (reviewing) {
      reviewLegacy(result);
      return;
    }
    state = result;
    if (!pickedLanguage && ['ru', 'en'].includes(result.locale)) language = result.locale;
    received = performance.now();
    diagnostic = listVersion = '';
    resetRules();
    hideImport();
    $('search').value = $('filter').value = $('transportFilter').value = '';
    $('legacyDialog').close();
    announce('legacyDone');
  } catch (e) {
    const code = Object.hasOwn(words.en, e.message) ? e.message : 'unavailable';
    if (code === 'login_required') {
      storeSession('');
      announce(code, true);
      return;
    }
    if (!reviewing) resetLegacy();
    fill(
      'legacyError',
      [t(code === 'backup_invalid' ? 'migration_invalid' : code), skipSummary(e.reasons)]
        .filter(Boolean)
        .join(' '),
    );
    $('legacyError').hidden = false;
  } finally {
    busy = '';
    for (const control of $('legacyForm').elements) control.disabled = false;
    $('legacySubmit').disabled = !!legacyReview?.partial && !$('acceptPartial').checked;
    fill('legacySubmit', t(legacyReview ? 'legacySubmit' : 'legacyPreview'));
    render();
  }
};

function renderMaintenance(disabled) {
  const { gateway, updates } = state;
  $('guardInfo').hidden = !gateway?.bootGuard;
  $('guardInfo').classList.toggle('warn', !!gateway?.guardError || !!gateway?.routeError);
  $('guardInfo').querySelector('span').textContent = gateway?.bootGuard
    ? t(
        gateway.guardError
          ? 'guard_failed'
          : gateway.armed
            ? gateway.routeError
              ? 'guardReview'
              : 'guardArmed'
            : 'guardReady',
      )
    : '';
  fill('appVersion', state.version);
  const code = busy === 'check-update' ? 'checking' : updates.state;
  const message =
    {
      checking: 'updateChecking',
      current: 'updateCurrent',
      available: 'updateAvailable',
      installing: 'updateInstalling',
      failed: 'update_failed',
    }[code] || 'updateIdle';
  fill(
    'updateStatus',
    format(message, { version: updates.available }) +
      (code === 'available' && !updates.managed ? ' ' + t('updateManual') : ''),
  );
  const locked = disabled || code === 'installing' || code === 'checking';
  $('checkUpdate').disabled = locked;
  $('updateOption').hidden = !updates.managed;
  $('autoUpdate').disabled = locked;
  $('autoUpdate').checked = updates.auto;
  $('applyUpdate').hidden = !updates.managed || code !== 'available';
  $('applyUpdate').disabled = locked;
  $('exportBackup').disabled = $('importBackup').disabled = disabled || code === 'installing';
}
function confirmUpdate(auto) {
  const version = state.updates.available;
  fill('confirmTitle', auto ? t('autoUpdateTitle') : format('updateTitle', { version }));
  fill('confirmText', t('updateWarning'));
  fill('proceed', t(auto ? 'enableUpdate' : 'doUpdate'));
  $('proceed').onclick = () => {
    $('confirm').close();
    perform(
      auto ? 'auto-update' : 'update',
      auto ? { enabled: true, confirm: true } : { version, confirm: true },
    );
  };
  $('confirm').showModal();
}
$('checkUpdate').onclick = () => perform('check-update');
$('applyUpdate').onclick = () => confirmUpdate(false);
$('autoUpdate').onchange = () => {
  if (!$('autoUpdate').checked) return perform('auto-update', { enabled: false });
  $('autoUpdate').checked = false;
  confirmUpdate(true);
};

let restoring = false,
  restoreMode = '',
  reviewed = false;
function clearBackup() {
  $('backupForm').reset();
  restoreMode = '';
  $('restoreRegionOption').hidden = true;
  $('restoreRegion').required = false;
  fill('restoreRegionText', '');
  fill('backupName', t('chooseBackup'));
  for (const id of ['backupError', 'backupReview']) {
    $(id).hidden = true;
    fill(id, '');
  }
  reviewed = false;
}
function showBackup(restore) {
  clearBackup();
  restoring = restore;
  fill('backupHeading', t(restore ? 'importBackup' : 'exportBackup'));
  fill('backupHelp', t(restore ? 'importHelp' : 'exportHelp'));
  $('passAgainWrapper').hidden = restore;
  $('backupFile').required = restore;
  $('repeatPass').required = !restore;
  $('passWrapper').hidden = false;
  $('fileWrapper').hidden = !restore;
  fill('backupSubmit', t(restore ? 'previewBackup' : 'downloadBackup'));
  $('backupDialog').showModal();
  $(restore ? 'backupFile' : 'backupPass').focus();
}
function readBackup(file) {
  return new Promise((resolve, reject) => {
    if (!file || file.size > 8 * 1024 * 1024 + 56 || file.size < 57)
      return reject(new Error('backup_invalid'));
    const reader = new FileReader();
    reader.onload = () => resolve(reader.result.split(',')[1]);
    reader.onerror = () => reject(new Error('backup_invalid'));
    reader.readAsDataURL(file);
  });
}
$('backupDialog').onclose = clearBackup;
$('backupFile').onchange = () => fill('backupName', $('backupFile').files[0]?.name || t('chooseBackup'));
$('backupDialog').oncancel = (e) => {
  if (busy) e.preventDefault();
};
$('exportBackup').onclick = () => showBackup(false);
$('importBackup').onclick = () => showBackup(true);
$('backupCancel').onclick = () => $('backupDialog').close();
$('backupForm').onsubmit = async (e) => {
  e.preventDefault();
  if (busy) return;
  const action = !restoring ? 'backup' : reviewed ? 'restore' : 'restore-preview';
  busy = action;
  epoch++;
  $('backupError').hidden = true;
  $('backupCancel').disabled = $('backupSubmit').disabled = true;
  fill('backupSubmit', t('loading'));
  const password = $('backupPass').value;
  const file = $('backupFile').files[0];
  for (const id of ['backupFile', 'backupPass', 'repeatPass']) $(id).disabled = true;
  try {
    if (Array.from(password.trim()).length < 12 || new TextEncoder().encode(password).length > 256)
      throw new Error('backup_password');
    if (!restoring && password !== $('repeatPass').value) throw new Error('passMismatch');
    const result = await request(
      action,
      restoring
        ? {
            password,
            file: await readBackup(file),
            confirm: reviewed,
            confirmRegion: $('restoreRegion').checked ? restoreMode : '',
          }
        : { password },
    );
    if (action === 'restore-preview') {
      reviewed = true;
      $('passWrapper').hidden = $('fileWrapper').hidden = true;
      $('backupReview').hidden = false;
      fill(
        'backupHelp',
        format('backupSummary', result) +
          (result.vpnList ? ' ' + format('reviewList', { count: result.vpnList }) : ''),
      );
      restoreMode = result.region || '';
      $('restoreRegionOption').hidden = !restoreMode;
      $('restoreRegion').required = !!restoreMode;
      if (restoreMode)
        fill(
          'restoreRegionText',
          format('restoreRegion', { name: regionTitle(restoreMode) }) + ' ' + regionCaution(restoreMode),
        );
      fill('backupReview', t('replaceHelp') + (state.persistent ? '' : ' ' + t('replaceMemory')));
      return;
    }
    if (action === 'backup') {
      const link = document.createElement('a');
      link.href = URL.createObjectURL(result);
      link.download = 'Bloom-next-' + new Date().toISOString().slice(0, 10) + '.bloom';
      link.click();
      setTimeout(() => URL.revokeObjectURL(link.href), 30000);
      announce('downloaded');
    } else {
      state = result;
      received = performance.now();
      diagnostic = listVersion = '';
      hideImport();
      resetRules();
      $('search').value = $('filter').value = $('transportFilter').value = '';
      if (!pickedLanguage && ['ru', 'en'].includes(result.locale)) language = result.locale;
      announce('backupRestored');
    }
    $('backupDialog').close();
  } catch (e) {
    const code = Object.hasOwn(words.en, e.message) ? e.message : 'unavailable';
    if (code === 'login_required') {
      storeSession('');
      announce(code, true);
      return;
    }
    fill('backupError', t(code));
    $('backupError').hidden = false;
  } finally {
    busy = '';
    for (const id of ['backupFile', 'backupPass', 'repeatPass', 'backupCancel', 'backupSubmit'])
      $(id).disabled = false;
    fill('backupSubmit', t(reviewed ? 'replaceCatalog' : restoring ? 'previewBackup' : 'downloadBackup'));
    if (reviewed) $('backupCancel').focus();
    render();
  }
};

function retrying() {
  return (
    !state.running &&
    state.monitor.wanted &&
    (state.options.recover || (state.options.auto && state.probeHost))
  );
}
function render() {
  document.documentElement.lang = language;
  for (const lang of ['en', 'ru']) $(lang).setAttribute('aria-pressed', String(lang === language));
  for (const node of document.querySelectorAll('[data-i]')) node.textContent = t(node.dataset.i);
  const inside = !!state;
  document.body.classList.toggle('inside', inside);
  const unsafe = !!state?.gateway?.routeError && !offline;
  document.body.classList.toggle('running', !!state?.running && !offline && !unsafe);
  document.body.classList.toggle('route-warning', unsafe);
  for (const id of [
    'facts',
    'logout',
    'profileCard',
    'diagnostics',
    'powerBtn',
    'recovery',
    'policy',
    'maintenance',
  ])
    $(id).hidden = !inside;
  $('loginCard').hidden = $('welcome').hidden = inside;
  $('login').querySelector('button').disabled = !!busy;
  $('logout').disabled = !!busy;
  const gate = state?.gateway;
  $('network').hidden = !gate;
  $('reconnect').hidden = !state?.running;
  $('migrateBtn').hidden = !state?.importable;
  $('hero').classList.toggle('router', !!gate);
  fill('mode', gate ? 'LAN · ' + gate.lan : inside ? 'SOCKS5 · TCP' : t('login'));
  fill('local', t('local'));
  $('library').hidden = !inside;
  $('releaseGuard').hidden =
    !gate || state.running || (!gate.guarded && !gate.pending && !gate.armed && !gate.guardError);
  const notice = offline ? 'unavailable' : unsafe ? 'route_unverified' : message || state?.failure || '';
  showNotice(notice);
  $('notice').classList.toggle('error', offline || unsafe || isError || (!message && !!state?.failure));
  if (!inside) {
    fill('status', t('title'));
    fill('summary', t('intro'));
    return;
  }
  const { profile, running, engine, proxy, probeHost } = state;
  const disabled = !!busy || offline;
  renderImport(disabled);
  renderLibrary();
  renderRecovery(disabled);
  renderRules(disabled);
  renderNetwork(disabled);
  renderMaintenance(disabled);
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
  fill(
    'routing',
    gate ? format(running && !offline && gate.guarded ? 'routing' : 'routingConfig', gate) : '',
  );
  if (gate && !offline) {
    const blocked = !running && (gate.guarded || gate.armed);
    fill(
      'status',
      t(
        gate.pending
          ? 'clean'
          : unsafe
            ? 'routeWarning'
            : blocked
              ? 'lanBlocked'
              : running
                ? 'lanOn'
                : profile
                  ? 'lanOff'
                  : 'add',
      ),
    );
    fill(
      'summary',
      format(
        gate.pending
          ? 'cleanup_failed'
          : unsafe
            ? 'routeRetry'
            : blocked
              ? 'blockedHint'
              : running
                ? state.region === 'vpn'
                  ? 'lanHint'
                  : 'regionInUse'
                : 'lanWarning',
        { ...gate, name: regionTitle(state.region) },
      ),
    );
    fill('releaseGuard', t(gate.pending ? 'clean' : 'releaseGuard'));
    $('releaseGuard').disabled = disabled;
  }
  $('powerBtn').querySelector('span').textContent = t(
    ['connect', 'disconnect'].includes(busy)
      ? 'loading'
      : running
        ? 'stop'
        : retrying()
          ? 'stopRetry'
          : 'start',
  );
  $('powerBtn').disabled =
    disabled || !engine || !profile || !!gate?.pending || (editing && !running && !retrying());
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
    signal: AbortSignal.timeout(
      read
        ? 12000
        : ['backup', 'restore-preview', 'restore', 'migrate-preview', 'migrate'].includes(action)
          ? 92000
          : 34000,
    ),
    redirect: 'error',
    credentials: 'omit',
  });
  if (response.ok && action === 'backup') return response.blob();
  const data = await response.json();
  if (!response.ok) throw Object.assign(new Error(data.error || 'error'), { reasons: data.reasons });
  return data;
}

async function perform(action, body) {
  if (busy) return;
  let listError = '';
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
    if (['auto-update', 'check-update', 'update'].includes(action)) {
      state.updates = data;
      return;
    }
    if (!state && !pickedLanguage && ['ru', 'en'].includes(data.locale)) language = data.locale;
    if (
      !data.running ||
      ['select', 'connect', 'rules', 'reconnect', 'dns', 'quic'].includes(action) ||
      state?.profile?.key !== data.profile?.key ||
      state?.uptime > data.uptime
    )
      diagnostic = '';
    if (data.failure && data.failure !== state?.failure && action === 'state') announce('');
    if (state?.gateway?.routeError && !data.gateway?.routeError && message === 'route_unverified')
      announce('');
    state = data;
    received = performance.now();
    if (action === 'diagnose') {
      diagnostic = data.diagnostic;
      announce(diagnostic === 'https' ? 'okHttps' : 'okLocal');
    }
    if (['profile', 'replace', 'import', 'subscribe'].includes(action)) {
      hideImport();
      $('search').value = $('filter').value = $('transportFilter').value = '';
      announce(['import', 'subscribe'].includes(action) ? 'imported' : 'saved', false, data.changed);
    }
    if (action === 'select') announce('switched');
    if (action === 'reconnect') announce('reconnected');
    if (action === 'dns') announce('dnsSaved');
    if (action === 'hide') announce('hiddenNow');
    if (action === 'show-hidden') announce('unhidden');
    if (action === 'rules') {
      resetRules();
      announce(data.region === 'vpn' ? 'rulesSaved' : 'regionSaved');
    }
    if (action === 'schedule') announce('scheduleSaved');
    if (action === 'refresh') announce('refreshed', false, data.changed);
    if (['remove', 'unsubscribe'].includes(action)) {
      $('search').value = $('filter').value = $('transportFilter').value = '';
      announce('removed');
    }
  } catch (e) {
    if (seq !== epoch) return;
    const key = Object.hasOwn(words.en, e.message) ? e.message : 'unavailable';
    if (key === 'login_required' || action === 'logout') storeSession('');
    if (action === 'diagnose') diagnostic = key;
    if (action === 'rules' && ['empty_vpn_list', 'bad_list', 'list_limit'].includes(key)) {
      listError = key;
      return;
    }
    if (
      auth &&
      (key === 'route_unverified' ||
        [
          'select',
          'connect',
          'reconnect',
          'dns',
          'quic',
          'disconnect',
          'rules',
          'schedule',
          'options',
          'check-update',
          'auto-update',
          'update',
        ].includes(action))
    ) {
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
    if (!offline) announce(key, true, { reasons: e.reasons });
  } finally {
    if (seq === epoch) {
      busy = '';
      render();
      if (listError) listProblem(listError);
      else if (isError && action !== 'state') $('notice').scrollIntoView({ block: 'nearest' });
    }
  }
}

for (const id of ['ru', 'en'])
  $(id).onclick = () => {
    language = id;
    pickedLanguage = true;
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
function validImport(value, list) {
  const bytes = new TextEncoder().encode(value).length;
  const problem = list
    ? bytes > 524288 && 'limit'
    : (/[\r\n]/.test(value.trim()) && 'useList') || (bytes > 4096 && 'linkLimit');
  if (!problem) return true;
  announce(problem, true);
  $('notice').scrollIntoView({ block: 'nearest' });
  return false;
}
$('import').onsubmit = (e) => {
  e.preventDefault();
  const link = $(tab === 'list' ? 'bulk' : 'link').value.trim();
  if (!validImport(link, tab === 'list')) return;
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
$('transportFilter').onchange = renderLibrary;
$('cancel').onclick = () => {
  hideImport();
  announce('');
  render();
};
$('clear').onclick = () => confirmAction('remove', state.profile);
$('releaseGuard').onclick = () => confirmAction('disconnect');
$('powerBtn').onclick = () => {
  if (retrying() && (state.gateway?.guarded || state.gateway?.armed)) return confirmAction('disconnect');
  perform(state.running || retrying() ? 'disconnect' : 'connect');
};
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

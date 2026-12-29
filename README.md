<p align="center"><img src="docs/logo.svg" width="72" alt=""></p>
<h1 align="center">Bloom</h1>
<p align="center">
  Русская и английская веб-панель для Bloom Router · UI 2
</p>
<p align="center">
  <strong>Русский</strong> · <a href="README.en.md">English</a> ·
  <a href="https://github.com/Vanilla-SilQ-HD/Bloom/releases">Релизы</a> ·
  <a href="https://github.com/Vanilla-SilQ-HD/Bloom/actions">Сборки</a> ·
  <a href="ui/README.md">Собрать локально</a>
</p>

Bloom позволяет управлять VPN на роутере из браузера. Здесь вы найдёте неофициальную версию панели для [Bloom Router 0.1.1](https://github.com/Loretiks/bloom-router/releases/tag/v0.1.1) с уточнёнными переводами, описаниями профилей маршрутизации и подсказками диагностики.

**Как сменить язык** — откройте **Оформление → Язык** и выберите **Русский** или **English**. В английской панели этот раздел называется **Appearance → Language**.

![Панель Bloom на русском языке. Приоритет правил, исключения и профили маршрутизации](docs/screenshots/ui2-routing-ru.png)

## Что изменилось в UI 2

- Внесено 540 правок. Например, панель объясняет, в каком порядке применяются правила и куда пойдёт трафик при выборе каждого профиля.
- Названия встроенных профилей, сообщения диагностики и описания списков учитывают язык панели. Названия пользовательских профилей сохраняются.
- 12 спорных формулировок оставлены без изменений. Все решения записаны в [плане перевода](ui/work/plan.json).

Сборщик меняет только `app.js`, `index.html` и `i18n/en.json` внутри готовых пакетов. Служба и ядро VPN остаются прежними. Версия в панели — `0.1.1`.

## Установка и обновление форка

[Bloom 0.1.0](https://github.com/Vanilla-SilQ-HD/Bloom/releases/tag/bloom-v0.1.0) — первый стабильный выпуск форка на базе Bloom Router **0.1.1**. Версия форка записана в [VERSION](VERSION).

Сохраните резервную копию настроек и подключитесь к роутеру по SSH с правами root. Команды ниже скачивают [установщик последнего стабильного выпуска](https://github.com/Vanilla-SilQ-HD/Bloom/releases/latest/download/install.sh) и проверяют совместимость без установки.

```sh
cd /tmp &&
wget -O bloom-install.sh https://github.com/Vanilla-SilQ-HD/Bloom/releases/latest/download/install.sh &&
sh /tmp/bloom-install.sh --dry-run
```

Если проверка прошла и выбрана правильная архитектура, запустите установку.

```sh
sh /tmp/bloom-install.sh
```

- Для обновления повторите оба шага. Для конкретного выпуска добавьте `--version 0.1.0` к обеим командам `sh`.
- Версия последней установки форка хранится в `/usr/share/bloom/fork-version` на OpenWrt и `/opt/share/bloom/fork-version` на Entware.
- Чтобы удалить Bloom с сохранением настроек, выполните `sh /tmp/bloom-install.sh --uninstall`, пока скрипт доступен.

> Форк устанавливается из архива. При переходе с установленного пакета OpenWrt установщик удаляет пакет через apk или opkg и сохраняет настройки. Встроенное обновление Bloom может вернуть оригинальную панель. Для сохранения UI 2 отключите автообновление оригинала и обновляйтесь через установщик форка.

## Выбор архива вручную

Для **Bloom 0.1.0** скачайте [install.sh](https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/bloom-v0.1.0/install.sh), [SHA256SUMS](https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/bloom-v0.1.0/SHA256SUMS) и один архив из таблицы. Для другой версии возьмите все три файла из [одного выпуска](https://github.com/Vanilla-SilQ-HD/Bloom/releases). Форк поставляется в формате `.tar.gz`.

| Процессор | Архив |
| --- | --- |
| ARM64 / AArch64 | [bloom-aarch64-fork-0.1.0.tar.gz](https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/bloom-v0.1.0/bloom-aarch64-fork-0.1.0.tar.gz) |
| ARMv7, 32 бита | [bloom-armv7-fork-0.1.0.tar.gz](https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/bloom-v0.1.0/bloom-armv7-fork-0.1.0.tar.gz) |
| MIPS, big-endian | [bloom-mips-fork-0.1.0.tar.gz](https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/bloom-v0.1.0/bloom-mips-fork-0.1.0.tar.gz) |
| MIPS, little-endian | [bloom-mipsel-fork-0.1.0.tar.gz](https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/bloom-v0.1.0/bloom-mipsel-fork-0.1.0.tar.gz) |
| RISC-V, 64 бита | [bloom-riscv64-fork-0.1.0.tar.gz](https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/bloom-v0.1.0/bloom-riscv64-fork-0.1.0.tar.gz) |
| x86-64 / AMD64 | [bloom-x86_64-fork-0.1.0.tar.gz](https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/bloom-v0.1.0/bloom-x86_64-fork-0.1.0.tar.gz) |

**Для MIPS** уточните порядок байтов по документации прошивки. В диагностике обе версии могут отображаться как `mips`.

Скопируйте все три файла в одну папку на роутере. Из этой папки выполните `sh install.sh --dry-run --local ./bloom-x86_64-fork-0.1.0.tar.gz`, подставив имя своего архива. После проверки повторите команду без `--dry-run`. Установщик сверяет SHA-256 архива и его архитектуру. Для проверки полного комплекта на компьютере используйте `sha256sum -c SHA256SUMS`.

## Сборка и проверка

[GitHub Actions](.github/workflows/build.yml) проверяет исходные архивы и сверяет все шесть пакетов с [эталонами](ui/reference-sha256.txt). Для публикации нужны отдельный тег и успешный тест установщика. [Как подготовить выпуск](ui/README.md).

Эталонные сборки прошли [тесты в QEMU и Chrome](ui/README.md) на обоих языках. Проверены вход, переключение языка, навигация и все 256 ресурсов панели. Установку на физический роутер и передачу трафика через VPN в эмуляторе не проверяли.

## Оригинальный проект и лицензии

В [руководстве Loretiks для v0.1.1](https://github.com/Loretiks/bloom-router/blob/v0.1.1/README.md) описаны совместимость с роутерами, настройка и удаление Bloom. В разделе [«Лицензии»](https://github.com/Loretiks/bloom-router/blob/v0.1.1/README.md#лицензии) перечислены компоненты и источники списков, включая [xray-rust](https://github.com/Loretiks/xray-rust/tree/openwrt-tproxy), [геобазы](https://github.com/runetfreedom/russia-v2ray-rules-dat) и [xterm.js](https://github.com/xtermjs/xterm.js).

[Оригинальный проект Loretiks](https://github.com/Loretiks/bloom-router) · [Исходные архивы и SHA-256](ui/work/sources.json) · [Проверка интерфейса](ui/work/test-all.py)

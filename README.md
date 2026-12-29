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

- Внесено 542 правок. Например, панель объясняет, в каком порядке применяются правила и куда пойдёт трафик при выборе каждого профиля.
- Названия встроенных профилей, сообщения диагностики и описания списков учитывают язык панели. Названия пользовательских профилей сохраняются.
- 12 спорных формулировок оставлены без изменений. Все решения записаны в [плане перевода](ui/work/plan.json).

## Версия и обновления

В разделе **О программе** отдельно указаны версия форка, базовый выпуск Bloom Router и версия ядра VPN. Текущий номер форка также виден при входе и в диагностике.

Начиная с **Bloom 0.2.0** панель проверяет [релизы Vanilla-SilQ-HD/Bloom](https://github.com/Vanilla-SilQ-HD/Bloom/releases). Нажмите **Проверить обновления** для ручной проверки. Если хотите устанавливать обновления ночью, включите **Устанавливать обновления автоматически**. Окно установки — с 03:00 до 06:00 по времени роутера. Выбор сохраняется при обновлении.

<details>
<summary>Раздел «О программе» на телефоне</summary>
<p><img src="docs/screenshots/ui2-about-ru.png" width="340" alt="Версии форка, Bloom Router и ядра VPN, настройка автообновления и ссылка на релизы"></p>
</details>

> **Если установлен оригинал или Bloom 0.1.0**, один раз запустите новый установщик по инструкции ниже. В этих версиях встроенное обновление по-прежнему обращается к оригинальному проекту.

## Установка и обновление форка

[Bloom 0.2.0](https://github.com/Vanilla-SilQ-HD/Bloom/releases/tag/v0.2.0) основан на Bloom Router **0.1.1**. Версия форка записана в [VERSION](VERSION).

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

- Для установки конкретного выпуска добавьте `--version 0.2.0` к обеим командам `sh`.
- Версия последней установки форка хранится в `/usr/share/bloom/fork-version` на OpenWrt и `/opt/share/bloom/fork-version` на Entware.
- Чтобы удалить Bloom с сохранением настроек, выполните `sh /tmp/bloom-install.sh --uninstall`, пока скрипт доступен.

> Форк устанавливается из архива. При переходе с установленного пакета OpenWrt установщик удаляет пакет через apk или opkg и сохраняет настройки.

## Выбор архива вручную

Для **Bloom 0.2.0** скачайте [install.sh](https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/v0.2.0/install.sh), [SHA256SUMS](https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/v0.2.0/SHA256SUMS) и один архив из таблицы. Для другой версии возьмите все три файла из [одного выпуска](https://github.com/Vanilla-SilQ-HD/Bloom/releases). Форк поставляется в формате `.tar.gz`.

| Процессор | Архив |
| --- | --- |
| ARM64 / AArch64 | [bloom-aarch64-fork-0.2.0.tar.gz](https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/v0.2.0/bloom-aarch64-fork-0.2.0.tar.gz) |
| ARMv7, 32 бита | [bloom-armv7-fork-0.2.0.tar.gz](https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/v0.2.0/bloom-armv7-fork-0.2.0.tar.gz) |
| MIPS, big-endian | [bloom-mips-fork-0.2.0.tar.gz](https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/v0.2.0/bloom-mips-fork-0.2.0.tar.gz) |
| MIPS, little-endian | [bloom-mipsel-fork-0.2.0.tar.gz](https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/v0.2.0/bloom-mipsel-fork-0.2.0.tar.gz) |
| RISC-V, 64 бита | [bloom-riscv64-fork-0.2.0.tar.gz](https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/v0.2.0/bloom-riscv64-fork-0.2.0.tar.gz) |
| x86-64 / AMD64 | [bloom-x86_64-fork-0.2.0.tar.gz](https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/v0.2.0/bloom-x86_64-fork-0.2.0.tar.gz) |

**Для MIPS** уточните порядок байтов по документации прошивки. В диагностике обе версии могут отображаться как `mips`.

Скопируйте все три файла в одну папку на роутере. Из этой папки выполните `sh install.sh --dry-run --local ./bloom-x86_64-fork-0.2.0.tar.gz`, подставив имя своего архива. После проверки повторите команду без `--dry-run`. Установщик сверяет SHA-256 архива и его архитектуру. Для проверки полного комплекта на компьютере используйте `sha256sum -c SHA256SUMS`.

## Сборка и проверка

[GitHub Actions](.github/workflows/build.yml) проверяет исходные архивы и сверяет все шесть пакетов с [эталонами](ui/reference-sha256.txt). Для публикации нужны отдельный тег и успешный тест установщика. [Как подготовить выпуск](ui/README.md).

Эталонные сборки прошли [тесты в QEMU и Chrome](ui/README.md) на обоих языках. Проверены вход, переключение языка, навигация, версия форка, настройка автообновления и все 256 ресурсов панели. На x86-64 дополнительно проверены установка через API панели и перезапуск с сохранением настроек в изолированной среде с имитацией GitHub. Установку на физический роутер и передачу трафика через VPN в эмуляторе не проверяли.

## Оригинальный проект и лицензии

В [руководстве Loretiks для v0.1.1](https://github.com/Loretiks/bloom-router/blob/v0.1.1/README.md) описаны совместимость с роутерами, настройка и удаление Bloom. В разделе [«Лицензии»](https://github.com/Loretiks/bloom-router/blob/v0.1.1/README.md#лицензии) перечислены компоненты и источники списков, включая [xray-rust](https://github.com/Loretiks/xray-rust/tree/openwrt-tproxy), [геобазы](https://github.com/runetfreedom/russia-v2ray-rules-dat) и [xterm.js](https://github.com/xtermjs/xterm.js).

[Оригинальный проект Loretiks](https://github.com/Loretiks/bloom-router) · [Исходные архивы и SHA-256](ui/work/sources.json) · [Проверка интерфейса](ui/work/test-all.py)

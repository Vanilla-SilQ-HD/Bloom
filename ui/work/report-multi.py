import json, hashlib, base64, re, zipfile
from pathlib import Path
w=Path('work')
out=Path('outputs')
read=lambda p: json.loads(p.read_text(encoding="utf-8"))
packages=read(w/'packages.json')
version=Path('../VERSION').read_text('ascii').strip()
proof=read(w/'ui2/proof.json')
assert len(proof['applied'])==554 and not proof['skipped']
assert len(packages)==6
rows,blocks=[],[]
total=0
for arch,p in packages.items():
    assert hashlib.sha256((w/arch/'bloom').read_bytes()).hexdigest()==p['elf']
    assert hashlib.sha256((out/p['name']).read_bytes()).hexdigest()==p['sha256']
    count=0
    shots=''
    for lang in ('ru','en'):
        for suite,n in [('qa',23),('extra',15)]:
            d=w/arch/(suite+'-'+lang)
            log=read(d/'log.json')
            assert log['arch']==arch and log['lang']==lang and log['binary']==p['elf']
            assert log['ok'] and not log['errors'] and not log.get('overflow')
            assert log['boot']['session']['language']==lang and log['boot']['session']['version']==version==p['version']
            assert len(log['screens'])==n and all(s['size'][0]>=s['size'][1] for s in log['screens'].values())
            assert ['POST','/api/login',204] in log['http']
            assert all(x[2]<400 for x in log['http'])
            count+=len(log['http'])
            if suite=='qa':
                assert log['assets']==256 and log['http'].count(['PUT','/api/settings',200])==4
                assert read(d/'diagnostics.json')['version']==version
                diag=(d/'diagnostics.txt').read_text(encoding='utf8').splitlines()
                cpu=diag[diag.index('Architecture' if lang=='en' else 'Архитектура')+1]
                assert cpu=={'armv7':'arm','mipsel':'mips'}.get(arch,arch)
            for screen in log['screens']:
                s=(d/(screen+'.txt')).read_text(encoding='utf8')
                if lang=='en' and screen!='switch-ru':
                    assert not re.search('[а-яёА-ЯЁ]',s.replace('Русский','')),(arch,screen)
                assert not re.search(r'%(?:\d+\$)?s',s)
        shots+='<section><h3>'+lang.upper()+'</h3>'
        for folder,screen,title in [('qa','health-down','Сбой проверки VPN'),('qa','health-mobile','Сбой на телефоне'),
                                    ('qa','about','О программе'),('qa','mobile-about','Обновления на телефоне'),
                                    ('qa','routing','Маршрутизация'),('qa','diagnostics','Диагностика')]:
            data=base64.b64encode((w/arch/(folder+'-'+lang)/(screen+'.png')).read_bytes()).decode()
            shots+=f'<figure><figcaption>{title}</figcaption><img alt="{title} · {arch} · {lang}" src="data:image/png;base64,{data}"></figure>'
        shots+='</section>'
    total+=count
    cpuq='arm' if arch=='armv7' else arch
    rows.append(f'<tr><th>{arch}</th><td>qemu-{cpuq}</td><td>✓</td><td>✓</td><td>{count}</td><td>{cpu}</td></tr>')
    blocks.append(f"""<details><summary>{arch} · {p['size']/1000000:.2f} МБ</summary>
    <p>bloom-{arch}-fork-{version}.tar.gz<br>SHA-256 сборки <code>{p['sha256']}</code><br>SHA-256 оригинала <code>{p['original']}</code></p>
    <div>{shots}</div></details>""")
    print(arch,count,'browser requests, both locales passed')
html="""<!doctype html><html lang="ru"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Bloom """+version+""" · Отчёт о проверке UI 2</title>
<style>
*{box-sizing:border-box}body{background:#f5f7fb;color:#142943;font:16px/1.53 system-ui;margin:0}main{max-width:1130px;margin:auto;padding:5vw 4vw}header{font-weight:700;color:#3462b8;letter-spacing:1.6px;font-size:13px}h1{font-size:clamp(28px,4vw,47px);letter-spacing:-.04em;margin:10px 0;line-height:1.15}p{max-width:84ch;color:#42546a}h2{font-size:22px;margin-top:32px}
article{overflow:auto}table{background:white;border-collapse:collapse;text-align:left;width:100%;white-space:nowrap}td,th{padding:10px 14px;border-bottom:1px solid #e1e6f0}thead{background:#203c5a;color:white;font-size:14px}td:nth-child(3),td:nth-child(4){color:#087359;font-weight:bold}details{background:#fff;margin:9px 0;border:1px solid #dfe6f0;border-radius:10px;padding:12px 18px}summary{cursor:pointer;font-weight:650}code{overflow-wrap:anywhere;font-size:13px}div{display:grid;grid-template-columns:1fr 1fr;gap:14px}figure{margin:0 0 16px}img{display:block;max-width:100%;height:auto;border-radius:6px;border:1px solid #dfe6f0}figcaption{font-size:14px;color:#42546a;margin:5px 0}a{color:#2358b1}@media(max-width:720px){div{grid-template-columns:1fr}}
</style><main><header>BLOOM　/　"""+version+"""　/　UI 2</header>
<h1>Проверка русской и английской панелей</h1>
<p>Оба языка прошли проверку на всех шести архитектурах. В каждом случае все 256 ресурсов, полученных по HTTP, совпали с эталоном UI 2 по SHA-256.</p>
<article><table><thead><tr><th>Архитектура</th><th>Эмулятор</th><th>RU</th><th>EN</th><th>Запросы Chrome</th><th>В диагностике</th></tr></thead><tbody>"""+''.join(rows)+f"""</tbody></table></article>
<p>Всего Chrome выполнил {total} запросов к панели. Ответов с кодами 4xx или 5xx и необработанных ошибок JavaScript не было. Отдельная проверка ресурсов в это число не входит. В диагностике armv7 обозначается как arm, а обе версии MIPS как mips. При выборе файла учитывайте порядок байтов процессора.</p>
<h2>Что проверено</h2>
<p>Исходные tar.gz сверены с SHA-256 <a href="https://github.com/Loretiks/bloom-router/releases/tag/v0.1.1">релиза v0.1.1</a>. До упаковки файлов OpenWrt сборщик проверил, что обратные замены ресурсов панели, номера версии и адреса репозитория возвращают исходный tar байт в байт. Затем он проверил сценарий запуска и команды ip и nft службы Bloom. Применено 554 правки из плана перевода. Для каждого языка проверены 937 ключей, 38 дополнительных случаев и обработка одновременных запросов подключения и смены DNS.</p>
<p>Из каждого итогового архива извлечён исполняемый файл. Служба запускалась под QEMU user-mode 10.2.1 в изолированной среде WSL 2. Chrome через локальный посредник обращался к реальному API процесса. Проверены вход, переключение языка в обе стороны, перезагрузка, навигация, диагностика, маршрутизация и другие разделы при ширине 1366 и 390 пикселей. Проверены версия форка, ссылка на релизы, включение и отключение автообновления через панель и чтение сохранённого значения через API. Для мобильного режима проверены вход, настройки, раздел «О программе» и маршрутизация.</p>
<p>Для проверки статуса VPN тест подставлял ответы API с активным процессом и меняющейся доступностью туннеля. Проверены сбой, устаревшие данные, восстановление и ручное отключение. На скриншотах показан тестовый сервер Lab.</p>
<p>Работала только петлевая сеть. Каталог проверен в автономном режиме. Версия OpenWrt на скриншотах задана тестовой средой. Эти тесты не охватывают установку на физический роутер, работу модулей ядра, VPN и передачу трафика.</p>
<h2>Скриншоты и контрольные суммы</h2><p>Раскройте строку нужной архитектуры, чтобы сравнить оба языка.</p>"""+''.join(blocks)+'</main></html>'
report=out/'bloom-ui2-multi-report.html'
report.write_text(html,encoding='utf8')
bundle=out/f'bloom-{version}-ui2-all.zip'
with zipfile.ZipFile(bundle,'w') as z:
    for p in packages.values():
        z.write(out/p['name'],p['name'])
    z.write(out/'SHA256SUMS-ui2.txt','SHA256SUMS-ui2.txt')
    z.write(report,report.name,compress_type=zipfile.ZIP_DEFLATED)
with zipfile.ZipFile(bundle) as z:
    assert z.testzip()==None
    for p in packages.values():
        assert hashlib.sha256(z.read(p['name'])).hexdigest()==p['sha256']
print(bundle,bundle.stat().st_size)

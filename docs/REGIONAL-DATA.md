# Bloom · Regional routing data · Региональные списки

2027-01-01

The lists are a fixed snapshot. An allocated network can serve sites outside the country. The VPN list is an approximation and can miss sites or include unrelated addresses on shared networks. No registry is queried at runtime.

Это снимок на указанную дату. Регистрация сети не определяет страну каждого сайта. Список для VPN может пропускать ресурсы и включать соседние сайты на общих адресах. При запуске Bloom не обращается к реестрам.

- [IPverse](https://github.com/ipverse/country-ip-blocks/tree/fb7e0ec0b31775074eb1c5c6e663561a657ce99c) · CC0-1.0 · RU IPv4 allocations
- [V2Fly domain-list-community](https://github.com/v2fly/domain-list-community/tree/6b562c47662274fd1c274e0ff6add469d31e3d14) · MIT · category-ru, category-ads-and-telemetry, category-media-ru-blocked, youtube, telegram
- [Re-filter](https://github.com/1andrevich/Re-filter-lists/tree/73881ba9343b7add5b2ad3e5bd2f975a8b3d17f6) · MIT · domains_all.lst, ipsum.lst
- [Telegram](https://core.telegram.org/resources/cidr.txt) · published IPv4 ranges

Only plain DNS suffixes, exact names and public IPv4 prefixes are used. Redundant entries are removed. Rules containing regular expressions, keywords or invalid names are omitted. No code or remote configuration from the lists is executed.

Включены доменные суффиксы, точные имена и публичные сети IPv4. Удалены дубликаты и вложенные записи. Регулярные выражения, ключевые слова и некорректные имена пропущены.

[Snapshot builder and SHA-256 pins](https://github.com/Vanilla-SilQ-HD/Bloom/blob/next/tools/regions.py) · python3 tools/regions.py --check

## V2Fly

MIT License

Copyright (c) 2018-2019 V2Ray

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

## Re-filter

MIT License

Copyright (c) 2024 Andrevich

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

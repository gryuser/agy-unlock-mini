# Agy Unlock Mini

Минимальная локальная утилита для Antigravity и Agy CLI. Делает ровно две вещи:

1. В бинарниках `language_server` и `agy` заменяет protobuf-поле `ineligible` на `inexigible` (та же длина, поэтому файл не ломается и всё обратимо).
2. Запускает клиент с локальным прокси, системным прокси или напрямую через VPN/TUN (по умолчанию ищет локальный Xray mixed на `http://127.0.0.1:8000`, если порт открыт).

Никаких сторонних серверов, лицензий, групп, сертификатов и системных настроек. Все изменения — только в указанных бинарниках.

## Требования

- Python 3.8+ (Windows, Linux, macOS).
- Закрытый Antigravity / Agy на момент патча (иначе файл занят).

## Windows

Положить папку куда угодно, например `C:\Tools\agy-unlock-mini`.

```bat
python agy_unlock.py status
```

Показать найденные `language_server.exe` и `agy.exe` и их состояние.

```bat
python agy_unlock.py patch
```

Пропатчить всё найденное. Если Antigravity запущена — сначала закрой её.

Запуск Antigravity через Xray (с автопатчем перед стартом и передачей прокси через переменные окружения):

```bat
python agy_unlock.py run desktop
```

Или двойным кликом по `start-desktop.cmd` (либо кнопкой «Запустить Antigravity» в GUI).

> Если запускать `Antigravity.exe` напрямую ярлыком, патч остаётся, но переменные `HTTPS_PROXY`/`HTTP_PROXY`/`AG_LS_PROXY` не передаются — клиент пойдёт напрямую. Для работы через Xray запускай через мини-утилиту/`start-desktop.cmd` или используй системный прокси/TUN.

Запуск Agy CLI:

```bat
python agy_unlock.py run cli -- --help
```

Или `start-agy.cmd login` (аргументы после имени файла передаются в agy).

Простое окно (мини-GUI):

```bat
python agy_unlock.py gui
```

или двойной клик по `start-gui.cmd`.

В окне можно менять хост, порт и режим прокси, нажать «Сохранить настройки» и «Проверить порт». Настройки хранятся рядом со скриптом в `agy_unlock_settings.json`:

```json
{
  "proxy_host": "127.0.0.1",
  "proxy_port": 8000,
  "proxy_mode": "auto"
}
```

Режимы:

- `auto` (по умолчанию) — сначала проверяет локальный прокси `proxy_host:proxy_port`; если порт открыт, использует его. Если закрыт — берёт прокси из переменных окружения (`HTTPS_PROXY`/`HTTP_PROXY`/`ALL_PROXY`), затем системный прокси ОС (Windows: реестр `ProxyEnable`/`ProxyServer`; macOS: `scutil --proxy`). Если ничего нет — запускает клиент напрямую: это штатный вариант для VPN с TUN (весь трафик системы уже идёт через туннель).
- `on` — всегда передавать указанный локальный прокси.
- `off` — всегда без прокси (прокси-переменные окружения очищаются).

Настройки можно переопределить из командной строки:

```bat
python agy_unlock.py --port 8000 run desktop
python agy_unlock.py --proxy http://127.0.0.1:8000 run desktop
python agy_unlock.py --proxy-mode off run desktop
python agy_unlock.py --no-proxy run desktop
```

Если порт из настроек не слушается в режиме `auto`, утилита проверит прокси из окружения и системный прокси, а при их отсутствии запустит клиент напрямую (это работает с VPN/TUN).

## macOS

Патч работает и на MacBook: Antigravity ищется в `/Applications/Antigravity.app` и `~/Applications/Antigravity.app`, `agy` — в `~/.gemini/bin/agy`, `~/.local/bin/agy`, `~/bin/agy` или `PATH`.

```bash
python3 agy_unlock.py status
python3 agy_unlock.py patch
python3 agy_unlock.py run desktop
python3 agy_unlock.py run cli -- --help
```

Или двойным кликом по `start-desktop.command` / `start-gui.command` / `start-agy.command` (при первом запуске может понадобиться `chmod +x`). Для GUI нужен Python с Tk (подходит установщик с python.org; для Homebrew — `brew install python-tk`).

После правки Mach-O бинарника подпись становится невалидной, поэтому утилита автоматически переподписывает его ad-hoc (`codesign --force --sign -`). Для этого нужны Xcode Command Line Tools (`xcode-select --install`); без `codesign` патч применится, но macOS может не запустить бинарник.

Прокси: macOS-системный прокси читается через `scutil --proxy`; также работают локальный порт из настроек, переменные окружения и прямой запуск через VPN/TUN.

## Linux-сервер (Agy CLI)

Скопировать `agy_unlock.py` на сервер и выполнить:

```bash
python3 agy_unlock.py status
python3 agy_unlock.py patch
python3 agy_unlock.py run cli -- --help
```

Если на сервере агент установлен не в стандартный путь:

```bash
python3 agy_unlock.py --agy /путь/к/agy status
python3 agy_unlock.py --agy /путь/к/agy patch
python3 agy_unlock.py --agy /путь/к/agy run cli -- login
```

На сервере в регионе без ограничений прокси не нужен — без открытого локального порта `8000` утилита сама запустит agy напрямую:

```bash
python3 agy_unlock.py run cli -- ...
```

Если agy — симлинк, утилита патчит реальный файл (resolve). Обёртки-скрипты не трогает.

## Откат

```bat
python agy_unlock.py unpatch
```

Меняет `inexigible` обратно на `ineligible`. Так как замена одинаковой длины, байты возвращаются в исходное состояние.

Если до этого Antigravity патчил AI Unlocker, в `language_server.exe` могли остаться его дополнительные машинные правки (`AG_LS_PROXY`, plugin proxy). Наш `unpatch` возвращает только поле `ineligible`. Для полного очищения сначала откати AI Unlocker (`ag_unlocker.exe --unpatch-root <папка установки>`) до его удаления или переустанови Antigravity.

## После обновлений

Antigravity/Agy обновляются — обновлённый бинарник снова содержит `ineligible`. Просто запусти `patch` ещё раз или всегда запускай через `run ...` (он патчит перед стартом). Для ярлыка на рабочем столе можно указать `start-desktop.cmd` вместо `Antigravity.exe`.

## VS Code

Расширение Antigravity для VS Code (`google.google-antigravity-*` / `google.antigravity-*`) не содержит собственного `language_server`: оно запускает тот же `~/.gemini/bin/agy.exe` с `--hub --hub-port=... --app_data_dir=antigravity`. Поэтому патч `agy.exe`, который делает эта утилита, покрывает и CLI, и расширение VS Code. Для VS Code отдельный патч JS не нужен.

Прокси для VS Code расширение берёт из настроек VS Code `http.proxy` / `http.noProxy` / `http.proxySupport` и передаёт их в окружение запускаемого `agy.exe`. Если агент в VS Code падает с ошибкой региона/сети, добавь в `settings.json` VS Code:

```json
{
  "http.proxy": "http://127.0.0.1:8000",
  "http.proxySupport": "override"
}
```

После изменения настроек прокси перезагрузи окно VS Code (`Developer: Reload Window`). `http.proxyStrictSSL` можно не отключать: Xray mixed не подменяет TLS-сертификаты.

Если используется VPN с TUN/системным туннелем (весь трафик уже идёт через разрешённый регион), `http.proxy` настраивать не нужно — достаточно пропатченного `agy.exe`.

Важно: если VS Code запущен, `agy.exe` может быть занят — закрой окно VS Code перед патчем либо перезапусти VS Code после патча.

## Ограничения

- Патчится только поле `ineligible` (главный обход проверки аккаунта). JS-хук для старого Antigravity IDE (`resources/app/extensions/antigravity/dist/extension.js`) и сложный plugin-proxy патч сюда не входят.
- Прокси передаётся через переменные окружения `AG_LS_PROXY`, `HTTPS_PROXY`, `HTTP_PROXY` (и нижний регистр) только дочернему процессу. Системные переменные и `hosts` не меняются.
- Утилита не проверяет юридические последствия обхода проверки региона/аккаунта Google — это ответственность пользователя.

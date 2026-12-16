<p align="center">
  <img src="assets/app.png" width="112" height="112" alt="Agy Unlock" />
</p>

<h1 align="center">Agy Unlock</h1>

<p align="center">
  <b>Русский</b> |
  <a href="README.en.md">English</a> |
  <a href="README.fa.md">فارسی</a> |
  <a href="README.zh-Hans.md">简体中文</a> |
  <a href="README.zh-Hant.md">繁體中文</a>
</p>

Минимальное локальное приложение для Antigravity и Agy CLI. Строгий Python без сторонних зависимостей, собирается в **один исполняемый файл**.

Делает ровно две вещи:

1. В бинарниках `language_server` и `agy` заменяет protobuf-поле `ineligible` на `inexigible` (та же длина, поэтому файл не ломается и всё обратимо).
2. Запускает клиент с локальным прокси, системным прокси или напрямую через VPN/TUN (по умолчанию ищет локальный Xray mixed на `http://127.0.0.1:8000`, если порт открыт).

Никаких сторонних серверов, лицензий, групп, сертификатов и системных настроек. Все изменения — только в указанных бинарниках.

---

## Готовые сборки (Рекомендуется)

Скачай **один файл** из [Releases](https://github.com/gryuser/agy-unlock-mini/releases) и запусти — без установки и папок со скриптами:

- **Windows (x64):** `AgyUnlock-v*-win64.exe` — скачать и запустить двойным кликом (настройки `agy_unlock_settings.json` сохраняются в `%LOCALAPPDATA%\AgyUnlock`).
- **macOS (Apple Silicon / Intel):** `AgyUnlock-v*-macos-arm64.dmg` или `AgyUnlock-v*-macos-x64.dmg` — открыть и перенести `AgyUnlock.app` в `Applications`.
  > При первом запуске неподписанного open-source приложения macOS может показать предупреждение Gatekeeper: `System Settings → Privacy & Security → Open Anyway` или `xattr -dr com.apple.quarantine /Applications/AgyUnlock.app`.
- **Linux (x64):** `AgyUnlock-v*-linux-x64` — `chmod +x AgyUnlock-v*-linux-x64 && ./AgyUnlock-v*-linux-x64`.

Все релизы собираются автоматически через GitHub Actions с публикацией SHA-256 контрольных сумм и ссылок VirusTotal.

---

## Установка через терминал / SSH

Для сервера по SSH или быстрого запуска из терминала. Команда сама скачает последнюю версию:

**Linux / macOS (bash / sh):**

```bash
curl -fsSL https://raw.githubusercontent.com/gryuser/agy-unlock-mini/main/install.sh | sh
```

Открыть интерактивное меню (TUI) в терминале со стрелками:

```bash
agy-unlock
```
*(если `~/.local/bin` ещё не в `PATH`, используй `~/.local/bin/agy-unlock`; управление: `↑`/`↓` — выбор, `Enter`/`Пробел` — действие, `r` — обновить, `q` — выход)*

Установить и сразу пропатчить одной командой (без TUI):

```bash
curl -fsSL https://raw.githubusercontent.com/gryuser/agy-unlock-mini/main/install.sh | sh -s -- patch
```

**Автопатч после автообновлений `agy` (чтобы патч не слетал):**

```bash
agy-unlock autopatch on      # включить (Linux: systemd.path или cron; macOS: launchd; Windows: Task Scheduler)
agy-unlock autopatch status  # проверить статус
agy-unlock autopatch off     # выключить
```
*(также переключается прямо в TUI-меню: `Auto-patch: ON/OFF`)*

**Windows (PowerShell):**

```powershell
irm https://raw.githubusercontent.com/gryuser/agy-unlock-mini/main/install.ps1 | iex
```

---

## Запуск и сборка из исходников

### Требования

- Python 3.8+ (только стандартная библиотека + `tkinter` для GUI).
- Закрытый Antigravity / Agy на момент патча (иначе файл занят).

### Запуск GUI (одной командой)

```bash
python agy_unlock.py
```

При запуске без аргументов открывается строгое окно приложения (если доступен `tkinter` и графическая сессия; на headless-сервере выводится `status`). Поддерживаются 5 языков (`ru`, `en`, `fa`, `zh-Hans`, `zh-Hant`) и тёмная / светлая темы.

### CLI-команды

```bash
python agy_unlock.py status                 # показать найденные бинарники и состояние
python agy_unlock.py patch                  # пропатчить всё найденное
python agy_unlock.py unpatch                # откатить патч (inexigible -> ineligible)
python agy_unlock.py run desktop            # автопатч + запуск Antigravity с прокси
python agy_unlock.py run cli -- --help      # автопатч + запуск Agy CLI с прокси
```

Переопределение прокси из командной строки:

```bash
python agy_unlock.py --port 8000 run desktop
python agy_unlock.py --proxy http://127.0.0.1:8000 run desktop
python agy_unlock.py --proxy-mode off run desktop
python agy_unlock.py --no-proxy run desktop
```

### Сборка 1-файлового приложения локально (PyInstaller)

```bash
pip install pyinstaller
pyinstaller --noconfirm --clean --onefile --noconsole --name AgyUnlock --icon assets/app.ico --add-data "assets;assets" agy_unlock.py
```

Готовый файл появится в `dist/AgyUnlock.exe`.

### Тесты

```bash
python -m unittest discover -s tests -v
```

---

## Режимы прокси

Настройки хранятся в `agy_unlock_settings.json`:

```json
{
  "proxy_host": "127.0.0.1",
  "proxy_port": 8000,
  "proxy_mode": "auto",
  "lang": "ru",
  "theme": "dark"
}
```

- `auto` (по умолчанию) — проверяет локальный прокси `proxy_host:proxy_port`; если порт открыт, использует его. Если закрыт — берёт прокси из переменных окружения (`HTTPS_PROXY`/`HTTP_PROXY`/`ALL_PROXY`), затем системный прокси ОС (Windows: реестр `ProxyEnable`/`ProxyServer`; macOS: `scutil --proxy`). Если ничего нет — запускает клиент напрямую (штатный вариант для VPN с TUN).
- `on` — всегда передавать указанный локальный прокси.
- `off` — всегда без прокси (прокси-переменные окружения очищаются).

---

## macOS и Linux

- **macOS:** Antigravity ищется в `/Applications/Antigravity.app` и `~/Applications/Antigravity.app`, `agy` — в `~/.gemini/bin/agy`, `~/.local/bin/agy`, `~/bin/agy` или `PATH`. После правки Mach-O бинарника подпись становится невалидной, поэтому утилита автоматически переподписывает его ad-hoc (`codesign --force --sign -`).
- **Linux:** можно скопировать один бинарник `AgyUnlock-*-linux-x64` или `agy_unlock.py` на сервер и запускать `status` / `patch` / `run cli -- ...`. Если `agy` — симлинк, патчится реальный файл (`resolve`).

## VS Code

Расширение Antigravity для VS Code (`google.google-antigravity-*` / `google.antigravity-*`) запускает `~/.gemini/bin/agy.exe`. Достаточно один раз нажать «Пропатчить» в `AgyUnlock`, и расширение VS Code тоже будет пропатчено. При использовании локального прокси (не TUN) добавь в `settings.json` VS Code:

```json
{
  "http.proxy": "http://127.0.0.1:8000",
  "http.proxySupport": "override"
}
```

и перезагрузи окно (`Developer: Reload Window`).

## Удаление (Uninstall)

Сначала при желании выключи автопатч и откати патч (`agy-unlock autopatch off && agy-unlock unpatch`), затем удали файлы:

- **Linux / macOS:** `rm -rf ~/.local/bin/agy-unlock ~/.config/agy-unlock ~/Library/Application\ Support/AgyUnlock /Applications/AgyUnlock.app`
- **Windows (PowerShell):** `Remove-Item -Recurse -Force "$env:LOCALAPPDATA\AgyUnlock"` *(и удали `AgyUnlock.exe`, если скачивал вручную)*

## Ограничения

- Патчится только поле `ineligible` (главный обход проверки аккаунта).
- Прокси передаётся через переменные окружения `AG_LS_PROXY`, `HTTPS_PROXY`, `HTTP_PROXY` только дочернему процессу. Системные переменные и `hosts` не меняются.
- Утилита не проверяет юридические последствия обхода проверки региона/аккаунта Google — это ответственность пользователя.

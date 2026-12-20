<p align="center">
  <img src="assets/app.png" width="112" height="112" alt="Antigravity Unlocker App" />
</p>

<h1 align="center">Antigravity Unlocker App</h1>

<p align="center">
  <b>Русский</b> |
  <a href="README.en.md">English</a> |
  <a href="README.fa.md">فارسی</a> |
  <a href="README.zh-Hans.md">简体中文</a> |
  <a href="README.zh-Hant.md">繁體中文</a>
</p>

Минимальное нативное приложение для Antigravity и Agy CLI на **Go + Wails v2** (без Python и PyInstaller). Собирается в **один нативный бинарник** с мгновенным интерфейсом, 5 языками (`ru`, `en`, `fa`, `zh-Hans`, `zh-Hant`), тёмной / светлой темой и статической Linux CLI/TUI-сборкой (`CGO_ENABLED=0`).

Что делает:

1. В бинарниках `language_server` и `agy` заменяет protobuf-поле `ineligible` на `inexigible` (та же длина, поэтому файл не ломается и всё обратимо).
2. Запускает клиент с локальным прокси, системным прокси или напрямую через VPN/TUN (по умолчанию ищет локальный Xray mixed на `http://127.0.0.1:8000`, если порт открыт).
3. Опционально поднимает локальный **выборочный PAC-прокси для Google AI Studio / Gemini API** (`pac on|off|status` или переключатель в GUI) — направляет через прокси только выбранные домены, не трогая остальной трафик.

Никаких сторонних серверов, лицензий, групп и сертификатов.

---

## Готовые сборки (Рекомендуется)

Скачай **один файл** из [Releases](https://github.com/gryuser/antigravity-unlock-app/releases) и запусти — без установки и папок со скриптами:

- **Windows (x64):** `AgyUnlock-v*-win64.exe` — скачать и запустить двойным кликом (настройки `agy_unlock_settings.json` сохраняются в `%LOCALAPPDATA%\AgyUnlock`).
- **macOS (Apple Silicon / Intel):** `AgyUnlock-v*-macos-arm64.dmg` или `AgyUnlock-v*-macos-x64.dmg` — открыть и перенести `AgyUnlock.app` в `Applications`.
  > При первом запуске неподписанного open-source приложения macOS может показать предупреждение Gatekeeper: `System Settings → Privacy & Security → Open Anyway` или `xattr -dr com.apple.quarantine /Applications/AgyUnlock.app`.
- **Linux (x64):** `AgyUnlock-v*-linux-x64` (статический бинарник, без зависимостей от glibc) — `chmod +x AgyUnlock-v*-linux-x64 && ./AgyUnlock-v*-linux-x64`.

Все релизы собираются автоматически через GitHub Actions с публикацией SHA-256 контрольных сумм и ссылок VirusTotal.

---

## Установка через терминал / SSH

Для сервера по SSH или быстрого запуска из терминала. Команда сама скачает последнюю версию:

**Linux x64 (bash / sh):**

```bash
curl -fsSL https://raw.githubusercontent.com/gryuser/antigravity-unlock-app/main/install.sh | sh
```

Открыть интерактивное меню (TUI) в терминале:

```bash
agy-unlock
```
*(если `~/.local/bin` ещё не в `PATH`, используй `~/.local/bin/agy-unlock`)*

Установить и сразу пропатчить одной командой (без TUI):

```bash
curl -fsSL https://raw.githubusercontent.com/gryuser/antigravity-unlock-app/main/install.sh | sh -s -- patch
```

**Автопатч после автообновлений `agy` (чтобы патч не слетал):**

```bash
agy-unlock autopatch on      # включить (Linux: systemd.path или cron; macOS: launchd; Windows: Task Scheduler)
agy-unlock autopatch status  # проверить статус
agy-unlock autopatch off     # выключить
```

**Выборочный PAC-прокси для Google AI Studio API (опционально):**

```bash
agy-unlock pac on            # включить локальный PAC-сервер (по умолчанию порт 20899)
agy-unlock pac status        # проверить статус, домены и прокси
agy-unlock pac off           # выключить и вернуть системные настройки PAC
```

**Windows (PowerShell):**

```powershell
irm https://raw.githubusercontent.com/gryuser/antigravity-unlock-app/main/install.ps1 | iex
```

---

## Запуск и сборка из исходников

### Требования

- Go 1.26+ (для сборки desktop GUI дополнительно [Wails CLI v2](https://wails.io/)).
- Закрытый Antigravity / Agy на момент патча (иначе файл занят).

### Запуск GUI и CLI

```bash
wails dev -tags desktop            # dev-режим нативного GUI (Windows / macOS)
go run . status                    # показать найденные бинарники и состояние
go run . patch                     # пропатчить всё найденное
go run . unpatch                   # откатить патч (inexigible -> ineligible)
go run . run desktop               # автопатч + запуск Antigravity с прокси
go run . run cli -- --help         # автопатч + запуск Agy CLI с прокси
go run . pac status                # статус локального PAC-прокси AI Studio
```

Переопределение прокси из командной строки:

```bash
go run . --port 8000 run desktop
go run . --proxy http://127.0.0.1:8000 run desktop
go run . --proxy-mode off run desktop
go run . --no-proxy run desktop
```

### Локальная сборка

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.4

# Windows x64 (выход: build/bin/AgyUnlock.exe)
wails build -tags desktop -ldflags "-s -w" -o AgyUnlock.exe

# macOS (arm64 / amd64, выход: build/bin/AgyUnlock.app)
wails build -tags desktop -platform darwin/arm64 -ldflags "-s -w" -o AgyUnlock
codesign --force --deep --sign - build/bin/AgyUnlock.app

# Linux x64 (статический CLI/TUI бинарник)
CGO_ENABLED=0 go build -ldflags "-s -w" -o dist/AgyUnlock .
```

### Тесты и проверка

```bash
go vet ./...
go test -v -count=1 ./...
```

---

## Режимы прокси

Настройки хранятся в `agy_unlock_settings.json` (настройки PAC — в `agy_unlock_aistudio.json` рядом с ним):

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
- **Linux:** один статический бинарник `AgyUnlock-*-linux-x64` (`CGO_ENABLED=0`) работает на любом x64-сервере без Python и зависимостей от glibc. Если `agy` — симлинк, патчится реальный файл (`resolve`).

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

Сначала при желании выключи автопатч, PAC и откати патч (`agy-unlock autopatch off && agy-unlock pac off && agy-unlock unpatch`), затем удали файлы:

- **Linux / macOS:** `rm -rf ~/.local/bin/agy-unlock ~/.config/agy-unlock ~/Library/Application\ Support/AgyUnlock /Applications/AgyUnlock.app`
- **Windows (PowerShell):** `Remove-Item -Recurse -Force "$env:LOCALAPPDATA\AgyUnlock"` *(и удали `AgyUnlock.exe`, если скачивал вручную)*

## Ограничения

- Патчится только поле `ineligible` (главный обход проверки аккаунта).
- Прокси передаётся через переменные окружения `AG_LS_PROXY`, `HTTPS_PROXY`, `HTTP_PROXY` только дочернему процессу (системный AutoConfigURL меняется только если пользователь сам включит опциональный Google AI Studio PAC).
- Утилита не проверяет юридические последствия обхода проверки региона/аккаунта Google — это ответственность пользователя.

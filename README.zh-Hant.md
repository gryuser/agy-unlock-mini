<p align="center">
  <img src="assets/app.png" width="112" height="112" alt="Antigravity Unlocker App" />
</p>

<h1 align="center">Antigravity Unlocker App</h1>

<p align="center">
  <a href="README.md">Русский</a> |
  <a href="README.en.md">English</a> |
  <a href="README.fa.md">فارسی</a> |
  <a href="README.zh-Hans.md">简体中文</a> |
  <b>繁體中文</b>
</p>

適用於 Antigravity 與 Agy CLI 的極簡原生工具，以 **Go + Wails v2** 重寫（零 Python / PyInstaller）。打包為**單一原生執行檔**，介面即時回應，支援 5 種語言（`ru`、`en`、`fa`、`zh-Hans`、`zh-Hant`）、深色／淺色主題，以及靜態連結的 Linux CLI/TUI 版本（`CGO_ENABLED=0`）。

功能一覽：

1. 將 `language_server` 與 `agy` 二進位檔中的 protobuf 欄位 `ineligible` 替換為 `inexigible`（位元組長度完全相同，不破壞檔案且完全可逆）。
2. 使用本地代理、系統代理或直接透過 VPN/TUN 啟動用戶端（預設偵測本地 Xray mixed 連接埠 `http://127.0.0.1:8000` 是否開啟）。
3. 可選開啟 **Google AI Studio / Gemini API 本地選擇性 PAC 代理**（`pac on|off|status` 或 GUI 開關），僅代理所選 AI 網域，不影響其他流量。

不連線任何第三方伺服器，不安裝自訂憑證。

---

## 預編譯版本（推薦）

從 [Releases](https://github.com/gryuser/antigravity-unlock-app/releases) 下載**單一檔案**直接執行，無需安裝：

- **Windows (x64)：** `AgyUnlock-v*-win64.exe` — 下載後雙擊執行（設定檔儲存於 `%LOCALAPPDATA%\AgyUnlock\agy_unlock_settings.json`）。
- **macOS (Apple Silicon / Intel)：** `AgyUnlock-v*-macos-arm64.dmg` 或 `AgyUnlock-v*-macos-x64.dmg` — 開啟並將 `AgyUnlock.app` 拖入 `Applications`。
  > 首次開啟未簽章的開源應用程式時，macOS Gatekeeper 可能會提示：`系統設定 → 隱私權與安全性 → 仍要打開`，或執行 `xattr -dr com.apple.quarantine /Applications/AgyUnlock.app`。
- **Linux (x64)：** `AgyUnlock-v*-linux-x64`（靜態二進位檔，無 glibc 相依）— `chmod +x AgyUnlock-v*-linux-x64 && ./AgyUnlock-v*-linux-x64`。

所有版本皆透過 GitHub Actions 自動建置，並提供 SHA-256 雜湊值與 VirusTotal 連結。

---

## 終端機 / SSH 一鍵安裝

適用於 SSH 伺服器或終端機快速使用，指令會自動取得最新版本：

**Linux x64 (bash / sh)：**

```bash
curl -fsSL https://raw.githubusercontent.com/gryuser/antigravity-unlock-app/main/install.sh | sh
```

開啟終端機互動介面 (TUI)：

```bash
agy-unlock
```
*（若 `~/.local/bin` 不在 `PATH` 中，請執行 `~/.local/bin/agy-unlock`）*

一鍵安裝並立即套用修補：

```bash
curl -fsSL https://raw.githubusercontent.com/gryuser/antigravity-unlock-app/main/install.sh | sh -s -- patch
```

**`agy` 自動更新後自動重新修補（避免修補失效）：**

```bash
agy-unlock autopatch on      # 開啟（Linux: systemd.path 或 cron；macOS: launchd；Windows: Task Scheduler）
agy-unlock autopatch status  # 查看狀態
agy-unlock autopatch off     # 關閉
```

**Google AI Studio API 選擇性 PAC 代理（選用）：**

```bash
agy-unlock pac on            # 啟動本地 PAC 服務（預設連接埠 20899）
agy-unlock pac status        # 查看狀態、網域與目標代理
agy-unlock pac off           # 關閉並還原系統原有 PAC 設定
```

**Windows (PowerShell)：**

```powershell
irm https://raw.githubusercontent.com/gryuser/antigravity-unlock-app/main/install.ps1 | iex
```

---

## 從原始碼執行與建置

### 需求

- Go 1.26+（建置桌面 GUI 需安裝 [Wails CLI v2](https://wails.io/)）。
- 套用修補前請先關閉 Antigravity / Agy（否則檔案會被鎖定）。

### 啟動 GUI 與 CLI

```bash
wails dev -tags desktop            # 原生 GUI 開發模式（Windows / macOS）
go run . status                    # 顯示偵測到的二進位檔與修補狀態
go run . patch                     # 修補所有偵測到的目標
go run . unpatch                   # 還原修補 (inexigible -> ineligible)
go run . run desktop               # 自動修補 + 透過代理啟動 Antigravity
go run . run cli -- --help         # 自動修補 + 透過代理啟動 Agy CLI
go run . pac status                # 查看本地 AI Studio PAC 代理狀態
```

命令列覆寫代理設定：

```bash
go run . --port 8000 run desktop
go run . --proxy http://127.0.0.1:8000 run desktop
go run . --proxy-mode off run desktop
go run . --no-proxy run desktop
```

### 本地建置

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.4

# Windows x64（輸出：build/bin/AgyUnlock.exe）
wails build -tags desktop -ldflags "-s -w" -o AgyUnlock.exe

# macOS（arm64 / amd64，輸出：build/bin/AgyUnlock.app）
wails build -tags desktop -platform darwin/arm64 -ldflags "-s -w" -o AgyUnlock
codesign --force --deep --sign - build/bin/AgyUnlock.app

# Linux x64（靜態 CLI/TUI 二進位檔）
CGO_ENABLED=0 go build -ldflags "-s -w" -o dist/AgyUnlock .
```

### 檢查與測試

```bash
go vet ./...
go test -v -count=1 ./...
```

---

## 代理模式

設定儲存於 `agy_unlock_settings.json`（PAC 設定儲存於同目錄的 `agy_unlock_aistudio.json`）：

```json
{
  "proxy_host": "127.0.0.1",
  "proxy_port": 8000,
  "proxy_mode": "auto",
  "lang": "zh-Hant",
  "theme": "dark"
}
```

- `auto`（預設）— 檢查 `proxy_host:proxy_port`，若連接埠開啟則使用本地代理；否則依序檢查環境變數（`HTTPS_PROXY`/`HTTP_PROXY`/`ALL_PROXY`）與系統代理（Windows 登錄檔 / macOS `scutil --proxy`）；若皆未設定則直接啟動（適合 TUN 模式 VPN）。
- `on` — 永遠使用指定的本地代理。
- `off` — 永遠不使用代理（清除子處理程序的代理環境變數）。

---

## macOS 與 Linux

- **macOS：** 自動搜尋 `/Applications/Antigravity.app`、`~/Applications/Antigravity.app` 以及 `~/.gemini/bin/agy`、`~/.local/bin/agy`、`~/bin/agy` 或 `PATH`。修改 Mach-O 後會自動進行 ad-hoc 重新簽章（`codesign --force --sign -`）。
- **Linux：** 靜態二進位檔 `AgyUnlock-*-linux-x64`（`CGO_ENABLED=0`）無需 Python 或 glibc 相依即可執行。若 `agy` 為符號連結，會自動解析並修補實際檔案。

## VS Code

Antigravity VS Code 擴充功能（`google.google-antigravity-*` / `google.antigravity-*`）會呼叫 `~/.gemini/bin/agy.exe`。在 `AgyUnlock` 中點選一次「套用修補」即可同步生效。若使用本地代理（非 TUN），請在 VS Code `settings.json` 中加入：

```json
{
  "http.proxy": "http://127.0.0.1:8000",
  "http.proxySupport": "override"
}
```

接著重新載入視窗（`Developer: Reload Window`）。

## 解除安裝 (Uninstall)

如需關閉自動修補、PAC 並還原請先執行 `agy-unlock autopatch off && agy-unlock pac off && agy-unlock unpatch`，再刪除檔案：

- **Linux / macOS：** `rm -rf ~/.local/bin/agy-unlock ~/.config/agy-unlock ~/Library/Application\ Support/AgyUnlock /Applications/AgyUnlock.app`
- **Windows (PowerShell)：** `Remove-Item -Recurse -Force "$env:LOCALAPPDATA\AgyUnlock"` *（若手動下載，一併刪除 `AgyUnlock.exe`）*

## 說明與限制

- 僅修補 `ineligible` 欄位。
- 代理僅透過 `AG_LS_PROXY`、`HTTPS_PROXY`、`HTTP_PROXY` 傳遞給子處理程序（僅當使用者主動開啟選用的 Google AI Studio PAC 時才會修改系統 PAC 位址）。
- 繞過 Google 地區／帳號檢查之相關風險與責任由使用者自行承擔。

<p align="center">
  <img src="assets/app.png" width="112" height="112" alt="Agy Unlock" />
</p>

<h1 align="center">Agy Unlock</h1>

<p align="center">
  <a href="README.md">Русский</a> |
  <a href="README.en.md">English</a> |
  <a href="README.fa.md">فارسی</a> |
  <a href="README.zh-Hans.md">简体中文</a> |
  <b>繁體中文</b>
</p>

適用於 Antigravity 與 Agy CLI 的極簡本地工具。純 Python 編寫，無任何第三方相依套件，打包為**單一執行檔**。

只做兩件事：

1. 將 `language_server` 與 `agy` 二進位檔中的 protobuf 欄位 `ineligible` 替換為 `inexigible`（位元組長度完全相同，不破壞檔案且完全可逆）。
2. 使用本地代理、系統代理或直接透過 VPN/TUN 啟動用戶端（預設偵測本地 Xray mixed 連接埠 `http://127.0.0.1:8000` 是否開啟）。

不連線任何第三方伺服器，不修改系統憑證、hosts 或全域設定，僅對目標二進位檔套用修補。

---

## 預編譯版本（推薦）

從 [Releases](https://github.com/gryuser/agy-unlock-mini/releases) 下載**單一檔案**直接執行，無需安裝：

- **Windows (x64)：** `AgyUnlock-v*-win64.exe` — 下載後雙擊執行（設定檔儲存於 `%LOCALAPPDATA%\AgyUnlock\agy_unlock_settings.json`）。
- **macOS (Apple Silicon / Intel)：** `AgyUnlock-v*-macos-arm64.dmg` 或 `AgyUnlock-v*-macos-x64.dmg` — 開啟並將 `AgyUnlock.app` 拖入 `Applications`。
  > 首次開啟未簽章的開源應用程式時，macOS Gatekeeper 可能會提示：`系統設定 → 隱私權與安全性 → 仍要打開`，或執行 `xattr -dr com.apple.quarantine /Applications/AgyUnlock.app`。
- **Linux (x64)：** `AgyUnlock-v*-linux-x64` — `chmod +x AgyUnlock-v*-linux-x64 && ./AgyUnlock-v*-linux-x64`。

所有版本皆透過 GitHub Actions 自動建置，並提供 SHA-256 雜湊值與 VirusTotal 連結。

---

## 終端機 / SSH 一鍵安裝

適用於 SSH 伺服器或終端機快速使用，指令會自動取得最新版本：

**Linux / macOS (bash / sh)：**

```bash
curl -fsSL https://raw.githubusercontent.com/gryuser/agy-unlock-mini/main/install.sh | sh
```

開啟終端機互動介面 (TUI)：

```bash
agy-unlock
```
*（若 `~/.local/bin` 不在 `PATH` 中，請執行 `~/.local/bin/agy-unlock`；按鍵：`↑`/`↓` 選擇，`Enter`/`Space` 執行，`r` 重新整理，`q` 退出）*

一鍵安裝並立即套用修補：

```bash
curl -fsSL https://raw.githubusercontent.com/gryuser/agy-unlock-mini/main/install.sh | sh -s -- patch
```

**`agy` 自動更新後自動重新修補（避免修補失效）：**

```bash
agy-unlock autopatch on      # 開啟（Linux: systemd.path 或 cron；macOS: launchd；Windows: Task Scheduler）
agy-unlock autopatch status  # 查看狀態
agy-unlock autopatch off     # 關閉
```
*（亦可於 TUI 選單直接切換：`Auto-patch: ON/OFF`）*

**Windows (PowerShell)：**

```powershell
irm https://raw.githubusercontent.com/gryuser/agy-unlock-mini/main/install.ps1 | iex
```

---

## 從原始碼執行與建置

### 需求

- Python 3.8+（僅使用標準函式庫，GUI 需要 `tkinter`）。
- 套用修補前請先關閉 Antigravity / Agy（否則檔案會被鎖定）。

### 啟動圖形介面 (GUI)

```bash
python agy_unlock.py
```

無參數執行時會開啟桌面視窗（無圖形介面的伺服器會自動輸出 `status`）。支援 5 種語言（`ru`、`en`、`fa`、`zh-Hans`、`zh-Hant`）以及深色／淺色主題。

### 命令列 (CLI)

```bash
python agy_unlock.py status                 # 顯示偵測到的二進位檔與修補狀態
python agy_unlock.py patch                  # 修補所有偵測到的目標
python agy_unlock.py unpatch                # 還原修補 (inexigible -> ineligible)
python agy_unlock.py run desktop            # 自動修補 + 透過代理啟動 Antigravity
python agy_unlock.py run cli -- --help      # 自動修補 + 透過代理啟動 Agy CLI
```

命令列覆寫代理設定：

```bash
python agy_unlock.py --port 8000 run desktop
python agy_unlock.py --proxy http://127.0.0.1:8000 run desktop
python agy_unlock.py --proxy-mode off run desktop
python agy_unlock.py --no-proxy run desktop
```

### 本地打包單一執行檔 (PyInstaller)

```bash
pip install pyinstaller
pyinstaller --noconfirm --clean --onefile --noconsole --name AgyUnlock --icon assets/app.ico --add-data "assets;assets" agy_unlock.py
```

### 執行測試

```bash
python -m unittest discover -s tests -v
```

---

## 代理模式

設定儲存於 `agy_unlock_settings.json`：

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
- **Linux：** 可將 `AgyUnlock-*-linux-x64` 或 `agy_unlock.py` 複製到伺服器並執行 `status` / `patch` / `run cli -- ...`。若 `agy` 為符號連結，會自動解析並修補實際檔案。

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

如需關閉自動修補並還原請先執行 `agy-unlock autopatch off && agy-unlock unpatch`，再刪除檔案：

- **Linux / macOS：** `rm -rf ~/.local/bin/agy-unlock ~/.config/agy-unlock ~/Library/Application\ Support/AgyUnlock /Applications/AgyUnlock.app`
- **Windows (PowerShell)：** `Remove-Item -Recurse -Force "$env:LOCALAPPDATA\AgyUnlock"` *（若手動下載，一併刪除 `AgyUnlock.exe`）*

## 說明與限制

- 僅修補 `ineligible` 欄位。
- 代理僅透過 `AG_LS_PROXY`、`HTTPS_PROXY`、`HTTP_PROXY` 傳遞給子處理程序，不會修改系統環境變數或 `hosts`。
- 繞過 Google 地區／帳號檢查之相關風險與責任由使用者自行承擔。

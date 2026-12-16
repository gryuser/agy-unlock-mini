<p align="center">
  <img src="assets/app.png" width="112" height="112" alt="Agy Unlock" />
</p>

<h1 align="center">Agy Unlock</h1>

<p align="center">
  <a href="README.md">Русский</a> |
  <a href="README.en.md">English</a> |
  <a href="README.fa.md">فارسی</a> |
  <b>简体中文</b> |
  <a href="README.zh-Hant.md">繁體中文</a>
</p>

适用于 Antigravity 和 Agy CLI 的极简本地工具。纯 Python 编写，无任何第三方依赖，打包为**单个可执行文件**。

只做两件事：

1. 将 `language_server` 和 `agy` 二进制文件中的 protobuf 字段 `ineligible` 替换为 `inexigible`（字节长度完全相同，不破坏文件且完全可逆）。
2. 使用本地代理、系统代理或直接通过 VPN/TUN 启动客户端（默认检测本地 Xray mixed 端口 `http://127.0.0.1:8000` 是否开放）。

不连接任何第三方服务器，不修改系统证书、hosts 或全局设置，仅对目标二进制文件执行补丁。

---

## 预编译版本（推荐）

从 [Releases](https://github.com/gryuser/agy-unlock-mini/releases) 下载**单个文件**直接运行，无需安装：

- **Windows (x64)：** `AgyUnlock-v*-win64.exe` — 下载后双击运行（配置文件保存在 `%LOCALAPPDATA%\AgyUnlock\agy_unlock_settings.json`）。
- **macOS (Apple Silicon / Intel)：** `AgyUnlock-v*-macos-arm64.dmg` 或 `AgyUnlock-v*-macos-x64.dmg` — 打开并将 `AgyUnlock.app` 拖入 `Applications`。
  > 首次运行未签名的开源应用时，macOS Gatekeeper 可能会提示：`系统设置 → 隐私与安全性 → 仍要打开`，或运行 `xattr -dr com.apple.quarantine /Applications/AgyUnlock.app`。
- **Linux (x64)：** `AgyUnlock-v*-linux-x64` — `chmod +x AgyUnlock-v*-linux-x64 && ./AgyUnlock-v*-linux-x64`。

所有版本均通过 GitHub Actions 自动构建，并附带 SHA-256 校验值与 VirusTotal 链接。

---

## 终端 / SSH 一键安装

适用于 SSH 服务器或终端快速使用，命令会自动拉取最新版本：

**Linux / macOS (bash / sh)：**

```bash
curl -fsSL https://raw.githubusercontent.com/gryuser/agy-unlock-mini/main/install.sh | sh
```

打开终端交互界面 (TUI)：

```bash
agy-unlock
```
*（若 `~/.local/bin` 不在 `PATH` 中，请运行 `~/.local/bin/agy-unlock`；按键：`↑`/`↓` 选择，`Enter`/`Space` 执行，`r` 刷新，`q` 退出）*

一键安装并立即打补丁：

```bash
curl -fsSL https://raw.githubusercontent.com/gryuser/agy-unlock-mini/main/install.sh | sh -s -- patch
```

**`agy` 自动更新后自动重打补丁（防止补丁失效）：**

```bash
agy-unlock autopatch on      # 开启（Linux: systemd.path 或 cron；macOS: launchd；Windows: Task Scheduler）
agy-unlock autopatch status  # 查看状态
agy-unlock autopatch off     # 关闭
```
*（也可在 TUI 菜单中直接切换：`Auto-patch: ON/OFF`）*

**Windows (PowerShell)：**

```powershell
irm https://raw.githubusercontent.com/gryuser/agy-unlock-mini/main/install.ps1 | iex
```

---

## 从源码运行与构建

### 环境要求

- Python 3.8+（仅使用标准库，GUI 需要 `tkinter`）。
- 打补丁前请先关闭 Antigravity / Agy（否则文件会被占用）。

### 启动图形界面 (GUI)

```bash
python agy_unlock.py
```

无参数运行时会打开桌面窗口（无图形界面的服务器会自动输出 `status`）。支持 5 种语言（`ru`、`en`、`fa`、`zh-Hans`、`zh-Hant`）以及深色/浅色主题。

### 命令行 (CLI)

```bash
python agy_unlock.py status                 # 查看已发现的二进制文件与补丁状态
python agy_unlock.py patch                  # 为所有目标打补丁
python agy_unlock.py unpatch                # 还原补丁 (inexigible -> ineligible)
python agy_unlock.py run desktop            # 自动打补丁 + 通过代理启动 Antigravity
python agy_unlock.py run cli -- --help      # 自动打补丁 + 通过代理启动 Agy CLI
```

命令行覆盖代理设置：

```bash
python agy_unlock.py --port 8000 run desktop
python agy_unlock.py --proxy http://127.0.0.1:8000 run desktop
python agy_unlock.py --proxy-mode off run desktop
python agy_unlock.py --no-proxy run desktop
```

### 本地打包单文件 (PyInstaller)

```bash
pip install pyinstaller
pyinstaller --noconfirm --clean --onefile --noconsole --name AgyUnlock --icon assets/app.ico --add-data "assets;assets" agy_unlock.py
```

### 运行测试

```bash
python -m unittest discover -s tests -v
```

---

## 代理模式

配置文件保存在 `agy_unlock_settings.json`：

```json
{
  "proxy_host": "127.0.0.1",
  "proxy_port": 8000,
  "proxy_mode": "auto",
  "lang": "zh-Hans",
  "theme": "dark"
}
```

- `auto`（默认）— 检测 `proxy_host:proxy_port`，端口开放则使用本地代理；否则依次检查环境变量（`HTTPS_PROXY`/`HTTP_PROXY`/`ALL_PROXY`）和操作系统代理（Windows 注册表 / macOS `scutil --proxy`）；均未配置时直接启动（适合 TUN 模式 VPN）。
- `on` — 始终使用指定的本地代理。
- `off` — 始终不使用代理（清除子进程代理环境变量）。

---

## macOS 与 Linux

- **macOS：** 自动查找 `/Applications/Antigravity.app`、`~/Applications/Antigravity.app` 以及 `~/.gemini/bin/agy`、`~/.local/bin/agy`、`~/bin/agy` 或 `PATH`。修改 Mach-O 后会自动执行 ad-hoc 重签名（`codesign --force --sign -`）。
- **Linux：** 可将 `AgyUnlock-*-linux-x64` 或 `agy_unlock.py` 复制到服务器并运行 `status` / `patch` / `run cli -- ...`。若 `agy` 为软链接，会自动解析并修补真实文件。

## VS Code

Antigravity VS Code 扩展（`google.google-antigravity-*` / `google.antigravity-*`）会调用 `~/.gemini/bin/agy.exe`。在 `AgyUnlock` 中点击一次「打补丁」即可同步生效。若使用本地代理（非 TUN），请在 VS Code `settings.json` 中添加：

```json
{
  "http.proxy": "http://127.0.0.1:8000",
  "http.proxySupport": "override"
}
```

然后重新加载窗口（`Developer: Reload Window`）。

## 卸载 (Uninstall)

如需关闭自动补丁并还原请先执行 `agy-unlock autopatch off && agy-unlock unpatch`，再删除文件：

- **Linux / macOS：** `rm -rf ~/.local/bin/agy-unlock ~/.config/agy-unlock ~/Library/Application\ Support/AgyUnlock /Applications/AgyUnlock.app`
- **Windows (PowerShell)：** `Remove-Item -Recurse -Force "$env:LOCALAPPDATA\AgyUnlock"` *（如手动下载，一并删除 `AgyUnlock.exe`）*

## 说明与限制

- 仅修改 `ineligible` 字段。
- 代理仅通过 `AG_LS_PROXY`、`HTTPS_PROXY`、`HTTP_PROXY` 传递给子进程，不更改系统环境变量或 `hosts`。
- 绕过 Google 地区/账号检测的相关风险与合规责任由用户自行承担。

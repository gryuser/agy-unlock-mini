<p align="center">
  <img src="assets/app.png" width="112" height="112" alt="Antigravity Unlocker App" />
</p>

<h1 align="center">Antigravity Unlocker App</h1>

<p align="center">
  <a href="README.md">Русский</a> |
  <a href="README.en.md">English</a> |
  <a href="README.fa.md">فارسی</a> |
  <b>简体中文</b> |
  <a href="README.zh-Hant.md">繁體中文</a>
</p>

适用于 Antigravity 和 Agy CLI 的极简原生工具，基于 **Go + Wails v2** 重写（零 Python / PyInstaller）。打包为**单个原生二进制文件**，界面即时响应，支持 5 种语言（`ru`、`en`、`fa`、`zh-Hans`、`zh-Hant`）、深色/浅色主题，以及静态链接的 Linux CLI/TUI 版本（`CGO_ENABLED=0`）。

功能一览：

1. 将 `language_server` 和 `agy` 二进制文件中的 protobuf 字段 `ineligible` 替换为 `inexigible`（字节长度完全相同，不破坏文件且完全可逆）。
2. 使用本地代理、系统代理或直接通过 VPN/TUN 启动客户端（默认检测本地 Xray mixed 端口 `http://127.0.0.1:8000` 是否开放）。
3. 可选开启 **Google AI Studio / Gemini API 本地选择性 PAC 代理**（`pac on|off|status` 或 GUI 开关），仅代理所选 AI 域名，不影响其他流量。

不连接任何第三方服务器，不安装自定义证书。

---

## 预编译版本（推荐）

从 [Releases](https://github.com/gryuser/antigravity-unlock-app/releases) 下载**单个文件**直接运行，无需安装：

- **Windows (x64)：** `AgyUnlock-v*-win64.exe` — 下载后双击运行（配置文件保存在 `%LOCALAPPDATA%\AgyUnlock\agy_unlock_settings.json`）。
- **macOS (Apple Silicon / Intel)：** `AgyUnlock-v*-macos-arm64.dmg` 或 `AgyUnlock-v*-macos-x64.dmg` — 打开并将 `AgyUnlock.app` 拖入 `Applications`。
  > 首次运行未签名的开源应用时，macOS Gatekeeper 可能会提示：`系统设置 → 隐私与安全性 → 仍要打开`，或运行 `xattr -dr com.apple.quarantine /Applications/AgyUnlock.app`。
- **Linux (x64)：** `AgyUnlock-v*-linux-x64`（静态二进制文件，无 glibc 依赖）— `chmod +x AgyUnlock-v*-linux-x64 && ./AgyUnlock-v*-linux-x64`。

所有版本均通过 GitHub Actions 自动构建，并附带 SHA-256 校验值与 VirusTotal 链接。

---

## 终端 / SSH 一键安装

适用于 SSH 服务器或终端快速使用，命令会自动拉取最新版本：

**Linux x64 (bash / sh)：**

```bash
curl -fsSL https://raw.githubusercontent.com/gryuser/antigravity-unlock-app/main/install.sh | sh
```

打开终端交互界面 (TUI)：

```bash
agy-unlock
```
*（若 `~/.local/bin` 不在 `PATH` 中，请运行 `~/.local/bin/agy-unlock`）*

一键安装并立即打补丁：

```bash
curl -fsSL https://raw.githubusercontent.com/gryuser/antigravity-unlock-app/main/install.sh | sh -s -- patch
```

**`agy` 自动更新后自动重打补丁（防止补丁失效）：**

```bash
agy-unlock autopatch on      # 开启（Linux: systemd.path 或 cron；macOS: launchd；Windows: Task Scheduler）
agy-unlock autopatch status  # 查看状态
agy-unlock autopatch off     # 关闭
```

**Google AI Studio API 选择性 PAC 代理（可选）：**

```bash
agy-unlock pac on            # 启动本地 PAC 服务（默认端口 20899）
agy-unlock pac status        # 查看状态、域名与目标代理
agy-unlock pac off           # 关闭并恢复系统原有 PAC 设置
```

**Windows (PowerShell)：**

```powershell
irm https://raw.githubusercontent.com/gryuser/antigravity-unlock-app/main/install.ps1 | iex
```

---

## 从源码运行与构建

### 环境要求

- Go 1.26+（构建桌面 GUI 需安装 [Wails CLI v2](https://wails.io/)）。
- 打补丁前请先关闭 Antigravity / Agy（否则文件会被占用）。

### 启动 GUI 与 CLI

```bash
wails dev -tags desktop            # 原生 GUI 开发模式（Windows / macOS）
go run . status                    # 查看已发现的二进制文件与补丁状态
go run . patch                     # 为所有目标打补丁
go run . unpatch                   # 还原补丁 (inexigible -> ineligible)
go run . run desktop               # 自动打补丁 + 通过代理启动 Antigravity
go run . run cli -- --help         # 自动打补丁 + 通过代理启动 Agy CLI
go run . pac status                # 查看本地 AI Studio PAC 代理状态
```

命令行覆盖代理设置：

```bash
go run . --port 8000 run desktop
go run . --proxy http://127.0.0.1:8000 run desktop
go run . --proxy-mode off run desktop
go run . --no-proxy run desktop
```

### 本地构建

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.4

# Windows x64（输出：build/bin/AgyUnlock.exe）
wails build -tags desktop -ldflags "-s -w" -o AgyUnlock.exe

# macOS（arm64 / amd64，输出：build/bin/AgyUnlock.app）
wails build -tags desktop -platform darwin/arm64 -ldflags "-s -w" -o AgyUnlock
codesign --force --deep --sign - build/bin/AgyUnlock.app

# Linux x64（静态 CLI/TUI 二进制文件）
CGO_ENABLED=0 go build -ldflags "-s -w" -o dist/AgyUnlock .
```

### 检查与测试

```bash
go vet ./...
go test -v -count=1 ./...
```

---

## 代理模式

配置文件保存在 `agy_unlock_settings.json`（PAC 配置保存在同目录的 `agy_unlock_aistudio.json`）：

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
- **Linux：** 静态二进制文件 `AgyUnlock-*-linux-x64`（`CGO_ENABLED=0`）无需 Python 或 glibc 依赖即可运行。若 `agy` 为软链接，会自动解析并修补真实文件。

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

如需关闭自动补丁、PAC 并还原请先执行 `agy-unlock autopatch off && agy-unlock pac off && agy-unlock unpatch`，再删除文件：

- **Linux / macOS：** `rm -rf ~/.local/bin/agy-unlock ~/.config/agy-unlock ~/Library/Application\ Support/AgyUnlock /Applications/AgyUnlock.app`
- **Windows (PowerShell)：** `Remove-Item -Recurse -Force "$env:LOCALAPPDATA\AgyUnlock"` *（如手动下载，一并删除 `AgyUnlock.exe`）*

## 说明与限制

- 仅修改 `ineligible` 字段。
- 代理仅通过 `AG_LS_PROXY`、`HTTPS_PROXY`、`HTTP_PROXY` 传递给子进程（仅当用户主动开启可选的 Google AI Studio PAC 时才会修改系统 PAC 地址）。
- 绕过 Google 地区/账号检测的相关风险与合规责任由用户自行承担。

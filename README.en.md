<p align="center">
  <img src="assets/app.png" width="112" height="112" alt="Antigravity Unlocker App" />
</p>

<h1 align="center">Antigravity Unlocker App</h1>

<p align="center">
  <a href="README.md">Русский</a> |
  <b>English</b> |
  <a href="README.fa.md">فارسی</a> |
  <a href="README.zh-Hans.md">简体中文</a> |
  <a href="README.zh-Hant.md">繁體中文</a>
</p>

Minimal native utility for Antigravity and Agy CLI built with **Go + Wails v2** (zero Python / PyInstaller). Ships as a **single native binary** with an instant desktop UI, 5 languages (`ru`, `en`, `fa`, `zh-Hans`, `zh-Hant`), dark/light themes, and a static Linux CLI/TUI binary (`CGO_ENABLED=0`).

What it does:

1. Replaces the protobuf field `ineligible` with `inexigible` inside `language_server` and `agy` binaries (exact same byte length, safe and fully reversible).
2. Launches the client with a local proxy, system proxy, or directly over VPN/TUN (by default checks for a local Xray mixed proxy on `http://127.0.0.1:8000` if the port is open).
3. Optionally runs a local **selective PAC proxy for Google AI Studio / Gemini API** (`pac on|off|status` or the GUI toggle) — routes only selected AI domains through your proxy while leaving other traffic untouched.

No third-party servers, licenses, groups, or certificates.

---

## Prebuilt Releases (Recommended)

Download a **single file** from [Releases](https://github.com/gryuser/antigravity-unlock-app/releases) and run it — no installer or script folders required:

- **Windows (x64):** `AgyUnlock-v*-win64.exe` — download and double-click (`agy_unlock_settings.json` is stored in `%LOCALAPPDATA%\AgyUnlock`).
- **macOS (Apple Silicon / Intel):** `AgyUnlock-v*-macos-arm64.dmg` or `AgyUnlock-v*-macos-x64.dmg` — open and drag `AgyUnlock.app` to `Applications`.
  > On first launch of an unsigned open-source app, macOS Gatekeeper may prompt you: `System Settings → Privacy & Security → Open Anyway`, or run `xattr -dr com.apple.quarantine /Applications/AgyUnlock.app`.
- **Linux (x64):** `AgyUnlock-v*-linux-x64` (static binary, zero glibc dependency) — `chmod +x AgyUnlock-v*-linux-x64 && ./AgyUnlock-v*-linux-x64`.

All releases are built automatically via GitHub Actions with SHA-256 checksums and VirusTotal links.

---

## Terminal / SSH Install

For SSH servers or quick terminal setup. The command automatically downloads the latest release:

**Linux x64 (bash / sh):**

```bash
curl -fsSL https://raw.githubusercontent.com/gryuser/antigravity-unlock-app/main/install.sh | sh
```

Open the interactive terminal UI (TUI):

```bash
agy-unlock
```
*(if `~/.local/bin` is not in `PATH`, run `~/.local/bin/agy-unlock`)*

Install and patch immediately in one command (without TUI):

```bash
curl -fsSL https://raw.githubusercontent.com/gryuser/antigravity-unlock-app/main/install.sh | sh -s -- patch
```

**Auto-patch after `agy` auto-updates (keeps the patch active):**

```bash
agy-unlock autopatch on      # enable (Linux: systemd.path or cron; macOS: launchd; Windows: Task Scheduler)
agy-unlock autopatch status  # check status
agy-unlock autopatch off     # disable
```

**Selective PAC proxy for Google AI Studio API (optional):**

```bash
agy-unlock pac on            # start local PAC server (default port 20899)
agy-unlock pac status        # inspect status, domains, and target proxy
agy-unlock pac off           # stop and restore previous system PAC setting
```

**Windows (PowerShell):**

```powershell
irm https://raw.githubusercontent.com/gryuser/antigravity-unlock-app/main/install.ps1 | iex
```

---

## Running & Building from Source

### Requirements

- Go 1.26+ (plus [Wails CLI v2](https://wails.io/) for desktop GUI builds).
- Close Antigravity / Agy before patching (otherwise the binary is locked).

### Launch GUI & CLI

```bash
wails dev -tags desktop            # native GUI dev mode (Windows / macOS)
go run . status                    # show discovered binaries and patch state
go run . patch                     # patch all discovered binaries
go run . unpatch                   # revert patch (inexigible -> ineligible)
go run . run desktop               # auto-patch + launch Antigravity with proxy
go run . run cli -- --help         # auto-patch + launch Agy CLI with proxy
go run . pac status                # show local AI Studio PAC proxy status
```

Proxy overrides from the command line:

```bash
go run . --port 8000 run desktop
go run . --proxy http://127.0.0.1:8000 run desktop
go run . --proxy-mode off run desktop
go run . --no-proxy run desktop
```

### Build Locally

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.4

# Windows x64 (output: build/bin/AgyUnlock.exe)
wails build -tags desktop -ldflags "-s -w" -o AgyUnlock.exe

# macOS (arm64 / amd64, output: build/bin/AgyUnlock.app)
wails build -tags desktop -platform darwin/arm64 -ldflags "-s -w" -o AgyUnlock
codesign --force --deep --sign - build/bin/AgyUnlock.app

# Linux x64 (static CLI/TUI binary)
CGO_ENABLED=0 go build -ldflags "-s -w" -o dist/AgyUnlock .
```

### Vet & Tests

```bash
go vet ./...
go test -v -count=1 ./...
```

---

## Proxy Modes

Settings are stored in `agy_unlock_settings.json` (PAC settings in `agy_unlock_aistudio.json` next to it):

```json
{
  "proxy_host": "127.0.0.1",
  "proxy_port": 8000,
  "proxy_mode": "auto",
  "lang": "en",
  "theme": "dark"
}
```

- `auto` (default) — checks `proxy_host:proxy_port`; if open, uses it. Otherwise falls back to environment variables (`HTTPS_PROXY`/`HTTP_PROXY`/`ALL_PROXY`), then OS system proxy (Windows registry `ProxyEnable`/`ProxyServer`; macOS `scutil --proxy`). If none is configured, launches directly (standard for TUN VPNs).
- `on` — always pass the configured local proxy.
- `off` — always launch without proxy (clears proxy environment variables).

---

## macOS & Linux

- **macOS:** Searches for Antigravity in `/Applications/Antigravity.app` and `~/Applications/Antigravity.app`, and `agy` in `~/.gemini/bin/agy`, `~/.local/bin/agy`, `~/bin/agy`, or `PATH`. After patching a Mach-O binary, the tool automatically re-signs it ad-hoc (`codesign --force --sign -`).
- **Linux:** Copy the single static `AgyUnlock-*-linux-x64` binary (`CGO_ENABLED=0`) to any x64 server — zero Python or glibc dependencies. If `agy` is a symlink, the real target file is resolved and patched.

## VS Code

The Antigravity VS Code extension (`google.google-antigravity-*` / `google.antigravity-*`) launches `~/.gemini/bin/agy.exe`. Clicking **Patch** once in `AgyUnlock` patches the VS Code extension binary as well. If using a local proxy (not TUN), add to VS Code `settings.json`:

```json
{
  "http.proxy": "http://127.0.0.1:8000",
  "http.proxySupport": "override"
}
```

and reload the window (`Developer: Reload Window`).

## Uninstall

Optionally disable auto-patch, PAC, and revert the patch first (`agy-unlock autopatch off && agy-unlock pac off && agy-unlock unpatch`), then remove files:

- **Linux / macOS:** `rm -rf ~/.local/bin/agy-unlock ~/.config/agy-unlock ~/Library/Application\ Support/AgyUnlock /Applications/AgyUnlock.app`
- **Windows (PowerShell):** `Remove-Item -Recurse -Force "$env:LOCALAPPDATA\AgyUnlock"` *(and delete `AgyUnlock.exe` if downloaded manually)*

## Limitations

- Only the `ineligible` field is patched (main account eligibility bypass).
- Proxy settings are passed via `AG_LS_PROXY`, `HTTPS_PROXY`, and `HTTP_PROXY` to the child process only (system PAC AutoConfigURL is only modified when you explicitly enable the optional Google AI Studio PAC feature).
- This utility does not evaluate legal or terms-of-service implications of bypassing Google region/account checks — usage is the user's responsibility.

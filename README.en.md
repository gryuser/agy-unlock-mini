<p align="center">
  <img src="assets/app.png" width="112" height="112" alt="Agy Unlock" />
</p>

<h1 align="center">Agy Unlock</h1>

<p align="center">
  <a href="README.md">Русский</a> |
  <b>English</b> |
  <a href="README.fa.md">فارسی</a> |
  <a href="README.zh-Hans.md">简体中文</a> |
  <a href="README.zh-Hant.md">繁體中文</a>
</p>

Minimal local utility for Antigravity and Agy CLI. Pure Python with zero third-party dependencies, packaged into a **single executable**.

It does exactly two things:

1. Replaces the protobuf field `ineligible` with `inexigible` inside `language_server` and `agy` binaries (exact same byte length, safe and fully reversible).
2. Launches the client with a local proxy, system proxy, or directly over VPN/TUN (by default checks for a local Xray mixed proxy on `http://127.0.0.1:8000` if the port is open).

No third-party servers, licenses, groups, certificates, or system-wide settings. Changes are strictly limited to the target binaries.

---

## Prebuilt Releases (Recommended)

Download a **single file** from [Releases](https://github.com/gryuser/agy-unlock-mini/releases) and run it — no installer or script folders required:

- **Windows (x64):** `AgyUnlock-v*-win64.exe` — download and double-click (`agy_unlock_settings.json` is stored in `%LOCALAPPDATA%\AgyUnlock`).
- **macOS (Apple Silicon / Intel):** `AgyUnlock-v*-macos-arm64.dmg` or `AgyUnlock-v*-macos-x64.dmg` — open and drag `AgyUnlock.app` to `Applications`.
  > On first launch of an unsigned open-source app, macOS Gatekeeper may prompt you: `System Settings → Privacy & Security → Open Anyway`, or run `xattr -dr com.apple.quarantine /Applications/AgyUnlock.app`.
- **Linux (x64):** `AgyUnlock-v*-linux-x64` — `chmod +x AgyUnlock-v*-linux-x64 && ./AgyUnlock-v*-linux-x64`.

All releases are built automatically via GitHub Actions with SHA-256 checksums and VirusTotal links.

---

## Terminal / SSH Install

For SSH servers or quick terminal setup. The command automatically downloads the latest release:

**Linux / macOS (bash / sh):**

```bash
curl -fsSL https://raw.githubusercontent.com/gryuser/agy-unlock-mini/main/install.sh | sh
```

Open the interactive terminal UI (TUI):

```bash
agy-unlock
```
*(if `~/.local/bin` is not in `PATH`, run `~/.local/bin/agy-unlock`; controls: `↑`/`↓` select, `Enter`/`Space` run, `r` refresh, `q` quit)*

Install and patch immediately in one command (without TUI):

```bash
curl -fsSL https://raw.githubusercontent.com/gryuser/agy-unlock-mini/main/install.sh | sh -s -- patch
```

**Auto-patch after `agy` auto-updates (keeps the patch active):**

```bash
agy-unlock autopatch on      # enable (Linux: systemd.path or cron; macOS: launchd; Windows: Task Scheduler)
agy-unlock autopatch status  # check status
agy-unlock autopatch off     # disable
```
*(also toggleable inside the TUI menu: `Auto-patch: ON/OFF`)*

**Windows (PowerShell):**

```powershell
irm https://raw.githubusercontent.com/gryuser/agy-unlock-mini/main/install.ps1 | iex
```

---

## Running & Building from Source

### Requirements

- Python 3.8+ (standard library only + `tkinter` for GUI).
- Close Antigravity / Agy before patching (otherwise the binary is locked).

### Launch GUI

```bash
python agy_unlock.py
```

Running without arguments opens the desktop GUI (when `tkinter` and a display session are available; on headless servers it prints `status`). Supports 5 languages (`ru`, `en`, `fa`, `zh-Hans`, `zh-Hant`) and dark/light themes.

### CLI Commands

```bash
python agy_unlock.py status                 # show discovered binaries and patch state
python agy_unlock.py patch                  # patch all discovered binaries
python agy_unlock.py unpatch                # revert patch (inexigible -> ineligible)
python agy_unlock.py run desktop            # auto-patch + launch Antigravity with proxy
python agy_unlock.py run cli -- --help      # auto-patch + launch Agy CLI with proxy
```

Proxy overrides from the command line:

```bash
python agy_unlock.py --port 8000 run desktop
python agy_unlock.py --proxy http://127.0.0.1:8000 run desktop
python agy_unlock.py --proxy-mode off run desktop
python agy_unlock.py --no-proxy run desktop
```

### Build Single-File Executable Locally (PyInstaller)

```bash
pip install pyinstaller
pyinstaller --noconfirm --clean --onefile --noconsole --name AgyUnlock --icon assets/app.ico --add-data "assets;assets" agy_unlock.py
```

The output file will be created at `dist/AgyUnlock.exe`.

### Tests

```bash
python -m unittest discover -s tests -v
```

---

## Proxy Modes

Settings are stored in `agy_unlock_settings.json`:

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
- **Linux:** Copy the single `AgyUnlock-*-linux-x64` binary or `agy_unlock.py` to your server and run `status` / `patch` / `run cli -- ...`. If `agy` is a symlink, the real target file is resolved and patched.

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

Optionally disable auto-patch and revert the patch first (`agy-unlock autopatch off && agy-unlock unpatch`), then remove files:

- **Linux / macOS:** `rm -rf ~/.local/bin/agy-unlock ~/.config/agy-unlock ~/Library/Application\ Support/AgyUnlock /Applications/AgyUnlock.app`
- **Windows (PowerShell):** `Remove-Item -Recurse -Force "$env:LOCALAPPDATA\AgyUnlock"` *(and delete `AgyUnlock.exe` if downloaded manually)*

## Limitations

- Only the `ineligible` field is patched (main account eligibility bypass).
- Proxy settings are passed via `AG_LS_PROXY`, `HTTPS_PROXY`, and `HTTP_PROXY` to the child process only. System environment variables and `hosts` are never modified.
- This utility does not evaluate legal or terms-of-service implications of bypassing Google region/account checks — usage is the user's responsibility.

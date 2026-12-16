<p align="center">
  <img src="assets/app.png" width="112" height="112" alt="Agy Unlock" />
</p>

<h1 align="center">Agy Unlock</h1>

<p align="center">
  <a href="README.md">Русский</a> |
  <a href="README.en.md">English</a> |
  <b>فارسی</b> |
  <a href="README.zh-Hans.md">简体中文</a> |
  <a href="README.zh-Hant.md">繁體中文</a>
</p>

<div dir="rtl">

ابزار محلی و سبک برای Antigravity و Agy CLI. نوشته‌شده با پایتون خالص بدون وابستگی خارجی و قابل اجرا به‌صورت **یک فایل اجرایی مستقل**.

دقیقاً دو کار انجام می‌دهد:

1. در فایل‌های باینری `language_server` و `agy` فیلد protobuf به نام `ineligible` را به `inexigible` تغییر می‌دهد (طول بایت دقیقاً یکسان است، بنابراین فایل خراب نمی‌شود و کاملاً برگشت‌پذیر است).
2. کلاینت را با پروکسی محلی، پروکسی سیستم یا به‌صورت مستقیم روی VPN/TUN اجرا می‌کند (به‌طور پیش‌فرض اگر پورت پروکسی محلی Xray روی `http://127.0.0.1:8000` باز باشد، از آن استفاده می‌کند).

هیچ سرور خارجی، لایسنس، گروه، گواهی‌نامه یا تغییری در تنظیمات سیستم وجود ندارد. تمام تغییرات فقط روی باینری‌های مشخص‌شده انجام می‌شود.

---

## نسخه‌های آماده (پیشنهادی)

فقط **یک فایل** را از بخش [Releases](https://github.com/gryuser/agy-unlock-mini/releases) دانلود و اجرا کنید — بدون نیاز به نصب:

- **ویندوز (x64):** `AgyUnlock-v*-win64.exe` — دانلود و اجرای مستقیم (تنظیمات در `%LOCALAPPDATA%\AgyUnlock\agy_unlock_settings.json` ذخیره می‌شود).
- **مک‌اواس (Apple Silicon / Intel):** `AgyUnlock-v*-macos-arm64.dmg` یا `AgyUnlock-v*-macos-x64.dmg` — باز کنید و `AgyUnlock.app` را به پوشه `Applications` بکشید.
  > در اولین اجرا ممکن است Gatekeeper هشدار دهد: `System Settings → Privacy & Security → Open Anyway` یا در ترمینال اجرا کنید: `xattr -dr com.apple.quarantine /Applications/AgyUnlock.app`.
- **لینوکس (x64):** `AgyUnlock-v*-linux-x64` — اجرا با `chmod +x AgyUnlock-v*-linux-x64 && ./AgyUnlock-v*-linux-x64`.

تمام نسخه‌ها به‌صورت خودکار در GitHub Actions ساخته می‌شوند و همراه با هش SHA-256 و لینک VirusTotal منتشر می‌گردند.

---

## نصب از طریق ترمینال / SSH

برای سرورهای SSH یا اجرای سریع در ترمینال. دستور به‌صورت خودکار آخرین نسخه را دانلود می‌کند:

**لینوکس / مک‌اواس (bash / sh):**

</div>

```bash
curl -fsSL https://raw.githubusercontent.com/gryuser/agy-unlock-mini/main/install.sh | sh
```

<div dir="rtl">

باز کردن رابط تعاملی ترمینال (TUI) با کلیدهای جهت‌نما:

</div>

```bash
agy-unlock
```

<div dir="rtl">

*(اگر `~/.local/bin` در `PATH` نیست، از `~/.local/bin/agy-unlock` استفاده کنید؛ کلیدها: `↑`/`↓` انتخاب، `Enter`/`Space` اجرا، `r` بروزرسانی، `q` خروج)*

نصب و پچ فوری در یک دستور:

</div>

```bash
curl -fsSL https://raw.githubusercontent.com/gryuser/agy-unlock-mini/main/install.sh | sh -s -- patch
```

<div dir="rtl">

**پچ خودکار پس از آپدیت‌های `agy` (جلوگیری از پاک شدن پچ):**

</div>

```bash
agy-unlock autopatch on      # فعال‌سازی (Linux: systemd.path یا cron؛ macOS: launchd؛ Windows: Task Scheduler)
agy-unlock autopatch status  # بررسی وضعیت
agy-unlock autopatch off     # غیرفعال‌سازی
```

<div dir="rtl">

*(از داخل منوی TUI نیز قابل تغییر است: `Auto-patch: ON/OFF`)*

**ویندوز (PowerShell):**

</div>

```powershell
irm https://raw.githubusercontent.com/gryuser/agy-unlock-mini/main/install.ps1 | iex
```

<div dir="rtl">

---

## اجرا و ساخت از سورس

### پیش‌نیازها

- Python 3.8+ (فقط کتابخانه استاندارد + `tkinter` برای رابط گرافیکی).
- بسته بودن Antigravity / Agy هنگام پچ کردن (در غیر این صورت فایل در حال استفاده است).

### اجرای رابط گرافیکی (GUI)

</div>

```bash
python agy_unlock.py
```

<div dir="rtl">

اجرا بدون آرگومان پنجره گرافیکی را باز می‌کند (در سرورهای بدون نمایشگر، خروجی `status` نمایش داده می‌شود). از ۵ زبان (`ru`, `en`, `fa`, `zh-Hans`, `zh-Hant`) و تم تیره / روشن پشتیبانی می‌کند.

### دستورات خط فرمان (CLI)

</div>

```bash
python agy_unlock.py status                 # نمایش باینری‌های پیدا شده و وضعیت پچ
python agy_unlock.py patch                  # پچ کردن همه فایل‌های پیدا شده
python agy_unlock.py unpatch                # بازگردانی پچ (inexigible -> ineligible)
python agy_unlock.py run desktop            # پچ خودکار + اجرای Antigravity با پروکسی
python agy_unlock.py run cli -- --help      # پچ خودکار + اجرای Agy CLI با پروکسی
```

<div dir="rtl">

تغییر تنظیمات پروکسی از خط فرمان:

</div>

```bash
python agy_unlock.py --port 8000 run desktop
python agy_unlock.py --proxy http://127.0.0.1:8000 run desktop
python agy_unlock.py --proxy-mode off run desktop
python agy_unlock.py --no-proxy run desktop
```

<div dir="rtl">

### ساخت فایل اجرایی تکی (PyInstaller)

</div>

```bash
pip install pyinstaller
pyinstaller --noconfirm --clean --onefile --noconsole --name AgyUnlock --icon assets/app.ico --add-data "assets;assets" agy_unlock.py
```

<div dir="rtl">

### اجرای تست‌ها

</div>

```bash
python -m unittest discover -s tests -v
```

<div dir="rtl">

---

## حالت‌های پروکسی

تنظیمات در فایل `agy_unlock_settings.json` ذخیره می‌شوند:

</div>

```json
{
  "proxy_host": "127.0.0.1",
  "proxy_port": 8000,
  "proxy_mode": "auto",
  "lang": "fa",
  "theme": "dark"
}
```

<div dir="rtl">

- `auto` (پیش‌فرض) — پورت پروکسی محلی `proxy_host:proxy_port` را بررسی می‌کند؛ اگر باز باشد از آن استفاده می‌کند. در غیر این صورت از متغیرهای محیطی (`HTTPS_PROXY`/`HTTP_PROXY`/`ALL_PROXY`) و سپس پروکسی سیستم‌عامل استفاده می‌کند. اگر هیچ‌کدام فعال نباشد، مستقیم اجرا می‌شود (مناسب برای VPN با حالت TUN).
- `on` — همیشه پروکسی محلی مشخص‌شده را اعمال می‌کند.
- `off` — همیشه بدون پروکسی اجرا می‌شود (متغیرهای پروکسی پاک می‌شوند).

---

## مک‌اواس و لینوکس

- **مک‌اواس:** برنامه Antigravity را در `/Applications/Antigravity.app` و `~/Applications/Antigravity.app` و ابزار `agy` را در `~/.gemini/bin/agy`، `~/.local/bin/agy`، `~/bin/agy` یا `PATH` پیدا می‌کند. پس از تغییر باینری Mach-O، امضای ad-hoc به‌طور خودکار انجام می‌شود (`codesign --force --sign -`).
- **لینوکس:** می‌توانید فایل باینری `AgyUnlock-*-linux-x64` یا `agy_unlock.py` را روی سرور کپی کرده و دستورات `status` / `patch` / `run cli -- ...` را اجرا کنید.

## افزونه VS Code

افزونه Antigravity در VS Code فایل `~/.gemini/bin/agy.exe` را اجرا می‌کند. با یک بار زدن «پچ کردن» در `AgyUnlock`، افزونه VS Code نیز پچ می‌شود. در صورت استفاده از پروکسی محلی (غیر از TUN)، این تنظیمات را به `settings.json` در VS Code اضافه کنید:

</div>

```json
{
  "http.proxy": "http://127.0.0.1:8000",
  "http.proxySupport": "override"
}
```

<div dir="rtl">

و پنجره را مجدد بارگذاری کنید (`Developer: Reload Window`).

## حذف (Uninstall)

در صورت تمایل ابتدا پچ خودکار را غیرفعال کرده و پچ را برگردانید (`agy-unlock autopatch off && agy-unlock unpatch`) و سپس فایل‌ها را پاک کنید:

- **لینوکس / مک‌اواس:** `rm -rf ~/.local/bin/agy-unlock ~/.config/agy-unlock ~/Library/Application\ Support/AgyUnlock /Applications/AgyUnlock.app`
- **ویندوز (PowerShell):** `Remove-Item -Recurse -Force "$env:LOCALAPPDATA\AgyUnlock"` *(و در صورت دانلود دستی، `AgyUnlock.exe` را پاک کنید)*

## محدودیت‌ها

- فقط فیلد `ineligible` پچ می‌شود.
- پروکسی فقط از طریق متغیرهای `AG_LS_PROXY`، `HTTPS_PROXY` و `HTTP_PROXY` به پردازش فرزند منتقل می‌شود و تنظیمات سیستم یا فایل `hosts` تغییر نمی‌کند.
- مسئولیت استفاده از این ابزار بر عهده کاربر است.

</div>

<p align="center">
  <img src="assets/app.png" width="112" height="112" alt="Antigravity Unlocker App" />
</p>

<h1 align="center">Antigravity Unlocker App</h1>

<p align="center">
  <a href="README.md">Русский</a> |
  <a href="README.en.md">English</a> |
  <b>فارسی</b> |
  <a href="README.zh-Hans.md">简体中文</a> |
  <a href="README.zh-Hant.md">繁體中文</a>
</p>

<div dir="rtl">

ابزار بومی (Native) و سبک برای Antigravity و Agy CLI نوشته‌شده با **Go + Wails v2** (بدون Python و PyInstaller). به‌صورت **یک باینری مستقل** با رابط گرافیکی سریع، پشتیبانی از ۵ زبان (`ru`, `en`, `fa`, `zh-Hans`, `zh-Hant`)، تم تیره/روشن و نسخه استاتیک CLI/TUI لینوکس (`CGO_ENABLED=0`) ارائه می‌شود.

کارهای این ابزار:

1. در فایل‌های باینری `language_server` و `agy` فیلد protobuf به نام `ineligible` را به `inexigible` تغییر می‌دهد (طول بایت دقیقاً یکسان است، بنابراین فایل خراب نمی‌شود و کاملاً برگشت‌پذیر است).
2. کلاینت را با پروکسی محلی، پروکسی سیستم یا به‌صورت مستقیم روی VPN/TUN اجرا می‌کند (به‌طور پیش‌فرض اگر پورت پروکسی محلی Xray روی `http://127.0.0.1:8000` باز باشد، از آن استفاده می‌کند).
3. به‌صورت اختیاری یک **پروکسی PAC انتخابی برای Google AI Studio / Gemini API** اجرا می‌کند (`pac on|off|status` یا کلید داخل رابط گرافیکی) تا فقط دامنه‌های انتخاب‌شده از پروکسی عبور کنند.

هیچ سرور خارجی، لایسنس، گروه یا گواهی‌نامه‌ای وجود ندارد.

---

## نسخه‌های آماده (پیشنهادی)

فقط **یک فایل** را از بخش [Releases](https://github.com/gryuser/antigravity-unlock-app/releases) دانلود و اجرا کنید — بدون نیاز به نصب:

- **ویندوز (x64):** `AgyUnlock-v*-win64.exe` — دانلود و اجرای مستقیم (تنظیمات در `%LOCALAPPDATA%\AgyUnlock\agy_unlock_settings.json` ذخیره می‌شود).
- **مک‌اواس (Apple Silicon / Intel):** `AgyUnlock-v*-macos-arm64.dmg` یا `AgyUnlock-v*-macos-x64.dmg` — باز کنید و `AgyUnlock.app` را به پوشه `Applications` بکشید.
  > در اولین اجرا ممکن است Gatekeeper هشدار دهد: `System Settings → Privacy & Security → Open Anyway` یا در ترمینال اجرا کنید: `xattr -dr com.apple.quarantine /Applications/AgyUnlock.app`.
- **لینوکس (x64):** `AgyUnlock-v*-linux-x64` (باینری استاتیک بدون وابستگی به glibc) — اجرا با `chmod +x AgyUnlock-v*-linux-x64 && ./AgyUnlock-v*-linux-x64`.

تمام نسخه‌ها به‌صورت خودکار در GitHub Actions ساخته می‌شوند و همراه با هش SHA-256 و لینک VirusTotal منتشر می‌گردند.

---

## نصب از طریق ترمینال / SSH

برای سرورهای SSH یا اجرای سریع در ترمینال. دستور به‌صورت خودکار آخرین نسخه را دانلود می‌کند:

**لینوکس x64 (bash / sh):**

</div>

```bash
curl -fsSL https://raw.githubusercontent.com/gryuser/antigravity-unlock-app/main/install.sh | sh
```

<div dir="rtl">

باز کردن رابط تعاملی ترمینال (TUI):

</div>

```bash
agy-unlock
```

<div dir="rtl">

*(اگر `~/.local/bin` در `PATH` نیست، از `~/.local/bin/agy-unlock` استفاده کنید)*

نصب و پچ فوری در یک دستور:

</div>

```bash
curl -fsSL https://raw.githubusercontent.com/gryuser/antigravity-unlock-app/main/install.sh | sh -s -- patch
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

**پروکسی PAC انتخابی برای Google AI Studio API (اختیاری):**

</div>

```bash
agy-unlock pac on            # فعال‌سازی سرور محلی PAC (پورت پیش‌فرض 20899)
agy-unlock pac status        # نمایش وضعیت، دامنه‌ها و پروکسی
agy-unlock pac off           # غیرفعال‌سازی و بازگردانی تنظیمات سیستم
```

<div dir="rtl">

**ویندوز (PowerShell):**

</div>

```powershell
irm https://raw.githubusercontent.com/gryuser/antigravity-unlock-app/main/install.ps1 | iex
```

<div dir="rtl">

---

## اجرا و ساخت از سورس

### پیش‌نیازها

- Go 1.26+ (و [Wails CLI v2](https://wails.io/) برای ساخت نسخه دسکتاپ GUI).
- بسته بودن Antigravity / Agy هنگام پچ کردن (در غیر این صورت فایل در حال استفاده است).

### اجرای رابط گرافیکی و خط فرمان

</div>

```bash
wails dev -tags desktop            # حالت توسعه GUI بومی (Windows / macOS)
go run . status                    # نمایش باینری‌های پیدا شده و وضعیت پچ
go run . patch                     # پچ کردن همه فایل‌های پیدا شده
go run . unpatch                   # بازگردانی پچ (inexigible -> ineligible)
go run . run desktop               # پچ خودکار + اجرای Antigravity با پروکسی
go run . run cli -- --help         # پچ خودکار + اجرای Agy CLI با پروکسی
go run . pac status                # وضعیت پروکسی PAC محلی
```

<div dir="rtl">

تغییر تنظیمات پروکسی از خط فرمان:

</div>

```bash
go run . --port 8000 run desktop
go run . --proxy http://127.0.0.1:8000 run desktop
go run . --proxy-mode off run desktop
go run . --no-proxy run desktop
```

<div dir="rtl">

### ساخت محلی

</div>

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.4

# ویندوز x64 (خروجی: build/bin/AgyUnlock.exe)
wails build -tags desktop -ldflags "-s -w" -o AgyUnlock.exe

# مک‌اواس (arm64 / amd64، خروجی: build/bin/AgyUnlock.app)
wails build -tags desktop -platform darwin/arm64 -ldflags "-s -w" -o AgyUnlock
codesign --force --deep --sign - build/bin/AgyUnlock.app

# لینوکس x64 (باینری استاتیک CLI/TUI)
CGO_ENABLED=0 go build -ldflags "-s -w" -o dist/AgyUnlock .
```

<div dir="rtl">

### بررسی و تست‌ها

</div>

```bash
go vet ./...
go test -v -count=1 ./...
```

<div dir="rtl">

---

## حالت‌های پروکسی

تنظیمات در فایل `agy_unlock_settings.json` (و تنظیمات PAC در `agy_unlock_aistudio.json`) ذخیره می‌شوند:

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
- **لینوکس:** باینری استاتیک `AgyUnlock-*-linux-x64` (`CGO_ENABLED=0`) بدون نیاز به Python یا glibc روی هر سرور x64 اجرا می‌شود.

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

در صورت تمایل ابتدا پچ خودکار و PAC را غیرفعال کرده و پچ را برگردانید (`agy-unlock autopatch off && agy-unlock pac off && agy-unlock unpatch`) و سپس فایل‌ها را پاک کنید:

- **لینوکس / مک‌اواس:** `rm -rf ~/.local/bin/agy-unlock ~/.config/agy-unlock ~/Library/Application\ Support/AgyUnlock /Applications/AgyUnlock.app`
- **ویندوز (PowerShell):** `Remove-Item -Recurse -Force "$env:LOCALAPPDATA\AgyUnlock"` *(و در صورت دانلود دستی، `AgyUnlock.exe` را پاک کنید)*

## محدودیت‌ها

- فقط فیلد `ineligible` پچ می‌شود.
- پروکسی فقط از طریق متغیرهای `AG_LS_PROXY`، `HTTPS_PROXY` و `HTTP_PROXY` به پردازش فرزند منتقل می‌شود (تنظیمات PAC سیستم تنها زمانی تغییر می‌کند که کاربر قابلیت اختیاری Google AI Studio PAC را فعال کند).
- مسئولیت استفاده از این ابزار بر عهده کاربر است.

</div>

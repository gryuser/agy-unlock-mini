/* Agy Unlock v2.0.0 — Pure Vanilla ES2020 Frontend (Zero deps / Zero CDN) */
"use strict";

const SUPPORTED_LANGS = ["ru", "en", "fa", "zh-Hans", "zh-Hant"];

const LANG_LABELS = {
  ru: "Русский",
  en: "English",
  fa: "فارسی",
  "zh-Hans": "简体中文",
  "zh-Hant": "繁體中文",
};

const I18N = {
  ru: {
    subtitle: "Локальный патч (ineligible → inexigible) и запуск с прокси",
    targets_title: "ОБНАРУЖЕННЫЕ ЦЕЛИ",
    proxy_title: "ПРОКСИ (XRAY / HTTP MIXED)",
    host: "Хост:",
    port: "Порт:",
    mode_auto: "Авто (порт / система / VPN)",
    mode_on: "Всегда использовать",
    mode_off: "Без прокси",
    log_title: "ЖУРНАЛ",
    clear: "Очистить",
    copy: "Копировать",
    copied: "Скопировано",
    btn_launch: "Запустить Antigravity",
    btn_patch: "Пропатчить",
    btn_unpatch: "Откатить",
    btn_refresh: "Обновить",
    btn_check: "Проверить порт",
    btn_save: "Сохранить",
    btn_update_app: "Обновить Antigravity Unlocker App",
    theme_to_light: "Светлая",
    theme_to_dark: "Тёмная",
    settings_footer: "Настройки: {path}",
    no_targets: "Цели не найдены. Проверь установку Antigravity / Agy CLI.",
    st_patched: "ПРОПАТЧЕН",
    st_unpatched: "НЕ ПРОПАТЧЕН",
    st_mixed: "СМЕШАННОЕ",
    st_unknown: "НЕ НАЙДЕНО ПОЛЕ",
    st_not_binary: "НЕ БИНАРНИК",
    st_missing: "НЕ НАЙДЕН",
    st_error: "ОШИБКА",
    st_ready: "ГОТОВ",
    st_need_patch: "НУЖЕН ПАТЧ",
    st_found: "НАЙДЕН",
    st_unknown_short: "НЕИЗВЕСТНО",
    st_agy_missing: "AGY НЕ НАЙДЕН",
    now: "Сейчас: {text}",
    direct: "напрямую ({why})",
    err_settings: "Ошибка настроек: {err}",
    err_generic: "Ошибка: {err}",
    err_host_empty: "Хост прокси не может быть пустым",
    err_port_range: "Порт должен быть числом 1..65535",
    port_checking: "Проверка пинга: {url}...",
    port_open: "Порт открыт: {url} ({ms} мс)",
    port_no_vpn: "Порт открыт, но нет ответа через прокси: {url}",
    port_closed: "Порт закрыт: {host}:{port}",
    log_port_open: "Проверка порта: {url} — пинг {ms} мс",
    log_port_no_vpn: "Проверка порта: {url} — порт открыт, но прокси не отвечает ({err})",
    log_port_closed: "Проверка порта: {host}:{port} — закрыт",
    log_saved: "Настройки сохранены: {path}",
    log_not_saved: "Настройки не сохранены: {err}",
    log_refreshed: "Обновлено: найдено целей — {n}",
    log_patch_hdr: "--- патч ---",
    log_unpatch_hdr: "--- откат ---",
    log_launch_hdr: "--- запуск Antigravity ---",
    log_no_targets: "Цели не найдены.",
    log_ag_missing: "Antigravity не найден",
    log_ls_missing: "language_server не найден",
    log_launched: "Запущено: {exe}",
    log_proxy: "Прокси: {proxy}",
    log_proxy_direct: "не используется, напрямую",
    log_launch_err: "Ошибка запуска: {err}",
    log_err: "{label}: ОШИБКА: {err}",
    proxy_why_off: "режим настроек: без прокси",
    proxy_why_on_open: "режим настроек: всегда использовать (порт открыт)",
    proxy_why_on_closed: "режим настроек: всегда использовать (внимание: порт закрыт)",
    proxy_why_auto_local: "режим auto: локальный прокси {host}:{port} открыт",
    proxy_why_auto_env: "режим auto: прокси из переменных окружения",
    proxy_why_auto_sys: "режим auto: системный прокси ОС",
    proxy_why_auto_direct: "режим auto: прокси не найден — напрямую (VPN/TUN или ошибка региона)",
    patch_busy: "Файл занят: {path}. Закрой Antigravity / agy и повтори.",
    patch_missing: "файл не найден",
    patch_not_binary: "не бинарник (скрипт/обёртка?) — пропускаю",
    patch_mixed: "смешанное состояние: есть и ineligible, и inexigible — не трогаю",
    patch_unknown: "не найдено поле ineligible — другая версия? не трогаю",
    patch_read_err: "ошибка чтения: {err}",
    patch_write_err: "ошибка записи: {err}",
    patch_already: "уже пропатчен",
    patch_clean: "уже чистый",
    patch_nothing: "нечего заменять",
    patch_done: "пропатчен (замен: {n})",
    patch_undone: "откачен (замен: {n})",
    codesign_missing: "codesign не найден — бинарник может не запуститься (нужны Xcode CLI Tools)",
    codesign_err: "ошибка codesign: {err}",
    codesign_ok: "подпись обновлена (ad-hoc)",
    codesign_fail: "codesign не смог переподписать{detail}",
    upd_checking: "Проверка обновлений на GitHub Releases...",
    upd_check_fail: "Ошибка проверки обновлений: {err}",
    upd_latest: "Уже установлена последняя версия (v{ver})",
    upd_downloading: "Скачивание {tag} ({kind})...",
    upd_done: "Обновлено до {tag} ({path})",
    upd_restarting: "Обновление до {tag} — перезапуск...",
    upd_no_asset: "Сборка для {plat} не найдена в релизе {tag}",
    upd_unsupported: "Самообновление не поддерживается на {plat}",
    upd_fail: "Ошибка обновления: {err}",
    upd_in_progress: "Обновление уже выполняется...",
    ap_btn_on: "Автопатч: ВКЛ ({desc})",
    ap_btn_off: "Автопатч: ВЫКЛ",
    ap_log_on: "Автопатч включён ({desc})",
    ap_log_off: "Автопатч выключен ({desc})",
    ap_log_err: "Ошибка автопатча: {desc}",
    ap_already_off: "уже выключен",
    ap_removed: "удалено: {items}",
    ap_no_targets: "цели не найдены",
    ap_unsupported: "не поддерживается на этой ОС",
    ai_btn_off: "AI Studio API: ВЫКЛ",
    ai_btn_on: "AI Studio API: ВКЛ ({n})",
    ai_dlg_title: "Google AI Studio API",
    ai_dlg_desc: "Выборочный системный прокси (PAC) для Dictator и других приложений. Остальной трафик идёт напрямую.",
    ai_domains_hdr: "ДОМЕНЫ",
    ai_preset_gemini: "Google AI Studio / Gemini API (generativelanguage.googleapis.com)",
    ai_preset_web: "Google AI Studio Web (aistudio.google.com)",
    ai_preset_other: "Другие AI API (openrouter.ai, api.groq.com, ollama.com)",
    ai_custom_lbl: "Свои домены (по одному в строке):",
    ai_status_hdr: "СТАТУС",
    ai_target_proxy: "Прокси: {directive}",
    ai_st_on: "ВКЛ — {url}",
    ai_st_off: "ВЫКЛ (системные настройки не затронуты)",
    ai_st_starting: "Применение...",
    ai_st_chained: "Цепочка с прежним PAC: {url}",
    ai_enable: "Включить",
    ai_disable: "Выключить",
    ai_save_domains: "Сохранить",
    ai_test: "Проверить",
    ai_close: "Закрыть",
    ai_log_on: "AI Studio API включён ({url})",
    ai_log_off: "AI Studio API выключен ({desc})",
    ai_log_saved: "Список доменов AI Studio API сохранён ({n})",
    ai_log_err: "Ошибка AI Studio API: {err}",
    ai_no_domains: "Выбери или добавь хотя бы один домен",
    ai_test_ok: "OK: {n} домен(ов) в PAC, порт {host}:{port} открыт",
    ai_test_proxy_closed: "PAC отдаёт правила, но прокси {host}:{port} сейчас закрыт",
    ai_test_fail: "Ошибка проверки PAC: {err}",
  },
  en: {
    subtitle: "Local patch (ineligible → inexigible) and proxy launcher",
    targets_title: "DISCOVERED TARGETS",
    proxy_title: "PROXY (XRAY / HTTP MIXED)",
    host: "Host:",
    port: "Port:",
    mode_auto: "Auto (port / system / VPN)",
    mode_on: "Always use",
    mode_off: "No proxy",
    log_title: "LOG",
    clear: "Clear",
    copy: "Copy",
    copied: "Copied",
    btn_launch: "Launch Antigravity",
    btn_patch: "Patch",
    btn_unpatch: "Unpatch",
    btn_refresh: "Refresh",
    btn_check: "Check port",
    btn_save: "Save",
    btn_update_app: "Update Antigravity Unlocker App",
    theme_to_light: "Light",
    theme_to_dark: "Dark",
    settings_footer: "Settings: {path}",
    no_targets: "No targets found. Check Antigravity / Agy CLI installation.",
    st_patched: "PATCHED",
    st_unpatched: "UNPATCHED",
    st_mixed: "MIXED",
    st_unknown: "FIELD NOT FOUND",
    st_not_binary: "NOT BINARY",
    st_missing: "MISSING",
    st_error: "ERROR",
    st_ready: "READY",
    st_need_patch: "NEEDS PATCH",
    st_found: "FOUND",
    st_unknown_short: "UNKNOWN",
    st_agy_missing: "AGY MISSING",
    now: "Active: {text}",
    direct: "direct ({why})",
    err_settings: "Settings error: {err}",
    err_generic: "Error: {err}",
    err_host_empty: "Proxy host cannot be empty",
    err_port_range: "Port must be 1..65535",
    port_checking: "Checking ping: {url}...",
    port_open: "Port open: {url} ({ms} ms)",
    port_no_vpn: "Port open, but no upstream response: {url}",
    port_closed: "Port closed: {host}:{port}",
    log_port_open: "Port check: {url} — ping {ms} ms",
    log_port_no_vpn: "Port check: {url} — port open, proxy did not respond ({err})",
    log_port_closed: "Port check: {host}:{port} — closed",
    log_saved: "Settings saved: {path}",
    log_not_saved: "Settings not saved: {err}",
    log_refreshed: "Refreshed: targets found — {n}",
    log_patch_hdr: "--- patch ---",
    log_unpatch_hdr: "--- unpatch ---",
    log_launch_hdr: "--- launch Antigravity ---",
    log_no_targets: "No targets found.",
    log_ag_missing: "Antigravity not found",
    log_ls_missing: "language_server not found",
    log_launched: "Launched: {exe}",
    log_proxy: "Proxy: {proxy}",
    log_proxy_direct: "direct (no proxy)",
    log_launch_err: "Launch error: {err}",
    log_err: "{label}: ERROR: {err}",
    proxy_why_off: "settings: no proxy",
    proxy_why_on_open: "settings: always use (port open)",
    proxy_why_on_closed: "settings: always use (warning: port closed)",
    proxy_why_auto_local: "auto: local proxy {host}:{port} is open",
    proxy_why_auto_env: "auto: proxy from environment variables",
    proxy_why_auto_sys: "auto: OS system proxy",
    proxy_why_auto_direct: "auto: no proxy found — direct (VPN/TUN or region error)",
    patch_busy: "File is in use: {path}. Close Antigravity / agy and retry.",
    patch_missing: "file not found",
    patch_not_binary: "not a binary (script/wrapper?) — skipping",
    patch_mixed: "mixed state: both ineligible and inexigible found — skipping",
    patch_unknown: "field ineligible not found — different version? skipping",
    patch_read_err: "read error: {err}",
    patch_write_err: "write error: {err}",
    patch_already: "already patched",
    patch_clean: "already clean",
    patch_nothing: "nothing to replace",
    patch_done: "patched (replacements: {n})",
    patch_undone: "reverted (replacements: {n})",
    codesign_missing: "codesign not found — binary may fail to launch (install Xcode CLI Tools)",
    codesign_err: "codesign error: {err}",
    codesign_ok: "re-signed (ad-hoc)",
    codesign_fail: "codesign failed{detail}",
    upd_checking: "Checking GitHub Releases...",
    upd_check_fail: "Update check failed: {err}",
    upd_latest: "Already up to date (v{ver})",
    upd_downloading: "Downloading {tag} ({kind})...",
    upd_done: "Updated to {tag} ({path})",
    upd_restarting: "Updating to {tag} — restarting...",
    upd_no_asset: "{plat} build not found in release {tag}",
    upd_unsupported: "Self-update not supported on {plat}",
    upd_fail: "Update failed: {err}",
    upd_in_progress: "Update is already in progress...",
    ap_btn_on: "Auto-patch: ON ({desc})",
    ap_btn_off: "Auto-patch: OFF",
    ap_log_on: "Auto-patch enabled ({desc})",
    ap_log_off: "Auto-patch disabled ({desc})",
    ap_log_err: "Auto-patch error: {desc}",
    ap_already_off: "already disabled",
    ap_removed: "removed: {items}",
    ap_no_targets: "no targets found",
    ap_unsupported: "unsupported platform",
    ai_btn_off: "AI Studio API: OFF",
    ai_btn_on: "AI Studio API: ON ({n})",
    ai_dlg_title: "Google AI Studio API",
    ai_dlg_desc: "Selective system proxy (PAC) for Dictator and other apps. All other traffic goes direct.",
    ai_domains_hdr: "DOMAINS",
    ai_preset_gemini: "Google AI Studio / Gemini API (generativelanguage.googleapis.com)",
    ai_preset_web: "Google AI Studio Web (aistudio.google.com)",
    ai_preset_other: "Other AI APIs (openrouter.ai, api.groq.com, ollama.com)",
    ai_custom_lbl: "Custom domains (one per line):",
    ai_status_hdr: "STATUS",
    ai_target_proxy: "Proxy: {directive}",
    ai_st_on: "ON — {url}",
    ai_st_off: "OFF (system settings untouched)",
    ai_st_starting: "Applying...",
    ai_st_chained: "Chained with previous PAC: {url}",
    ai_enable: "Enable",
    ai_disable: "Disable",
    ai_save_domains: "Save",
    ai_test: "Verify",
    ai_close: "Close",
    ai_log_on: "AI Studio API enabled ({url})",
    ai_log_off: "AI Studio API disabled ({desc})",
    ai_log_saved: "AI Studio API domains saved ({n})",
    ai_log_err: "AI Studio API error: {err}",
    ai_no_domains: "Select or add at least one domain",
    ai_test_ok: "OK: {n} domain(s) in PAC, port {host}:{port} is open",
    ai_test_proxy_closed: "PAC is active, but proxy {host}:{port} is currently closed",
    ai_test_fail: "PAC check failed: {err}",
  },
  fa: {
    subtitle: "پچ محلی (ineligible → inexigible) و اجرا با پروکسی",
    targets_title: "اهداف شناسایی‌شده",
    proxy_title: "پروکسی (XRAY / HTTP MIXED)",
    host: "میزبان:",
    port: "پورت:",
    mode_auto: "خودکار (پورت / سیستم / VPN)",
    mode_on: "همیشه استفاده شود",
    mode_off: "بدون پروکسی",
    log_title: "گزارش",
    clear: "پاک کردن",
    copy: "کپی",
    copied: "کپی شد",
    btn_launch: "اجرای Antigravity",
    btn_patch: "پچ کردن",
    btn_unpatch: "بازگردانی",
    btn_refresh: "بروزرسانی",
    btn_check: "بررسی پورت",
    btn_save: "ذخیره",
    btn_update_app: "بروزرسانی Antigravity Unlocker App",
    theme_to_light: "روشن",
    theme_to_dark: "تیره",
    settings_footer: "تنظیمات: {path}",
    no_targets: "هدفی پیدا نشد. نصب Antigravity / Agy CLI را بررسی کنید.",
    st_patched: "پچ شده",
    st_unpatched: "پچ نشده",
    st_mixed: "ترکیبی",
    st_unknown: "فیلد یافت نشد",
    st_not_binary: "باینری نیست",
    st_missing: "یافت نشد",
    st_error: "خطا",
    st_ready: "آماده",
    st_need_patch: "نیاز به پچ",
    st_found: "یافت شد",
    st_unknown_short: "نامشخص",
    st_agy_missing: "AGY یافت نشد",
    now: "اکنون: {text}",
    direct: "مستقیم ({why})",
    err_settings: "خطای تنظیمات: {err}",
    err_generic: "خطا: {err}",
    err_host_empty: "میزبان پروکسی نمی‌تواند خالی باشد",
    err_port_range: "پورت باید عددی بین 1 تا 65535 باشد",
    port_checking: "در حال بررسی پینگ: {url}...",
    port_open: "پورت باز است: {url} ({ms} ms)",
    port_no_vpn: "پورت باز است، اما پروکسی پاسخ نمی‌دهد: {url}",
    port_closed: "پورت بسته است: {host}:{port}",
    log_port_open: "بررسی پورت: {url} — پینگ {ms} ms",
    log_port_no_vpn: "بررسی پورت: {url} — پورت باز است اما پروکسی پاسخ نداد ({err})",
    log_port_closed: "بررسی پورت: {host}:{port} — بسته",
    log_saved: "تنظیمات ذخیره شد: {path}",
    log_not_saved: "تنظیمات ذخیره نشد: {err}",
    log_refreshed: "بروزرسانی شد: تعداد اهداف — {n}",
    log_patch_hdr: "--- پچ ---",
    log_unpatch_hdr: "--- بازگردانی ---",
    log_launch_hdr: "--- اجرای Antigravity ---",
    log_no_targets: "هدفی پیدا نشد.",
    log_ag_missing: "Antigravity پیدا نشد",
    log_ls_missing: "language_server پیدا نشد",
    log_launched: "اجرا شد: {exe}",
    log_proxy: "پروکسی: {proxy}",
    log_proxy_direct: "مستقیم (بدون پروکسی)",
    log_launch_err: "خطای اجرا: {err}",
    log_err: "{label}: خطا: {err}",
    proxy_why_off: "تنظیمات: بدون پروکسی",
    proxy_why_on_open: "تنظیمات: همیشه استفاده شود (پورت باز است)",
    proxy_why_on_closed: "تنظیمات: همیشه استفاده شود (هشدار: پورت بسته است)",
    proxy_why_auto_local: "حالت خودکار: پروکسی محلی {host}:{port} باز است",
    proxy_why_auto_env: "حالت خودکار: پروکسی از متغیرهای محیطی",
    proxy_why_auto_sys: "حالت خودکار: پروکسی سیستم‌عامل",
    proxy_why_auto_direct: "حالت خودکار: پروکسی پیدا نشد — مستقیم (VPN/TUN یا خطای منطقه)",
    patch_busy: "فایل در حال استفاده است: {path}. برنامه Antigravity / agy را ببندید و دوباره تلاش کنید.",
    patch_missing: "فایل پیدا نشد",
    patch_not_binary: "فایل باینری نیست — رد شد",
    patch_mixed: "وضعیت ترکیبی (ineligible و inexigible) — تغییر داده نشد",
    patch_unknown: "فیلد ineligible پیدا نشد — رد شد",
    patch_read_err: "خطای خواندن: {err}",
    patch_write_err: "خطای نوشتن: {err}",
    patch_already: "قبلاً پچ شده است",
    patch_clean: "قبلاً اصلی (بدون پچ) است",
    patch_nothing: "موردی برای جایگزینی نیست",
    patch_done: "پچ شد (تعداد جایگزینی: {n})",
    patch_undone: "بازگردانی شد (تعداد جایگزینی: {n})",
    codesign_missing: "ابزار codesign پیدا نشد (Xcode CLI Tools لازم است)",
    codesign_err: "خطای codesign: {err}",
    codesign_ok: "امضای مجدد انجام شد (ad-hoc)",
    codesign_fail: "امضای مجدد ناموفق بود{detail}",
    upd_checking: "در حال بررسی GitHub Releases...",
    upd_check_fail: "خطا در بررسی بروزرسانی: {err}",
    upd_latest: "نسخه شما به‌روز است (v{ver})",
    upd_downloading: "در حال دانلود {tag} ({kind})...",
    upd_done: "به نسخه {tag} بروزرسانی شد ({path})",
    upd_restarting: "بروزرسانی به {tag} — راه‌اندازی مجدد...",
    upd_no_asset: "فایل {plat} در نسخه {tag} پیدا نشد",
    upd_unsupported: "بروزرسانی خودکار در {plat} پشتیبانی نمی‌شود",
    upd_fail: "خطای بروزرسانی: {err}",
    upd_in_progress: "بروزرسانی در حال انجام است...",
    ap_btn_on: "پچ خودکار: روشن ({desc})",
    ap_btn_off: "پچ خودکار: خاموش",
    ap_log_on: "پچ خودکار فعال شد ({desc})",
    ap_log_off: "پچ خودکار غیرفعال شد ({desc})",
    ap_log_err: "خطای پچ خودکار: {desc}",
    ap_already_off: "قبلاً غیرفعال است",
    ap_removed: "حذف شد: {items}",
    ap_no_targets: "هدفی پیدا نشد",
    ap_unsupported: "پشتیبانی نمی‌شود",
    ai_btn_off: "AI Studio API: خاموش",
    ai_btn_on: "AI Studio API: روشن ({n})",
    ai_dlg_title: "Google AI Studio API",
    ai_dlg_desc: "پروکسی انتخابی سیستم (PAC) برای Dictator و سایر برنامه‌ها. بقیه ترافیک مستقیم است.",
    ai_domains_hdr: "دامنه‌ها",
    ai_preset_gemini: "Google AI Studio / Gemini API (generativelanguage.googleapis.com)",
    ai_preset_web: "Google AI Studio Web (aistudio.google.com)",
    ai_preset_other: "سایر APIهای هوش مصنوعی (openrouter.ai, api.groq.com, ollama.com)",
    ai_custom_lbl: "دامنه‌های دلخواه (هر خط یک دامنه):",
    ai_status_hdr: "وضعیت",
    ai_target_proxy: "پروکسی: {directive}",
    ai_st_on: "روشن — {url}",
    ai_st_off: "خاموش (تنظیمات سیستم تغییر نکرده است)",
    ai_st_starting: "در حال اعمال...",
    ai_st_chained: "زنجیره‌شده با PAC قبلی: {url}",
    ai_enable: "فعال‌سازی",
    ai_disable: "غیرفعال‌سازی",
    ai_save_domains: "ذخیره",
    ai_test: "بررسی",
    ai_close: "بستن",
    ai_log_on: "AI Studio API فعال شد ({url})",
    ai_log_off: "AI Studio API غیرفعال شد ({desc})",
    ai_log_saved: "فهرست دامنه‌های AI Studio API ذخیره شد ({n})",
    ai_log_err: "خطای AI Studio API: {err}",
    ai_no_domains: "حداقل یک دامنه انتخاب یا اضافه کنید",
    ai_test_ok: "تأیید: {n} دامنه در PAC، پورت {host}:{port} باز است",
    ai_test_proxy_closed: "PAC فعال است اما پروکسی {host}:{port} فعلاً بسته است",
    ai_test_fail: "خطا در بررسی PAC: {err}",
  },
  "zh-Hans": {
    subtitle: "本地补丁 (ineligible → inexigible) 与代理启动器",
    targets_title: "已发现的目标",
    proxy_title: "代理设置 (XRAY / HTTP MIXED)",
    host: "主机:",
    port: "端口:",
    mode_auto: "自动 (端口 / 系统 / VPN)",
    mode_on: "始终使用",
    mode_off: "不使用代理",
    log_title: "日志",
    clear: "清空",
    copy: "复制",
    copied: "已复制",
    btn_launch: "启动 Antigravity",
    btn_patch: "应用补丁",
    btn_unpatch: "还原",
    btn_refresh: "刷新",
    btn_check: "检测端口",
    btn_save: "保存",
    btn_update_app: "更新 Antigravity Unlocker App",
    theme_to_light: "浅色",
    theme_to_dark: "深色",
    settings_footer: "配置文件: {path}",
    no_targets: "未找到目标，请检查 Antigravity / Agy CLI 安装。",
    st_patched: "已打补丁",
    st_unpatched: "未打补丁",
    st_mixed: "混合状态",
    st_unknown: "未找到字段",
    st_not_binary: "非二进制",
    st_missing: "缺失",
    st_error: "错误",
    st_ready: "就绪",
    st_need_patch: "需要补丁",
    st_found: "已找到",
    st_unknown_short: "未知",
    st_agy_missing: "未找到 AGY",
    now: "当前: {text}",
    direct: "直连 ({why})",
    err_settings: "设置错误: {err}",
    err_generic: "错误: {err}",
    err_host_empty: "代理主机不能为空",
    err_port_range: "端口必须是 1..65535 的数字",
    port_checking: "正在检测延迟: {url}...",
    port_open: "端口已开启: {url} ({ms} ms)",
    port_no_vpn: "端口已开启，但代理无响应: {url}",
    port_closed: "端口未开启: {host}:{port}",
    log_port_open: "端口检测: {url} — 延迟 {ms} ms",
    log_port_no_vpn: "端口检测: {url} — 端口已开启，但代理无响应 ({err})",
    log_port_closed: "端口检测: {host}:{port} — 未开启",
    log_saved: "设置已保存: {path}",
    log_not_saved: "设置未保存: {err}",
    log_refreshed: "已刷新: 发现目标数 — {n}",
    log_patch_hdr: "--- 应用补丁 ---",
    log_unpatch_hdr: "--- 还原 ---",
    log_launch_hdr: "--- 启动 Antigravity ---",
    log_no_targets: "未找到目标。",
    log_ag_missing: "未找到 Antigravity",
    log_ls_missing: "未找到 language_server",
    log_launched: "已启动: {exe}",
    log_proxy: "代理: {proxy}",
    log_proxy_direct: "直连（不使用代理）",
    log_launch_err: "启动错误: {err}",
    log_err: "{label}: 错误: {err}",
    proxy_why_off: "设置：不使用代理",
    proxy_why_on_open: "设置：始终使用（端口已开放）",
    proxy_why_on_closed: "设置：始终使用（警告：端口未开放）",
    proxy_why_auto_local: "自动模式：本地代理 {host}:{port} 已开放",
    proxy_why_auto_env: "自动模式：使用环境变量代理",
    proxy_why_auto_sys: "自动模式：使用系统代理",
    proxy_why_auto_direct: "自动模式：未找到代理 — 直连（VPN/TUN 或地区限制）",
    patch_busy: "文件被占用：{path}。请关闭 Antigravity / agy 后重试。",
    patch_missing: "文件未找到",
    patch_not_binary: "非二进制文件 — 已跳过",
    patch_mixed: "混合状态（同时存在 ineligible 和 inexigible）— 未修改",
    patch_unknown: "未找到 ineligible 字段 — 已跳过",
    patch_read_err: "读取错误：{err}",
    patch_write_err: "写入错误：{err}",
    patch_already: "已打补丁",
    patch_clean: "已是原始状态",
    patch_nothing: "无需替换",
    patch_done: "已打补丁（替换：{n}）",
    patch_undone: "已还原（替换：{n}）",
    codesign_missing: "未找到 codesign（需要安装 Xcode CLI Tools）",
    codesign_err: "codesign 错误：{err}",
    codesign_ok: "已重新签名 (ad-hoc)",
    codesign_fail: "codesign 签名失败{detail}",
    upd_checking: "正在检查 GitHub Releases...",
    upd_check_fail: "检查更新失败：{err}",
    upd_latest: "已是最新版本 (v{ver})",
    upd_downloading: "正在下载 {tag} ({kind})...",
    upd_done: "已更新至 {tag} ({path})",
    upd_restarting: "正在更新至 {tag} — 即将重启...",
    upd_no_asset: "版本 {tag} 中未找到 {plat} 构建",
    upd_unsupported: "{plat} 暂不支持自动更新",
    upd_fail: "更新失败：{err}",
    upd_in_progress: "正在更新中...",
    ap_btn_on: "自动补丁：开 ({desc})",
    ap_btn_off: "自动补丁：关",
    ap_log_on: "已开启自动补丁 ({desc})",
    ap_log_off: "已关闭自动补丁 ({desc})",
    ap_log_err: "自动补丁错误：{desc}",
    ap_already_off: "已处于关闭状态",
    ap_removed: "已移除：{items}",
    ap_no_targets: "未找到目标",
    ap_unsupported: "不支持当前系统",
    ai_btn_off: "AI Studio API：关",
    ai_btn_on: "AI Studio API：开 ({n})",
    ai_dlg_title: "Google AI Studio API",
    ai_dlg_desc: "为 Dictator 及其他应用提供选择性系统代理 (PAC)，其余流量直连。",
    ai_domains_hdr: "域名",
    ai_preset_gemini: "Google AI Studio / Gemini API (generativelanguage.googleapis.com)",
    ai_preset_web: "Google AI Studio 网页版 (aistudio.google.com)",
    ai_preset_other: "其他 AI API (openrouter.ai, api.groq.com, ollama.com)",
    ai_custom_lbl: "自定义域名（每行一个）：",
    ai_status_hdr: "状态",
    ai_target_proxy: "代理：{directive}",
    ai_st_on: "已开启 — {url}",
    ai_st_off: "已关闭（未修改系统设置）",
    ai_st_starting: "正在应用...",
    ai_st_chained: "已串联原有 PAC：{url}",
    ai_enable: "开启",
    ai_disable: "关闭",
    ai_save_domains: "保存",
    ai_test: "检测",
    ai_close: "关闭",
    ai_log_on: "AI Studio API 已开启 ({url})",
    ai_log_off: "AI Studio API 已关闭 ({desc})",
    ai_log_saved: "AI Studio API 域名已保存 ({n})",
    ai_log_err: "AI Studio API 错误：{err}",
    ai_no_domains: "请至少选择或添加一个域名",
    ai_test_ok: "正常：PAC 中共 {n} 个域名，端口 {host}:{port} 已开放",
    ai_test_proxy_closed: "PAC 已生效，但代理端口 {host}:{port} 当前未开启",
    ai_test_fail: "PAC 检测失败：{err}",
  },
  "zh-Hant": {
    subtitle: "本地修補程式 (ineligible → inexigible) 與代理啟動器",
    targets_title: "已偵測的目標",
    proxy_title: "代理設定 (XRAY / HTTP MIXED)",
    host: "主機:",
    port: "連接埠:",
    mode_auto: "自動 (連接埠 / 系統 / VPN)",
    mode_on: "一律使用",
    mode_off: "不使用代理",
    log_title: "日誌",
    clear: "清除",
    copy: "複製",
    copied: "已複製",
    btn_launch: "啟動 Antigravity",
    btn_patch: "套用修補",
    btn_unpatch: "還原",
    btn_refresh: "重新整理",
    btn_check: "檢查連接埠",
    btn_save: "儲存",
    btn_update_app: "更新 Antigravity Unlocker App",
    theme_to_light: "淺色",
    theme_to_dark: "深色",
    settings_footer: "設定檔: {path}",
    no_targets: "找不到目標，請檢查 Antigravity / Agy CLI 安裝。",
    st_patched: "已修補",
    st_unpatched: "未修補",
    st_mixed: "混合狀態",
    st_unknown: "找不到欄位",
    st_not_binary: "非二進位檔",
    st_missing: "遺失",
    st_error: "錯誤",
    st_ready: "就緒",
    st_need_patch: "需要修補",
    st_found: "已找到",
    st_unknown_short: "未知",
    st_agy_missing: "找不到 AGY",
    now: "目前: {text}",
    direct: "直連 ({why})",
    err_settings: "設定錯誤: {err}",
    err_generic: "錯誤: {err}",
    err_host_empty: "代理主機不能為空",
    err_port_range: "連接埠必須為 1..65535 的數字",
    port_checking: "正在偵測延遲: {url}...",
    port_open: "連接埠已開啟: {url} ({ms} ms)",
    port_no_vpn: "連接埠已開啟，但代理無回應: {url}",
    port_closed: "連接埠已關閉: {host}:{port}",
    log_port_open: "連接埠檢查: {url} — 延遲 {ms} ms",
    log_port_no_vpn: "連接埠檢查: {url} — 連接埠已開啟，但代理無回應 ({err})",
    log_port_closed: "連接埠檢查: {host}:{port} — 已關閉",
    log_saved: "設定已儲存: {path}",
    log_not_saved: "設定未儲存: {err}",
    log_refreshed: "已重新整理: 目標數 — {n}",
    log_patch_hdr: "--- 套用修補 ---",
    log_unpatch_hdr: "--- 還原 ---",
    log_launch_hdr: "--- 啟動 Antigravity ---",
    log_no_targets: "找不到目標。",
    log_ag_missing: "找不到 Antigravity",
    log_ls_missing: "找不到 language_server",
    log_launched: "已啟動: {exe}",
    log_proxy: "代理: {proxy}",
    log_proxy_direct: "直連（不使用代理）",
    log_launch_err: "啟動錯誤: {err}",
    log_err: "{label}: 錯誤: {err}",
    proxy_why_off: "設定：不使用代理",
    proxy_why_on_open: "設定：永遠使用（連接埠已開啟）",
    proxy_why_on_closed: "設定：永遠使用（警告：連接埠未開啟）",
    proxy_why_auto_local: "自動模式：本地代理 {host}:{port} 已開啟",
    proxy_why_auto_env: "自動模式：使用環境變數代理",
    proxy_why_auto_sys: "自動模式：使用系統代理",
    proxy_why_auto_direct: "自動模式：找不到代理 — 直連（VPN/TUN 或地區限制）",
    patch_busy: "檔案使用中：{path}。請關閉 Antigravity / agy 後重試。",
    patch_missing: "找不到檔案",
    patch_not_binary: "非二進位檔 — 已略過",
    patch_mixed: "混合狀態（同時存在 ineligible 與 inexigible）— 未修改",
    patch_unknown: "找不到 ineligible 欄位 — 已略過",
    patch_read_err: "讀取錯誤：{err}",
    patch_write_err: "寫入錯誤：{err}",
    patch_already: "已修補",
    patch_clean: "已是原始狀態",
    patch_nothing: "無需替換",
    patch_done: "已修補（替換：{n}）",
    patch_undone: "已還原（替換：{n}）",
    codesign_missing: "找不到 codesign（需安裝 Xcode CLI Tools）",
    codesign_err: "codesign 錯誤：{err}",
    codesign_ok: "已重新簽章 (ad-hoc)",
    codesign_fail: "codesign 簽章失敗{detail}",
    upd_checking: "正在檢查 GitHub Releases...",
    upd_check_fail: "檢查更新失敗：{err}",
    upd_latest: "已是最新版本 (v{ver})",
    upd_downloading: "正在下載 {tag} ({kind})...",
    upd_done: "已更新至 {tag} ({path})",
    upd_restarting: "正在更新至 {tag} — 即將重啟...",
    upd_no_asset: "版本 {tag} 中找不到 {plat} 建置檔",
    upd_unsupported: "{plat} 暫不支援自動更新",
    upd_fail: "更新失敗：{err}",
    upd_in_progress: "正在更新中...",
    ap_btn_on: "自動修補：開 ({desc})",
    ap_btn_off: "自動修補：關",
    ap_log_on: "已開啟自動修補 ({desc})",
    ap_log_off: "已關閉自動修補 ({desc})",
    ap_log_err: "自動修補錯誤：{desc}",
    ap_already_off: "已處於關閉狀態",
    ap_removed: "已移除：{items}",
    ap_no_targets: "找不到目標",
    ap_unsupported: "不支援目前系統",
    ai_btn_off: "AI Studio API：關",
    ai_btn_on: "AI Studio API：開 ({n})",
    ai_dlg_title: "Google AI Studio API",
    ai_dlg_desc: "為 Dictator 及其他應用程式提供選擇性系統代理 (PAC)，其餘流量直連。",
    ai_domains_hdr: "網域",
    ai_preset_gemini: "Google AI Studio / Gemini API (generativelanguage.googleapis.com)",
    ai_preset_web: "Google AI Studio 網頁版 (aistudio.google.com)",
    ai_preset_other: "其他 AI API (openrouter.ai, api.groq.com, ollama.com)",
    ai_custom_lbl: "自訂網域（每行一個）：",
    ai_status_hdr: "狀態",
    ai_target_proxy: "代理：{directive}",
    ai_st_on: "已開啟 — {url}",
    ai_st_off: "已關閉（未修改系統設定）",
    ai_st_starting: "正在套用...",
    ai_st_chained: "已串聯原有 PAC：{url}",
    ai_enable: "開啟",
    ai_disable: "關閉",
    ai_save_domains: "儲存",
    ai_test: "檢測",
    ai_close: "關閉",
    ai_log_on: "AI Studio API 已開啟 ({url})",
    ai_log_off: "AI Studio API 已關閉 ({desc})",
    ai_log_saved: "AI Studio API 網域已儲存 ({n})",
    ai_log_err: "AI Studio API 錯誤：{err}",
    ai_no_domains: "請至少選擇或新增一個網域",
    ai_test_ok: "正常：PAC 中共 {n} 個網域，連接埠 {host}:{port} 已開啟",
    ai_test_proxy_closed: "PAC 已生效，但代理連接埠 {host}:{port} 目前未開啟",
    ai_test_fail: "PAC 檢測失敗：{err}",
  },
};

/* ==========================================================================
   State & Helpers
   ========================================================================== */

const state = {
  lang: "ru",
  theme: "dark",
  snapshot: null,
  logHistory: [], // Array<{ key: string|null, raw: string|null, args: object }>
  availableUpdateTag: null,
  updateInProgress: false,
  actionBusy: false,
  aiBusy: false,
  aiView: null,
  aiStatusOverride: null, // { key, raw, args, cls }
  proxyStatusOverride: null, // { key, raw, args, cls }
  syncingInputs: false,
  autosaveTimer: null,
  copyTimer: null,
};

const $ = (id) => document.getElementById(id);

function getBackend() {
  return window.go && window.go.main && window.go.main.App
    ? window.go.main.App
    : null;
}

function tr(key, args) {
  const table = I18N[state.lang] || I18N.ru;
  let text = Object.prototype.hasOwnProperty.call(table, key)
    ? table[key]
    : Object.prototype.hasOwnProperty.call(I18N.ru, key)
      ? I18N.ru[key]
      : key;
  if (args && typeof args === "object") {
    text = text.replace(/\{(\w+)\}/g, (match, name) =>
      Object.prototype.hasOwnProperty.call(args, name) && args[name] != null
        ? String(args[name])
        : match
    );
  }
  return text;
}

function buildProxyDirective(host, port) {
  let h = (host || "127.0.0.1").trim();
  const p = Number.isInteger(port) && port >= 1 && port <= 65535 ? port : 8000;
  let scheme = "PROXY";
  if (h.includes("://")) {
    const [sc, rest] = h.split("://", 2);
    if (sc.toLowerCase().startsWith("socks")) scheme = "SOCKS5";
    h = rest.split("/", 1)[0];
  }
  let targetPort = p;
  if (h.startsWith("[")) {
    const end = h.indexOf("]");
    if (end > 0) {
      const rest = h.slice(end + 1);
      h = h.slice(1, end);
      if (rest.startsWith(":") && /^\d+$/.test(rest.slice(1))) {
        targetPort = parseInt(rest.slice(1), 10);
      }
    }
  } else if (h.includes(":")) {
    const idx = h.lastIndexOf(":");
    const maybePort = h.slice(idx + 1);
    if (/^\d+$/.test(maybePort)) {
      h = h.slice(0, idx);
      targetPort = parseInt(maybePort, 10);
    }
  }
  return `${scheme} ${h}:${targetPort}; DIRECT`;
}

function buildProxyUrl(host, port) {
  let h = (host || "127.0.0.1").trim().replace(/\/+$/, "");
  if (!h.includes("://")) h = "http://" + h;
  const tail = h.split("://", 2)[1];
  if (tail.includes(":") && !tail.startsWith("[")) return h;
  return `${h}:${port}`;
}

function readFormValidated() {
  const host = ($("input-host").value || "").trim();
  if (!host) {
    throw new Error(tr("err_host_empty"));
  }
  const portRaw = ($("input-port").value || "").trim();
  if (!/^\d+$/.test(portRaw)) {
    throw new Error(tr("err_port_range"));
  }
  const port = parseInt(portRaw, 10);
  if (port < 1 || port > 65535) {
    throw new Error(tr("err_port_range"));
  }
  const checked = document.querySelector('input[name="proxy-mode"]:checked');
  const mode = checked && ["auto", "on", "off"].includes(checked.value)
    ? checked.value
    : "auto";
  return { host, port, mode };
}

function readFormSafe() {
  const s = (state.snapshot && state.snapshot.settings) || {};
  const host = ($("input-host").value || "").trim() || s.proxy_host || "127.0.0.1";
  const portRaw = ($("input-port").value || "").trim();
  const parsed = /^\d+$/.test(portRaw) ? parseInt(portRaw, 10) : NaN;
  const port = parsed >= 1 && parsed <= 65535 ? parsed : (s.proxy_port || 8000);
  const checked = document.querySelector('input[name="proxy-mode"]:checked');
  const mode = checked && ["auto", "on", "off"].includes(checked.value)
    ? checked.value
    : (s.proxy_mode || "auto");
  return { host, port, mode };
}

/* ==========================================================================
   Mock Fallback (only used when window.go is undefined in static preview)
   ========================================================================== */

function createMockSnapshot() {
  return {
    appVersion: "2.0.0",
    platform: "windows",
    settingsPath: "C:\\Users\\Demo\\AppData\\Local\\AgyUnlock\\agy_unlock_settings.json",
    settings: {
      proxy_host: "127.0.0.1",
      proxy_port: 8000,
      proxy_mode: "auto",
      lang: state.lang,
      theme: state.theme,
    },
    targets: [
      {
        kind: "language_server",
        label: "language_server.exe",
        clientTag: "DESKTOP LS",
        state: "patched",
        path: "C:\\Users\\Demo\\AppData\\Local\\Programs\\Antigravity\\resources\\bin\\language_server.exe",
        compactPath: "C:\\Users\\...\\bin\\language_server.exe",
        from: 0,
        to: 3,
        error: "",
      },
      {
        kind: "agy",
        label: "agy.exe",
        clientTag: "AGY CLI",
        state: "unpatched",
        path: "C:\\Users\\Demo\\.gemini\\bin\\agy.exe",
        compactPath: "C:\\Users\\Demo\\.gemini\\bin\\agy.exe",
        from: 2,
        to: 0,
        error: "",
      },
    ],
    desktopApp: {
      found: true,
      path: "C:\\Users\\Demo\\AppData\\Local\\Programs\\Antigravity\\Antigravity.exe",
      compactPath: "C:\\Users\\...\\Antigravity\\Antigravity.exe",
      state: "ready",
    },
    vscodeExts: [
      { name: "google.antigravity-0.1.0", state: "need_patch" },
    ],
    proxyURL: "http://127.0.0.1:8000",
    proxyReasonCode: "proxy_why_auto_local",
    proxyReasonHost: "127.0.0.1",
    proxyReasonPort: 8000,
    autoPatch: { enabled: false, backend: "" },
    aiStudio: {
      enabled: false,
      running: false,
      pacUrl: "http://127.0.0.1:20899/agy-unlock.pac",
      pacPort: 20899,
      domains: ["generativelanguage.googleapis.com"],
      proxy: "PROXY 127.0.0.1:8000; DIRECT",
      upstreamPacUrl: "",
      systemActive: false,
    },
  };
}

let mockAIView = {
  config: {
    enabled: false,
    pac_port: 20899,
    preset_gemini: true,
    preset_aistudio_web: false,
    preset_other_ai: false,
    custom_domains: [],
    upstream_pac_url: "",
  },
  status: {
    enabled: false,
    running: false,
    pacUrl: "http://127.0.0.1:20899/agy-unlock.pac",
    pacPort: 20899,
    domains: ["generativelanguage.googleapis.com"],
    proxy: "PROXY 127.0.0.1:8000; DIRECT",
    upstreamPacUrl: "",
    systemActive: false,
  },
};

function computeMockDomains(g, w, o, customText) {
  const list = [];
  if (g) list.push("generativelanguage.googleapis.com");
  if (w) list.push("aistudio.google.com", "alkalimakersuite-pa.clients6.google.com");
  if (o) list.push("openrouter.ai", "api.groq.com", "ollama.com");
  for (const line of String(customText || "").split(/[\s,;]+/)) {
    const clean = line.trim().toLowerCase().replace(/^https?:\/\//, "").split("/")[0];
    if (clean && !list.includes(clean)) list.push(clean);
  }
  return list;
}

const mockBackend = {
  async GetBootstrap() { return createMockSnapshot(); },
  async Refresh() { return state.snapshot || createMockSnapshot(); },
  async SaveSettings(host, port, mode, lang, theme) {
    const snap = state.snapshot || createMockSnapshot();
    snap.settings = { proxy_host: host, proxy_port: port, proxy_mode: mode, lang, theme };
    if (mode === "off") {
      snap.proxyURL = "";
      snap.proxyReasonCode = "proxy_why_off";
    } else if (mode === "on") {
      snap.proxyURL = buildProxyUrl(host, port);
      snap.proxyReasonCode = "proxy_why_on_open";
    } else {
      snap.proxyURL = buildProxyUrl(host, port);
      snap.proxyReasonCode = "proxy_why_auto_local";
    }
    snap.proxyReasonHost = host;
    snap.proxyReasonPort = port;
    return snap;
  },
  async CheckPort(host, port) {
    return { portOpen: true, latencyMs: 42, hasLatency: true, error: "", url: buildProxyUrl(host, port) };
  },
  async PatchAll() {
    const snap = state.snapshot || createMockSnapshot();
    for (const t of snap.targets) {
      if (t.state === "unpatched") { t.state = "patched"; t.to = t.from; t.from = 0; }
    }
    snap.desktopApp.state = "ready";
    snap.vscodeExts.forEach((e) => { e.state = "ready"; });
    return { ok: true, entries: [{ key: "log_patch_hdr" }, { raw: "agy.exe: " + tr("patch_done", { n: 2 }) }], snapshot: snap };
  },
  async UnpatchAll() {
    const snap = state.snapshot || createMockSnapshot();
    for (const t of snap.targets) {
      if (t.state === "patched") { t.state = "unpatched"; t.from = t.to; t.to = 0; }
    }
    snap.desktopApp.state = "need_patch";
    snap.vscodeExts.forEach((e) => { e.state = "need_patch"; });
    return { ok: true, entries: [{ key: "log_unpatch_hdr" }, { raw: "language_server.exe: " + tr("patch_undone", { n: 3 }) }], snapshot: snap };
  },
  async ToggleAutoPatch() {
    const snap = state.snapshot || createMockSnapshot();
    snap.autoPatch.enabled = !snap.autoPatch.enabled;
    snap.autoPatch.backend = snap.autoPatch.enabled ? "schtasks" : "";
    const key = snap.autoPatch.enabled ? "ap_log_on" : "ap_log_off";
    return { ok: true, entries: [{ key, args: { desc: "schtasks" } }], snapshot: snap };
  },
  async LaunchAntigravity() {
    const snap = state.snapshot || createMockSnapshot();
    return {
      ok: true,
      entries: [
        { key: "log_launch_hdr" },
        { key: "log_launched", args: { exe: snap.desktopApp.path } },
      ],
      snapshot: snap,
    };
  },
  async CheckUpdate() {
    return { available: false, latestTag: "v2.0.0", currentVersion: "2.0.0", error: "" };
  },
  async RunSelfUpdate() {
    return { ok: true, entries: [{ key: "upd_latest", args: { ver: "2.0.0" } }], snapshot: state.snapshot || createMockSnapshot() };
  },
  async GetAIStudioView() { return JSON.parse(JSON.stringify(mockAIView)); },
  async SaveAIStudioDomains(g, w, o, customText) {
    const domains = computeMockDomains(g, w, o, customText);
    mockAIView.config.preset_gemini = !!g;
    mockAIView.config.preset_aistudio_web = !!w;
    mockAIView.config.preset_other_ai = !!o;
    mockAIView.config.custom_domains = String(customText || "").split(/\r?\n/).map((s) => s.trim()).filter(Boolean);
    mockAIView.status.domains = domains;
    if (state.snapshot) state.snapshot.aiStudio = Object.assign({}, mockAIView.status);
    return JSON.parse(JSON.stringify(mockAIView));
  },
  async ToggleAIStudio(g, w, o, customText) {
    const domains = computeMockDomains(g, w, o, customText);
    if (!mockAIView.status.enabled && domains.length === 0) {
      return { ok: false, message: "", error: tr("ai_no_domains"), view: JSON.parse(JSON.stringify(mockAIView)) };
    }
    const next = !mockAIView.status.enabled;
    mockAIView.config.enabled = next;
    mockAIView.status.enabled = next;
    mockAIView.status.running = next;
    mockAIView.status.systemActive = next;
    mockAIView.status.domains = domains;
    if (state.snapshot) state.snapshot.aiStudio = Object.assign({}, mockAIView.status);
    return {
      ok: true,
      message: next ? mockAIView.status.pacUrl : "preview",
      error: "",
      view: JSON.parse(JSON.stringify(mockAIView)),
    };
  },
  async VerifyAIStudio() {
    const { host, port } = readFormSafe();
    return {
      ok: mockAIView.status.enabled,
      code: mockAIView.status.enabled ? "ai_test_ok" : "ai_test_fail",
      count: mockAIView.status.domains.length,
      host,
      port,
      err: mockAIView.status.enabled ? "" : "HTTP unreachable",
    };
  },
};

function api() {
  return getBackend() || mockBackend;
}

/* ==========================================================================
   Rendering
   ========================================================================== */

function applyThemeAndDir() {
  const root = document.documentElement;
  root.setAttribute("data-theme", state.theme === "light" ? "light" : "dark");
  root.setAttribute("lang", state.lang);
  root.setAttribute("dir", state.lang === "fa" ? "rtl" : "ltr");
  const themeBtn = $("btn-theme");
  const label = state.theme === "dark" ? tr("theme_to_light") : tr("theme_to_dark");
  themeBtn.title = label;
  themeBtn.setAttribute("aria-label", label);
}

function renderStaticText() {
  const ver = (state.snapshot && state.snapshot.appVersion) || "2.0.0";
  $("app-version").textContent = "v" + ver;
  $("app-subtitle").textContent = tr("subtitle");
  $("targets-title").textContent = tr("targets_title");
  $("proxy-title").textContent = tr("proxy_title");
  $("label-host").textContent = tr("host");
  $("label-port").textContent = tr("port");
  $("label-mode-auto").textContent = tr("mode_auto");
  $("label-mode-on").textContent = tr("mode_on");
  $("label-mode-off").textContent = tr("mode_off");
  $("btn-launch").textContent = tr("btn_launch");
  $("btn-patch").textContent = tr("btn_patch");
  $("btn-unpatch").textContent = tr("btn_unpatch");
  $("btn-refresh").textContent = tr("btn_refresh");
  $("btn-save").textContent = tr("btn_save");
  $("btn-check").textContent = tr("btn_check");
  $("log-title").textContent = tr("log_title");
  $("btn-clear").textContent = tr("clear");
  if (!state.copyTimer) {
    $("btn-copy").textContent = tr("copy");
  }

  // Modal static text
  $("ai-dlg-title").textContent = tr("ai_dlg_title");
  $("ai-dlg-desc").textContent = tr("ai_dlg_desc");
  $("ai-domains-hdr").textContent = tr("ai_domains_hdr");
  $("ai-lbl-gemini").textContent = tr("ai_preset_gemini");
  $("ai-lbl-web").textContent = tr("ai_preset_web");
  $("ai-lbl-other").textContent = tr("ai_preset_other");
  $("ai-custom-lbl").textContent = tr("ai_custom_lbl");
  $("ai-status-hdr").textContent = tr("ai_status_hdr");
  $("ai-btn-save").textContent = tr("ai_save_domains");
  $("ai-btn-verify").textContent = tr("ai_test");
  $("ai-btn-close").textContent = tr("ai_close");

  const path = (state.snapshot && state.snapshot.settingsPath) || "";
  $("settings-footer").textContent = path ? tr("settings_footer", { path }) : "";

  renderLangMenu();
  renderUpdateIcon();
}

function renderLangMenu() {
  const menu = $("lang-menu");
  menu.textContent = "";
  for (const code of SUPPORTED_LANGS) {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "lang-item";
    btn.setAttribute("role", "menuitemradio");
    btn.setAttribute("aria-checked", String(code === state.lang));
    const chk = document.createElement("span");
    chk.className = "check";
    chk.textContent = code === state.lang ? "✓" : "";
    const lbl = document.createElement("span");
    lbl.textContent = LANG_LABELS[code] || code;
    btn.appendChild(chk);
    btn.appendChild(lbl);
    btn.addEventListener("click", () => {
      closeLangMenu();
      setLang(code);
    });
    menu.appendChild(btn);
  }
}

function renderUpdateIcon() {
  const btn = $("btn-update");
  const avail = Boolean(state.availableUpdateTag);
  btn.disabled = !avail;
  btn.classList.toggle("is-available", avail);
  const title = avail
    ? `${tr("btn_update_app")} (${state.availableUpdateTag})`
    : tr("btn_update_app");
  btn.title = title;
  btn.setAttribute("aria-label", title);
}

function badgeMetaForState(st) {
  switch (st) {
    case "patched":
      return { key: "st_patched", cls: "badge-green" };
    case "unpatched":
      return { key: "st_unpatched", cls: "badge-amber" };
    case "mixed":
      return { key: "st_mixed", cls: "badge-red" };
    case "unknown":
      return { key: "st_unknown", cls: "badge-muted" };
    case "not_binary":
      return { key: "st_not_binary", cls: "badge-muted" };
    case "missing":
      return { key: "st_missing", cls: "badge-red" };
    case "error":
      return { key: "st_error", cls: "badge-red" };
    case "ready":
      return { key: "st_ready", cls: "badge-green" };
    case "need_patch":
      return { key: "st_need_patch", cls: "badge-amber" };
    case "found":
      return { key: "st_found", cls: "badge-blue" };
    case "agy_missing":
      return { key: "st_agy_missing", cls: "badge-muted" };
    default:
      return { key: "st_unknown_short", cls: "badge-muted" };
  }
}

function makeTargetRow(clientTag, stateCode, displayPath, fullPath, countsText) {
  const row = document.createElement("div");
  row.className = "target-row";

  const pill = document.createElement("span");
  pill.className = "client-pill mono";
  pill.dir = "ltr";
  pill.textContent = clientTag;

  const meta = badgeMetaForState(stateCode);
  const badge = document.createElement("span");
  badge.className = "status-badge " + meta.cls;
  badge.textContent = tr(meta.key);

  const pathEl = document.createElement("span");
  pathEl.className = "target-path mono";
  pathEl.dir = "ltr";
  pathEl.textContent = displayPath || "";
  if (fullPath) pathEl.title = fullPath;

  row.appendChild(pill);
  row.appendChild(badge);
  row.appendChild(pathEl);

  if (countsText) {
    const cnt = document.createElement("span");
    cnt.className = "target-counts mono";
    cnt.dir = "ltr";
    cnt.textContent = countsText;
    row.appendChild(cnt);
  }
  return row;
}

function renderTargets() {
  const list = $("targets-list");
  list.textContent = "";
  const snap = state.snapshot;
  if (!snap) return;

  const targets = Array.isArray(snap.targets) ? snap.targets : [];
  const desktop = snap.desktopApp || null;
  const exts = Array.isArray(snap.vscodeExts) ? snap.vscodeExts : [];

  let count = 0;
  for (const t of targets) {
    const tag = t.clientTag || (t.kind === "language_server" ? "DESKTOP LS" : "AGY CLI");
    const hasCounts = t.state === "patched" || t.state === "unpatched" || t.state === "mixed";
    const counts = hasCounts ? `[in=${t.from || 0}, ex=${t.to || 0}]` : (t.error ? t.error : "");
    list.appendChild(
      makeTargetRow(
        tag,
        t.state,
        t.compactPath || t.path || "",
        t.path || "",
        counts
      )
    );
    count++;
  }

  if (desktop && desktop.found) {
    list.appendChild(
      makeTargetRow(
        "DESKTOP APP",
        desktop.state || "found",
        desktop.compactPath || desktop.path || "",
        desktop.path || "",
        ""
      )
    );
    count++;
  }

  for (const ext of exts) {
    list.appendChild(
      makeTargetRow(
        "VS CODE EXT",
        ext.state || "found",
        ext.name || "",
        ext.name || "",
        ""
      )
    );
    count++;
  }

  if (count === 0) {
    const empty = document.createElement("div");
    empty.className = "target-empty";
    empty.textContent = tr("no_targets");
    list.appendChild(empty);
  }
}

function renderProxyStatus() {
  const el = $("proxy-status");
  if (state.proxyStatusOverride) {
    const ov = state.proxyStatusOverride;
    const text = ov.key ? tr(ov.key, ov.args) : (ov.raw || "");
    el.textContent = text;
    el.className = "status-line mono " + (ov.cls || "is-muted");
    return;
  }

  const snap = state.snapshot;
  if (!snap) {
    el.textContent = "—";
    el.className = "status-line mono is-muted";
    return;
  }

  const reasonCode = snap.proxyReasonCode || "";
  const why = reasonCode
    ? tr(reasonCode, {
        host: snap.proxyReasonHost || (snap.settings && snap.settings.proxy_host) || "127.0.0.1",
        port: snap.proxyReasonPort || (snap.settings && snap.settings.proxy_port) || 8000,
      })
    : "";

  const proxyUrl = snap.proxyURL || "";
  if (proxyUrl) {
    const text = why ? `${proxyUrl} (${why})` : proxyUrl;
    el.textContent = tr("now", { text });
    const cls = reasonCode === "proxy_why_on_closed" ? "is-amber" : "is-green";
    el.className = "status-line mono " + cls;
  } else {
    el.textContent = tr("now", { text: tr("direct", { why }) });
    const cls = reasonCode === "proxy_why_auto_direct" ? "is-amber" : "is-muted";
    el.className = "status-line mono " + cls;
  }
}

function renderAutoPatchButton() {
  const btn = $("btn-autopatch");
  const ap = (state.snapshot && state.snapshot.autoPatch) || { enabled: false, backend: "" };
  const isOn = Boolean(ap.enabled);
  btn.classList.toggle("is-on", isOn);
  btn.textContent = isOn
    ? tr("ap_btn_on", { desc: ap.backend || "active" })
    : tr("ap_btn_off");
}

function renderAIStudioPill() {
  const btn = $("btn-aistudio");
  const st = (state.snapshot && state.snapshot.aiStudio) ||
    (state.aiView && state.aiView.status) || { enabled: false, domains: [] };
  const isOn = Boolean(st.enabled);
  const count = Array.isArray(st.domains) ? st.domains.length : 0;
  btn.classList.toggle("is-on", isOn);
  btn.textContent = isOn ? tr("ai_btn_on", { n: count }) : tr("ai_btn_off");
}

function renderModalStatus() {
  const form = readFormSafe();
  const directive = buildProxyDirective(form.host, form.port);
  $("ai-directive").textContent = tr("ai_target_proxy", { directive });

  const st = (state.aiView && state.aiView.status) ||
    (state.snapshot && state.snapshot.aiStudio) || { enabled: false, pacUrl: "", upstreamPacUrl: "" };
  const isOn = Boolean(st.enabled);

  const statusEl = $("ai-status-text");
  if (state.aiStatusOverride) {
    const ov = state.aiStatusOverride;
    statusEl.textContent = ov.key ? tr(ov.key, ov.args) : (ov.raw || "");
    statusEl.className = "modal-status-line mono " + (ov.cls || "is-muted");
  } else if (isOn) {
    statusEl.textContent = tr("ai_st_on", { url: st.pacUrl || "" });
    statusEl.className = "modal-status-line mono is-green";
  } else {
    statusEl.textContent = tr("ai_st_off");
    statusEl.className = "modal-status-line mono is-muted";
  }

  const chainEl = $("ai-chain-text");
  const upUrl = st.upstreamPacUrl || "";
  if (upUrl) {
    chainEl.textContent = tr("ai_st_chained", { url: upUrl });
    chainEl.classList.remove("hidden");
  } else {
    chainEl.textContent = "";
    chainEl.classList.add("hidden");
  }

  const toggleBtn = $("ai-btn-toggle");
  toggleBtn.textContent = isOn ? tr("ai_disable") : tr("ai_enable");
  toggleBtn.classList.toggle("btn-green", !isOn);
  toggleBtn.classList.toggle("btn-danger-solid", isOn);
}

function formatLogEntry(entry) {
  if (entry == null) return "";
  if (typeof entry === "string") return entry;
  if (entry.key) return tr(entry.key, entry.args || {});
  return entry.raw != null ? String(entry.raw) : "";
}

function renderLogAll() {
  const el = $("log-output");
  const frag = document.createDocumentFragment();
  for (const entry of state.logHistory) {
    const div = document.createElement("div");
    div.className = "log-line";
    div.textContent = formatLogEntry(entry);
    frag.appendChild(div);
  }
  el.textContent = "";
  el.appendChild(frag);
  el.scrollTop = el.scrollHeight;
}

function appendLog(entry) {
  if (entry == null) return;
  let norm;
  if (typeof entry === "string") {
    norm = { key: null, raw: entry, args: {} };
  } else {
    norm = {
      key: entry.key || null,
      raw: entry.raw != null ? String(entry.raw) : null,
      args: entry.args && typeof entry.args === "object" ? entry.args : {},
    };
  }
  if (!norm.key && !norm.raw) return;

  state.logHistory.push(norm);
  const el = $("log-output");
  const div = document.createElement("div");
  div.className = "log-line";
  div.textContent = formatLogEntry(norm);
  el.appendChild(div);
  el.scrollTop = el.scrollHeight;
}

function appendLogEntries(entries) {
  if (!Array.isArray(entries)) return;
  for (const e of entries) {
    appendLog(e);
  }
}

function syncFormFromSnapshot(snap) {
  if (!snap || !snap.settings) return;
  state.syncingInputs = true;
  try {
    $("input-host").value = snap.settings.proxy_host || "127.0.0.1";
    $("input-port").value = String(snap.settings.proxy_port || 8000);
    const mode = ["auto", "on", "off"].includes(snap.settings.proxy_mode)
      ? snap.settings.proxy_mode
      : "auto";
    const radio = document.querySelector(`input[name="proxy-mode"][value="${mode}"]`);
    if (radio) radio.checked = true;
  } finally {
    state.syncingInputs = false;
  }
}

function applySnapshot(snap, syncInputs) {
  if (!snap) return;
  state.snapshot = snap;
  if (syncInputs) syncFormFromSnapshot(snap);
  renderStaticText();
  renderTargets();
  renderProxyStatus();
  renderAutoPatchButton();
  renderAIStudioPill();
  if (!$("ai-modal-backdrop").classList.contains("hidden")) {
    renderModalStatus();
  }
}

function renderAllLanguageSensitive() {
  applyThemeAndDir();
  renderStaticText();
  renderTargets();
  renderProxyStatus();
  renderAutoPatchButton();
  renderAIStudioPill();
  renderLogAll();
  if (!$("ai-modal-backdrop").classList.contains("hidden")) {
    renderModalStatus();
  }
}

/* ==========================================================================
   Theme & Language (Instant <1ms DOM update before awaiting RPC)
   ========================================================================== */

function toggleTheme() {
  state.theme = state.theme === "dark" ? "light" : "dark";
  applyThemeAndDir();
  persistPrefsBackground();
}

function setLang(code) {
  if (!SUPPORTED_LANGS.includes(code) || code === state.lang) return;
  state.lang = code;
  renderAllLanguageSensitive();
  persistPrefsBackground();
}

async function persistPrefsBackground() {
  const { host, port, mode } = readFormSafe();
  try {
    const snap = await api().SaveSettings(host, port, mode, state.lang, state.theme);
    if (snap) {
      // Keep user's live theme/lang in case another switch fired while awaiting
      snap.settings = Object.assign({}, snap.settings, { lang: state.lang, theme: state.theme });
      applySnapshot(snap, false);
    }
  } catch (err) {
    appendLog({ key: "log_not_saved", args: { err: String(err) } });
  }
}

/* ==========================================================================
   Dropdown Menu
   ========================================================================== */

function closeLangMenu() {
  $("lang-menu").classList.add("hidden");
  $("btn-lang").setAttribute("aria-expanded", "false");
}

function toggleLangMenu() {
  const menu = $("lang-menu");
  const open = menu.classList.contains("hidden");
  menu.classList.toggle("hidden", !open);
  $("btn-lang").setAttribute("aria-expanded", String(open));
}

/* ==========================================================================
   Actions
   ========================================================================== */

function setActionButtonsBusy(busy) {
  state.actionBusy = busy;
  for (const id of ["btn-launch", "btn-patch", "btn-unpatch", "btn-refresh", "btn-autopatch", "btn-save", "btn-check"]) {
    $(id).disabled = busy;
  }
}

function scheduleAutosave() {
  if (state.syncingInputs) return;
  if (state.autosaveTimer) clearTimeout(state.autosaveTimer);
  state.autosaveTimer = setTimeout(async () => {
    state.autosaveTimer = null;
    let form;
    try {
      form = readFormValidated();
    } catch (_) {
      return;
    }
    try {
      const snap = await api().SaveSettings(form.host, form.port, form.mode, state.lang, state.theme);
      state.proxyStatusOverride = null;
      applySnapshot(snap, false);
    } catch (_) {
      // Silent on debounced autosave; explicit Save surfaces errors
    }
  }, 450);
}

async function onSaveSettings() {
  if (state.autosaveTimer) {
    clearTimeout(state.autosaveTimer);
    state.autosaveTimer = null;
  }
  let form;
  try {
    form = readFormValidated();
  } catch (err) {
    const msg = err.message || String(err);
    state.proxyStatusOverride = { raw: tr("err_settings", { err: msg }), cls: "is-red" };
    renderProxyStatus();
    appendLog({ key: "log_not_saved", args: { err: msg } });
    return;
  }
  try {
    const snap = await api().SaveSettings(form.host, form.port, form.mode, state.lang, state.theme);
    state.proxyStatusOverride = null;
    applySnapshot(snap, false);
    appendLog({ key: "log_saved", args: { path: snap.settingsPath || "" } });
  } catch (err) {
    const msg = String(err);
    state.proxyStatusOverride = { raw: tr("err_settings", { err: msg }), cls: "is-red" };
    renderProxyStatus();
    appendLog({ key: "log_not_saved", args: { err: msg } });
  }
}

async function onCheckPort() {
  let form;
  try {
    form = readFormValidated();
  } catch (err) {
    state.proxyStatusOverride = { raw: tr("err_settings", { err: err.message || err }), cls: "is-red" };
    renderProxyStatus();
    return;
  }
  const url = buildProxyUrl(form.host, form.port);
  state.proxyStatusOverride = { key: "port_checking", args: { url }, cls: "is-muted" };
  renderProxyStatus();

  try {
    const res = await api().CheckPort(form.host, form.port);
    const outUrl = (res && res.url) || url;
    if (res && res.portOpen && res.hasLatency) {
      state.proxyStatusOverride = { key: "port_open", args: { url: outUrl, ms: res.latencyMs }, cls: "is-green" };
      appendLog({ key: "log_port_open", args: { url: outUrl, ms: res.latencyMs } });
    } else if (res && res.portOpen) {
      const errTxt = (res && res.error) || "timeout";
      state.proxyStatusOverride = { key: "port_no_vpn", args: { url: outUrl }, cls: "is-amber" };
      appendLog({ key: "log_port_no_vpn", args: { url: outUrl, err: errTxt } });
    } else {
      state.proxyStatusOverride = { key: "port_closed", args: { host: form.host, port: form.port }, cls: "is-red" };
      appendLog({ key: "log_port_closed", args: { host: form.host, port: form.port } });
    }
    renderProxyStatus();
  } catch (err) {
    state.proxyStatusOverride = { key: "err_generic", args: { err: String(err) }, cls: "is-red" };
    renderProxyStatus();
    appendLog({ key: "err_generic", args: { err: String(err) } });
  }
}

async function onRefresh() {
  if (state.actionBusy) return;
  setActionButtonsBusy(true);
  try {
    const snap = await api().Refresh();
    state.proxyStatusOverride = null;
    applySnapshot(snap, false);
    const n = Array.isArray(snap.targets) ? snap.targets.length : 0;
    appendLog({ key: "log_refreshed", args: { n } });
  } catch (err) {
    appendLog({ key: "err_generic", args: { err: String(err) } });
  } finally {
    setActionButtonsBusy(false);
  }
}

async function runAction(fn) {
  if (state.actionBusy) return;
  setActionButtonsBusy(true);
  try {
    const res = await fn();
    if (res && res.entries) appendLogEntries(res.entries);
    if (res && res.snapshot) {
      state.proxyStatusOverride = null;
      applySnapshot(res.snapshot, false);
    }
  } catch (err) {
    appendLog({ key: "err_generic", args: { err: String(err) } });
  } finally {
    setActionButtonsBusy(false);
  }
}

async function onSelfUpdate() {
  if (!state.availableUpdateTag) return;
  if (state.updateInProgress) {
    appendLog({ key: "upd_in_progress" });
    return;
  }
  state.updateInProgress = true;
  try {
    const res = await api().RunSelfUpdate();
    if (res && res.entries) appendLogEntries(res.entries);
    if (res && res.snapshot) applySnapshot(res.snapshot, false);
  } catch (err) {
    appendLog({ key: "upd_fail", args: { err: String(err) } });
  } finally {
    state.updateInProgress = false;
  }
}

async function checkUpdatesInBackground() {
  try {
    const info = await api().CheckUpdate();
    if (info && info.available && info.latestTag) {
      state.availableUpdateTag = info.latestTag;
      renderUpdateIcon();
    }
  } catch (_) {
    // Silent background check
  }
}

function copyLogText() {
  const el = $("log-output");
  let text = "";
  const sel = window.getSelection();
  if (sel && sel.rangeCount > 0 && !sel.isCollapsed && el.contains(sel.anchorNode)) {
    text = sel.toString();
  }
  if (!text) {
    text = state.logHistory.map(formatLogEntry).join("\n");
  }
  if (!text) return;

  const showCopied = () => {
    const btn = $("btn-copy");
    btn.textContent = tr("copied");
    btn.classList.add("is-copied");
    if (state.copyTimer) clearTimeout(state.copyTimer);
    state.copyTimer = setTimeout(() => {
      state.copyTimer = null;
      btn.textContent = tr("copy");
      btn.classList.remove("is-copied");
    }, 1200);
  };

  if (navigator.clipboard && navigator.clipboard.writeText) {
    navigator.clipboard.writeText(text).then(showCopied).catch(() => fallbackCopy(text, showCopied));
  } else {
    fallbackCopy(text, showCopied);
  }
}

function fallbackCopy(text, done) {
  const ta = document.createElement("textarea");
  ta.value = text;
  ta.style.position = "fixed";
  ta.style.opacity = "0";
  document.body.appendChild(ta);
  ta.select();
  try {
    document.execCommand("copy");
    done();
  } catch (_) {}
  document.body.removeChild(ta);
}

function clearLog() {
  state.logHistory = [];
  $("log-output").textContent = "";
}

/* ==========================================================================
   AI Studio API Modal
   ========================================================================== */

function populateModalFromView(view) {
  if (!view) return;
  state.aiView = view;
  const cfg = view.config || {};
  $("ai-chk-gemini").checked = cfg.preset_gemini !== false;
  $("ai-chk-web").checked = Boolean(cfg.preset_aistudio_web);
  $("ai-chk-other").checked = Boolean(cfg.preset_other_ai);
  $("ai-custom-domains").value = Array.isArray(cfg.custom_domains)
    ? cfg.custom_domains.join("\n")
    : "";
  if (state.snapshot && view.status) {
    state.snapshot.aiStudio = view.status;
    renderAIStudioPill();
  }
  renderModalStatus();
}

function readModalForm() {
  return {
    presetGemini: $("ai-chk-gemini").checked,
    presetWeb: $("ai-chk-web").checked,
    presetOther: $("ai-chk-other").checked,
    customText: $("ai-custom-domains").value || "",
  };
}

function setModalBusy(busy) {
  state.aiBusy = busy;
  for (const id of ["ai-btn-toggle", "ai-btn-save", "ai-btn-verify"]) {
    $(id).disabled = busy;
  }
}

async function openAIStudioModal() {
  state.aiStatusOverride = null;
  if (state.aiView) {
    populateModalFromView(state.aiView);
  }
  $("ai-modal-backdrop").classList.remove("hidden");
  renderModalStatus();

  // Save current host/port in background so PAC directive points to the active proxy without blocking open.
  try {
    const form = readFormValidated();
    api().SaveSettings(form.host, form.port, form.mode, state.lang, state.theme)
      .then((snap) => { if (snap) applySnapshot(snap, false); })
      .catch(() => {});
  } catch (_) {}

  try {
    const view = await api().GetAIStudioView();
    if (!$("ai-modal-backdrop").classList.contains("hidden")) {
      populateModalFromView(view);
    } else {
      state.aiView = view;
    }
  } catch (err) {
    state.aiStatusOverride = { key: "ai_log_err", args: { err: String(err) }, cls: "is-red" };
    renderModalStatus();
  }
}

function closeAIStudioModal() {
  $("ai-modal-backdrop").classList.add("hidden");
  state.aiStatusOverride = null;
}

async function onAISaveDomains() {
  if (state.aiBusy) return;
  const f = readModalForm();
  setModalBusy(true);
  try {
    const view = await api().SaveAIStudioDomains(f.presetGemini, f.presetWeb, f.presetOther, f.customText);
    const count = view && view.status && Array.isArray(view.status.domains) ? view.status.domains.length : 0;
    if (count === 0) {
      state.aiStatusOverride = { key: "ai_no_domains", cls: "is-amber" };
      renderModalStatus();
      return;
    }
    state.aiStatusOverride = { key: "ai_log_saved", args: { n: count }, cls: "is-green" };
    populateModalFromView(view);
    appendLog({ key: "ai_log_saved", args: { n: count } });
  } catch (err) {
    state.aiStatusOverride = { key: "ai_log_err", args: { err: String(err) }, cls: "is-red" };
    renderModalStatus();
    appendLog({ key: "ai_log_err", args: { err: String(err) } });
  } finally {
    setModalBusy(false);
  }
}

async function onAIToggle() {
  if (state.aiBusy) return;
  const wasOn = Boolean(
    (state.aiView && state.aiView.status && state.aiView.status.enabled) ||
    (state.snapshot && state.snapshot.aiStudio && state.snapshot.aiStudio.enabled)
  );
  const f = readModalForm();
  setModalBusy(true);
  state.aiStatusOverride = { key: "ai_st_starting", cls: "is-muted" };
  renderModalStatus();

  try {
    const res = await api().ToggleAIStudio(f.presetGemini, f.presetWeb, f.presetOther, f.customText);
    if (res && res.view) {
      state.aiView = res.view;
      if (state.snapshot && res.view.status) {
        state.snapshot.aiStudio = res.view.status;
      }
      renderAIStudioPill();
    }
    if (res && res.ok) {
      state.aiStatusOverride = null;
      const logKey = wasOn ? "ai_log_off" : "ai_log_on";
      const logArgs = wasOn
        ? { desc: res.message || "" }
        : { url: res.message || (res.view && res.view.status && res.view.status.pacUrl) || "" };
      appendLog({ key: logKey, args: logArgs });
    } else {
      const errMsg = (res && res.error) || "error";
      state.aiStatusOverride = { key: "ai_log_err", args: { err: errMsg }, cls: "is-red" };
      appendLog({ key: "ai_log_err", args: { err: errMsg } });
    }
    renderModalStatus();
  } catch (err) {
    const errMsg = String(err);
    state.aiStatusOverride = { key: "ai_log_err", args: { err: errMsg }, cls: "is-red" };
    renderModalStatus();
    appendLog({ key: "ai_log_err", args: { err: errMsg } });
  } finally {
    setModalBusy(false);
  }
}

async function onAIVerify() {
  if (state.aiBusy) return;
  setModalBusy(true);
  state.aiStatusOverride = { key: "ai_st_starting", cls: "is-muted" };
  renderModalStatus();

  try {
    const res = await api().VerifyAIStudio();
    let key = "ai_test_fail";
    let args = { err: (res && res.err) || "unknown" };
    let cls = "is-amber";
    if (res && res.ok) {
      key = res.code && I18N.ru[res.code] ? res.code : "ai_test_ok";
      args = { n: res.count || 0, host: res.host || "", port: res.port || "" };
      cls = "is-green";
    } else if (res && res.code === "ai_test_proxy_closed") {
      key = "ai_test_proxy_closed";
      args = { host: res.host || "", port: res.port || "" };
      cls = "is-amber";
    } else if (res && res.code && I18N.ru[res.code]) {
      key = res.code;
      args = { n: res.count || 0, host: res.host || "", port: res.port || "", err: res.err || "" };
      cls = "is-amber";
    }
    state.aiStatusOverride = { key, args, cls };
    renderModalStatus();
    appendLog({ key, args });
  } catch (err) {
    state.aiStatusOverride = { key: "ai_test_fail", args: { err: String(err) }, cls: "is-red" };
    renderModalStatus();
    appendLog({ key: "ai_test_fail", args: { err: String(err) } });
  } finally {
    setModalBusy(false);
  }
}

/* ==========================================================================
   Initialization & Event Wiring
   ========================================================================== */

function bindEvents() {
  $("btn-theme").addEventListener("click", toggleTheme);
  $("btn-lang").addEventListener("click", (e) => {
    e.stopPropagation();
    toggleLangMenu();
  });
  $("btn-update").addEventListener("click", onSelfUpdate);

  // Close language dropdown on outside click
  document.addEventListener("click", (e) => {
    if (!$("lang-dropdown").contains(e.target)) {
      closeLangMenu();
    }
  });

  // Escape closes dropdown or AI Studio modal
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape") {
      if (!$("ai-modal-backdrop").classList.contains("hidden")) {
        closeAIStudioModal();
      } else {
        closeLangMenu();
      }
    }
  });

  // Proxy form inputs (debounced autosave)
  $("input-host").addEventListener("input", scheduleAutosave);
  $("input-port").addEventListener("input", scheduleAutosave);
  for (const radio of document.querySelectorAll('input[name="proxy-mode"]')) {
    radio.addEventListener("change", scheduleAutosave);
  }

  // Actions
  $("btn-launch").addEventListener("click", () => runAction(() => api().LaunchAntigravity()));
  $("btn-patch").addEventListener("click", () => runAction(() => api().PatchAll()));
  $("btn-unpatch").addEventListener("click", () => runAction(() => api().UnpatchAll()));
  $("btn-refresh").addEventListener("click", onRefresh);
  $("btn-autopatch").addEventListener("click", () => runAction(() => api().ToggleAutoPatch()));
  $("btn-save").addEventListener("click", onSaveSettings);
  $("btn-check").addEventListener("click", onCheckPort);

  // Log tools
  $("btn-copy").addEventListener("click", copyLogText);
  $("btn-clear").addEventListener("click", clearLog);

  // AI Studio modal
  $("btn-aistudio").addEventListener("click", openAIStudioModal);
  $("ai-btn-close").addEventListener("click", closeAIStudioModal);
  $("ai-btn-save").addEventListener("click", onAISaveDomains);
  $("ai-btn-toggle").addEventListener("click", onAIToggle);
  $("ai-btn-verify").addEventListener("click", onAIVerify);
  $("ai-modal-backdrop").addEventListener("click", (e) => {
    if (e.target === $("ai-modal-backdrop")) {
      closeAIStudioModal();
    }
  });

  // Optional Wails runtime streaming log event
  if (window.runtime && typeof window.runtime.EventsOn === "function") {
    window.runtime.EventsOn("log", (entry) => appendLog(entry));
  }
}

async function init() {
  applyThemeAndDir();
  renderStaticText();
  bindEvents();

  try {
    const snap = await api().GetBootstrap();
    if (snap && snap.settings) {
      if (SUPPORTED_LANGS.includes(snap.settings.lang)) {
        state.lang = snap.settings.lang;
      }
      if (snap.settings.theme === "light" || snap.settings.theme === "dark") {
        state.theme = snap.settings.theme;
      }
    }
    applyThemeAndDir();
    applySnapshot(snap, true);
  } catch (err) {
    appendLog({ key: "err_generic", args: { err: String(err) } });
  }

  checkUpdatesInBackground();
}

document.addEventListener("DOMContentLoaded", init);

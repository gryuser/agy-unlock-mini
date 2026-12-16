#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
Agy Unlock Mini — минимальный локальный разблокировщик Antigravity / Agy CLI.

Что делает:
  * находит language_server(.exe) и agy(.exe);
  * меняет в них поле ineligible -> inexigible (та же длина, обратимо);
  * запускает Antigravity или Agy CLI, подставляя локальный прокси
    (по умолчанию Xray mixed на http://127.0.0.1:8000, если порт открыт).

Никаких чужих серверов, лицензий, групп и системных настроек не трогает.
"""

from __future__ import annotations

import argparse
import json
import mmap
import os
import shutil
import socket
import ssl
import subprocess
import sys
import tempfile
import threading
import time
from dataclasses import dataclass
from pathlib import Path
from typing import Optional

APP_NAME = "Agy Unlock"
APP_VERSION = "1.3.10"
GITHUB_REPO = "gryuser/agy-unlock-mini"
FIELD_FROM = b"ineligible"
FIELD_TO = b"inexigible"
DEFAULT_PROXY_HOST = "127.0.0.1"
DEFAULT_PROXY_PORT = 8000
DEFAULT_PROXY_URL = f"http://{DEFAULT_PROXY_HOST}:{DEFAULT_PROXY_PORT}"
DEFAULT_PROXY_MODE = "auto"  # auto | on | off
NO_PROXY_VALUE = "localhost,127.0.0.1,::1"
SETTINGS_FILE_NAME = "agy_unlock_settings.json"

if hasattr(sys.stdout, "reconfigure"):
    try:
        sys.stdout.reconfigure(encoding="utf-8", errors="replace")
        sys.stderr.reconfigure(encoding="utf-8", errors="replace")
    except Exception:
        pass


@dataclass
class Target:
    kind: str          # "language_server" | "agy"
    label: str
    path: Path
    resolved: Path


# ---------------------------------------------------------------------------
# Настройки (порт/режим прокси)
# ---------------------------------------------------------------------------

def _is_dir_writable(directory: Path) -> bool:
    try:
        directory.mkdir(parents=True, exist_ok=True)
        probe = directory / f".agy-write-test-{os.getpid()}"
        probe.write_text("", encoding="utf-8")
        probe.unlink()
        return True
    except OSError:
        return False


def _resource_path(rel: str) -> Optional[Path]:
    base = Path(getattr(sys, "_MEIPASS", Path(__file__).resolve().parent))
    candidate = base / rel
    if candidate.is_file():
        return candidate
    return None


def _legacy_local_settings_path() -> Path:
    if getattr(sys, "frozen", False):
        return Path(sys.executable).resolve().with_name(SETTINGS_FILE_NAME)
    return Path(__file__).resolve().with_name(SETTINGS_FILE_NAME)


def settings_path() -> Path:
    env = os.environ.get("AGY_UNLOCK_SETTINGS")
    if env:
        return Path(env).expanduser()
    if sys.platform == "darwin":
        return Path.home() / "Library" / "Application Support" / "AgyUnlock" / SETTINGS_FILE_NAME
    if sys.platform == "win32":
        local_app = os.environ.get("LOCALAPPDATA")
        base = Path(local_app) if local_app else (Path.home() / "AppData" / "Local")
        return base / "AgyUnlock" / SETTINGS_FILE_NAME
    xdg = os.environ.get("XDG_CONFIG_HOME")
    base = Path(xdg) if xdg else (Path.home() / ".config")
    return base / "agy-unlock" / SETTINGS_FILE_NAME


SUPPORTED_LANGS = ("ru", "en", "fa", "zh-Hans", "zh-Hant")
SUPPORTED_THEMES = ("dark", "light")


def default_settings() -> dict:
    return {
        "proxy_host": DEFAULT_PROXY_HOST,
        "proxy_port": DEFAULT_PROXY_PORT,
        "proxy_mode": DEFAULT_PROXY_MODE,
        "lang": "ru",
        "theme": "dark",
    }


def _validate_settings(raw: dict) -> dict:
    out = default_settings()
    host = raw.get("proxy_host", out["proxy_host"])
    if isinstance(host, str) and host.strip():
        out["proxy_host"] = host.strip()
    try:
        port = int(raw.get("proxy_port", out["proxy_port"]))
    except (TypeError, ValueError):
        port = out["proxy_port"]
    if 1 <= port <= 65535:
        out["proxy_port"] = port
    mode = raw.get("proxy_mode", out["proxy_mode"])
    if mode in ("auto", "on", "off"):
        out["proxy_mode"] = mode
    lang = raw.get("lang", out["lang"])
    if lang in SUPPORTED_LANGS:
        out["lang"] = lang
    theme = raw.get("theme", out["theme"])
    if theme in SUPPORTED_THEMES:
        out["theme"] = theme
    return out


def load_settings() -> dict:
    for candidate in (settings_path(), _legacy_local_settings_path()):
        try:
            raw = json.loads(candidate.read_text(encoding="utf-8"))
            if isinstance(raw, dict):
                return _validate_settings(raw)
        except (OSError, ValueError):
            pass
    return default_settings()


def save_settings(settings: dict) -> Path:
    data = _validate_settings(settings)
    path = settings_path()
    path.parent.mkdir(parents=True, exist_ok=True)
    tmp = path.with_name(path.name + f".{os.getpid()}.tmp")
    tmp.write_text(json.dumps(data, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    os.replace(tmp, path)
    return path


def _host_base(host: str) -> str:
    host = host.strip().rstrip("/")
    if "://" not in host:
        host = "http://" + host
    return host


def build_proxy_url(host: str, port: int) -> str:
    base = _host_base(host)
    # Если пользователь вписал host:port целиком, не дублируем порт.
    tail = base.split("://", 1)[1]
    if ":" in tail and not tail.startswith("["):
        return base
    return f"{base}:{port}"


def proxy_host_port(host: str, port: int) -> tuple[str, int]:
    """Достаёт host/port для проверки TCP из строки вида http://127.0.0.1:8000."""
    base = _host_base(host)
    tail = base.split("://", 1)[1].split("/", 1)[0]
    if tail.startswith("["):
        end = tail.find("]")
        if end > 0:
            h = tail[1:end]
            rest = tail[end + 1:]
            p = int(rest[1:]) if rest.startswith(":") and rest[1:].isdigit() else port
            return h, p
    if ":" in tail:
        h, p = tail.rsplit(":", 1)
        if p.isdigit():
            return h, int(p)
    return tail, port


def measure_port_ms(host: str, port: int, timeout: float = 0.35) -> Optional[int]:
    try:
        target_host, target_port = proxy_host_port(host, port)
        t0 = time.perf_counter()
        with socket.create_connection((target_host, target_port), timeout=timeout):
            elapsed_ms = max(1, round((time.perf_counter() - t0) * 1000))
            return elapsed_ms
    except (OSError, ValueError):
        return None


def is_port_open(host: str, port: int, timeout: float = 0.35) -> bool:
    return measure_port_ms(host, port, timeout=timeout) is not None


def _socks5_connect(sock: socket.socket, dest_host: str, dest_port: int) -> None:
    sock.sendall(b"\x05\x01\x00")
    greeting = sock.recv(2)
    if len(greeting) < 2 or greeting[0] != 5 or greeting[1] != 0:
        raise OSError("SOCKS5 handshake rejected")
    host_bytes = dest_host.encode("ascii")
    req = b"\x05\x01\x00\x03" + bytes([len(host_bytes)]) + host_bytes + dest_port.to_bytes(2, "big")
    sock.sendall(req)
    head = sock.recv(4)
    if len(head) < 4 or head[1] != 0:
        raise OSError("SOCKS5 connect failed")
    atyp = head[3]
    if atyp == 1:
        sock.recv(6)
    elif atyp == 3:
        ln = sock.recv(1)
        if ln:
            sock.recv(ln[0] + 2)
    elif atyp == 4:
        sock.recv(18)


def _http_connect(sock: socket.socket, dest_host: str, dest_port: int) -> None:
    req = f"CONNECT {dest_host}:{dest_port} HTTP/1.1\r\nHost: {dest_host}:{dest_port}\r\n\r\n".encode("ascii")
    sock.sendall(req)
    buf = b""
    while b"\r\n\r\n" not in buf:
        chunk = sock.recv(1024)
        if not chunk:
            raise OSError("HTTP CONNECT closed")
        buf += chunk
        if len(buf) > 16384:
            raise OSError("HTTP CONNECT header too large")
    status_line = buf.split(b"\r\n", 1)[0]
    if b" 200 " not in status_line and not status_line.endswith(b" 200"):
        raise OSError(status_line.decode("latin1", errors="replace"))


def measure_proxy_ping_ms(
    proxy_url: str,
    probe_host: str = "www.gstatic.com",
    probe_port: int = 443,
    timeout: float = 4.0,
) -> tuple[bool, Optional[int], Optional[str]]:
    """Проверяет локальный порт прокси и замеряет реальный 1-RTT пинг через VPN/прокси до Google."""
    try:
        proxy_host, proxy_port = proxy_host_port(proxy_url, DEFAULT_PROXY_PORT)
        sock = socket.create_connection((proxy_host, proxy_port), timeout=timeout)
    except (OSError, ValueError):
        return False, None, None

    try:
        sock.settimeout(timeout)
        is_socks = proxy_url.lower().startswith("socks")
        if is_socks:
            _socks5_connect(sock, probe_host, probe_port)
        else:
            _http_connect(sock, probe_host, probe_port)
        ctx = ssl.create_default_context()
        with ctx.wrap_socket(sock, server_hostname=probe_host) as tls:
            t0 = time.perf_counter()
            tls.sendall(
                f"GET /generate_204 HTTP/1.1\r\nHost: {probe_host}\r\nConnection: close\r\n\r\n".encode("ascii")
            )
            resp = tls.recv(128)
            if not resp:
                return True, None, "empty response"
            ping_ms = max(1, round((time.perf_counter() - t0) * 1000))
            return True, ping_ms, None
    except Exception as e:
        return True, None, str(e)
    finally:
        try:
            sock.close()
        except OSError:
            pass


PROXY_ENV_KEYS = (
    "HTTPS_PROXY", "https_proxy",
    "HTTP_PROXY", "http_proxy",
    "ALL_PROXY", "all_proxy",
    "AG_LS_PROXY",
)


def _normalize_proxy_url(value: Optional[str]) -> Optional[str]:
    if not value:
        return None
    value = value.strip()
    if not value:
        return None
    if "://" not in value:
        value = "http://" + value
    return value


def detect_env_proxy() -> Optional[str]:
    """Прокси, уже заданный в окружении (например, при запуске из терминала)."""
    for key in PROXY_ENV_KEYS:
        if key == "AG_LS_PROXY":
            continue
        value = os.environ.get(key, "").strip()
        if value:
            return value
    return None


def _pick_windows_proxy(server: str) -> Optional[str]:
    """Разбирает Windows ProxyServer: host:port или http=...;https=...;socks=..."""
    server = (server or "").strip()
    if not server:
        return None
    entries: dict[str, str] = {}
    if "=" in server:
        for part in server.split(";"):
            if "=" in part:
                key, value = part.split("=", 1)
                key, value = key.strip().lower(), value.strip()
                if key and value:
                    entries[key] = value
    else:
        entries["http"] = server
    for scheme in ("https", "http"):
        value = entries.get(scheme)
        if value:
            # https=host:port в WinINET — это прокси для HTTPS, а не TLS-прокси.
            if "://" in value:
                return value
            return "http://" + value
    value = entries.get("socks")
    if value:
        if "://" in value:
            return value
        return "socks5://" + value
    return None


def _detect_macos_system_proxy() -> Optional[str]:
    """Системный прокси macOS через `scutil --proxy` (только чтение)."""
    scutil = shutil.which("scutil")
    if not scutil:
        return None
    try:
        result = subprocess.run(
            [scutil, "--proxy"], capture_output=True, text=True, timeout=3
        )
    except (OSError, subprocess.SubprocessError):
        return None
    data: dict[str, str] = {}
    for line in result.stdout.splitlines():
        if ":" in line:
            key, value = line.split(":", 1)
            data[key.strip()] = value.strip()
    for prefix, scheme in (("HTTPS", "http"), ("HTTP", "http"), ("SOCKS", "socks5")):
        if data.get(f"{prefix}Enable") == "1":
            host = data.get(f"{prefix}Proxy", "")
            port = data.get(f"{prefix}Port", "")
            if host and port.isdigit():
                return f"{scheme}://{host}:{port}"
    return None


def detect_system_proxy() -> Optional[str]:
    """Системный прокси ОС: Windows (WinINET) или macOS (scutil)."""
    if sys.platform == "darwin":
        return _detect_macos_system_proxy()
    if sys.platform != "win32":
        return None
    try:
        import winreg
        with winreg.OpenKey(
            winreg.HKEY_CURRENT_USER,
            r"Software\Microsoft\Windows\CurrentVersion\Internet Settings",
        ) as key:
            enabled, _ = winreg.QueryValueEx(key, "ProxyEnable")
            if not int(enabled):
                return None
            server, _ = winreg.QueryValueEx(key, "ProxyServer")
    except (OSError, ValueError, TypeError):
        return None
    if not isinstance(server, str):
        return None
    return _pick_windows_proxy(server)


def resolve_proxy_settings(host: str, port: int, mode: str, lang: str = "ru") -> tuple[Optional[str], str]:
    """Выбирает прокси по настройкам: локальный порт -> env -> системный -> напрямую (VPN/TUN)."""
    url = build_proxy_url(host, port)
    if mode == "off":
        return None, _tr(lang, "proxy_why_off")
    if mode == "on":
        if is_port_open(host, port):
            return url, _tr(lang, "proxy_why_on_open")
        return url, _tr(lang, "proxy_why_on_closed")
    if is_port_open(host, port):
        return url, _tr(lang, "proxy_why_auto_local", host=host, port=port)
    env_proxy = detect_env_proxy()
    if env_proxy:
        normalized = _normalize_proxy_url(env_proxy)
        if normalized:
            return normalized, _tr(lang, "proxy_why_auto_env")
    sys_proxy = detect_system_proxy()
    if sys_proxy:
        return sys_proxy, _tr(lang, "proxy_why_auto_sys")
    return None, _tr(lang, "proxy_why_auto_direct")


# ---------------------------------------------------------------------------
# Поиск целей
# ---------------------------------------------------------------------------

def _programs_dir() -> Path:
    local = os.environ.get("LOCALAPPDATA")
    if local:
        return Path(local) / "Programs"
    return Path.home() / "AppData" / "Local" / "Programs"


def _add_target(out: list[Target], seen: set[Path], kind: str, label: str, path: Optional[Path]) -> None:
    if path is None:
        return
    try:
        p = Path(path)
        if not p.is_file():
            return
        rp = p.resolve()
    except OSError:
        return
    if rp in seen:
        return
    seen.add(rp)
    out.append(Target(kind=kind, label=label, path=p, resolved=rp))


def find_antigravity_dirs(explicit: Optional[str] = None) -> list[Path]:
    cands: list[Path] = []
    if explicit:
        cands.append(Path(explicit))
    env = os.environ.get("ANTIGRAVITY_HOME")
    if env:
        cands.append(Path(env))
    if sys.platform == "win32":
        progs = _programs_dir()
        cands += [progs / "antigravity", progs / "Antigravity"]
    elif sys.platform == "darwin":
        cands += [
            Path("/Applications/Antigravity.app"),
            Path.home() / "Applications" / "Antigravity.app",
        ]
    else:
        home = Path.home()
        cands += [
            home / ".local" / "share" / "antigravity",
            home / ".local" / "opt" / "antigravity",
            home / "antigravity",
            Path("/opt/antigravity"),
            Path("/usr/share/antigravity"),
            Path("/usr/lib/antigravity"),
        ]
    out: list[Path] = []
    seen: set[Path] = set()
    for c in cands:
        try:
            rp = c.resolve()
        except OSError:
            rp = c
        if c.is_dir() and rp not in seen:
            seen.add(rp)
            out.append(c)
    return out


def _resource_roots(base: Path) -> list[Path]:
    roots = [base / "resources"]
    # macOS: Antigravity.app/Contents/Resources
    roots.append(base / "Contents" / "Resources")
    return roots


def discover_targets(
    antigravity_dir: Optional[str] = None,
    language_server: Optional[str] = None,
    agy: Optional[str] = None,
) -> list[Target]:
    out: list[Target] = []
    seen: set[Path] = set()

    explicit_mode = any(x is not None for x in (antigravity_dir, language_server, agy))
    if language_server:
        _add_target(out, seen, "language_server", "language_server", Path(language_server))
    if agy:
        _add_target(out, seen, "agy", "agy", Path(agy))

    # В явном режиме не лезем в чужие установки: --agy патчит только agy,
    # --language-server только language_server, --antigravity-dir только эту папку.
    if explicit_mode and not antigravity_dir:
        return out

    dirs = find_antigravity_dirs(antigravity_dir)
    for base in dirs:
        if not language_server:
            for res in _resource_roots(base):
                bin_dir = res / "bin"
                if bin_dir.is_dir():
                    for name in ("language_server.exe", "language_server"):
                        _add_target(out, seen, "language_server", name, bin_dir / name)
                    # Linux/macOS платформенные имена: language_server_linux_x64 и т.п.
                    try:
                        for p in sorted(bin_dir.iterdir()):
                            if p.is_file() and p.name.startswith("language_server") and not p.name.endswith(".agtmp"):
                                _add_target(out, seen, "language_server", p.name, p)
                    except OSError:
                        pass
                ext_bin = res / "app" / "extensions" / "antigravity" / "bin"
                if ext_bin.is_dir():
                    try:
                        for p in sorted(ext_bin.iterdir()):
                            if p.is_file() and p.name.startswith("language_server"):
                                _add_target(out, seen, "language_server", p.name, p)
                    except OSError:
                        pass
        if not explicit_mode and not agy:
            _add_target(out, seen, "agy", "agy.exe", base / "agy.exe")
            _add_target(out, seen, "agy", "agy", base / "agy")

    if not explicit_mode and not agy:
        home = Path.home()
        cli_cands = [
            home / ".gemini" / "bin" / "agy.exe",
            home / ".gemini" / "bin" / "agy",
            home / ".local" / "bin" / "agy",
            home / "bin" / "agy",
        ]
        for p in cli_cands:
            _add_target(out, seen, "agy", p.name, p)
        which = shutil.which("agy")
        if which:
            wp = Path(which)
            # .cmd/.bat обёртки не патчим: нужен настоящий бинарник
            if wp.suffix.lower() not in (".cmd", ".bat", ".ps1"):
                _add_target(out, seen, "agy", "agy (PATH)", wp)

    return out


def find_desktop_exe(antigravity_dir: Optional[str] = None) -> Optional[Path]:
    for base in find_antigravity_dirs(antigravity_dir):
        for name in ("Antigravity.exe", "Antigravity", "antigravity"):
            p = base / name
            if p.is_file() and not p.is_dir():
                return p
        # macOS .app
        for name in ("Contents/MacOS/Antigravity", "Contents/MacOS/antigravity"):
            p = base / name
            if p.is_file():
                return p
    return None


def find_vscode_extensions() -> list[Path]:
    """Расширение Antigravity для VS Code. Оно не содержит своего language_server:
    бэкендом служит тот же ~/.gemini/bin/agy.exe, который патчит эта утилита."""
    out: list[Path] = []
    home = Path.home()
    for root_name in (".vscode", ".vscode-insiders", ".vscode-oss"):
        ext_root = home / root_name / "extensions"
        if not ext_root.is_dir():
            continue
        try:
            for p in sorted(ext_root.iterdir()):
                if p.is_dir() and p.name.lower().startswith(("google.antigravity-", "google.google-antigravity-")):
                    out.append(p)
        except OSError:
            pass
    return out


# ---------------------------------------------------------------------------
# Бинарный патч
# ---------------------------------------------------------------------------

def _is_supported_binary(head: bytes) -> bool:
    if head[:2] == b"MZ":
        return True
    if head[:4] == b"\x7fELF":
        return True
    if head[:4] in (b"\xcf\xfa\xed\xfe", b"\xce\xfa\xed\xfe", b"\xfe\xed\xfa\xcf", b"\xfe\xed\xfa\xce"):
        return True
    if head[:4] in (b"\xca\xfe\xba\xbe", b"\xbe\xba\xfe\xca"):
        return True
    return False


def _count_in_mmap(mm: mmap.mmap, needle: bytes) -> int:
    count = 0
    pos = 0
    step = len(needle)
    while True:
        pos = mm.find(needle, pos)
        if pos < 0:
            return count
        count += 1
        pos += step


def inspect_binary(path: Path) -> dict:
    info = {"path": str(path), "exists": path.is_file(), "binary": False, "state": "missing",
            "from": 0, "to": 0}
    if not info["exists"]:
        return info
    try:
        with open(path, "rb") as f:
            head = f.read(8)
            info["binary"] = _is_supported_binary(head)
            if not info["binary"]:
                info["state"] = "not_binary"
                return info
            with mmap.mmap(f.fileno(), 0, access=mmap.ACCESS_READ) as mm:
                n_from = _count_in_mmap(mm, FIELD_FROM)
                n_to = _count_in_mmap(mm, FIELD_TO)
    except OSError as e:
        info["state"] = "error"
        info["error"] = str(e)
        return info
    info["from"] = n_from
    info["to"] = n_to
    if n_from and not n_to:
        info["state"] = "unpatched"
    elif n_to and not n_from:
        info["state"] = "patched"
    elif n_from and n_to:
        info["state"] = "mixed"
    else:
        info["state"] = "unknown"
    return info


def _macos_run_admin(shell_cmd: str) -> tuple[bool, str]:
    """Запускает shell-команду на macOS с нативным диалогом Touch ID / пароля."""
    osascript = shutil.which("osascript")
    if not osascript:
        return False, "osascript not found"
    escaped = shell_cmd.replace("\\", "\\\\").replace('"', '\\"')
    try:
        res = subprocess.run(
            [osascript, "-e", f'do shell script "{escaped}" with administrator privileges'],
            capture_output=True, text=True, timeout=120,
        )
        out = (res.stderr or res.stdout or "").strip()
        return res.returncode == 0, out
    except (OSError, subprocess.SubprocessError) as e:
        return False, str(e)


def _atomic_replace_bytes(path: Path, old: bytes, new: bytes, lang: str = "ru") -> int:
    """Заменяет old -> new (одинаковая длина) через временный файл рядом."""
    assert len(old) == len(new)
    use_temp_dir = False
    tmp = path.with_name(f"{path.name}.{os.getpid()}.agy-tmp")
    try:
        try:
            shutil.copy2(path, tmp)
        except PermissionError:
            if sys.platform != "darwin":
                raise PermissionError(_tr(lang, "patch_busy", path=path))
            use_temp_dir = True
            tmp = Path(tempfile.gettempdir()) / f"{path.name}.{os.getpid()}.agy-tmp"
            shutil.copy2(path, tmp)

        try:
            os.chmod(tmp, tmp.stat().st_mode | 0o200)
        except OSError:
            pass

        with open(tmp, "r+b") as f:
            with mmap.mmap(f.fileno(), 0, access=mmap.ACCESS_WRITE) as mm:
                replaced = 0
                pos = 0
                step = len(old)
                while True:
                    pos = mm.find(old, pos)
                    if pos < 0:
                        break
                    mm[pos:pos + step] = new
                    replaced += 1
                    pos += step
                mm.flush()
        if replaced == 0:
            try:
                tmp.unlink()
            except OSError:
                pass
            return 0
        if not use_temp_dir:
            try:
                os.replace(tmp, path)
                return replaced
            except PermissionError as e:
                if sys.platform != "darwin":
                    try:
                        tmp.unlink()
                    except OSError:
                        pass
                    raise PermissionError(_tr(lang, "patch_busy", path=path)) from e

        # macOS fallback: заменить защищённый файл (например в /Applications/*.app) с запросом прав
        import shlex
        ok, err = _macos_run_admin(
            f"chmod u+w {shlex.quote(str(path))} 2>/dev/null || true; "
            f"cp -p {shlex.quote(str(tmp))} {shlex.quote(str(path))} && "
            f"rm -f {shlex.quote(str(tmp))}"
        )
        if ok:
            return replaced
        try:
            if tmp.exists():
                tmp.unlink()
        except OSError:
            pass
        raise PermissionError(err or _tr(lang, "patch_busy", path=path))
    except Exception:
        try:
            if tmp.exists():
                tmp.unlink()
        except OSError:
            pass
        raise


def _ensure_macos_signature(path: Path, lang: str = "ru") -> Optional[str]:
    """На macOS после правки Mach-O подпись становится невалидной; переподписываем ad-hoc."""
    if sys.platform != "darwin":
        return None
    codesign = shutil.which("codesign")
    if not codesign:
        return _tr(lang, "codesign_missing")
    try:
        verify = subprocess.run(
            [codesign, "--verify", "--quiet", str(path)],
            capture_output=True, text=True, timeout=30,
        )
        if verify.returncode == 0:
            return None
        try:
            os.chmod(path, path.stat().st_mode | 0o200)
        except OSError:
            pass
        result = subprocess.run(
            [codesign, "--force", "--sign", "-", str(path)],
            capture_output=True, text=True, timeout=60,
        )
    except (OSError, subprocess.SubprocessError) as e:
        return _tr(lang, "codesign_err", err=e)
    if result.returncode == 0:
        return _tr(lang, "codesign_ok")
    err_all = (result.stderr or result.stdout or "").strip()
    low = err_all.lower()
    if any(k in low for k in ("write permissions", "permission denied", "operation not permitted")):
        import shlex
        ok, admin_err = _macos_run_admin(
            f"chmod u+w {shlex.quote(str(path))} 2>/dev/null || true; "
            f"{shlex.quote(codesign)} --force --sign - {shlex.quote(str(path))}"
        )
        if ok:
            return _tr(lang, "codesign_ok")
        if admin_err:
            err_all = admin_err
    lines = err_all.splitlines()
    detail = f": {lines[-1]}" if lines else ""
    return _tr(lang, "codesign_fail", detail=detail)


def patch_target(target: Target, undo: bool = False, lang: str = "ru") -> tuple[bool, str]:
    """Возвращает (изменено, сообщение)."""
    info = inspect_binary(target.resolved)
    state = info["state"]
    if state != "patched" and state != "unpatched":
        if state == "missing":
            return False, _tr(lang, "patch_missing")
        if state == "not_binary":
            return False, _tr(lang, "patch_not_binary")
        if state == "mixed":
            return False, _tr(lang, "patch_mixed")
        if state == "unknown":
            return False, _tr(lang, "patch_unknown")
        return False, _tr(lang, "patch_read_err", err=info.get("error", state))

    if not undo:
        if state == "patched":
            note = _ensure_macos_signature(target.resolved, lang=lang)
            return False, _tr(lang, "patch_already") + (f"; {note}" if note else "")
        old, new = FIELD_FROM, FIELD_TO
        done_key = "patch_done"
    else:
        if state == "unpatched":
            return False, _tr(lang, "patch_clean")
        old, new = FIELD_TO, FIELD_FROM
        done_key = "patch_undone"

    try:
        n = _atomic_replace_bytes(target.resolved, old, new, lang=lang)
    except PermissionError:
        raise
    except OSError as e:
        return False, _tr(lang, "patch_write_err", err=e)
    if n == 0:
        return False, _tr(lang, "patch_nothing")
    note = _ensure_macos_signature(target.resolved, lang=lang)
    return True, _tr(lang, done_key, n=n) + (f"; {note}" if note else "")


# ---------------------------------------------------------------------------
# Запуск
# ---------------------------------------------------------------------------

def resolve_proxy(args) -> tuple[Optional[str], str]:
    """Возвращает (URL прокси или None, пояснение)."""
    if getattr(args, "no_proxy", False):
        return None, "--no-proxy"
    explicit = getattr(args, "proxy", None)
    if explicit:
        return _normalize_proxy_url(explicit), "--proxy"
    env = os.environ.get("AGY_UNLOCK_PROXY")
    if env:
        return _normalize_proxy_url(env), "переменная AGY_UNLOCK_PROXY"

    saved = load_settings()
    cli_host = getattr(args, "proxy_host", None)
    cli_port = getattr(args, "port", None)
    cli_mode = getattr(args, "proxy_mode", None)
    host = cli_host or saved["proxy_host"]
    port = int(cli_port) if cli_port else saved["proxy_port"]
    # Если порт/хост заданы в командной строке, режим по умолчанию — auto.
    mode = cli_mode or ("auto" if (cli_host or cli_port) else saved["proxy_mode"])
    return resolve_proxy_settings(host, port, mode)


def _merge_no_proxy(old: Optional[str]) -> str:
    parts = [p.strip() for p in (old or "").split(",") if p.strip()]
    for item in NO_PROXY_VALUE.split(","):
        if item not in parts:
            parts.append(item)
    return ",".join(parts)


def make_env(proxy: Optional[str]) -> dict[str, str]:
    env = {
        k: v for k, v in os.environ.items()
        if not k.startswith(("_MEI", "_PYI")) and k not in ("TCL_LIBRARY", "TK_LIBRARY")
    }
    if proxy:
        for key in ("AG_LS_PROXY", "HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy"):
            env[key] = proxy
        no = _merge_no_proxy(env.get("NO_PROXY") or env.get("no_proxy"))
        env["NO_PROXY"] = no
        env["no_proxy"] = no
    else:
        # Прямой запуск: чистим старые прокси-переменные (в т.ч. AG_LS_PROXY от AI Unlocker),
        # чтобы клиент шёл через VPN/TUN или напрямую.
        for key in PROXY_ENV_KEYS:
            env.pop(key, None)
    return env


def ensure_tree_patched(targets: list[Target]) -> None:
    for t in targets:
        changed, msg = patch_target(t, undo=False)
        print(f"  {t.label}: {msg}")


def run_client(args, kind: Optional[str], extra: list[str]) -> int:
    targets = discover_targets(args.antigravity_dir, args.language_server, args.agy)
    if kind is None:
        kind = "desktop" if sys.platform == "win32" else "cli"

    proxy, why = resolve_proxy(args)
    env = make_env(proxy)
    if proxy:
        print(f"Прокси: {proxy} ({why})")
    else:
        print(f"Прокси: не используется, напрямую ({why})")

    if kind == "desktop":
        if sys.platform == "darwin":
            exe = find_desktop_exe(args.antigravity_dir)
        else:
            exe = find_desktop_exe(args.antigravity_dir)
        if not exe:
            print("Ошибка: Antigravity не найден. Укажи --antigravity-dir.", file=sys.stderr)
            return 1
        ls_targets = [t for t in targets if t.kind == "language_server"]
        if not ls_targets:
            print("Ошибка: language_server не найден. Укажи --language-server.", file=sys.stderr)
            return 1
        print("Патчу перед запуском:")
        ensure_tree_patched(ls_targets)
        print(f"Запускаю: {exe}", flush=True)
        subprocess.Popen([str(exe)], env=env, cwd=str(exe.parent))
        return 0

    # CLI
    cli_targets = [t for t in targets if t.kind == "agy"]
    if not cli_targets:
        print("Ошибка: agy не найден. Укажи --agy /path/to/agy.", file=sys.stderr)
        return 1
    agy = cli_targets[0]
    print("Патчу перед запуском:")
    ensure_tree_patched([agy])
    print(f"Запускаю: {agy.path}" + (f" {' '.join(extra)}" if extra else ""), flush=True)
    try:
        return subprocess.call([str(agy.path)] + extra, env=env)
    except OSError as e:
        print(f"Ошибка запуска: {e}", file=sys.stderr)
        return 1


# ---------------------------------------------------------------------------
# Вывод статуса
# ---------------------------------------------------------------------------

STATE_RU = {
    "patched": "пропатчен",
    "unpatched": "не пропатчен",
    "mixed": "смешанное состояние",
    "unknown": "не найдено поле ineligible",
    "not_binary": "не бинарник",
    "missing": "не найден",
    "error": "ошибка",
}


def print_status(targets: list[Target], as_json: bool = False, show_desktop: bool = True) -> int:
    rows = []
    for t in targets:
        info = inspect_binary(t.resolved)
        rows.append({
            "kind": t.kind,
            "label": t.label,
            "path": str(t.path),
            "resolved": str(t.resolved),
            "state": info["state"],
            "state_ru": STATE_RU.get(info["state"], info["state"]),
            "ineligible": info["from"],
            "inexigible": info["to"],
        })
    if as_json:
        print(json.dumps(rows, ensure_ascii=False, indent=2))
        return 0
    if not rows:
        print("Ничего не найдено. Укажи пути вручную: --antigravity-dir / --language-server / --agy")
        return 1
    print("Найденные цели:")
    for r in rows:
        extra = ""
        if r["state"] in ("patched", "unpatched", "mixed"):
            extra = f"  (ineligible={r['ineligible']}, inexigible={r['inexigible']})"
        print(f"  [{r['state_ru']}] {r['kind']}: {r['path']}{extra}")
        if r["resolved"] != r["path"]:
            print(f"      -> {r['resolved']}")
    if show_desktop:
        desktop = find_desktop_exe()
        if desktop:
            print(f"  [desktop] {desktop}")
        for ext in find_vscode_extensions():
            print(f"  [vs code extension] {ext.name} (использует agy.exe из ~/.gemini/bin)")
    return 0


# ---------------------------------------------------------------------------
# Автопатч после автообновлений (systemd.path / cron / launchd / schtasks)
# ---------------------------------------------------------------------------

AUTOPATCH_UNIT = "agy-unlock-autopatch"
AUTOPATCH_CRON_TAG = "# agy-unlock-autopatch"
AUTOPATCH_LAUNCHD_LABEL = "dev.agyunlock.autopatch"
AUTOPATCH_WIN_TASK = "AgyUnlockAutoPatch"


def _self_command() -> list[str]:
    if getattr(sys, "frozen", False):
        return [str(Path(sys.executable).resolve())]
    return [str(Path(sys.executable).resolve()), str(Path(__file__).resolve())]


def _shell_join(parts: list[str]) -> str:
    import shlex
    return " ".join(shlex.quote(p) for p in parts)


def _systemd_user_dir() -> Path:
    xdg = os.environ.get("XDG_CONFIG_HOME")
    base = Path(xdg) if xdg else (Path.home() / ".config")
    return base / "systemd" / "user"


def _systemctl_user_env() -> dict[str, str]:
    env = dict(os.environ)
    if hasattr(os, "getuid"):
        uid = os.getuid()
        runtime = Path(f"/run/user/{uid}")
        if runtime.is_dir():
            env.setdefault("XDG_RUNTIME_DIR", str(runtime))
            bus = runtime / "bus"
            if bus.exists():
                env.setdefault("DBUS_SESSION_BUS_ADDRESS", f"unix:path={bus}")
    return env


def _run_systemctl_user(*cmd: str) -> tuple[bool, str]:
    if not shutil.which("systemctl"):
        return False, "systemctl not found"
    try:
        res = subprocess.run(
            ["systemctl", "--user", *cmd],
            capture_output=True,
            text=True,
            timeout=10,
            env=_systemctl_user_env(),
        )
        out = (res.stdout or res.stderr or "").strip()
        return res.returncode == 0, out
    except Exception as e:
        return False, str(e)


def _crontab_read() -> Optional[str]:
    if not shutil.which("crontab"):
        return None
    try:
        res = subprocess.run(["crontab", "-l"], capture_output=True, text=True, timeout=10)
        if res.returncode == 0:
            return res.stdout
        if "no crontab" in (res.stderr or "").lower():
            return ""
        return None
    except Exception:
        return None


def _crontab_write(content: str) -> bool:
    if not shutil.which("crontab"):
        return False
    try:
        res = subprocess.run(["crontab", "-"], input=content, text=True, capture_output=True, timeout=10)
        return res.returncode == 0
    except Exception:
        return False


def autopatch_status() -> tuple[bool, str]:
    """Возвращает (enabled, backend_description)."""
    if sys.platform.startswith("linux"):
        unit_dir = _systemd_user_dir()
        path_unit = unit_dir / f"{AUTOPATCH_UNIT}.path"
        if path_unit.is_file():
            ok, out = _run_systemctl_user("is-enabled", f"{AUTOPATCH_UNIT}.path")
            if ok and "enabled" in out:
                return True, "systemd.path"
        cron = _crontab_read()
        if cron and AUTOPATCH_CRON_TAG in cron:
            return True, "cron (10m)"
        return False, "off"

    if sys.platform == "darwin":
        plist = Path.home() / "Library" / "LaunchAgents" / f"{AUTOPATCH_LAUNCHD_LABEL}.plist"
        if plist.is_file():
            return True, "launchd"
        return False, "off"

    if sys.platform == "win32":
        try:
            res = subprocess.run(
                ["schtasks", "/Query", "/TN", AUTOPATCH_WIN_TASK],
                capture_output=True,
                text=True,
                timeout=10,
            )
            if res.returncode == 0:
                return True, "Task Scheduler (15m)"
        except Exception:
            pass
        return False, "off"

    return False, "unsupported"


def autopatch_enable(targets: list[Target], lang: str = "ru") -> tuple[bool, str]:
    cmd = _self_command() + ["patch"]

    if sys.platform.startswith("linux"):
        watch_paths = sorted({str(t.resolved) for t in targets})
        if watch_paths:
            unit_dir = _systemd_user_dir()
            unit_dir.mkdir(parents=True, exist_ok=True)
            path_unit = unit_dir / f"{AUTOPATCH_UNIT}.path"
            svc_unit = unit_dir / f"{AUTOPATCH_UNIT}.service"

            path_lines = [
                "[Unit]",
                "Description=Agy Unlock auto-patch watcher",
                "",
                "[Path]",
                *[f"PathChanged={p}" for p in watch_paths],
                f"Unit={AUTOPATCH_UNIT}.service",
                "",
                "[Install]",
                "WantedBy=default.target",
                "",
            ]
            svc_lines = [
                "[Unit]",
                "Description=Agy Unlock auto-patch runner",
                "",
                "[Service]",
                "Type=oneshot",
                f"ExecStart={_shell_join(cmd)}",
                "",
            ]
            path_unit.write_text("\n".join(path_lines), encoding="utf-8")
            svc_unit.write_text("\n".join(svc_lines), encoding="utf-8")

            ok_reload, _ = _run_systemctl_user("daemon-reload")
            ok_enable, _ = _run_systemctl_user("enable", "--now", f"{AUTOPATCH_UNIT}.path")
            if ok_reload and ok_enable:
                # Убираем возможный старый cron-дубликат
                cron = _crontab_read()
                if cron and AUTOPATCH_CRON_TAG in cron:
                    lines = [ln for ln in cron.splitlines() if AUTOPATCH_CRON_TAG not in ln]
                    _crontab_write(("\n".join(lines) + "\n") if lines else "")
                return True, f"systemd.path ({len(watch_paths)} target(s))"
            # Если systemd --user недоступен (например sudo -iu без D-Bus), чистим файлы и падаем в cron
            path_unit.unlink(missing_ok=True)
            svc_unit.unlink(missing_ok=True)

        cron = _crontab_read()
        if cron is None:
            return False, "Neither systemd --user nor crontab is available"
        lines = [ln for ln in cron.splitlines() if AUTOPATCH_CRON_TAG not in ln]
        lines.append(f"*/10 * * * * {_shell_join(cmd)} >/dev/null 2>&1 {AUTOPATCH_CRON_TAG}")
        if _crontab_write("\n".join(lines) + "\n"):
            return True, "cron (every 10 min)"
        return False, "Failed to update crontab"

    if sys.platform == "darwin":
        import plistlib
        watch_paths = sorted({str(t.resolved) for t in targets})
        if not watch_paths:
            return False, _tr(lang, "ap_no_targets")
        agents_dir = Path.home() / "Library" / "LaunchAgents"
        agents_dir.mkdir(parents=True, exist_ok=True)
        plist_path = agents_dir / f"{AUTOPATCH_LAUNCHD_LABEL}.plist"
        data = {
            "Label": AUTOPATCH_LAUNCHD_LABEL,
            "ProgramArguments": cmd,
            "WatchPaths": watch_paths,
            "RunAtLoad": True,
        }
        plist_path.write_bytes(plistlib.dumps(data))
        subprocess.run(["launchctl", "unload", str(plist_path)], capture_output=True, timeout=10)
        res = subprocess.run(["launchctl", "load", str(plist_path)], capture_output=True, text=True, timeout=10)
        if res.returncode == 0:
            return True, f"launchd ({len(watch_paths)} target(s))"
        return False, (res.stderr or res.stdout or "launchctl load failed").strip()

    if sys.platform == "win32":
        tr_cmd = subprocess.list2cmdline(cmd)
        res = subprocess.run(
            [
                "schtasks", "/Create", "/F",
                "/SC", "MINUTE", "/MO", "15",
                "/TN", AUTOPATCH_WIN_TASK,
                "/TR", tr_cmd,
            ],
            capture_output=True,
            text=True,
            timeout=15,
        )
        if res.returncode == 0:
            return True, "Task Scheduler (every 15 min)"
        return False, (res.stderr or res.stdout or "schtasks failed").strip()

    return False, "Unsupported platform"


def autopatch_disable(lang: str = "ru") -> tuple[bool, str]:
    removed: list[str] = []

    if sys.platform.startswith("linux"):
        _run_systemctl_user("disable", "--now", f"{AUTOPATCH_UNIT}.path")
        unit_dir = _systemd_user_dir()
        for name in (f"{AUTOPATCH_UNIT}.path", f"{AUTOPATCH_UNIT}.service"):
            p = unit_dir / name
            if p.exists():
                p.unlink(missing_ok=True)
                removed.append(name)
        _run_systemctl_user("daemon-reload")

        cron = _crontab_read()
        if cron and AUTOPATCH_CRON_TAG in cron:
            lines = [ln for ln in cron.splitlines() if AUTOPATCH_CRON_TAG not in ln]
            if _crontab_write(("\n".join(lines) + "\n") if lines else ""):
                removed.append("cron")
        return True, _tr(lang, "ap_removed", items=", ".join(removed)) if removed else _tr(lang, "ap_already_off")

    if sys.platform == "darwin":
        plist_path = Path.home() / "Library" / "LaunchAgents" / f"{AUTOPATCH_LAUNCHD_LABEL}.plist"
        if plist_path.exists():
            subprocess.run(["launchctl", "unload", str(plist_path)], capture_output=True, timeout=10)
            plist_path.unlink(missing_ok=True)
            return True, _tr(lang, "ap_removed", items="launchd")
        return True, _tr(lang, "ap_already_off")

    if sys.platform == "win32":
        res = subprocess.run(
            ["schtasks", "/Delete", "/F", "/TN", AUTOPATCH_WIN_TASK],
            capture_output=True,
            text=True,
            timeout=15,
        )
        if res.returncode == 0:
            return True, _tr(lang, "ap_removed", items="Task Scheduler")
        return True, _tr(lang, "ap_already_off")

    return False, _tr(lang, "ap_unsupported")


# ---------------------------------------------------------------------------
# Самообновление Agy Unlock (GitHub Releases)
# ---------------------------------------------------------------------------

def _parse_semver(ver: str) -> tuple[int, ...]:
    cleaned = ver.strip().lstrip("vV").split("-", 1)[0]
    parts = []
    for p in cleaned.split("."):
        try:
            parts.append(int(p))
        except ValueError:
            parts.append(0)
    return tuple(parts) or (0,)


def _ssl_context() -> ssl.SSLContext:
    ca_candidates = [
        os.environ.get("SSL_CERT_FILE"),
        "/etc/ssl/cert.pem",
        "/etc/ssl/certs/ca-certificates.crt",
        "/opt/homebrew/etc/openssl@3/cert.pem",
        "/usr/local/etc/openssl/cert.pem",
    ]
    ctx = ssl.create_default_context()
    for path in ca_candidates:
        if path and os.path.isfile(path):
            try:
                ctx.load_verify_locations(cafile=path)
                break
            except Exception:
                pass
    return ctx


def _active_update_proxy() -> Optional[str]:
    try:
        s = load_settings()
        proxy, _ = resolve_proxy_settings(s["proxy_host"], int(s["proxy_port"]), s["proxy_mode"])
        return proxy
    except Exception:
        return None


def _http_get_bytes(url: str, headers: dict[str, str], timeout: float = 30.0) -> bytes:
    import urllib.request
    proxy = _active_update_proxy()
    handlers: list[urllib.request.BaseHandler] = [
        urllib.request.HTTPSHandler(context=_ssl_context()),
    ]
    if proxy:
        handlers.append(urllib.request.ProxyHandler({"http": proxy, "https": proxy}))
    opener = urllib.request.build_opener(*handlers)
    req = urllib.request.Request(url, headers=headers)
    try:
        with opener.open(req, timeout=timeout) as resp:
            return resp.read()
    except Exception as e:
        curl_bin = shutil.which("curl")
        if curl_bin and ("CERTIFICATE_VERIFY_FAILED" in str(e) or sys.platform == "darwin"):
            cmd = [curl_bin, "-fsSL", "--max-time", str(int(max(5, timeout)))]
            if proxy:
                cmd.extend(["--proxy", proxy])
            for k, v in headers.items():
                cmd.extend(["-H", f"{k}: {v}"])
            cmd.append(url)
            res = subprocess.run(cmd, capture_output=True, timeout=timeout + 5)
            if res.returncode == 0:
                return res.stdout
            err_txt = res.stderr.decode("utf-8", errors="replace").strip()
            raise OSError(err_txt or str(e))
        raise


def _download_to_file(url: str, dest: Path, timeout: float = 30.0) -> None:
    data = _http_get_bytes(url, {"User-Agent": f"AgyUnlock/{APP_VERSION}"}, timeout=timeout)
    dest.write_bytes(data)


def fetch_latest_release(timeout: float = 10.0) -> tuple[Optional[str], list[dict], Optional[str]]:
    url = f"https://api.github.com/repos/{GITHUB_REPO}/releases/latest"
    headers = {
        "User-Agent": f"AgyUnlock/{APP_VERSION}",
        "Accept": "application/vnd.github+json",
    }
    try:
        raw = _http_get_bytes(url, headers, timeout=timeout)
        payload = json.loads(raw.decode("utf-8", errors="replace"))
        tag = str(payload.get("tag_name") or "").strip()
        assets = payload.get("assets") if isinstance(payload.get("assets"), list) else []
        if not tag:
            return None, [], "empty tag_name"
        return tag, assets, None
    except Exception as e:
        return None, [], str(e)


def self_update(on_status=None, lang: str = "ru") -> tuple[bool, bool, str]:
    """Проверяет и устанавливает новую версию Agy Unlock.

    Возвращает (updated, should_exit_for_restart, message).
    """
    def notify(msg: str) -> None:
        if on_status:
            try:
                on_status(msg)
            except Exception:
                pass

    notify(_tr(lang, "upd_checking"))
    tag, assets, err = fetch_latest_release()
    if err or not tag:
        return False, False, _tr(lang, "upd_check_fail", err=err or "unknown error")

    if _parse_semver(tag) <= _parse_semver(APP_VERSION):
        return False, False, _tr(lang, "upd_latest", ver=APP_VERSION)

    is_frozen = bool(getattr(sys, "frozen", False))
    cur_path = Path(sys.executable if is_frozen else __file__).resolve()

    def _find_asset(suffix: str) -> Optional[str]:
        for a in assets:
            name = str(a.get("name") or "")
            if name.endswith(suffix):
                return str(a.get("browser_download_url") or "")
        return None

    try:
        if not is_frozen:
            raw_url = f"https://raw.githubusercontent.com/{GITHUB_REPO}/{tag}/agy_unlock.py"
            notify(_tr(lang, "upd_downloading", tag=tag, kind="agy_unlock.py"))
            tmp = cur_path.with_name(cur_path.name + ".update.tmp")
            _download_to_file(raw_url, tmp)
            if sys.platform != "win32":
                os.chmod(tmp, cur_path.stat().st_mode | 0o111)
            os.replace(tmp, cur_path)
            return True, True, _tr(lang, "upd_done", tag=tag, path=cur_path)

        if sys.platform.startswith("linux"):
            asset_url = _find_asset("-linux-x64")
            tmp = cur_path.with_name(cur_path.name + ".update.tmp")
            installed = False
            if asset_url:
                notify(_tr(lang, "upd_downloading", tag=tag, kind="linux-x64"))
                _download_to_file(asset_url, tmp, timeout=60.0)
                os.chmod(tmp, 0o755)
                probe = subprocess.run([str(tmp), "--help"], capture_output=True, timeout=10)
                if probe.returncode == 0:
                    os.replace(tmp, cur_path)
                    installed = True
                else:
                    tmp.unlink(missing_ok=True)
            if not installed:
                raw_url = f"https://raw.githubusercontent.com/{GITHUB_REPO}/{tag}/agy_unlock.py"
                notify(_tr(lang, "upd_downloading", tag=tag, kind="agy_unlock.py"))
                _download_to_file(raw_url, tmp)
                os.chmod(tmp, 0o755)
                os.replace(tmp, cur_path)
            return True, True, _tr(lang, "upd_done", tag=tag, path=cur_path)

        if sys.platform == "win32":
            asset_url = _find_asset("-win64.exe")
            if not asset_url:
                return False, False, _tr(lang, "upd_no_asset", plat="Windows", tag=tag)
            notify(_tr(lang, "upd_downloading", tag=tag, kind="win64.exe"))
            new_exe = cur_path.with_name(cur_path.name + ".new")
            _download_to_file(asset_url, new_exe, timeout=60.0)
            bat = cur_path.with_name("agy_unlock_update.cmd")
            bat.write_text(
                "@echo off\r\n"
                "setlocal\r\n"
                "for /l %%i in (1,1,20) do (\r\n"
                f'  move /y "{new_exe}" "{cur_path}" >nul 2>&1 && goto :ok\r\n'
                "  ping -n 2 127.0.0.1 >nul\r\n"
                ")\r\n"
                ":ok\r\n"
                f'start "" "{cur_path}"\r\n'
                'del "%~f0"\r\n',
                encoding="utf-8",
            )
            clean_env = {
                k: v for k, v in os.environ.items()
                if not k.startswith(("_MEI", "_PYI")) and k not in ("TCL_LIBRARY", "TK_LIBRARY")
            }
            flags = (
                getattr(subprocess, "CREATE_NO_WINDOW", 0)
                | getattr(subprocess, "DETACHED_PROCESS", 0)
                | getattr(subprocess, "CREATE_NEW_PROCESS_GROUP", 0)
            )
            subprocess.Popen(
                ["cmd", "/c", str(bat)],
                cwd=str(cur_path.parent),
                env=clean_env,
                close_fds=True,
                creationflags=flags,
            )
            return True, True, _tr(lang, "upd_restarting", tag=tag)

        if sys.platform == "darwin":
            import platform as _plat
            arch = "arm64" if _plat.machine().lower() in ("arm64", "aarch64") else "x64"
            asset_url = _find_asset(f"-macos-{arch}.zip")
            if not asset_url:
                return False, False, _tr(lang, "upd_no_asset", plat=f"macOS {arch}", tag=tag)
            notify(_tr(lang, "upd_downloading", tag=tag, kind=f"macos-{arch}.zip"))
            zip_tmp = Path(tempfile.gettempdir()) / f"AgyUnlock-{tag}.zip"
            _download_to_file(asset_url, zip_tmp, timeout=60.0)
            app_bundle = next((p for p in cur_path.parents if p.suffix == ".app"), None)
            dest_dir = app_bundle.parent if app_bundle else Path("/Applications")
            subprocess.run(["ditto", "-xk", str(zip_tmp), str(dest_dir)], check=True, timeout=60)
            zip_tmp.unlink(missing_ok=True)
            app_path = dest_dir / "AgyUnlock.app"
            subprocess.run(["xattr", "-dr", "com.apple.quarantine", str(app_path)], capture_output=True, timeout=15)
            subprocess.Popen(["open", "-n", str(app_path)])
            return True, True, _tr(lang, "upd_restarting", tag=tag)

        return False, False, _tr(lang, "upd_unsupported", plat=sys.platform)
    except Exception as e:
        return False, False, _tr(lang, "upd_fail", err=e)


# ---------------------------------------------------------------------------
# GUI (tkinter — строгий тёмный интерфейс без внешних зависимостей)
# ---------------------------------------------------------------------------

def _enable_dpi_awareness() -> None:
    if sys.platform != "win32":
        return
    try:
        import ctypes
        ctypes.windll.shcore.SetProcessDpiAwareness(1)
    except Exception:
        try:
            import ctypes
            ctypes.windll.user32.SetProcessDPIAware()
        except Exception:
            pass


def _can_start_gui() -> bool:
    if sys.platform not in ("win32", "darwin"):
        if not (os.environ.get("DISPLAY") or os.environ.get("WAYLAND_DISPLAY")):
            return False
    try:
        import tkinter  # noqa: F401
        return True
    except Exception:
        return False


THEMES: dict[str, dict[str, str]] = {
    "dark": {
        "BG": "#0c0f14",
        "CARD": "#161b25",
        "CARD_ALT": "#0b0e14",
        "BORDER": "#28303e",
        "FG": "#ecf2fa",
        "MUTED": "#8c96a8",
        "INPUT_BG": "#0c0f16",
        "ACCENT": "#2d5a88",
        "ACCENT_HOVER": "#386fa6",
        "GREEN": "#235235",
        "GREEN_HOVER": "#2b6441",
        "GREEN_BG": "#16261d",
        "GREEN_TEXT": "#6bb886",
        "AMBER_BG": "#2b2313",
        "AMBER_TEXT": "#fbbf24",
        "RED_BG": "#2f1b20",
        "RED_TEXT": "#fca5a5",
        "BLUE_BG": "#172638",
        "BLUE_TEXT": "#93c5fd",
        "BTN_BG": "#1e2532",
        "BTN_HOVER": "#2a3344",
        "CLIENT_FG": "#cbd5e1",
    },
    "light": {
        "BG": "#eef2f7",
        "CARD": "#ffffff",
        "CARD_ALT": "#f6f8fb",
        "BORDER": "#cbd5e1",
        "FG": "#0f172a",
        "MUTED": "#526075",
        "INPUT_BG": "#ffffff",
        "ACCENT": "#3b76b8",
        "ACCENT_HOVER": "#2f64a0",
        "GREEN": "#277d4b",
        "GREEN_HOVER": "#20693e",
        "GREEN_BG": "#e6f4ec",
        "GREEN_TEXT": "#1f7a44",
        "AMBER_BG": "#fef6e0",
        "AMBER_TEXT": "#d97706",
        "RED_BG": "#fdecec",
        "RED_TEXT": "#b91c1c",
        "BLUE_BG": "#e8f1fb",
        "BLUE_TEXT": "#0369a1",
        "BTN_BG": "#ffffff",
        "BTN_HOVER": "#f1f5f9",
        "CLIENT_FG": "#1e293b",
    },
}

LANG_LABELS: dict[str, str] = {
    "ru": "Русский",
    "en": "English",
    "fa": "فارسی",
    "zh-Hans": "简体中文",
    "zh-Hant": "繁體中文",
}

I18N: dict[str, dict[str, str]] = {
    "ru": {
        "subtitle": "Локальный патч (ineligible → inexigible) и запуск с прокси",
        "targets_title": "ОБНАРУЖЕННЫЕ ЦЕЛИ",
        "proxy_title": "ПРОКСИ (XRAY / HTTP MIXED)",
        "host": "Хост:",
        "port": "Порт:",
        "mode_auto": "Авто (порт / система / VPN)",
        "mode_on": "Всегда использовать",
        "mode_off": "Без прокси",
        "log_title": "ЖУРНАЛ",
        "clear": "Очистить",
        "copy": "Копировать",
        "copied": "Скопировано",
        "btn_launch": "Запустить Antigravity",
        "btn_patch": "Пропатчить",
        "btn_unpatch": "Откатить",
        "btn_refresh": "Обновить",
        "btn_check": "Проверить порт",
        "btn_save": "Сохранить",
        "btn_update_app": "Обновить Agy Unlock",
        "theme_to_light": "Светлая",
        "theme_to_dark": "Тёмная",
        "settings_footer": "Настройки: {path}",
        "no_targets": "Цели не найдены. Проверь установку Antigravity / Agy CLI.",
        "st_patched": "ПРОПАТЧЕН",
        "st_unpatched": "НЕ ПРОПАТЧЕН",
        "st_mixed": "СМЕШАННОЕ",
        "st_unknown": "НЕ НАЙДЕНО ПОЛЕ",
        "st_not_binary": "НЕ БИНАРНИК",
        "st_missing": "НЕ НАЙДЕН",
        "st_error": "ОШИБКА",
        "st_ready": "ГОТОВ",
        "st_need_patch": "НУЖЕН ПАТЧ",
        "st_found": "НАЙДЕН",
        "st_unknown_short": "НЕИЗВЕСТНО",
        "st_agy_missing": "AGY НЕ НАЙДЕН",
        "now": "Сейчас: {text}",
        "direct": "напрямую ({why})",
        "err_settings": "Ошибка настроек: {err}",
        "err_generic": "Ошибка: {err}",
        "err_host_empty": "Хост прокси не может быть пустым",
        "err_port_range": "Порт должен быть числом 1..65535",
        "port_checking": "Проверка пинга: {url}...",
        "port_open": "Порт открыт: {url} ({ms} мс)",
        "port_no_vpn": "Порт открыт, но нет ответа через прокси: {url}",
        "port_closed": "Порт закрыт: {host}:{port}",
        "log_port_open": "Проверка порта: {url} — пинг {ms} мс",
        "log_port_no_vpn": "Проверка порта: {url} — порт открыт, но прокси не отвечает ({err})",
        "log_port_closed": "Проверка порта: {host}:{port} — закрыт",
        "log_saved": "Настройки сохранены: {path}",
        "log_not_saved": "Настройки не сохранены: {err}",
        "log_refreshed": "Обновлено: найдено целей — {n}",
        "log_patch_hdr": "--- патч ---",
        "log_unpatch_hdr": "--- откат ---",
        "log_launch_hdr": "--- запуск Antigravity ---",
        "log_no_targets": "Цели не найдены.",
        "log_ag_missing": "Antigravity не найден",
        "log_ls_missing": "language_server не найден",
        "log_launched": "Запущено: {exe}",
        "log_proxy": "Прокси: {proxy}",
        "log_proxy_direct": "не используется, напрямую",
        "log_launch_err": "Ошибка запуска: {err}",
        "log_err": "{label}: ОШИБКА: {err}",
        "proxy_why_off": "режим настроек: без прокси",
        "proxy_why_on_open": "режим настроек: всегда использовать (порт открыт)",
        "proxy_why_on_closed": "режим настроек: всегда использовать (внимание: порт закрыт)",
        "proxy_why_auto_local": "режим auto: локальный прокси {host}:{port} открыт",
        "proxy_why_auto_env": "режим auto: прокси из переменных окружения",
        "proxy_why_auto_sys": "режим auto: системный прокси ОС",
        "proxy_why_auto_direct": "режим auto: прокси не найден — напрямую (VPN/TUN или ошибка региона)",
        "patch_busy": "Файл занят: {path}. Закрой Antigravity / agy и повтори.",
        "patch_missing": "файл не найден",
        "patch_not_binary": "не бинарник (скрипт/обёртка?) — пропускаю",
        "patch_mixed": "смешанное состояние: есть и ineligible, и inexigible — не трогаю",
        "patch_unknown": "не найдено поле ineligible — другая версия? не трогаю",
        "patch_read_err": "ошибка чтения: {err}",
        "patch_write_err": "ошибка записи: {err}",
        "patch_already": "уже пропатчен",
        "patch_clean": "уже чистый",
        "patch_nothing": "нечего заменять",
        "patch_done": "пропатчен (замен: {n})",
        "patch_undone": "откачен (замен: {n})",
        "codesign_missing": "codesign не найден — бинарник может не запуститься (нужны Xcode CLI Tools)",
        "codesign_err": "ошибка codesign: {err}",
        "codesign_ok": "подпись обновлена (ad-hoc)",
        "codesign_fail": "codesign не смог переподписать{detail}",
        "upd_checking": "Проверка обновлений на GitHub Releases...",
        "upd_check_fail": "Ошибка проверки обновлений: {err}",
        "upd_latest": "Уже установлена последняя версия (v{ver})",
        "upd_downloading": "Скачивание {tag} ({kind})...",
        "upd_done": "Обновлено до {tag} ({path})",
        "upd_restarting": "Обновление до {tag} — перезапуск...",
        "upd_no_asset": "Сборка для {plat} не найдена в релизе {tag}",
        "upd_unsupported": "Самообновление не поддерживается на {plat}",
        "upd_fail": "Ошибка обновления: {err}",
        "upd_in_progress": "Обновление уже выполняется...",
        "ap_btn_on": "Автопатч: ВКЛ ({desc})",
        "ap_btn_off": "Автопатч: ВЫКЛ",
        "ap_log_on": "Автопатч включён ({desc})",
        "ap_log_off": "Автопатч выключен ({desc})",
        "ap_log_err": "Ошибка автопатча: {desc}",
        "ap_already_off": "уже выключен",
        "ap_removed": "удалено: {items}",
        "ap_no_targets": "цели не найдены",
        "ap_unsupported": "не поддерживается на этой ОС",
        "tui_menu": "МЕНЮ",
        "tui_mode": "Режим: {mode}",
        "tui_lang": "Язык: {lang}",
        "tui_quit": "Выход (q)",
        "tui_found": "Найдено целей: {n}",
        "tui_saved": "Сохранено: {host}:{port}",
        "tui_footer": "↑/↓: выбор   Enter/Пробел: действие   r: обновить   q: выход",
    },
    "en": {
        "subtitle": "Local patch (ineligible → inexigible) and proxy launcher",
        "targets_title": "DISCOVERED TARGETS",
        "proxy_title": "PROXY (XRAY / HTTP MIXED)",
        "host": "Host:",
        "port": "Port:",
        "mode_auto": "Auto (port / system / VPN)",
        "mode_on": "Always use",
        "mode_off": "No proxy",
        "log_title": "LOG",
        "clear": "Clear",
        "copy": "Copy",
        "copied": "Copied",
        "btn_launch": "Launch Antigravity",
        "btn_patch": "Patch",
        "btn_unpatch": "Unpatch",
        "btn_refresh": "Refresh",
        "btn_check": "Check port",
        "btn_save": "Save",
        "btn_update_app": "Update Agy Unlock",
        "theme_to_light": "Light",
        "theme_to_dark": "Dark",
        "settings_footer": "Settings: {path}",
        "no_targets": "No targets found. Check Antigravity / Agy CLI installation.",
        "st_patched": "PATCHED",
        "st_unpatched": "UNPATCHED",
        "st_mixed": "MIXED",
        "st_unknown": "FIELD NOT FOUND",
        "st_not_binary": "NOT BINARY",
        "st_missing": "MISSING",
        "st_error": "ERROR",
        "st_ready": "READY",
        "st_need_patch": "NEEDS PATCH",
        "st_found": "FOUND",
        "st_unknown_short": "UNKNOWN",
        "st_agy_missing": "AGY MISSING",
        "now": "Active: {text}",
        "direct": "direct ({why})",
        "err_settings": "Settings error: {err}",
        "err_generic": "Error: {err}",
        "err_host_empty": "Proxy host cannot be empty",
        "err_port_range": "Port must be 1..65535",
        "port_checking": "Checking ping: {url}...",
        "port_open": "Port open: {url} ({ms} ms)",
        "port_no_vpn": "Port open, but no upstream response: {url}",
        "port_closed": "Port closed: {host}:{port}",
        "log_port_open": "Port check: {url} — ping {ms} ms",
        "log_port_no_vpn": "Port check: {url} — port open, proxy did not respond ({err})",
        "log_port_closed": "Port check: {host}:{port} — closed",
        "log_saved": "Settings saved: {path}",
        "log_not_saved": "Settings not saved: {err}",
        "log_refreshed": "Refreshed: targets found — {n}",
        "log_patch_hdr": "--- patch ---",
        "log_unpatch_hdr": "--- unpatch ---",
        "log_launch_hdr": "--- launch Antigravity ---",
        "log_no_targets": "No targets found.",
        "log_ag_missing": "Antigravity not found",
        "log_ls_missing": "language_server not found",
        "log_launched": "Launched: {exe}",
        "log_proxy": "Proxy: {proxy}",
        "log_proxy_direct": "direct (no proxy)",
        "log_launch_err": "Launch error: {err}",
        "log_err": "{label}: ERROR: {err}",
        "proxy_why_off": "settings: no proxy",
        "proxy_why_on_open": "settings: always use (port open)",
        "proxy_why_on_closed": "settings: always use (warning: port closed)",
        "proxy_why_auto_local": "auto: local proxy {host}:{port} is open",
        "proxy_why_auto_env": "auto: proxy from environment variables",
        "proxy_why_auto_sys": "auto: OS system proxy",
        "proxy_why_auto_direct": "auto: no proxy found — direct (VPN/TUN or region error)",
        "patch_busy": "File is in use: {path}. Close Antigravity / agy and retry.",
        "patch_missing": "file not found",
        "patch_not_binary": "not a binary (script/wrapper?) — skipping",
        "patch_mixed": "mixed state: both ineligible and inexigible found — skipping",
        "patch_unknown": "field ineligible not found — different version? skipping",
        "patch_read_err": "read error: {err}",
        "patch_write_err": "write error: {err}",
        "patch_already": "already patched",
        "patch_clean": "already clean",
        "patch_nothing": "nothing to replace",
        "patch_done": "patched (replacements: {n})",
        "patch_undone": "reverted (replacements: {n})",
        "codesign_missing": "codesign not found — binary may fail to launch (install Xcode CLI Tools)",
        "codesign_err": "codesign error: {err}",
        "codesign_ok": "re-signed (ad-hoc)",
        "codesign_fail": "codesign failed{detail}",
        "upd_checking": "Checking GitHub Releases...",
        "upd_check_fail": "Update check failed: {err}",
        "upd_latest": "Already up to date (v{ver})",
        "upd_downloading": "Downloading {tag} ({kind})...",
        "upd_done": "Updated to {tag} ({path})",
        "upd_restarting": "Updating to {tag} — restarting...",
        "upd_no_asset": "{plat} build not found in release {tag}",
        "upd_unsupported": "Self-update not supported on {plat}",
        "upd_fail": "Update failed: {err}",
        "upd_in_progress": "Update is already in progress...",
        "ap_btn_on": "Auto-patch: ON ({desc})",
        "ap_btn_off": "Auto-patch: OFF",
        "ap_log_on": "Auto-patch enabled ({desc})",
        "ap_log_off": "Auto-patch disabled ({desc})",
        "ap_log_err": "Auto-patch error: {desc}",
        "ap_already_off": "already disabled",
        "ap_removed": "removed: {items}",
        "ap_no_targets": "no targets found",
        "ap_unsupported": "unsupported platform",
        "tui_menu": "MENU",
        "tui_mode": "Mode: {mode}",
        "tui_lang": "Language: {lang}",
        "tui_quit": "Quit (q)",
        "tui_found": "Targets found: {n}",
        "tui_saved": "Saved: {host}:{port}",
        "tui_footer": "↑/↓: select   Enter/Space: run   r: refresh   q: quit",
    },
    "fa": {
        "subtitle": "پچ محلی (ineligible → inexigible) و اجرا با پروکسی",
        "targets_title": "اهداف شناسایی‌شده",
        "proxy_title": "پروکسی (XRAY / HTTP MIXED)",
        "host": "میزبان:",
        "port": "پورت:",
        "mode_auto": "خودکار (پورت / سیستم / VPN)",
        "mode_on": "همیشه استفاده شود",
        "mode_off": "بدون پروکسی",
        "log_title": "گزارش",
        "clear": "پاک کردن",
        "copy": "کپی",
        "copied": "کپی شد",
        "btn_launch": "اجرای Antigravity",
        "btn_patch": "پچ کردن",
        "btn_unpatch": "بازگردانی",
        "btn_refresh": "بروزرسانی",
        "btn_check": "بررسی پورت",
        "btn_save": "ذخیره",
        "btn_update_app": "بروزرسانی Agy Unlock",
        "theme_to_light": "روشن",
        "theme_to_dark": "تیره",
        "settings_footer": "تنظیمات: {path}",
        "no_targets": "هدفی پیدا نشد. نصب Antigravity / Agy CLI را بررسی کنید.",
        "st_patched": "پچ شده",
        "st_unpatched": "پچ نشده",
        "st_mixed": "ترکیبی",
        "st_unknown": "فیلد یافت نشد",
        "st_not_binary": "باینری نیست",
        "st_missing": "یافت نشد",
        "st_error": "خطا",
        "st_ready": "آماده",
        "st_need_patch": "نیاز به پچ",
        "st_found": "یافت شد",
        "st_unknown_short": "نامشخص",
        "st_agy_missing": "AGY یافت نشد",
        "now": "اکنون: {text}",
        "direct": "مستقیم ({why})",
        "err_settings": "خطای تنظیمات: {err}",
        "err_generic": "خطا: {err}",
        "err_host_empty": "میزبان پروکسی نمی‌تواند خالی باشد",
        "err_port_range": "پورت باید عددی بین 1 تا 65535 باشد",
        "port_checking": "در حال بررسی پینگ: {url}...",
        "port_open": "پورت باز است: {url} ({ms} ms)",
        "port_no_vpn": "پورت باز است، اما پروکسی پاسخ نمی‌دهد: {url}",
        "port_closed": "پورت بسته است: {host}:{port}",
        "log_port_open": "بررسی پورت: {url} — پینگ {ms} ms",
        "log_port_no_vpn": "بررسی پورت: {url} — پورت باز است اما پروکسی پاسخ نداد ({err})",
        "log_port_closed": "بررسی پورت: {host}:{port} — بسته",
        "log_saved": "تنظیمات ذخیره شد: {path}",
        "log_not_saved": "تنظیمات ذخیره نشد: {err}",
        "log_refreshed": "بروزرسانی شد: تعداد اهداف — {n}",
        "log_patch_hdr": "--- پچ ---",
        "log_unpatch_hdr": "--- بازگردانی ---",
        "log_launch_hdr": "--- اجرای Antigravity ---",
        "log_no_targets": "هدفی پیدا نشد.",
        "log_ag_missing": "Antigravity پیدا نشد",
        "log_ls_missing": "language_server پیدا نشد",
        "log_launched": "اجرا شد: {exe}",
        "log_proxy": "پروکسی: {proxy}",
        "log_proxy_direct": "مستقیم (بدون پروکسی)",
        "log_launch_err": "خطای اجرا: {err}",
        "log_err": "{label}: خطا: {err}",
        "proxy_why_off": "تنظیمات: بدون پروکسی",
        "proxy_why_on_open": "تنظیمات: همیشه استفاده شود (پورت باز است)",
        "proxy_why_on_closed": "تنظیمات: همیشه استفاده شود (هشدار: پورت بسته است)",
        "proxy_why_auto_local": "حالت خودکار: پروکسی محلی {host}:{port} باز است",
        "proxy_why_auto_env": "حالت خودکار: پروکسی از متغیرهای محیطی",
        "proxy_why_auto_sys": "حالت خودکار: پروکسی سیستم‌عامل",
        "proxy_why_auto_direct": "حالت خودکار: پروکسی پیدا نشد — مستقیم (VPN/TUN یا خطای منطقه)",
        "patch_busy": "فایل در حال استفاده است: {path}. برنامه Antigravity / agy را ببندید و دوباره تلاش کنید.",
        "patch_missing": "فایل پیدا نشد",
        "patch_not_binary": "فایل باینری نیست — رد شد",
        "patch_mixed": "وضعیت ترکیبی (ineligible و inexigible) — تغییر داده نشد",
        "patch_unknown": "فیلد ineligible پیدا نشد — رد شد",
        "patch_read_err": "خطای خواندن: {err}",
        "patch_write_err": "خطای نوشتن: {err}",
        "patch_already": "قبلاً پچ شده است",
        "patch_clean": "قبلاً اصلی (بدون پچ) است",
        "patch_nothing": "موردی برای جایگزینی نیست",
        "patch_done": "پچ شد (تعداد جایگزینی: {n})",
        "patch_undone": "بازگردانی شد (تعداد جایگزینی: {n})",
        "codesign_missing": "ابزار codesign پیدا نشد (Xcode CLI Tools لازم است)",
        "codesign_err": "خطای codesign: {err}",
        "codesign_ok": "امضای مجدد انجام شد (ad-hoc)",
        "codesign_fail": "امضای مجدد ناموفق بود{detail}",
        "upd_checking": "در حال بررسی GitHub Releases...",
        "upd_check_fail": "خطا در بررسی بروزرسانی: {err}",
        "upd_latest": "نسخه شما به‌روز است (v{ver})",
        "upd_downloading": "در حال دانلود {tag} ({kind})...",
        "upd_done": "به نسخه {tag} بروزرسانی شد ({path})",
        "upd_restarting": "بروزرسانی به {tag} — راه‌اندازی مجدد...",
        "upd_no_asset": "فایل {plat} در نسخه {tag} پیدا نشد",
        "upd_unsupported": "بروزرسانی خودکار در {plat} پشتیبانی نمی‌شود",
        "upd_fail": "خطای بروزرسانی: {err}",
        "upd_in_progress": "بروزرسانی در حال انجام است...",
        "ap_btn_on": "پچ خودکار: روشن ({desc})",
        "ap_btn_off": "پچ خودکار: خاموش",
        "ap_log_on": "پچ خودکار فعال شد ({desc})",
        "ap_log_off": "پچ خودکار غیرفعال شد ({desc})",
        "ap_log_err": "خطای پچ خودکار: {desc}",
        "ap_already_off": "قبلاً غیرفعال است",
        "ap_removed": "حذف شد: {items}",
        "ap_no_targets": "هدفی پیدا نشد",
        "ap_unsupported": "پشتیبانی نمی‌شود",
        "tui_menu": "منو",
        "tui_mode": "حالت: {mode}",
        "tui_lang": "زبان: {lang}",
        "tui_quit": "خروج (q)",
        "tui_found": "تعداد اهداف: {n}",
        "tui_saved": "ذخیره شد: {host}:{port}",
        "tui_footer": "↑/↓: انتخاب   Enter/Space: اجرا   r: بروزرسانی   q: خروج",
    },
    "zh-Hans": {
        "subtitle": "本地补丁 (ineligible → inexigible) 与代理启动器",
        "targets_title": "已发现的目标",
        "proxy_title": "代理设置 (XRAY / HTTP MIXED)",
        "host": "主机:",
        "port": "端口:",
        "mode_auto": "自动 (端口 / 系统 / VPN)",
        "mode_on": "始终使用",
        "mode_off": "不使用代理",
        "log_title": "日志",
        "clear": "清空",
        "copy": "复制",
        "copied": "已复制",
        "btn_launch": "启动 Antigravity",
        "btn_patch": "应用补丁",
        "btn_unpatch": "还原",
        "btn_refresh": "刷新",
        "btn_check": "检测端口",
        "btn_save": "保存",
        "btn_update_app": "更新 Agy Unlock",
        "theme_to_light": "浅色",
        "theme_to_dark": "深色",
        "settings_footer": "配置文件: {path}",
        "no_targets": "未找到目标，请检查 Antigravity / Agy CLI 安装。",
        "st_patched": "已打补丁",
        "st_unpatched": "未打补丁",
        "st_mixed": "混合状态",
        "st_unknown": "未找到字段",
        "st_not_binary": "非二进制",
        "st_missing": "缺失",
        "st_error": "错误",
        "st_ready": "就绪",
        "st_need_patch": "需要补丁",
        "st_found": "已找到",
        "st_unknown_short": "未知",
        "st_agy_missing": "未找到 AGY",
        "now": "当前: {text}",
        "direct": "直连 ({why})",
        "err_settings": "设置错误: {err}",
        "err_generic": "错误: {err}",
        "err_host_empty": "代理主机不能为空",
        "err_port_range": "端口必须是 1..65535 的数字",
        "port_checking": "正在检测延迟: {url}...",
        "port_open": "端口已开启: {url} ({ms} ms)",
        "port_no_vpn": "端口已开启，但代理无响应: {url}",
        "port_closed": "端口未开启: {host}:{port}",
        "log_port_open": "端口检测: {url} — 延迟 {ms} ms",
        "log_port_no_vpn": "端口检测: {url} — 端口已开启，但代理无响应 ({err})",
        "log_port_closed": "端口检测: {host}:{port} — 未开启",
        "log_saved": "设置已保存: {path}",
        "log_not_saved": "设置未保存: {err}",
        "log_refreshed": "已刷新: 发现目标数 — {n}",
        "log_patch_hdr": "--- 应用补丁 ---",
        "log_unpatch_hdr": "--- 还原 ---",
        "log_launch_hdr": "--- 启动 Antigravity ---",
        "log_no_targets": "未找到目标。",
        "log_ag_missing": "未找到 Antigravity",
        "log_ls_missing": "未找到 language_server",
        "log_launched": "已启动: {exe}",
        "log_proxy": "代理: {proxy}",
        "log_proxy_direct": "直连（不使用代理）",
        "log_launch_err": "启动错误: {err}",
        "log_err": "{label}: 错误: {err}",
        "proxy_why_off": "设置：不使用代理",
        "proxy_why_on_open": "设置：始终使用（端口已开放）",
        "proxy_why_on_closed": "设置：始终使用（警告：端口未开放）",
        "proxy_why_auto_local": "自动模式：本地代理 {host}:{port} 已开放",
        "proxy_why_auto_env": "自动模式：使用环境变量代理",
        "proxy_why_auto_sys": "自动模式：使用系统代理",
        "proxy_why_auto_direct": "自动模式：未找到代理 — 直连（VPN/TUN 或地区限制）",
        "patch_busy": "文件被占用：{path}。请关闭 Antigravity / agy 后重试。",
        "patch_missing": "文件未找到",
        "patch_not_binary": "非二进制文件 — 已跳过",
        "patch_mixed": "混合状态（同时存在 ineligible 和 inexigible）— 未修改",
        "patch_unknown": "未找到 ineligible 字段 — 已跳过",
        "patch_read_err": "读取错误：{err}",
        "patch_write_err": "写入错误：{err}",
        "patch_already": "已打补丁",
        "patch_clean": "已是原始状态",
        "patch_nothing": "无需替换",
        "patch_done": "已打补丁（替换：{n}）",
        "patch_undone": "已还原（替换：{n}）",
        "codesign_missing": "未找到 codesign（需要安装 Xcode CLI Tools）",
        "codesign_err": "codesign 错误：{err}",
        "codesign_ok": "已重新签名 (ad-hoc)",
        "codesign_fail": "codesign 签名失败{detail}",
        "upd_checking": "正在检查 GitHub Releases...",
        "upd_check_fail": "检查更新失败：{err}",
        "upd_latest": "已是最新版本 (v{ver})",
        "upd_downloading": "正在下载 {tag} ({kind})...",
        "upd_done": "已更新至 {tag} ({path})",
        "upd_restarting": "正在更新至 {tag} — 即将重启...",
        "upd_no_asset": "版本 {tag} 中未找到 {plat} 构建",
        "upd_unsupported": "{plat} 暂不支持自动更新",
        "upd_fail": "更新失败：{err}",
        "upd_in_progress": "正在更新中...",
        "ap_btn_on": "自动补丁：开 ({desc})",
        "ap_btn_off": "自动补丁：关",
        "ap_log_on": "已开启自动补丁 ({desc})",
        "ap_log_off": "已关闭自动补丁 ({desc})",
        "ap_log_err": "自动补丁错误：{desc}",
        "ap_already_off": "已处于关闭状态",
        "ap_removed": "已移除：{items}",
        "ap_no_targets": "未找到目标",
        "ap_unsupported": "不支持当前系统",
        "tui_menu": "菜单",
        "tui_mode": "模式：{mode}",
        "tui_lang": "语言：{lang}",
        "tui_quit": "退出 (q)",
        "tui_found": "已发现目标：{n}",
        "tui_saved": "已保存：{host}:{port}",
        "tui_footer": "↑/↓: 选择   Enter/Space: 执行   r: 刷新   q: 退出",
    },
    "zh-Hant": {
        "subtitle": "本地修補程式 (ineligible → inexigible) 與代理啟動器",
        "targets_title": "已偵測的目標",
        "proxy_title": "代理設定 (XRAY / HTTP MIXED)",
        "host": "主機:",
        "port": "連接埠:",
        "mode_auto": "自動 (連接埠 / 系統 / VPN)",
        "mode_on": "一律使用",
        "mode_off": "不使用代理",
        "log_title": "日誌",
        "clear": "清除",
        "copy": "複製",
        "copied": "已複製",
        "btn_launch": "啟動 Antigravity",
        "btn_patch": "套用修補",
        "btn_unpatch": "還原",
        "btn_refresh": "重新整理",
        "btn_check": "檢查連接埠",
        "btn_save": "儲存",
        "btn_update_app": "更新 Agy Unlock",
        "theme_to_light": "淺色",
        "theme_to_dark": "深色",
        "settings_footer": "設定檔: {path}",
        "no_targets": "找不到目標，請檢查 Antigravity / Agy CLI 安裝。",
        "st_patched": "已修補",
        "st_unpatched": "未修補",
        "st_mixed": "混合狀態",
        "st_unknown": "找不到欄位",
        "st_not_binary": "非二進位檔",
        "st_missing": "遺失",
        "st_error": "錯誤",
        "st_ready": "就緒",
        "st_need_patch": "需要修補",
        "st_found": "已找到",
        "st_unknown_short": "未知",
        "st_agy_missing": "找不到 AGY",
        "now": "目前: {text}",
        "direct": "直連 ({why})",
        "err_settings": "設定錯誤: {err}",
        "err_generic": "錯誤: {err}",
        "err_host_empty": "代理主機不能為空",
        "err_port_range": "連接埠必須為 1..65535 的數字",
        "port_checking": "正在偵測延遲: {url}...",
        "port_open": "連接埠已開啟: {url} ({ms} ms)",
        "port_no_vpn": "連接埠已開啟，但代理無回應: {url}",
        "port_closed": "連接埠已關閉: {host}:{port}",
        "log_port_open": "連接埠檢查: {url} — 延遲 {ms} ms",
        "log_port_no_vpn": "連接埠檢查: {url} — 連接埠已開啟，但代理無回應 ({err})",
        "log_port_closed": "連接埠檢查: {host}:{port} — 已關閉",
        "log_saved": "設定已儲存: {path}",
        "log_not_saved": "設定未儲存: {err}",
        "log_refreshed": "已重新整理: 目標數 — {n}",
        "log_patch_hdr": "--- 套用修補 ---",
        "log_unpatch_hdr": "--- 還原 ---",
        "log_launch_hdr": "--- 啟動 Antigravity ---",
        "log_no_targets": "找不到目標。",
        "log_ag_missing": "找不到 Antigravity",
        "log_ls_missing": "找不到 language_server",
        "log_launched": "已啟動: {exe}",
        "log_proxy": "代理: {proxy}",
        "log_proxy_direct": "直連（不使用代理）",
        "log_launch_err": "啟動錯誤: {err}",
        "log_err": "{label}: 錯誤: {err}",
        "proxy_why_off": "設定：不使用代理",
        "proxy_why_on_open": "設定：永遠使用（連接埠已開啟）",
        "proxy_why_on_closed": "設定：永遠使用（警告：連接埠未開啟）",
        "proxy_why_auto_local": "自動模式：本地代理 {host}:{port} 已開啟",
        "proxy_why_auto_env": "自動模式：使用環境變數代理",
        "proxy_why_auto_sys": "自動模式：使用系統代理",
        "proxy_why_auto_direct": "自動模式：找不到代理 — 直連（VPN/TUN 或地區限制）",
        "patch_busy": "檔案使用中：{path}。請關閉 Antigravity / agy 後重試。",
        "patch_missing": "找不到檔案",
        "patch_not_binary": "非二進位檔 — 已略過",
        "patch_mixed": "混合狀態（同時存在 ineligible 與 inexigible）— 未修改",
        "patch_unknown": "找不到 ineligible 欄位 — 已略過",
        "patch_read_err": "讀取錯誤：{err}",
        "patch_write_err": "寫入錯誤：{err}",
        "patch_already": "已修補",
        "patch_clean": "已是原始狀態",
        "patch_nothing": "無需替換",
        "patch_done": "已修補（替換：{n}）",
        "patch_undone": "已還原（替換：{n}）",
        "codesign_missing": "找不到 codesign（需安裝 Xcode CLI Tools）",
        "codesign_err": "codesign 錯誤：{err}",
        "codesign_ok": "已重新簽章 (ad-hoc)",
        "codesign_fail": "codesign 簽章失敗{detail}",
        "upd_checking": "正在檢查 GitHub Releases...",
        "upd_check_fail": "檢查更新失敗：{err}",
        "upd_latest": "已是最新版本 (v{ver})",
        "upd_downloading": "正在下載 {tag} ({kind})...",
        "upd_done": "已更新至 {tag} ({path})",
        "upd_restarting": "正在更新至 {tag} — 即將重啟...",
        "upd_no_asset": "版本 {tag} 中找不到 {plat} 建置檔",
        "upd_unsupported": "{plat} 暫不支援自動更新",
        "upd_fail": "更新失敗：{err}",
        "upd_in_progress": "正在更新中...",
        "ap_btn_on": "自動修補：開 ({desc})",
        "ap_btn_off": "自動修補：關",
        "ap_log_on": "已開啟自動修補 ({desc})",
        "ap_log_off": "已關閉自動修補 ({desc})",
        "ap_log_err": "自動修補錯誤：{desc}",
        "ap_already_off": "已處於關閉狀態",
        "ap_removed": "已移除：{items}",
        "ap_no_targets": "找不到目標",
        "ap_unsupported": "不支援目前系統",
        "tui_menu": "選單",
        "tui_mode": "模式：{mode}",
        "tui_lang": "語言：{lang}",
        "tui_quit": "退出 (q)",
        "tui_found": "已找到目標：{n}",
        "tui_saved": "已儲存：{host}:{port}",
        "tui_footer": "↑/↓: 選擇   Enter/Space: 執行   r: 重新整理   q: 退出",
    },
}


def _tr(lang: str, key: str, **kwargs) -> str:
    table = I18N.get(lang, I18N["ru"])
    text = table.get(key, I18N["ru"].get(key, key))
    return text.format(**kwargs) if kwargs else text


def run_gui(args) -> int:
    _enable_dpi_awareness()
    try:
        import tkinter as tk
        from tkinter import scrolledtext
    except Exception as e:
        print(f"tkinter недоступен: {e}. Используй команды status/patch/run.", file=sys.stderr)
        return 1

    ui_font = ("Segoe UI", 9) if sys.platform == "win32" else ("SF Pro Text", 11) if sys.platform == "darwin" else ("DejaVu Sans", 9)
    ui_bold = (ui_font[0], ui_font[1], "bold")
    title_font = (ui_font[0], ui_font[1] + 4, "bold")
    mono_font = ("Consolas", 9) if sys.platform == "win32" else ("Menlo", 11) if sys.platform == "darwin" else ("DejaVu Sans Mono", 9)
    mono_small = (mono_font[0], max(8, mono_font[1] - 1))

    if sys.platform == "win32":
        try:
            import ctypes
            ctypes.windll.shell32.SetCurrentProcessExplicitAppUserModelID("dev.agyunlock.app")
        except Exception:
            pass

    root = tk.Tk()
    root.title(f"{APP_NAME} v{APP_VERSION}")
    root.geometry("940x670")
    root.minsize(780, 550)

    icon_png = _resource_path("assets/app.png")
    if icon_png:
        try:
            img = tk.PhotoImage(file=str(icon_png))
            root.iconphoto(True, img)
            root._icon_ref = img  # prevent GC
        except Exception:
            pass
    if sys.platform == "win32":
        icon_ico = _resource_path("assets/app.ico")
        if icon_ico:
            try:
                root.iconbitmap(str(icon_ico))
                root.iconbitmap(default=str(icon_ico))
            except Exception:
                pass
            try:
                import ctypes
                root.update_idletasks()
                hwnd = ctypes.windll.user32.GetParent(root.winfo_id()) or root.winfo_id()
                IMAGE_ICON = 1
                LR_LOADFROMFILE = 0x00000010
                WM_SETICON = 0x0080
                ICON_SMALL = 0
                ICON_BIG = 1
                hicon_small = ctypes.windll.user32.LoadImageW(
                    None, str(icon_ico), IMAGE_ICON, 16, 16, LR_LOADFROMFILE
                )
                hicon_big = ctypes.windll.user32.LoadImageW(
                    None, str(icon_ico), IMAGE_ICON, 32, 32, LR_LOADFROMFILE
                )
                if hicon_small:
                    ctypes.windll.user32.SendMessageW(hwnd, WM_SETICON, ICON_SMALL, hicon_small)
                if hicon_big:
                    ctypes.windll.user32.SendMessageW(hwnd, WM_SETICON, ICON_BIG, hicon_big)
                root._win_icons = (hicon_small, hicon_big)
            except Exception:
                pass

    targets = discover_targets(args.antigravity_dir, args.language_server, args.agy)
    saved = load_settings()
    initial_host = args.proxy_host or saved["proxy_host"]
    initial_port = args.port or saved["proxy_port"]
    initial_mode = args.proxy_mode or saved["proxy_mode"]

    host_var = tk.StringVar(value=initial_host)
    port_var = tk.StringVar(value=str(initial_port))
    mode_var = tk.StringVar(value=initial_mode)
    status_var = tk.StringVar(value="")
    current_lang = saved.get("lang", "ru")
    current_theme = saved.get("theme", "dark")
    log_history: list[tuple[Optional[str], dict, Optional[str]]] = []
    update_in_progress = False
    ap_state = list(autopatch_status())
    ui_refs: dict[str, object] = {}

    container: Optional[tk.Frame] = None
    autosave_job: Optional[str] = None
    available_update_tag: Optional[str] = None
    update_check_started = False

    def tr(key: str, **kwargs) -> str:
        return _tr(current_lang, key, **kwargs)

    def _compact_path(path_str: str, max_len: int = 58) -> str:
        if len(path_str) <= max_len:
            return path_str
        sep = "\\" if "\\" in path_str else "/"
        parts = path_str.split(sep)
        if len(parts) >= 4:
            head = parts[0] + sep + parts[1]
            tail = sep.join(parts[-2:])
            candidate = f"{head}{sep}...{sep}{tail}"
            if len(candidate) <= max_len:
                return candidate
        keep = max(10, (max_len - 3) // 2)
        return path_str[:keep] + "..." + path_str[-(max_len - keep - 3):]

    def _format_log_entry(entry: tuple[Optional[str], dict, Optional[str]]) -> str:
        key, kwargs, raw = entry
        if key is not None:
            return tr(key, **kwargs)
        return raw or ""

    def append_log_entry(key: Optional[str], raw: Optional[str] = None, **kwargs) -> None:
        entry = (key, kwargs, raw)
        log_history.append(entry)
        msg = _format_log_entry(entry)
        log_w = ui_refs.get("log")
        if log_w is not None:
            try:
                if log_w.winfo_exists():
                    log_w.configure(state="normal")
                    log_w.insert("end", msg + "\n")
                    log_w.see("end")
                    log_w.configure(state="disabled")
                    root.update_idletasks()
            except Exception:
                pass

    def set_status_safe(text: str, fg_key: str) -> None:
        status_var.set(text)
        lbl = ui_refs.get("status_lbl")
        if lbl is not None:
            try:
                if lbl.winfo_exists():
                    lbl.configure(fg=THEMES[current_theme][fg_key])
            except Exception:
                pass

    def read_form() -> dict:
        host = host_var.get().strip()
        if not host:
            raise ValueError(tr("err_host_empty"))
        try:
            port = int(port_var.get().strip())
        except ValueError:
            raise ValueError(tr("err_port_range"))
        if not (1 <= port <= 65535):
            raise ValueError(tr("err_port_range"))
        mode = mode_var.get()
        if mode not in ("auto", "on", "off"):
            mode = "auto"
        return {
            "proxy_host": host,
            "proxy_port": port,
            "proxy_mode": mode,
            "lang": current_lang,
            "theme": current_theme,
        }

    def persist_ui_prefs() -> None:
        data = load_settings()
        try:
            data = read_form()
        except ValueError:
            data["lang"] = current_lang
            data["theme"] = current_theme
        try:
            save_settings(data)
        except OSError:
            pass

    def build_ui(is_initial: bool = False) -> None:
        nonlocal container, autosave_job, available_update_tag, update_check_started
        if autosave_job is not None:
            try:
                root.after_cancel(autosave_job)
            except Exception:
                pass
            autosave_job = None
        if container is not None:
            container.destroy()

        pal = THEMES[current_theme]
        BG = pal["BG"]
        CARD = pal["CARD"]
        CARD_ALT = pal["CARD_ALT"]
        BORDER = pal["BORDER"]
        FG = pal["FG"]
        MUTED = pal["MUTED"]
        INPUT_BG = pal["INPUT_BG"]
        ACCENT = pal["ACCENT"]
        ACCENT_HOVER = pal["ACCENT_HOVER"]
        GREEN = pal["GREEN"]
        GREEN_HOVER = pal["GREEN_HOVER"]
        GREEN_BG = pal["GREEN_BG"]
        GREEN_TEXT = pal["GREEN_TEXT"]
        AMBER_BG = pal["AMBER_BG"]
        AMBER_TEXT = pal["AMBER_TEXT"]
        RED_BG = pal["RED_BG"]
        RED_TEXT = pal["RED_TEXT"]
        BLUE_BG = pal["BLUE_BG"]
        BLUE_TEXT = pal["BLUE_TEXT"]
        BTN_BG = pal["BTN_BG"]
        BTN_HOVER = pal["BTN_HOVER"]
        CLIENT_FG = pal["CLIENT_FG"]

        root.configure(bg=BG)
        if sys.platform == "win32":
            try:
                import ctypes
                root.update_idletasks()
                hwnd = ctypes.windll.user32.GetParent(root.winfo_id()) or root.winfo_id()
                dark_val = ctypes.c_int(1 if current_theme == "dark" else 0)
                dwm = ctypes.windll.dwmapi
                if dwm.DwmSetWindowAttribute(hwnd, 20, ctypes.byref(dark_val), ctypes.sizeof(dark_val)) != 0:
                    dwm.DwmSetWindowAttribute(hwnd, 19, ctypes.byref(dark_val), ctypes.sizeof(dark_val))
                hx = BG.lstrip("#")
                if len(hx) == 6:
                    r, g, b = int(hx[0:2], 16), int(hx[2:4], 16), int(hx[4:6], 16)
                    cap = ctypes.c_int((b << 16) | (g << 8) | r)
                    dwm.DwmSetWindowAttribute(hwnd, 35, ctypes.byref(cap), ctypes.sizeof(cap))
            except Exception:
                pass
        if sys.platform == "darwin":
            try:
                import ctypes
                objc = ctypes.cdll.LoadLibrary("/usr/lib/libobjc.A.dylib")
                ctypes.cdll.LoadLibrary("/System/Library/Frameworks/AppKit.framework/AppKit")
                objc.objc_getClass.restype = ctypes.c_void_p
                objc.sel_registerName.restype = ctypes.c_void_p
                msg_send = ctypes.CFUNCTYPE(ctypes.c_void_p, ctypes.c_void_p, ctypes.c_void_p)(
                    ("objc_msgSend", objc)
                )
                msg_send_str = ctypes.CFUNCTYPE(
                    ctypes.c_void_p, ctypes.c_void_p, ctypes.c_void_p, ctypes.c_char_p
                )(("objc_msgSend", objc))
                msg_send_obj = ctypes.CFUNCTYPE(
                    ctypes.c_void_p, ctypes.c_void_p, ctypes.c_void_p, ctypes.c_void_p
                )(("objc_msgSend", objc))

                ns_string_cls = objc.objc_getClass(b"NSString")
                ns_app_cls = objc.objc_getClass(b"NSApplication")
                ns_appearance_cls = objc.objc_getClass(b"NSAppearance")

                sel_str = objc.sel_registerName(b"stringWithUTF8String:")
                sel_shared = objc.sel_registerName(b"sharedApplication")
                sel_named = objc.sel_registerName(b"appearanceNamed:")
                sel_set_app = objc.sel_registerName(b"setAppearance:")

                app_name = b"NSAppearanceNameDarkAqua" if current_theme == "dark" else b"NSAppearanceNameAqua"
                ns_name = msg_send_str(ns_string_cls, sel_str, app_name)
                appearance = msg_send_obj(ns_appearance_cls, sel_named, ns_name)
                shared_app = msg_send(ns_app_cls, sel_shared)
                if shared_app and appearance:
                    msg_send_obj(shared_app, sel_set_app, appearance)
            except Exception:
                pass
        container = tk.Frame(root, bg=BG)
        container.pack(fill="both", expand=True)

        def make_btn(parent, text: str, command, bg=BTN_BG, hover=BTN_HOVER, fg=FG, bold=False) -> tk.Label:
            btn = tk.Label(
                parent,
                text=text,
                bg=bg,
                fg=fg,
                relief="flat",
                bd=0,
                highlightthickness=1,
                highlightbackground=BORDER,
                padx=12,
                pady=6,
                cursor="hand2",
                font=ui_bold if bold else ui_font,
            )
            btn.bind("<Enter>", lambda _e: btn.configure(bg=hover))
            btn.bind("<Leave>", lambda _e: btn.configure(bg=bg))
            btn.bind("<Button-1>", lambda _e: command())
            return btn

        def make_card(parent, title: Optional[str] = None) -> tk.Frame:
            outer = tk.Frame(parent, bg=CARD, highlightthickness=1, highlightbackground=BORDER)
            if title:
                tk.Label(
                    outer,
                    text=title,
                    bg=CARD,
                    fg=MUTED,
                    font=ui_bold,
                    anchor="w",
                ).pack(fill="x", padx=12, pady=(10, 4))
            return outer

        # --- Header ---
        header = tk.Frame(container, bg=BG)
        header.pack(fill="x", padx=14, pady=(12, 8))
        left_hdr = tk.Frame(header, bg=BG)
        left_hdr.pack(side="left", fill="x", expand=True)
        title_row = tk.Frame(left_hdr, bg=BG)
        title_row.pack(anchor="w")
        tk.Label(title_row, text=APP_NAME, bg=BG, fg=FG, font=title_font).pack(side="left")
        tk.Label(
            title_row,
            text=f" v{APP_VERSION} ",
            bg=BTN_BG,
            fg=MUTED,
            font=mono_small,
            padx=4,
            pady=1,
        ).pack(side="left", padx=(8, 0))
        tk.Label(
            left_hdr,
            text=tr("subtitle"),
            bg=BG,
            fg=MUTED,
            font=ui_font,
        ).pack(anchor="w", pady=(2, 0))

        right_hdr = tk.Frame(header, bg=BG)
        right_hdr.pack(side="right", anchor="n")

        def toggle_theme() -> None:
            nonlocal current_theme
            current_theme = "light" if current_theme == "dark" else "dark"
            persist_ui_prefs()
            build_ui(is_initial=False)

        def set_lang(code: str) -> None:
            nonlocal current_lang
            if code == current_lang:
                return
            current_lang = code
            persist_ui_prefs()
            build_ui(is_initial=False)

        theme_box = tk.Frame(
            right_hdr,
            bg=BTN_BG,
            highlightthickness=1,
            highlightbackground=BORDER,
            cursor="hand2",
        )
        theme_box.pack(side="right", padx=(6, 0))
        theme_canvas = tk.Canvas(
            theme_box,
            width=28,
            height=26,
            bg=BTN_BG,
            highlightthickness=0,
            bd=0,
            cursor="hand2",
        )
        theme_canvas.pack()
        if current_theme == "dark":
            import math
            cx, cy = 14, 13
            theme_canvas.create_oval(cx - 4, cy - 4, cx + 4, cy + 4, outline=FG, width=1.4)
            for deg in range(0, 360, 45):
                rad = math.radians(deg)
                x1, y1 = cx + 6.2 * math.cos(rad), cy + 6.2 * math.sin(rad)
                x2, y2 = cx + 8.3 * math.cos(rad), cy + 8.3 * math.sin(rad)
                theme_canvas.create_line(x1, y1, x2, y2, fill=FG, width=1.4, capstyle="round")
        else:
            import math
            cx, cy, R = 14.0, 13.0, 6.2
            pts_xy: list[tuple[float, float]] = []
            for deg in range(250, 15, -10):
                rad = math.radians(deg)
                pts_xy.append((cx + R * math.cos(rad), cy + R * math.sin(rad)))
            ix, iy, ir = cx + 3.4, cy - 3.2, 5.0
            a_end = math.degrees(math.atan2(pts_xy[-1][1] - iy, pts_xy[-1][0] - ix))
            a_start = math.degrees(math.atan2(pts_xy[0][1] - iy, pts_xy[0][0] - ix))
            if a_start < a_end:
                a_start += 360
            for s in range(1, 14):
                deg = a_end + (a_start - a_end) * s / 14
                rad = math.radians(deg)
                pts_xy.append((ix + ir * math.cos(rad), iy + ir * math.sin(rad)))
            flat_pts = [coord for xy in pts_xy for coord in xy]
            theme_canvas.create_polygon(flat_pts, fill=FG, outline="")
        theme_canvas.bind("<Enter>", lambda _e: theme_canvas.configure(bg=BTN_HOVER))
        theme_canvas.bind("<Leave>", lambda _e: theme_canvas.configure(bg=BTN_BG))
        theme_canvas.bind("<Button-1>", lambda _e: toggle_theme())

        def do_self_update() -> None:
            nonlocal update_in_progress
            if not available_update_tag:
                return
            if update_in_progress:
                append_log_entry("upd_in_progress")
                return
            update_in_progress = True
            lang_snapshot = current_lang

            def worker() -> None:
                nonlocal update_in_progress
                def log_bg(msg: str) -> None:
                    try:
                        root.after(0, lambda m=msg: append_log_entry(None, raw=m))
                    except Exception:
                        pass

                try:
                    updated, should_exit, msg = self_update(on_status=log_bg, lang=lang_snapshot)
                    try:
                        root.after(0, lambda m=msg: append_log_entry(None, raw=m))
                    except Exception:
                        pass
                    if updated and should_exit:
                        try:
                            root.after(150, root.destroy)
                        except Exception:
                            pass
                finally:
                    update_in_progress = False

            threading.Thread(target=worker, daemon=True).start()

        lang_menu = tk.Menu(right_hdr, tearoff=0, bg=CARD, fg=FG, activebackground=ACCENT, activeforeground="#ffffff")
        for code in SUPPORTED_LANGS:
            prefix = "✓ " if code == current_lang else "   "
            lang_menu.add_command(label=f"{prefix}{LANG_LABELS[code]}", command=lambda c=code: set_lang(c))

        def open_lang_menu() -> None:
            try:
                x = lang_btn.winfo_rootx()
                y = lang_btn.winfo_rooty() + lang_btn.winfo_height() + 2
                lang_menu.tk_popup(x, y)
            finally:
                lang_menu.grab_release()

        lang_box = tk.Frame(
            right_hdr,
            bg=BTN_BG,
            highlightthickness=1,
            highlightbackground=BORDER,
            cursor="hand2",
        )
        lang_box.pack(side="right")
        lang_btn = tk.Label(
            lang_box,
            text="En / 中文 ▾",
            bg=BTN_BG,
            fg=FG,
            padx=11,
            pady=5,
            cursor="hand2",
            font=ui_font,
        )
        lang_btn.pack()
        lang_btn.bind("<Enter>", lambda _e: lang_btn.configure(bg=BTN_HOVER))
        lang_btn.bind("<Leave>", lambda _e: lang_btn.configure(bg=BTN_BG))
        lang_btn.bind("<Button-1>", lambda _e: open_lang_menu())

        update_canvas = tk.Canvas(
            right_hdr,
            width=24,
            height=26,
            bg=BG,
            highlightthickness=0,
            bd=0,
        )
        update_canvas.pack(side="right", padx=(0, 8), pady=1)

        def draw_update_icon() -> None:
            try:
                if not update_canvas.winfo_exists():
                    return
            except Exception:
                return
            update_canvas.delete("all")
            avail = bool(available_update_tag)
            idle_col = "#5c6577" if current_theme == "dark" else "#94a3b8"
            color = BLUE_TEXT if avail else idle_col
            update_canvas.configure(cursor="hand2" if avail else "")
            update_canvas.create_oval(3, 4, 21, 22, outline=color, width=1.4)
            update_canvas.create_line(12, 17, 12, 9, fill=color, width=1.4, capstyle="round")
            update_canvas.create_line(8.5, 12.5, 12, 9, 15.5, 12.5, fill=color, width=1.4, capstyle="round", joinstyle="round")

        draw_update_icon()
        update_canvas.bind("<Button-1>", lambda _e: do_self_update() if available_update_tag else None)

        if is_initial and not update_check_started:
            update_check_started = True

            def check_updates_bg() -> None:
                nonlocal available_update_tag
                tag, _, err = fetch_latest_release(timeout=8.0)
                if not err and tag and _parse_semver(tag) > _parse_semver(APP_VERSION):
                    available_update_tag = tag
                    try:
                        root.after(0, draw_update_icon)
                    except Exception:
                        pass

            threading.Thread(target=check_updates_bg, daemon=True).start()

        # --- Targets Card ---
        targets_card = make_card(container, tr("targets_title"))
        targets_card.pack(fill="x", padx=14, pady=(0, 8))
        targets_body = tk.Frame(targets_card, bg=CARD)
        targets_body.pack(fill="x", padx=12, pady=(0, 10))

        # --- Proxy Card ---
        proxy_card = make_card(container, tr("proxy_title"))
        proxy_card.pack(fill="x", padx=14, pady=(0, 8))

        row1 = tk.Frame(proxy_card, bg=CARD)
        row1.pack(fill="x", padx=12, pady=(2, 6))
        tk.Label(row1, text=tr("host"), bg=CARD, fg=FG, font=ui_font).pack(side="left")
        host_entry = tk.Entry(
            row1, textvariable=host_var, width=22,
            bg=INPUT_BG, fg=FG, insertbackground=FG,
            relief="flat", highlightthickness=1, highlightbackground=BORDER, highlightcolor=ACCENT,
            font=mono_font,
        )
        host_entry.pack(side="left", padx=(6, 16), ipady=3)
        tk.Label(row1, text=tr("port"), bg=CARD, fg=FG, font=ui_font).pack(side="left")
        port_entry = tk.Entry(
            row1, textvariable=port_var, width=8,
            bg=INPUT_BG, fg=FG, insertbackground=FG,
            relief="flat", highlightthickness=1, highlightbackground=BORDER, highlightcolor=ACCENT,
            font=mono_font,
        )
        port_entry.pack(side="left", padx=(6, 16), ipady=3)

        row2 = tk.Frame(proxy_card, bg=CARD)
        row2.pack(fill="x", padx=12, pady=(0, 6))
        for text, value in (
            (tr("mode_auto"), "auto"),
            (tr("mode_on"), "on"),
            (tr("mode_off"), "off"),
        ):
            tk.Radiobutton(
                row2,
                text=text,
                variable=mode_var,
                value=value,
                bg=CARD,
                fg=FG,
                selectcolor=INPUT_BG,
                activebackground=CARD,
                activeforeground=FG,
                font=ui_font,
                highlightthickness=0,
            ).pack(side="left", padx=(0, 14))

        row3 = tk.Frame(proxy_card, bg=CARD)
        row3.pack(fill="x", padx=12, pady=(0, 10))
        status_lbl = tk.Label(row3, textvariable=status_var, bg=CARD, fg=GREEN_TEXT, font=mono_small, anchor="w")
        status_lbl.pack(side="left", fill="x", expand=True)
        ui_refs["status_lbl"] = status_lbl

        # --- Actions Bar ---
        btns = tk.Frame(container, bg=BG)
        btns.pack(fill="x", padx=14, pady=(0, 8))

        # --- Log Card ---
        log_card = make_card(container)
        log_card.pack(fill="both", expand=True, padx=14, pady=(0, 8))
        log_hdr = tk.Frame(log_card, bg=CARD)
        log_hdr.pack(fill="x", padx=12, pady=(8, 4))
        tk.Label(log_hdr, text=tr("log_title"), bg=CARD, fg=MUTED, font=ui_bold).pack(side="left")

        log = scrolledtext.ScrolledText(
            log_card,
            height=10,
            state="disabled",
            bg=CARD_ALT,
            fg=FG,
            insertbackground=FG,
            relief="flat",
            bd=0,
            font=mono_font,
            padx=8,
            pady=6,
        )
        log.pack(fill="both", expand=True, padx=12, pady=(0, 10))
        ui_refs["log"] = log

        def write(msg: str) -> None:
            append_log_entry(None, raw=msg)

        def write_tr(key: str, **kwargs) -> None:
            append_log_entry(key, **kwargs)

        def clear_log() -> None:
            log_history.clear()
            log.configure(state="normal")
            log.delete("1.0", "end")
            log.configure(state="disabled")

        def copy_log(selected_only: bool = False) -> str:
            text_to_copy = ""
            try:
                if log.tag_ranges("sel"):
                    text_to_copy = log.get("sel.first", "sel.last")
                elif not selected_only:
                    text_to_copy = log.get("1.0", "end-1c")
            except Exception:
                pass
            if text_to_copy:
                try:
                    root.clipboard_clear()
                    root.clipboard_append(text_to_copy)
                    root.update_idletasks()
                except Exception:
                    pass
            return "break"

        def select_all_log(_event=None) -> str:
            try:
                log.tag_add("sel", "1.0", "end-1c")
            except Exception:
                pass
            return "break"

        def on_log_key(event) -> Optional[str]:
            # Поддержка Cmd+C/A на macOS и Ctrl+C/A на Win/Linux даже при русской раскладке
            is_cmd = bool(event.state & 0x0008) if sys.platform == "darwin" else False
            is_ctrl = bool(event.state & 0x0004)
            if not (is_cmd or is_ctrl):
                return None
            ks = (event.keysym or "").lower()
            if ks in ("c", "cyrillic_es") or event.keycode in (8, 67):
                return copy_log(selected_only=True)
            if ks in ("a", "cyrillic_ef") or event.keycode in (0, 65):
                return select_all_log()
            return None

        log.bind("<<Copy>>", lambda _e: copy_log(selected_only=True))
        log.bind("<Command-c>", lambda _e: copy_log(selected_only=True))
        log.bind("<Command-C>", lambda _e: copy_log(selected_only=True))
        log.bind("<Control-c>", lambda _e: copy_log(selected_only=True))
        log.bind("<Control-C>", lambda _e: copy_log(selected_only=True))
        log.bind("<Command-a>", select_all_log)
        log.bind("<Control-a>", select_all_log)
        log.bind("<KeyPress>", on_log_key)

        log_ctx = tk.Menu(log, tearoff=0, bg=CARD, fg=FG, activebackground=ACCENT, activeforeground="#ffffff")
        log_ctx.add_command(label=tr("copy"), command=lambda: copy_log(selected_only=False))
        log_ctx.add_command(label=tr("clear"), command=clear_log)

        def show_log_ctx(event) -> None:
            try:
                log_ctx.tk_popup(event.x_root, event.y_root)
            finally:
                log_ctx.grab_release()

        log.bind("<Button-3>", show_log_ctx)
        if sys.platform == "darwin":
            log.bind("<Button-2>", show_log_ctx)
            log.bind("<Control-Button-1>", show_log_ctx)

        if log_history:
            log.configure(state="normal")
            log.insert("end", "\n".join(_format_log_entry(e) for e in log_history) + "\n")
            log.see("end")
            log.configure(state="disabled")

        clear_btn = tk.Label(
            log_hdr,
            text=tr("clear"),
            bg=CARD,
            fg=MUTED,
            padx=6,
            pady=2,
            cursor="hand2",
            font=mono_small,
        )
        clear_btn.bind("<Enter>", lambda _e: clear_btn.configure(bg=BTN_BG, fg=FG))
        clear_btn.bind("<Leave>", lambda _e: clear_btn.configure(bg=CARD, fg=MUTED))
        clear_btn.bind("<Button-1>", lambda _e: clear_log())
        clear_btn.pack(side="right")

        copy_btn = tk.Label(
            log_hdr,
            text=tr("copy"),
            bg=CARD,
            fg=MUTED,
            padx=6,
            pady=2,
            cursor="hand2",
            font=mono_small,
        )

        def on_copy_click(_e=None) -> None:
            copy_log(selected_only=False)
            try:
                copy_btn.configure(text=tr("copied"), fg=GREEN_TEXT)
                root.after(1200, lambda: copy_btn.winfo_exists() and copy_btn.configure(text=tr("copy"), fg=MUTED))
            except Exception:
                pass

        copy_btn.bind("<Enter>", lambda _e: copy_btn.configure(bg=BTN_BG, fg=FG))
        copy_btn.bind("<Leave>", lambda _e: copy_btn.configure(bg=CARD, fg=MUTED))
        copy_btn.bind("<Button-1>", on_copy_click)
        copy_btn.pack(side="right", padx=(0, 6))

        syncing_vars = False

        def _split_proxy_for_form(proxy_url: str, fallback_port: int) -> tuple[str, int]:
            h, p = proxy_host_port(proxy_url, fallback_port)
            if "://" in proxy_url and not proxy_url.lower().startswith("http://"):
                scheme = proxy_url.split("://", 1)[0]
                return f"{scheme}://{h}", p
            return h, p

        def _sync_detected_proxy(settings: dict) -> dict:
            nonlocal syncing_vars
            if settings["proxy_mode"] != "auto":
                return settings
            if is_port_open(settings["proxy_host"], settings["proxy_port"]):
                return settings
            proxy, _ = resolve_proxy_settings(settings["proxy_host"], settings["proxy_port"], "auto")
            if not proxy:
                return settings
            new_host, new_port = _split_proxy_for_form(proxy, settings["proxy_port"])
            if new_host == settings["proxy_host"] and new_port == settings["proxy_port"]:
                return settings
            updated = dict(settings)
            updated["proxy_host"] = new_host
            updated["proxy_port"] = new_port
            syncing_vars = True
            try:
                host_var.set(new_host)
                port_var.set(str(new_port))
            finally:
                syncing_vars = False
            try:
                save_settings(updated)
            except OSError:
                pass
            return updated

        def describe_proxy(settings: dict) -> tuple[Optional[str], str]:
            host, port, mode = settings["proxy_host"], settings["proxy_port"], settings["proxy_mode"]
            proxy, why = resolve_proxy_settings(host, port, mode, lang=current_lang)
            if proxy:
                return proxy, f"{proxy} ({why})"
            return None, tr("direct", why=why)

        def update_status(settings: Optional[dict] = None, sync_auto: bool = False) -> None:
            try:
                settings = settings or read_form()
            except ValueError as e:
                set_status_safe(tr("err_settings", err=e), "RED_TEXT")
                return
            if sync_auto:
                settings = _sync_detected_proxy(settings)
            proxy, text = describe_proxy(settings)
            set_status_safe(tr("now", text=text), "GREEN_TEXT" if proxy else "AMBER_TEXT")

        def save_from_form(show_log: bool = True) -> Optional[dict]:
            try:
                settings = read_form()
                path = save_settings(settings)
            except Exception as e:
                set_status_safe(tr("err_generic", err=e), "RED_TEXT")
                write_tr("log_not_saved", err=e)
                return None
            update_status(settings)
            if show_log:
                write_tr("log_saved", path=path)
            return settings

        def check_port() -> None:
            try:
                settings = read_form()
                settings = _sync_detected_proxy(settings)
                save_settings(settings)
            except ValueError as e:
                set_status_safe(tr("err_settings", err=e), "RED_TEXT")
                return
            host, port = settings["proxy_host"], settings["proxy_port"]
            url = build_proxy_url(host, port)
            set_status_safe(tr("port_checking", url=url), "MUTED")

            def worker() -> None:
                port_ok, ms, err = measure_proxy_ping_ms(url)

                def finish() -> None:
                    if not port_ok:
                        set_status_safe(tr("port_closed", host=host, port=port), "AMBER_TEXT")
                        append_log_entry("log_port_closed", host=host, port=port)
                    elif ms is not None:
                        set_status_safe(tr("port_open", url=url, ms=ms), "GREEN_TEXT")
                        append_log_entry("log_port_open", url=url, ms=ms)
                    else:
                        set_status_safe(tr("port_no_vpn", url=url), "AMBER_TEXT")
                        append_log_entry("log_port_no_vpn", url=url, err=err or "timeout")

                try:
                    root.after(0, finish)
                except Exception:
                    pass

            threading.Thread(target=worker, daemon=True).start()

        def _run_autosave(sync_auto: bool = False) -> None:
            nonlocal autosave_job
            autosave_job = None
            try:
                settings = read_form()
                if sync_auto:
                    settings = _sync_detected_proxy(settings)
                save_settings(settings)
            except Exception:
                update_status()
                return
            update_status(settings)

        def schedule_autosave(*_args) -> None:
            nonlocal autosave_job
            if syncing_vars:
                return
            if autosave_job is not None:
                try:
                    root.after_cancel(autosave_job)
                except Exception:
                    pass
            autosave_job = root.after(350, _run_autosave)

        for trace_var in (host_var, port_var, mode_var):
            for cb_info in list(trace_var.trace_info()):
                if cb_info[0] == ("write",):
                    trace_var.trace_remove("write", cb_info[1])
        host_var.trace_add("write", schedule_autosave)
        port_var.trace_add("write", schedule_autosave)
        mode_var.trace_add("write", lambda *_a: _run_autosave(sync_auto=(mode_var.get() == "auto")))
        host_entry.bind("<FocusOut>", lambda _e: _run_autosave())
        port_entry.bind("<FocusOut>", lambda _e: _run_autosave())
        host_entry.bind("<Return>", lambda _e: _run_autosave())
        port_entry.bind("<Return>", lambda _e: _run_autosave())

        def render_targets() -> None:
            for child in targets_body.winfo_children():
                child.destroy()

            badge_style = {
                "patched": (tr("st_patched"), GREEN_BG, GREEN_TEXT),
                "unpatched": (tr("st_unpatched"), AMBER_BG, AMBER_TEXT),
                "mixed": (tr("st_mixed"), RED_BG, RED_TEXT),
                "unknown": (tr("st_unknown"), BTN_BG, MUTED),
                "not_binary": (tr("st_not_binary"), BTN_BG, MUTED),
                "missing": (tr("st_missing"), RED_BG, RED_TEXT),
                "error": (tr("st_error"), RED_BG, RED_TEXT),
            }

            def add_target_row(client_label: str, status_text: str, status_bg: str, status_fg: str, detail: str, dim: bool = False) -> None:
                row = tk.Frame(targets_body, bg=CARD)
                row.pack(fill="x", pady=2)
                tk.Label(
                    row, text=f" {client_label} ", bg=BTN_BG, fg=CLIENT_FG,
                    font=mono_small, width=13, anchor="center",
                ).pack(side="left", padx=(0, 6))
                tk.Label(
                    row, text=f" {status_text} ", bg=status_bg, fg=status_fg,
                    font=mono_small, width=14, anchor="center",
                ).pack(side="left", padx=(0, 10))
                tk.Label(
                    row, text=detail,
                    bg=CARD, fg=MUTED if dim else FG, font=mono_small, anchor="w",
                ).pack(side="left", fill="x", expand=True)

            ls_states: list[str] = []
            agy_states: list[str] = []

            if not targets:
                tk.Label(
                    targets_body,
                    text=tr("no_targets"),
                    bg=CARD, fg=AMBER_TEXT, font=ui_font, anchor="w",
                ).pack(fill="x", pady=2)
            else:
                for t in targets:
                    info = inspect_binary(t.resolved)
                    st = info["state"]
                    if t.kind == "language_server":
                        ls_states.append(st)
                        client_lbl = "DESKTOP LS"
                    elif t.kind == "agy":
                        agy_states.append(st)
                        client_lbl = "AGY CLI"
                    else:
                        client_lbl = t.kind.upper()
                    badge_txt, badge_bg, badge_fg = badge_style.get(st, (st.upper(), BTN_BG, MUTED))
                    counts = ""
                    if st in ("patched", "unpatched", "mixed"):
                        counts = f"  [in={info['from']}, ex={info['to']}]"
                    add_target_row(client_lbl, badge_txt, badge_bg, badge_fg, f"{_compact_path(str(t.path))}{counts}")

            exe = find_desktop_exe(args.antigravity_dir)
            if exe:
                if ls_states and all(st == "patched" for st in ls_states):
                    d_txt, d_bg, d_fg = tr("st_ready"), BLUE_BG, BLUE_TEXT
                elif ls_states and any(st in ("unpatched", "mixed") for st in ls_states):
                    d_txt, d_bg, d_fg = tr("st_need_patch"), AMBER_BG, AMBER_TEXT
                else:
                    d_txt, d_bg, d_fg = tr("st_found"), BLUE_BG, BLUE_TEXT
                add_target_row("DESKTOP APP", d_txt, d_bg, d_fg, _compact_path(str(exe), 68), dim=True)

            if agy_states and all(st == "patched" for st in agy_states):
                ext_txt, ext_bg, ext_fg = tr("st_patched"), GREEN_BG, GREEN_TEXT
            elif agy_states and any(st in ("unpatched", "mixed") for st in agy_states):
                ext_txt, ext_bg, ext_fg = tr("st_unpatched"), AMBER_BG, AMBER_TEXT
            elif agy_states:
                ext_txt, ext_bg, ext_fg = tr("st_unknown_short"), BTN_BG, MUTED
            else:
                ext_txt, ext_bg, ext_fg = tr("st_agy_missing"), BTN_BG, MUTED

            for ext in find_vscode_extensions():
                add_target_row("VS CODE EXT", ext_txt, ext_bg, ext_fg, ext.name, dim=(ext_fg != GREEN_TEXT))

        def refresh() -> None:
            nonlocal targets
            targets = discover_targets(args.antigravity_dir, args.language_server, args.agy)
            ap_state[:] = list(autopatch_status())
            render_targets()
            update_status(sync_auto=True)
            write_tr("log_refreshed", n=len(targets))

        def do_patch() -> None:
            write_tr("log_patch_hdr")
            if not targets:
                write_tr("log_no_targets")
                return
            for t in targets:
                try:
                    _, msg = patch_target(t, undo=False, lang=current_lang)
                    write(f"{t.label}: {msg}")
                except Exception as e:
                    write_tr("log_err", label=t.label, err=e)
            render_targets()

        def do_unpatch() -> None:
            write_tr("log_unpatch_hdr")
            if not targets:
                write_tr("log_no_targets")
                return
            for t in targets:
                try:
                    _, msg = patch_target(t, undo=True, lang=current_lang)
                    write(f"{t.label}: {msg}")
                except Exception as e:
                    write_tr("log_err", label=t.label, err=e)
            render_targets()

        def do_toggle_autopatch() -> None:
            ap_on, _ = autopatch_status()
            if ap_on:
                _, desc = autopatch_disable(lang=current_lang)
                write_tr("ap_log_off", desc=desc)
            else:
                if targets:
                    for t in targets:
                        try:
                            patch_target(t, undo=False, lang=current_lang)
                        except Exception:
                            pass
                ok, desc = autopatch_enable(targets, lang=current_lang)
                write_tr("ap_log_on" if ok else "ap_log_err", desc=desc)
            ap_state[:] = list(autopatch_status())
            build_ui(is_initial=False)

        def do_launch() -> None:
            exe = find_desktop_exe(args.antigravity_dir)
            if not exe:
                write_tr("log_ag_missing")
                return
            ls_targets = [t for t in targets if t.kind == "language_server"]
            if not ls_targets:
                write_tr("log_ls_missing")
                return
            settings = save_from_form(show_log=False)
            if settings is None:
                return
            write_tr("log_launch_hdr")
            for t in ls_targets:
                try:
                    _, msg = patch_target(t, undo=False, lang=current_lang)
                    write(f"{t.label}: {msg}")
                except Exception as e:
                    write_tr("log_err", label=t.label, err=e)
                    render_targets()
                    return
            render_targets()
            proxy, desc = describe_proxy(settings)
            env = make_env(proxy)
            try:
                subprocess.Popen([str(exe)], env=env, cwd=str(exe.parent))
                write_tr("log_launched", exe=exe)
                p_desc = desc if proxy else tr("log_proxy_direct")
                write_tr("log_proxy", proxy=p_desc)
            except Exception as e:
                write_tr("log_launch_err", err=e)

        make_btn(btns, tr("btn_launch"), do_launch, bg=GREEN, hover=GREEN_HOVER, fg="#ffffff", bold=True).pack(side="left", padx=(0, 8))
        make_btn(btns, tr("btn_patch"), do_patch, bg=ACCENT, hover=ACCENT_HOVER, fg="#ffffff").pack(side="left", padx=(0, 8))
        make_btn(btns, tr("btn_unpatch"), do_unpatch, fg=RED_TEXT).pack(side="left", padx=(0, 8))
        make_btn(btns, tr("btn_refresh"), refresh).pack(side="left", padx=(0, 8))
        ap_is_on, ap_desc = ap_state[0], ap_state[1]
        ap_btn_text = tr("ap_btn_on", desc=ap_desc) if ap_is_on else tr("ap_btn_off")
        make_btn(
            btns,
            ap_btn_text,
            do_toggle_autopatch,
            bg=GREEN_BG if ap_is_on else BTN_BG,
            hover=GREEN if ap_is_on else BTN_HOVER,
            fg=GREEN_TEXT if ap_is_on else FG,
        ).pack(side="left", padx=(0, 8))
        make_btn(btns, tr("btn_check"), check_port).pack(side="right")
        make_btn(btns, tr("btn_save"), lambda: save_from_form(True)).pack(side="right", padx=(0, 8))

        tk.Label(
            container,
            text=tr("settings_footer", path=settings_path()),
            bg=BG,
            fg=MUTED,
            font=mono_small,
            anchor="w",
        ).pack(fill="x", padx=14, pady=(0, 10))

        if is_initial:
            refresh()
        else:
            render_targets()
            update_status()

    build_ui(is_initial=True)
    root.mainloop()
    return 0


# ---------------------------------------------------------------------------
# TUI (curses — терминальный интерфейс для SSH / headless без зависимостей)
# ---------------------------------------------------------------------------

def _can_start_tui() -> bool:
    if not (sys.stdin.isatty() and sys.stdout.isatty()):
        return False
    try:
        import curses  # noqa: F401
        return True
    except Exception:
        return False


def run_tui(args) -> int:
    os.environ.setdefault("ESCDELAY", "25")
    try:
        import curses
    except Exception as e:
        print(f"curses недоступен: {e}. Используй команды status/patch/run.", file=sys.stderr)
        return 1

    saved = load_settings()
    state = {
        "host": args.proxy_host or saved["proxy_host"],
        "port": int(args.port or saved["proxy_port"]),
        "mode": args.proxy_mode or saved["proxy_mode"],
        "lang": saved.get("lang", "ru"),
        "theme": saved.get("theme", "dark"),
    }
    logs: list[str] = []
    restart_after_update = False

    def tr(key: str, **kwargs) -> str:
        table = I18N.get(state["lang"], I18N["ru"])
        text = table.get(key, I18N["ru"].get(key, key))
        return text.format(**kwargs) if kwargs else text

    def add_log(msg: str) -> None:
        ts = time.strftime("%H:%M:%S")
        logs.append(f"[{ts}] {msg}")
        if len(logs) > 50:
            del logs[: len(logs) - 50]

    def save_cur() -> None:
        save_settings({
            "proxy_host": state["host"],
            "proxy_port": state["port"],
            "proxy_mode": state["mode"],
            "lang": state["lang"],
            "theme": state["theme"],
        })

    def _tui_main(stdscr) -> int:
        try:
            curses.curs_set(0)
        except Exception:
            pass
        stdscr.keypad(True)

        if curses.has_colors():
            curses.start_color()
            try:
                curses.use_default_colors()
                bg = -1
            except Exception:
                bg = curses.COLOR_BLACK
            curses.init_pair(1, curses.COLOR_GREEN, bg)
            curses.init_pair(2, curses.COLOR_YELLOW, bg)
            curses.init_pair(3, curses.COLOR_RED, bg)
            curses.init_pair(4, curses.COLOR_CYAN, bg)
            curses.init_pair(5, curses.COLOR_WHITE, bg)

        C_OK = curses.color_pair(1) if curses.has_colors() else curses.A_BOLD
        C_WARN = curses.color_pair(2) if curses.has_colors() else curses.A_BOLD
        C_ERR = curses.color_pair(3) if curses.has_colors() else curses.A_BOLD
        C_ACCENT = curses.color_pair(4) if curses.has_colors() else curses.A_BOLD
        C_DIM = curses.A_DIM

        targets: list[Target] = []
        target_infos: list[dict] = []
        cached_proxy: tuple[Optional[str], str] = (None, "")
        cached_autopatch: tuple[bool, str] = (False, "off")

        def refresh_cache(log_it: bool = False) -> None:
            nonlocal targets, target_infos, cached_proxy, cached_autopatch
            targets = discover_targets(args.antigravity_dir, args.language_server, args.agy)
            target_infos = [inspect_binary(t.resolved) for t in targets]
            cached_proxy = resolve_proxy_settings(state["host"], state["port"], state["mode"], lang=state["lang"])
            cached_autopatch = autopatch_status()
            if log_it:
                add_log(tr("log_refreshed", n=len(targets)))

        def refresh_proxy_cache() -> None:
            nonlocal cached_proxy
            cached_proxy = resolve_proxy_settings(state["host"], state["port"], state["mode"], lang=state["lang"])

        refresh_cache(log_it=False)
        add_log(tr("tui_found", n=len(targets)))

        selected = 0
        modes = ("auto", "on", "off")

        def safe_add(y: int, x: int, text: str, attr: int = 0) -> None:
            h, w = stdscr.getmaxyx()
            if y < 0 or y >= h or x >= w:
                return
            avail = w - x - 1
            if avail <= 0:
                return
            try:
                stdscr.addnstr(y, x, text, avail, attr)
            except curses.error:
                pass

        def prompt_input(label: str, initial: str) -> Optional[str]:
            h, w = stdscr.getmaxyx()
            y = max(0, h - 2)
            safe_add(y, 0, " " * max(1, w - 1))
            safe_add(y, 2, f"{label}: ", C_ACCENT | curses.A_BOLD)
            curses.echo()
            try:
                curses.curs_set(1)
            except Exception:
                pass
            try:
                raw = stdscr.getstr(y, min(w - 2, 2 + len(label) + 2), 64)
                val = raw.decode("utf-8", errors="replace").strip()
                return val if val else initial
            except Exception:
                return None
            finally:
                curses.noecho()
                try:
                    curses.curs_set(0)
                except Exception:
                    pass

        def do_patch(undo: bool) -> None:
            targets_now = discover_targets(args.antigravity_dir, args.language_server, args.agy)
            if not targets_now:
                add_log(tr("no_targets"))
                refresh_cache(log_it=False)
                return
            for t in targets_now:
                try:
                    _, msg = patch_target(t, undo=undo, lang=state["lang"])
                    add_log(f"{t.label}: {msg}")
                except Exception as e:
                    add_log(tr("log_err", label=t.label, err=e))
            refresh_cache(log_it=False)

        def do_check_port() -> None:
            url = build_proxy_url(state["host"], state["port"])
            add_log(tr("port_checking", url=url))
            render()
            stdscr.refresh()
            port_open, ping_ms, _ = measure_proxy_ping_ms(url)
            if port_open and ping_ms is not None:
                add_log(tr("port_open", url=url, ms=ping_ms))
            elif port_open:
                add_log(tr("port_no_vpn", url=url))
            else:
                add_log(tr("port_closed", host=state["host"], port=state["port"]))

        def mode_label(m: str) -> str:
            return tr(f"mode_{m}")

        def render() -> list[tuple[str, str]]:
            stdscr.erase()
            h, w = stdscr.getmaxyx()
            box_w = max(20, w - 2)

            # Header
            safe_add(0, 2, f"{APP_NAME}  v{APP_VERSION}", C_ACCENT | curses.A_BOLD)
            lang_badge = f"[{LANG_LABELS.get(state['lang'], state['lang'])}]"
            safe_add(0, max(2, w - len(lang_badge) - 2), lang_badge, C_DIM)
            safe_add(1, 2, tr("subtitle"), C_DIM)

            y = 3
            # Targets box
            safe_add(y, 2, f"── {tr('targets_title')} " + "─" * max(0, box_w - len(tr("targets_title")) - 6), C_DIM)
            y += 1
            if not targets:
                safe_add(y, 4, tr("no_targets"), C_WARN)
                y += 1
            else:
                for t, info in zip(targets, target_infos):
                    st = info["state"]
                    if st == "patched":
                        badge, b_attr = f"[{tr('st_patched')}]", C_OK | curses.A_BOLD
                    elif st == "unpatched":
                        badge, b_attr = f"[{tr('st_unpatched')}]", C_WARN | curses.A_BOLD
                    elif st == "mixed":
                        badge, b_attr = f"[{tr('st_mixed')}]", C_WARN | curses.A_BOLD
                    else:
                        badge, b_attr = f"[{st.upper()}]", C_ERR
                    lbl = f"[{t.label}]"
                    counts = f" [in={info['from']}, ex={info['to']}]" if st in ("patched", "unpatched", "mixed") else ""
                    safe_add(y, 4, f"{lbl:<14}", C_ACCENT)
                    safe_add(y, 19, f"{badge:<16}", b_attr)
                    safe_add(y, 36, f"{t.path}{counts}")
                    y += 1

            y += 1
            # Proxy box
            safe_add(y, 2, f"── {tr('proxy_title')} " + "─" * max(0, box_w - len(tr("proxy_title")) - 6), C_DIM)
            y += 1
            proxy_url, why = cached_proxy
            safe_add(y, 4, f"{tr('host')} {state['host']}   {tr('port')} {state['port']}   | {mode_label(state['mode'])}")
            y += 1
            if proxy_url:
                safe_add(y, 4, tr("now", text=f"{proxy_url} ({why})"), C_OK)
            else:
                safe_add(y, 4, tr("now", text=tr("direct", why=why)), C_WARN)
            y += 2

            # Actions menu
            ap_on, ap_desc = cached_autopatch
            ap_label = tr("ap_btn_on", desc=ap_desc) if ap_on else tr("ap_btn_off")
            actions = [
                ("patch", tr("btn_patch")),
                ("unpatch", tr("btn_unpatch")),
                ("autopatch", ap_label),
                ("check", tr("btn_check")),
                ("refresh", tr("btn_refresh")),
                ("update_app", tr("btn_update_app")),
                ("mode", tr("tui_mode", mode=mode_label(state["mode"]))),
                ("edit_proxy", f"{tr('host')} {state['host']} / {tr('port')} {state['port']}"),
                ("lang", tr("tui_lang", lang=LANG_LABELS.get(state["lang"], state["lang"]))),
                ("quit", tr("tui_quit")),
            ]
            menu_hdr = tr("tui_menu")
            safe_add(y, 2, f"── {menu_hdr} " + "─" * max(0, box_w - len(menu_hdr) - 6), C_DIM)
            y += 1
            for idx, (_, label) in enumerate(actions):
                if y >= h - 4:
                    break
                is_sel = idx == selected
                prefix = " > " if is_sel else "   "
                attr = (curses.A_REVERSE | curses.A_BOLD) if is_sel else 0
                safe_add(y, 3, f"{prefix}{label:<42}", attr)
                y += 1

            # Logs
            if y < h - 3:
                y += 1
                safe_add(y, 2, f"── {tr('log_title')} " + "─" * max(0, box_w - len(tr("log_title")) - 6), C_DIM)
                y += 1
                max_logs = max(0, h - 2 - y)
                for line in logs[-max_logs:]:
                    safe_add(y, 4, line, C_DIM)
                    y += 1

            # Footer
            safe_add(h - 1, 2, tr("tui_footer"), C_ACCENT)
            stdscr.refresh()
            return actions

        while True:
            actions = render()
            ch = stdscr.getch()
            if ch in (ord("q"), ord("Q"), 27):
                return 0
            elif ch in (curses.KEY_UP, ord("k"), ord("K")):
                selected = (selected - 1) % len(actions)
            elif ch in (curses.KEY_DOWN, ord("j"), ord("J"), 9):
                selected = (selected + 1) % len(actions)
            elif ch in (ord("r"), ord("R")):
                refresh_cache(log_it=True)
            elif ch in (ord("p"), ord("P")):
                do_patch(False)
            elif ch in (ord("u"), ord("U")):
                do_patch(True)
            elif ch in (ord("c"), ord("C")):
                do_check_port()
            elif ch in (10, 13, curses.KEY_ENTER, ord(" ")):
                act = actions[selected][0]
                if act == "patch":
                    do_patch(False)
                elif act == "unpatch":
                    do_patch(True)
                elif act == "autopatch":
                    ap_on, _ = cached_autopatch
                    if ap_on:
                        _, msg = autopatch_disable(lang=state["lang"])
                        add_log(tr("ap_log_off", desc=msg))
                    else:
                        do_patch(False)
                        ok, msg = autopatch_enable(targets, lang=state["lang"])
                        add_log(tr("ap_log_on" if ok else "ap_log_err", desc=msg))
                    cached_autopatch = autopatch_status()
                elif act == "check":
                    do_check_port()
                elif act == "refresh":
                    refresh_cache(log_it=True)
                elif act == "update_app":
                    nonlocal restart_after_update
                    def _on_st(m: str) -> None:
                        add_log(m)
                        render()
                    updated, should_restart, msg = self_update(on_status=_on_st, lang=state["lang"])
                    add_log(msg)
                    if updated and should_restart:
                        restart_after_update = True
                        return 0
                elif act == "mode":
                    idx = modes.index(state["mode"]) if state["mode"] in modes else 0
                    state["mode"] = modes[(idx + 1) % len(modes)]
                    save_cur()
                    refresh_proxy_cache()
                    add_log(tr("tui_mode", mode=mode_label(state["mode"])))
                elif act == "edit_proxy":
                    nh = prompt_input(tr("host").rstrip(":"), state["host"])
                    if nh:
                        state["host"] = nh
                    np = prompt_input(tr("port").rstrip(":"), str(state["port"]))
                    if np and np.isdigit() and 1 <= int(np) <= 65535:
                        state["port"] = int(np)
                    save_cur()
                    refresh_proxy_cache()
                    add_log(tr("tui_saved", host=state["host"], port=state["port"]))
                elif act == "lang":
                    idx = SUPPORTED_LANGS.index(state["lang"]) if state["lang"] in SUPPORTED_LANGS else 0
                    state["lang"] = SUPPORTED_LANGS[(idx + 1) % len(SUPPORTED_LANGS)]
                    save_cur()
                    refresh_proxy_cache()
                elif act == "quit":
                    return 0

    rc = curses.wrapper(_tui_main)
    if restart_after_update:
        cmd = _self_command() + ["tui"]
        try:
            os.execv(cmd[0], cmd)
        except Exception:
            print("Agy Unlock updated. Please run agy-unlock again.")
    return rc


# ---------------------------------------------------------------------------
# Smoke test (для CI)
# ---------------------------------------------------------------------------

def _run_smoke_test(args) -> int:
    targets = discover_targets(args.antigravity_dir, args.language_server, args.agy)
    settings = load_settings()
    saved_to = save_settings(settings)
    proxy, why = resolve_proxy(args)
    gui_ok = _can_start_gui()
    report = {
        "app": APP_NAME,
        "version": APP_VERSION,
        "frozen": bool(getattr(sys, "frozen", False)),
        "platform": sys.platform,
        "settings_path": str(saved_to),
        "targets_count": len(targets),
        "proxy": proxy,
        "proxy_reason": why,
        "gui_available": gui_ok,
    }
    report_path = getattr(args, "smoke_report", None)
    if report_path:
        rp = Path(report_path)
        rp.parent.mkdir(parents=True, exist_ok=True)
        rp.write_text(json.dumps(report, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(json.dumps(report, ensure_ascii=False, indent=2))
    return 0


# ---------------------------------------------------------------------------
# CLI
# ---------------------------------------------------------------------------

def build_parser() -> argparse.ArgumentParser:
    p = argparse.ArgumentParser(
        prog="agy_unlock.py",
        description="Agy Unlock — локальный разблокировщик Antigravity / Agy CLI (ineligible -> inexigible).",
        epilog=f"Без аргументов запускается GUI. Настройки: {SETTINGS_FILE_NAME} "
               f"(по умолчанию {DEFAULT_PROXY_HOST}:{DEFAULT_PROXY_PORT}, режим auto).",
    )
    p.add_argument("--antigravity-dir", help="папка установки Antigravity (где resources/bin)")
    p.add_argument("--language-server", help="путь к language_server(.exe) вручную")
    p.add_argument("--agy", help="путь к agy(.exe) вручную")
    p.add_argument("--proxy", help="явный URL прокси (перекрывает настройки; например http://127.0.0.1:8000)")
    p.add_argument("--no-proxy", action="store_true", help="запустить без прокси")
    p.add_argument("--proxy-host", help="хост прокси для режима auto/on (перекрывает настройки)")
    p.add_argument("--port", type=int, help="порт прокси для режима auto/on (перекрывает настройки)")
    p.add_argument("--proxy-mode", choices=["auto", "on", "off"], help="режим прокси (перекрывает настройки)")
    p.add_argument("--json", action="store_true", help="вывод status в JSON")
    p.add_argument("--smoke-test", action="store_true", help="проверка запуска (для CI)")
    p.add_argument("--smoke-report", help="путь для JSON-отчёта --smoke-test")
    p.add_argument("command", choices=["status", "patch", "unpatch", "autopatch", "update", "run", "gui", "tui", "help"], nargs="?", default=None)
    p.add_argument("rest", nargs=argparse.REMAINDER, help="для run: [desktop|cli] [-- аргументы agy]; для autopatch: [on|off|status]")
    return p


def parse_run(rest: list[str]) -> tuple[Optional[str], list[str]]:
    rest = list(rest)
    kind: Optional[str] = None
    if rest and rest[0] in ("desktop", "cli"):
        kind = rest.pop(0)
    elif rest and rest[0] in ("agy", "cli"):
        kind = "cli"
        rest.pop(0)
    if rest and rest[0] == "--":
        rest.pop(0)
    return kind, rest


def main(argv: Optional[list[str]] = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)

    if args.smoke_test:
        return _run_smoke_test(args)

    if args.command == "help":
        parser.print_help()
        return 0

    if args.command is None:
        if _can_start_gui():
            return run_gui(args)
        if _can_start_tui():
            return run_tui(args)
        args.command = "status"

    if args.command == "gui":
        return run_gui(args)

    if args.command == "tui":
        return run_tui(args)

    targets = discover_targets(args.antigravity_dir, args.language_server, args.agy)

    if args.command == "status":
        show_desktop = not (args.agy or args.language_server) or bool(args.antigravity_dir)
        return print_status(targets, as_json=args.json, show_desktop=show_desktop)

    if args.command in ("patch", "unpatch"):
        if not targets:
            print("Ничего не найдено. Укажи --antigravity-dir / --language-server / --agy.", file=sys.stderr)
            return 1
        undo = args.command == "unpatch"
        print("Откат:" if undo else "Патч:")
        ok_any = False
        for t in targets:
            try:
                changed, msg = patch_target(t, undo=undo)
                print(f"  {t.label}: {msg}")
                ok_any = ok_any or changed
            except Exception as e:
                print(f"  {t.label}: ОШИБКА: {e}", file=sys.stderr)
                return 2
        return 0 if ok_any or targets else 1

    if args.command == "autopatch":
        sub = (args.rest[0].lower() if args.rest else "status")
        if sub == "on":
            if not targets:
                print("Ничего не найдено. Укажи --antigravity-dir / --language-server / --agy.", file=sys.stderr)
                return 1
            for t in targets:
                try:
                    _, msg = patch_target(t, undo=False)
                    print(f"  {t.label}: {msg}")
                except Exception as e:
                    print(f"  {t.label}: ОШИБКА: {e}", file=sys.stderr)
            ok, desc = autopatch_enable(targets)
            print(f"Auto-patch: {'ON' if ok else 'ERROR'} ({desc})")
            return 0 if ok else 1
        if sub == "off":
            ok, desc = autopatch_disable()
            print(f"Auto-patch: OFF ({desc})")
            return 0 if ok else 1
        enabled, desc = autopatch_status()
        print(f"Auto-patch: {'ON' if enabled else 'OFF'} ({desc})")
        return 0

    if args.command == "update":
        cli_lang = load_settings().get("lang", "ru")
        updated, _, msg = self_update(on_status=lambda m: print(m), lang=cli_lang)
        print(msg)
        is_latest = msg == _tr(cli_lang, "upd_latest", ver=APP_VERSION)
        return 0 if (updated or is_latest) else 1

    if args.command == "run":
        kind, extra = parse_run(args.rest)
        return run_client(args, kind, extra)

    parser.print_help()
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

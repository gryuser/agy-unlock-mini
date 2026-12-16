import json
import os
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))

import agy_unlock


class TestSettings(unittest.TestCase):
    def test_validate_and_roundtrip(self) -> None:
        with tempfile.TemporaryDirectory() as td:
            cfg = Path(td) / "nested" / "settings.json"
            with mock.patch.dict(os.environ, {"AGY_UNLOCK_SETTINGS": str(cfg)}):
                saved_path = agy_unlock.save_settings({
                    "proxy_host": " 127.0.0.1 ",
                    "proxy_port": "10809",
                    "proxy_mode": "on",
                    "lang": "fa",
                    "theme": "light",
                })
                self.assertEqual(saved_path, cfg)
                loaded = agy_unlock.load_settings()
                self.assertEqual(loaded, {
                    "proxy_host": "127.0.0.1",
                    "proxy_port": 10809,
                    "proxy_mode": "on",
                    "lang": "fa",
                    "theme": "light",
                })

    def test_invalid_settings_fallback(self) -> None:
        out = agy_unlock._validate_settings({
            "proxy_host": "",
            "proxy_port": 99999,
            "proxy_mode": "bogus",
        })
        self.assertEqual(out, agy_unlock.default_settings())


class TestProxyHelpers(unittest.TestCase):
    def test_build_proxy_url(self) -> None:
        self.assertEqual(agy_unlock.build_proxy_url("127.0.0.1", 8000), "http://127.0.0.1:8000")
        self.assertEqual(agy_unlock.build_proxy_url("socks5://127.0.0.1", 1080), "socks5://127.0.0.1:1080")
        self.assertEqual(agy_unlock.build_proxy_url("http://127.0.0.1:9000", 8000), "http://127.0.0.1:9000")

    def test_pick_windows_proxy(self) -> None:
        self.assertEqual(agy_unlock._pick_windows_proxy("127.0.0.1:8000"), "http://127.0.0.1:8000")
        self.assertEqual(
            agy_unlock._pick_windows_proxy("http=127.0.0.1:8080;https=127.0.0.1:8443"),
            "http://127.0.0.1:8443",
        )
        self.assertEqual(agy_unlock._pick_windows_proxy("socks=127.0.0.1:1080"), "socks5://127.0.0.1:1080")

    def test_resolve_proxy_modes(self) -> None:
        proxy, _ = agy_unlock.resolve_proxy_settings("127.0.0.1", 8000, "off")
        self.assertIsNone(proxy)

        with mock.patch.object(agy_unlock, "is_port_open", return_value=False):
            proxy_on, _ = agy_unlock.resolve_proxy_settings("127.0.0.1", 8000, "on")
            self.assertEqual(proxy_on, "http://127.0.0.1:8000")


class TestBinaryPatch(unittest.TestCase):
    def test_patch_and_unpatch_roundtrip(self) -> None:
        with tempfile.TemporaryDirectory() as td:
            bin_path = Path(td) / "language_server.exe"
            original = b"MZ" + b"\x00" * 64 + b"foo_ineligible_bar_ineligible_baz"
            bin_path.write_bytes(original)

            target = agy_unlock.Target(
                kind="language_server",
                label="language_server.exe",
                path=bin_path,
                resolved=bin_path,
            )

            info0 = agy_unlock.inspect_binary(bin_path)
            self.assertEqual(info0["state"], "unpatched")
            self.assertEqual(info0["from"], 2)
            self.assertEqual(info0["to"], 0)

            with mock.patch.object(agy_unlock, "_ensure_macos_signature", return_value=None):
                changed, _ = agy_unlock.patch_target(target, undo=False)
                self.assertTrue(changed)
                info1 = agy_unlock.inspect_binary(bin_path)
                self.assertEqual(info1["state"], "patched")
                self.assertEqual(info1["from"], 0)
                self.assertEqual(info1["to"], 2)

                changed_again, _ = agy_unlock.patch_target(target, undo=False)
                self.assertFalse(changed_again)

                undone, _ = agy_unlock.patch_target(target, undo=True)
                self.assertTrue(undone)
                self.assertEqual(bin_path.read_bytes(), original)


class TestSmokeCli(unittest.TestCase):
    def test_smoke_test_flag(self) -> None:
        with tempfile.TemporaryDirectory() as td:
            cfg = Path(td) / "settings.json"
            report = Path(td) / "smoke.json"
            with mock.patch.dict(os.environ, {"AGY_UNLOCK_SETTINGS": str(cfg)}):
                rc = agy_unlock.main(["--smoke-test", "--smoke-report", str(report)])
            self.assertEqual(rc, 0)
            data = json.loads(report.read_text(encoding="utf-8"))
            self.assertEqual(data["app"], agy_unlock.APP_NAME)
            self.assertEqual(data["version"], agy_unlock.APP_VERSION)

    def test_tui_parser_and_tty_check(self) -> None:
        args = agy_unlock.build_parser().parse_args(["tui"])
        self.assertEqual(args.command, "tui")
        with mock.patch.object(agy_unlock.sys.stdin, "isatty", return_value=False):
            self.assertFalse(agy_unlock._can_start_tui())

    def test_autopatch_parser_and_linux_systemd_unit(self) -> None:
        args = agy_unlock.build_parser().parse_args(["autopatch", "on"])
        self.assertEqual(args.command, "autopatch")
        self.assertEqual(args.rest, ["on"])

        with tempfile.TemporaryDirectory() as td:
            fake_bin = Path(td) / "agy"
            fake_bin.write_bytes(b"ineligible")
            target = agy_unlock.Target("agy", "agy", fake_bin, fake_bin)
            with mock.patch.object(agy_unlock.sys, "platform", "linux"), \
                 mock.patch.dict(os.environ, {"XDG_CONFIG_HOME": td}), \
                 mock.patch.object(agy_unlock, "_run_systemctl_user", return_value=(True, "enabled")), \
                 mock.patch.object(agy_unlock, "_crontab_read", return_value=""):
                ok, desc = agy_unlock.autopatch_enable([target])
                self.assertTrue(ok)
                self.assertIn("systemd.path", desc)
                path_unit = Path(td) / "systemd" / "user" / f"{agy_unlock.AUTOPATCH_UNIT}.path"
                svc_unit = Path(td) / "systemd" / "user" / f"{agy_unlock.AUTOPATCH_UNIT}.service"
                self.assertTrue(path_unit.is_file())
                self.assertTrue(svc_unit.is_file())
                self.assertIn(f"PathChanged={fake_bin}", path_unit.read_text(encoding="utf-8"))

                enabled, st_desc = agy_unlock.autopatch_status()
                self.assertTrue(enabled)
                self.assertEqual(st_desc, "systemd.path")

                ok_off, _ = agy_unlock.autopatch_disable()
                self.assertTrue(ok_off)
                self.assertFalse(path_unit.exists())
                self.assertFalse(svc_unit.exists())

    def test_self_update_semver_and_uptodate(self) -> None:
        self.assertEqual(agy_unlock._parse_semver("v1.3.1"), (1, 3, 1))
        self.assertTrue(agy_unlock._parse_semver("v1.10.0") > agy_unlock._parse_semver("v1.3.1"))
        args = agy_unlock.build_parser().parse_args(["update"])
        self.assertEqual(args.command, "update")
        with mock.patch.object(agy_unlock, "fetch_latest_release", return_value=(f"v{agy_unlock.APP_VERSION}", [], None)):
            updated, restart, msg = agy_unlock.self_update(lang="en")
            self.assertFalse(updated)
            self.assertFalse(restart)
            self.assertIn("up to date", msg.lower())

    def test_i18n_completeness_and_no_russian_leak_on_en(self) -> None:
        import re
        ru_keys = set(agy_unlock.I18N["ru"].keys())
        for lang in agy_unlock.SUPPORTED_LANGS:
            self.assertEqual(set(agy_unlock.I18N[lang].keys()), ru_keys, f"Key mismatch in {lang}")

        with mock.patch.object(agy_unlock, "is_port_open", return_value=False), \
             mock.patch.object(agy_unlock, "detect_env_proxy", return_value=None), \
             mock.patch.object(agy_unlock, "detect_system_proxy", return_value=None):
            for mode in ("auto", "on", "off"):
                _, why = agy_unlock.resolve_proxy_settings("127.0.0.1", 8000, mode, lang="en")
                self.assertIsNone(re.search(r"[А-Яа-яЁё]", why), f"Cyrillic leaked in en ({mode}): {why}")

    def test_make_env_strips_pyinstaller_vars(self) -> None:
        with mock.patch.dict(os.environ, {
            "_MEIPASS2": "/tmp/_MEI123",
            "_PYI_APPLICATION_HOME_DIR": "/tmp/_MEI123",
            "TCL_LIBRARY": "/tmp/_MEI123/_tcl",
            "TK_LIBRARY": "/tmp/_MEI123/_tk",
        }):
            env = agy_unlock.make_env(None)
            self.assertNotIn("_MEIPASS2", env)
            self.assertNotIn("_PYI_APPLICATION_HOME_DIR", env)
            self.assertNotIn("TCL_LIBRARY", env)
            self.assertNotIn("TK_LIBRARY", env)


if __name__ == "__main__":
    unittest.main()

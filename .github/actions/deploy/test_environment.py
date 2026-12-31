import base64
import contextlib
import io
import os
from pathlib import Path
import subprocess
import sys
import unittest

from environment import build_environment


class EnvironmentTest(unittest.TestCase):
    def fixture(self):
        return {
            "APP_ORIGIN": "https://labs.example.test",
            "DB_PASSWORD": "database-fixture",
            "GRANT_SIGNING_KEY": base64.b64encode(bytes(32)).decode(),
            "OTP_HASH_KEY": base64.b64encode(bytes([8]) * 32).decode(),
            "SMTP_HOST": "smtp.example.test",
            "SMTP_PORT": "587",
            "SMTP_USERNAME": "fixture-user",
            "SMTP_PASSWORD": "fixture-password",
            "SMTP_FROM": "sender@example.test",
        }

    def test_literal_systemd_values(self):
        values = self.fixture()
        values["SMTP_PASSWORD"] = " space ' \" \\ $HOME `command` %n # ; "
        rendered = build_environment(values)
        self.assertIn(
            'SMTP_PASSWORD=" space \' \\" \\\\ \\$HOME \\`command\\` %n # ; "\n',
            rendered,
        )
        self.assertEqual(len(values), len(rendered.splitlines()))
        self.assertIn('GRANT_SIGNING_KEY="' + values["GRANT_SIGNING_KEY"] + '"\n', rendered)

    def test_smtp_is_required(self):
        values = self.fixture()
        for name in list(values):
            if name.startswith("SMTP_"):
                del values[name]
        with self.assertRaises(ValueError):
            build_environment(values)

    def test_invalid_settings_do_not_expose_values(self):
        for name, value in (
            ("SMTP_PASSWORD", "fixture-secret\nINJECTED=true"),
            ("SMTP_USERNAME", "fixture-secret\x00"),
            ("SMTP_FROM", "fixture-secret\r\n"),
            ("SMTP_PORT", "25"),
            ("SMTP_HOST", ""),
            ("GRANT_SIGNING_KEY", "fixture-secret"),
            ("OTP_HASH_KEY", "fixture-secret"),
            ("OTP_HASH_KEY", base64.b64encode(bytes(32)).decode()),
        ):
            with self.subTest(name=name, value=value):
                values = self.fixture()
                values[name] = value
                output = io.StringIO()
                with contextlib.redirect_stdout(output):
                    with self.assertRaises(ValueError) as raised:
                        build_environment(values)
                self.assertEqual("", output.getvalue())
                self.assertNotIn("fixture-secret", str(raised.exception))

    def test_cli_writes_nothing_on_failure(self):
        values = self.fixture()
        values["SMTP_PASSWORD"] = "fixture-secret\nINJECTED=true"
        result = subprocess.run(
            [sys.executable, str(Path(__file__).with_name("environment.py"))],
            env={**os.environ, **values},
            capture_output=True,
            text=True,
            check=False,
        )
        self.assertNotEqual(0, result.returncode)
        self.assertEqual("", result.stdout)
        self.assertNotIn("fixture-secret", result.stderr)


if __name__ == "__main__":
    unittest.main()

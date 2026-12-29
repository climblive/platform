import base64
import binascii
import os
import sys
import unicodedata


def build_environment(environ):
    names = (
        "APP_ORIGIN",
        "DB_PASSWORD",
        "GRANT_SIGNING_KEY",
        "OTP_HASH_KEY",
        "SMTP_HOST",
        "SMTP_PORT",
        "SMTP_USERNAME",
        "SMTP_PASSWORD",
        "SMTP_FROM",
    )
    values = {name: environ.get(name, "") for name in names}
    for name, value in values.items():
        if any(unicodedata.category(char) == "Cc" for char in value):
            raise ValueError(f"{name} must not contain control characters")
    if not values["APP_ORIGIN"] or not values["DB_PASSWORD"]:
        raise ValueError("APP_ORIGIN and DB_PASSWORD are required")
    try:
        seed = base64.b64decode(values["GRANT_SIGNING_KEY"], validate=True)
    except (binascii.Error, ValueError):
        raise ValueError("GRANT_SIGNING_KEY must encode a 32-byte seed") from None
    if len(seed) != 32:
        raise ValueError("GRANT_SIGNING_KEY must encode a 32-byte seed")
    try:
        otp_key = base64.b64decode(values["OTP_HASH_KEY"], validate=True)
    except (binascii.Error, ValueError):
        raise ValueError("OTP_HASH_KEY must encode a separate 32-byte key") from None
    if len(otp_key) != 32 or otp_key == seed:
        raise ValueError("OTP_HASH_KEY must encode a separate 32-byte key")
    smtp = [values[name] for name in names if name.startswith("SMTP_")]
    if not all(smtp):
        raise ValueError("SMTP settings are required for email authentication")
    if values["SMTP_PORT"] not in ("465", "587"):
        raise ValueError("SMTP_PORT must be 465 or 587")

    def quote(value):
        for char in ("\\", '"', "$", "`"):
            value = value.replace(char, "\\" + char)
        return '"' + value + '"'

    return "".join(f"{name}={quote(value)}\n" for name, value in values.items())


if __name__ == "__main__":
    try:
        output = build_environment(os.environ)
    except ValueError as error:
        sys.exit(str(error))
    sys.stdout.write(output)

#!/usr/bin/env python3
"""Public-client OIDC auth-code + PKCE helper for local Weir API tests."""
from __future__ import annotations

import argparse
import base64
import hashlib
import json
import os
import secrets
import sys
import urllib.parse
import urllib.request
from http.server import BaseHTTPRequestHandler, HTTPServer

AUTH = "https://authentik.0x2b.de/application/o/authorize/"
TOKEN = "https://authentik.0x2b.de/application/o/token/"
DEFAULT_REDIRECT = "http://127.0.0.1:8765/callback"


def load_env(path: str) -> tuple[str, str]:
    text = open(path).read()
    issuer = client_id = ""
    for line in text.splitlines():
        if line.startswith("auth.issuer="):
            issuer = line.split("=", 1)[1].strip()
        if line.startswith("auth.client_id="):
            client_id = line.split("=", 1)[1].strip()
    if not client_id:
        raise SystemExit("auth.client_id missing in .env")
    return issuer, client_id


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--env", default="/home/felix/code/weir/.env")
    ap.add_argument("--redirect", default=DEFAULT_REDIRECT)
    ap.add_argument("--out", required=True)
    ap.add_argument("--url-file", required=True)
    ap.add_argument("--err-file", required=True)
    ap.add_argument("--timeout", type=int, default=300)
    args = ap.parse_args()

    _, client_id = load_env(args.env)
    for p in (args.out, args.url_file, args.err_file):
        if os.path.exists(p):
            os.remove(p)

    verifier = base64.urlsafe_b64encode(secrets.token_bytes(32)).rstrip(b"=").decode()
    challenge = base64.urlsafe_b64encode(hashlib.sha256(verifier.encode()).digest()).rstrip(b"=").decode()
    state = secrets.token_urlsafe(16)
    q = urllib.parse.urlencode(
        {
            "response_type": "code",
            "client_id": client_id,
            "redirect_uri": args.redirect,
            "scope": "openid profile email",
            "code_challenge": challenge,
            "code_challenge_method": "S256",
            "state": state,
        }
    )
    auth_url = f"{AUTH}?{q}"
    open(args.url_file, "w").write(auth_url)
    print("AUTH_URL=" + auth_url, flush=True)
    print("REDIRECT_URI=" + args.redirect, flush=True)

    done = {"ok": False}

    class Handler(BaseHTTPRequestHandler):
        def log_message(self, *a):  # noqa: ANN002
            return

        def do_GET(self):  # noqa: N802
            u = urllib.parse.urlparse(self.path)
            if u.path != "/callback":
                self.send_response(404)
                self.end_headers()
                return
            qs = urllib.parse.parse_qs(u.query)
            if qs.get("state", [None])[0] != state:
                open(args.err_file, "w").write("state mismatch")
                self.send_response(400)
                self.end_headers()
                self.wfile.write(b"state mismatch")
                done["ok"] = True
                return
            if "error" in qs:
                msg = qs["error"][0] + ": " + qs.get("error_description", [""])[0]
                open(args.err_file, "w").write(msg)
                self.send_response(400)
                self.end_headers()
                self.wfile.write(b"auth error")
                done["ok"] = True
                return
            code = qs.get("code", [None])[0]
            data = urllib.parse.urlencode(
                {
                    "grant_type": "authorization_code",
                    "client_id": client_id,
                    "code": code,
                    "redirect_uri": args.redirect,
                    "code_verifier": verifier,
                }
            ).encode()
            req = urllib.request.Request(
                TOKEN, data=data, headers={"Content-Type": "application/x-www-form-urlencoded"}
            )
            try:
                with urllib.request.urlopen(req, timeout=30) as resp:
                    body = resp.read()
                open(args.out, "wb").write(body)
                self.send_response(200)
                self.end_headers()
                self.wfile.write(b"OK - login captured for Weir tests. You can close this tab.")
            except Exception as e:  # noqa: BLE001
                err = b""
                if hasattr(e, "read"):
                    try:
                        err = e.read()  # type: ignore[attr-defined]
                    except Exception:  # noqa: BLE001
                        err = str(e).encode()
                else:
                    err = str(e).encode()
                open(args.err_file, "wb").write(err or b"token exchange failed")
                self.send_response(500)
                self.end_headers()
                self.wfile.write(b"token exchange failed")
            done["ok"] = True

    host, _, port_s = args.redirect.removeprefix("http://").partition("/")
    host, _, port = host.partition(":")
    port = int(port or "80")
    httpd = HTTPServer((host, port), Handler)
    httpd.timeout = 1
    print(f"Listening on {args.redirect} for up to {args.timeout}s...", flush=True)
    for _ in range(args.timeout):
        httpd.handle_request()
        if done["ok"]:
            break
    else:
        open(args.err_file, "w").write("timeout waiting for callback")
    print("done out=%s err=%s" % (os.path.exists(args.out), os.path.exists(args.err_file)), flush=True)
    if not os.path.exists(args.out):
        sys.exit(1)


if __name__ == "__main__":
    main()

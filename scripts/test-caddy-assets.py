#!/usr/bin/env python3
"""Exercise Docker Proxy's generated routes with a custom Caddy binary and loopback upstreams."""
import collections
import contextlib
import gzip
import http.client
import http.server
import os
import pathlib
import re
import socket
import subprocess
import sys
import tempfile
import threading
import time
import urllib.parse

PUBLIC_HOSTS = (
    "localhost", "auth.localhost", "home.localhost", "files.localhost",
    "shared-files.localhost", "notes.localhost", "shared-notes.localhost", "chess.localhost",
    "shared-chess.localhost", "sudoku.localhost", "planner.localhost", "devtools.localhost", "collections.localhost", "watchtower.localhost",
)
COUNTS = collections.Counter()


class Upstream(http.server.BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def do_GET(self):
        host = self.headers["Host"]
        path = urllib.parse.urlsplit(self.path).path
        if path in ("/forward_auth", "/forward_auth/admin"):
            COUNTS["gateway", path] += 1
            assert not any(self.headers.get(f"X-Auth-Request-{key}") for key in ("User", "Name", "Token"))
            if path.endswith("/admin"):
                assert not self.headers.get("Remote-User")
            cookies = ("admin=1",) if path.endswith("/admin") else ("admin=1", "user=1")
            status = 200 if self.headers.get("Cookie") in cookies else 403
            self.send_response(status)
            if status == 200:
                self.send_header("X-Auth-Request-User", "fixture-user")
                self.send_header("X-Auth-Request-Name", "fixture-name")
                self.send_header("X-Auth-Request-Token", "fixture-token")
            self.end_headers()
            return

        COUNTS[host, path] += 1
        headers = {}
        body = host.encode() + b" bundle"
        status = 200
        if path == "/_auth/callback" or path == "/":
            headers = {"Content-Type": "text/html", "Cache-Control": "no-store"}
            body = b"<html>app</html>"
            if host == "whoami.localhost":
                assert not self.headers.get("Cookie") and not self.headers.get("X-Auth-Request-Token")
                assert self.headers.get("X-Auth-Request-User") == "fixture-user"
            elif host not in ("localhost", "auth.localhost") and not host.startswith("shared-"):
                assert self.headers.get("X-Auth-Request-User") == "fixture-user"
                assert self.headers.get("X-Auth-Request-Name") == "fixture-name"
                assert self.headers.get("X-Auth-Request-Token") == "fixture-token"
        elif path in ("/s/fixture", "/g", "/guest-sessions", "/play/fixture", "/watch/fixture"):
            assert not any(self.headers.get(f"X-Auth-Request-{key}") for key in ("User", "Name", "Token"))
            assert self.headers.get("Cookie") == "share=1"
            body = b"capability"
        elif path in ("/static/missing.css", "/assets/missing-12345678.js"):
            status = 404
        elif path == "/assets/fallback-12345678.js":
            headers = {"Content-Type": "text/html", "Cache-Control": "public, max-age=300"}
        elif path == "/assets/cookie-12345678.js":
            headers = {"Content-Type": "application/javascript", "Set-Cookie": "fixture=1"}
        else:
            assert not self.headers.get("Authorization") and not self.headers.get("Cookie")
            assert not self.headers.get("X-Auth-Request-Token")
            if host != "logs.localhost":
                assert not self.headers.get("X-Auth-Request-User")
            else:
                assert self.headers.get("X-Auth-Request-User") == "fixture-user"
            headers = {
                "Content-Type": "text/css" if path.endswith(".css") else "application/javascript",
                "Cache-Control": "public, max-age=60, s-maxage=300",
                "Vary": "Accept-Encoding",
            }
            if path == "/static/revalidate.css":
                headers["Cache-Control"] = "public, max-age=1, s-maxage=1"
                headers["ETag"] = '"fixture-v1"'
                if self.headers.get("If-None-Match") == headers["ETag"]:
                    status, body = 304, b""
            if self.headers.get("Range"):
                status, body = 206, body[:2]
                headers["Content-Range"] = "bytes 0-1/32"
            elif self.headers.get("Accept-Encoding") == "gzip":
                body = gzip.compress(body, mtime=0)
                headers["Content-Encoding"] = "gzip"
        self.send_response(status)
        for key, value in headers.items():
            self.send_header(key, value)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        if self.command != "HEAD":
            self.wfile.write(body)

    do_HEAD = do_GET
    do_POST = do_GET


def request(port, host, path, method="GET", **headers):
    conn = http.client.HTTPConnection("127.0.0.1", port, timeout=4)
    try:
        conn.request(method, path, headers={"Host": host, **headers})
        response = conn.getresponse()
        return response.status, response.getheaders(), response.read()
    finally:
        conn.close()


@contextlib.contextmanager
def caddy(binary, directory, config, port, policy):
    log = directory / "caddy.log"
    env = dict(os.environ, CADDY_STATIC_CACHE_POLICY=policy, LOCAL_PORT=str(port),
               DOZZLE_IMAGE_TAG="v11.4.3", XDG_DATA_HOME=str(directory),
               XDG_CONFIG_HOME=str(directory))
    with log.open("w") as output:
        child = subprocess.Popen(
            [binary, "run", "--config", str(config), "--adapter", "caddyfile"],
            stdout=output, stderr=subprocess.STDOUT, env=env,
        )
        try:
            for _ in range(80):
                try:
                    with socket.create_connection(("127.0.0.1", port), timeout=.2):
                        break
                except OSError:
                    if child.poll() is not None:
                        break
                    time.sleep(.05)
            else:
                raise RuntimeError("Caddy did not start")
            if child.poll() is not None:
                raise RuntimeError("Caddy exited during setup")
            yield env
        except BaseException:
            print(log.read_text(), file=sys.stderr)
            raise
        finally:
            if child.poll() is None:
                child.terminate()
                child.wait(timeout=10)


def free_port():
    with socket.socket() as listener:
        listener.bind(("127.0.0.1", 0))
        return listener.getsockname()[1]


def main(binary, generated_config):
    upstream = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Upstream)
    threading.Thread(target=upstream.serve_forever, daemon=True).start()
    destination = f"127.0.0.1:{upstream.server_port}"
    port, admin = free_port(), free_port()
    with tempfile.TemporaryDirectory(prefix="razcloud-caddy-test-") as temp:
        directory = pathlib.Path(temp)
        config = directory / "Caddyfile"
        source = pathlib.Path(generated_config).read_text().replace("/cache/badger", str(directory / "cache"))
        source = re.sub(r"(?m)^(http://[^\s:]+):\d+", rf"\g<1>:{port}", source)
        source = re.sub(r"(?:access-gateway|(?:\d{1,3}\.){3}\d{1,3}|\[[0-9a-fA-F:]+\]):(?:8080|80)\b",
                        destination, source)
        config.write_text(f"{{\n\tadmin 127.0.0.1:{admin}\n\tdefault_bind 127.0.0.1\n}}\n" + source)

        with caddy(binary, directory, config, port, "asset_cache_disk") as env:
            for host in PUBLIC_HOSTS:
                path = "/landing.css" if host in ("localhost", "home.localhost") else "/static/test.css"
                credentials = {"Cookie": "fake=1", "Authorization": "fixture", "X-Auth-Request-User": "fake"}
                first = request(port, host, path, **credentials)
                second = request(port, host, path, **credentials)
                assert first[0] == second[0] == 200 and first[2] == second[2] == host.encode() + b" bundle"
                assert COUNTS[host, path] == 1, (host, COUNTS)
                assert "hit" in dict(second[1]).get("Cache-Status", ""), second
            assert sum(count for (host, _), count in COUNTS.items() if host == "gateway") == 0

            host, path = "files.localhost", "/static/test.css"
            for _ in range(2):
                assert request(port, host, path + "?v=unreviewed")[0] == 200
                assert request(port, host, path, Range="bytes=0-1")[0] == 206
            assert COUNTS[host, path] == 5
            assert request(port, host, path, "HEAD")[2] == b""
            compressed = request(port, host, path, **{"Accept-Encoding": "gzip"})
            assert gzip.decompress(compressed[2]) == host.encode() + b" bundle"
            assert request(port, host, path, **{"Accept-Encoding": "gzip"})[2] == compressed[2]
            assert COUNTS[host, path] == 7
            assert request(port, host, "/static/missing.css")[0] == 404
            assert request(port, host, "/static/missing.css")[0] == 404
            assert COUNTS[host, "/static/missing.css"] == 2
            revalidate = "/static/revalidate.css"
            original = request(port, host, revalidate)
            assert original[0] == 200
            assert request(port, host, revalidate, **{"If-None-Match": '"fixture-v1"'})[0] == 304
            assert COUNTS[host, revalidate] == 1
            assert request(port, host, "/_auth/callback")[0] == 403
            assert COUNTS["gateway", "/forward_auth"] == 1
            assert COUNTS[host, "/_auth/callback"] == 0
            for shared in ("shared-files.localhost", "shared-notes.localhost", "shared-chess.localhost"):
                assert request(port, shared, "/api/private")[0] == 404
                assert request(port, shared, "/_auth/callback")[0] == 404

            forged = {"X-Auth-Request-User": "fake", "X-Auth-Request-Name": "fake",
                      "X-Auth-Request-Token": "fake", "Remote-User": "fake"}
            for app in ("files", "notes"):
                assert request(port, f"shared-{app}.localhost", "/s/fixture", Cookie="share=1", **forged)[0] == 200
            for path, method in (("/g", "POST"), ("/guest-sessions", "POST"),
                                 ("/play/fixture", "GET"), ("/watch/fixture", "GET")):
                assert request(port, "shared-chess.localhost", path, method, Cookie="share=1", **forged)[0] == 200
            for app in ("home", "whoami", "files", "notes", "chess", "sudoku", "planner", "devtools", "collections", "watchtower"):
                for path in ("/", "/_auth/callback"):
                    assert request(port, f"{app}.localhost", path, **forged)[0] == 403
                    assert request(port, f"{app}.localhost", path, Cookie="user=1", **forged)[0] == 200
                assert request(port, f"{app}.localhost", "/static/test.css", "POST", **forged)[0] == 403

            logs, chunk = "logs.localhost", "/assets/main-12345678.js"
            for _ in range(2):
                status, headers, _ = request(port, logs, chunk, Cookie="admin=1")
                assert status == 200 and dict(headers)["Cache-Control"] == "private, no-store"
            assert request(port, logs, chunk)[0] == 403
            assert COUNTS["gateway", "/forward_auth/admin"] == 3
            assert COUNTS[logs, chunk] == 1
            assert request(port, logs, chunk, Cookie="user=1", **forged)[0] == 403
            assert request(port, logs, "/_auth/callback", Cookie="user=1", **forged)[0] == 403
            assert request(port, logs, "/_auth/callback", Cookie="admin=1", **forged)[0] == 200
            for filename, status in (("fallback", 200), ("cookie", 200), ("missing", 404)):
                path = f"/assets/{filename}-12345678.js"
                for _ in range(2):
                    assert request(port, logs, path, Cookie="admin=1")[0] == status
                assert COUNTS[logs, path] == 2

            subprocess.run([binary, "reload", "--force", "--address", f"127.0.0.1:{admin}",
                            "--config", str(config), "--adapter", "caddyfile"], env=env, check=True)
            assert request(port, "localhost", "/landing.css")[0] == 200
            assert COUNTS["localhost", "/landing.css"] == 1

            time.sleep(1.1)
            fresh = request(port, host, revalidate)
            assert fresh[0] == 200 and fresh[2] == original[2]
            assert COUNTS[host, revalidate] == 2

        with caddy(binary, directory, config, port, "asset_cache_disk"):
            assert request(port, "localhost", "/landing.css")[0] == 200
            assert COUNTS["localhost", "/landing.css"] == 1

        (directory / "cache").rename(directory / "cache-previous")
        (directory / "cache").write_text("unusable cache path")
        with caddy(binary, directory, config, port, "asset_cache_off"):
            for _ in range(2):
                status, headers, _ = request(port, "localhost", "/landing.css")
                assert status == 200 and dict(headers)["Cache-Control"] == "no-store"
            assert COUNTS["localhost", "/landing.css"] == 3
    upstream.shutdown()
    print("Caddy public, admin, expiry, reload, restart, and disabled-cache checks passed.")


if __name__ == "__main__":
    if len(sys.argv) != 3:
        sys.exit("usage: test-caddy-assets.py /path/to/caddy /path/to/generated.caddy")
    main(sys.argv[1], sys.argv[2])

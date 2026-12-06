from http.client import HTTPConnection
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from tempfile import TemporaryDirectory
from threading import Thread
import shutil
import subprocess
import sys
import time


source = Path(__file__).resolve().parent
binary = Path(sys.argv[1]).resolve()
calls = []


class Capture(BaseHTTPRequestHandler):
    def do_GET(self):
        calls.append((self.command, self.path, dict(self.headers)))
        self.send_response(204)
        self.end_headers()

    do_HEAD = do_GET

    def log_message(self, *args):
        pass


def request(method, path):
    with_scope = HTTPConnection("127.0.0.1", 18080, timeout=1)
    try:
        with_scope.request(method, path, headers={
            "Authorization": "Bearer synthetic",
            "Cookie": "session=synthetic",
            "X-Api-Key": "synthetic",
        })
        response = with_scope.getresponse()
        response.read()
        return response.status, response.getheader("Allow")
    finally:
        with_scope.close()


server = ThreadingHTTPServer(("127.0.0.1", 18081), Capture)
Thread(target=server.serve_forever, daemon=True).start()
try:
    with TemporaryDirectory() as temporary:
        root = Path(temporary)
        install = root / "plugins-local/src/github.com/shisan12323/giky-public-catalog-traefik"
        install.mkdir(parents=True)
        for name in ("go.mod", ".traefik.yml", "catalog.go"):
            shutil.copyfile(source / name, install / name)
        (root / "config.yml").write_text("""
global:
  checkNewVersion: false
  sendAnonymousUsage: false
entryPoints:
  local:
    address: 127.0.0.1:18080
providers:
  file:
    filename: routes.yml
experimental:
  localPlugins:
    gikypublic:
      moduleName: github.com/shisan12323/giky-public-catalog-traefik
""")
        (root / "routes.yml").write_text("""
http:
  routers:
    demo:
      entryPoints: [local]
      rule: PathPrefix(`/`)
      service: fixture
      middlewares: [giky-catalog]
  middlewares:
    giky-catalog:
      plugin:
        gikypublic:
          catalogPath: /api/catalog
  services:
    fixture:
      loadBalancer:
        servers:
          - url: http://127.0.0.1:18081
""")
        with (root / "gateway.log").open("w+") as logs:
            process = subprocess.Popen([binary, "--configFile=config.yml"], cwd=root, stdout=logs, stderr=logs)
            try:
                status = None
                for _ in range(50):
                    try:
                        status, _ = request("GET", "/api/catalog?doNotForward=synthetic")
                        if status == 204:
                            break
                    except OSError:
                        pass
                    if process.poll() is not None:
                        break
                    time.sleep(0.2)
                else:
                    status = None
                assert status == 204
                assert request("HEAD", "/api/catalog")[0] == 204
                assert request("POST", "/api/catalog") == (405, "GET, HEAD")
                assert request("GET", "/v1/tasks/fixture")[0] == 404
                assert [item[:2] for item in calls] == [("GET", "/api/catalog"), ("HEAD", "/api/catalog")]
                for _, _, headers in calls:
                    assert {"authorization", "cookie", "x-api-key"}.isdisjoint({key.lower() for key in headers})
            except BaseException:
                logs.seek(0)
                print(logs.read())
                raise
            finally:
                process.terminate()
                process.wait(timeout=5)
finally:
    server.shutdown()
    server.server_close()
print("Traefik 3.8.0 loaded the Yaegi plugin and verified a credential-free local catalog route.")

"""Counts requests in memory, so a resumed microVM continues its count and a
new one starts again. Serves the lifecycle hooks on port 9000."""

import json
import os
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

state = {"count": 0, "hooks": [], "payload": None, "user": os.getuid(), "greeting": os.environ.get("GREETING")}


class Handler(BaseHTTPRequestHandler):
    def answer(self):
        body = json.dumps({**state, "time": int(time.time())}).encode()
        self.send_response(200)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        state["count"] += 1
        self.answer()

    def do_POST(self):
        body = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        state["hooks"].append(self.path.rsplit("/", 1)[-1])
        state["payload"] = body.get("runHookPayload", state["payload"])
        self.answer()


app = ThreadingHTTPServer(("", 8080), Handler)
# The hooks listen last: once "ready" answers, the application does too.
threading.Thread(target=ThreadingHTTPServer(("127.0.0.1", 9000), Handler).serve_forever).start()
app.serve_forever()

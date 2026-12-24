"""GREETING follows Braise live; COLOR is an ordinary variable, read at the start."""

import json
import os
import signal
import sys
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

from braise_hot import get, on


def check(text):
    if text is not None and len(text) > 80:
        raise ValueError("GREETING : 80 caractères au plus")


class Page(BaseHTTPRequestHandler):
    def do_GET(self):
        body = json.dumps({"greeting": get("GREETING", "hello"), "color": os.environ.get("COLOR")}).encode()
        self.send_response(200)
        self.send_header("content-type", "application/json")
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args):
        pass


on("GREETING", check)
signal.signal(signal.SIGTERM, lambda *_: sys.exit(0))
ThreadingHTTPServer(("", 3000), Page).serve_forever()

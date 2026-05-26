import threading
import logging
import queue
from http.server import HTTPServer, BaseHTTPRequestHandler
from socketserver import ThreadingMixIn
from app.utils.config import DEFAULT_WEB_PORT
from app.web.player_page import get_player_html

logger = logging.getLogger(__name__)


class ThreadingHTTPServer(ThreadingMixIn, HTTPServer):
    daemon_threads = True
    allow_reuse_address = True


class FLVBroadcaster:
    """Thread-safe broadcaster that distributes FLV data to all connected web clients."""

    def __init__(self):
        self._clients = []
        self._lock = threading.Lock()
        self._header_buffer = bytearray()
        self._header_complete = False

    def feed_header(self, data):
        if not self._header_complete:
            self._header_buffer.extend(data)

    def mark_header_complete(self):
        self._header_complete = True

    def get_header(self):
        return bytes(self._header_buffer) if self._header_buffer else None

    def add_client(self, client_queue):
        with self._lock:
            self._clients.append(client_queue)
        logger.info(f"Web viewer connected, total: {len(self._clients)}")

    def remove_client(self, client_queue):
        with self._lock:
            if client_queue in self._clients:
                self._clients.remove(client_queue)
        logger.info(f"Web viewer disconnected, total: {len(self._clients)}")

    def broadcast(self, data):
        with self._lock:
            dead = []
            for cq in self._clients:
                try:
                    cq.put_nowait(data)
                except queue.Full:
                    dead.append(cq)
            for cq in dead:
                self._clients.remove(cq)

    def clear(self):
        with self._lock:
            for cq in self._clients:
                try:
                    cq.put_nowait(None)
                except queue.Full:
                    pass
            self._clients.clear()
            self._header_buffer = bytearray()
            self._header_complete = False

    @property
    def client_count(self):
        with self._lock:
            return len(self._clients)


# Global broadcaster instance
broadcaster = FLVBroadcaster()


class StreamHandler(BaseHTTPRequestHandler):

    def log_message(self, format, *args):
        pass

    def do_GET(self):
        if self.path == "/" or self.path == "/index.html":
            self._serve_player()
        elif self.path == "/live/stream.flv":
            self._serve_flv_stream()
        else:
            self.send_error(404)

    def _serve_player(self):
        host = self.headers.get("Host", "localhost")
        html = get_player_html(host)
        content = html.encode("utf-8")
        self.send_response(200)
        self.send_header("Content-Type", "text/html; charset=utf-8")
        self.send_header("Content-Length", str(len(content)))
        self.send_header("Access-Control-Allow-Origin", "*")
        self.end_headers()
        self.wfile.write(content)

    def _serve_flv_stream(self):
        self.send_response(200)
        self.send_header("Content-Type", "video/x-flv")
        self.send_header("Cache-Control", "no-cache, no-store")
        self.send_header("Connection", "keep-alive")
        self.send_header("Access-Control-Allow-Origin", "*")
        self.end_headers()

        client_queue = queue.Queue(maxsize=1000)
        broadcaster.add_client(client_queue)

        try:
            # Send accumulated header (FLV header + metadata + sequence configs)
            header = broadcaster.get_header()
            if header:
                self.wfile.write(header)
                self.wfile.flush()

            while True:
                try:
                    data = client_queue.get(timeout=15)
                except queue.Empty:
                    continue
                if data is None:
                    break
                self.wfile.write(data)
                self.wfile.flush()
        except (BrokenPipeError, ConnectionResetError, ConnectionAbortedError, OSError):
            pass
        finally:
            broadcaster.remove_client(client_queue)


class WebServerThread(threading.Thread):

    def __init__(self, host="0.0.0.0", port=DEFAULT_WEB_PORT):
        super().__init__(daemon=True)
        self.host = host
        self.port = port
        self._server = None

    def run(self):
        self._server = ThreadingHTTPServer((self.host, self.port), StreamHandler)
        logger.info(f"Web server started on {self.host}:{self.port}")
        self._server.serve_forever()

    def stop(self):
        broadcaster.clear()
        if self._server:
            self._server.shutdown()
            self._server.server_close()
        logger.info("Web server stopped")

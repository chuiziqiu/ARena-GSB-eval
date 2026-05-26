import subprocess
import threading
import logging
import queue
import numpy as np
from PyQt5.QtCore import QThread, pyqtSignal

from app.utils.config import PREVIEW_WIDTH, PREVIEW_HEIGHT

logger = logging.getLogger(__name__)

CREATE_NO_WINDOW = 0x08000000
PIPE_READ_SIZE = 32768


class VideoDecoderThread(QThread):
    frame_ready = pyqtSignal(object)
    decode_error = pyqtSignal(str)
    decode_started = pyqtSignal()
    decode_stopped = pyqtSignal()

    def __init__(self, ffmpeg_path, width=PREVIEW_WIDTH, height=PREVIEW_HEIGHT, parent=None):
        super().__init__(parent)
        self.ffmpeg_path = ffmpeg_path
        self.width = width
        self.height = height
        self._running = False
        self._process = None
        self._write_queue = queue.Queue(maxsize=600)
        self._writer_thread = None
        self._writer_active = False

    def start_pipeline(self):
        cmd = [
            self.ffmpeg_path,
            "-probesize", "32",
            "-analyzeduration", "0",
            "-fflags", "nobuffer",
            "-flags", "low_delay",
            "-f", "flv",
            "-i", "pipe:0",
            "-vf", f"scale={self.width}:{self.height}",
            "-pix_fmt", "bgr24",
            "-f", "rawvideo",
            "-an",
            "-loglevel", "warning",
            "pipe:1",
        ]

        self._process = subprocess.Popen(
            cmd,
            stdin=subprocess.PIPE,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            creationflags=CREATE_NO_WINDOW,
        )

        self._writer_active = True
        self._writer_thread = threading.Thread(
            target=self._stdin_writer_loop, daemon=True
        )
        self._writer_thread.start()

    def _stdin_writer_loop(self):
        while self._writer_active:
            try:
                data = self._write_queue.get(timeout=0.5)
            except queue.Empty:
                continue
            if data is None:
                break
            try:
                if self._process and self._process.stdin and not self._process.stdin.closed:
                    self._process.stdin.write(data)
                    self._process.stdin.flush()
            except (BrokenPipeError, OSError):
                break

        if self._process and self._process.stdin and not self._process.stdin.closed:
            try:
                self._process.stdin.close()
            except OSError:
                pass

    def run(self):
        self._running = True
        if not self._process:
            self.decode_error.emit("FFmpeg进程未启动")
            return

        frame_size = self.width * self.height * 3
        self.decode_started.emit()
        logger.info(f"Video decoder started: {self.width}x{self.height}, frame={frame_size} bytes")

        buf = b""
        try:
            while self._running:
                chunk = self._process.stdout.read(PIPE_READ_SIZE)
                if not chunk:
                    break
                buf += chunk
                while len(buf) >= frame_size:
                    raw_frame = buf[:frame_size]
                    buf = buf[frame_size:]
                    frame = np.frombuffer(raw_frame, dtype=np.uint8).reshape(
                        (self.height, self.width, 3)
                    )
                    self.frame_ready.emit(frame.copy())
        except Exception as e:
            if self._running:
                logger.error(f"Decode error: {e}")
                self.decode_error.emit(str(e))
        finally:
            self._running = False
            self.decode_stopped.emit()
            logger.info("Video decoder stopped")

    def write_data(self, data):
        if not self._writer_active:
            return
        try:
            self._write_queue.put_nowait(data)
        except queue.Full:
            pass

    def signal_eof(self):
        self._writer_active = False
        while not self._write_queue.empty():
            try:
                self._write_queue.get_nowait()
            except queue.Empty:
                break
        try:
            self._write_queue.put_nowait(None)
        except queue.Full:
            pass

    def stop(self):
        self._running = False
        self._writer_active = False
        self.signal_eof()

        if self._writer_thread:
            self._writer_thread.join(timeout=3)
            self._writer_thread = None

        if self._process:
            try:
                if self._process.stdin and not self._process.stdin.closed:
                    self._process.stdin.close()
            except OSError:
                pass
            try:
                self._process.terminate()
                self._process.wait(timeout=3)
            except Exception:
                if self._process:
                    self._process.kill()
            self._process = None

        while not self._write_queue.empty():
            try:
                self._write_queue.get_nowait()
            except queue.Empty:
                break

        self.wait(3000)

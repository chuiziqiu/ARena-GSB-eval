import asyncio
import logging
from PyQt5.QtCore import QThread, pyqtSignal

from pyrtmp.rtmp import RTMPProtocol
from app.server.rtmp_controller import StreamingRTMPController

logger = logging.getLogger(__name__)


class RTMPServerThread(QThread):
    client_connected = pyqtSignal(str, str)
    client_disconnected = pyqtSignal(str)
    server_started = pyqtSignal(str, int)
    server_error = pyqtSignal(str)

    def __init__(self, host="0.0.0.0", port=1935, parent=None):
        super().__init__(parent)
        self.host = host
        self.port = port
        self._loop = None
        self._server = None
        self._stopping = False
        self._on_data_callback = None

    def set_data_callback(self, callback):
        self._on_data_callback = callback

    def _on_connect(self, peername, stream_name):
        self.client_connected.emit(peername, stream_name)

    def _on_disconnect(self, peername):
        self.client_disconnected.emit(peername)

    def run(self):
        self._loop = asyncio.new_event_loop()
        asyncio.set_event_loop(self._loop)
        try:
            self._loop.run_until_complete(self._start_server())
        except Exception as e:
            if not self._stopping:
                logger.error(f"RTMP server error: {e}")
                self.server_error.emit(str(e))
        finally:
            try:
                self._loop.close()
            except Exception:
                pass
            self._loop = None

    async def _start_server(self):
        loop = asyncio.get_event_loop()

        controller = StreamingRTMPController(
            on_connect=self._on_connect,
            on_disconnect=self._on_disconnect,
            on_data=self._on_data_callback,
        )

        self._server = await loop.create_server(
            lambda: RTMPProtocol(controller=controller),
            host=self.host,
            port=self.port,
        )

        logger.info(f"RTMP server started on {self.host}:{self.port}")
        self.server_started.emit(self.host, self.port)

        await self._server.serve_forever()

    def stop(self):
        self._stopping = True
        if self._loop and self._server:
            self._loop.call_soon_threadsafe(self._server.close)
            self._loop.call_soon_threadsafe(self._loop.stop)
        self.wait(5000)

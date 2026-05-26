import logging
from pyrtmp.rtmp import SimpleRTMPController
from pyrtmp.session_manager import SessionManager
from pyrtmp.messages.data import MetaDataMessage
from pyrtmp.messages.audio import AudioMessage
from pyrtmp.messages.video import VideoMessage
from pyrtmp.messages.command import NSPublish
from pyrtmp.messages.user_control import StreamBegin
from pyrtmp.flv import FLVWriter, FLVMediaType

logger = logging.getLogger(__name__)


class StreamingRTMPController(SimpleRTMPController):

    def __init__(self, on_connect=None, on_disconnect=None, on_data=None):
        super().__init__()
        self._on_connect = on_connect
        self._on_disconnect = on_disconnect
        self._on_data = on_data
        self._flv_writer = FLVWriter()
        self._publishing = False

    async def on_ns_publish(self, session: SessionManager, message: NSPublish) -> None:
        session.write_chunk_to_stream(StreamBegin(stream_id=1))
        session.write_chunk_to_stream(message.create_response())
        await session.drain()

        self._publishing = True
        self._flv_writer = FLVWriter()
        header = self._flv_writer.write_header()
        if self._on_data:
            self._on_data(header)

        peername = session.peername
        pub_name = message.publishing_name if hasattr(message, "publishing_name") else "stream"
        logger.info(f"Client connected: {peername}, stream: {pub_name}")
        if self._on_connect:
            self._on_connect(peername, pub_name)

    async def on_metadata(self, session: SessionManager, message: MetaDataMessage) -> None:
        if self._publishing and self._on_data:
            data = self._flv_writer.write(0, message.to_raw_meta(), FLVMediaType.OBJECT)
            self._on_data(data)

    async def on_video_message(self, session: SessionManager, message: VideoMessage) -> None:
        if self._publishing and self._on_data:
            data = self._flv_writer.write(message.timestamp, message.payload, FLVMediaType.VIDEO)
            self._on_data(data)

    async def on_audio_message(self, session: SessionManager, message: AudioMessage) -> None:
        if self._publishing and self._on_data:
            data = self._flv_writer.write(message.timestamp, message.payload, FLVMediaType.AUDIO)
            self._on_data(data)

    async def on_stream_closed(self, session: SessionManager, exception: Exception) -> None:
        was_publishing = self._publishing
        self._publishing = False
        peername = session.peername
        logger.info(f"Client disconnected: {peername}")
        if was_publishing and self._on_disconnect:
            self._on_disconnect(peername)
        await super().on_stream_closed(session, exception)

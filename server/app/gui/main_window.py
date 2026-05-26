import logging
from PyQt5.QtCore import Qt, pyqtSlot, QTimer
from PyQt5.QtGui import QFont, QCloseEvent
from PyQt5.QtWidgets import (
    QMainWindow, QWidget, QVBoxLayout, QHBoxLayout,
    QLabel, QPushButton, QGroupBox, QTextEdit,
    QApplication, QMessageBox, QSplitter, QCheckBox,
)

from app.gui.video_widget import VideoPreviewWidget
from app.server.rtmp_server import RTMPServerThread
from app.video.decoder import VideoDecoderThread
from app.video.ffmpeg_utils import find_ffmpeg
from app.web.web_server import WebServerThread, broadcaster
from app.utils.network import get_lan_ip, get_rtmp_url
from app.utils.config import (
    DEFAULT_RTMP_PORT, DEFAULT_WEB_PORT, DEFAULT_APP_NAME, DEFAULT_STREAM_KEY,
    WINDOW_TITLE, WINDOW_MIN_WIDTH, WINDOW_MIN_HEIGHT,
    PREVIEW_WIDTH, PREVIEW_HEIGHT,
)
from app.utils.error_handler import error_reporter, set_error_dialog_callback

logger = logging.getLogger(__name__)


class MainWindow(QMainWindow):

    def __init__(self):
        super().__init__()
        self.setWindowTitle(WINDOW_TITLE)
        self.setMinimumSize(WINDOW_MIN_WIDTH, WINDOW_MIN_HEIGHT)
        self.resize(1150, 720)

        self._server_thread = None
        self._decoder_thread = None
        self._web_server = None
        self._ffmpeg_path = None
        self._is_streaming = False
        self._lan_ip = get_lan_ip()
        self._flv_init_count = 0

        set_error_dialog_callback(self._show_error_dialog)
        self._init_ui()
        self._detect_ffmpeg()

    def _init_ui(self):
        central = QWidget()
        self.setCentralWidget(central)
        main_layout = QHBoxLayout(central)
        main_layout.setContentsMargins(10, 10, 10, 10)

        splitter = QSplitter(Qt.Horizontal)
        main_layout.addWidget(splitter)

        # Left: video preview
        preview_container = QWidget()
        preview_layout = QVBoxLayout(preview_container)
        preview_layout.setContentsMargins(0, 0, 0, 0)

        preview_label = QLabel("视频预览")
        preview_label.setFont(QFont("Microsoft YaHei", 12, QFont.Bold))
        preview_layout.addWidget(preview_label)

        self._video_widget = VideoPreviewWidget()
        preview_layout.addWidget(self._video_widget, 1)

        splitter.addWidget(preview_container)

        # Right: control panel
        control_container = QWidget()
        control_container.setMaximumWidth(380)
        control_container.setMinimumWidth(300)
        control_layout = QVBoxLayout(control_container)
        control_layout.setContentsMargins(0, 0, 0, 0)
        control_layout.setSpacing(8)

        # Server info group
        info_group = QGroupBox("推流信息")
        info_layout = QVBoxLayout(info_group)

        self._status_label = QLabel("状态: 未启动")
        self._status_label.setFont(QFont("Microsoft YaHei", 10))
        info_layout.addWidget(self._status_label)

        url_title = QLabel("推流地址 (OBS设置):")
        url_title.setFont(QFont("Microsoft YaHei", 9))
        info_layout.addWidget(url_title)

        self._rtmp_url = get_rtmp_url(self._lan_ip)
        self._url_label = QLabel(self._rtmp_url)
        self._url_label.setFont(QFont("Consolas", 9))
        self._url_label.setStyleSheet(
            "background-color: #2d2d2d; color: #00ff88; padding: 8px; "
            "border-radius: 4px; border: 1px solid #555;"
        )
        self._url_label.setTextInteractionFlags(Qt.TextSelectableByMouse)
        self._url_label.setWordWrap(True)
        info_layout.addWidget(self._url_label)

        obs_hint = QLabel(
            f"OBS设置:\n"
            f"  服务器: rtmp://{self._lan_ip}:{DEFAULT_RTMP_PORT}/{DEFAULT_APP_NAME}\n"
            f"  串流密钥: {DEFAULT_STREAM_KEY}"
        )
        obs_hint.setFont(QFont("Microsoft YaHei", 9))
        obs_hint.setStyleSheet("color: #aaaaaa; padding: 4px;")
        obs_hint.setWordWrap(True)
        info_layout.addWidget(obs_hint)

        copy_btn = QPushButton("复制推流地址")
        copy_btn.clicked.connect(self._copy_rtmp_url)
        info_layout.addWidget(copy_btn)

        control_layout.addWidget(info_group)

        # Web streaming group
        web_group = QGroupBox("网页直播")
        web_layout = QVBoxLayout(web_group)

        self._web_checkbox = QCheckBox("启用网页直播")
        self._web_checkbox.setFont(QFont("Microsoft YaHei", 10))
        self._web_checkbox.setChecked(True)
        web_layout.addWidget(self._web_checkbox)

        web_url = f"http://{self._lan_ip}:{DEFAULT_WEB_PORT}"
        self._web_url_label = QLabel(f"观看地址: {web_url}")
        self._web_url_label.setFont(QFont("Consolas", 9))
        self._web_url_label.setStyleSheet(
            "background-color: #2d2d2d; color: #42a5f5; padding: 8px; "
            "border-radius: 4px; border: 1px solid #555;"
        )
        self._web_url_label.setTextInteractionFlags(Qt.TextSelectableByMouse)
        self._web_url_label.setWordWrap(True)
        web_layout.addWidget(self._web_url_label)

        web_hint = QLabel("局域网内设备在浏览器中打开上方地址即可观看直播")
        web_hint.setFont(QFont("Microsoft YaHei", 9))
        web_hint.setStyleSheet("color: #aaaaaa;")
        web_hint.setWordWrap(True)
        web_layout.addWidget(web_hint)

        copy_web_btn = QPushButton("复制观看地址")
        copy_web_btn.clicked.connect(self._copy_web_url)
        web_layout.addWidget(copy_web_btn)

        self._web_viewers_label = QLabel("在线观众: 0")
        self._web_viewers_label.setFont(QFont("Microsoft YaHei", 9))
        web_layout.addWidget(self._web_viewers_label)

        control_layout.addWidget(web_group)

        # Control buttons
        btn_group = QGroupBox("控制")
        btn_layout = QVBoxLayout(btn_group)

        self._start_btn = QPushButton("启动服务器")
        self._start_btn.setStyleSheet(
            "QPushButton { background-color: #2196F3; color: white; "
            "padding: 8px; border-radius: 4px; font-size: 13px; font-weight: bold; }"
            "QPushButton:hover { background-color: #1976D2; }"
            "QPushButton:disabled { background-color: #555; color: #999; }"
        )
        self._start_btn.clicked.connect(self._start_server)
        btn_layout.addWidget(self._start_btn)

        self._stop_btn = QPushButton("停止服务器")
        self._stop_btn.setEnabled(False)
        self._stop_btn.setStyleSheet(
            "QPushButton { background-color: #f44336; color: white; "
            "padding: 8px; border-radius: 4px; font-size: 13px; font-weight: bold; }"
            "QPushButton:hover { background-color: #d32f2f; }"
            "QPushButton:disabled { background-color: #555; color: #999; }"
        )
        self._stop_btn.clicked.connect(self._stop_server)
        btn_layout.addWidget(self._stop_btn)

        control_layout.addWidget(btn_group)

        # Connection info
        conn_group = QGroupBox("连接状态")
        conn_layout = QVBoxLayout(conn_group)
        self._conn_label = QLabel("未连接")
        self._conn_label.setFont(QFont("Microsoft YaHei", 10))
        conn_layout.addWidget(self._conn_label)
        control_layout.addWidget(conn_group)

        # Log area
        log_group = QGroupBox("日志")
        log_layout = QVBoxLayout(log_group)
        self._log_text = QTextEdit()
        self._log_text.setReadOnly(True)
        self._log_text.setMaximumHeight(120)
        self._log_text.setFont(QFont("Consolas", 9))
        self._log_text.setStyleSheet("background-color: #1a1a1a; color: #cccccc;")
        log_layout.addWidget(self._log_text)
        control_layout.addWidget(log_group)

        control_layout.addStretch()
        splitter.addWidget(control_container)
        splitter.setSizes([700, 380])

        # Timer to update web viewer count
        self._viewer_timer = QTimer(self)
        self._viewer_timer.timeout.connect(self._update_viewer_count)
        self._viewer_timer.start(2000)

    def _detect_ffmpeg(self):
        try:
            self._ffmpeg_path = find_ffmpeg()
            self._log(f"FFmpeg: {self._ffmpeg_path}")
        except FileNotFoundError as e:
            self._ffmpeg_path = None
            self._log(f"错误: {e}")
            QMessageBox.warning(self, "FFmpeg未找到", str(e))

    def _log(self, msg):
        self._log_text.append(msg)
        logger.info(msg)

    def _copy_rtmp_url(self):
        QApplication.clipboard().setText(self._rtmp_url)
        self._log("推流地址已复制")

    def _copy_web_url(self):
        url = f"http://{self._lan_ip}:{DEFAULT_WEB_PORT}"
        QApplication.clipboard().setText(url)
        self._log("观看地址已复制")

    def _update_viewer_count(self):
        if self._web_server:
            self._web_viewers_label.setText(f"在线观众: {broadcaster.client_count}")

    def _on_flv_data(self, data):
        """Called from RTMP asyncio thread - must be non-blocking."""
        # Feed to local decoder
        if self._decoder_thread:
            self._decoder_thread.write_data(data)
        # Feed to web broadcaster
        if self._web_server:
            # Accumulate initial FLV data for late-joining web clients
            # (header + metadata + video/audio sequence configs)
            if not broadcaster._header_complete:
                broadcaster.feed_header(data)
                self._flv_init_count += 1
                # After receiving FLV header + metadata + sequence headers
                # (typically first 4-6 data chunks), mark header as complete
                if self._flv_init_count >= 6:
                    broadcaster.mark_header_complete()
            broadcaster.broadcast(data)

    def _start_server(self):
        if not self._ffmpeg_path:
            QMessageBox.warning(self, "无法启动", "未找到FFmpeg，无法启动服务器")
            return

        self._start_btn.setEnabled(False)
        self._stop_btn.setEnabled(True)

        # Start decoder pipeline
        self._start_decoder()

        # Start web server if enabled
        if self._web_checkbox.isChecked():
            self._start_web_server()

        # Start RTMP server
        self._server_thread = RTMPServerThread(
            host="0.0.0.0",
            port=DEFAULT_RTMP_PORT,
        )
        self._server_thread.set_data_callback(self._on_flv_data)
        self._server_thread.client_connected.connect(self._on_client_connected)
        self._server_thread.client_disconnected.connect(self._on_client_disconnected)
        self._server_thread.server_started.connect(self._on_server_started)
        self._server_thread.server_error.connect(self._on_server_error)
        self._server_thread.start()

    def _start_decoder(self):
        if self._decoder_thread:
            self._decoder_thread.stop()
            self._decoder_thread = None

        self._decoder_thread = VideoDecoderThread(
            self._ffmpeg_path,
            width=PREVIEW_WIDTH,
            height=PREVIEW_HEIGHT,
        )
        self._decoder_thread.frame_ready.connect(self._video_widget.update_frame)
        self._decoder_thread.decode_error.connect(self._on_decode_error)
        self._decoder_thread.decode_started.connect(lambda: self._log("视频解码器已启动"))
        self._decoder_thread.decode_stopped.connect(self._on_decode_stopped)
        self._decoder_thread.start_pipeline()
        self._decoder_thread.start()

    def _start_web_server(self):
        if self._web_server:
            return
        self._web_server = WebServerThread(host="0.0.0.0", port=DEFAULT_WEB_PORT)
        self._web_server.start()
        self._log(f"网页直播已启动: http://{self._lan_ip}:{DEFAULT_WEB_PORT}")

    def _stop_web_server(self):
        if self._web_server:
            self._web_server.stop()
            self._web_server = None

    def _stop_server(self):
        self._log("正在停止服务器...")
        self._start_btn.setEnabled(True)
        self._stop_btn.setEnabled(False)

        if self._server_thread:
            self._server_thread.stop()
            self._server_thread = None

        if self._decoder_thread:
            self._decoder_thread.stop()
            self._decoder_thread = None

        self._stop_web_server()

        self._is_streaming = False
        self._status_label.setText("状态: 已停止")
        self._status_label.setStyleSheet("color: #ffffff;")
        self._conn_label.setText("未连接")
        self._conn_label.setStyleSheet("color: #ffffff;")
        self._video_widget.clear_preview()
        self._log("服务器已停止")

    @pyqtSlot(str, int)
    def _on_server_started(self, host, port):
        self._status_label.setText(f"状态: 运行中 (端口 {port})")
        self._status_label.setStyleSheet("color: #00ff88;")
        self._log(f"RTMP服务器已启动 - 端口 {port}")
        self._log("等待OBS推流连接...")

    @pyqtSlot(str)
    def _on_server_error(self, error):
        self._status_label.setText("状态: 错误")
        self._status_label.setStyleSheet("color: #ff4444;")
        self._log(f"服务器错误: {error}")
        error_reporter.report("RTMP Server", "服务器启动失败", error)
        self._start_btn.setEnabled(True)
        self._stop_btn.setEnabled(False)

        if "10048" in error or "address already in use" in error.lower():
            QMessageBox.critical(
                self, "端口被占用",
                f"端口 {DEFAULT_RTMP_PORT} 已被占用，请关闭占用该端口的程序后重试。"
            )
        else:
            QMessageBox.critical(self, "服务器错误", f"RTMP服务器启动失败:\n{error}")

    @pyqtSlot(str, str)
    def _on_client_connected(self, peername, stream_name):
        self._is_streaming = True
        self._conn_label.setText(f"已连接: {peername}")
        self._conn_label.setStyleSheet("color: #00ff88; font-weight: bold;")
        self._log(f"推流端已连接: {peername} (流: {stream_name})")

    @pyqtSlot(str)
    def _on_client_disconnected(self, peername):
        self._is_streaming = False
        self._conn_label.setText("未连接 (等待重连)")
        self._conn_label.setStyleSheet("color: #ffaa00;")
        self._video_widget.clear_preview()
        self._log(f"推流端已断开: {peername}")

        # Clear web broadcaster state and reset counter
        broadcaster.clear()
        self._flv_init_count = 0

        # Reset decoder pipeline for next connection
        QTimer.singleShot(100, self._reset_decoder_pipeline)

    def _reset_decoder_pipeline(self):
        """Reset the FFmpeg pipeline to accept a new stream."""
        if not self._stop_btn.isEnabled():
            return
        if self._decoder_thread:
            self._decoder_thread.stop()
            self._decoder_thread = None
        self._start_decoder()
        self._log("解码管道已重置，等待新推流...")

    @pyqtSlot(str)
    def _on_decode_error(self, error):
        self._log(f"解码提示: {error}")

    @pyqtSlot()
    def _on_decode_stopped(self):
        pass

    def _show_error_dialog(self, title, message):
        QMessageBox.critical(self, title, message)

    def closeEvent(self, event: QCloseEvent):
        self._stop_server()
        event.accept()

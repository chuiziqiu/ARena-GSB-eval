import cv2
import numpy as np
from PyQt5.QtCore import Qt, pyqtSlot
from PyQt5.QtGui import QImage, QPixmap
from PyQt5.QtWidgets import QLabel


class VideoPreviewWidget(QLabel):

    def __init__(self, parent=None):
        super().__init__(parent)
        self.setAlignment(Qt.AlignCenter)
        self.setStyleSheet("background-color: #1a1a1a; border-radius: 4px;")
        self.setMinimumSize(640, 360)
        self._show_placeholder()

    def _show_placeholder(self):
        self.setText("等待推流连接...")
        self.setStyleSheet(
            "background-color: #1a1a1a; border-radius: 4px; "
            "color: #888888; font-size: 18px;"
        )

    @pyqtSlot(object)
    def update_frame(self, frame):
        if frame is None:
            self._show_placeholder()
            return

        h, w, ch = frame.shape
        bytes_per_line = ch * w
        rgb_frame = cv2.cvtColor(frame, cv2.COLOR_BGR2RGB)
        q_img = QImage(rgb_frame.data, w, h, bytes_per_line, QImage.Format_RGB888)
        pixmap = QPixmap.fromImage(q_img)
        scaled = pixmap.scaled(self.size(), Qt.KeepAspectRatio, Qt.SmoothTransformation)
        self.setPixmap(scaled)

    def clear_preview(self):
        self.clear()
        self._show_placeholder()

    def resizeEvent(self, event):
        super().resizeEvent(event)

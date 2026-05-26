import sys
import logging
import traceback
from datetime import datetime

from app.utils.config import LOG_FILE

logger = logging.getLogger(__name__)

_error_dialog_callback = None


def setup_logging():
    logging.basicConfig(
        level=logging.DEBUG,
        format="%(asctime)s [%(levelname)s] %(name)s: %(message)s",
        handlers=[
            logging.FileHandler(LOG_FILE, encoding="utf-8"),
            logging.StreamHandler(sys.stdout),
        ],
    )


def set_error_dialog_callback(callback):
    global _error_dialog_callback
    _error_dialog_callback = callback


def global_exception_handler(exc_type, exc_value, exc_tb):
    if issubclass(exc_type, KeyboardInterrupt):
        sys.__excepthook__(exc_type, exc_value, exc_tb)
        return

    logger.critical("Unhandled exception", exc_info=(exc_type, exc_value, exc_tb))
    error_msg = "".join(traceback.format_exception(exc_type, exc_value, exc_tb))

    if _error_dialog_callback:
        _error_dialog_callback(
            "程序错误",
            f"发生未处理的异常:\n\n{error_msg}",
        )


def install_error_handler():
    sys.excepthook = global_exception_handler


class ErrorReporter:
    def __init__(self):
        self.errors = []

    def report(self, source, message, details=""):
        timestamp = datetime.now().strftime("%Y-%m-%d %H:%M:%S")
        entry = {
            "timestamp": timestamp,
            "source": source,
            "message": message,
            "details": details,
        }
        self.errors.append(entry)
        logger.error(f"[{source}] {message}: {details}")

    def get_recent_errors(self, count=10):
        return self.errors[-count:]

    def clear(self):
        self.errors.clear()


error_reporter = ErrorReporter()

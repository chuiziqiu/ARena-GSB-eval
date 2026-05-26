import os
import sys
import shutil
import logging

logger = logging.getLogger(__name__)


def find_ffmpeg():
    if getattr(sys, "frozen", False):
        # PyInstaller打包后，检查exe所在目录
        exe_dir = os.path.dirname(sys.executable)
        candidates = [
            os.path.join(exe_dir, "ffmpeg.exe"),
            os.path.join(exe_dir, "ffmpeg", "ffmpeg.exe"),
        ]
        # 也检查_MEIPASS（单文件模式解压目录）
        meipass = getattr(sys, "_MEIPASS", "")
        if meipass:
            candidates.append(os.path.join(meipass, "ffmpeg", "ffmpeg.exe"))

        for path in candidates:
            if os.path.isfile(path):
                return path
    else:
        # 开发模式，检查项目resources目录
        script_dir = os.path.dirname(os.path.abspath(__file__))
        project_root = os.path.normpath(os.path.join(script_dir, "..", ".."))
        bundled = os.path.join(project_root, "resources", "ffmpeg", "ffmpeg.exe")
        if os.path.isfile(bundled):
            return bundled

    # 检查系统PATH
    found = shutil.which("ffmpeg")
    if found:
        return found

    raise FileNotFoundError(
        "未找到FFmpeg。请将ffmpeg.exe放置在程序同目录下，\n"
        "或安装FFmpeg并添加到系统PATH中。\n\n"
        "下载地址: https://ffmpeg.org/download.html"
    )

import socket

from app.utils.config import DEFAULT_RTMP_PORT, DEFAULT_APP_NAME, DEFAULT_STREAM_KEY


def get_lan_ip():
    try:
        s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
        s.connect(("8.8.8.8", 80))
        ip = s.getsockname()[0]
        s.close()
        return ip
    except Exception:
        return "127.0.0.1"


def get_all_ips():
    ips = []
    try:
        hostname = socket.gethostname()
        addr_info = socket.getaddrinfo(hostname, None, socket.AF_INET)
        for info in addr_info:
            ip = info[4][0]
            if ip not in ips and ip != "127.0.0.1":
                ips.append(ip)
    except Exception:
        pass
    if not ips:
        ips.append(get_lan_ip())
    return ips


def get_rtmp_url(ip, port=DEFAULT_RTMP_PORT, app=DEFAULT_APP_NAME, stream_key=DEFAULT_STREAM_KEY):
    return f"rtmp://{ip}:{port}/{app}/{stream_key}"

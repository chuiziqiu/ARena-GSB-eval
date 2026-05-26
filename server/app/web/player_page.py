def get_player_html(host):
    return f'''<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>LAN Live Stream</title>
    <style>
        * {{ margin: 0; padding: 0; box-sizing: border-box; }}
        body {{
            background: #0f0f0f;
            color: #fff;
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
            display: flex;
            flex-direction: column;
            align-items: center;
            min-height: 100vh;
            padding: 20px;
        }}
        h1 {{
            font-size: 24px;
            margin-bottom: 16px;
            color: #e0e0e0;
        }}
        .player-container {{
            width: 100%;
            max-width: 1280px;
            background: #1a1a1a;
            border-radius: 8px;
            overflow: hidden;
            box-shadow: 0 4px 20px rgba(0,0,0,0.5);
        }}
        video {{
            width: 100%;
            height: auto;
            display: block;
            background: #000;
        }}
        .status {{
            padding: 12px 16px;
            display: flex;
            align-items: center;
            justify-content: space-between;
            border-top: 1px solid #333;
        }}
        .status-dot {{
            width: 10px;
            height: 10px;
            border-radius: 50%;
            margin-right: 8px;
            display: inline-block;
        }}
        .status-dot.live {{ background: #f44; animation: pulse 1.5s infinite; }}
        .status-dot.offline {{ background: #666; }}
        @keyframes pulse {{ 0%,100% {{ opacity:1; }} 50% {{ opacity:0.5; }} }}
        .status-text {{
            display: flex;
            align-items: center;
            font-size: 14px;
        }}
        .info {{ color: #888; font-size: 13px; }}
        .error-msg {{
            padding: 40px;
            text-align: center;
            color: #888;
            font-size: 16px;
        }}
    </style>
</head>
<body>
    <h1>LAN Live Stream</h1>
    <div class="player-container">
        <video id="videoPlayer" controls autoplay muted></video>
        <div class="status">
            <div class="status-text">
                <span id="statusDot" class="status-dot offline"></span>
                <span id="statusText">Connecting...</span>
            </div>
            <span class="info" id="infoText"></span>
        </div>
    </div>

    <script src="https://cdn.jsdelivr.net/npm/flv.js@1.6.2/dist/flv.min.js"></script>
    <script>
        const videoElement = document.getElementById("videoPlayer");
        const statusDot = document.getElementById("statusDot");
        const statusText = document.getElementById("statusText");
        const infoText = document.getElementById("infoText");

        let flvPlayer = null;
        let retryCount = 0;
        const maxRetries = 999;

        function createPlayer() {{
            if (flvPlayer) {{
                flvPlayer.destroy();
                flvPlayer = null;
            }}

            if (!flvjs.isSupported()) {{
                statusText.textContent = "Browser does not support FLV playback";
                return;
            }}

            flvPlayer = flvjs.createPlayer({{
                type: "flv",
                isLive: true,
                url: "http://{host}/live/stream.flv"
            }}, {{
                enableStashBuffer: false,
                stashInitialSize: 128,
                enableWorker: true,
                lazyLoadMaxDuration: 3,
                seekType: "range",
            }});

            flvPlayer.attachMediaElement(videoElement);

            flvPlayer.on(flvjs.Events.ERROR, function(e, t) {{
                console.log("Player error:", e, t);
                statusDot.className = "status-dot offline";
                statusText.textContent = "Stream offline, retrying...";
                scheduleRetry();
            }});

            flvPlayer.on(flvjs.Events.STATISTICS_INFO, function(info) {{
                if (info.speed !== undefined) {{
                    infoText.textContent = Math.round(info.speed) + " KB/s";
                }}
            }});

            flvPlayer.on(flvjs.Events.MEDIA_INFO, function() {{
                statusDot.className = "status-dot live";
                statusText.textContent = "LIVE";
                retryCount = 0;
            }});

            try {{
                flvPlayer.load();
                flvPlayer.play();
            }} catch(e) {{
                scheduleRetry();
            }}
        }}

        function scheduleRetry() {{
            if (retryCount < maxRetries) {{
                retryCount++;
                setTimeout(createPlayer, 3000);
            }}
        }}

        createPlayer();

        // Keep latency low by seeking to live edge
        setInterval(function() {{
            if (videoElement && videoElement.buffered.length > 0) {{
                const end = videoElement.buffered.end(videoElement.buffered.length - 1);
                const current = videoElement.currentTime;
                if (end - current > 2) {{
                    videoElement.currentTime = end - 0.5;
                }}
            }}
        }}, 3000);
    </script>
</body>
</html>'''

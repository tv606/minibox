"""Keeps yt-dlp loaded: importing it takes many seconds on an old Atom.

One JSON request per line on stdin: {"args": [...], "url": "..."}.
One JSON answer per line on stdout.
"""
import json, os, sys
cikis = os.fdopen(os.dup(1), "w", encoding="utf-8")
os.dup2(2, 1)  # nothing else may reach the protocol stream
import yt_dlp

acik = {}
print(json.dumps({"hazir": True}), file=cikis, flush=True)
for satir in sys.stdin:
    try:
        i = json.loads(satir)
        k = json.dumps(i["args"])
        if k not in acik:
            acik[k] = yt_dlp.YoutubeDL({**yt_dlp.parse_options(i["args"]).ydl_opts, "quiet": True, "noprogress": True,
                                          "ignoreerrors": False})
        b = acik[k].extract_info(i["url"], download=False)
        l = b.get("requested_formats") or [b]
        c = {"adres": [{"url": f.get("url"), "bicim": f.get("format_id"),
                        "ua": (f.get("http_headers") or {}).get("User-Agent")} for f in l]}
    except Exception as e:
        c = {"hata": str(e)[:400] or type(e).__name__}
    print(json.dumps(c), file=cikis, flush=True)

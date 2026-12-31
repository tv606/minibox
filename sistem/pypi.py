"""Fetches yt-dlp, its helper scripts and Node from PyPI with checked hashes."""
import hashlib, io, json, os, re, sys, urllib.request, zipfile
hedef = sys.argv[1]
def al(u): return urllib.request.urlopen(u, timeout=300).read()
def paket(yol, uygun):
    j = json.loads(al(f"https://pypi.org/pypi/{yol}/json"))
    u = next(x for x in j["urls"] if x["packagetype"] == "bdist_wheel" and uygun(x["filename"]))
    b = al(u["url"])
    assert hashlib.sha256(b).hexdigest() == u["digests"]["sha256"], "bozuk dosya: " + yol
    print(u["filename"])
    return j, zipfile.ZipFile(io.BytesIO(b))
y = os.path.join(hedef, "ytdl")
j, z = paket("yt-dlp", lambda f: True)
def ac(z): z.extractall(y, [n for n in z.namelist() if ".data/" not in n])
ac(z)
e = next(re.match(r"yt-dlp-ejs==([0-9.]+)", r).group(1) for r in j["info"]["requires_dist"] if r.startswith("yt-dlp-ejs=="))
ac(paket("yt-dlp-ejs/" + e, lambda f: True)[1])
open(os.path.join(y, "SURUM"), "w").write(j["info"]["version"] + "\n")
surum = os.environ.get("NODE_SURUM", "24.19.0")
_, z = paket("nodejs-wheel-binaries/" + surum, lambda f: "manylinux" in f and "x86_64" in f)
n = os.path.join(hedef, "node", "bin"); os.makedirs(n, exist_ok=True)
open(os.path.join(n, "node"), "wb").write(z.read("nodejs_wheel/bin/node")); os.chmod(os.path.join(n, "node"), 0o755)

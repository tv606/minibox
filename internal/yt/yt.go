// Package yt runs yt-dlp: listing, resolving, downloading and updating it.
package yt

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/videolarim/videolarim/internal/cekirdek"
)

// 360p H.264: the most this Atom decodes smoothly. 18 is a single file.
const bicim = "18/bv*[height<=360][vcodec^=avc1]+ba[ext=m4a]/b[height<=360]/bv*[height<=480]+ba/b"

var (
	OrtakDizin = "/opt/videolarim/ytdl"          // shipped with the image
	Node       = "/opt/videolarim/node/bin/node" // Debian 13 has Node 20, yt-dlp needs 22
	PyPI       = "https://pypi.org/pypi"
	istemci    = &http.Client{Timeout: 5 * time.Minute}
)

type Yt struct {
	D        *cekirdek.Depo
	kilit    sync.Mutex
	adresler map[string]Adres
	yavas    map[string]bool // videos the short route failed for
	h        hizmet
}

type Adres struct {
	URL   []string
	UA    string
	Zaman time.Time
	Hizli bool          // came from the short route
	Sure  time.Duration // how long it took
	Bicim string
}

func Yeni(d *cekirdek.Depo) *Yt {
	return &Yt{D: d, adresler: map[string]Adres{}, yavas: map[string]bool{}, h: hizmet{sira: make(chan struct{}, 1)}}
}

func (y *Yt) Dizin() string {
	if b, err := os.ReadFile(y.D.Yol("ytdl", "guncel")); err == nil {
		s := strings.TrimSpace(string(b))
		if surumKalip.MatchString(s) {
			d := y.D.Yol("ytdl", s)
			if _, err := os.Stat(filepath.Join(d, "yt_dlp", "__main__.py")); err == nil && !eski(s, okuSurum(OrtakDizin)) {
				return d
			}
		}
	}
	return OrtakDizin
}

var surumKalip = regexp.MustCompile(`^\d{4}\.\d+\.\d+(\.\d+)*$`)

func okuSurum(dizin string) string {
	b, _ := os.ReadFile(filepath.Join(dizin, "SURUM"))
	return strings.TrimSpace(string(b))
}

func (y *Yt) Surum() string { return okuSurum(y.Dizin()) }

// eski reports whether version a is older than b.
func eski(a, b string) bool {
	x, z := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(x) && i < len(z); i++ {
		var m, n int
		fmt.Sscan(x[i], &m)
		fmt.Sscan(z[i], &n)
		if m != n {
			return m < n
		}
	}
	return len(x) < len(z)
}

func (y *Yt) komut(ctx context.Context, dizin string, arg ...string) *exec.Cmd {
	return y.python(ctx, dizin, append(append([]string{"-m", "yt_dlp"}, y.genel()...), arg...)...)
}

func (y *Yt) genel() []string {
	return []string{"--ignore-config", "--no-warnings", "--no-progress", "--socket-timeout", "20",
		"--cache-dir", y.D.Yol("ytdl", "cache"), "--js-runtimes", "node:" + Node}
}

func (y *Yt) python(ctx context.Context, dizin string, arg ...string) *exec.Cmd {
	c := exec.CommandContext(ctx, "python3", arg...)
	c.Env = append(os.Environ(), "PYTHONPATH="+dizin, "LC_ALL=C.UTF-8")
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	c.Cancel = func() error { return syscall.Kill(-c.Process.Pid, syscall.SIGKILL) }
	c.WaitDelay = 3 * time.Second
	return c
}

func calistir(c *exec.Cmd) ([]byte, error) {
	var hata bytes.Buffer
	c.Stderr = &hata
	b, err := c.Output()
	if err != nil {
		s := strings.TrimSpace(hata.String())
		if i := strings.LastIndex(s, "ERROR:"); i >= 0 {
			s = s[i:]
		}
		if len(s) > 400 {
			s = s[:400]
		}
		return nil, fmt.Errorf("%w: %s", err, s)
	}
	return b, nil
}

type girdi struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
	Live     string  `json:"live_status"`
	Channel  string  `json:"channel"`
	Uploader string  `json:"uploader"`
	Type     string  `json:"_type"`
	Entries  []girdi `json:"entries"`
}

// Listele returns up to n finished videos of a source and the channel's name.
func (y *Yt) Listele(ctx context.Context, url string, n int) (string, []cekirdek.Video, error) {
	ctx, iptal := context.WithTimeout(ctx, 3*time.Minute)
	defer iptal()
	b, err := calistir(y.komut(ctx, y.Dizin(), "--flat-playlist", "--playlist-end", fmt.Sprint(n), "-J", "--", url))
	if err != nil {
		return "", nil, err
	}
	var g girdi
	if err := json.Unmarshal(b, &g); err != nil {
		return "", nil, err
	}
	ad := g.Channel
	if ad == "" {
		ad = g.Uploader
	}
	if ad == "" {
		ad = g.Title
	}
	l := g.Entries
	if g.Type != "playlist" && len(l) == 0 {
		l = []girdi{g}
	}
	var v []cekirdek.Video
	for _, e := range l {
		if !cekirdek.IDGecerli(e.ID) || e.Duration <= 0 || e.Live == "is_live" || e.Live == "is_upcoming" {
			continue
		}
		v = append(v, cekirdek.Video{ID: e.ID, Ad: e.Title, Sure: e.Duration})
	}
	return ad, v, nil
}

// Yenile rebuilds the list of one section. A source that cannot be read keeps
// its old videos, and single videos are looked up only once.
func (y *Yt) Yenile(ctx context.Context, b cekirdek.Bolum) error {
	eskiler := map[string][]cekirdek.Video{}
	for _, v := range y.D.ListeHam(b.ID) {
		eskiler[v.Kaynak] = append(eskiler[v.Kaynak], v)
	}
	var listeler [][]cekirdek.Video
	var son error
	kids := map[string]bool{}
	for _, k := range b.Kaynaklar {
		v := eskiler[k.URL]
		if k.TekVideo() == "" || len(v) == 0 {
			_, yeni, err := y.Listele(ctx, k.CekURL(), 30)
			if err != nil {
				son = fmt.Errorf("%s: %w", k.Ad, err)
			} else {
				v = yeni
			}
		}
		for i := range v {
			v[i].Kaynak, v[i].Bolum = k.URL, b.ID
			if k.Kids() {
				kids[v[i].ID] = true
			}
		}
		listeler = append(listeler, v)
	}
	var out []cekirdek.Video
	gor := map[string]bool{}
	for i := 0; i < 30; i++ { // interleave channels
		for _, l := range listeler {
			// A video found in both places counts as a Kids one.
			if i < len(l) && !gor[l[i].ID] && (l[i].Kids() || !kids[l[i].ID]) {
				gor[l[i].ID] = true
				out = append(out, l[i])
			}
		}
	}
	for _, v := range out {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		y.Kapak(ctx, v.ID)
	}
	if err := y.D.ListeYaz(b.ID, out); err != nil {
		return err
	}
	return son
}

func (y *Yt) Kapak(ctx context.Context, id string) {
	yol := y.D.KapakYolu(id)
	if _, err := os.Stat(yol); err == nil || !cekirdek.IDGecerli(id) {
		return
	}
	b, err := indir(ctx, "https://i.ytimg.com/vi/"+id+"/mqdefault.jpg", 1<<20)
	if err == nil {
		_ = cekirdek.Yaz(yol, b, 0o644)
	}
}

func indir(ctx context.Context, url string, sinir int64) ([]byte, error) {
	r, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	c, err := istemci.Do(r)
	if err != nil {
		return nil, err
	}
	defer c.Body.Close()
	if c.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", c.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(c.Body, sinir+1))
	if err == nil && int64(len(b)) > sinir {
		err = errors.New("dosya çok büyük")
	}
	return b, err
}

// Indir is a size-limited HTTPS download.
func Indir(ctx context.Context, url string, sinir int64) ([]byte, error) {
	return indir(ctx, url, sinir)
}

// The short route asks clients that need neither the web page nor the
// JavaScript challenge, which takes longest here. The first of them also
// serves "made for kids" videos. Anything it cannot do goes the normal way.
var hizliYol = []string{"--extractor-args", "youtube:player_client=ios_producer,visionos;player_skip=webpage,configs,js,initial_data"}

// Hazir returns an address that is still valid.
func (y *Yt) Hazir(id string) (Adres, bool) {
	y.kilit.Lock()
	defer y.kilit.Unlock()
	a, ok := y.adresler[id]
	return a, ok && time.Since(a.Zaman) < 3*time.Hour
}

// Coz turns a video ID into playable addresses. Results are kept for 3 hours.
func (y *Yt) Coz(ctx context.Context, id string) (Adres, error) { return y.bul(ctx, id, true) }

// OnCoz prepares a video ahead of time, only by the short route.
func (y *Yt) OnCoz(ctx context.Context, id string) (Adres, error) { return y.bul(ctx, id, false) }

func (y *Yt) bul(ctx context.Context, id string, uzun bool) (Adres, error) {
	if a, ok := y.Hazir(id); ok {
		return a, nil
	}
	y.kilit.Lock()
	hizli := !y.yavas[id]
	y.kilit.Unlock()
	bas := time.Now()
	a, err := Adres{}, errors.New("hızlı yol kapalı")
	if hizli {
		a, err = y.coz(ctx, y.Dizin(), id, true)
	}
	if err != nil && ctx.Err() == nil {
		if hizli {
			log.Printf("hızlı yol %s: %v", id, err)
			y.Yavasla(id)
		}
		// Another request may have finished this video meanwhile.
		if b, ok := y.Hazir(id); ok {
			return b, nil
		}
		if !uzun {
			return a, err
		}
		a, err = y.coz(ctx, y.Dizin(), id, false)
	}
	if err != nil {
		return a, err
	}
	a.Sure = time.Since(bas)
	log.Printf("%s hazır: %.1f sn, hızlı=%v, biçim %s", id, a.Sure.Seconds(), a.Hizli, a.Bicim)
	y.kilit.Lock()
	y.adresler[id] = a
	y.kilit.Unlock()
	return a, nil
}

// Yavasla makes the next attempt for id skip the short route.
func (y *Yt) Yavasla(id string) {
	y.kilit.Lock()
	y.yavas[id] = true
	y.kilit.Unlock()
}

func (y *Yt) Unut(id string) {
	y.kilit.Lock()
	delete(y.adresler, id)
	y.kilit.Unlock()
}

func (y *Yt) coz(ctx context.Context, dizin, id string, hizli bool) (Adres, error) {
	if !cekirdek.IDGecerli(id) {
		return Adres{}, errors.New("geçersiz video")
	}
	arg, sure := []string{"-f", bicim, "--no-playlist"}, 3*time.Minute
	if hizli {
		arg, sure = append(arg, hizliYol...), 30*time.Second
	}
	c, err := y.sor(ctx, dizin, sure, "https://www.youtube.com/watch?v="+id, arg...)
	if err != nil {
		return Adres{}, err
	}
	a := Adres{Zaman: time.Now(), Hizli: hizli}
	for _, x := range c.Adres {
		if !strings.HasPrefix(x.URL, "https://") {
			return Adres{}, errors.New("video adresi alınamadı")
		}
		a.URL = append(a.URL, x.URL)
		a.UA = x.UA
		a.Bicim = strings.TrimPrefix(a.Bicim+"+"+x.Bicim, "+")
	}
	if len(a.URL) == 0 {
		return Adres{}, errors.New("video adresi alınamadı")
	}
	return a, nil
}

func BosAlan(yol string) uint64 {
	var s syscall.Statfs_t
	if syscall.Statfs(yol, &s) != nil {
		return 0
	}
	return s.Bavail * uint64(s.Bsize)
}

// VideoIndir saves a video for offline use.
func (y *Yt) VideoIndir(ctx context.Context, v cekirdek.Video) error {
	if !cekirdek.IDGecerli(v.ID) {
		return errors.New("geçersiz video")
	}
	if BosAlan(y.D.Dizin) < 3<<30 {
		return errors.New("diskte yer kalmadı")
	}
	ctx, iptal := context.WithTimeout(ctx, 2*time.Hour)
	defer iptal()
	gec := y.D.Yol("gelen", v.ID+".mp4")
	_, err := calistir(y.komut(ctx, y.Dizin(), "-f", bicim, "--merge-output-format", "mp4", "--remux-video", "mp4", "--no-playlist",
		"-o", y.D.Yol("gelen", "%(id)s.%(ext)s"), "--", "https://www.youtube.com/watch?v="+v.ID))
	if err != nil {
		return err
	}
	y.Kapak(ctx, v.ID)
	b, _ := json.Marshal(v)
	if err := cekirdek.Yaz(y.D.Yol("indirilen", v.ID+".json"), b, 0o644); err != nil {
		return err
	}
	return os.Rename(gec, y.D.VideoYolu(v.ID))
}

// ---- updating yt-dlp from PyPI, the project's own package page ----

type pypi struct {
	Info struct {
		Version  string   `json:"version"`
		Requires []string `json:"requires_dist"`
	} `json:"info"`
	URLs []struct {
		Type    string `json:"packagetype"`
		URL     string `json:"url"`
		Digests struct {
			SHA256 string `json:"sha256"`
		} `json:"digests"`
	} `json:"urls"`
}

func paket(ctx context.Context, yol string) (pypi, []byte, error) {
	var p pypi
	b, err := indir(ctx, PyPI+"/"+yol+"/json", 30<<20)
	if err != nil {
		return p, nil, err
	}
	if err := json.Unmarshal(b, &p); err != nil {
		return p, nil, err
	}
	return p, nil, nil
}

func tekerlek(ctx context.Context, p pypi) ([]byte, error) {
	for _, u := range p.URLs {
		if u.Type != "bdist_wheel" || !strings.HasPrefix(u.URL, "https://") {
			continue
		}
		b, err := indir(ctx, u.URL, 40<<20)
		if err != nil {
			return nil, err
		}
		o := sha256.Sum256(b)
		if hex.EncodeToString(o[:]) != u.Digests.SHA256 {
			return nil, errors.New("indirilen dosya bozuk")
		}
		return b, nil
	}
	return nil, errors.New("paket bulunamadı")
}

func zipAc(b []byte, hedef string) error {
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return err
	}
	for _, f := range z.File {
		if !filepath.IsLocal(f.Name) {
			return errors.New("paket içinde geçersiz yol")
		}
		if f.FileInfo().IsDir() || strings.Contains(f.Name, ".data/") {
			continue
		}
		yol := filepath.Join(hedef, f.Name)
		if err := os.MkdirAll(filepath.Dir(yol), 0o755); err != nil {
			return err
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		w, err := os.Create(yol)
		if err == nil {
			_, err = io.Copy(w, io.LimitReader(r, 100<<20))
			if e := w.Close(); err == nil {
				err = e
			}
		}
		r.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

var ejsKalip = regexp.MustCompile(`^yt-dlp-ejs==([0-9][0-9.]*)`)

// Guncelle installs a newer yt-dlp after trying it on deneme (a video ID that
// may be empty). It returns the new version, or "" when nothing changed.
func (y *Yt) Guncelle(ctx context.Context, deneme string) (string, error) {
	p, _, err := paket(ctx, "yt-dlp")
	if err != nil {
		return "", err
	}
	yeni := p.Info.Version
	if !surumKalip.MatchString(yeni) {
		return "", errors.New("beklenmeyen sürüm: " + yeni)
	}
	if !eski(y.Surum(), yeni) {
		return "", nil
	}
	hedef := y.D.Yol("ytdl", yeni)
	if err := y.kur(ctx, p, hedef); err != nil {
		os.RemoveAll(hedef)
		return "", err
	}
	c, iptal := context.WithTimeout(ctx, time.Minute)
	defer iptal()
	if _, err := calistir(y.komut(c, hedef, "--version")); err != nil {
		os.RemoveAll(hedef)
		return "", fmt.Errorf("yeni sürüm açılmadı: %w", err)
	}
	if deneme != "" {
		if _, err := y.coz(ctx, hedef, deneme, false); err != nil {
			if _, e := y.coz(ctx, y.Dizin(), deneme, false); e == nil {
				os.RemoveAll(hedef)
				return "", fmt.Errorf("yeni sürüm denemeyi geçemedi: %w", err)
			}
		}
	}
	onceki := y.Dizin()
	if err := cekirdek.Yaz(y.D.Yol("ytdl", "guncel"), []byte(yeni+"\n"), 0o644); err != nil {
		return "", err
	}
	l, _ := os.ReadDir(y.D.Yol("ytdl"))
	for _, e := range l {
		t := y.D.Yol("ytdl", e.Name())
		if e.IsDir() && surumKalip.MatchString(e.Name()) && t != hedef && t != onceki {
			os.RemoveAll(t)
		}
	}
	return yeni, nil
}

func (y *Yt) kur(ctx context.Context, p pypi, hedef string) error {
	os.RemoveAll(hedef)
	b, err := tekerlek(ctx, p)
	if err != nil {
		return err
	}
	if err := zipAc(b, hedef); err != nil {
		return err
	}
	for _, r := range p.Info.Requires {
		if m := ejsKalip.FindStringSubmatch(r); m != nil {
			q, _, err := paket(ctx, "yt-dlp-ejs/"+m[1])
			if err != nil {
				return err
			}
			if b, err = tekerlek(ctx, q); err != nil {
				return err
			}
			if err := zipAc(b, hedef); err != nil {
				return err
			}
			break
		}
	}
	// Compiled once here instead of at every start.
	if b, err := exec.CommandContext(ctx, "python3", "-m", "compileall", "-q", hedef).CombinedOutput(); err != nil {
		log.Printf("derleme: %v %.200s", err, b)
	}
	return os.WriteFile(filepath.Join(hedef, "SURUM"), []byte(p.Info.Version+"\n"), 0o644)
}

// Internet reports whether YouTube can be reached.
func Internet() bool {
	if s := os.Getenv("VIDEOLARIM_NET"); s != "" { // tests
		return s == "1"
	}
	c, err := net.DialTimeout("tcp", "www.youtube.com:443", 6*time.Second)
	if err != nil {
		return false
	}
	c.Close()
	return true
}

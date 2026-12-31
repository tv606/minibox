// Package cekirdek keeps settings, usage and the video lists on disk.
package cekirdek

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

type Kaynak struct {
	URL string `json:"url"`
	Ad  string `json:"ad"`
}

// Kids sources keep their youtubekids.com address; that is how they are told
// apart from ordinary YouTube ones.
const kidsKok = "https://www.youtubekids.com/"

func kidsMi(url string) bool { return strings.HasPrefix(url, kidsKok) }

func (k Kaynak) Kids() bool { return kidsMi(k.URL) }

// CekURL is the address the lists are read from.
func (k Kaynak) CekURL() string {
	return strings.Replace(k.URL, kidsKok, "https://www.youtube.com/", 1)
}

// TekVideo returns the ID when the source is one video, not a channel.
func (k Kaynak) TekVideo() string {
	if _, id, ok := strings.Cut(k.URL, "/watch?v="); ok {
		return id
	}
	return ""
}

type Bolum struct {
	ID        string   `json:"id"`
	Ad        string   `json:"ad"`
	Acik      bool     `json:"acik"`
	Kaynaklar []Kaynak `json:"kaynaklar"`
}

type Ayar struct {
	Bolumler      []Bolum `json:"bolumler"`
	GunlukDk      int     `json:"gunluk_dk"` // 0 = no limit
	SesDuzeyi     int     `json:"ses_duzeyi"`
	Sesli         bool    `json:"sesli"`
	NormalYT      bool    `json:"normal_youtube"` // off: only YouTube Kids
	Pin           string  `json:"pin"`
	Depo          string  `json:"depo"` // "owner/repo"
	KatalogSurum  int     `json:"katalog_surum"`
	SonGuncelleme string  `json:"son_guncelleme"`
}

type Video struct {
	ID    string  `json:"id"`
	Ad    string  `json:"ad"`
	Sure  float64 `json:"sure"`
	Bolum string  `json:"bolum"`
	// Kaynak is the source address the video was listed from.
	Kaynak string `json:"kaynak"`
}

func (v Video) Kids() bool { return kidsMi(v.Kaynak) }

type Durum struct {
	Gun       string             `json:"gun"`
	Saniye    int                `json:"saniye"`
	Kaldi     map[string]float64 `json:"kaldi"`
	Son       *Video             `json:"son"`
	SonListe  string             `json:"son_liste"`
	SonSistem string             `json:"son_sistem"`
	SonYtdl   string             `json:"son_ytdl"`
	SonDepo   string             `json:"son_depo"`
}

type Depo struct {
	Dizin string
	Ayar  Ayar
	Durum Durum
}

func Varsayilan() Ayar {
	b := func(id, ad string) Bolum { return Bolum{ID: id, Ad: ad, Acik: true} }
	return Ayar{GunlukDk: 60, Sesli: true, SesDuzeyi: 80, Bolumler: []Bolum{
		b("hayvanlar", "Hayvanlar"), b("uzay", "Uzay"), b("deneyler", "Deneyler"),
		b("cizim", "Çizim"), b("muzik", "Müzik"), b("cizgifilm", "Çizgi film")}}
}

func Ac(dizin string) (*Depo, error) {
	d := &Depo{Dizin: dizin, Ayar: Varsayilan()}
	for _, a := range []string{"", "onbellek/kapak", "indirilen", "sesler", "sesonbellek", "gelen"} {
		if err := os.MkdirAll(filepath.Join(dizin, a), 0o755); err != nil {
			return nil, err
		}
	}
	d.oku("ayar.json", &d.Ayar)
	d.oku("durum.json", &d.Durum)
	if d.Durum.Kaldi == nil {
		d.Durum.Kaldi = map[string]float64{}
	}
	return d, nil
}

func (d *Depo) Yol(p ...string) string { return filepath.Join(append([]string{d.Dizin}, p...)...) }

func (d *Depo) oku(ad string, v any) {
	for _, u := range []string{"", ".yedek"} {
		b, err := os.ReadFile(d.Yol(ad + u))
		if err != nil {
			continue
		}
		if err = json.Unmarshal(b, v); err == nil {
			return
		}
		log.Printf("%s%s okunamadı: %v", ad, u, err)
	}
}

// Yaz replaces a file atomically so that a power cut never leaves half a file.
func Yaz(yol string, b []byte, izin os.FileMode) error {
	f, err := os.OpenFile(yol+".yeni", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, izin)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(yol+".yeni", yol)
}

func (d *Depo) yaz(ad string, v any) error {
	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	if eski, err := os.ReadFile(d.Yol(ad)); err == nil && json.Valid(eski) {
		_ = Yaz(d.Yol(ad+".yedek"), eski, 0o600)
	}
	if err = Yaz(d.Yol(ad), b, 0o600); err != nil {
		log.Printf("%s yazılamadı: %v", ad, err)
	}
	return err
}

func (d *Depo) AyarYaz() error  { return d.yaz("ayar.json", d.Ayar) }
func (d *Depo) DurumYaz() error { return d.yaz("durum.json", d.Durum) }

func (d *Depo) Bolum(id string) *Bolum {
	for i := range d.Ayar.Bolumler {
		if d.Ayar.Bolumler[i].ID == id {
			return &d.Ayar.Bolumler[i]
		}
	}
	return nil
}

// ---- daily limit ----

// GunKontrol starts a new day. The clock may fall back after the CMOS battery
// dies, so only a later date resets the counter.
func (d *Depo) GunKontrol(simdi time.Time) {
	g := simdi.Format("2006-01-02")
	if g > d.Durum.Gun {
		d.Durum.Gun, d.Durum.Saniye = g, 0
	}
}

func (d *Depo) KalanSn() int {
	if d.Ayar.GunlukDk == 0 {
		return 1 << 30
	}
	return max(0, d.Ayar.GunlukDk*60-d.Durum.Saniye)
}

// ---- PIN ----

func PinOzet(pin string) string {
	tuz := make([]byte, 16)
	rand.Read(tuz)
	return hex.EncodeToString(tuz) + "$" + pinHash(pin, tuz)
}

func pinHash(pin string, tuz []byte) string {
	k, err := pbkdf2.Key(sha256.New, pin, tuz, 60000, 32)
	if err != nil {
		panic(err)
	}
	return hex.EncodeToString(k)
}

func PinDogru(kayit, pin string) bool {
	t, h, ok := strings.Cut(kayit, "$")
	tuz, err := hex.DecodeString(t)
	return ok && err == nil && subtle.ConstantTimeCompare([]byte(h), []byte(pinHash(pin, tuz))) == 1
}

// ---- lists ----

// Liste returns the videos of a section that the settings allow.
func (d *Depo) Liste(bolum string) []Video { return d.suz(d.ListeHam(bolum)) }

func (d *Depo) ListeHam(bolum string) []Video {
	var v []Video
	d.oku("onbellek/"+bolum+".json", &v)
	return v
}

// Izinli reports whether the child may see v.
func (d *Depo) Izinli(v Video) bool { return d.Ayar.NormalYT || v.Kids() }

func (d *Depo) suz(l []Video) []Video {
	var out []Video
	for _, v := range l {
		if d.Izinli(v) {
			out = append(out, v)
		}
	}
	return out
}

// IzinliKaynaklar copies b with only the sources the settings allow.
func (d *Depo) IzinliKaynaklar(b Bolum) Bolum {
	var l []Kaynak
	for _, k := range b.Kaynaklar {
		if d.Ayar.NormalYT || k.Kids() {
			l = append(l, k)
		}
	}
	b.Kaynaklar = l
	return b
}

func (d *Depo) ListeYaz(bolum string, v []Video) error { return d.yaz("onbellek/"+bolum+".json", v) }

func (d *Depo) KapakYolu(id string) string { return d.Yol("onbellek", "kapak", id+".jpg") }
func (d *Depo) VideoYolu(id string) string { return d.Yol("indirilen", id+".mp4") }

func (d *Depo) Inmis(id string) bool {
	s, err := os.Stat(d.VideoYolu(id))
	return err == nil && s.Size() > 0
}

// Inenler lists the downloaded videos the child may see, newest first.
func (d *Depo) Inenler() []Video { return d.suz(d.InenlerHepsi()) }

func (d *Depo) InenlerHepsi() []Video {
	dosyalar, _ := filepath.Glob(d.Yol("indirilen", "*.mp4"))
	type k struct {
		v Video
		t time.Time
	}
	var l []k
	for _, f := range dosyalar {
		id := strings.TrimSuffix(filepath.Base(f), ".mp4")
		v := Video{ID: id, Ad: id}
		if b, err := os.ReadFile(d.Yol("indirilen", id+".json")); err == nil {
			_ = json.Unmarshal(b, &v)
		}
		if s, err := os.Stat(f); err == nil {
			l = append(l, k{v, s.ModTime()})
		}
	}
	sort.SliceStable(l, func(i, j int) bool { return l[i].t.After(l[j].t) })
	out := make([]Video, len(l))
	for i := range l {
		out[i] = l[i].v
	}
	return out
}

func (d *Depo) VideoSil(id string) {
	if IDGecerli(id) {
		os.Remove(d.VideoYolu(id))
		os.Remove(d.Yol("indirilen", id+".json"))
	}
}

var idKalip = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

func IDGecerli(id string) bool { return idKalip.MatchString(id) }

// KaynakDuzelt turns what an adult typed into a canonical YouTube Kids or
// YouTube address; the host tells which one it was.
func KaynakDuzelt(s string) (string, error) {
	s = strings.TrimSpace(s)
	hata := errors.New("YouTube Kids kanal veya video adresi yazın")
	if s == "" {
		return "", hata
	}
	if strings.HasPrefix(s, "@") {
		s = "https://www.youtube.com/" + s
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil {
		return "", hata
	}
	h := strings.ToLower(u.Hostname())
	h = strings.TrimPrefix(strings.TrimPrefix(h, "www."), "m.")
	if h == "youtu.be" {
		id := strings.Trim(u.Path, "/")
		if IDGecerli(id) {
			return "https://www.youtube.com/watch?v=" + id, nil
		}
		return "", hata
	}
	kok := "https://www.youtube.com/"
	if h == "youtubekids.com" {
		kok = kidsKok
		// Kids adds a list to video addresses; only the chosen video is wanted.
		if id := u.Query().Get("v"); IDGecerli(id) {
			return kok + "watch?v=" + id, nil
		}
	} else if h != "youtube.com" {
		return "", hata
	}
	if l := u.Query().Get("list"); l != "" && regexp.MustCompile(`^[A-Za-z0-9_-]+$`).MatchString(l) {
		return kok + "playlist?list=" + l, nil
	}
	if id := u.Query().Get("v"); IDGecerli(id) {
		return kok + "watch?v=" + id, nil
	}
	p := strings.Split(strings.Trim(u.Path, "/"), "/")
	if strings.HasPrefix(p[0], "@") && len(p[0]) > 1 {
		return kok + p[0] + "/videos", nil
	}
	if len(p) >= 2 && (p[0] == "channel" || p[0] == "c" || p[0] == "user") {
		return kok + p[0] + "/" + p[1] + "/videos", nil
	}
	return "", hata
}

// KatalogUygula replaces the channel lists with a signed remote catalogue.
func (d *Depo) KatalogUygula(b []byte, surum int) error {
	var k struct {
		Bolumler []Bolum `json:"bolumler"`
	}
	if err := json.Unmarshal(b, &k); err != nil {
		return err
	}
	if len(k.Bolumler) == 0 {
		return errors.New("katalog boş")
	}
	for i := range k.Bolumler {
		h := d.Bolum(k.Bolumler[i].ID)
		if h == nil {
			return fmt.Errorf("bilinmeyen bölüm: %q", k.Bolumler[i].ID)
		}
		for j := range k.Bolumler[i].Kaynaklar {
			a, err := KaynakDuzelt(k.Bolumler[i].Kaynaklar[j].URL)
			if err != nil {
				return fmt.Errorf("%s: %w", k.Bolumler[i].Kaynaklar[j].URL, err)
			}
			k.Bolumler[i].Kaynaklar[j].URL = a
		}
	}
	for _, y := range k.Bolumler {
		h := d.Bolum(y.ID)
		h.Acik, h.Kaynaklar = y.Acik, y.Kaynaklar
	}
	d.Ayar.KatalogSurum = surum
	return d.AyarYaz()
}

// DepoGecerli checks an "owner/repo" name.
func DepoGecerli(s string) bool {
	return regexp.MustCompile(`^[A-Za-z0-9-]+/[A-Za-z0-9._-]+$`).MatchString(s) && !strings.Contains(s, "..")
}

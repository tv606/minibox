package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/videolarim/videolarim/internal/cekirdek"
	c "github.com/videolarim/videolarim/internal/cizim"
	"github.com/videolarim/videolarim/internal/imza"
	"github.com/videolarim/videolarim/internal/yt"
)

// saniye is the heartbeat: day change, connectivity, then background work.
func (u *Uyg) saniye() {
	u.d.GunKontrol(time.Now())
	if u.oy != nil {
		u.oy.saniye()
		return
	}
	if time.Since(u.netBak) > time.Minute || (!u.net && time.Since(u.netBak) > 10*time.Second) {
		u.netBak = time.Now()
		go func() {
			n := yt.Internet()
			u.yap(func() { u.net = n })
		}()
	}
	if u.sesKaydet && u.cekilen == nil {
		u.sesKaydet = false
		u.d.AyarYaz()
	}
	if !u.mesgul && u.net && !u.onHazirla() {
		u.arkaPlan()
	}
}

func gecti(s string, d time.Duration) bool {
	t, err := time.ParseInLocation(zaman, s, time.Local)
	return err != nil || time.Since(t) > d || time.Until(t) > time.Hour
}

const zaman = "2006-01-02 15:04"

// arkaPlan starts at most one job, and only while nothing is playing.
func (u *Uyg) arkaPlan() {
	bos := time.Since(u.sonTus)
	simdi := time.Now().Format(zaman)
	is := func(f func() func()) {
		u.mesgul = true
		go func() {
			sonra := f()
			u.yap(func() {
				u.mesgul = false
				if sonra != nil {
					sonra()
				}
			})
		}()
	}
	switch {
	case u.canli && u.d.Ayar.Pin == "":
	case len(u.kuyruk) > 0:
		v := u.kuyruk[0]
		u.kuyruk, u.inen = u.kuyruk[1:], v.Ad
		is(func() func() {
			err := u.y.VideoIndir(context.Background(), v)
			return func() {
				u.inen = ""
				if err != nil {
					u.hata(v.Ad + " indirilemedi: " + err.Error())
				}
			}
		})
	case bos > 30*time.Second && gecti(u.d.Durum.SonYtdl, 24*time.Hour):
		u.d.Durum.SonYtdl = simdi
		u.d.DurumYaz()
		is(func() func() {
			_, err := u.y.Guncelle(context.Background(), denemeVideosu)
			return func() {
				if err != nil {
					u.hata("YouTube bileşeni güncellenemedi: " + err.Error())
				}
			}
		})
	case bos > 30*time.Second && u.d.Ayar.Depo != "" && gecti(u.d.Durum.SonDepo, 24*time.Hour):
		u.d.Durum.SonDepo = simdi
		u.d.DurumYaz()
		depo, k := u.d.Ayar.Depo, u.d.Ayar.KatalogSurum
		is(func() func() {
			_, sonra, err := depoBak(depo, k)
			return func() {
				if err != nil {
					u.hata("GitHub kontrolü: " + err.Error())
				}
				for _, f := range sonra {
					f(u)
				}
			}
		})
	case bos > 10*time.Second && gecti(u.d.Durum.SonListe, 6*time.Hour):
		u.d.Durum.SonListe = simdi
		u.d.DurumYaz()
		var l []cekirdek.Bolum
		for _, b := range u.d.Ayar.Bolumler {
			l = append(l, u.d.IzinliKaynaklar(b))
		}
		is(func() func() {
			var hata error
			for _, b := range l {
				if b.Acik && len(b.Kaynaklar) > 0 {
					hata = errors.Join(hata, u.y.Yenile(context.Background(), b))
				}
			}
			return func() {
				if hata != nil {
					u.hata("Liste yenilenemedi: " + hata.Error())
				}
			}
		})
	case !u.canli && bos > 2*time.Minute && gecti(u.d.Durum.SonSistem, 24*time.Hour):
		u.d.Durum.SonSistem = simdi
		u.d.DurumYaz()
		is(func() func() { kokCalis("sistem-guncelle"); return nil })
	}
}

func (u *Uyg) listeYenile(id string) {
	b := u.d.IzinliKaynaklar(*u.d.Bolum(id))
	go func() {
		if err := u.y.Yenile(context.Background(), b); err != nil {
			u.yap(func() { u.hata("Liste yenilenemedi: " + err.Error()) })
			return
		}
		u.yap(func() {})
	}()
}

func acikAnahtar() (string, error) {
	y := os.Getenv("VIDEOLARIM_ANAHTAR")
	if y == "" {
		y = anahtarYolu
	}
	b, err := os.ReadFile(y)
	if err != nil {
		return "", errors.New("imza anahtarı yüklenmemiş")
	}
	return string(b), nil
}

var depoKoku = "https://raw.githubusercontent.com/"

// depoBak looks at the repo's surum.json (an unsigned hint) and fetches what is
// newer. Everything fetched is verified against the owner's key.
func depoBak(depo string, katalog int) (string, []func(*Uyg), error) {
	ctx, i := context.WithTimeout(context.Background(), 10*time.Minute)
	defer i()
	ana := depoKoku + depo + "/main/yayin/"
	b, err := yt.Indir(ctx, ana+"surum.json", 1<<16)
	if err != nil {
		return "", nil, err
	}
	var s struct{ Menu, Katalog int }
	if err := json.Unmarshal(b, &s); err != nil {
		return "", nil, err
	}
	var ozet []string
	var sonra []func(*Uyg)
	if s.Katalog > katalog {
		p, err := yt.Indir(ctx, ana+"katalog.vup", 1<<20)
		if err != nil {
			return "", nil, err
		}
		f, err := katalogHazirla(p, katalog)
		if err != nil {
			return "", nil, err
		}
		sonra = append(sonra, f)
		ozet = append(ozet, "Kanal listesi yenilendi.")
	}
	if s.Menu > yapiNo() {
		p, err := yt.Indir(ctx, ana+"videolarim.vup", imza.EnBuyuk)
		if err != nil {
			return "", sonra, err
		}
		if err := menuYukle(p); err != nil {
			return "", sonra, err
		}
		ozet = append(ozet, fmt.Sprintf("Menü %d kuruldu, bir sonraki açılışta devreye girer.", s.Menu))
	}
	return strings.Join(ozet, " "), sonra, nil
}

func katalogHazirla(p []byte, eski int) (func(*Uyg), error) {
	k, err := acikAnahtar()
	if err != nil {
		return nil, err
	}
	b, ic, err := imza.Ac(k, p)
	if err != nil {
		return nil, err
	}
	if b.Tur != "katalog" {
		return nil, errors.New("bu dosya katalog değil")
	}
	if b.Surum <= eski {
		return nil, errors.New("katalog zaten güncel")
	}
	return func(u *Uyg) {
		if err := u.d.KatalogUygula(ic, b.Surum); err != nil {
			u.hata("Katalog: " + err.Error())
			return
		}
		u.d.Durum.SonListe = ""
	}, nil
}

func menuYukle(p []byte) error {
	f := filepath.Join(veriDizini(), "gelen", "menu.vup")
	if err := os.WriteFile(f, p, 0o644); err != nil {
		return err
	}
	defer os.Remove(f)
	s, err := kokCalis("menu-yukle", f)
	if err != nil {
		return errors.New(s)
	}
	return nil
}

func (u *Uyg) simdiGuncelle() {
	depo, k := u.d.Ayar.Depo, u.d.Ayar.KatalogSurum
	var satir []string
	var sonra []func(*Uyg)
	u.bekle("Güncelleniyor", func(yaz func(string)) error {
		if !yt.Internet() {
			return errors.New("İnternet bağlantısı yok")
		}
		yaz("YouTube bileşeni")
		s, err := u.y.Guncelle(context.Background(), denemeVideosu)
		satir = append(satir, "YouTube bileşeni: "+sonuc(err, evetHayir(s != "", s+" kuruldu", "güncel"))+".")
		if depo != "" {
			yaz("Menü ve kanal listesi")
			s, f, err := depoBak(depo, k)
			sonra = f
			satir = append(satir, "Menü ve kanallar: "+sonuc(err, evetHayir(s != "", s, "güncel."))+"")
		}
		if !u.canli {
			yaz("Sistem güncellemeleri, birkaç dakika sürebilir")
			_, err = kokCalis("sistem-guncelle")
			satir = append(satir, "Sistem: "+sonuc(err, "güncel")+".")
		}
		return nil
	}, func(err error) {
		for _, f := range sonra {
			f(u)
		}
		if err != nil {
			u.ac(u.bilgi("Güncellenemedi", err.Error()+".", nil))
			return
		}
		n := time.Now().Format(zaman)
		u.d.Durum.SonYtdl, u.d.Durum.SonDepo, u.d.Durum.SonSistem = n, n, n
		u.d.DurumYaz()
		u.ac(u.bilgi("Güncelleme bitti", strings.Join(satir, " "), nil))
	})
}

func sonuc(err error, iyi string) string {
	if err != nil {
		return "olmadı (" + err.Error() + ")"
	}
	return iyi
}

// usbYukle takes the signed files and family recordings from a USB stick.
func (u *Uyg) usbYukle() {
	k := u.d.Ayar.KatalogSurum
	var satir []string
	var sonra []func(*Uyg)
	u.bekle("USB bellek okunuyor", func(func(string)) error {
		s, err := kokCalis("usb-tara")
		if err != nil {
			return errors.New(s)
		}
		d := u.d.Yol("gelen", "usb")
		defer os.RemoveAll(d)
		if b, err := os.ReadFile(filepath.Join(d, "videolarim.vup")); err == nil {
			satir = append(satir, "Menü: "+sonuc(menuYukle(b), "kuruldu, menüyü yeniden başlatın")+".")
		}
		if b, err := os.ReadFile(filepath.Join(d, "katalog.vup")); err == nil {
			f, err := katalogHazirla(b, k)
			if err == nil {
				sonra = append(sonra, f)
			}
			satir = append(satir, "Kanal listesi: "+sonuc(err, "yenilendi")+".")
		}
		w, _ := filepath.Glob(filepath.Join(d, "sesler", "*.wav"))
		for _, x := range w {
			if b, err := os.ReadFile(x); err == nil {
				os.WriteFile(u.d.Yol("sesler", filepath.Base(x)), b, 0o644)
			}
		}
		if len(w) > 0 {
			satir = append(satir, fmt.Sprintf("%d ses kaydı alındı.", len(w)))
		}
		if strings.Contains(s, "anahtar") {
			satir = append(satir, "İmza anahtarı yüklendi.")
		}
		if len(satir) == 0 {
			return errors.New("USB bellekte videolarim dosyası bulunamadı")
		}
		return nil
	}, func(err error) {
		if err != nil {
			u.ac(u.bilgi("Yüklenemedi", err.Error()+".", nil))
			return
		}
		for _, f := range sonra {
			f(u)
		}
		u.ac(u.bilgi("USB'den yüklendi", strings.Join(satir, " "), nil))
	})
}

func (u *Uyg) kabukAc() {
	k := exec.Command("xterm", "-geometry", "102x28+0+0", "-fa", "Monospace", "-fs", "12", "-bg", "#211A33", "-fg", "#F6F3FA", "-e", "su", "-")
	if err := k.Start(); err != nil {
		u.ac(u.bilgi("Açılamadı", "Komut satırı açılamadı.", nil))
		return
	}
	u.p.Birak()
	go func() { k.Wait(); u.yap(u.p.Odak) }()
}

// ---- trying from USB and installing ----

func (u *Uyg) deneme() *Ekran {
	return &Ekran{Ad: "deneme", Acik: true, Geri: func() {}, Kur: func(t *c.Tuval) []Oge {
		t.Doldur(t.Rect, c.AcikZ)
		t.Yaz("Deneme", 40, 52, 38, 800, c.Zemin)
		paragraf(t, "Sistem şu an USB bellekten çalışıyor. Diske henüz dokunulmadı. Aşağıdakileri sırayla deneyin; hepsi çalışıyorsa diske kurun.", 40, 112, 940, 21, c.AcikS, 3)
		var o []Oge
		for i, b := range []struct {
			k, ad, alt string
			f          func()
		}{
			{"wifi", "1. Wi-Fi", "Ağları bulup bağlanın", u.wifi},
			{"test", "2. Görüntü ve ses", "Kısa bir video açılır, bip sesi duyulur", u.videoTesti},
			{"yt", "3. YouTube", "İnternetten bir video açılır", u.youtubeTesti},
			{"sesli", "4. Sesli okuma", "Türkçe bir cümle okunur", func() { u.s.Soyle("Merhaba. Sesli okuma çalışıyor.", 0) }},
		} {
			y := 192 + i*68
			t.Kutu(c.R(40, y, 944, 60), 14, c.Beyaz)
			t.Yaz(b.ad, 62, y+30, 21, 700, c.Zemin)
			t.Yaz(b.alt, 340, y+30, 18, 500, c.AcikS)
			o = append(o, dugme(b.k, "Dene", c.R(850, y+8, 120, 44), c.AcikD, c.Zemin, b.f))
		}
		t.Yaz("İşlemci: "+islemci(), 40, 492, 16, 500, c.AcikS)
		return append(o, dugme("kur", "Diske kur", c.R(40, 520, 220, 54), c.Vurgu, c.Zemin, u.diskSec),
			dugme("menu", "Menüyü diske kurmadan dene", c.R(284, 520, 320, 54), c.AcikD, c.Zemin, func() { u.degis(u.pinYeni(true)) }),
			dugme("kapat", "Kapat", c.R(628, 520, 140, 54), c.AcikD, c.Zemin, u.kapan))
	}}
}

func islemci() string {
	for _, l := range strings.Split(okuKisa("/proc/cpuinfo"), "\n") {
		if strings.HasPrefix(l, "model name") {
			_, s, _ := strings.Cut(l, ":")
			return strings.Join(strings.Fields(s), " ")
		}
	}
	return "?"
}

type disk struct {
	Yol, Ad string
	GB      int
}

func (u *Uyg) diskSec() {
	var l []disk
	u.bekle("Diskler aranıyor", func(func(string)) error {
		s, err := kokCalis("diskler")
		if err != nil {
			return err
		}
		return json.Unmarshal([]byte(s), &l)
	}, func(err error) {
		if err != nil || len(l) == 0 {
			u.ac(u.bilgi("Disk bulunamadı", "Kurulabilecek bir dahili disk görünmüyor. USB bellekler listelenmez.", nil))
			return
		}
		u.ac(&Ekran{Ad: "disk", Acik: true, Kur: func(t *c.Tuval) []Oge {
			g := u.sayfa(t, "Hangi diske kurulsun?")
			var o []Oge
			for i, d := range l {
				d := d
				o = append(o, dugme(d.Yol, fmt.Sprintf("%s   %d GB   (%s)", d.Ad, d.GB, d.Yol), c.R(40, 120+i*90, 944, 74), c.Beyaz, c.Zemin, func() { u.diskOnay(d) }))
			}
			return append(o, g)
		}})
	})
}

func (u *Uyg) diskOnay(d disk) {
	u.ac(u.yaziGir("Bu diskteki her şey silinecek", fmt.Sprintf("%s, %d GB (%s). Android ve diskteki tüm dosyalar kalıcı olarak silinir, geri getirilemez. Fişin takılı olduğundan emin olun. Devam etmek için büyük harfle SİL yazın.", d.Ad, d.GB, d.Yol), "", false, "Kur", func(s string) {
		if s != "SİL" && s != "SIL" {
			u.ac(u.bilgi("Kurulmadı", "Onay için SİL yazılması gerekiyor. Diske dokunulmadı.", nil))
			return
		}
		u.kapatUst()
		u.d.AyarYaz()
		son := ""
		u.bekle("Diske kuruluyor, kapatmayın", func(yaz func(string)) error {
			k := kok("diske-kur", d.Yol)
			p, err := k.StdoutPipe()
			if err != nil {
				return err
			}
			k.Stderr = k.Stdout
			if err := k.Start(); err != nil {
				return err
			}
			for s := bufio.NewScanner(p); s.Scan(); {
				son = s.Text()
				yaz(son)
			}
			return k.Wait()
		}, func(err error) {
			if err != nil {
				u.hata("kurulum: " + son)
				u.ac(u.bilgi("Kurulum tamamlanamadı", son, nil))
				return
			}
			u.ac(u.bilgi("Kurulum bitti", "Tamam deyince bilgisayar kapanır. Kapanınca USB belleği çıkarın ve yeniden açın.", u.kapan))
		})
	}))
}

package main

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/videolarim/videolarim/internal/ag"
	"github.com/videolarim/videolarim/internal/cekirdek"
	c "github.com/videolarim/videolarim/internal/cizim"
	"github.com/videolarim/videolarim/internal/yt"
)

type rnk = color.RGBA

func dugme(k, ad string, r image.Rectangle, zemin, yazi rnk, yap func()) Oge {
	return Oge{K: k, R: r, Yap: yap, Ciz: func(t *c.Tuval, o bool) {
		if o {
			t.Kutu(r.Inset(-6), 18, c.Zemin)
			t.Kutu(r.Inset(-3), 15, c.AcikZ)
		}
		t.Kutu(r, 12, zemin)
		t.YazOrta(c.Kisalt(ad, r.Dx()-16, 18, 700), r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2, 18, 700, yazi)
	}}
}

func gri(k, ad string, x, y, w int, yap func()) Oge {
	return dugme(k, ad, c.R(x, y, w, 48), c.AcikD, c.Zemin, yap)
}

func pembe(k, ad string, x, y, w int, yap func()) Oge {
	return dugme(k, ad, c.R(x, y, w, 48), c.Vurgu, c.Zemin, yap)
}

func anahtar(k string, x, y int, acik bool, yap func()) Oge {
	r := c.R(x, y, 72, 44)
	return Oge{K: k, R: r, Yap: yap, Ciz: func(t *c.Tuval, o bool) {
		if o {
			t.Kutu(r.Inset(-6), 28, c.Zemin)
			t.Kutu(r.Inset(-3), 25, c.Beyaz)
		}
		z, dx := c.Gri, 5
		if acik {
			z, dx = c.Yesil, 33
		}
		t.Kutu(r, 22, z)
		t.Kutu(c.R(x+dx, y+5, 34, 34), 17, c.Beyaz)
	}}
}

// sayfa draws a light adult page with a title and a back button.
func (u *Uyg) sayfa(t *c.Tuval, ad string) Oge {
	t.Doldur(t.Rect, c.AcikZ)
	t.Yaz(c.Kisalt(ad, 700, 34, 800), 40, 52, 34, 800, c.Zemin)
	return dugme("geri", "Geri", c.R(864, 26, 120, 52), c.Zemin, c.Metin, u.geri)
}

func paragraf(t *c.Tuval, s string, x, y, en, boy int, z color.Color, enFazla int) int {
	for _, l := range c.Sar(s, en, boy, 500, enFazla) {
		t.Yaz(l, x, y, boy, 500, z)
		y += boy * 14 / 10
	}
	return y
}

func (u *Uyg) bilgi(ad, s string, sonra func()) *Ekran {
	e := &Ekran{Ad: "bilgi", Acik: true}
	if sonra != nil {
		e.Geri = sonra
	}
	e.Kur = func(t *c.Tuval) []Oge {
		t.Doldur(t.Rect, c.AcikZ)
		t.Yaz(ad, 112, 150, 38, 800, c.Zemin)
		paragraf(t, s, 112, 210, 800, 23, c.AcikS, 7)
		return []Oge{pembe("tamam", "Tamam", 112, 460, 200, u.geri)}
	}
	return e
}

func (u *Uyg) onay(ad, s, evet string, yap func()) *Ekran {
	return &Ekran{Ad: "onay", Acik: true, Odak: "vazgec", Kur: func(t *c.Tuval) []Oge {
		t.Doldur(t.Rect, c.AcikZ)
		t.Yaz(ad, 112, 150, 38, 800, c.Zemin)
		paragraf(t, s, 112, 210, 800, 23, c.AcikS, 7)
		return []Oge{gri("vazgec", "Vazgeç", 112, 460, 200, u.geri),
			dugme("evet", evet, c.R(336, 460, 280, 48), c.Kirmizi, c.Beyaz, func() { u.kapatUst(); yap() })}
	}}
}

// bekle shows a progress page while is runs in the background.
func (u *Uyg) bekle(ad string, is func(yaz func(string)) error, sonra func(error)) {
	satir := ""
	e := &Ekran{Ad: "bekle", Acik: true, Geri: func() {}}
	e.Kur = func(t *c.Tuval) []Oge {
		t.Doldur(t.Rect, c.AcikZ)
		t.YazOrta(ad, 512, 260, 36, 800, c.Zemin)
		t.YazOrta(c.Kisalt(satir, 900, 20, 500), 512, 330, 20, 500, c.AcikS)
		return nil
	}
	u.ac(e)
	go func() {
		err := is(func(s string) { u.yap(func() { satir = s }) })
		u.yap(func() {
			for i, x := range u.yigin {
				if x == e {
					u.yigin = append(u.yigin[:i], u.yigin[i+1:]...)
					break
				}
			}
			sonra(err)
		})
	}()
}

// ---- text entry ----

func (u *Uyg) yaziGir(ad, aciklama, ilk string, gizli bool, tamam string, bitir func(string)) *Ekran {
	s := []rune(ilk)
	goster := !gizli
	e := &Ekran{Ad: "yazi", Acik: true, Odak: "tamam"}
	e.Harf = func(k *c.Tus) bool {
		if k.Ctrl || k.Alt {
			return false
		}
		if k.Sym == c.TusSil {
			if len(s) > 0 {
				s = s[:len(s)-1]
			}
			return true
		}
		if k.Harf != 0 && !(k.Harf == ' ' && e.Odak != "tamam") && len(s) < 200 {
			s = append(s, k.Harf)
			e.Odak = "tamam"
			return true
		}
		return false
	}
	e.Kur = func(t *c.Tuval) []Oge {
		g := u.sayfa(t, ad)
		paragraf(t, aciklama, 40, 130, 900, 20, c.AcikS, 4)
		t.Kutu(c.R(40, 250, 944, 68), 14, c.Zemin)
		t.Kutu(c.R(43, 253, 938, 62), 12, c.Beyaz)
		x := string(s)
		if !goster {
			x = strings.Repeat("•", len(s))
		}
		for c.En(x, 26, 500) > 890 {
			r := []rune(x)
			x = string(r[1:])
		}
		t.Yaz(x, 62, 284, 26, 500, c.Zemin)
		t.Doldur(c.R(64+c.En(x, 26, 500), 266, 2, 36), c.Zemin)
		o := []Oge{pembe("tamam", tamam, 40, 350, 220, func() { bitir(strings.TrimSpace(string(s))) })}
		if gizli {
			y := "Şifreyi göster"
			if goster {
				y = "Şifreyi gizle"
			}
			o = append(o, gri("goster", y, 284, 350, 200, func() { goster = !goster }))
		}
		return append(o, g)
	}
	return e
}

// ---- PIN ----

func (u *Uyg) pinEkran(ad, alt string, geri func(), bitir func(string)) *Ekran {
	pin := ""
	e := &Ekran{Ad: "pin", Acik: true, Geri: geri}
	bas := func(r rune) {
		if len(pin) < 4 {
			pin += string(r)
		}
		if len(pin) == 4 {
			p := pin
			pin = ""
			bitir(p)
		}
	}
	e.Harf = func(k *c.Tus) bool {
		if k.Harf >= '0' && k.Harf <= '9' {
			bas(k.Harf)
			return true
		}
		if k.Sym == c.TusSil && pin != "" {
			pin = pin[:len(pin)-1]
			return true
		}
		return false
	}
	e.Kur = func(t *c.Tuval) []Oge {
		t.Doldur(t.Rect, c.AcikZ)
		t.Yaz(ad, 110, 180, 40, 800, c.Zemin)
		paragraf(t, alt, 110, 236, 430, 20, c.AcikS, 5)
		for i := 0; i < 4; i++ {
			t.Kutu(c.R(110+i*72, 350, 56, 64), 14, c.Zemin)
			t.Kutu(c.R(113+i*72, 353, 50, 58), 11, c.Beyaz)
			if i < len(pin) {
				t.Kutu(c.R(128+i*72, 372, 20, 20), 10, c.Zemin)
			}
		}
		var o []Oge
		for i, s := range []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "Temizle", "0", "Sil"} {
			s := s
			r, z, y := c.R(602+i%3*108, 98+i/3*104, 96, 92), c.Beyaz, func() { bas(rune(s[0])) }
			boy := 34
			if s == "Temizle" {
				z, boy, y = c.AcikD, 18, func() { pin = "" }
			}
			if s == "Sil" {
				z, boy, y = c.AcikD, 18, func() { pin = pin[:max(0, len(pin)-1)] }
			}
			o = append(o, Oge{K: s, R: r, Yap: y, Ciz: func(t *c.Tuval, od bool) {
				if od {
					t.Kutu(r.Inset(-5), 22, c.Zemin)
				}
				t.Kutu(r, 18, z)
				t.YazOrta(s, r.Min.X+48, r.Min.Y+46, boy, 700, c.Zemin)
			}})
		}
		if e.Geri == nil {
			o = append(o, gri("geri", "Menüye dön", 110, 450, 180, u.geri))
		}
		return o
	}
	return e
}

func (u *Uyg) pinYeni(ilk bool) *Ekran {
	var geri func()
	alt := "4 haneli yeni bir PIN girin."
	if ilk {
		geri = func() {}
		alt = "Ayarları çocuktan korumak için 4 haneli bir PIN belirleyin. Sonra Ctrl + Alt + Y ile ayarlara girersiniz."
	}
	return u.pinEkran("PIN belirleyin", alt, geri, func(a string) {
		u.degis(u.pinEkran("PIN tekrar", "Aynı PIN'i bir kez daha girin.", geri, func(b string) {
			if a != b {
				u.degis(u.pinYeni(ilk))
				u.ac(u.bilgi("PIN'ler farklı", "İki giriş aynı değildi. Baştan deneyin.", nil))
				return
			}
			u.d.Ayar.Pin = cekirdek.PinOzet(a)
			u.d.AyarYaz()
			u.kapatUst()
			if ilk {
				u.ac(u.ayarlar())
			}
		}))
	})
}

func (u *Uyg) pinSor() *Ekran {
	if u.d.Ayar.Pin == "" {
		return u.pinYeni(true)
	}
	return u.pinEkran("Yetişkin girişi", "4 haneli PIN kodunu girin.", nil, func(p string) {
		if time.Now().Before(u.pinKil) {
			u.ac(u.bilgi("Biraz bekleyin", "Çok fazla yanlış deneme yapıldı. Bir dakika sonra yeniden deneyin.", nil))
			return
		}
		if !cekirdek.PinDogru(u.d.Ayar.Pin, p) {
			u.pinYan++
			if u.pinYan >= 5 {
				u.pinYan, u.pinKil = 0, time.Now().Add(time.Minute)
			}
			u.ac(u.bilgi("PIN yanlış", "Yeniden deneyin.", nil))
			return
		}
		u.pinYan = 0
		u.degis(u.ayarlar())
	})
}

// ---- settings ----

func (u *Uyg) ayarlar() *Ekran {
	e := &Ekran{Ad: "ayarlar", Acik: true, Geri: u.anaya}
	e.Kur = func(t *c.Tuval) []Oge {
		t.Doldur(t.Rect, c.AcikZ)
		t.Yaz("Ayarlar", 40, 52, 38, 800, c.Zemin)
		o := []Oge{dugme("geri", "Çocuk ekranına dön", c.R(746, 26, 238, 52), c.Zemin, c.Metin, u.anaya)}
		t.Kutu(c.R(40, 100, 540, 472), 20, c.Beyaz)
		t.Yaz("Bölümler", 64, 144, 24, 700, c.Zemin)
		o = append(o, pembe("ekle", "Kanal ekle", 426, 120, 130, func() { u.ac(u.kanalEkle("")) }))
		for i := range u.d.Ayar.Bolumler {
			b := &u.d.Ayar.Bolumler[i]
			y := 178 + i*64
			t.Doldur(c.R(64, y, 492, 2), c.AcikC)
			t.Yaz(b.Ad, 64, y+24, 20, 700, c.Zemin)
			d := fmt.Sprintf("%d kaynak, %d video", len(b.Kaynaklar), len(u.d.Liste(b.ID)))
			if len(b.Kaynaklar) == 0 {
				d = "Henüz boş"
			}
			t.Yaz(d, 64, y+47, 16, 500, c.AcikS)
			id := b.ID
			o = append(o, gri("d:"+id, "Düzenle", 366, y+9, 104, func() { u.ac(u.bolumAyar(id)) }),
				anahtar("a:"+id, 484, y+11, b.Acik, func() { b.Acik = !b.Acik; u.d.AyarYaz() }))
		}
		x := 604
		t.Kutu(c.R(x, 100, 380, 124), 20, c.Beyaz)
		t.Yaz("Günlük süre", x+24, 126, 20, 700, c.Zemin)
		s := fmt.Sprintf("%d dakika", u.d.Ayar.GunlukDk)
		if u.d.Ayar.GunlukDk == 0 {
			s = "Sınırsız"
		}
		t.YazOrta(s, x+190, 180, 27, 800, c.Zemin)
		dk := func(d int) func() {
			return func() { u.d.Ayar.GunlukDk = min(300, max(0, u.d.Ayar.GunlukDk+d)); u.d.AyarYaz() }
		}
		o = append(o, dugme("az", "−", c.R(x+24, 152, 56, 56), c.AcikD, c.Zemin, dk(-10)), dugme("cok", "+", c.R(x+300, 152, 56, 56), c.AcikD, c.Zemin, dk(10)))
		t.Kutu(c.R(x, 240, 380, 332), 20, c.Beyaz)
		satir := func(i int, a, b string) int {
			y := 242 + i*55
			if i > 0 {
				t.Doldur(c.R(x+24, y, 332, 2), c.AcikC)
			}
			t.Yaz(a, x+24, y+18, 18, 700, c.Zemin)
			t.Yaz(c.Kisalt(b, 230, 15, 500), x+24, y+39, 15, 500, c.AcikS)
			return y
		}
		kucuk := func(k, ad string, y int, f func()) Oge {
			return dugme(k, ad, c.R(x+216, y+7, 140, 42), c.AcikD, c.Zemin, f)
		}
		y := satir(0, "İndirilenler", fmt.Sprintf("%d video diskte", len(u.d.Inenler())))
		o = append(o, kucuk("indir", "Video indir", y, func() { u.ac(u.indirBolum()) }))
		y = satir(1, "Sesli okuma", evetHayir(u.d.Ayar.Sesli, "Açık", "Kapalı"))
		o = append(o, anahtar("sesli", x+284, y+6, u.d.Ayar.Sesli, func() { u.d.Ayar.Sesli = !u.d.Ayar.Sesli; u.d.AyarYaz() }))
		y = satir(2, "Normal YouTube", evetHayir(u.d.Ayar.NormalYT, "Açık", "Kapalı, yalnızca Kids"))
		o = append(o, anahtar("normal", x+284, y+6, u.d.Ayar.NormalYT, func() {
			u.d.Ayar.NormalYT = !u.d.Ayar.NormalYT
			u.d.AyarYaz()
			u.d.Durum.SonListe = "" // read the lists again soon
		}))
		y = satir(3, "Wi-Fi", evetHayir(u.net, "Bağlı", "Bağlantı yok"))
		o = append(o, kucuk("wifi", "Ağ seç", y, u.wifi))
		y = satir(4, "PIN kodu", "4 haneli")
		o = append(o, kucuk("pin", "Değiştir", y, func() { u.ac(u.pinYeni(false)) }))
		y = satir(5, "Teknik", "Durum ve onarım")
		o = append(o, kucuk("teknik", "Aç", y, u.teknik))
		if u.canli {
			o = append(o, dugme("kur", "Diske kur", c.R(560, 26, 170, 52), c.Vurgu, c.Zemin, u.diskSec))
		}
		return o
	}
	return e
}

func evetHayir(b bool, e, h string) string {
	if b {
		return e
	}
	return h
}

func (u *Uyg) bolumAyar(id string) *Ekran {
	e := &Ekran{Ad: "bolum", Acik: true}
	e.Kur = func(t *c.Tuval) []Oge {
		b := u.d.Bolum(id)
		g := u.sayfa(t, b.Ad)
		o := []Oge{pembe("ekle", "Kanal veya video ekle", 40, 96, 230, func() { u.ac(u.kanalEkle(id)) })}
		if len(b.Kaynaklar) == 0 {
			paragraf(t, "Bu bölüm boş. YouTube Kids'ten kanal veya tek tek video ekleyebilirsiniz.", 40, 200, 900, 21, c.AcikS, 3)
		}
		bas := 0
		fmt.Sscanf(e.Odak, "sil%d", &bas)
		bas = max(0, min(bas-3, len(b.Kaynaklar)-7))
		if len(b.Kaynaklar) > 7 {
			t.Yaz(fmt.Sprintf("%d kaynak, aşağı ok ile kaydırın", len(b.Kaynaklar)), 294, 120, 16, 500, c.AcikS)
		}
		for i := range b.Kaynaklar {
			k, y := b.Kaynaklar[i], 160+(i-bas)*60
			gorunur := i >= bas && i < bas+7
			if gorunur {
				tur := "YouTube Kids"
				if !k.Kids() {
					tur = evetHayir(u.d.Ayar.NormalYT, "Normal YouTube", "Normal YouTube, gizli")
				}
				t.Kutu(c.R(40, y, 944, 54), 14, c.Beyaz)
				t.Yaz(c.Kisalt(k.Ad, 500, 19, 700), 60, y+27, 19, 700, c.Zemin)
				t.Yaz(evetHayir(k.TekVideo() != "", "Video", "Kanal"), 580, y+27, 15, 500, c.AcikS)
				t.Yaz(tur, 650, y+27, 15, 500, c.AcikS)
			}
			i := i
			s := dugme(fmt.Sprint("sil", i), "Kaldır", c.R(858, y+6, 112, 42), c.AcikD, c.Zemin, func() {
				u.ac(u.onay("Kaldırılsın mı?", k.Ad+" bu bölümden kaldırılacak. İndirilen videolar silinmez.", "Kaldır", func() {
					b := u.d.Bolum(id)
					b.Kaynaklar = append(append([]cekirdek.Kaynak{}, b.Kaynaklar[:i]...), b.Kaynaklar[i+1:]...)
					u.d.AyarYaz()
					u.listeYenile(id)
				}))
			})
			ciz := s.Ciz
			s.Ciz = func(t *c.Tuval, od bool) {
				if gorunur {
					ciz(t, od)
				}
			}
			o = append(o, s)
		}
		return append(o, g)
	}
	return e
}

func (u *Uyg) kanalEkle(id string) *Ekran {
	if id == "" {
		return &Ekran{Ad: "bolumsec", Acik: true, Kur: func(t *c.Tuval) []Oge {
			g := u.sayfa(t, "Hangi bölüme eklensin?")
			var o []Oge
			for i, b := range u.d.Ayar.Bolumler {
				id := b.ID
				o = append(o, dugme(id, b.Ad, c.R(40+i%3*320, 140+i/3*120, 296, 96), c.Beyaz, c.Zemin, func() { u.degis(u.kanalEkle(id)) }))
			}
			return append(o, g)
		}}
	}
	aciklama := "youtubekids.com adresinde açtığınız kanalın veya videonun adresini yazın."
	if u.d.Ayar.NormalYT {
		aciklama += " Normal YouTube da açık: @kanaladi, kanal veya video adresi yazabilirsiniz. @ işareti AltGr + Q ile yazılır."
	}
	return u.yaziGir(u.d.Bolum(id).Ad+": ekle", aciklama,
		"", false, "Ekle", func(s string) {
			a, err := cekirdek.KaynakDuzelt(s)
			if err != nil {
				u.ac(u.bilgi("Adres anlaşılamadı", err.Error()+".", nil))
				return
			}
			kay := cekirdek.Kaynak{URL: a}
			if !kay.Kids() && !u.d.Ayar.NormalYT {
				u.ac(u.bilgi("Normal YouTube kapalı", "Yalnızca youtubekids.com adresleri eklenebilir. Normal YouTube eklemek için Ayarlar ekranından açın.", nil))
				return
			}
			for _, k := range u.d.Bolum(id).Kaynaklar {
				if k.URL == a {
					u.ac(u.bilgi("Zaten ekli", "Bu adres bu bölümde var.", nil))
					return
				}
			}
			var ad string
			var n int
			u.bekle("Adres kontrol ediliyor", func(yaz func(string)) error {
				x, v, err := u.y.Listele(context.Background(), kay.CekURL(), 5)
				ad, n = x, len(v)
				if kay.TekVideo() != "" && n > 0 {
					ad = v[0].Ad
				}
				return err
			}, func(err error) {
				if err != nil {
					u.hata("Kaynak eklenemedi: " + err.Error())
					u.ac(u.bilgi("Bulunamadı", "Adresi ve internet bağlantısını kontrol edin.", nil))
					return
				}
				if n == 0 {
					u.ac(u.bilgi("Video yok", "Bu adreste oynatılabilecek video bulunamadı.", nil))
					return
				}
				b := u.d.Bolum(id)
				b.Kaynaklar = append(b.Kaynaklar, cekirdek.Kaynak{URL: a, Ad: ad})
				u.d.AyarYaz()
				u.kapatUst()
				u.listeYenile(id)
				u.ac(u.bilgi("Eklendi", ad+" eklendi. Videolar ve kapaklar arka planda hazırlanıyor.", nil))
			})
		})
}

// ---- downloads ----

func (u *Uyg) indirBolum() *Ekran {
	return &Ekran{Ad: "indirbolum", Acik: true, Kur: func(t *c.Tuval) []Oge {
		g := u.sayfa(t, "Video indir")
		paragraf(t, "İndirilen videolar internet olmadan da açılır. Bir bölüm seçin.", 40, 112, 780, 20, c.AcikS, 2)
		var o []Oge
		for i, b := range u.d.Ayar.Bolumler {
			b := b
			o = append(o, dugme(b.ID, b.Ad, c.R(40+i%3*320, 160+i/3*110, 296, 90), c.Beyaz, c.Zemin, func() { u.ac(u.indirSec(b.Ad, u.d.Liste(b.ID))) }))
		}
		o = append(o, dugme("inen", fmt.Sprintf("Diskteki videolar (%d)", len(u.d.InenlerHepsi())), c.R(40, 380, 296, 90), c.AcikD, c.Zemin, func() { u.ac(u.indirSec("Diskteki videolar", u.d.InenlerHepsi())) }))
		s := fmt.Sprintf("Boş alan: %.0f GB", float64(yt.BosAlan(u.d.Dizin))/1e9)
		if u.inen != "" {
			s += fmt.Sprintf("   Şu an iniyor: %s   Sırada: %d", u.inen, len(u.kuyruk))
		}
		t.Yaz(c.Kisalt(s, 940, 18, 500), 40, 540, 18, 500, c.AcikS)
		return append(o, g)
	}}
}

func (u *Uyg) indirSec(ad string, l []cekirdek.Video) *Ekran {
	e := &Ekran{Ad: "indirsec", Acik: true}
	e.Kur = func(t *c.Tuval) []Oge {
		g := u.sayfa(t, ad)
		if len(l) == 0 {
			paragraf(t, "Burada henüz video yok.", 40, 160, 900, 21, c.AcikS, 1)
		}
		bas := 0
		for i, v := range l {
			if v.ID == e.Odak {
				bas = i
			}
		}
		bas = max(0, min(bas-3, len(l)-7))
		var o []Oge
		for i, v := range l {
			v, y := v, 100+(i-bas)*68
			var s string
			z := c.AcikD
			sirada := u.inen == v.Ad
			for _, k := range u.kuyruk {
				sirada = sirada || k.ID == v.ID
			}
			switch {
			case u.d.Inmis(v.ID):
				s = "Sil"
			case sirada:
				s = "Sırada"
			default:
				s, z = "İndir", c.Vurgu
			}
			r := c.R(850, y+9, 120, 44)
			if y >= 90 && y+60 <= Y-8 {
				t.Kutu(c.R(40, y, 944, 62), 14, c.Beyaz)
				t.Resim(c.Kapak(u.videoKapak(v.ID), 88, 50), c.R(48, y+6, 88, 50), 8)
				t.Yaz(c.Kisalt(v.Ad, 580, 18, 700), 154, y+31, 18, 700, c.Zemin)
				t.Yaz(sureYaz(v.Sure), 760, y+31, 16, 500, c.AcikS)
			}
			d := dugme(v.ID, s, r, z, c.Zemin, func() {
				switch {
				case u.d.Inmis(v.ID):
					u.ac(u.onay("Video silinsin mi?", v.Ad+" diskten silinecek.", "Sil", func() { u.d.VideoSil(v.ID) }))
				case !sirada:
					u.kuyruk = append(u.kuyruk, v)
				}
			})
			ciz := d.Ciz
			d.Ciz = func(t *c.Tuval, od bool) {
				if y >= 90 && y+60 <= Y-8 {
					ciz(t, od)
				}
			}
			o = append(o, d)
		}
		return append(o, g)
	}
	return e
}

func sureYaz(s float64) string { return fmt.Sprintf("%d:%02d", int(s)/60, int(s)%60) }

// ---- Wi-Fi ----

func (u *Uyg) wifi() {
	var l []ag.Ag
	u.bekle("Ağlar aranıyor", func(func(string)) (err error) { l, err = ag.Tara(); return }, func(err error) {
		if err != nil {
			u.ac(u.bilgi("Wi-Fi", err.Error()+". Kablo ile bağlanabilirsiniz.", nil))
			return
		}
		if len(l) > 7 {
			l = l[:7]
		}
		e := &Ekran{Ad: "wifi", Acik: true}
		e.Kur = func(t *c.Tuval) []Oge {
			g := u.sayfa(t, "Wi-Fi ağları")
			var o []Oge
			for i, a := range l {
				a, y := a, 100+i*58
				t.Kutu(c.R(40, y, 944, 52), 14, c.Beyaz)
				t.Yaz(c.Kisalt(a.Ad, 440, 20, 700), 60, y+26, 20, 700, c.Zemin)
				t.Yaz(evetHayir(a.Sifre, "Şifreli", "Şifresiz"), 520, y+26, 16, 500, c.AcikS)
				for j := 0; j < 4; j++ {
					z := c.AcikD
					if a.Guc > j*25 {
						z = c.Yesil
					}
					t.Kutu(c.R(660+j*14, y+36-j*6, 9, 6+j*6), 2, z)
				}
				o = append(o, dugme("w"+a.Ad, evetHayir(a.Bagli, "Bağlı", "Bağlan"), c.R(840, y+5, 130, 42), evetRenk(a.Bagli), c.Zemin, func() {
					if a.Bagli {
						return
					}
					if !a.Sifre {
						u.wifiBaglan(a.Ad, "")
						return
					}
					u.ac(u.yaziGir(a.Ad, "Wi-Fi şifresini yazın. Büyük ve küçük harf farklıdır.", "", true, "Bağlan", func(s string) { u.wifiBaglan(a.Ad, s) }))
				}))
			}
			o = append(o, gri("yenile", "Yeniden ara", 40, 526, 180, func() { u.kapatUst(); u.wifi() }),
				gri("baska", "Başka evin ağını kaydet", 244, 526, 270, func() {
					u.ac(u.yaziGir("Başka evin ağı", "Ağın adını, modemde göründüğü gibi yazın.", "", false, "Devam", func(ad string) {
						if ad == "" {
							return
						}
						u.degis(u.yaziGir(ad, "Bu ağın şifresini yazın. Netbook o eve gidince kendiliğinden bağlanır.", "", true, "Kaydet", func(s string) {
							if len(s) > 0 && len(s) < 8 {
								u.ac(u.bilgi("Şifre kısa", "Wi-Fi şifresi en az 8 karakterdir.", nil))
								return
							}
							u.kapatUst()
							if err := ag.Ekle(ad, s); err != nil {
								u.ac(u.bilgi("Kaydedilemedi", err.Error()+".", nil))
								return
							}
							u.ac(u.bilgi("Kaydedildi", ad+" kaydedildi. O evde açıldığında kendiliğinden bağlanır.", nil))
						}))
					}))
				}))
			return append(o, g)
		}
		u.ac(e)
	})
}

func evetRenk(b bool) rnk {
	if b {
		return c.AcikD
	}
	return c.Vurgu
}

func (u *Uyg) wifiBaglan(ad, sifre string) {
	u.bekle(ad+" ağına bağlanılıyor", func(func(string)) error { return ag.Baglan(ad, sifre) }, func(err error) {
		if err != nil {
			u.ac(u.bilgi(err.Error(), "Şifreyi ve modeme olan uzaklığı kontrol edip yeniden deneyin.", nil))
			return
		}
		u.netBak = time.Time{}
		for len(u.yigin) > 1 && (u.ust().Ad == "yazi" || u.ust().Ad == "wifi") {
			u.kapatUst()
		}
		u.ac(u.bilgi("Bağlandı", ad+" ağına bağlanıldı.", nil))
	})
}

// ---- technical page ----

func (u *Uyg) teknik() {
	var bilgi [][2]string
	u.bekle("Durum okunuyor", func(func(string)) error { bilgi = u.durumBilgi(); return nil }, func(error) {
		e := &Ekran{Ad: "teknik", Acik: true}
		e.Kur = func(t *c.Tuval) []Oge {
			g := u.sayfa(t, "Teknik ekran")
			t.Kutu(c.R(40, 96, 520, 296), 18, c.Beyaz)
			for i, b := range bilgi {
				t.Yaz(b[0], 60, 116+i*26, 16, 500, c.AcikS)
				t.Yaz(c.Kisalt(b[1], 320, 16, 700), 220, 116+i*26, 16, 700, c.Zemin)
			}
			t.Kutu(c.R(40, 406, 520, 172), 18, c.Beyaz)
			t.Yaz("Son hatalar", 60, 430, 17, 700, c.Zemin)
			if len(u.hatalar) == 0 {
				t.Yaz("Bu oturumda hata yok.", 60, 460, 15, 500, c.AcikS)
			}
			for i := 0; i < 4 && i < len(u.hatalar); i++ {
				t.Yaz(c.Kisalt(u.hatalar[len(u.hatalar)-1-i], 480, 15, 500), 60, 460+i*28, 15, 500, c.AcikS)
			}
			var o []Oge
			for i, b := range []struct {
				k, ad string
				f     func()
			}{
				{"test", "Görüntü ve ses testi", u.videoTesti},
				{"yttest", "YouTube testi", u.youtubeTesti},
				{"gunc", "Şimdi güncelle", u.simdiGuncelle},
				{"usb", "USB'den yükle", u.usbYukle},
				{"don", "Önceki sürüme dön", u.oncekiSurum},
				{"depo", "GitHub deposu", u.depoAyar},
				{"kayit", "Kaydı USB'ye kopyala", u.kayitUsb},
				{"menu", "Menüyü yeniden başlat", func() { u.bitti = true }},
				{"boot", "Bilgisayarı yeniden başlat", func() { go kokCalis("yeniden-baslat") }},
				{"fabrika", "Fabrika ayarları", u.fabrika},
				{"kabuk", "Komut satırı", u.komutSatiri},
			} {
				r := c.R(584+i%2*204, 100+i/2*80, 192, 66)
				z := c.Beyaz
				if b.k == "fabrika" {
					z = c.AcikD
				}
				b := b
				o = append(o, Oge{K: b.k, R: r, Yap: b.f, Ciz: func(t *c.Tuval, od bool) {
					if od {
						t.Kutu(r.Inset(-6), 18, c.Zemin)
						t.Kutu(r.Inset(-3), 15, c.AcikZ)
					}
					t.Kutu(r, 12, z)
					s := c.Sar(b.ad, 170, 17, 700, 2)
					for j, l := range s {
						t.YazOrta(l, r.Min.X+96, r.Min.Y+33+j*22-(len(s)-1)*11, 17, 700, c.Zemin)
					}
				}})
			}
			return append(o, g)
		}
		u.ac(e)
	})
}

func okuKisa(y string) string { b, _ := os.ReadFile(y); return strings.TrimSpace(string(b)) }

func (u *Uyg) durumBilgi() [][2]string {
	adAg, guc := ag.Bagli()
	s := "Bağlantı yok"
	if adAg != "" {
		s = fmt.Sprintf("%s, sinyal %%%d", adAg, guc)
	}
	var top, bos int
	for _, l := range strings.Split(okuKisa("/proc/meminfo"), "\n") {
		fmt.Sscanf(l, "MemTotal: %d", &top)
		fmt.Sscanf(l, "MemAvailable: %d", &bos)
	}
	isi := "Okunamadı"
	f, _ := filepath.Glob("/sys/class/hwmon/hwmon*/temp1_input")
	for _, x := range f {
		var v int
		if fmt.Sscan(okuKisa(x), &v); v > 0 {
			isi = fmt.Sprintf("%d °C", v/1000)
		}
	}
	bosDeger := func(s string) string { return evetHayir(s != "", s, "Henüz yok") }
	return [][2]string{
		{"İnternet", evetHayir(yt.Internet(), "Çalışıyor", "Yok")}, {"Ağ", s},
		{"Boş disk", fmt.Sprintf("%.1f GB", float64(yt.BosAlan(u.d.Dizin))/1e9)},
		{"Boş RAM", fmt.Sprintf("%d / %d MB", bos/1024, top/1024)}, {"İşlemci ısısı", isi},
		{"Menü sürümü", Yapi}, {"yt-dlp sürümü", u.y.Surum()},
		{"Sistem", debianSurum()}, {"Son güncelleme", bosDeger(u.d.Durum.SonSistem)},
		{"GitHub deposu", bosDeger(u.d.Ayar.Depo)}, {"Son video açılışı", bosDeger(u.sonSure)},
	}
}

func debianSurum() string { return "Debian " + okuKisa("/etc/debian_version") }

func (u *Uyg) videoTesti() {
	y := os.Getenv("VIDEOLARIM_DENEME")
	if y == "" {
		y = "/opt/videolarim/deneme.mp4"
	}
	u.testOynat("Renkli görüntü ve ses", yt.Adres{URL: []string{y}})
}

func (u *Uyg) testOynat(ad string, a yt.Adres) {
	o := &oynatici{u: u, l: []cekirdek.Video{{ID: "deneme", Ad: ad}}, iptal: func() {}, odak: oynatNo}
	u.oy = o
	u.ac(&Ekran{Ad: "yukleniyor", Acik: true, Geri: o.kapat, Kur: func(t *c.Tuval) []Oge {
		t.Doldur(t.Rect, c.Zemin)
		t.YazOrta("Açılıyor…", 512, 300, 30, 700, c.Metin)
		return nil
	}})
	o.basla(a)
}

const denemeVideosu = "jNQXAC9IVRw" // the first YouTube video, short and stable

func (u *Uyg) youtubeTesti() {
	var a yt.Adres
	b := time.Now()
	u.bekle("YouTube deneniyor", func(func(string)) (err error) {
		u.y.Unut(denemeVideosu)
		a, err = u.y.Coz(context.Background(), denemeVideosu)
		return
	}, func(err error) {
		if err != nil {
			u.hata("YouTube testi: " + err.Error())
			u.ac(u.bilgi("YouTube açılamadı", evetHayir(yt.Internet(), "İnternet var, ama YouTube bileşeni çalışmadı. Önce 'Şimdi güncelle' deyin.", "İnternet bağlantısı yok."), nil))
			return
		}
		u.testOynat(fmt.Sprintf("YouTube testi (%.0f saniyede hazırlandı)", time.Since(b).Seconds()), a)
	})
}

func (u *Uyg) oncekiSurum() {
	u.ac(u.onay("Önceki sürüme dönülsün mü?", "Menü bir önceki sürümle yeniden başlar. Ayarlar ve videolar korunur.", "Dön", func() {
		u.bekle("Dönülüyor", func(func(string)) error { _, err := kokCalis("geri-al"); return err }, func(err error) {
			if err != nil {
				u.ac(u.bilgi("Önceki sürüm yok", "Menü henüz hiç güncellenmemiş.", nil))
				return
			}
			u.bitti = true
		})
	}))
}

func (u *Uyg) depoAyar() {
	u.ac(u.yaziGir("GitHub deposu", "Güncellemelerin alınacağı depoyu kullanıcı/depo biçiminde yazın. Boş bırakırsanız uzaktan güncelleme kapanır.", u.d.Ayar.Depo, false, "Kaydet", func(s string) {
		s = strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(s, "https://"), "github.com/"), "/")
		if s != "" && !cekirdek.DepoGecerli(s) {
			u.ac(u.bilgi("Depo adı geçersiz", "Örnek: kullanici/videolarim", nil))
			return
		}
		u.d.Ayar.Depo = s
		u.d.AyarYaz()
		u.kapatUst()
	}))
}

func (u *Uyg) kayitUsb() {
	u.bekle("Kayıt kopyalanıyor", func(func(string)) error {
		var b strings.Builder
		for _, x := range u.durumBilgi() {
			if x[0] != "Ağ" {
				fmt.Fprintf(&b, "%s: %s\n", x[0], x[1])
			}
		}
		b.WriteString("\n" + okuKisa(u.d.Yol("kayit.txt")))
		if err := os.WriteFile(u.d.Yol("gelen", "kayit.txt"), []byte(b.String()), 0o644); err != nil {
			return err
		}
		_, err := kokCalis("usb-kayit")
		return err
	}, func(err error) {
		if err != nil {
			u.ac(u.bilgi("Kopyalanamadı", "USB bellek takılı mı kontrol edin.", nil))
			return
		}
		u.ac(u.bilgi("Kopyalandı", "USB bellekte videolarim-kayit.txt dosyası var. Belleği çıkarabilirsiniz.", nil))
	})
}

func (u *Uyg) fabrika() {
	u.ac(u.onay("Her şey silinsin mi?", "Kanallar, indirilen videolar, izleme bilgileri, PIN ve ayarlar silinir. Wi-Fi ağları kalır. Bu işlem geri alınamaz.", "Hepsini sil", func() {
		for _, x := range []string{"ayar.json", "ayar.json.yedek", "durum.json", "durum.json.yedek", "onbellek", "indirilen", "sesler", "sesonbellek", "gelen"} {
			os.RemoveAll(u.d.Yol(x))
		}
		u.d.Ayar, u.d.Durum = cekirdek.Varsayilan(), cekirdek.Durum{}
		u.bitti = true
	}))
}

func (u *Uyg) komutSatiri() {
	s, _ := kokCalis("sifre-var")
	if s != "evet" {
		u.ac(u.yaziGir("Yönetici şifresi belirleyin", "Komut satırı için ayrı bir şifre gerekir, en az 8 karakter. Bir kez belirlenir, unutmayın.", "", true, "Kaydet", func(p string) {
			if len(p) < 8 {
				u.ac(u.bilgi("Şifre kısa", "En az 8 karakter olmalı.", nil))
				return
			}
			k := kok("sifre-koy")
			k.Stdin = strings.NewReader(p)
			if err := k.Run(); err != nil {
				u.ac(u.bilgi("Kaydedilemedi", "Şifre kaydedilemedi.", nil))
				return
			}
			u.kapatUst()
			u.kabukAc()
		}))
		return
	}
	u.kabukAc()
}

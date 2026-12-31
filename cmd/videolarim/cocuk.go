package main

import (
	"context"
	"fmt"
	"image"
	"path/filepath"
	"strings"
	"time"

	"github.com/videolarim/videolarim/internal/cekirdek"
	c "github.com/videolarim/videolarim/internal/cizim"
	"github.com/videolarim/videolarim/internal/yt"
)

func (u *Uyg) sureCubugu(t *c.Tuval, x int) {
	if u.d.Ayar.GunlukDk == 0 {
		return
	}
	t.Simge("saat", x+17, 54, 34, c.Vurgu)
	t.Kutu(c.R(x+46, 45, 190, 18), 9, c.Cizgi)
	w := 190 * u.d.KalanSn() / (u.d.Ayar.GunlukDk * 60)
	if w > 0 {
		t.Kutu(c.R(x+46, 45, max(18, w), 18), 9, c.Vurgu)
	}
}

func yuvarlak(k, simge, ses string, x, y, cap int, yap func()) Oge {
	r := c.R(x, y, cap, cap)
	return Oge{K: k, R: r, Ses: ses, Yap: yap, Ciz: func(t *c.Tuval, o bool) {
		if o {
			t.Cerceve(r, cap/2, c.Zemin)
		}
		t.Kutu(r, cap/2, c.Panel)
		t.Simge(simge, x+cap/2, y+cap/2, cap/2+2, c.Metin)
	}}
}

type karo struct {
	k, ad, kapak string
	oran         float64
	oynat        bool
	yap          func()
}

func (u *Uyg) karoOge(a karo, x, y, w, h, boy int) Oge {
	r := c.R(x, y, w, h)
	return Oge{K: a.k, R: image.Rect(x, y, x+w, y+h+38), Ses: a.ad, Yap: a.yap, Ciz: func(t *c.Tuval, o bool) {
		if y < 90 || y+h > Y {
			return
		}
		if o {
			t.Cerceve(r, 16, c.Zemin)
		}
		t.Resim(c.Kapak(a.kapak, w, h), r, 16)
		if a.oran > 0 {
			t.Kutu(c.R(x+12, y+h-17, w-24, 9), 4, c.Zemin)
			t.Kutu(c.R(x+12, y+h-17, max(9, int(float64(w-24)*min(1, a.oran))), 9), 4, c.Vurgu)
		}
		if a.oynat {
			t.Kutu(c.R(x+w/2-34, y+h/2-34, 68, 68), 34, c.Vurgu)
			t.Simge("oynat", x+w/2+2, y+h/2, 30, c.Zemin)
		}
		if o && u.d.Ayar.Sesli {
			t.Kutu(c.R(x+10, y+10, 40, 40), 20, c.Beyaz)
			t.Simge("ses", x+30, y+30, 24, c.Zemin)
		}
		t.YazOrta(c.Kisalt(a.ad, w, boy, 700), x+w/2, y+h+23, boy, 700, c.Metin)
	}}
}

func (u *Uyg) videoKapak(id string) string { return u.d.KapakYolu(id) }

func (u *Uyg) oran(v cekirdek.Video) float64 {
	if v.Sure <= 0 {
		return 0
	}
	return u.d.Durum.Kaldi[v.ID] / v.Sure
}

func (u *Uyg) anaMenu() *Ekran {
	e := &Ekran{Ad: "ana"}
	e.Geri = func() {}
	e.Kur = func(t *c.Tuval) []Oge {
		t.Doldur(t.Rect, c.Zemin)
		u.sureCubugu(t, 36)
		var k []karo
		if s := u.d.Durum.Son; s != nil && u.d.Izinli(*s) {
			v := *s
			k = append(k, karo{k: "v:" + v.ID, ad: "Devam et", kapak: u.videoKapak(v.ID), oran: u.oran(v), oynat: true, yap: func() { u.oynat([]cekirdek.Video{v}, 0) }})
		}
		for _, b := range u.d.Ayar.Bolumler {
			if b.Acik {
				id := b.ID
				k = append(k, karo{k: "b:" + id, ad: b.Ad, kapak: id, yap: func() { u.bolumAc(id) }})
			}
		}
		k = append(k, karo{k: "inen", ad: "İndirilenler", kapak: "inen", yap: func() { u.bolumAc("inen") }})
		var l []Oge
		for i, a := range k {
			l = append(l, u.karoOge(a, 36+i%4*243, 108+i/4*239, 221, 180, 20))
		}
		u.sesCubugu(t, c.R(672, 45, 130, 18))
		return append(l, yuvarlak("sesaz", "sesaz", "Sesi kıs", 584, 24, 60, func() { u.sesDegis(-10) }),
			yuvarlak("sescok", "sescok", "Sesi aç", 830, 24, 60, func() { u.sesDegis(10) }),
			yuvarlak("kapat", "kapat", "Bilgisayarı kapat", 928, 24, 60, func() { u.ac(u.kapatSor()) }))
	}
	return e
}

func (u *Uyg) bolumAc(id string) {
	ad, l := "İndirilenler", []cekirdek.Video(nil)
	if id == "inen" {
		l = u.d.Inenler()
	} else {
		ad, l = u.d.Bolum(id).Ad, u.d.Liste(id)
		if !u.net { // offline: only what is on the disk
			var y []cekirdek.Video
			for _, v := range l {
				if u.d.Inmis(v.ID) {
					y = append(y, v)
				}
			}
			if len(y) == 0 && len(l) > 0 {
				u.ac(u.internetYok())
				return
			}
			l = y
		}
	}
	if len(l) == 0 {
		u.ac(u.mesaj("uyari", "Burada henüz video yok", "Başka bir resim seçebilirsin."))
		return
	}
	u.ac(u.liste(ad, l))
}

func (u *Uyg) liste(ad string, l []cekirdek.Video) *Ekran {
	e := &Ekran{Ad: "liste", Odak: "v:" + l[0].ID}
	e.Kur = func(t *c.Tuval) []Oge {
		t.Doldur(t.Rect, c.Zemin)
		t.Yaz(c.Kisalt(ad, 500, 32, 800), 190, 54, 32, 800, c.Metin)
		if u.d.Ayar.GunlukDk > 0 {
			u.sureCubugu(t, 752)
		}
		sat := 0
		for i, v := range l {
			if "v:"+v.ID == e.Odak {
				sat = i / 3
			}
		}
		son := (len(l) - 1) / 3
		kay := max(0, min(sat, son-1))
		var o []Oge
		for i, v := range l {
			i, v := i, v
			a := karo{k: "v:" + v.ID, ad: v.Ad, kapak: u.videoKapak(v.ID), oran: u.oran(v), yap: func() { u.oynat(l, i) }}
			o = append(o, u.karoOge(a, 36+i%3*325, 108+(i/3-kay)*239, 302, 180, 18))
		}
		if son > 1 {
			h := max(60, 420*2/(son+1))
			t.Kutu(c.R(1002, 108, 14, 420), 7, c.Panel)
			t.Kutu(c.R(1002, 108+(420-h)*kay/max(1, son-1), 14, h), 7, c.Vurgu)
			u.cubuk = append(u.cubuk, Cubuk{R: c.R(990, 92, 34, 452), Cek: func(_, y int) {
				s := max(0, min(son-1, ((y-108-h/2)*(son-1)+(420-h)/2)/max(1, 420-h)))
				e.Odak = "v:" + l[s*3].ID
			}})
		}
		for i := kay * 3; i < min(len(l), kay*3+6); i++ {
			u.onSira = append(u.onSira, l[i].ID)
		}
		return append(o, yuvarlak("geri", "geri", "Geri", 36, 24, 60, u.geri),
			yuvarlak("ev", "ev", "Ana menü", 110, 24, 60, u.anaya))
	}
	return e
}

func (u *Uyg) sesli(t *c.Tuval, x, y int, a, b string) {
	if u.d.Ayar.Sesli {
		t.Kutu(c.R(x, y, 64, 64), 32, c.Beyaz)
		t.Simge("ses", x+32, y+32, 36, c.Zemin)
		x += 88
	}
	t.Yaz(a, x, y+16, 36, 800, c.Metin)
	t.Yaz(b, x, y+54, 21, 500, c.Soluk)
}

func buyuk(k, simge, ses string, x, y int, yap func()) Oge {
	r := c.R(x, y, 112, 112)
	return Oge{K: k, R: r, Ses: ses, Yap: yap, Ciz: func(t *c.Tuval, o bool) {
		z := c.Vurgu
		if o {
			t.Cerceve(r, 56, c.Zemin)
		} else {
			z = c.Soluk
		}
		t.Kutu(r, 56, z)
		t.Simge(simge, x+56, y+56, 54, c.Zemin)
	}}
}

func (u *Uyg) mesaj(simge, a, b string) *Ekran {
	return &Ekran{Ad: "mesaj", Soyle: a + ". " + b, Kur: func(t *c.Tuval) []Oge {
		t.Doldur(t.Rect, c.Zemin)
		t.Kutu(c.R(372, 90, 280, 230), 20, c.Panel)
		t.Simge(simge, 512, 205, 140, c.Soluk)
		u.sesli(t, 56, 450, a, b)
		return []Oge{buyuk("geri", "geri", "Geri", 856, 426, u.geri)}
	}}
}

func (u *Uyg) kapatSor() *Ekran {
	return &Ekran{Ad: "kapatsor", Soyle: "Bilgisayar kapansın mı?", Odak: "geri", Kur: func(t *c.Tuval) []Oge {
		t.Doldur(t.Rect, c.Zemin)
		t.YazOrta("Bilgisayar kapansın mı?", 512, 150, 40, 800, c.Metin)
		return []Oge{
			buyuk("geri", "geri", "Hayır, geri dön", 330, 270, u.geri),
			buyuk("kapat", "kapat", "Evet, kapat", 582, 270, u.kapan),
		}
	}}
}

func (u *Uyg) kapan() {
	u.d.DurumYaz()
	u.degis(&Ekran{Ad: "kapaniyor", Geri: func() {}, Kur: func(t *c.Tuval) []Oge {
		t.Doldur(t.Rect, c.Zemin)
		t.Simge("kapat", 512, 300, 90, c.Cizgi)
		return nil
	}})
	go kokCalis("kapat")
}

func (u *Uyg) sureDoldu() *Ekran {
	return &Ekran{Ad: "suredoldu", Soyle: "Bugünkü süren doldu. Yarın devam edebilirsin.", Kur: func(t *c.Tuval) []Oge {
		t.Doldur(t.Rect, c.Zemin)
		t.Resim(c.Kapak("gece", 1024, 400), c.R(0, 0, 1024, 400), 0)
		u.sesli(t, 56, 468, "Bugünkü süren doldu", "Yarın devam edebilirsin.")
		return []Oge{buyuk("kapat", "kapat", "Bilgisayarı kapat", 856, 444, u.kapan)}
	}}
}

func (u *Uyg) internetYok() *Ekran {
	return &Ekran{Ad: "internetyok", Soyle: "İnternet bağlantısı yok. İndirilen videoları izleyebilirsin.", Odak: "inen", Kur: func(t *c.Tuval) []Oge {
		t.Doldur(t.Rect, c.Zemin)
		t.Kutu(c.R(100, 130, 280, 230), 20, c.Panel)
		t.Simge("wifiyok", 240, 245, 140, c.Soluk)
		t.Simge("ileri", 446, 245, 72, c.Soluk)
		u.sesli(t, 100, 450, "İnternet bağlantısı yok", "İndirilen videoları izleyebilirsin.")
		r := c.R(512, 130, 410, 230)
		return []Oge{{K: "inen", R: r, Ses: "İndirilen videolar", Yap: func() { u.kapatUst(); u.bolumAc("inen") }, Ciz: func(t *c.Tuval, o bool) {
			if o {
				t.Cerceve(r, 20, c.Zemin)
			}
			t.Resim(c.Kapak("inen", 410, 230), r, 20)
		}}, yuvarlak("geri", "geri", "Geri", 36, 24, 60, u.geri)}
	}}
}

// ---- playing ----

// onHazirla looks up one visible video in advance, the focused one first, so
// that pressing it starts at once.
func (u *Uyg) onHazirla() bool {
	if u.ust().Ad != "liste" || time.Since(u.sonTus) < time.Second {
		return false
	}
	l := u.onSira
	if o := u.ust().Odak; strings.HasPrefix(o, "v:") {
		l = append([]string{o[2:]}, l...)
	}
	for _, id := range l {
		if _, ok := u.y.Hazir(id); ok || u.onDenendi[id] || u.d.Inmis(id) {
			continue
		}
		u.onDenendi[id] = true
		u.mesgul = true
		go func() {
			u.y.OnCoz(context.Background(), id)
			u.yap(func() { u.mesgul = false })
		}()
		return true
	}
	return false
}

func (u *Uyg) oynat(l []cekirdek.Video, i int) {
	v := l[i]
	if u.oy != nil {
		return
	}
	if u.d.KalanSn() == 0 {
		u.ac(u.sureDoldu())
		return
	}
	yerel := u.d.Inmis(v.ID)
	if !yerel && !u.net {
		u.ac(u.internetYok())
		return
	}
	ctx, iptal := context.WithCancel(context.Background())
	o := &oynatici{u: u, l: l, i: i, iptal: iptal, odak: oynatNo}
	u.oy = o
	e := &Ekran{Ad: "yukleniyor", Soyle: "Video açılıyor", Geri: func() { o.kapat() }}
	bas := time.Now()
	e.Kur = func(t *c.Tuval) []Oge {
		t.Doldur(t.Rect, c.Zemin)
		t.Resim(c.Kapak(u.videoKapak(v.ID), 560, 315), c.R(232, 96, 560, 315), 20)
		t.YazOrta(c.Kisalt(v.Ad, 860, 24, 700), 512, 448, 24, 700, c.Metin)
		n := int(time.Since(bas)/time.Second) % 4
		for k := 0; k < 4; k++ {
			z := c.Cizgi
			if k == n {
				z = c.Vurgu
			}
			t.Kutu(c.R(448+k*36, 496, 20, 20), 10, z)
		}
		return []Oge{yuvarlak("geri", "geri", "Geri", 36, 24, 60, u.geri)}
	}
	u.ac(e)
	go func() {
		a := yt.Adres{URL: []string{u.d.VideoYolu(v.ID)}}
		var err error
		if !yerel {
			if a, err = u.y.Coz(ctx, v.ID); err != nil && ctx.Err() == nil && yt.Internet() {
				// YouTube probably changed: fetch a newer yt-dlp and try once more.
				if s, e := u.y.Guncelle(ctx, ""); e == nil && s != "" {
					a, err = u.y.Coz(ctx, v.ID)
				}
			}
		}
		if ctx.Err() != nil {
			return
		}
		net := yerel || err == nil || yt.Internet()
		u.yap(func() {
			if u.oy != o || o.kapandi {
				return
			}
			if err != nil {
				u.hata(fmt.Sprintf("%s açılamadı: %v", v.Ad, err))
				u.oy = nil
				u.net = net
				if net {
					u.degis(u.mesaj("uyari", "Bu video açılamadı", "Başka bir video seçebilirsin."))
				} else {
					u.degis(u.internetYok())
				}
				return
			}
			if !yerel {
				u.sonSure = fmt.Sprintf("%.0f sn (%s)", time.Since(bas).Seconds(), evetHayir(a.Hizli, "hızlı", "uzun yol"))
			}
			o.hizli = a.Hizli
			o.basla(a)
		})
	}()
}

func soketYolu() string { return filepath.Join(veriDizini(), "mpv.soket") }

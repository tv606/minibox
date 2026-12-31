package main

import (
	"image"
	"time"

	"github.com/videolarim/videolarim/internal/cekirdek"
	c "github.com/videolarim/videolarim/internal/cizim"
	"github.com/videolarim/videolarim/internal/oynat"
	"github.com/videolarim/videolarim/internal/yt"
)

type oynatici struct {
	u       *Uyg
	l       []cekirdek.Video
	i       int
	m       *oynat.Mpv
	iptal   func()
	basladi bool
	kapandi bool
	durdu   bool
	cubuk   bool
	sonBak  time.Time
	odak    int
	konum   float64
	sure    float64
	sonraki int // index to play after closing, or -1
	doldu   bool
	bitince func()
}

func (o *oynatici) v() cekirdek.Video { return o.l[o.i] }

func (o *oynatici) basla(a yt.Adres) {
	v := o.v()
	o.sonraki = -1
	o.sure = v.Sure
	k := o.u.d.Durum.Kaldi[v.ID]
	o.u.s.Dur()
	m, err := oynat.Baslat(uint32(o.u.p.Video), soketYolu(), a.URL, a.UA, k, func(h oynat.Haber) { o.u.yap(func() { o.haber(h) }) })
	if err != nil {
		o.u.hata("mpv başlatılamadı: " + err.Error())
		o.u.oy = nil
		o.u.degis(o.u.mesaj("uyari", "Bu video açılamadı", "Başka bir video seçebilirsin."))
		return
	}
	o.m = m
}

func (o *oynatici) haber(h oynat.Haber) {
	u, v := o.u, o.v()
	if h.Bitti {
		o.bitti(h)
		return
	}
	if o.kapandi {
		return
	}
	o.konum = h.Konum
	if h.Sure > 0 {
		o.sure = h.Sure
	}
	if h.Basladi && !o.basladi {
		o.basladi = true
		u.p.VideoGoster()
		o.goster()
		if !o.deneme() {
			u.d.Durum.Son = &v
			if v.Bolum == "" {
				v.Bolum = "inen"
			}
		}
	}
}

func (o *oynatici) deneme() bool { return !cekirdek.IDGecerli(o.v().ID) }

func (o *oynatici) bitti(h oynat.Haber) {
	u, v := o.u, o.v()
	if u.oy != o {
		return
	}
	u.oy = nil
	if o.basladi {
		u.p.VideoGizle()
	}
	if !o.deneme() {
		if h.Konum > 5 {
			o.konum = h.Konum
		}
		if o.sure > 0 && o.konum > o.sure-15 || !o.kapandi && !h.Hata {
			delete(u.d.Durum.Kaldi, v.ID)
			if u.d.Durum.Son != nil && u.d.Durum.Son.ID == v.ID {
				u.d.Durum.Son = nil
			}
		} else if o.konum > 5 {
			u.d.Durum.Kaldi[v.ID] = o.konum
		}
		u.d.DurumYaz()
	}
	u.kirli = true
	u.kapatUst() // the loading screen
	switch {
	case o.doldu:
		u.ac(u.sureDoldu())
	case o.bitince != nil:
		o.bitince()
	case o.sonraki >= 0:
		if u.ust().Ad == "liste" {
			u.ust().Odak = "v:" + o.l[o.sonraki].ID
		}
		u.oynat(o.l, o.sonraki)
	case h.Hata && !o.kapandi:
		u.y.Unut(v.ID)
		u.hata(v.Ad + " oynatılamadı")
		u.net = yt.Internet()
		if u.net || u.d.Inmis(v.ID) {
			u.ac(u.mesaj("uyari", "Bu video açılamadı", "Başka bir video seçebilirsin."))
		} else {
			u.ac(u.internetYok())
		}
	default:
		if u.ust().Ad == "liste" && !o.kapandi && o.i+1 < len(o.l) {
			u.ust().Odak = "v:" + o.l[o.i+1].ID
		}
	}
}

// kapat stops at any stage: while resolving, buffering or playing.
func (o *oynatici) kapat() {
	if o.kapandi {
		return
	}
	o.kapandi = true
	o.iptal()
	if o.m != nil {
		o.m.Kapat()
		return
	}
	o.u.oy = nil
	o.u.kapatUst()
}

func (o *oynatici) goster() {
	o.sonBak = time.Now()
	if !o.cubuk {
		o.cubuk = true
		o.odak = 2
		o.u.p.CubukGoster(true)
	}
	o.u.kirli = true
}

func (o *oynatici) gizle() {
	o.cubuk = false
	o.u.p.CubukGoster(false)
}

// saniye runs once a second and counts the time really watched.
func (o *oynatici) saniye() {
	u := o.u
	if !o.basladi || o.kapandi {
		u.kirli = true
		return
	}
	if !o.durdu {
		u.p.Uyanik()
		if !o.deneme() {
			u.d.Durum.Saniye++
			if u.d.Durum.Saniye%10 == 0 {
				u.d.Durum.Kaldi[o.v().ID] = o.konum
				u.d.DurumYaz()
			}
			if u.d.KalanSn() == 0 {
				o.doldu = true
				o.kapat()
				return
			}
		}
		if o.cubuk && time.Since(o.sonBak) > 5*time.Second {
			o.gizle()
		}
	}
	if o.cubuk {
		u.kirli = true
	}
}

var dugmeler = []image.Rectangle{c.R(32, 516, 64, 64), c.R(770, 516, 64, 64), c.R(852, 514, 68, 68), c.R(938, 516, 64, 64)}

func (o *oynatici) bas(i int) {
	switch i {
	case 0:
		o.kapat()
	case 1:
		o.atla(-1)
	case 2:
		o.durdu = !o.durdu
		o.m.Durdur(o.durdu)
	case 3:
		o.atla(1)
	}
}

func (o *oynatici) atla(d int) {
	if len(o.l) < 2 {
		return
	}
	o.sonraki = (o.i + d + len(o.l)) % len(o.l)
	o.kapat()
}

func (o *oynatici) olay(e c.Olay) {
	if o.kapandi {
		return
	}
	if e.Tekerlek != 0 {
		return
	}
	acikti := o.cubuk
	o.goster()
	if e.Tus == nil {
		for i, r := range dugmeler {
			if acikti && (image.Point{X: e.X, Y: e.Y}).In(r) {
				o.odak = i
				if e.Tikla {
					o.bas(i)
				}
				return
			}
		}
		if e.Tikla && e.Y < Y-c.CubukY {
			o.bas(2)
		}
		return
	}
	switch e.Tus.Sym {
	case c.TusBosluk:
		o.odak = 2
		o.bas(2)
	case c.TusEsc, c.TusSil:
		o.bas(0)
	case c.TusGir, 0xff8d:
		if acikti {
			o.bas(o.odak)
		}
	case c.TusSag, c.TusTab:
		if acikti {
			o.odak = (o.odak + 1) % 4
		}
	case c.TusSol:
		if acikti {
			o.odak = (o.odak + 3) % 4
		}
	}
}

func (o *oynatici) ciz() {
	if !o.cubuk {
		return
	}
	t := o.u.t
	t.Doldur(c.R(0, Y-c.CubukY, G, c.CubukY), c.Zemin)
	t.Kutu(c.R(32, 474, 960, 14), 7, c.Cizgi)
	if o.sure > 0 {
		t.Kutu(c.R(32, 474, max(14, int(960*min(1, o.konum/o.sure))), 14), 7, c.Vurgu)
	}
	t.Yaz(c.Kisalt(o.v().Ad, 620, 22, 700), 116, 548, 22, 700, c.Metin)
	ad := []string{"geri", "onceki", "durdur", "sonraki"}
	if o.durdu {
		ad[2] = "oynat"
	}
	for i, r := range dugmeler {
		z, m, y := c.Panel, c.Metin, r.Dx()/2
		if i == 2 {
			z, m = c.Vurgu, c.Zemin
		}
		if i == o.odak {
			t.Kutu(r.Inset(-7), y+7, c.Beyaz)
			t.Kutu(r.Inset(-3), y+3, c.Zemin)
		}
		t.Kutu(r, y, z)
		t.Simge(ad[i], r.Min.X+y, r.Min.Y+y, 28, m)
	}
	o.u.p.CubukBas(t)
}

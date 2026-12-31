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
	hizli   bool    // address came from the short route
	yeniden bool    // try again the normal way after closing
	ev      bool    // go to the main menu after closing
	hedef   float64 // position being dragged to, or -1
	hedefT  time.Time
}

func (o *oynatici) v() cekirdek.Video { return o.l[o.i] }

func (o *oynatici) basla(a yt.Adres) {
	v := o.v()
	o.sonraki, o.hedef = -1, -1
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
	if o.hedef < 0 && time.Since(o.hedefT) > 1200*time.Millisecond {
		o.konum = h.Konum
	}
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
	case o.ev:
		u.anaya()
	case h.Hata && !o.kapandi && o.hizli && !o.basladi:
		u.y.Unut(v.ID)
		u.y.Yavasla(v.ID)
		u.oynat(o.l, o.i)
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
		o.odak = oynatNo
		o.u.p.CubukGoster(true)
	}
	o.u.kirli = true
}

func (o *oynatici) gizle() {
	o.cubuk = false
	o.u.cubuk = nil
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

var dugmeler = []image.Rectangle{c.R(28, 518, 60, 60), c.R(98, 518, 60, 60),
	c.R(372, 520, 56, 56), c.R(438, 520, 56, 56), c.R(507, 512, 72, 72), c.R(592, 520, 56, 56), c.R(658, 520, 56, 56),
	c.R(754, 520, 56, 56), c.R(940, 520, 56, 56)}

const oynatNo = 4

var sarma = c.R(32, 470, 960, 18)

func (o *oynatici) bas(i int) {
	switch i {
	case 0:
		o.kapat()
	case 1:
		o.ev = true
		o.kapat()
	case 2:
		o.atla(-1)
	case 3:
		o.sar(o.konum - 10)
	case oynatNo:
		o.durdu = !o.durdu
		o.m.Durdur(o.durdu)
	case 5:
		o.sar(o.konum + 10)
	case 6:
		o.atla(1)
	case 7:
		o.u.sesDegis(-10)
	case 8:
		o.u.sesDegis(10)
	}
}

func (o *oynatici) sar(k float64) {
	if o.sure <= 0 {
		return
	}
	o.konum = max(0, min(k, o.sure-2))
	o.hedef, o.hedefT = -1, time.Now()
	o.m.Sar(o.konum)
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
		o.u.sesDegis(-5 * e.Tekerlek)
		return
	}
	if e.Tus != nil && (e.Tus.Sym == c.TusYukari || e.Tus.Sym == c.TusAsagi) {
		if e.Tus.Sym == c.TusYukari {
			o.u.sesDegis(10)
		} else {
			o.u.sesDegis(-10)
		}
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
			o.bas(oynatNo)
		}
		return
	}
	switch e.Tus.Sym {
	case c.TusBosluk:
		o.odak = oynatNo
		o.bas(oynatNo)
	case c.TusEsc, c.TusSil:
		o.bas(0)
	case c.TusGir, 0xff8d:
		if acikti {
			o.bas(o.odak)
		}
	case c.TusSag, c.TusTab:
		if acikti {
			o.odak = (o.odak + 1) % len(dugmeler)
		}
	case c.TusSol:
		if acikti {
			o.odak = (o.odak + len(dugmeler) - 1) % len(dugmeler)
		}
	}
}

func (o *oynatici) ciz() {
	if !o.cubuk {
		return
	}
	t := o.u.t
	t.Doldur(c.R(0, Y-c.CubukY, G, c.CubukY), c.Zemin)
	t.Kutu(sarma, 9, c.Cizgi)
	if o.sure > 0 {
		k := o.konum
		if o.hedef >= 0 {
			k = o.hedef
		}
		x := int(float64(sarma.Dx()) * max(0, min(1, k/o.sure)))
		t.Kutu(c.R(sarma.Min.X, sarma.Min.Y, max(18, x), 18), 9, c.Vurgu)
		t.Kutu(c.R(sarma.Min.X+max(0, min(sarma.Dx()-28, x-14)), sarma.Min.Y-5, 28, 28), 14, c.Beyaz)
	}
	o.u.cubuk = []Cubuk{{R: image.Rect(0, Y-c.CubukY, G, 506), Cek: func(x, _ int) {
		o.goster()
		if o.sure > 0 {
			o.hedef = o.sure * float64(max(0, min(sarma.Dx(), x-sarma.Min.X))) / float64(sarma.Dx())
		}
	}, Son: func() {
		if o.hedef >= 0 && !o.kapandi {
			o.sar(o.hedef)
		}
	}}}
	t.Yaz(c.Kisalt(o.v().Ad, 184, 18, 700), 172, 548, 18, 700, c.Metin)
	ad := []string{"geri", "ev", "onceki", "gerisar", "durdur", "ilerisar", "sonraki", "sesaz", "sescok"}
	if o.durdu {
		ad[oynatNo] = "oynat"
	}
	o.u.sesCubugu(t, c.R(830, 540, 90, 16))
	for i, r := range dugmeler {
		z, m, y := c.Panel, c.Metin, r.Dx()/2
		if i == oynatNo {
			z, m = c.Vurgu, c.Zemin
		}
		if i == o.odak {
			t.Kutu(r.Inset(-6), y+6, c.Beyaz)
			t.Kutu(r.Inset(-3), y+3, c.Zemin)
		}
		t.Kutu(r, y, z)
		t.Simge(ad[i], r.Min.X+y, r.Min.Y+y, 28, m)
	}
	o.u.p.CubukBas(t)
}

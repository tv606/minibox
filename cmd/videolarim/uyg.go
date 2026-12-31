package main

import (
	"image"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/videolarim/videolarim/internal/cekirdek"
	c "github.com/videolarim/videolarim/internal/cizim"
	"github.com/videolarim/videolarim/internal/ses"
	"github.com/videolarim/videolarim/internal/yt"
)

const (
	G = 1024
	Y = 600
)

// Oge is one thing that can be focused and pressed.
type Oge struct {
	K   string
	R   image.Rectangle
	Ses string
	Yap func()
	Ciz func(t *c.Tuval, odak bool)
}

type Ekran struct {
	Ad    string
	Kur   func(t *c.Tuval) []Oge // draws the background and returns the items
	Geri  func()                 // nil: go to the previous screen
	Harf  func(k *c.Tus) bool    // text input; true when used
	Odak  string
	Soyle string // spoken once when the screen opens
	Acik  bool   // adult screens are silent
}

type Uyg struct {
	d       *cekirdek.Depo
	y       *yt.Yt
	s       *ses.Ses
	p       *c.Pencere
	t       *c.Tuval
	yigin   []*Ekran
	ogeler  []Oge
	is      chan func()
	oy      *oynatici
	sonTus  time.Time
	net     bool
	canli   bool // running from the USB stick
	cik     int
	bitti   bool
	kirli   bool
	mesgul  bool
	zorla   bool
	netBak  time.Time
	hatalar []string
	kuyruk  []cekirdek.Video
	inen    string
	pinYan  int
	pinKil  time.Time
}

func veriDizini() string {
	if s := os.Getenv("VIDEOLARIM_VERI"); s != "" {
		return s
	}
	return "/var/lib/videolarim"
}

func menu() int {
	d, err := cekirdek.Ac(veriDizini())
	if err != nil {
		log.Print(err)
		return 1
	}
	if s := os.Getenv("VIDEOLARIM_YTDL"); s != "" {
		yt.OrtakDizin = s
	}
	if s := os.Getenv("VIDEOLARIM_NODE"); s != "" {
		yt.Node = s
	}
	p, err := c.PencereAc(G, Y)
	if err != nil {
		log.Print(err)
		return 1
	}
	u := &Uyg{d: d, y: yt.Yeni(d), s: ses.Yeni(d), p: p, t: c.Yeni(G, Y), is: make(chan func(), 64), sonTus: time.Now(), net: true}
	b, _ := os.ReadFile("/proc/cmdline")
	u.canli = strings.Contains(string(b), "boot=live") || os.Getenv("VIDEOLARIM_CANLI") != ""
	if d.Ayar.Depo == "" {
		if b, err := os.ReadFile("/etc/videolarim/depo.txt"); err == nil && cekirdek.DepoGecerli(strings.TrimSpace(string(b))) {
			d.Ayar.Depo = strings.TrimSpace(string(b))
		}
	}
	d.GunKontrol(time.Now())
	u.yigin = []*Ekran{u.anaMenu()}
	switch {
	case d.Ayar.Pin == "" && u.canli:
		u.ac(u.deneme())
	case d.Ayar.Pin == "":
		u.ac(u.pinYeni(true))
	}
	u.dongu()
	u.s.Dur()
	d.DurumYaz()
	return u.cik
}

// yap runs f on the UI goroutine.
func (u *Uyg) yap(f func()) { u.is <- f }

func (u *Uyg) dongu() {
	tik := time.NewTicker(time.Second)
	u.kirli = true
	for !u.bitti {
		if u.kirli && len(u.is) == 0 && len(u.p.Olaylar) == 0 {
			u.ciz()
		}
		select {
		case o := <-u.p.Olaylar:
			u.olay(o)
		case f := <-u.is:
			f()
			u.kirli = true
		case <-tik.C:
			u.saniye()
		}
	}
}

func (u *Uyg) ust() *Ekran { return u.yigin[len(u.yigin)-1] }

func (u *Uyg) ac(e *Ekran) {
	u.yigin = append(u.yigin, e)
	u.girdi(e)
}

// degis replaces the top screen.
func (u *Uyg) degis(e *Ekran) {
	u.yigin[len(u.yigin)-1] = e
	u.girdi(e)
}

func (u *Uyg) girdi(e *Ekran) {
	u.kirli = true
	u.s.Dur()
	if e.Soyle != "" {
		u.s.Soyle(e.Soyle, 150*time.Millisecond)
	}
}

func (u *Uyg) geri() {
	if g := u.ust().Geri; g != nil {
		g()
		return
	}
	u.kapatUst()
}

func (u *Uyg) kapatUst() {
	if len(u.yigin) > 1 {
		u.yigin = u.yigin[:len(u.yigin)-1]
		u.s.Dur()
	}
	u.kirli = true
}

func (u *Uyg) anaya() {
	u.yigin = u.yigin[:1]
	u.s.Dur()
	u.kirli = true
}

func (u *Uyg) ciz() {
	u.kirli = false
	if u.oy != nil && u.oy.basladi {
		u.oy.ciz()
		return
	}
	e := u.ust()
	u.ogeler = e.Kur(u.t)
	i := u.odakNo()
	if i >= 0 {
		e.Odak = u.ogeler[i].K
	}
	for j, o := range u.ogeler {
		if j != i {
			o.Ciz(u.t, false)
		}
	}
	if i >= 0 {
		u.ogeler[i].Ciz(u.t, true)
	}
	u.p.Bas(u.t)
}

func (u *Uyg) odakNo() int {
	for i, o := range u.ogeler {
		if o.K == u.ust().Odak {
			return i
		}
	}
	if len(u.ogeler) == 0 {
		return -1
	}
	return 0
}

func (u *Uyg) odakla(i int) {
	if i < 0 || i >= len(u.ogeler) || u.ogeler[i].K == u.ust().Odak {
		return
	}
	u.ust().Odak = u.ogeler[i].K
	u.kirli = true
	if !u.ust().Acik {
		u.s.Soyle(u.ogeler[i].Ses, 300*time.Millisecond)
	}
	u.onHazirla(u.ogeler[i].K)
}

func (u *Uyg) olay(o c.Olay) {
	switch {
	case o.Kapandi:
		u.bitti, u.cik = true, 1
		return
	case o.Yenile:
		u.kirli = true
		return
	}
	u.sonTus = time.Now()
	if o.Tus != nil {
		switch o.Tus.Sym {
		case c.SesAc:
			ses.Seviye("5%+")
			return
		case c.SesKis:
			ses.Seviye("5%-")
			return
		case c.SesKapat:
			ses.Seviye("toggle")
			return
		}
	}
	if u.oy != nil && u.oy.basladi {
		u.oy.olay(o)
		return
	}
	i := u.odakNo()
	switch {
	case o.Kipirda, o.Tikla:
		for j, g := range u.ogeler {
			if (image.Point{X: o.X, Y: o.Y}).In(g.R) {
				u.odakla(j)
				if o.Tikla {
					u.bas(j)
				}
				break
			}
		}
	case o.Tekerlek != 0:
		u.odakla(yon(u.ogeler, i, 0, o.Tekerlek))
	case o.Tus != nil:
		k := o.Tus
		if k.Ctrl && k.Alt && (k.Sym == 'y' || k.Sym == 'Y') {
			if !u.ust().Acik && u.oy == nil {
				u.ac(u.pinSor())
			}
			return
		}
		if h := u.ust().Harf; h != nil && h(k) {
			u.kirli = true
			return
		}
		switch k.Sym {
		case c.TusSol:
			u.odakla(yon(u.ogeler, i, -1, 0))
		case c.TusSag, c.TusTab:
			u.odakla(yon(u.ogeler, i, 1, 0))
		case c.TusYukari:
			u.odakla(yon(u.ogeler, i, 0, -1))
		case c.TusAsagi:
			u.odakla(yon(u.ogeler, i, 0, 1))
		case c.TusGir, 0xff8d, c.TusBosluk:
			u.bas(i)
		case c.TusEsc, c.TusSil:
			if len(u.yigin) > 1 || u.ust().Geri != nil {
				u.geri()
			}
		}
	}
}

func (u *Uyg) bas(i int) {
	if i >= 0 && i < len(u.ogeler) && u.ogeler[i].Yap != nil {
		u.s.Dur()
		u.ogeler[i].Yap()
		u.kirli = true
	}
}

// yon picks the next item. The netbook's left-arrow cap is missing, so moving
// right past the end of a row continues on the next one and finally wraps.
func yon(l []Oge, i, dx, dy int) int {
	if i < 0 || len(l) < 2 {
		return 0
	}
	m := func(r image.Rectangle) image.Point { return r.Min.Add(r.Max).Div(2) }
	a, best, puan := l[i].R, -1, 1<<30
	for j, o := range l {
		if j == i {
			continue
		}
		f := m(o.R).Sub(m(a))
		var p int
		if dx != 0 {
			if f.X*dx <= 0 || o.R.Max.Y <= a.Min.Y || o.R.Min.Y >= a.Max.Y {
				continue
			}
			p = abs(f.X)*4 + abs(f.Y)
		} else {
			if f.Y*dy <= 0 || (dy > 0 && o.R.Min.Y < a.Max.Y-8) || (dy < 0 && o.R.Max.Y > a.Min.Y+8) {
				continue
			}
			p = abs(f.Y)*4 + abs(f.X)
		}
		if p < puan {
			best, puan = j, p
		}
	}
	if best < 0 && dx != 0 {
		return (i + dx + len(l)) % len(l)
	}
	if best < 0 {
		return i
	}
	return best
}

func abs(a int) int { return max(a, -a) }

func (u *Uyg) hata(s string) {
	log.Print(s)
	u.hatalar = append(u.hatalar, time.Now().Format("02.01 15:04")+"  "+s)
	if len(u.hatalar) > 20 {
		u.hatalar = u.hatalar[1:]
	}
}

func kok(arg ...string) *exec.Cmd {
	y := os.Getenv("VIDEOLARIM_KOK")
	if y != "" {
		return exec.Command(y, arg...)
	}
	return exec.Command("sudo", append([]string{"-n", "/usr/local/sbin/videolarim-root"}, arg...)...)
}

func kokCalis(arg ...string) (string, error) {
	b, err := kok(arg...).CombinedOutput()
	s := strings.TrimSpace(string(b))
	if err != nil {
		log.Printf("kök işi %v: %v %s", arg, err, s)
	}
	return s, err
}

func yapiNo() int { n, _ := strconv.Atoi(Yapi); return n }

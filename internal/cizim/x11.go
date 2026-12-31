package cizim

import (
	"fmt"
	"image"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

type Tus struct {
	Sym  uint32
	Harf rune
	Ctrl bool
	Alt  bool
}

const (
	TusSol    = 0xff51
	TusYukari = 0xff52
	TusSag    = 0xff53
	TusAsagi  = 0xff54
	TusGir    = 0xff0d
	TusEsc    = 0xff1b
	TusSil    = 0xff08
	TusTab    = 0xff09
	TusBosluk = 0x20
	SesKis    = 0x1008ff11
	SesKapat  = 0x1008ff12
	SesAc     = 0x1008ff13
)

type Olay struct {
	Tus      *Tus
	X, Y     int
	Tikla    bool
	Surukle  bool // moved with the button held
	Birak    bool
	Kipirda  bool
	Yenile   bool
	Tekerlek int
	Kapandi  bool
}

// Pencere is the full-screen window plus the child windows used while playing.
type Pencere struct {
	c        *xgb.Conn
	ekran    *xproto.ScreenInfo
	Win      xproto.Window
	Video    xproto.Window
	Cubuk    xproto.Window
	gc       xproto.Gcontext
	W, H     int
	Ox, Oy   int
	harita   *xproto.GetKeyboardMappingReply
	ilkKod   byte
	Olaylar  chan Olay
	imlec    xproto.Cursor
	bosImlec xproto.Cursor
}

func PencereAc(w, h int) (*Pencere, error) {
	c, err := xgb.NewConn()
	if err != nil {
		return nil, err
	}
	s := xproto.Setup(c)
	e := s.DefaultScreen(c)
	if e.RootDepth != 24 {
		return nil, fmt.Errorf("ekran derinliği %d, 24 gerekli", e.RootDepth)
	}
	p := &Pencere{c: c, ekran: e, W: w, H: h, Olaylar: make(chan Olay, 64)}
	p.Ox = (int(e.WidthInPixels) - w) / 2
	p.Oy = (int(e.HeightInPixels) - h) / 2
	if p.Ox < 0 {
		p.Ox = 0
	}
	if p.Oy < 0 {
		p.Oy = 0
	}
	kodla := func(ust xproto.Window, x, y, w, h int, maske uint32) (xproto.Window, error) {
		id, err := xproto.NewWindowId(c)
		if err != nil {
			return 0, err
		}
		return id, xproto.CreateWindowChecked(c, e.RootDepth, id, ust, int16(x), int16(y), uint16(w), uint16(h), 0,
			xproto.WindowClassInputOutput, e.RootVisual, xproto.CwBackPixel|xproto.CwEventMask, []uint32{0x211A33, maske}).Check()
	}
	// A parent filling the whole screen hides the root on larger monitors.
	kok, err := kodla(e.Root, 0, 0, int(e.WidthInPixels), int(e.HeightInPixels), 0)
	if err != nil {
		return nil, err
	}
	if p.Win, err = kodla(kok, p.Ox, p.Oy, w, h, xproto.EventMaskExposure|xproto.EventMaskKeyPress|xproto.EventMaskButtonPress|xproto.EventMaskButtonRelease|xproto.EventMaskPointerMotion|xproto.EventMaskStructureNotify); err != nil {
		return nil, err
	}
	if p.Video, err = kodla(p.Win, 0, 0, w, h, 0); err != nil {
		return nil, err
	}
	xproto.ChangeWindowAttributes(c, p.Video, xproto.CwBackPixel, []uint32{0})
	if p.Cubuk, err = kodla(p.Win, 0, h-CubukY, w, CubukY, xproto.EventMaskExposure); err != nil {
		return nil, err
	}
	gc, _ := xproto.NewGcontextId(c)
	p.gc = gc
	xproto.CreateGC(c, gc, xproto.Drawable(p.Win), 0, nil)
	p.imlecler()
	xproto.ChangeWindowAttributes(c, kok, xproto.CwCursor, []uint32{uint32(p.imlec)})
	xproto.MapWindow(c, kok)
	if err := xproto.MapWindowChecked(c, p.Win).Check(); err != nil {
		return nil, err
	}
	p.Odak()
	p.harita, p.ilkKod, err = tuslar(c, s)
	if err != nil {
		return nil, err
	}
	go p.dinle()
	return p, nil
}

// CubukY is the height of the control bar shown over a video.
const CubukY = 144

func tuslar(c *xgb.Conn, s *xproto.SetupInfo) (*xproto.GetKeyboardMappingReply, byte, error) {
	r, err := xproto.GetKeyboardMapping(c, s.MinKeycode, byte(s.MaxKeycode-s.MinKeycode+1)).Reply()
	return r, byte(s.MinKeycode), err
}

func (p *Pencere) imlecler() {
	f, _ := xproto.NewFontId(p.c)
	xproto.OpenFont(p.c, f, 6, "cursor")
	p.imlec, _ = xproto.NewCursorId(p.c)
	xproto.CreateGlyphCursor(p.c, p.imlec, f, f, 68, 69, 0xffff, 0xffff, 0xffff, 0, 0, 0)
	px, _ := xproto.NewPixmapId(p.c)
	xproto.CreatePixmap(p.c, 1, px, xproto.Drawable(p.Win), 1, 1)
	g, _ := xproto.NewGcontextId(p.c)
	xproto.CreateGC(p.c, g, xproto.Drawable(px), xproto.GcForeground, []uint32{0})
	xproto.PolyFillRectangle(p.c, xproto.Drawable(px), g, []xproto.Rectangle{{Width: 1, Height: 1}})
	p.bosImlec, _ = xproto.NewCursorId(p.c)
	xproto.CreateCursor(p.c, p.bosImlec, px, px, 0, 0, 0, 0, 0, 0, 0, 0)
}

func (p *Pencere) Imlec(goster bool) {
	k := p.bosImlec
	if goster {
		k = p.imlec
	}
	xproto.ChangeWindowAttributes(p.c, p.Win, xproto.CwCursor, []uint32{uint32(k)})
}

func (p *Pencere) Odak() {
	xproto.SetInputFocus(p.c, xproto.InputFocusPointerRoot, p.Win, xproto.TimeCurrentTime)
}

// Birak lets another client (the terminal) take the keyboard and the screen.
func (p *Pencere) Birak() {
	xproto.SetInputFocus(p.c, xproto.InputFocusPointerRoot, xproto.InputFocusPointerRoot, xproto.TimeCurrentTime)
}

// Uyanik keeps the screen from blanking.
func (p *Pencere) Uyanik() { xproto.ForceScreenSaver(p.c, xproto.ScreenSaverReset) }

func (p *Pencere) VideoGoster() {
	xproto.MapWindow(p.c, p.Video)
	xproto.GrabPointer(p.c, false, p.Win, xproto.EventMaskButtonPress|xproto.EventMaskButtonRelease|xproto.EventMaskPointerMotion,
		xproto.GrabModeAsync, xproto.GrabModeAsync, 0, p.bosImlec, xproto.TimeCurrentTime)
	p.Odak()
}

func (p *Pencere) VideoGizle() {
	xproto.UngrabPointer(p.c, xproto.TimeCurrentTime)
	xproto.UnmapWindow(p.c, p.Cubuk)
	xproto.UnmapWindow(p.c, p.Video)
	p.Imlec(true)
	p.Odak()
}

func (p *Pencere) CubukGoster(ac bool) {
	k := p.bosImlec
	if ac {
		xproto.MapWindow(p.c, p.Cubuk)
		xproto.ConfigureWindow(p.c, p.Cubuk, xproto.ConfigWindowStackMode, []uint32{xproto.StackModeAbove})
		k = p.imlec
	} else {
		xproto.UnmapWindow(p.c, p.Cubuk)
	}
	xproto.ChangeActivePointerGrab(p.c, k, xproto.TimeCurrentTime, xproto.EventMaskButtonPress|xproto.EventMaskButtonRelease|xproto.EventMaskPointerMotion)
}

func (p *Pencere) Bas(t *Tuval)      { p.gonder(xproto.Drawable(p.Win), t, 0, t.Bounds().Dy()) }
func (p *Pencere) CubukBas(t *Tuval) { p.gonder(xproto.Drawable(p.Cubuk), t, p.H-CubukY, p.H) }

func (p *Pencere) gonder(d xproto.Drawable, t *Tuval, y0, y1 int) {
	w := t.Bounds().Dx()
	const satir = 60
	for y := y0; y < y1; y += satir {
		n := min(satir, y1-y)
		b := make([]byte, w*n*4)
		s := t.Pix[y*t.Stride : y*t.Stride+w*n*4]
		for i := 0; i < len(b); i += 4 {
			b[i], b[i+1], b[i+2] = s[i+2], s[i+1], s[i]
		}
		xproto.PutImage(p.c, xproto.ImageFormatZPixmap, d, p.gc, uint16(w), uint16(n), 0, int16(y-y0), 0, 24, b)
	}
}

func (p *Pencere) dinle() {
	for {
		ev, err := p.c.WaitForEvent()
		if ev == nil && err == nil {
			p.Olaylar <- Olay{Kapandi: true}
			return
		}
		switch e := ev.(type) {
		case xproto.KeyPressEvent:
			if t := p.coz(e); t != nil {
				p.Olaylar <- Olay{Tus: t}
			}
		case xproto.ButtonPressEvent:
			switch e.Detail {
			case 1:
				p.Olaylar <- Olay{Tikla: true, X: int(e.EventX), Y: int(e.EventY)}
			case 4, 5:
				p.Olaylar <- Olay{Tekerlek: int(e.Detail)*2 - 9}
			}
		case xproto.ButtonReleaseEvent:
			if e.Detail == 1 {
				p.Olaylar <- Olay{Birak: true, X: int(e.EventX), Y: int(e.EventY)}
			}
		case xproto.MotionNotifyEvent:
			t := e.State&xproto.ButtonMask1 != 0
			o := Olay{Kipirda: !t, Surukle: t, X: int(e.EventX), Y: int(e.EventY)}
			select {
			case p.Olaylar <- o:
			default: // drop motion when busy
			}
		case xproto.ExposeEvent:
			if e.Count == 0 {
				p.Olaylar <- Olay{Yenile: true}
			}
		case xproto.MappingNotifyEvent:
			if r, k, err := tuslar(p.c, xproto.Setup(p.c)); err == nil {
				p.harita, p.ilkKod = r, k
			}
		}
	}
}

func (p *Pencere) coz(e xproto.KeyPressEvent) *Tus {
	n := int(p.harita.KeysymsPerKeycode)
	i := (int(e.Detail) - int(p.ilkKod)) * n
	if i < 0 || i+n > len(p.harita.Keysyms) {
		return nil
	}
	s := p.harita.Keysyms[i : i+n]
	shift := e.State&xproto.ModMaskShift != 0
	altgr := e.State&xproto.ModMask5 != 0
	k := 0
	if altgr && n >= 5 {
		k = 4
	}
	if shift && k+1 < n && s[k+1] != 0 {
		k++
	}
	sym := uint32(s[k])
	h := harf(sym)
	if e.State&xproto.ModMaskLock != 0 && !altgr && n > 1 && s[1] != 0 {
		alt := harf(uint32(s[1-k]))
		if buyukKucuk(h, alt) {
			h = alt
		}
	}
	return &Tus{Sym: sym, Harf: h, Ctrl: e.State&xproto.ModMaskControl != 0, Alt: e.State&xproto.ModMask1 != 0}
}

func harf(s uint32) rune {
	switch {
	case s >= 0x20 && s <= 0x7e, s >= 0xa0 && s <= 0xff:
		return rune(s)
	case s >= 0x01000100 && s <= 0x0110ffff:
		return rune(s - 0x01000000)
	case s >= 0xffb0 && s <= 0xffb9:
		return rune('0' + s - 0xffb0)
	}
	return map[uint32]rune{0x2bb: 'ğ', 0x2ab: 'Ğ', 0x2b9: 'ı', 0x2a9: 'İ', 0x1ba: 'ş', 0x1aa: 'Ş', 0x20ac: '€',
		0xffaa: '*', 0xffab: '+', 0xffad: '-', 0xffae: '.', 0xffaf: '/'}[s]
}

func buyukKucuk(a, b rune) bool {
	if a == 0 || b == 0 || a == b {
		return false
	}
	return harfMi(a) && harfMi(b)
}

func harfMi(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= 0xc0
}

var _ = image.Rect

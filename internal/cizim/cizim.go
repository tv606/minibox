// Package cizim is a small software renderer. The GMA 3150 has no useful
// OpenGL, so everything is drawn into an RGBA image and pushed to X11.
package cizim

import (
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"strings"
	"sync"

	"github.com/videolarim/videolarim/varlik"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
	_ "golang.org/x/image/webp"
)

var (
	Zemin   = hex(0x211A33)
	Panel   = hex(0x30274A)
	Cizgi   = hex(0x4A3E6B)
	Metin   = hex(0xF6F3FA)
	Soluk   = hex(0xC4BAD8)
	Vurgu   = hex(0xFF9DB0)
	Beyaz   = hex(0xFFFFFF)
	AcikZ   = hex(0xF1EEF6)
	AcikD   = hex(0xDDD6EA)
	AcikC   = hex(0xE6E0F0)
	AcikS   = hex(0x5A4F73)
	Yesil   = hex(0x23804A)
	Kirmizi = hex(0xB3261E)
	Gri     = hex(0x7A8FA1)
)

func hex(v uint32) color.RGBA {
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
}

type Tuval struct{ *image.RGBA }

func Yeni(w, h int) *Tuval { return &Tuval{image.NewRGBA(image.Rect(0, 0, w, h))} }

func R(x, y, w, h int) image.Rectangle { return image.Rect(x, y, x+w, y+h) }

func (t *Tuval) Doldur(r image.Rectangle, c color.Color) {
	draw.Draw(t, r, image.NewUniform(c), image.Point{}, draw.Src)
}

type maskeAnahtar struct{ w, h, r int }

var (
	kilit    sync.Mutex
	maskeler = map[maskeAnahtar]*image.Alpha{}
	yazilar  = map[[2]int]font.Face{}
	fontlar  = map[int]*opentype.Font{}
	simgeler = map[string]*image.Alpha{}
	resimler = map[string]*image.RGBA{}
	sira     []string
)

func maske(w, h, r int) *image.Alpha {
	k := maskeAnahtar{w, h, r}
	if m := maskeler[k]; m != nil {
		return m
	}
	if len(maskeler) > 300 {
		maskeler = map[maskeAnahtar]*image.Alpha{}
	}
	if 2*r > w {
		r = w / 2
	}
	if 2*r > h {
		r = h / 2
	}
	z := vector.NewRasterizer(w, h)
	W, H, q := float32(w), float32(h), float32(r)
	c := q * 0.44772 // 1 - kappa
	z.MoveTo(q, 0)
	z.LineTo(W-q, 0)
	z.CubeTo(W-c, 0, W, c, W, q)
	z.LineTo(W, H-q)
	z.CubeTo(W, H-c, W-c, H, W-q, H)
	z.LineTo(q, H)
	z.CubeTo(c, H, 0, H-c, 0, H-q)
	z.LineTo(0, q)
	z.CubeTo(0, c, c, 0, q, 0)
	z.ClosePath()
	m := image.NewAlpha(image.Rect(0, 0, w, h))
	z.Draw(m, m.Bounds(), image.Opaque, image.Point{})
	maskeler[k] = m
	return m
}

// Kutu draws a filled rounded rectangle.
func (t *Tuval) Kutu(r image.Rectangle, yaricap int, c color.Color) {
	if r.Empty() {
		return
	}
	draw.DrawMask(t, r, image.NewUniform(c), image.Point{}, maske(r.Dx(), r.Dy(), yaricap), image.Point{}, draw.Over)
}

// Cerceve draws the white focus ring around r; call it before drawing r.
func (t *Tuval) Cerceve(r image.Rectangle, yaricap int, zemin color.Color) {
	t.Kutu(r.Inset(-9), yaricap+9, Beyaz)
	t.Kutu(r.Inset(-4), yaricap+4, zemin)
}

func (t *Tuval) Resim(img image.Image, r image.Rectangle, yaricap int) {
	if img == nil {
		return
	}
	draw.DrawMask(t, r, img, img.Bounds().Min, maske(r.Dx(), r.Dy(), yaricap), image.Point{}, draw.Over)
}

func (t *Tuval) Simge(ad string, cx, cy, boy int, c color.Color) {
	k := ad + string(rune(boy))
	m := simgeler[k]
	if m == nil {
		f, err := varlik.FS.Open("simge/" + ad + ".png")
		if err != nil {
			return
		}
		defer f.Close()
		src, _, err := image.Decode(f)
		if err != nil {
			return
		}
		tmp := image.NewRGBA(image.Rect(0, 0, boy, boy))
		xdraw.CatmullRom.Scale(tmp, tmp.Bounds(), src, src.Bounds(), draw.Src, nil)
		m = image.NewAlpha(tmp.Bounds())
		for i := range m.Pix {
			m.Pix[i] = tmp.Pix[i*4+3]
		}
		simgeler[k] = m
	}
	draw.DrawMask(t, R(cx-boy/2, cy-boy/2, boy, boy), image.NewUniform(c), image.Point{}, m, image.Point{}, draw.Over)
}

func yazi(boy, agirlik int) font.Face {
	k := [2]int{boy, agirlik}
	if f := yazilar[k]; f != nil {
		return f
	}
	if fontlar[agirlik] == nil {
		ad := map[int]string{500: "500", 700: "700", 800: "800"}[agirlik]
		b, err := varlik.FS.ReadFile("yazi/" + ad + ".ttf")
		if err != nil {
			panic(err)
		}
		f, err := opentype.Parse(b)
		if err != nil {
			panic(err)
		}
		fontlar[agirlik] = f
	}
	f, err := opentype.NewFace(fontlar[agirlik], &opentype.FaceOptions{Size: float64(boy), DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		panic(err)
	}
	yazilar[k] = f
	return f
}

func En(s string, boy, agirlik int) int { return font.MeasureString(yazi(boy, agirlik), s).Ceil() }

// Yaz draws s with its baseline box centred on cy, starting at x.
func (t *Tuval) Yaz(s string, x, cy, boy, agirlik int, c color.Color) {
	d := font.Drawer{Dst: t, Src: image.NewUniform(c), Face: yazi(boy, agirlik), Dot: fixed.P(x, cy+boy*35/100)}
	d.DrawString(s)
}

func (t *Tuval) YazOrta(s string, cx, cy, boy, agirlik int, c color.Color) {
	t.Yaz(s, cx-En(s, boy, agirlik)/2, cy, boy, agirlik, c)
}

// Kisalt cuts s with an ellipsis so that it fits in en pixels.
func Kisalt(s string, en, boy, agirlik int) string {
	if En(s, boy, agirlik) <= en {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && En(string(r)+"…", boy, agirlik) > en {
		r = r[:len(r)-1]
	}
	return strings.TrimSpace(string(r)) + "…"
}

// Sar wraps s to at most enFazla lines.
func Sar(s string, en, boy, agirlik, enFazla int) []string {
	var out []string
	satir := ""
	kelimeler := strings.Fields(s)
	for i, k := range kelimeler {
		dene := strings.TrimSpace(satir + " " + k)
		if satir != "" && En(dene, boy, agirlik) > en {
			if len(out) == enFazla-1 {
				return append(out, Kisalt(satir+" "+strings.Join(kelimeler[i:], " "), en, boy, agirlik))
			}
			out = append(out, satir)
			satir = k
		} else {
			satir = dene
		}
	}
	if satir != "" {
		out = append(out, Kisalt(satir, en, boy, agirlik))
	}
	return out
}

// Kapak returns an embedded cover ("uzay") or a file ("/…/x.jpg"), cropped to w x h.
func Kapak(yol string, w, h int) image.Image {
	k := yol + "|" + string(rune(w)) + string(rune(h))
	kilit.Lock()
	defer kilit.Unlock()
	if r := resimler[k]; r != nil {
		return r
	}
	src := coz(yol)
	if src == nil {
		if yol == "bos" {
			return nil
		}
		src = coz("bos")
	}
	sb := src.Bounds()
	kr := sb
	if sb.Dx()*h > sb.Dy()*w {
		n := sb.Dy() * w / h
		kr.Min.X += (sb.Dx() - n) / 2
		kr.Max.X = kr.Min.X + n
	} else {
		n := sb.Dx() * h / w
		kr.Min.Y += (sb.Dy() - n) / 2
		kr.Max.Y = kr.Min.Y + n
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.ApproxBiLinear.Scale(out, out.Bounds(), src, kr, draw.Src, nil)
	resimler[k] = out
	sira = append(sira, k)
	if len(sira) > 60 {
		delete(resimler, sira[0])
		sira = sira[1:]
	}
	return out
}

func coz(yol string) image.Image {
	if strings.HasPrefix(yol, "/") {
		f, err := os.Open(yol)
		if err != nil {
			return nil
		}
		defer f.Close()
		if c, _, err := image.DecodeConfig(f); err != nil || c.Width*c.Height > 8_000_000 {
			return nil
		}
		f.Seek(0, 0)
		i, _, err := image.Decode(f)
		if err != nil {
			return nil
		}
		return i
	}
	f, err := varlik.FS.Open("kapak/" + yol + ".png")
	if err != nil {
		return nil
	}
	defer f.Close()
	i, _, _ := image.Decode(f)
	return i
}

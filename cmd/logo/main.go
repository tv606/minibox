package main

import (
	c "github.com/videolarim/videolarim/internal/cizim"
	"image/png"
	"os"
)

func main() {
	t := c.Yeni(362, 96)
	t.Kutu(c.R(2, 2, 92, 92), 24, c.Vurgu)
	t.Simge("oynat", 50, 48, 50, c.Zemin)
	t.Yaz("MiniBox", 118, 48, 60, 800, c.Metin)
	y(t, "logo")
	a := c.Yeni(260, 6)
	a.Kutu(c.R(0, 0, 260, 6), 3, c.Cizgi)
	y(a, "yol")
	b := c.Yeni(260, 6)
	b.Doldur(b.Rect, c.Vurgu)
	y(b, "dolu")
}
func y(t *c.Tuval, n string) {
	f, _ := os.Create(os.Args[1] + "/" + n + ".png")
	png.Encode(f, t)
	f.Close()
}

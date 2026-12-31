package imza

import (
	"bytes"
	"testing"
)

func TestImza(t *testing.T) {
	g, a, _ := AnahtarUret()
	_, baska, _ := AnahtarUret()
	p, err := Paketle(g, Bildirim{Tur: "menu", Surum: 3}, []byte("merhaba"))
	if err != nil {
		t.Fatal(err)
	}
	b, ic, err := Ac(a, p)
	if err != nil || b.Surum != 3 || string(ic) != "merhaba" {
		t.Fatal(b, ic, err)
	}
	if _, _, err := Ac(baska, p); err == nil {
		t.Fatal("yabancı anahtar kabul edildi")
	}
	for i := range p {
		q := bytes.Clone(p)
		q[i] ^= 1
		if b, ic, err := Ac(a, q); err == nil && (string(ic) != "merhaba" || b.Surum != 3) {
			t.Fatalf("bozuk bayt %d kabul edildi", i)
		}
		if _, _, err := Ac(a, p[:i]); err == nil {
			t.Fatal("eksik dosya kabul edildi")
		}
	}
}

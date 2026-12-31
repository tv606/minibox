package yt

import (
	"context"
	"os"
	"testing"

	"github.com/videolarim/videolarim/internal/cekirdek"
)

// Downloads the real yt-dlp from PyPI.
func TestGuncelle(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	o := t.TempDir()
	os.WriteFile(o+"/SURUM", []byte("2025.01.01\n"), 0o644)
	OrtakDizin, Node = o, "/usr/bin/true"
	d, _ := cekirdek.Ac(t.TempDir())
	os.MkdirAll(d.Yol("ytdl"), 0o755)
	y := Yeni(d)
	s, err := y.Guncelle(context.Background(), "")
	if err != nil || s == "" || y.Surum() != s {
		t.Fatal(s, err, y.Surum())
	}
	if s, err = y.Guncelle(context.Background(), ""); s != "" || err != nil {
		t.Fatal("ikinci kez kuruldu", s, err)
	}
	t.Log(y.Surum())
}

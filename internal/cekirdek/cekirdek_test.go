package cekirdek

import (
	"os"
	"testing"
	"time"
)

func TestKaynak(t *testing.T) {
	for g, b := range map[string]string{
		"https://www.youtubekids.com/channel/UCabc?hl=tr":      "https://www.youtubekids.com/channel/UCabc/videos",
		"youtubekids.com/watch?v=jNQXAc9IVRw&list=PLx&hl=tr":   "https://www.youtubekids.com/watch?v=jNQXAc9IVRw",
		"https://youtubekids.com.evil.com/watch?v=jNQXAc9IVRw": "",
		"@TRTCocuk":             "https://www.youtube.com/@TRTCocuk/videos",
		"youtube.com/@a/shorts": "https://www.youtube.com/@a/videos",
		"https://m.youtube.com/channel/UCabc/featured":    "https://www.youtube.com/channel/UCabc/videos",
		"https://youtu.be/jNQXAc9IVRw?si=1":               "https://www.youtube.com/watch?v=jNQXAc9IVRw",
		"https://www.youtube.com/watch?v=jNQXAc9IVRw&t=1": "https://www.youtube.com/watch?v=jNQXAc9IVRw",
		"https://www.youtube.com/playlist?list=PL_1-a":    "https://www.youtube.com/playlist?list=PL_1-a",
		"https://evil.com/@a":                             "", "file:///etc/passwd": "", "--exec=x": "", "": "", "@": "", "https://youtube.com.evil.com/@a": "",
	} {
		if s, _ := KaynakDuzelt(g); s != b {
			t.Errorf("%q: %q, beklenen %q", g, s, b)
		}
	}
}

func TestGunVePinVeYedek(t *testing.T) {
	d, err := Ac(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	g := func(s string) time.Time { x, _ := time.Parse("2006-01-02", s); return x }
	d.GunKontrol(g("2027-01-05"))
	d.Durum.Saniye = 3600
	d.GunKontrol(g("2010-01-01")) // dead CMOS battery
	if d.KalanSn() != 0 {
		t.Fatal("saat geri gidince süre sıfırlandı")
	}
	d.GunKontrol(g("2027-01-06"))
	if d.KalanSn() != 3600 {
		t.Fatal("yeni gün başlamadı")
	}
	h := PinOzet("1234")
	if !PinDogru(h, "1234") || PinDogru(h, "1235") || PinDogru("", "") {
		t.Fatal("PIN")
	}
	d.Ayar.GunlukDk = 40
	d.AyarYaz()
	d.AyarYaz()
	os.WriteFile(d.Yol("ayar.json"), []byte("{yarim"), 0o600)
	if e, _ := Ac(d.Dizin); e.Ayar.GunlukDk != 40 {
		t.Fatal("yedek okunmadı")
	}
}

func TestNormalKapali(t *testing.T) {
	d, _ := Ac(t.TempDir())
	if d.Ayar.NormalYT {
		t.Fatal("normal YouTube açık geliyor")
	}
	k, n := Kaynak{URL: "https://www.youtubekids.com/channel/a/videos"}, Kaynak{URL: "https://www.youtube.com/@b/videos"}
	d.ListeYaz("uzay", []Video{{ID: "1", Kaynak: k.URL}, {ID: "2", Kaynak: n.URL}, {ID: "3"}})
	b := Bolum{Kaynaklar: []Kaynak{k, n}}
	if l := d.Liste("uzay"); len(l) != 1 || l[0].ID != "1" || len(d.IzinliKaynaklar(b).Kaynaklar) != 1 {
		t.Fatal("normal YouTube videosu göründü", l)
	}
	d.Ayar.NormalYT = true
	if len(d.Liste("uzay")) != 3 || len(d.IzinliKaynaklar(b).Kaynaklar) != 2 || len(b.Kaynaklar) != 2 {
		t.Fatal("açınca geri gelmedi")
	}
	if k.CekURL() != "https://www.youtube.com/channel/a/videos" {
		t.Fatal(k.CekURL())
	}
}

// Command yayinci runs on the owner's Windows computer. It creates the signing
// key and signs channel lists and menu updates into the "yayin" folder.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/videolarim/videolarim/internal/cekirdek"
	"github.com/videolarim/videolarim/internal/imza"
)

type surum struct {
	Menu    int `json:"menu"`
	Katalog int `json:"katalog"`
}

func main() {
	konsol()
	if e, err := os.Executable(); err == nil && len(os.Args) < 2 {
		os.Chdir(filepath.Dir(e))
	}
	if len(os.Args) > 1 {
		if err := yap(os.Args[1]); err != nil {
			fmt.Println("HATA:", err)
			os.Exit(1)
		}
		return
	}
	g := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("\nMiniBox yayıncı\n\n 1  İmza anahtarı oluştur (yalnızca ilk kez)\n 2  Kanal listesini imzala (katalog.json)\n 3  Menü güncellemesini imzala (videolarim-<numara>)\n 0  Çık\n\nSeçim: ")
		if !g.Scan() || g.Text() == "0" {
			return
		}
		if err := yap(strings.TrimSpace(g.Text())); err != nil {
			fmt.Println("\nHATA:", err)
		}
	}
}

func yap(s string) error {
	switch s {
	case "1":
		return anahtar()
	case "2":
		return katalog()
	case "3":
		return menu()
	}
	return errors.New("1, 2, 3 veya 0 yazın")
}

func anahtar() error {
	if _, err := os.Stat("imza.gizli"); err == nil {
		return errors.New("imza.gizli zaten var. Netbook eski anahtarı beklediği için yenisi oluşturulmadı")
	}
	g, a, err := imza.AnahtarUret()
	if err != nil {
		return err
	}
	if err := os.WriteFile("imza.gizli", []byte(g+"\n"), 0o600); err != nil {
		return err
	}
	if err := os.WriteFile("imza.pub", []byte(a+"\n"), 0o644); err != nil {
		return err
	}
	fmt.Println("\nOluşturuldu:\n  imza.gizli  Kimseyle paylaşmayın, GitHub'a yüklemeyin, yedeğini alın.\n  imza.pub    Netbook'a yüklenecek açık anahtar.")
	return nil
}

func gizli() (string, error) {
	b, err := os.ReadFile("imza.gizli")
	if err != nil {
		return "", errors.New("imza.gizli bulunamadı. Önce 1 ile anahtar oluşturun")
	}
	return string(b), nil
}

func surumOku() (s surum) {
	b, _ := os.ReadFile("yayin/surum.json")
	json.Unmarshal(b, &s)
	return
}

func yaz(s surum, ad string, b imza.Bildirim, ic []byte) error {
	g, err := gizli()
	if err != nil {
		return err
	}
	p, err := imza.Paketle(g, b, ic)
	if err != nil {
		return err
	}
	if err := os.MkdirAll("yayin", 0o755); err != nil {
		return err
	}
	if err := cekirdek.Yaz(filepath.Join("yayin", ad), p, 0o644); err != nil {
		return err
	}
	j, _ := json.Marshal(s)
	if err := cekirdek.Yaz("yayin/surum.json", append(j, '\n'), 0o644); err != nil {
		return err
	}
	fmt.Printf("\nHazır: yayin/%s, sürüm %d\n'yayin' klasöründeki dosyaları GitHub deposundaki 'yayin' klasörüne yükleyin.\n", ad, b.Surum)
	return nil
}

func katalog() error {
	b, err := os.ReadFile("katalog.json")
	if err != nil {
		return errors.New("katalog.json bulunamadı")
	}
	b = []byte(strings.TrimPrefix(string(b), "\ufeff")) // Notepad's BOM
	d, err := os.MkdirTemp("", "katalog")
	if err != nil {
		return err
	}
	defer os.RemoveAll(d)
	t := &cekirdek.Depo{Ayar: cekirdek.Varsayilan(), Dizin: d}
	if err := t.KatalogUygula(b, 1); err != nil {
		return fmt.Errorf("katalog.json: %w", err)
	}
	for _, x := range t.Ayar.Bolumler {
		normal := 0
		for _, k := range x.Kaynaklar {
			if !k.Kids() {
				normal++
			}
		}
		fmt.Printf("  %-12s %d kaynak", x.Ad, len(x.Kaynaklar))
		if normal > 0 {
			fmt.Printf(" (%d tanesi normal YouTube: netbook'ta bu ayar kapalıysa görünmez)", normal)
		}
		fmt.Println()
	}
	s := surumOku()
	s.Katalog++
	return yaz(s, "katalog.vup", imza.Bildirim{Tur: "katalog", Surum: s.Katalog, Ad: "Kanal listesi"}, b)
}

func menu() error {
	l, _ := filepath.Glob("videolarim-*")
	n, ad := 0, ""
	k := regexp.MustCompile(`^videolarim-(\d+)$`)
	for _, f := range l {
		if m := k.FindStringSubmatch(f); m != nil {
			if x, _ := strconv.Atoi(m[1]); x > n {
				n, ad = x, f
			}
		}
	}
	if n == 0 {
		return errors.New("videolarim-<numara> dosyası bulunamadı")
	}
	b, err := os.ReadFile(ad)
	if err != nil {
		return err
	}
	if len(b) < 4 || string(b[:4]) != "\x7fELF" {
		return errors.New(ad + " bir menü programı değil")
	}
	s := surumOku()
	s.Menu = n
	return yaz(s, "videolarim.vup", imza.Bildirim{Tur: "menu", Surum: n, Ad: "Menü " + strconv.Itoa(n)}, b)
}

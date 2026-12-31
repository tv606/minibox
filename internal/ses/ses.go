// Package ses speaks short Turkish phrases for a child who cannot read yet.
package ses

import (
	"crypto/sha256"
	"encoding/hex"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/videolarim/videolarim/internal/cekirdek"
)

const (
	piper = "/opt/videolarim/piper/piper"
	model = "/opt/videolarim/piper/tr.onnx"
)

type Ses struct {
	d     *cekirdek.Depo
	kilit sync.Mutex
	no    int
	calan *exec.Cmd
	uret  sync.Mutex
}

func Yeni(d *cekirdek.Depo) *Ses { return &Ses{d: d} }

// Dur silences the current phrase.
func (s *Ses) Dur() {
	s.kilit.Lock()
	s.no++
	if s.calan != nil && s.calan.Process != nil {
		s.calan.Process.Kill()
	}
	s.calan = nil
	s.kilit.Unlock()
}

// Soyle speaks m after a short delay, so that moving quickly over the menu
// stays quiet. A new phrase replaces the old one.
func (s *Ses) Soyle(m string, bekle time.Duration) {
	s.Dur()
	if !s.d.Ayar.Sesli || strings.TrimSpace(m) == "" {
		return
	}
	s.kilit.Lock()
	no := s.no
	s.kilit.Unlock()
	go func() {
		time.Sleep(bekle)
		if !s.gecerli(no) {
			return
		}
		f := s.dosya(m)
		if f == "" {
			return
		}
		s.kilit.Lock()
		defer s.kilit.Unlock()
		if s.no != no {
			return
		}
		c := exec.Command("aplay", "-q", f)
		if c.Start() == nil {
			s.calan = c
			go c.Wait()
		}
	}()
}

func (s *Ses) gecerli(no int) bool {
	s.kilit.Lock()
	defer s.kilit.Unlock()
	return s.no == no
}

// KayitAdi is the file name for a family member's own recording of a phrase.
func KayitAdi(m string) string {
	r := strings.NewReplacer("ç", "c", "ğ", "g", "ı", "i", "ö", "o", "ş", "s", "ü", "u", "Ç", "c", "Ğ", "g", "İ", "i", "I", "i", "Ö", "o", "Ş", "s", "Ü", "u")
	out := strings.Map(func(c rune) rune {
		if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' {
			return c
		}
		return '-'
	}, strings.ToLower(r.Replace(m)))
	for strings.Contains(out, "--") {
		out = strings.ReplaceAll(out, "--", "-")
	}
	return strings.Trim(out, "-") + ".wav"
}

func (s *Ses) dosya(m string) string {
	if k := s.d.Yol("sesler", KayitAdi(m)); var1(k) {
		return k
	}
	if k := filepath.Join("/opt/videolarim/sesler", KayitAdi(m)); var1(k) {
		return k
	}
	o := sha256.Sum256([]byte(m))
	f := s.d.Yol("sesonbellek", hex.EncodeToString(o[:8])+".wav")
	if var1(f) {
		return f
	}
	s.uret.Lock()
	defer s.uret.Unlock()
	if var1(f) {
		return f
	}
	g := f + ".yeni"
	c := exec.Command("espeak-ng", "-v", "tr", "-s", "150", "-w", g, "--stdin")
	if var1(piper) && var1(model) {
		c = exec.Command(piper, "--model", model, "--output_file", g)
	}
	c.Stdin = strings.NewReader(temizle(m) + "\n")
	if b, err := c.CombinedOutput(); err != nil {
		log.Printf("ses üretilemedi: %v %s", err, b)
		return ""
	}
	if os.Rename(g, f) != nil {
		return ""
	}
	s.budama()
	return f
}

func temizle(m string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if r > 0x2000 && r != '’' || r == '#' || r == '|' || r == '_' || r == '*' {
			return ' '
		}
		return r
	}, m))
}

func (s *Ses) budama() {
	l, _ := filepath.Glob(s.d.Yol("sesonbellek", "*.wav"))
	if len(l) > 800 {
		for _, f := range l {
			os.Remove(f)
		}
	}
}

func var1(f string) bool {
	i, err := os.Stat(f)
	return err == nil && i.Size() > 44
}

var duzey = make(chan int, 1)

func init() {
	go func() {
		for n := range duzey {
			exec.Command("amixer", "-q", "-M", "sset", "Master", strconv.Itoa(n)+"%", "unmute").Run()
		}
	}()
}

// Duzey sets the master volume (0-100). Only the latest value matters.
func Duzey(n int) {
	for {
		select {
		case duzey <- n:
			return
		default:
			select {
			case <-duzey:
			default:
			}
		}
	}
}

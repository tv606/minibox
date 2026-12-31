// Package oynat controls one mpv process over its JSON socket.
package oynat

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"
)

type Haber struct {
	Konum, Sure float64
	Basladi     bool
	Bitti       bool // process ended
	Hata        bool // ended without ever playing, or with an error
}

type Mpv struct {
	kmt   *exec.Cmd
	soket string
	c     net.Conn
	kilit sync.Mutex
}

// Baslat plays url (and an optional separate audio address) inside window wid.
func Baslat(wid uint32, soket string, url []string, ua string, konum float64, haber func(Haber)) (*Mpv, error) {
	if len(url) == 0 {
		return nil, errors.New("adres yok")
	}
	os.Remove(soket)
	a := []string{"--no-config", fmt.Sprintf("--wid=%d", wid), "--input-ipc-server=" + soket, "--osc=no", "--osd-level=0",
		"--input-default-bindings=no", "--input-vo-keyboard=no", "--input-cursor=no", "--cursor-autohide=no", "--input-terminal=no", "--msg-color=no", "--msg-level=all=warn,statusline=no", "--ytdl=no",
		"--vo=xv,x11", "--ao=alsa", "--audio-fallback-to-null=yes", "--hwdec=no", "--vd-lavc-fast=yes", "--vd-lavc-skiploopfilter=nonref", "--sws-scaler=fast-bilinear",
		"--framedrop=decoder+vo", "--cache=yes", "--demuxer-max-bytes=48MiB", "--demuxer-max-back-bytes=8MiB", "--network-timeout=25",
		"--stop-screensaver=no", fmt.Sprintf("--start=%.0f", konum)}
	if ua != "" {
		a = append(a, "--user-agent="+ua)
	}
	if len(url) > 1 {
		a = append(a, "--audio-file="+url[1])
	}
	m := &Mpv{soket: soket, kmt: exec.Command("mpv", append(a, "--", url[0])...)}
	m.kmt.Stdout, m.kmt.Stderr = gunluk{}, gunluk{}
	if err := m.kmt.Start(); err != nil {
		return nil, err
	}
	go m.izle(haber)
	return m, nil
}

func (m *Mpv) izle(haber func(Haber)) {
	bitti := make(chan error, 1)
	go func() { bitti <- m.kmt.Wait() }()
	var c net.Conn
	for i := 0; i < 150 && c == nil; i++ {
		select {
		case <-bitti:
			haber(Haber{Bitti: true, Hata: true})
			return
		case <-time.After(100 * time.Millisecond):
			c, _ = net.Dial("unix", m.soket)
		}
	}
	if c == nil {
		m.kmt.Process.Kill()
		<-bitti
		haber(Haber{Bitti: true, Hata: true})
		return
	}
	m.kilit.Lock()
	m.c = c
	m.kilit.Unlock()
	m.Komut("observe_property", 1, "time-pos")
	m.Komut("observe_property", 2, "duration")
	m.Komut("observe_property", 3, "current-ao")
	sesiz := 0
	h, hata := Haber{}, false
	var son time.Time
	s := bufio.NewScanner(c)
	s.Buffer(nil, 1<<20)
	for s.Scan() {
		var e struct {
			Event  string          `json:"event"`
			Name   string          `json:"name"`
			Reason string          `json:"reason"`
			Data   json.RawMessage `json:"data"`
		}
		if json.Unmarshal(s.Bytes(), &e) != nil {
			continue
		}
		switch e.Event {
		case "property-change":
			if e.Name == "current-ao" {
				var ao string
				json.Unmarshal(e.Data, &ao)
				if ao != "" {
					log.Printf("ses çıkışı: %s", ao)
				}
				// The sound card could not be opened: keep trying.
				if ao == "null" && sesiz < 20 {
					sesiz++
					time.AfterFunc(2*time.Second, func() { m.Komut("ao-reload") })
				}
				continue
			}
			var v float64
			if json.Unmarshal(e.Data, &v) != nil {
				continue
			}
			if e.Name == "duration" {
				h.Sure = v
				continue
			}
			h.Konum = v
			if time.Since(son) > 400*time.Millisecond {
				son = time.Now()
				haber(h)
			}
		case "playback-restart":
			h.Basladi = true
			haber(h)
		case "end-file":
			hata = e.Reason == "error"
		}
	}
	c.Close()
	if err := <-bitti; err != nil && !h.Basladi {
		log.Printf("mpv: %v", err)
	}
	haber(Haber{Bitti: true, Hata: hata || !h.Basladi, Konum: h.Konum, Sure: h.Sure})
}

func (m *Mpv) Komut(a ...any) {
	m.kilit.Lock()
	defer m.kilit.Unlock()
	if m.c == nil {
		return
	}
	b, _ := json.Marshal(map[string]any{"command": a})
	m.c.SetWriteDeadline(time.Now().Add(time.Second))
	m.c.Write(append(b, '\n'))
}

// gunluk passes mpv's warnings on without the long signed addresses.
type gunluk struct{}

var adres = regexp.MustCompile(`https?://[^\s'"]+`)

func (gunluk) Write(b []byte) (int, error) {
	for _, s := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if s = strings.TrimSpace(s); s != "" {
			log.Printf("mpv: %.300s", adres.ReplaceAllString(s, "<adres>"))
		}
	}
	return len(b), nil
}

// Sar jumps to a position in seconds.
func (m *Mpv) Sar(sn float64) { m.Komut("seek", sn, "absolute+keyframes") }

func (m *Mpv) Durdur(evet bool) { m.Komut("set_property", "pause", evet) }

// Kapat ends playback; the last Haber still arrives.
func (m *Mpv) Kapat() {
	m.Komut("quit")
	p := m.kmt.Process
	time.AfterFunc(3*time.Second, func() { p.Kill() })
}

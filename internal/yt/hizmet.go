package yt

import (
	"bufio"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"time"
)

//go:embed hizmet.py
var hizmetKodu string

// hizmet is the long-lived yt-dlp process. sira admits one request at a time.
type hizmet struct {
	sira  chan struct{}
	dizin string
	kmt   *exec.Cmd
	gir   io.WriteCloser
	cik   chan []byte
}

func (h *hizmet) kapat() {
	if h.kmt != nil {
		h.kmt.Cancel()
		h.gir.Close()
		k := h.kmt
		go k.Wait()
		h.kmt = nil
	}
}

func (y *Yt) hizmetAc(dizin string) error {
	h := &y.h
	if h.kmt != nil && h.dizin == dizin {
		return nil
	}
	h.kapat()
	c := y.python(context.Background(), dizin, "-u", "-c", hizmetKodu)
	g, err := c.StdinPipe()
	if err != nil {
		return err
	}
	o, err := c.StdoutPipe()
	if err != nil {
		return err
	}
	if err := c.Start(); err != nil {
		return err
	}
	cik := make(chan []byte, 4)
	go func() {
		s := bufio.NewScanner(o)
		s.Buffer(nil, 4<<20)
		for s.Scan() {
			cik <- append([]byte{}, s.Bytes()...)
		}
		close(cik)
	}()
	h.kmt, h.gir, h.cik, h.dizin = c, g, cik, dizin
	select {
	case _, ok := <-cik:
		if ok {
			return nil
		}
	case <-time.After(90 * time.Second):
	}
	h.kapat()
	return errors.New("YouTube bileşeni açılmadı")
}

type cevap struct {
	Hata  string `json:"hata"`
	Adres []struct{ URL, Bicim, UA string }
}

// sor sends one request. A cancelled or late request restarts the process.
func (y *Yt) sor(ctx context.Context, dizin string, sure time.Duration, url string, arg ...string) (cevap, error) {
	var c cevap
	h := &y.h
	select {
	case h.sira <- struct{}{}:
		defer func() { <-h.sira }()
	case <-ctx.Done():
		return c, ctx.Err()
	}
	if ctx.Err() != nil {
		return c, ctx.Err()
	}
	if err := y.hizmetAc(dizin); err != nil {
		return c, err
	}
	b, _ := json.Marshal(map[string]any{"args": append(y.genel(), arg...), "url": url})
	if _, err := h.gir.Write(append(b, '\n')); err != nil {
		h.kapat()
		return c, err
	}
	select {
	case s, ok := <-h.cik:
		if !ok {
			h.kapat()
			return c, errors.New("YouTube bileşeni kapandı")
		}
		if err := json.Unmarshal(s, &c); err != nil {
			h.kapat()
			return c, err
		}
		if c.Hata != "" {
			return c, errors.New(c.Hata)
		}
		return c, nil
	case <-ctx.Done():
		h.kapat()
		return c, ctx.Err()
	case <-time.After(sure):
		h.kapat()
		return c, errors.New("YouTube zamanında yanıt vermedi")
	}
}

// Isit loads yt-dlp ahead of the first video.
func (y *Yt) Isit() {
	select {
	case y.h.sira <- struct{}{}:
		y.hizmetAc(y.Dizin())
		<-y.h.sira
	default:
	}
}

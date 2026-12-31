// Package imza reads and writes signed update packages (.vup).
//
// Layout: "VUP1\n", base64 Ed25519 signature line, manifest JSON line, payload.
// The signature covers the manifest; the manifest carries the payload hash.
package imza

import (
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"strings"
)

const (
	baslik = "VUP1\n"
	alan   = "videolarim-guncelleme-v1\n"
	// EnBuyuk is the largest package accepted.
	EnBuyuk = 64 << 20
)

type Bildirim struct {
	Tur   string `json:"tur"` // "menu" or "katalog"
	Surum int    `json:"surum"`
	Ad    string `json:"ad"`
	Ozet  string `json:"sha256"`
}

func AnahtarUret() (gizli, acik string, err error) {
	p, s, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	return base64.StdEncoding.EncodeToString(s.Seed()), base64.StdEncoding.EncodeToString(p), nil
}

func AcikAnahtar(gizli string) (string, error) {
	k, err := gizliCoz(gizli)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(k.Public().(ed25519.PublicKey)), nil
}

func gizliCoz(s string) (ed25519.PrivateKey, error) {
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil || len(b) != ed25519.SeedSize {
		return nil, errors.New("gizli anahtar geçersiz")
	}
	return ed25519.NewKeyFromSeed(b), nil
}

func AcikCoz(s string) (ed25519.PublicKey, error) {
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil || len(b) != ed25519.PublicKeySize {
		return nil, errors.New("açık anahtar geçersiz")
	}
	return b, nil
}

func Paketle(gizli string, b Bildirim, icerik []byte) ([]byte, error) {
	k, err := gizliCoz(gizli)
	if err != nil {
		return nil, err
	}
	var z bytes.Buffer
	g, _ := gzip.NewWriterLevel(&z, gzip.BestCompression)
	g.Write(icerik)
	g.Close()
	o := sha256.Sum256(z.Bytes())
	b.Ozet = hex.EncodeToString(o[:])
	m, err := json.Marshal(b)
	if err != nil {
		return nil, err
	}
	im := ed25519.Sign(k, append([]byte(alan), m...))
	var out bytes.Buffer
	out.WriteString(baslik + base64.StdEncoding.EncodeToString(im) + "\n")
	out.Write(m)
	out.WriteByte('\n')
	out.Write(z.Bytes())
	return out.Bytes(), nil
}

// Ac verifies a package completely before returning any of its content.
func Ac(acik string, p []byte) (Bildirim, []byte, error) {
	var b Bildirim
	pk, err := AcikCoz(acik)
	if err != nil {
		return b, nil, err
	}
	bozuk := errors.New("güncelleme dosyası bozuk")
	if len(p) > EnBuyuk || !bytes.HasPrefix(p, []byte(baslik)) {
		return b, nil, bozuk
	}
	p = p[len(baslik):]
	im64, p, ok := bytes.Cut(p, []byte("\n"))
	if !ok {
		return b, nil, bozuk
	}
	m, p, ok := bytes.Cut(p, []byte("\n"))
	if !ok {
		return b, nil, bozuk
	}
	im, err := base64.StdEncoding.DecodeString(string(im64))
	if err != nil || !ed25519.Verify(pk, append([]byte(alan), m...), im) {
		return b, nil, errors.New("imza doğrulanamadı")
	}
	if err := json.Unmarshal(m, &b); err != nil {
		return b, nil, bozuk
	}
	o := sha256.Sum256(p)
	if hex.EncodeToString(o[:]) != b.Ozet {
		return b, nil, bozuk
	}
	g, err := gzip.NewReader(bytes.NewReader(p))
	if err != nil {
		return b, nil, bozuk
	}
	ic, err := io.ReadAll(io.LimitReader(g, EnBuyuk*2))
	if err != nil {
		return b, nil, bozuk
	}
	return b, ic, nil
}

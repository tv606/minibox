// Package ag talks to NetworkManager through nmcli.
package ag

import (
	"context"
	"errors"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Ag struct {
	Ad    string
	Guc   int
	Sifre bool
	Bagli bool
}

func nm(sn int, a ...string) (string, error) {
	c, i := context.WithTimeout(context.Background(), time.Duration(sn)*time.Second)
	defer i()
	k := exec.CommandContext(c, "nmcli", a...)
	k.Env = append(k.Environ(), "LC_ALL=C.UTF-8")
	b, err := k.CombinedOutput()
	return string(b), err
}

// bol splits one line of "nmcli -t", where ':' inside values is escaped.
func bol(s string) []string {
	var out []string
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] == '\\' && i+1 < len(s):
			i++
			b.WriteByte(s[i])
		case s[i] == ':':
			out = append(out, b.String())
			b.Reset()
		default:
			b.WriteByte(s[i])
		}
	}
	return append(out, b.String())
}

func coz(s string) []Ag {
	m := map[string]Ag{}
	for _, l := range strings.Split(s, "\n") {
		p := bol(l)
		if len(p) < 4 || p[3] == "" {
			continue
		}
		g, _ := strconv.Atoi(p[1])
		a := Ag{Ad: p[3], Guc: g, Sifre: p[2] != "" && p[2] != "--", Bagli: strings.TrimSpace(p[0]) == "*"}
		if e, ok := m[a.Ad]; ok {
			a.Bagli = a.Bagli || e.Bagli
			a.Guc = max(a.Guc, e.Guc)
		}
		m[a.Ad] = a
	}
	var out []Ag
	for _, a := range m {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Bagli != out[j].Bagli {
			return out[i].Bagli
		}
		if out[i].Guc != out[j].Guc {
			return out[i].Guc > out[j].Guc
		}
		return out[i].Ad < out[j].Ad
	})
	return out
}

func Tara() ([]Ag, error) {
	s, err := nm(30, "-t", "-f", "IN-USE,SIGNAL,SECURITY,SSID", "dev", "wifi", "list", "--rescan", "yes")
	if err != nil {
		s, err = nm(15, "-t", "-f", "IN-USE,SIGNAL,SECURITY,SSID", "dev", "wifi", "list")
	}
	if err != nil {
		return nil, errors.New("Wi-Fi kartı bulunamadı")
	}
	return coz(s), nil
}

func Baglan(ad, sifre string) error {
	nm(10, "con", "delete", "id", ad)
	a := []string{"dev", "wifi", "connect", ad}
	if sifre != "" {
		a = append(a, "password", sifre)
	}
	s, err := nm(60, a...)
	if err == nil {
		return nil
	}
	if strings.Contains(s, "ecrets") || strings.Contains(s, "password") || strings.Contains(s, "psk") {
		return errors.New("Şifre yanlış")
	}
	return errors.New("Bağlanılamadı")
}

// Ekle stores a network that is out of range now, for the other home.
func Ekle(ad, sifre string) error {
	a := []string{"con", "add", "type", "wifi", "con-name", ad, "ssid", ad, "802-11-wireless.hidden", "yes"}
	if sifre != "" {
		a = append(a, "wifi-sec.key-mgmt", "wpa-psk", "wifi-sec.psk", sifre)
	}
	if _, err := nm(15, a...); err != nil {
		return errors.New("Ağ kaydedilemedi")
	}
	return nil
}

// Bagli returns the connected network and its signal, or "Kablo".
func Bagli() (string, int) {
	s, err := nm(10, "-t", "-f", "IN-USE,SIGNAL,SECURITY,SSID", "dev", "wifi", "list", "--rescan", "no")
	if err == nil {
		for _, a := range coz(s) {
			if a.Bagli {
				return a.Ad, a.Guc
			}
		}
	}
	s, _ = nm(10, "-t", "-f", "TYPE,STATE", "dev")
	if strings.Contains(s, "ethernet:connected") {
		return "Kablo", 100
	}
	return "", 0
}

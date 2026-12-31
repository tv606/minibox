package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/videolarim/videolarim/internal/imza"
)

const (
	anahtarYolu = "/etc/videolarim/imza.pub"
	surumler    = "/opt/videolarim/surum"
	guncel      = "/opt/videolarim/guncel"
	onceki      = "/opt/videolarim/onceki"
	usbNokta    = "/run/videolarim-usb"
)

// kokIsi runs as root through sudo. Every verb is fixed; paths are only read
// from the menu's own folder.
func kokIsi(a []string) error {
	if len(a) == 0 {
		return errors.New("iş adı gerekli")
	}
	if os.Geteuid() != 0 {
		return errors.New("yetki gerekli")
	}
	os.Setenv("PATH", "/usr/sbin:/usr/bin:/sbin:/bin")
	os.Setenv("LC_ALL", "C.UTF-8")
	arg := func() (string, error) {
		if len(a) != 2 {
			return "", errors.New("eksik bilgi")
		}
		return a[1], nil
	}
	switch a[0] {
	case "kapat":
		return kos("systemctl", "poweroff")
	case "yeniden-baslat":
		return kos("systemctl", "reboot")
	case "sistem-guncelle":
		return kos("systemctl", "start", "videolarim-sistem.service")
	case "geri-al":
		return kos("/usr/local/sbin/videolarim-geri-al")
	case "menu-yukle":
		f, err := arg()
		if err != nil {
			return err
		}
		return menuKur(f)
	case "usb-tara":
		return usbTara()
	case "usb-kayit":
		return usbKayit()
	case "sifre-var":
		if sifreVar() {
			fmt.Println("evet")
		} else {
			fmt.Println("hayir")
		}
		return nil
	case "sifre-koy":
		return sifreKoy()
	case "diskler":
		l, err := diskler()
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(l)
	case "diske-kur":
		d, err := arg()
		if err != nil {
			return err
		}
		return diskeKur(d)
	}
	return errors.New("bilinmeyen iş")
}

func kos(ad string, a ...string) error {
	b, err := exec.Command(ad, a...).CombinedOutput()
	if err != nil {
		s := strings.TrimSpace(string(b))
		if i := strings.LastIndex(s, "\n"); i >= 0 {
			s = s[i+1:]
		}
		return fmt.Errorf("%s: %s (%w)", filepath.Base(ad), s, err)
	}
	return nil
}

func okuSinirli(f string, n int64) ([]byte, error) {
	h, err := os.Open(f)
	if err != nil {
		return nil, err
	}
	defer h.Close()
	b, err := io.ReadAll(io.LimitReader(h, n+1))
	if err == nil && int64(len(b)) > n {
		err = errors.New("dosya çok büyük")
	}
	return b, err
}

// menuKur verifies the package from memory, then switches the "guncel" link.
func menuKur(f string) error {
	k, err := os.ReadFile(anahtarYolu)
	if err != nil {
		return errors.New("imza anahtarı yüklenmemiş")
	}
	p, err := okuSinirli(f, imza.EnBuyuk)
	if err != nil {
		return err
	}
	b, ic, err := imza.Ac(string(k), p)
	if err != nil {
		return err
	}
	if b.Tur != "menu" {
		return errors.New("bu dosya menü güncellemesi değil")
	}
	simdiki, _ := os.Readlink(guncel)
	n, _ := strconv.Atoi(filepath.Base(simdiki))
	if b.Surum <= n {
		return errors.New("bu sürüm zaten kurulu veya daha eski")
	}
	d := filepath.Join(surumler, strconv.Itoa(b.Surum))
	if err := os.MkdirAll(d, 0o755); err != nil {
		return err
	}
	y := filepath.Join(d, "videolarim")
	h, err := os.OpenFile(y+".yeni", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	if _, err = h.Write(ic); err == nil {
		err = h.Sync()
	}
	h.Close()
	if err != nil {
		return err
	}
	if err := os.Rename(y+".yeni", y); err != nil {
		return err
	}
	c := exec.Command(y, "surum")
	if o, err := c.Output(); err != nil || strings.TrimSpace(string(o)) != strconv.Itoa(b.Surum) {
		os.RemoveAll(d)
		return errors.New("yeni sürüm bu bilgisayarda çalışmadı")
	}
	if simdiki != "" {
		if err := bagla(simdiki, onceki); err != nil {
			return err
		}
	}
	if err := bagla(d, guncel); err != nil {
		return err
	}
	l, _ := os.ReadDir(surumler)
	for _, e := range l {
		t := filepath.Join(surumler, e.Name())
		if t != d && t != simdiki {
			os.RemoveAll(t)
		}
	}
	return nil
}

func bagla(hedef, ad string) error {
	os.Remove(ad + ".yeni")
	if err := os.Symlink(hedef, ad+".yeni"); err != nil {
		return err
	}
	return os.Rename(ad+".yeni", ad)
}

func sifreVar() bool {
	b, _ := os.ReadFile("/etc/shadow")
	for _, l := range strings.Split(string(b), "\n") {
		if p := strings.Split(l, ":"); len(p) > 1 && p[0] == "root" {
			return strings.HasPrefix(p[1], "$")
		}
	}
	return true
}

func sifreKoy() error {
	if sifreVar() {
		return errors.New("şifre zaten var")
	}
	b, err := io.ReadAll(io.LimitReader(os.Stdin, 300))
	if err != nil || len(b) < 8 || strings.ContainsAny(string(b), "\n\r") {
		return errors.New("şifre geçersiz")
	}
	c := exec.Command("chpasswd")
	c.Stdin = strings.NewReader("root:" + string(b) + "\n")
	return c.Run()
}

// ---- USB ----

type blok struct {
	Name, Type, Fstype, Model, Tran string
	Size                            int64
	Rm, Hotplug, Ro                 bool
	Mountpoints                     []*string
	Children                        []blok
}

func bloklar() ([]blok, error) {
	b, err := exec.Command("lsblk", "-J", "-b", "-p", "-o", "NAME,TYPE,FSTYPE,MODEL,TRAN,SIZE,RM,HOTPLUG,RO,MOUNTPOINTS").Output()
	if err != nil {
		return nil, err
	}
	var j struct{ Blockdevices []blok }
	return j.Blockdevices, json.Unmarshal(b, &j)
}

func bagli(b blok) bool {
	for _, m := range b.Mountpoints {
		if m != nil && *m != "" {
			return true
		}
	}
	for _, c := range b.Children {
		if bagli(c) {
			return true
		}
	}
	return false
}

func usbGez(rw bool, f func(kok string) bool) error {
	l, err := bloklar()
	if err != nil {
		return err
	}
	gordu := false
	for _, d := range l {
		if d.Type != "disk" || (d.Tran != "usb" && !d.Rm) {
			continue
		}
		for _, p := range append([]blok{d}, d.Children...) {
			switch p.Fstype {
			case "vfat", "exfat", "ntfs", "ext4":
			default:
				continue
			}
			if bagli(p) {
				continue
			}
			gordu = true
			tur, ops := p.Fstype, "ro,nosuid,nodev,noexec"
			if tur == "ntfs" {
				tur = "ntfs3"
			}
			if rw {
				ops = "rw,nosuid,nodev,noexec"
			}
			os.MkdirAll(usbNokta, 0o700)
			if err := kos("mount", "-t", tur, "-o", ops, p.Name, usbNokta); err != nil {
				continue
			}
			tamam := f(usbNokta)
			err := kos("umount", usbNokta)
			if tamam {
				return err
			}
		}
	}
	if !gordu {
		return errors.New("USB bellek bulunamadı")
	}
	return errors.New("USB bellekte videolarim dosyası bulunamadı")
}

func usbTara() error {
	hedef := filepath.Join(veriDizini(), "gelen", "usb")
	u, g := sahip()
	return usbGez(false, func(k string) bool {
		n := 0
		os.RemoveAll(hedef)
		os.MkdirAll(filepath.Join(hedef, "sesler"), 0o755)
		al := func(kaynak, ad string, sinir int64) {
			s, err := os.Lstat(kaynak)
			if err != nil || !s.Mode().IsRegular() {
				return
			}
			if b, err := okuSinirli(kaynak, sinir); err == nil {
				if os.WriteFile(filepath.Join(hedef, ad), b, 0o644) == nil {
					n++
				}
			}
		}
		for _, d := range []string{k, filepath.Join(k, "yayin")} {
			al(filepath.Join(d, "videolarim.vup"), "videolarim.vup", imza.EnBuyuk)
			al(filepath.Join(d, "katalog.vup"), "katalog.vup", 1<<20)
		}
		w, _ := filepath.Glob(filepath.Join(k, "sesler", "*.wav"))
		for i, f := range w {
			if i < 300 {
				al(f, "sesler/"+filepath.Base(f), 10<<20)
			}
		}
		// The first key wins; a different one can only be set from the shell.
		if b, err := okuSinirli(filepath.Join(k, "imza.pub"), 200); err == nil {
			if _, err := os.Stat(anahtarYolu); os.IsNotExist(err) {
				if _, err := imza.AcikCoz(string(b)); err == nil {
					os.MkdirAll(filepath.Dir(anahtarYolu), 0o755)
					if os.WriteFile(anahtarYolu, b, 0o644) == nil {
						fmt.Println("anahtar")
						n++
					}
				}
			}
		}
		filepath.Walk(hedef, func(p string, _ os.FileInfo, _ error) error { return os.Lchown(p, u, g) })
		return n > 0
	})
}

func usbKayit() error {
	b, err := okuSinirli(filepath.Join(veriDizini(), "gelen", "kayit.txt"), 8<<20)
	if err != nil {
		return err
	}
	return usbGez(true, func(k string) bool {
		return os.WriteFile(filepath.Join(k, "videolarim-kayit.txt"), b, 0o644) == nil
	})
}

func sahip() (int, int) {
	b, _ := exec.Command("id", "-u", "cocuk").Output()
	c, _ := exec.Command("id", "-g", "cocuk").Output()
	u, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	g, _ := strconv.Atoi(strings.TrimSpace(string(c)))
	return u, g
}

// ---- installing to the internal disk ----

const canliKok = "/run/live/medium"

func diskler() ([]disk, error) {
	l, err := bloklar()
	if err != nil {
		return nil, err
	}
	var out []disk
	for _, d := range l {
		if d.Type != "disk" || d.Ro || d.Rm || d.Hotplug || d.Tran == "usb" || d.Size < 8e9 || bagli(d) || !diskAdi.MatchString(d.Name) {
			continue
		}
		ad := strings.TrimSpace(d.Model)
		if ad == "" {
			ad = "Dahili disk"
		}
		out = append(out, disk{Yol: d.Name, Ad: ad, GB: int(d.Size / 1e9)})
	}
	return out, nil
}

var diskAdi = regexp.MustCompile(`^/dev/(sd[a-z]|vd[a-z]|nvme\d+n\d+|mmcblk\d+)$`)

func diskeKur(d string) (hata error) {
	if _, err := os.Stat(canliKok); err != nil {
		return errors.New("kurulum yalnızca USB bellekten açılınca yapılır")
	}
	l, err := diskler()
	if err != nil {
		return err
	}
	uygun := false
	for _, x := range l {
		uygun = uygun || x.Yol == d
	}
	if !uygun {
		return errors.New("bu disk kurulum için uygun değil")
	}
	sfs := filepath.Join(canliKok, "live/filesystem.squashfs")
	if _, err := os.Stat(sfs); err != nil {
		return err
	}
	h := "/run/hedef"
	os.MkdirAll(h, 0o755)
	defer func() {
		exec.Command("sync").Run()
		for _, m := range []string{"/dev/pts", "/dev", "/proc", "/sys", "/run", ""} {
			exec.Command("umount", h+m).Run()
		}
	}()
	adim := func(s string) { fmt.Println(s) }
	adim("Disk hazırlanıyor")
	if err := kos("wipefs", "-a", d); err != nil {
		return err
	}
	c := exec.Command("sfdisk", "--wipe", "always", "--wipe-partitions", "always", d)
	c.Stdin = strings.NewReader("label: dos\nstart=1MiB, type=83, bootable\n")
	if b, err := c.CombinedOutput(); err != nil {
		return fmt.Errorf("sfdisk: %s", b)
	}
	kos("udevadm", "settle")
	p := d + "1"
	if strings.HasPrefix(d, "/dev/nvme") || strings.HasPrefix(d, "/dev/mmc") {
		p = d + "p1"
	}
	if err := kos("mkfs.ext4", "-q", "-F", "-L", "videolarim", p); err != nil {
		return err
	}
	if err := kos("mount", p, h); err != nil {
		return err
	}
	adim("Dosyalar kopyalanıyor")
	c = exec.Command("unsquashfs", "-f", "-n", "-percentage", "-d", h, sfs)
	o, err := c.StdoutPipe()
	if err != nil {
		return err
	}
	if err := c.Start(); err != nil {
		return err
	}
	for s := bufio.NewScanner(o); s.Scan(); {
		if n, err := strconv.Atoi(strings.TrimSpace(s.Text())); err == nil {
			adim(fmt.Sprintf("Dosyalar kopyalanıyor: %%%d", n))
		}
	}
	if err := c.Wait(); err != nil {
		return fmt.Errorf("dosyalar kopyalanamadı: %w", err)
	}
	adim("Ayarlar yazılıyor")
	b, err := exec.Command("blkid", "-s", "UUID", "-o", "value", p).Output()
	if err != nil {
		return err
	}
	fstab := "UUID=" + strings.TrimSpace(string(b)) + " / ext4 defaults,noatime,commit=30 0 1\n/takas none swap sw 0 0\n"
	if err := os.WriteFile(h+"/etc/fstab", []byte(fstab), 0o644); err != nil {
		return err
	}
	if err := kos("fallocate", "-l", "2G", h+"/takas"); err != nil {
		return err
	}
	os.Chmod(h+"/takas", 0o600)
	if err := kos("mkswap", h+"/takas"); err != nil {
		return err
	}
	os.WriteFile(h+"/etc/machine-id", nil, 0o444)
	kopya := [][2]string{{veriDizini() + "/ayar.json", ""}, {anahtarYolu, ""}}
	w, _ := filepath.Glob("/etc/NetworkManager/system-connections/*.nmconnection")
	for _, f := range w {
		kopya = append(kopya, [2]string{f, ""})
	}
	for _, k := range kopya {
		if _, err := os.Stat(k[0]); err == nil {
			os.MkdirAll(filepath.Dir(h+k[0]), 0o755)
			if err := kos("cp", "-a", k[0], h+k[0]); err != nil {
				return err
			}
		}
	}
	adim("Açılış ayarlanıyor")
	for _, m := range []string{"/dev", "/dev/pts", "/proc", "/sys", "/run"} {
		if err := kos("mount", "--bind", m, h+m); err != nil {
			return err
		}
	}
	if err := kos("chroot", h, "grub-install", "--target=i386-pc", "--recheck", d); err != nil {
		return err
	}
	if err := kos("chroot", h, "update-grub"); err != nil {
		return err
	}
	adim("Kurulum bitti")
	return nil
}

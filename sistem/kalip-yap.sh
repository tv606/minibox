#!/bin/bash
# Builds the bootable USB image. Needs root on Debian or Ubuntu with:
#   mmdebstrap squashfs-tools xorriso grub-pc-bin grub-common mtools golang python3 debian-archive-keyring
# usage: kalip-yap.sh <menu build number> <output.iso>
set -euo pipefail
YAPI=$1; CIKTI=$(realpath -m "$2")
K=$(cd "$(dirname "$0")/.." && pwd)
DAGITIM=${DAGITIM:-trixie}
AYNA=${AYNA:-http://deb.debian.org/debian}
C=$(mktemp -d "${CALISMA:-/var/tmp}/videolarim.XXXXXX")
R=$C/kok; I=$C/iso
mkdir -p "$I/live" "$I/boot/grub"

P="live-boot,systemd-sysv,systemd-timesyncd,dbus,polkitd,sudo,kmod,udev,ca-certificates,tzdata,\
network-manager,wpasupplicant,wireless-regdb,iproute2,\
xserver-xorg-core,xserver-xorg-video-intel,xserver-xorg-input-libinput,xserver-xorg-legacy,xinit,x11-xserver-utils,x11-xkb-utils,xkb-data,xterm,fonts-dejavu-core,\
mpv,ffmpeg,python3,alsa-utils,espeak-ng,plymouth,\
grub-pc-bin,grub2-common,unattended-upgrades,squashfs-tools,fdisk,e2fsprogs,initramfs-tools,zstd"
if [ "$DAGITIM" = trixie ]; then
	P="$P,linux-image-amd64,firmware-brcm80211,firmware-atheros,firmware-realtek"
	BILESEN=main,non-free-firmware
	KAYNAK="deb http://deb.debian.org/debian trixie main non-free-firmware
deb http://deb.debian.org/debian trixie-updates main non-free-firmware
deb http://security.debian.org/debian-security trixie-security main non-free-firmware"
else # only used to exercise this script where Debian is not reachable
	P="$P,${EK_PAKET:-linux-image-generic}"; BILESEN=main,universe; KAYNAK="deb $AYNA $DAGITIM main universe"
fi

mapfile -t KAYNAKLAR <<< "$KAYNAK" # includes the security updates from the start
mmdebstrap --mode=root --variant=minbase --architectures=amd64 --components="$BILESEN" --include="$P" \
	--aptopt='APT::Install-Recommends "false"' --aptopt='Acquire::Retries "4"' \
	--dpkgopt='path-exclude=/usr/share/man/*' --dpkgopt='path-exclude=/usr/share/doc/*' --dpkgopt='path-include=/usr/share/doc/*/copyright' \
	"$DAGITIM" "$R" "${KAYNAKLAR[@]}"

cp -a --no-preserve=ownership "$K/sistem/kok/." "$R/"
chmod 440 "$R/etc/sudoers.d/videolarim"
printf '%s\n' "$KAYNAK" > "$R/etc/apt/sources.list"
rm -f "$R/etc/apt/apt.conf.d/99mmdebstrap" "$R/etc/dpkg/dpkg.cfg.d/99mmdebstrap"
echo videolarim > "$R/etc/hostname"
printf '127.0.0.1 localhost videolarim\n::1 localhost\n' > "$R/etc/hosts"
ln -sfn /usr/share/zoneinfo/Europe/Istanbul "$R/etc/localtime"; echo Europe/Istanbul > "$R/etc/timezone"

O=$R/opt/videolarim
mkdir -p "$O/surum/$YAPI" "$O/ytdl" "$R/etc/videolarim"
(cd "$K" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 go build -trimpath -buildvcs=false -ldflags "-s -w -X main.Yapi=$YAPI" -o "$O/surum/$YAPI/videolarim" ./cmd/videolarim)
ln -sfn "/opt/videolarim/surum/$YAPI" "$O/guncel"
cp "$K/sistem/deneme.mp4" "$O/"
python3 "$K/sistem/pypi.py" "$O"
chroot "$R" python3 -m compileall -q --invalidation-mode unchecked-hash /opt/videolarim/ytdl
chmod -R a+rX "$O"
[ -f "$K/imza.pub" ] && cp "$K/imza.pub" "$R/etc/videolarim/"
[ -n "${DEPO:-}" ] && echo "$DEPO" > "$R/etc/videolarim/depo.txt"

cat > "$R/etc/default/grub" <<'G'
GRUB_DEFAULT=0
GRUB_TIMEOUT=0
GRUB_TIMEOUT_STYLE=hidden
GRUB_RECORDFAIL_TIMEOUT=0
GRUB_DISTRIBUTOR=MiniBox
GRUB_CMDLINE_LINUX_DEFAULT="quiet splash loglevel=2 vt.global_cursor_default=0 systemd.show_status=false rd.udev.log_level=2"
GRUB_DISABLE_OS_PROBER=true
G
UBUNTU=$([ "$DAGITIM" = trixie ] || echo 1) chroot "$R" /bin/sh -e <<'S'
export DEBIAN_FRONTEND=noninteractive LC_ALL=C.UTF-8
sed -i 's/quiet_boot="0"/quiet_boot="1"/' /etc/grub.d/10_linux
useradd -m -s /bin/sh -G video,audio,input cocuk
passwd -l root >/dev/null; passwd -l cocuk >/dev/null
install -d -o cocuk -g cocuk -m 750 /var/lib/videolarim
printf '[Daemon]\nTheme=videolarim\nShowDelay=0\nDeviceTimeout=8\n' > /etc/plymouth/plymouthd.conf
if [ -n "$UBUNTU" ]; then update-alternatives --install /usr/share/plymouth/themes/default.plymouth default.plymouth /usr/share/plymouth/themes/videolarim/videolarim.plymouth 200; fi
printf 'i915\n' >> /etc/initramfs-tools/modules
mkdir -p /etc/initramfs-tools/conf.d; echo FRAMEBUFFER=y > /etc/initramfs-tools/conf.d/splash
systemctl enable videolarim.service videolarim-onar.service NetworkManager.service systemd-timesyncd.service >/dev/null 2>&1
systemctl disable apt-daily.timer apt-daily-upgrade.timer e2scrub_all.timer unattended-upgrades.service >/dev/null 2>&1 || true
systemctl mask getty@tty1.service ctrl-alt-del.target NetworkManager-wait-online.service >/dev/null 2>&1
systemctl set-default multi-user.target >/dev/null 2>&1
update-initramfs -u -k all
# Without these the first seconds would show text instead of the logo.
for f in plymouthd script.so videolarim/logo.png live; do
	lsinitramfs /boot/initrd.img-* | grep -q "$f" || { echo "initramfs içinde $f yok"; exit 1; }
done
visudo -cf /etc/sudoers.d/videolarim
rm -rf /var/lib/apt/lists/* /var/cache/apt/*.bin /tmp/*
: > /etc/machine-id
S

cp "$R"/boot/vmlinuz-* "$I/live/vmlinuz"
cp "$R"/boot/initrd.img-* "$I/live/initrd.img"
mksquashfs "$R" "$I/live/filesystem.squashfs" -comp zstd -Xcompression-level "${SIKI:-19}" -noappend -quiet -no-progress -wildcards -e 'proc/*' 'sys/*' 'dev/*' 'run/*'
cat > "$I/boot/grub/grub.cfg" <<'G'
set timeout=0
set timeout_style=hidden
linux /live/vmlinuz boot=live quiet splash loglevel=2 vt.global_cursor_default=0 systemd.show_status=false rd.udev.log_level=2 LIVEEK
initrd /live/initrd.img
boot
G
sed -i "s|LIVEEK|${CEKIRDEK_EK:-}|" "$I/boot/grub/grub.cfg"
grub-mkrescue -d /usr/lib/grub/i386-pc -o "$CIKTI" "$I" -- -volid MINIBOX 2>&1 | tail -2
(cd "$(dirname "$CIKTI")" && sha256sum "$(basename "$CIKTI")" > "$(basename "$CIKTI").sha256")
ls -la "$CIKTI"
echo "çalışma klasörü: $C"

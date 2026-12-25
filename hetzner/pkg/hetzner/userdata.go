package hetzner

import (
	"strconv"
	"strings"
)

const (
	Username   = "devsy"
	readyFile  = "/var/lib/devsy/ready"
	userDataSh = `#!/bin/bash
set -eu

device=/dev/disk/by-id/scsi-0HC_Volume_@VOLUME@
for _ in $(seq 1 90); do
    [ -e "$device" ] && break
    sleep 2
done

home=/home/@USER@
mkdir -p "$home"
grep -q " $home " /etc/fstab || echo "$device $home ext4 discard,nofail,defaults 0 0" >>/etc/fstab
mountpoint -q "$home" || mount "$home"

command -v docker >/dev/null 2>&1 || curl -fsSL https://get.docker.com | sh

order="x-systemd.requires-mounts-for=$home,x-systemd.before=containerd.service"
order="$order,x-systemd.before=docker.service"
systemctl stop docker.socket docker containerd 2>/dev/null || true
for pair in ".docker-daemon:/var/lib/docker" ".containerd:/var/lib/containerd"; do
    kept="$home/${pair%%:*}"
    used="${pair#*:}"
    mkdir -p "$used"
    if [ ! -d "$kept" ]; then
        rm -rf "$kept.partial"
        cp -a "$used" "$kept.partial"
        mv "$kept.partial" "$kept"
    fi
    grep -q " $used " /etc/fstab ||
        echo "$kept $used none bind,nofail,$order 0 0" >>/etc/fstab
    [ "$used" -ef "$kept" ] || mount --bind "$kept" "$used"
done
systemctl start containerd docker

id @USER@ >/dev/null 2>&1 || useradd --uid 1500 --home-dir "$home" --shell /bin/bash @USER@
for group in docker sudo wheel; do
    if getent group "$group" >/dev/null; then usermod -aG "$group" @USER@; fi
done
echo "@USER@ ALL=(ALL) NOPASSWD:ALL" >/etc/sudoers.d/91-@USER@
chmod 0440 /etc/sudoers.d/91-@USER@

mkdir -p "$home/.ssh"
echo '@PUBLIC_KEY@' >"$home/.ssh/authorized_keys"
chmod 0700 "$home/.ssh"
chmod 0600 "$home/.ssh/authorized_keys"
chown @USER@:@USER@ "$home"
chown -R @USER@:@USER@ "$home/.ssh"

command -v ufw >/dev/null 2>&1 && ufw allow 22/tcp || true

mkdir -p "$(dirname @READY@)"
touch @READY@
`
)

func userData(publicKey string, volumeID int64) string {
	return strings.NewReplacer(
		"@VOLUME@", strconv.FormatInt(volumeID, 10),
		"@USER@", Username,
		"@PUBLIC_KEY@", strings.TrimSpace(publicKey),
		"@READY@", readyFile,
	).Replace(userDataSh)
}

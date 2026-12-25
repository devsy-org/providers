#!/bin/sh

# Mount volume to home
mkdir -p /home/devsy
mount -o discard,defaults,noatime /dev/disk/by-id/scsi-0DO_Volume_@MACHINE_ID@ /home/devsy

# Move docker data dir
service docker stop
cat > /etc/docker/daemon.json << EOF
{
  "data-root": "/home/devsy/.docker-daemon",
  "live-restore": true
}
EOF
# Make sure we only copy if volumes isn't initialized
if [ ! -d "/home/devsy/.docker-daemon" ]; then
  mkdir -p /home/devsy/.docker-daemon
  rsync -aP /var/lib/docker/ /home/devsy/.docker-daemon
fi
service docker start

# Create Devsy user and configure ssh
useradd devsy -d /home/devsy
if grep -q sudo /etc/groups; then
	usermod -aG sudo devsy
elif grep -q wheel /etc/groups; then
	usermod -aG wheel devsy
fi
echo "devsy ALL=(ALL) NOPASSWD:ALL" > /etc/sudoers.d/91-devsy
mkdir -p /home/devsy/.ssh
echo '@PUBLIC_KEY@' > /home/devsy/.ssh/authorized_keys
chmod 0700 /home/devsy/.ssh
chmod 0600 /home/devsy/.ssh/authorized_keys
chown devsy:devsy /home/devsy
chown -R devsy:devsy /home/devsy/.ssh

# Make sure we don't get limited
ufw allow 22/tcp || true

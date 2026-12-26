#!/bin/sh
useradd devsy -d /home/devsy
mkdir -p /home/devsy
if grep -q sudo /etc/group; then
	usermod -aG sudo devsy
elif grep -q wheel /etc/group; then
	usermod -aG wheel devsy
fi
echo "devsy ALL=(ALL) NOPASSWD:ALL" > /etc/sudoers.d/91-devsy
mkdir -p /home/devsy/.ssh
echo "@PUBLIC_KEY@" | base64 -d >> /home/devsy/.ssh/authorized_keys
chmod 0700 /home/devsy/.ssh
chmod 0600 /home/devsy/.ssh/authorized_keys
chown -R devsy:devsy /home/devsy

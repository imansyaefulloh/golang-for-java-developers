#!/usr/bin/env bash
# Prepares a fresh Ubuntu server for Pigura. It must run as root, and may run again.
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive

echo "== Updates"
apt-get update -q
apt-get upgrade -qy
apt-get install -qy ca-certificates cron curl git unattended-upgrades

echo "== Docker, from its own package source"
install -d -m 755 /etc/apt/keyrings /etc/docker
curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
. /etc/os-release
echo "deb [signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/ubuntu $VERSION_CODENAME stable" \
  > /etc/apt/sources.list.d/docker.list
# This kind of log deletes old lines by itself. The default one grows until the disk is full.
echo '{ "log-driver": "local" }' > /etc/docker/daemon.json
apt-get update -q
apt-get install -qy docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin

echo "== The user deploy, with your SSH key"
id deploy > /dev/null 2>&1 || useradd --create-home --shell /bin/bash deploy
usermod -aG docker deploy
your_home=$(getent passwd "${SUDO_USER:-root}" | cut -d: -f6)
install -d -m 700 -o deploy -g deploy /home/deploy/.ssh
install -m 600 -o deploy -g deploy "$your_home/.ssh/authorized_keys" /home/deploy/.ssh/authorized_keys

echo "== SSH only with keys"
printf 'PasswordAuthentication no\nKbdInteractiveAuthentication no\nPermitRootLogin prohibit-password\n' \
  > /etc/ssh/sshd_config.d/00-pigura.conf
sshd -t
systemctl reload ssh

echo "== Memory on the disk, for compiling on a small server"
if [ -z "$(swapon --show)" ]; then
  fallocate -l 2G /swapfile
  chmod 600 /swapfile
  mkswap -q /swapfile
  swapon /swapfile
  echo "/swapfile none swap sw 0 0" >> /etc/fstab
fi
echo "Ready. Sign in as deploy from now on."

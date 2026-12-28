#!/bin/bash
# Runs once, as root, when the server first boots: all it needs to run infra/deploy/compose.yml.
set -eu

# 2 GB of swap: the images build on the server, and the Go and frontend builds outgrow its 2 GB of memory.
fallocate -l 2G /swapfile
chmod 600 /swapfile
mkswap /swapfile
swapon /swapfile
echo '/swapfile none swap sw 0 0' >> /etc/fstab

# Docker with the compose plugin, from Docker's own installer.
curl -fsSL https://get.docker.com | sh
usermod -aG docker ubuntu

# sops and age, which infra/deploy/deploy.sh decrypts production's secrets with. sops publishes no apt
# repository, so its release is pinned by checksum (sops-v<version>.checksums.txt in the release).
apt-get install -y age
curl -fsSLo /usr/local/bin/sops https://github.com/getsops/sops/releases/download/v3.13.3/sops-v3.13.3.linux.amd64
echo "e5bec3346a873ae91d871550f3e698c1aad962aff462a080e40f25fde17fef6b  /usr/local/bin/sops" | sha256sum -c
chmod 755 /usr/local/bin/sops

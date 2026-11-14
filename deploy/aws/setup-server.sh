#!/usr/bin/env bash
# Ruqqy all-in-one host — first-time server setup (Ubuntu 24.04 LTS).
# Run ONCE on the EC2 instance as the `ubuntu` user, from the repo root:
#   bash deploy/aws/setup-server.sh
# Idempotent where cheap (re-running is safe; it skips steps already done).
# Installs: Docker (official Docker repo) + compose plugin, Go 1.27.4,
# PostgreSQL client 18 (from PGDG — the pg_dump used against Neon PG 18
# must be version 18; Ubuntu 24.04 ships client 16, which cannot dump
# a PG 18 server), python3, git, curl, jq, and a 2 GB swap file (the
# t3.small has 2 GB RAM; the Next.js build needs the swap — see README).
# The repo itself arrives by git clone with a read-only deploy key
# (README §0); this script does not fetch it.
set -euo pipefail

echo "== apt base =="
sudo apt-get update -y
sudo apt-get install -y ca-certificates curl gnupg postgresql-client python3 git jq lsb-release

echo "== PostgreSQL client 18 (PGDG repo) =="
# Neon runs PostgreSQL 18. pg_dump must be the same version as (or newer
# than) the server it dumps; Ubuntu 24.04's postgresql-client is 16 and
# refuses/ mis-dumps a PG 18 server. PGDG's client 18 is used for the
# legacy-database dump AND for psql against the local Postgres 17
# (a newer client against an older server is supported).
if ! (command -v pg_dump >/dev/null 2>&1 && pg_dump --version | grep -q ' 18\.'); then
  sudo install -m 0755 -d /etc/apt/keyrings
  sudo curl -fsSL https://www.postgresql.org/media/keys/ACCC4CF8.asc -o /etc/apt/keyrings/pgdg.asc
  sudo chmod a+r /etc/apt/keyrings/pgdg.asc
  echo "deb [signed-by=/etc/apt/keyrings/pgdg.asc] https://apt.postgresql.org/pub/repos/apt $(lsb_release -cs)-pgdg main" \
    | sudo tee /etc/apt/sources.list.d/pgdg.list > /dev/null
  sudo apt-get update -y
  sudo apt-get install -y postgresql-client-18
else
  echo "pg_dump 18 already installed: $(pg_dump --version)"
fi

echo "== Docker (official repo) =="
if ! command -v docker >/dev/null 2>&1; then
  sudo install -m 0755 -d /etc/apt/keyrings
  sudo curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
  sudo chmod a+r /etc/apt/keyrings/docker.asc
  # shellcheck disable=SC1091
  echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/ubuntu $(. /etc/os-release && echo "$VERSION_CODENAME") stable" \
    | sudo tee /etc/apt/sources.list.d/docker.list > /dev/null
  sudo apt-get update -y
  sudo apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
else
  echo "docker already installed: $(docker --version)"
fi
sudo usermod -aG docker "$USER" || true
sudo systemctl enable --now docker

echo "== Go 1.27.4 =="
# Reinstall when Go is missing OR an older version is installed, so a
# re-run upgrades (the box installed 1.27.3 before this bump).
if [ ! -x /usr/local/go/bin/go ] || ! /usr/local/go/bin/go version | grep -q 'go1.27.4'; then
  curl -fsSL https://go.dev/dl/go1.27.4.linux-amd64.tar.gz -o /tmp/go1.27.4.linux-amd64.tar.gz
  sudo rm -rf /usr/local/go
  sudo tar -C /usr/local -xzf /tmp/go1.27.4.linux-amd64.tar.gz
  rm /tmp/go1.27.4.linux-amd64.tar.gz
else
  echo "go 1.27.4 already installed: $(/usr/local/go/bin/go version)"
fi
echo 'export PATH=$PATH:/usr/local/go/bin' | sudo tee /etc/profile.d/go.sh > /dev/null
export PATH=$PATH:/usr/local/go/bin
go version

echo "== 2 GB swap (t3.small has 2 GB RAM; the Next.js build spikes) =="
if ! swapon --show | grep -q /swapfile; then
  sudo fallocate -l 2G /swapfile
  sudo chmod 600 /swapfile
  sudo mkswap /swapfile
  sudo swapon /swapfile
  echo '/swapfile none swap sw 0 0' | sudo tee -a /etc/fstab > /dev/null
  echo 'vm.swappiness=10' | sudo tee /etc/sysctl.d/99-ruqqy.conf > /dev/null
  sudo sysctl -p /etc/sysctl.d/99-ruqqy.conf
else
  echo "swap already active"
fi

echo "== workspace =="
mkdir -p ~/ruqqy
free -h
docker --version
docker compose version
psql --version
pg_dump --version
python3 --version
echo "OK — server setup complete. Next: clone the repo into ~/ruqqy/repo,"
echo "fill deploy/aws/.env (see env.template), then run deploy/aws/deploy.sh."
echo "NOTE: log out and back in (or 'newgrp docker') before running docker"
echo "without sudo for the first time."

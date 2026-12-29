#!/bin/sh
# Deploys what is checked out, on the server: decrypts production's secrets (../../secrets/README.md)
# into the files compose.yml reads, then pulls this commit's images and starts everything. Run by hand once; it installs
# a timer that runs poll.sh, which runs this again whenever main has moved.
#
#   infra/deploy/deploy.sh
#
# Needs sops, and this server's age key in ~/.config/sops/age/keys.txt.
set -eu
cd "$(dirname "$0")"
umask 077
enc=../../secrets/encrypted

sops decrypt "$enc/production.env" > .env
# The containers run as user 65532 and nobody else may read these, so root writes them as that user.
sudo install -d -o 65532 -g 65532 -m 700 secrets
for f in production.json:local.json github_app_private_key.pem:github_app_private_key.pem; do
	sops decrypt "$enc/${f%%:*}" | sudo install -o 65532 -g 65532 -m 400 /dev/stdin "secrets/${f##*:}"
done

# The images are private.
sops decrypt --extract '["GHCR_TOKEN"]' "$enc/production.json" |
	docker login ghcr.io -u "$(sops decrypt --extract '["GHCR_USERNAME"]' "$enc/production.json")" --password-stdin >/dev/null

# The images .github/workflows/deploy.yml pushed for this commit. Until it has, the pull fails,
# nothing running is touched, and the timer tries again.
# In .env, so compose commands run by hand (logs, ps) find it too.
echo "TAG=$(git rev-parse HEAD)" >> .env
docker compose pull -q caddy api worker
docker compose up -d
# Every deploy brings new images; drop the ones nothing runs any more.
docker image prune -af >/dev/null
# What poll.sh compares main with: written only once everything above has worked.
git rev-parse HEAD > .deployed

# From now on main deploys itself: nothing reaches this server from outside, so it asks.
# shortcut: a deploy that fails is tried again every 5 minutes until main is fixed; see
# `journalctl -u goop-deploy`. Add an alert when someone other than the person merging should know.
repo=$(cd ../.. && pwd)
sudo tee /etc/systemd/system/goop-deploy.service >/dev/null <<UNIT
[Unit]
Description=Deploy Goop when main has moved

[Service]
Type=oneshot
User=$(id -un)
ExecStart=$repo/infra/deploy/poll.sh
UNIT
sudo tee /etc/systemd/system/goop-deploy.timer >/dev/null <<UNIT
[Unit]
Description=Check main for a Goop deploy

[Timer]
OnBootSec=2min
OnUnitInactiveSec=5min

[Install]
WantedBy=timers.target
UNIT
sudo systemctl daemon-reload
sudo systemctl enable -q --now goop-deploy.timer

#!/bin/sh
# Deploys what is checked out, on the server: decrypts production's secrets (../../secrets/README.md)
# into the files compose.yml reads, then builds and starts everything.
#
#   git pull && infra/deploy/deploy.sh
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

docker compose up -d --build

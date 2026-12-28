#!/bin/sh
# Deploys main if it has moved since the last deploy that worked. The goop-deploy timer, which
# deploy.sh installs, runs this every 5 minutes.
set -eu
cd "$(dirname "$0")/../.."

git fetch -q origin main
[ "$(git rev-parse origin/main)" != "$(cat infra/deploy/.deployed 2>/dev/null)" ] || exit 0
git merge -q --ff-only origin/main
exec infra/deploy/deploy.sh

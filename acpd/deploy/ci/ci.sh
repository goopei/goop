#!/bin/sh
# The acpd project's CI checks. Runs in the image built from Dockerfile beside it.
set -eu
cd "$(dirname "$0")/../.."

npm ci
npm run typecheck
npm test
npm run build
# The bundle must start, not just build: a dependency can bundle fine and fail as it loads.
node dist/acpd.mjs --port 39123 & pid=$!
sleep 1
kill "$pid"

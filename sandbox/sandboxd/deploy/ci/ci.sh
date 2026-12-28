#!/bin/sh
# The sandboxd project's CI checks. Runs in the image built from Dockerfile beside it.
set -eu
cd "$(dirname "$0")/../.."

test -z "$(gofmt -l .)" || { gofmt -l . >&2; echo "gofmt: the files above are not formatted" >&2; exit 1; }
go vet ./... && go build ./... && go test ./...
# The contract (client/), a module of its own that ./... does not reach. Its tests also check
# acpd's generated flags are current, when acpd is beside it.
(cd client && go vet ./... && go test ./...)
# It ships for linux/amd64 only; make sure that build works from any host.
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /dev/null ./cmd/sandboxd

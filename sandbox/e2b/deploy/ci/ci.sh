#!/bin/sh
# The e2b project's CI checks. Runs in the image built from Dockerfile beside it.
set -eu
cd "$(dirname "$0")/../.."

test -z "$(gofmt -l .)" || { gofmt -l . >&2; echo "gofmt: the files above are not formatted" >&2; exit 1; }
go vet ./... && go build ./... && go test ./...

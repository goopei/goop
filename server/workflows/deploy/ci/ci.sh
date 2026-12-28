#!/bin/sh
# The workflows project's CI checks. Runs in the image built from Dockerfile beside it.
set -eu
cd "$(dirname "$0")/../.."

test -z "$(gofmt -l .)" || { gofmt -l . >&2; echo "gofmt: the files above are not formatted" >&2; exit 1; }
# The contract and client, at the root, and the worker, a module of its own that ./... does not reach.
go vet ./... && go build ./... && go test ./...
(cd worker && go vet ./... && go build ./... && go test ./...)

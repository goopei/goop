#!/bin/sh
# The API server's CI checks. Runs in the image built from ci.Dockerfile.
set -eu
cd "$(dirname "$0")/.."

go vet ./...
go test ./...
# The API contract and Go client, a module of its own that ./... does not reach.
(cd client && go vet ./... && go test ./...)
# The secrets project has no CI job of its own yet.
(cd ../../secrets && go vet ./... && go test ./...)

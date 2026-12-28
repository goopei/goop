#!/bin/sh
# Builds the sandboxd image (image.Dockerfile beside this) and pushes it as $IMAGE:$VERSION.
# VERSION defaults to the current commit; the worker image pins the version it copies.
# Runs in the image built from the Dockerfile beside it, with Docker logged in to the registry.
# TODO: run this from CI on deploy; today it is run by hand.
set -eu
cd "$(dirname "$0")/../.."

IMAGE=${IMAGE:-ghcr.io/qualanwoodard/sandboxd}
VERSION=${VERSION:-$(git rev-parse --short HEAD)}
if [ -n "$(git status --porcelain -- .)" ]; then
	echo "sandboxd has uncommitted changes; commit them so $VERSION names what is built" >&2
	exit 1
fi

docker buildx build --platform linux/amd64 -f deploy/publish/image.Dockerfile -t "$IMAGE:$VERSION" --push .
echo "published $IMAGE:$VERSION"

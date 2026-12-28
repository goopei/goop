#!/bin/sh
# Builds the worker image (image.Dockerfile beside this) and pushes it as $IMAGE:$VERSION.
# SANDBOXD_VERSION and ACPD_VERSION are required: the published sandboxd and acpd images to copy
# in (sandboxd/deploy/publish/publish.sh and acpd/deploy/publish/publish.sh print them).
# VERSION defaults to the current commit.
# Runs in the image built from the Dockerfile beside it, with Docker logged in to the registry.
# TODO: run this from CI on deploy; today it is run by hand.
set -eu
# From the repo root: the worker builds with ../api-server/client, ../e2b, ../sandboxd/client and ../secrets beside it.
cd "$(dirname "$0")/../../.."

: "${SANDBOXD_VERSION:?set it to the sandboxd image version to copy in}"
: "${ACPD_VERSION:?set it to the acpd image version to copy in}"
IMAGE=${IMAGE:-ghcr.io/qualanwoodard/worker}
VERSION=${VERSION:-$(git rev-parse --short HEAD)}
if [ -n "$(git status --porcelain -- workflows api-server/client e2b sandboxd/client secrets/*.go secrets/go.mod)" ]; then
	echo "workflows or a module it uses has uncommitted changes; commit them so $VERSION names what is built" >&2
	exit 1
fi

docker buildx build --platform linux/amd64 -f workflows/deploy/publish/image.Dockerfile \
	--build-arg SANDBOXD_VERSION="$SANDBOXD_VERSION" --build-arg ACPD_VERSION="$ACPD_VERSION" \
	-t "$IMAGE:$VERSION" --push .
echo "published $IMAGE:$VERSION"

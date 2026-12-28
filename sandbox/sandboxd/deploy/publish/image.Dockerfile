# An image holding only the sandboxd binary, for other images to copy it from:
#
#   COPY --from=ghcr.io/qualanwoodard/sandboxd:<version> /sandboxd /goop/sandboxd/bin/sandboxd   (as server/workflows/deploy/publish does)
#
# Built from sandboxd/ by publish.sh.
# Cross-compiled on the build machine's platform, so building on arm64 needs no emulation.
FROM --platform=$BUILDPLATFORM golang:1.27 AS build
WORKDIR /src
COPY . .
# Static, so it runs in any sandbox image, glibc or musl.
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o /sandboxd ./cmd/sandboxd

FROM scratch
COPY --from=build /sandboxd /sandboxd

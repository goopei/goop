# The worker image: the worker, plus the sandboxd and acpd it uploads to each sandbox, copied from
# their published images at the versions publish.sh pins.
#
# Built from the repo root by publish.sh: the worker uses ../api-server/client, ../e2b, ../sandboxd/client and ../secrets.
# Files sit under /goop as they do in the repo, so the worker's paths relative to workflows/worker
# (../deploy/config.yml, config.yml's sandboxd paths) work unchanged. Secrets are not in the image:
# mount them at /goop/secrets/files.
ARG SANDBOXD_VERSION
ARG ACPD_VERSION
FROM ghcr.io/qualanwoodard/sandboxd:${SANDBOXD_VERSION} AS sandboxd
FROM ghcr.io/qualanwoodard/acpd:${ACPD_VERSION} AS acpd

# Cross-compiled on the build machine's platform, so building on arm64 needs no emulation.
FROM --platform=$BUILDPLATFORM golang:1.27 AS build
WORKDIR /src
COPY api-server/client api-server/client
COPY e2b e2b
COPY sandboxd/client sandboxd/client
COPY secrets/go.mod secrets/go.sum* secrets/*.go secrets/
COPY workflows workflows
WORKDIR /src/workflows/worker
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o /worker ./cmd/worker

# Static binary; distroless/static still has the CA certificates for E2B, GitHub and the registry.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /worker /goop/workflows/worker/worker
COPY workflows/deploy/config.yml /goop/workflows/deploy/config.yml
COPY --from=sandboxd /sandboxd /goop/sandboxd/bin/sandboxd
COPY --from=acpd /acpd.mjs /goop/acpd/dist/acpd.mjs
WORKDIR /goop/workflows/worker
ENTRYPOINT ["./worker"]

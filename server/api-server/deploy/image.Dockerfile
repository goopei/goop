# The API server image: the server, plus the migrate command (../database) that prepares its database.
#
# Built from the repo root (infra/deploy/compose.yml does): the server uses ../../sandbox/e2b, ../../secrets and
# ../workflows, and migrate uses ../../secrets. Files sit under /goop as they do in the repo, so the
# paths relative to server/api-server/ and server/database/ (deploy/config.yml, ../../secrets/files/local.json) work
# unchanged. Neither config nor secrets are in the image: mount the config at
# /goop/server/api-server/deploy/config.yml and the secrets at /goop/secrets/files.

# Cross-compiled on the build machine's platform, so building on arm64 needs no emulation.
FROM --platform=$BUILDPLATFORM golang:1.27 AS build
WORKDIR /src
COPY server/api-server server/api-server
COPY server/database server/database
COPY sandbox/e2b sandbox/e2b
COPY secrets/go.mod secrets/go.sum* secrets/*.go secrets/
COPY server/workflows server/workflows
RUN cd server/api-server && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o /apiserver ./cmd/apiserver
RUN cd server/database && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o /migrate ./cmd/migrate

# Static binaries; distroless/static still has the CA certificates for E2B and GitHub.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /apiserver /goop/server/api-server/apiserver
COPY --from=build /migrate /goop/server/database/migrate
WORKDIR /goop/server/api-server
ENTRYPOINT ["./apiserver"]

# The API server image: the server, plus the migrate command (../database) that prepares its database.
#
# Built from the repo root (deploy/compose.yml does): the server uses ../e2b, ../secrets and
# ../workflows, and migrate uses ../secrets. Files sit under /goop as they do in the repo, so the
# paths relative to api-server/ and database/ (deploy/config.yml, ../secrets/files/local.json) work
# unchanged. Neither config nor secrets are in the image: mount the config at
# /goop/api-server/deploy/config.yml and the secrets at /goop/secrets/files.

# Cross-compiled on the build machine's platform, so building on arm64 needs no emulation.
FROM --platform=$BUILDPLATFORM golang:1.27 AS build
WORKDIR /src
COPY api-server api-server
COPY database database
COPY e2b e2b
COPY secrets/go.mod secrets/go.sum* secrets/*.go secrets/
COPY workflows workflows
RUN cd api-server && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o /apiserver ./cmd/apiserver
RUN cd database && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o /migrate ./cmd/migrate

# Static binaries; distroless/static still has the CA certificates for E2B and GitHub.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /apiserver /goop/api-server/apiserver
COPY --from=build /migrate /goop/database/migrate
WORKDIR /goop/api-server
ENTRYPOINT ["./apiserver"]

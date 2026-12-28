# Runs the API server locally, after starting the local PostgreSQL and applying pending migrations,
# with the Temporal worker (../workflows/worker) beside it on a local dev server (run on the host, it needs Docker):
#
#   make -C server/api-server/deploy dev
#
#   make -C server/api-server/deploy db        only start the local PostgreSQL
#   make -C server/api-server/deploy migrate   start it and apply pending migrations (../database)
#   make -C server/api-server/deploy psql      start it and open a psql shell on it
#
# Needs Go and secrets/files/local.json with the secrets config.yml refers to
# (E2B_API_KEY, POSTGRES_URL, the GitHub App's, CONNECT_ENCRYPTION_KEY).

ROOT := $(abspath $(dir $(lastword $(MAKEFILE_LIST)))/..)

.PHONY: dev
dev: migrate
	@$(MAKE) --no-print-directory -C $(ROOT)/../workflows/deploy temporal sandboxd
	@# Built rather than `go run`, so $$! is the worker itself and the trap stops it with the server.
	@cd $(ROOT)/../workflows/worker && go build -o $${TMPDIR:-/tmp}/goop-worker ./cmd/worker
	@# Started from its own directory: it finds its config and secrets by paths relative to it.
	@(cd $(ROOT)/../workflows/worker && exec $${TMPDIR:-/tmp}/goop-worker) & trap 'kill $$! 2>/dev/null' EXIT INT TERM; \
		cd $(ROOT) && go run ./cmd/apiserver

.PHONY: migrate
migrate: db
	@cd $(ROOT)/../database && go run ./cmd/migrate up

.PHONY: psql
psql: db
	@docker exec -it goop-postgres psql -U goop -d goop

# Local PostgreSQL, kept in the goop-pgdata volume. Its POSTGRES_URL is
# postgres://goop:goop@localhost:5432/goop (host.docker.internal from the devcontainer).
.PHONY: db
db:
	@docker start goop-postgres 2>/dev/null || docker run -d --name goop-postgres \
		-e POSTGRES_USER=goop -e POSTGRES_PASSWORD=goop -e POSTGRES_DB=goop \
		-p 5432:5432 -v goop-pgdata:/var/lib/postgresql/data postgres:17
	@# Waits until it takes connections, so the server's first query does not find it still starting.
	@for i in $$(seq 30); do docker exec goop-postgres pg_isready -q -U goop && exit 0; sleep 1; done; \
		echo "goop-postgres did not become ready" >&2; exit 1

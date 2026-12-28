# Runs the worker locally, after starting a Temporal dev server (run on the host, it needs Docker):
#
#   make -C server/workflows/deploy dev
#
#   make -C server/workflows/deploy temporal     only start the dev server; its web UI is http://localhost:8233
#   make -C server/workflows/deploy sandboxd   only build the agent binary and acpd the worker uploads to sandboxes
#
# The dev server keeps its state in memory, so stopping its container forgets every workflow.

ROOT := $(abspath $(dir $(lastword $(MAKEFILE_LIST)))/..)

.PHONY: dev
dev: temporal sandboxd
	@cd $(ROOT)/worker && go run ./cmd/worker

.PHONY: temporal
temporal:
	@docker start goop-temporal 2>/dev/null || docker run -d --name goop-temporal \
		-p 7233:7233 -p 8233:8233 temporalio/temporal:1.10.1 server start-dev --ip 0.0.0.0
	@# Waits until it answers, so the worker's first connection does not find it still starting.
	@for i in $$(seq 30); do docker exec goop-temporal temporal operator cluster health >/dev/null 2>&1 && exit 0; sleep 1; done; \
		echo "goop-temporal did not become ready" >&2; exit 1

# The agent the worker uploads to each sandbox (config.yml's sandboxd.path): linux/amd64, whatever
# the host, since it runs in the sandbox.
.PHONY: sandboxd
sandboxd:
	@cd $(ROOT)/../../sandbox/sandboxd && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o bin/sandboxd ./cmd/sandboxd
	@# acpd (config.yml's sandboxd.acpd_path), uploaded beside it; needs Node on the host.
	@cd $(ROOT)/../../sandbox/acpd && npm ci --silent && npm run --silent build

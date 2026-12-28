# Runs the LLM gateway locally (run on the host, it needs Docker and jq):
#
#   make -C server/llm-gateway/deploy dev    start it on http://localhost:4000, replacing a running one
#   make -C server/llm-gateway/deploy stop
#
# Needs LLM_GATEWAY_MASTER_KEY in secrets/files/local.json, and the keys of each provider whose
# models are used: ANTHROPIC_API_KEY, OPENAI_API_KEY, or for Amazon Bedrock AWS_ACCESS_KEY_ID,
# AWS_SECRET_ACCESS_KEY and AWS_REGION. A provider whose keys are missing fails when it is called.

ROOT := $(abspath $(dir $(lastword $(MAKEFILE_LIST)))/..)
SECRETS := $(ROOT)/../../secrets/files/local.json

# Upstream's image, unchanged. Pinned by digest; take a new one from
#   docker buildx imagetools inspect ghcr.io/berriai/litellm:<tag>
# 1.114.1 is the first release with the fixes for the advisories of 2026-12-16 and 2026-12-18.
IMAGE := ghcr.io/berriai/litellm:v1.114.1@sha256:978a6546f3789c5632eed2416c3fd9e908632d7ce330ab9ba3d48fe1022029d6

PROVIDER_KEYS := ANTHROPIC_API_KEY OPENAI_API_KEY AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY AWS_REGION

.PHONY: dev
dev: stop
	@# Exported, then passed by name, so the secrets are never on a command line.
	@LITELLM_MASTER_KEY="$$(jq -er .LLM_GATEWAY_MASTER_KEY $(SECRETS))" \
		|| { echo "LLM_GATEWAY_MASTER_KEY must be in $(SECRETS)" >&2; exit 1; }; \
		for k in $(PROVIDER_KEYS); do export "$$k=$$(jq -r --arg k "$$k" '.[$$k] // empty' $(SECRETS))"; done; \
		export LITELLM_MASTER_KEY; \
		docker run -d --name goop-llm-gateway -e LITELLM_MASTER_KEY $(PROVIDER_KEYS:%=-e %) \
		-p 127.0.0.1:4000:4000 -v $(ROOT)/config.yaml:/app/config.yaml:ro $(IMAGE) --config /app/config.yaml >/dev/null
	@# Waits until it answers, so the first request does not find it still starting.
	@for i in $$(seq 60); do curl -sf -o /dev/null http://localhost:4000/health/liveliness && exit 0; sleep 1; done; \
		echo "goop-llm-gateway did not become ready; see docker logs goop-llm-gateway" >&2; exit 1

# Nothing is kept in the container, so stopping it removes it.
.PHONY: stop
stop:
	@docker rm -f goop-llm-gateway >/dev/null 2>&1 || true

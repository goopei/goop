# LLM gateway

Where Goop's LLM calls go, so provider keys stay in one place and out of sandboxes. It is
[LiteLLM](https://docs.litellm.ai)'s proxy, upstream's image unchanged, with `config.yaml`.

It is private: only the API server calls it, with the gateway's one key. Everything else that needs
an LLM (the frontend, sandboxes, other services) will reach it through the API server, which checks
the caller's own credentials (a user's session, a sandbox's token) and then forwards the request;
those routes do not exist yet.

## Run locally

From the repository root, on the host (it needs Docker and jq), with `LLM_GATEWAY_MASTER_KEY` in
`secrets/files/local.json` (see `../../secrets`) and the keys of the providers whose models are used:
`ANTHROPIC_API_KEY`, `OPENAI_API_KEY`, or for Amazon Bedrock `AWS_ACCESS_KEY_ID`,
`AWS_SECRET_ACCESS_KEY` and `AWS_REGION`. The AWS user needs only `bedrock:InvokeModel` and
`bedrock:InvokeModelWithResponseStream` on the model's inference profile.

```bash
make -C server/llm-gateway/deploy dev
```

It listens on http://localhost:4000 and speaks Anthropic's API at `/v1/messages`:

```bash
curl http://localhost:4000/v1/messages \
  -H "Authorization: Bearer $LLM_GATEWAY_MASTER_KEY" -H 'content-type: application/json' \
  -d '{"model":"claude-haiku-4-5","max_tokens":16,"messages":[{"role":"user","content":"hi"}]}'
```

Nothing calls it yet. The OpenAI format with tool calling is at `/v1/chat/completions`.

Claude Code uses it with `ANTHROPIC_BASE_URL=http://localhost:4000` and the key in
`ANTHROPIC_AUTH_TOKEN`.

## Layout

- `config.yaml`: the models it serves and its key. `claude-haiku-4-5` goes to Amazon Bedrock;
  any other `claude-*` model goes to Anthropic, and any `gpt-*` model to OpenAI.
- `deploy/Makefile`: the local run, and the pinned image. Upgrade by changing the tag and digest
  there, after reading upstream's [advisories](https://github.com/BerriAI/litellm/security/advisories).

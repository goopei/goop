# acpd

The ACP ([Agent Client Protocol](https://agentclientprotocol.com)) server in each sandbox, with
Claude Code or Codex doing the work underneath. TypeScript, on the official SDK
(`@agentclientprotocol/sdk`; v2 is under `@agentclientprotocol/sdk/experimental/v2`).

It serves ACP at `/acp` over both transports of the
[Streamable HTTP & WebSocket RFD](https://agentclientprotocol.com/rfds/streamable-http-websocket-transport):
Streamable HTTP (POST messages, GET an SSE stream, DELETE the connection) and WebSocket (GET with
`Upgrade: websocket`). Both feed one `AcpServer` from the SDK, which owns the connections.

acpd is the agent a client talks to, and a router underneath: it answers `initialize` itself, and
an adapter process per engine (see [Adapters](#adapters)) does the work. ACP has no way to choose an
engine, so that is one of the fields Goop adds in `_meta` (next section).

The adapters and their sessions belong to acpd, not to a connection. A connection is only a way to
send a session messages and watch what it says: the work goes on with nobody connected, and a client
that comes back resumes the session and is replayed what it missed.

- A request goes to the engine that has its session (`params.sessionId`, for a session acpd is
  running), or else to the one in `_meta.goop.engine`. With neither it is `-32602`. So `session/new`
  always names an engine, and so does `session/resume` for a session acpd is not running, or any
  request with no session (`session/list`).
- An engine's adapter starts on the first request for it, gets acpd's own `initialize`, and serves
  every session of that engine, for every connection, until acpd stops.
- acpd keeps each session's notifications in order. `session/resume` for a session it is running is
  answered by acpd, not the adapter: with `replayFrom` it sends every one of them again and then
  `replay_complete`; without, only the last `state_update`. Either way the connection then watches
  the session. A connection also watches the sessions it creates.
- A session's notifications go to every connection watching it. Other requests and notifications
  are forwarded as they are, with no per-method logic, so sessions speak the adapter's ACP v2 (a
  preview, still changing). The SDK checks responses to the methods it knows against its v2 schema,
  and a client built on it drops fields that schema lacks (seen with claude-agent-acp 0.118.1: the
  `cursor_update` session update arrives as an unknown variant).
- Agents work unattended: acpd answers `session/request_permission` itself, allowing it. Anything
  else an agent asks goes to a connection watching the session, and fails when there is none.
- If an adapter exits, its sessions are gone and acpd ends the connections watching them, so their
  pending requests fail. The next request for the engine starts another.
- The adapters' stderr is acpd's.
- Limits (`shortcut:` comments in the code): the session log is whole, in memory and replayed from
  the start whatever the cursor; acpd's `initialize` advertises no capabilities and gives the
  adapters none; a connection-wide notification (`auth/status_update`) reaches only the clients
  connected when it is sent, and does not say which engine sent it; and `/acp` has no
  authentication, so anyone with the sandbox's URL can run an agent.

## What Goop adds to ACP

ACP reserves `_meta` on every params and result object. Everything Goop adds sits under its `goop`
key, and each shape is a zod schema in `src/meta.ts`, which gives the TypeScript type and the check
acpd runs. Fields that are present and wrong are `-32602`, never ignored. A new setting ACP has no
field for is a new field there.

| Where | `_meta.goop` | |
| --- | --- | --- |
| `initialize` response | `{ engines: Engine[], sessions: { sessionId, engine }[] }` | The engines a client may name (`claude`, `codex`), and the sessions acpd is running, to resume. |
| a request about no session acpd is running | `{ engine: Engine }` | The engine to send it to. |

```ts
import { goopMeta, type RouteMeta } from "./src/meta.ts";
await agent.buildSession({ cwd, _meta: goopMeta<RouteMeta>({ engine: "codex" }) }).start();
```

Files:

- `src/server.ts`: the HTTP server, routing `/acp` to the two transports.
- `src/agent.ts`: the agent each connection gets (`initialize`, the routing to adapters), and what
  they share: the adapters, the sessions and their logs.
- `src/meta.ts`: the `_meta.goop` fields.
- `src/adapter.ts`: each engine's adapter and environment, and starting one.
- `src/main.ts`: parses the command line and listens.
- `src/flags.gen.ts`: the command line, generated from `ACPD` in `../sandboxd/client` (`go generate`
  there; its tests fail if this file is stale). sandboxd builds acpd's command line from the same
  struct, so the two always agree; every flag is required.

It ships as one bundled file, `dist/acpd.mjs`. The worker uploads it next to sandboxd, and
`sandboxd run` serves it with `--port`, from the worker's `sandboxd.acp.port`
(server/workflows/deploy/config.yml), restarting it whenever it exits.

## Adapters

acpd runs on, and starts, what the acp-adapters image (`../acp-adapters/`) bakes into every sandbox's
template under `/opt/goop/acp`:

- `glibc/bin/node` and `musl/bin/node`: Node.js 24, one per C library. sandboxd runs acpd on the one
  matching the image (musl if `/lib/ld-musl-x86_64.so.1` exists); acpd's `process.execPath` is it.
- `node_modules/@agentclientprotocol/claude-agent-acp/dist/index.js` and
  `node_modules/@agentclientprotocol/codex-acp/dist/index.js`: the adapters, pinned in
  `../acp-adapters/package.json` and its lockfile. Start each with `process.execPath`; they speak ACP over
  stdio. Claude's SDK picks its glibc or musl native build to match the Node it runs on; codex's is
  static. They stay off `PATH`, so the agents' own commands see the image's `node`, not ours.

`src/adapter.ts` has the adapter for each engine. claude-agent-acp runs with
`CLAUDE_AGENT_ACP_PROTOCOL=v2` so it refuses v1 clients instead of quietly serving them v1;
codex-acp takes the version from `initialize`.

### Credentials

The agent's credentials are environment variables, never flags. The worker sets `sandboxd.acp.env`
(server/workflows/deploy/config.yml) in the environment of `sandboxd start`; `sandboxd run` and acpd inherit
it; and acpd gives each adapter only:

- the adapter's own credentials: `ANTHROPIC_API_KEY` or `CLAUDE_CODE_OAUTH_TOKEN` for Claude, or
  for Claude on Amazon Bedrock `CLAUDE_CODE_USE_BEDROCK`, `AWS_ACCESS_KEY_ID`,
  `AWS_SECRET_ACCESS_KEY`, `AWS_REGION` and the models to ask for (`ANTHROPIC_MODEL`,
  `ANTHROPIC_DEFAULT_HAIKU_MODEL`, `ANTHROPIC_SMALL_FAST_MODEL`); `CODEX_API_KEY` or
  `OPENAI_API_KEY` for Codex (it reads them in that order);
- `HOME`, `PATH`, `USER`, `LOGNAME`, `SHELL`, `LANG`, `LC_ALL`, `TERM` and `TMPDIR`.

Nothing else in acpd's environment reaches the adapter or the commands its agent runs, including
variables the image sets with `ENV`. The adapter reports what it found in `auth/status_update`, right
after it starts: `authenticated`, or `unauthenticated`, in which case a prompt ends with
"Authentication required". Its `authMethods` list is empty here, so there is nothing for a client
to log in with; the environment is the only way.

A sandbox keeps the credentials it started with: `sandboxd start` returns early once the sandbox
answers, so a later one does not replace them. And they are readable inside the sandbox, by the
agent's own commands and by the editor's terminals.

The worker adds the image to each sandbox's base image (see `sandbox_image` in
server/workflows/deploy/config.yml). To change an adapter or Node: edit `../acp-adapters/package.json` (and
`npm install --package-lock-only` there) or `../acp-adapters/deploy/publish/image.Dockerfile`, commit,
publish, and set `sandbox_image.acp_adapters_version` to the printed version; new templates follow.

## Develop

```bash
cd acpd
npm install
npm run typecheck
npm test
npm run build      # dist/acpd.mjs
node dist/acpd.mjs --port 3001
```

CI runs `deploy/ci/ci.sh` in the image built from `deploy/ci/Dockerfile`. The tests run a fake
adapter (`test/fake-adapter.mjs`), so they need no CLI or key.

### A real agent, locally

In an image built the way the worker builds a sandbox's (a base plus the acp-adapters layer), with
a real key. From the repository root:

```bash
(cd sandbox/acp-adapters && docker buildx build --platform linux/amd64 -f deploy/publish/image.Dockerfile --load -t acp-adapters:dev .)
printf 'ARG BASE\nFROM ${BASE}\nCOPY --from=adapters / /\n' | docker buildx build --platform linux/amd64 \
  --build-arg BASE=debian:bookworm-slim --build-context adapters=docker-image://acp-adapters:dev \
  --tag acpd-e2e:dev --load -
(cd acpd && npm install && npm run build)

export ANTHROPIC_API_KEY=...   # or CLAUDE_CODE_OAUTH_TOKEN; leave both unset to see unauthenticated
docker run -d --name acpd-e2e --platform linux/amd64 --user 1000:1000 -e HOME=/tmp/home -w /tmp \
  -e ANTHROPIC_API_KEY -e CLAUDE_CODE_OAUTH_TOKEN \
  -v "$PWD/acpd/dist/acpd.mjs:/acpd.mjs:ro" -p 127.0.0.1:3901:3001 acpd-e2e:dev \
  sh -c 'mkdir -p /tmp/home && exec /opt/goop/acp/glibc/bin/node /acpd.mjs --port 3001'
until docker logs acpd-e2e 2>&1 | grep -q serving; do sleep 1; done

(cd acpd && node test/e2e-client.ts http://127.0.0.1:3901/acp)   # Streamable HTTP
(cd acpd && node test/e2e-client.ts ws://127.0.0.1:3901/acp)     # WebSocket
(cd acpd && E2E_ENGINE=codex node test/e2e-client.ts ws://127.0.0.1:3901/acp)   # needs -e OPENAI_API_KEY above
docker logs acpd-e2e    # acpd's log, and the adapter's stderr
docker rm -f acpd-e2e
```

The client sends one prompt and prints each message. Look for
`auth/status_update {"state":"authenticated"}` and a `stop` with `"stopReason":"end_turn"`.

## Publish

```bash
docker build -t acpd-publish sandbox/acpd/deploy/publish
docker run --rm -v /var/run/docker.sock:/var/run/docker.sock -v "$PWD:/repo" -w /repo acpd-publish sandbox/acpd/deploy/publish/publish.sh
```

The adapters image, likewise (about 600 MB compressed):

```bash
docker build -t acp-adapters-publish sandbox/acp-adapters/deploy/publish
docker run --rm -v /var/run/docker.sock:/var/run/docker.sock -v "$PWD:/repo" -w /repo acp-adapters-publish sandbox/acp-adapters/deploy/publish/publish.sh
```

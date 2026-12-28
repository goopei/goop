# Workflows

The durable workflows behind Goop, such as bringing a sandbox up, run on
[Temporal](https://temporal.io). Two Go modules:

- `github.com/qualanwoodard/goop/workflows`, at the root: the contract and the client that starts
  workflows. This is what other code imports, as in `workflows.NewClient(temporal)`.
- `github.com/qualanwoodard/goop/workflows/worker`, in `worker/`: the worker that runs them.

## Run locally

From the repository root, on the host (it needs Docker):

```bash
make -C server/workflows/deploy dev
```

This starts a Temporal dev server in Docker (`goop-temporal`; web UI at http://localhost:8233), then
the worker. The dev server keeps its state in memory. Start a workflow from its CLI:

```bash
docker exec goop-temporal temporal workflow execute --task-queue goop \
  --type BootstrapSandbox --workflow-id bootstrap-ws1 --input '{"sandbox":"ws1"}'
```

A workflow takes only ids; it loads what it needs (such as the sandbox's spec) in an activity.

The worker reads `deploy/config.yml`: Temporal and API addresses, E2B, the registry, every setting
sandboxd runs with (passed as flags built from `../../sandbox/sandboxd/client`), the agent's credentials
(`sandboxd.acp.env`, passed in `sandboxd start`'s environment; see [acpd](../../sandbox/acpd/README.md#credentials)),
and keepalive timings.

## Test

```bash
sh deploy/ci/ci.sh   # both modules
```

## Layout

- The root: the contract. The task queue (`workflows.go`), each workflow's name and its input and
  output as JSON (`bootstrapsandbox.go`), and `Client` (`client.go`), which starts workflows with the
  right names, queue and ids. Code that starts workflows (such as `../api-server`) imports only this,
  never the worker; its one dependency is the Temporal SDK. Add fields freely, but never rename or
  remove one that a running workflow may still hold; a breaking change gets a new workflow name.
- `worker/`: the worker, a module of its own, so nothing that imports the contract can reach it.
  - `internal/<workflow>/`: one package per workflow.
    - `workflow.go`: `Register`, which registers it under its name in the contract, and `Workflow`,
      which takes and returns the contract's types and runs the steps in order. Temporal replays it,
      so it must be deterministic: anything that touches the outside world or the clock goes through
      an activity.
    - `activities.go`: `Activities`, the steps that touch the outside world (E2B, GitHub). Temporal
      retries them, so each must be safe to repeat; a failure that retrying cannot fix returns a
      non-retryable error. Method names are activity names, so they must be unique across workflows.
  - `internal/githubapp/`: `App`, whose `Client(ctx, repo)` activities call to get a GitHub client
    acting as the Goop GitHub App, read-only and limited to that repository for an hour. It needs
    `GITHUB_APP_CLIENT_ID` in `secrets/files/local.json` and the App's key at
    `secrets/files/github_app_private_key.pem`. The App can read every repository it is installed on,
    so whoever starts a workflow must first check, with the user's own token, that the user can see it.
  - `wire/`: dependency injection, as in `../api-server`: the Temporal client, each workflow's
    `Activities`, and the worker on `workflows.TaskQueue` with every workflow registered. Regenerate
    with `go tool wire ./wire` from `worker/`.
  - `cmd/worker/`: the worker binary.
- `deploy/`: the `Makefile` for local runs, the CI checks (`ci/ci.sh`) with the image they run in, and
  `publish/`, which builds the worker image with the published sandboxd and acpd in it.

Workflows today:

- `bootstrapsandbox` (`BootstrapSandbox`): a sandbox → a running sandbox with its repository cloned
  and set up. Every sandbox's E2B template is built the same way: from its repo's devcontainer
  image (built first if missing) or, without one, `sandbox_image.default_base`, plus the
  acp-adapters layer (`../../sandbox/acp-adapters`), pushed as `<base>-acp-adapters-<version>`. From creating
  the sandbox until it hands off to `KeepSandboxAlive`, it extends the sandbox every minute itself,
  so a long bootstrap cannot outlive it.
- `keepsandboxalive` (`KeepSandboxAlive`): started by `BootstrapSandbox` once the sandbox is ready.
  Every minute it asks the sandbox (`sandboxd connections`, over E2B's exec API) whether anyone is
  connected, and if so extends its E2B timeout; it ends once the sandbox is gone. Sandboxes never
  call Goop, so they need no route to it.

## Adding a workflow

Add its name, input and output at the root (copy `bootstrapsandbox.go`), and a `Start...` method to
`Client`. Then copy `worker/internal/bootstrapsandbox`, rename it, and fill in its activities and
`Workflow`. Give `newWorker` in `worker/wire/providers.go` its `Activities`, call its `Register` there,
add a `wire.Struct` line for its `Activities` in `worker/wire/wire.go`, run `go tool wire ./wire`, and
list it above.

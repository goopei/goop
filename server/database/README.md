# Database

The PostgreSQL schema and the `migrate` command that applies it. One Go module,
`github.com/qualanwoodard/goop/database`.

## Migrate

From `database/`, with `POSTGRES_URL` in `../../secrets/files/local.json` (see `../../secrets`):

```bash
go run ./cmd/migrate up     # apply every pending migration
go run ./cmd/migrate down   # roll back the latest one
```

## Layout

- `migrations/`: the schema as numbered goose files (`001_...sql`), embedded as `migrations.FS`. Change the
  schema by adding a file, never by editing one that has already run.
- `internal/cli/`: the commands, one per file; `root.go` lists them. They get what they need, such as
  the goose provider, from `New`'s arguments.
- `wire/`: dependency injection, as in `../api-server`: secrets, the database, goose, then the commands.
  Regenerate with `go tool wire ./wire`.
- `cmd/migrate/`: the binary, which runs the command `wire.Initialize` builds.
- `deploy/ci/`: the CI checks (`ci.sh`) and the image they run in.

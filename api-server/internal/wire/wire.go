//go:build wireinject

package wire

import (
	"github.com/google/wire"
	"github.com/qualanwoodard/goop/workflows"

	"github.com/qualanwoodard/goop/api-server/internal/sandboxes"
	"github.com/qualanwoodard/goop/api-server/internal/sandboxes/postgresql"
	"github.com/qualanwoodard/goop/api-server/internal/server"
	threadspg "github.com/qualanwoodard/goop/api-server/internal/threads/postgresql"
)

// Initialize constructs the application's dependencies; cleanup closes the Temporal client.
func Initialize() (Dependencies, func(), error) {
	wire.Build(
		newConfig,
		newDB,
		postgresql.NewStore,
		newWorkflows,
		wire.Bind(new(sandboxes.Workflows), new(*workflows.Client)),
		newSandboxes,
		newHTTPClient,
		newSQLDB,
		newGitHub,
		newConnect,
		threadspg.NewStore,
		newThreads,
		newRepos,
		newUsers,
		server.New,
		wire.Struct(new(Dependencies), "*"),
	)
	return Dependencies{}, nil, nil
}

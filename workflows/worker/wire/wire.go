//go:build wireinject

package wire

import (
	"github.com/google/wire"

	"github.com/qualanwoodard/goop/workflows/worker/internal/bootstrapsandbox"
	"github.com/qualanwoodard/goop/workflows/worker/internal/keepsandboxalive"
)

// Initialize constructs the application's dependencies; cleanup closes the Temporal client.
func Initialize() (Dependencies, func(), error) {
	wire.Build(
		newClient,
		newAPIClient,
		newGitHub,
		newConfig,
		newE2B,
		newRegistry,
		newSandboxImage,
		newSandboxd,
		newKeepAlive,
		// Each workflow's activities; wire fills their fields from the providers above.
		wire.Struct(new(bootstrapsandbox.Activities), "*"),
		wire.Struct(new(keepsandboxalive.Activities), "*"),
		newWorker,
		wire.Struct(new(Dependencies), "*"),
	)
	return Dependencies{}, nil, nil
}

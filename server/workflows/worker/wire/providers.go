// Package wire builds the worker's dependencies. Regenerate wire_gen.go with `go tool wire ./wire`.
package wire

import (
	"fmt"
	"net/http"
	"os"
	"time"

	temporal "go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"

	"github.com/qualanwoodard/goop/api-server/client"
	"github.com/qualanwoodard/goop/e2b"
	"github.com/qualanwoodard/goop/secrets"
	"github.com/qualanwoodard/goop/workflows"
	"github.com/qualanwoodard/goop/workflows/worker/internal/bootstrapsandbox"
	"github.com/qualanwoodard/goop/workflows/worker/internal/config"
	"github.com/qualanwoodard/goop/workflows/worker/internal/githubapp"
	"github.com/qualanwoodard/goop/workflows/worker/internal/keepsandboxalive"
)

// Dependencies holds the initialized dependencies used by the application.
type Dependencies struct {
	Worker worker.Worker
}

// newClient connects to Temporal at config.yml's temporal.address.
func newClient(cfg config.Config) (temporal.Client, func(), error) {
	// shortcut: the default namespace; add temporal.namespace to config.yml when one is needed.
	c, err := temporal.Dial(temporal.Options{HostPort: cfg.Temporal.Address})
	if err != nil {
		return nil, nil, err
	}
	return c, c.Close, nil
}

// newAPIClient calls the API server at config.yml's api.url.
func newAPIClient(cfg config.Config) *client.Client {
	return client.New(cfg.API.URL, &http.Client{Timeout: 30 * time.Second})
}

// newGitHub makes the GitHub App from the local secrets: GITHUB_APP_CLIENT_ID in
// local.json and the App's private key beside it.
func newGitHub() (*githubapp.App, error) {
	// shortcut: always the local secrets, relative to server/workflows/worker; choose the secret-manager Store
	// (or sign with a KMS key, so the worker never holds it) when deployed.
	store, err := secrets.Open("../../../secrets/files/local.json", secrets.Worker)
	if err != nil {
		return nil, err
	}
	clientID, err := store.Get(secrets.GitHubAppClientID)
	if err != nil {
		return nil, err
	}
	key, err := store.File(secrets.GitHubAppPrivateKeyPEM)
	if err != nil {
		return nil, err
	}
	return githubapp.New(clientID, key, "https://api.github.com/")
}

func newConfig() (config.Config, error) {
	// shortcut: always the local secrets file and paths relative to server/workflows/worker, as newGitHub.
	store, err := secrets.Open("../../../secrets/files/local.json", secrets.Worker)
	if err != nil {
		return config.Config{}, err
	}
	return config.Load("../deploy/config.yml", store.Get)
}

func newE2B(c config.Config) *e2b.Client {
	// No client Timeout: it would also cut off long Execs. Activity contexts carry the deadlines.
	return e2b.New(c.E2B.APIURL, c.E2B.SandboxDomain, c.E2B.APIKey, &http.Client{})
}

func newRegistry(c config.Config) config.Registry {
	return c.Registry
}

// newSandboxd checks the agent binary is there, so a missing one stops the worker at start
// instead of failing every bootstrap.
func newSandboxd(c config.Config) (config.Sandboxd, error) {
	if _, err := os.Stat(c.Sandboxd.Path); err != nil {
		return config.Sandboxd{}, fmt.Errorf("sandboxd binary: %w (build it with make -C server/workflows/deploy sandboxd)", err)
	}
	if _, err := os.Stat(c.Sandboxd.ACPDPath); err != nil {
		return config.Sandboxd{}, fmt.Errorf("acpd bundle: %w (build it with make -C server/workflows/deploy sandboxd)", err)
	}
	return c.Sandboxd, nil
}

func newSandboxImage(c config.Config) config.SandboxImage {
	return c.SandboxImage
}

func newKeepAlive(c config.Config) config.KeepAlive {
	return c.KeepAlive
}

// newWorker registers every workflow, with its activities, on a worker for the contract's task queue.
func newWorker(c temporal.Client, ka config.KeepAlive, bootstrap *bootstrapsandbox.Activities, keepalive *keepsandboxalive.Activities) worker.Worker {
	w := worker.New(c, workflows.TaskQueue, worker.Options{})
	bootstrapsandbox.Register(w, bootstrapsandbox.Workflow{KeepAlive: ka}, bootstrap)
	keepsandboxalive.Register(w, keepsandboxalive.Workflow{KeepAlive: ka}, keepalive)
	return w
}

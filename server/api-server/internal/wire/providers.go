package wire

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/qualanwoodard/goop/api-server/internal/config"
	"github.com/qualanwoodard/goop/api-server/internal/connect"
	"github.com/qualanwoodard/goop/api-server/internal/connect/github"
	connectpg "github.com/qualanwoodard/goop/api-server/internal/connect/postgresql"
	"github.com/qualanwoodard/goop/api-server/internal/repos"
	"github.com/qualanwoodard/goop/api-server/internal/sandboxes"
	"github.com/qualanwoodard/goop/api-server/internal/server"
	"github.com/qualanwoodard/goop/api-server/internal/threads"
	"github.com/qualanwoodard/goop/api-server/internal/users"
	"github.com/qualanwoodard/goop/e2b"
	"github.com/qualanwoodard/goop/secrets"
	"github.com/qualanwoodard/goop/workflows"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"go.temporal.io/sdk/client"
)

// Dependencies holds the initialized dependencies used by the application.
type Dependencies struct {
	Server *server.Server
}

func newHTTPClient() *http.Client {
	return &http.Client{}
}

func newConfig() (config.Config, error) {
	// shortcut: always the local secrets file, choose the secret-manager Store here when production has one.
	store, err := secrets.Open("../../secrets/files/local.json", secrets.APIServer)
	if err != nil {
		return config.Config{}, err
	}
	// shortcut: paths are relative to the working directory (api-server/), make them flags when the binary runs elsewhere.
	return config.Load("deploy/config.yml", store.Get)
}

// newSandboxes builds the sandbox routes; their links start at api.public_url, and they resume
// stopped sandboxes through E2B.
func newSandboxes(store sandboxes.Store, wf sandboxes.Workflows, c config.Config) (sandboxes.Handler, error) {
	if c.API.PublicURL == "" {
		return sandboxes.Handler{}, errors.New("config.yml: api.public_url must be set")
	}
	if c.E2B.APIURL == "" || c.E2B.APIKey == "" || c.E2B.SandboxDomain == "" || c.Sandboxes.ResumeTimeout <= 0 {
		return sandboxes.Handler{}, errors.New("config.yml: e2b.api_url, api_key and sandbox_domain, and sandboxes.resume_timeout, must be set")
	}
	e := e2b.New(c.E2B.APIURL, c.E2B.SandboxDomain, c.E2B.APIKey, nil)
	return sandboxes.New(store, wf, e, c.Sandboxes.ResumeTimeout, c.API.PublicURL), nil
}

// newDB opens the PostgreSQL connection pool. It does not check the database is reachable:
// pgxpool connects on first use.
func newDB(c config.Config) (*pgxpool.Pool, error) {
	if c.Postgres.URL == "" {
		return nil, errors.New("config.yml: postgres.url must be set")
	}
	// shortcut: the schema (sandboxes/postgres/migrations) is not applied here; apply it by hand until something runs it.
	return pgxpool.New(context.Background(), c.Postgres.URL)
}

// newUsers returns the middleware that says who each request is from: for now always the mock
// user, whose row it makes sure exists, since sandboxes refer to it.
func newUsers(db *pgxpool.Pool) (users.Middleware, error) {
	_, err := db.Exec(context.Background(), `INSERT INTO users (id) VALUES ($1) ON CONFLICT DO NOTHING`, users.MockID)
	if err != nil {
		return nil, fmt.Errorf("the mock user: %w", err)
	}
	return users.Mock, nil
}

// newWorkflows connects to Temporal and returns the client that starts Goop's workflows. Dial
// checks that Temporal answers, so the server does not start without it.
func newWorkflows(c config.Config) (*workflows.Client, func(), error) {
	if c.Temporal.Address == "" {
		return nil, nil, errors.New("config.yml: temporal.address must be set")
	}
	// shortcut: the default namespace and no credentials; add them to the config for Temporal Cloud.
	temporal, err := client.Dial(client.Options{HostPort: c.Temporal.Address})
	if err != nil {
		return nil, nil, fmt.Errorf("temporal at %s: %w", c.Temporal.Address, err)
	}
	return workflows.NewClient(temporal), temporal.Close, nil
}

// newSQLDB is the same pool as database/sql sees it, for the stores written against that.
func newSQLDB(pool *pgxpool.Pool) *sql.DB {
	return stdlib.OpenDBFromPool(pool)
}

func newGitHub(client *http.Client, c config.Config) (*github.Service, error) {
	g := c.GitHub
	if g.URL == "" || g.APIURL == "" || g.ClientID == "" || g.ClientSecret == "" || g.CallbackURL == "" {
		return nil, errors.New("config.yml: github.url, api_url, client_id, client_secret and callback_url must be set")
	}
	return github.New(client, github.Config{
		URL: g.URL, APIURL: g.APIURL, ClientID: g.ClientID, ClientSecret: g.ClientSecret, CallbackURL: g.CallbackURL,
	}), nil
}

// newConnect builds the connect routes with GitHub as their one service.
func newConnect(gh *github.Service, db *sql.DB, c config.Config) (*connect.Handler, error) {
	key, err := base64.StdEncoding.DecodeString(c.Connect.EncryptionKey)
	if err != nil {
		return nil, fmt.Errorf("config.yml: connect.encryption_key: %w", err)
	}
	store, err := connectpg.New(db, key)
	if err != nil {
		return nil, err
	}
	services := map[string]connect.Service{"github": gh}
	return connect.New(services, store, strings.HasPrefix(c.GitHub.CallbackURL, "https://")), nil
}

// newRepos lists repositories as the session's GitHub user.
func newRepos(conn *connect.Handler, gh *github.Service) repos.Handler {
	return repos.New(func(ctx context.Context, session string) ([]string, error) {
		token, err := conn.Token(ctx, session, "github")
		if err != nil {
			return nil, err
		}
		return gh.ListRepos(ctx, token)
	})
}

func newThreads(store threads.Store) threads.Handler {
	return threads.New(store, threads.Investigate())
}

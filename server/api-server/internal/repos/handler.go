// Package repos lists the GitHub repositories a user can start work on.
package repos

import (
	"context"
	"errors"
	"log/slog"

	"github.com/danielgtaylor/huma/v2"

	"github.com/qualanwoodard/goop/api-server/client/apiv1"
	"github.com/qualanwoodard/goop/api-server/internal/connect"
	"github.com/qualanwoodard/goop/api-server/internal/route"
)

// List returns, as owner/name, the repositories the session's GitHub user can reach through
// Goop's GitHub App, or connect.ErrNotConnected when they have not signed in to GitHub.
type List func(ctx context.Context, session string) ([]string, error)

type Handler struct {
	list List
}

func New(list List) Handler {
	return Handler{list: list}
}

func (h Handler) Register(api huma.API) {
	route.Register(api, apiv1.ListRepos, h.handleList)
}

func (h Handler) handleList(ctx context.Context, in *apiv1.RepoListInput) (*apiv1.RepoListOutput, error) {
	found, err := h.list(ctx, connect.SessionKey(in.Session))
	if errors.Is(err, connect.ErrNotConnected) {
		return nil, huma.Error401Unauthorized("connect GitHub first")
	}
	if err != nil {
		slog.ErrorContext(ctx, "repos: listing failed", "error", err)
		return nil, huma.Error502BadGateway("GitHub could not be reached")
	}
	return &apiv1.RepoListOutput{Body: apiv1.RepoListResponse{Repos: found}}, nil
}

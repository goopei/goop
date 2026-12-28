package sandboxes

import (
	"context"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/qualanwoodard/goop/api-server/client/apiv1"
	"github.com/qualanwoodard/goop/api-server/internal/users"
)

// handleCreate makes a new sandbox every time; to use one again, callers keep its id. Only a
// repeated Idempotency-Key returns the sandbox made before, and then sees that it is coming up:
// it resumes one that paused and starts again one that failed.
func (h Handler) handleCreate(ctx context.Context, in *apiv1.SandboxCreateInput) (*apiv1.SandboxCreateOutput, error) {
	user, ok := users.FromContext(ctx)
	if !ok {
		return nil, huma.Error401Unauthorized("sign in to create a sandbox")
	}
	ws, err := h.store.GetByIdempotencyKey(ctx, in.IdempotencyKey)
	if in.IdempotencyKey == "" || err == ErrNotFound {
		if err := validateRepo(&in.Body); err != nil {
			return nil, err
		}
		ws, err = h.store.Create(ctx, user.ID, Spec{
			Repo:           in.Body.Repo,
			Ref:            strings.TrimSpace(in.Body.Ref),
			IdempotencyKey: in.IdempotencyKey,
		})
	}
	if err != nil {
		return nil, err
	}

	running, err := h.up(ctx, ws)
	if err != nil {
		return nil, err
	}
	if !running {
		// Safe to repeat: it starts nothing while a bootstrap runs, and starts again after one failed.
		if err := h.workflows.StartBootstrapSandbox(ctx, ws.ID); err != nil {
			return nil, err
		}
	}
	return &apiv1.SandboxCreateOutput{Body: h.sandboxToResponse(ws)}, nil
}

// TODO: implement
func validateRepo(req *apiv1.SandboxCreateRequest) error {
	req.Repo = strings.TrimSpace(req.Repo)
	req.Repo = strings.ToLower(req.Repo)
	return nil
}

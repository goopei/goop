package threads

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/qualanwoodard/goop/api-server/client/apiv1"
	"github.com/qualanwoodard/goop/api-server/internal/users"
)

func (h Handler) handleGet(ctx context.Context, in *apiv1.ThreadGetInput) (*apiv1.ThreadGetOutput, error) {
	user, ok := users.FromContext(ctx)
	if !ok {
		return nil, huma.Error401Unauthorized("sign in to see a thread")
	}
	t, err := h.store.Get(ctx, user.ID, in.ID)
	if err == ErrNotFound {
		return nil, huma.Error404NotFound("thread not found")
	} else if err != nil {
		return nil, err
	}
	out, err := threadToResponse(t)
	if err != nil {
		return nil, err
	}
	return &apiv1.ThreadGetOutput{Body: out}, nil
}

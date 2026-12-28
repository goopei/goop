package sandboxes

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/qualanwoodard/goop/api-server/client/apiv1"
)

func (h Handler) handleGet(ctx context.Context, in *apiv1.SandboxGetInput) (*apiv1.SandboxGetOutput, error) {
	ws, err := h.store.Get(ctx, in.ID)
	if err != nil {
		if err == ErrNotFound {
			return nil, huma.Error404NotFound("sandbox not found")
		} else {
			return nil, err
		}
	}

	return &apiv1.SandboxGetOutput{
		Body: h.sandboxToResponse(ws),
	}, nil
}

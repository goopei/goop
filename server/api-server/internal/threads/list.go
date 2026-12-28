package threads

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/qualanwoodard/goop/api-server/client/apiv1"
	"github.com/qualanwoodard/goop/api-server/internal/users"
)

func (h Handler) handleList(ctx context.Context, _ *apiv1.ThreadListInput) (*apiv1.ThreadListOutput, error) {
	user, ok := users.FromContext(ctx)
	if !ok {
		return nil, huma.Error401Unauthorized("sign in to see your threads")
	}
	ts, err := h.store.List(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	// Never nil, so an empty list is [] in JSON.
	out := apiv1.ThreadListResponse{Threads: make([]apiv1.ThreadGetResponse, len(ts))}
	for i, t := range ts {
		if out.Threads[i], err = threadToResponse(t); err != nil {
			return nil, err
		}
	}
	return &apiv1.ThreadListOutput{Body: out}, nil
}

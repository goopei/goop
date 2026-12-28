package threads

import (
	"context"
	"encoding/json"

	"github.com/danielgtaylor/huma/v2"

	"github.com/qualanwoodard/goop/api-server/client/apiv1"
	"github.com/qualanwoodard/goop/api-server/internal/users"
)

// handleCreate stores a thread whose inputs are complete: a thread never exists half-specified.
func (h Handler) handleCreate(ctx context.Context, in *apiv1.ThreadCreateInput) (*apiv1.ThreadCreateOutput, error) {
	user, ok := users.FromContext(ctx)
	if !ok {
		return nil, huma.Error401Unauthorized("sign in to start a thread")
	}
	kind, ok := h.kinds[in.Body.Kind]
	if !ok {
		return nil, huma.Error422UnprocessableEntity("unknown kind: " + in.Body.Kind)
	}
	data, err := json.Marshal(in.Body.Inputs)
	if err != nil {
		return nil, err
	}
	if err := validate(kind.Inputs, data); err != nil {
		return nil, huma.Error422UnprocessableEntity("inputs do not match what "+kind.Name+" needs", err)
	}
	t, err := h.store.Create(ctx, user.ID, kind.Name, kind.Title(data), data)
	if err != nil {
		return nil, err
	}
	out, err := threadToResponse(t)
	if err != nil {
		return nil, err
	}
	return &apiv1.ThreadCreateOutput{Body: out}, nil
}

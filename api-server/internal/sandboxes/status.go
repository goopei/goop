package sandboxes

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/qualanwoodard/goop/api-server/client/apiv1"
)

// TODO: authenticate the caller as the bootstrap workflow. Until then anyone can point a
// sandbox's editor link at any https URL.
func (h Handler) handleSetStatus(ctx context.Context, in *apiv1.SandboxSetStatusInput) (*apiv1.SandboxSetStatusOutput, error) {
	if s := in.Body; s.Phase == apiv1.PhaseReady && (s.VSCode == nil || s.Terminal == nil || s.Agent == nil || s.E2BSandboxID == "") {
		return nil, huma.Error422UnprocessableEntity("a ready sandbox needs e2b_sandbox_id, vscode, terminal and agent")
	}
	if err := h.store.SetStatus(ctx, in.ID, in.Body); err != nil {
		if err == ErrNotFound {
			return nil, huma.Error404NotFound("sandbox not found")
		}
		return nil, err
	}
	return &apiv1.SandboxSetStatusOutput{}, nil
}

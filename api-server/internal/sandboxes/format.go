package sandboxes

import "github.com/qualanwoodard/goop/api-server/client/apiv1"

func (h Handler) sandboxToResponse(ws Sandbox) apiv1.SandboxGetResponse {
	link := h.publicURL + "/sandboxes/" + ws.ID
	return apiv1.SandboxGetResponse{
		ID:          ws.ID,
		Repo:        ws.Spec.Repo,
		Ref:         ws.Spec.Ref,
		Message:     ws.Status.Message,
		VSCodeURL:   link + "/vscode",
		TerminalURL: link + "/terminal",
		AgentURL:    link + "/agent",
	}
}

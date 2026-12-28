package sandboxes

import (
	"context"
	"html/template"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/qualanwoodard/goop/api-server/client/apiv1"
)

type vscodeInput struct {
	ID string `path:"id"`
}

// vscodeOutput is either a redirect to the editor or a page about the sandbox.
type vscodeOutput struct {
	Status       int
	Location     string `header:"Location"`
	ContentType  string `header:"Content-Type"`
	CacheControl string `header:"Cache-Control"`
	Body         []byte
}

// waitPage reloads itself until the sandbox is ready, then the reload redirects into the editor.
var waitPage = template.Must(template.New("wait").Parse(`<!doctype html>
<html><head><meta charset="utf-8"><title>Goop sandbox</title>
{{if not .Failed}}<meta http-equiv="refresh" content="2">{{end}}
<style>body{font:16px system-ui,sans-serif;display:grid;place-items:center;height:100vh;margin:0;background:#111;color:#eee}</style>
</head><body><p>{{if .Failed}}The sandbox failed to start: {{.Message}}{{else}}Starting your sandbox…{{with .Message}} {{.}}{{end}}{{end}}</p></body></html>
`))

// handleVSCode is the link GetSandbox hands out as vscode_url, so it works before the sandbox
// exists and after it paused.
func (h Handler) handleVSCode(ctx context.Context, in *vscodeInput) (*vscodeOutput, error) {
	ws, err := h.store.Get(ctx, in.ID)
	if err == ErrNotFound {
		return nil, huma.Error404NotFound("sandbox not found")
	} else if err != nil {
		return nil, err
	}
	// no-store: the waiting page must not be served stale, nor the redirect outlive a new sandbox.
	out := &vscodeOutput{CacheControl: "no-store"}
	running, err := h.up(ctx, ws)
	if err != nil {
		return nil, err
	}
	if running && ws.Status.VSCode != nil {
		out.Status = http.StatusFound
		out.Location = ws.Status.VSCode.URL
		return out, nil
	}
	var page strings.Builder
	if err := waitPage.Execute(&page, map[string]any{"Failed": ws.Status.Phase == apiv1.PhaseFailed, "Message": ws.Status.Message}); err != nil {
		return nil, err
	}
	out.Status = http.StatusOK
	out.ContentType = "text/html; charset=utf-8"
	out.Body = []byte(page.String())
	return out, nil
}

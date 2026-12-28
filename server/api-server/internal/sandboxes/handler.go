package sandboxes

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/qualanwoodard/goop/api-server/client/apiv1"
	"github.com/qualanwoodard/goop/api-server/internal/route"
)

type Store interface {
	Create(ctx context.Context, userID string, spec Spec) (Sandbox, error)
	Get(ctx context.Context, id string) (Sandbox, error)
	GetByIdempotencyKey(ctx context.Context, key string) (Sandbox, error)
	// SetStatus returns ErrNotFound when there is no sandbox id.
	SetStatus(ctx context.Context, id string, status apiv1.SandboxStatus) error
}

type Workflows interface {
	StartBootstrapSandbox(ctx context.Context, sandbox string) error
}

// E2B is the part of E2B's API (e2b.Client) the routes use.
type E2B interface {
	// ConnectSandbox resumes a paused sandbox and keeps it running for at least d.
	ConnectSandbox(ctx context.Context, sandboxID string, d time.Duration) error
}

type Handler struct {
	store     Store
	workflows Workflows
	e2b       E2B
	// resumeTimeout is how long a sandbox opened again waits for someone to connect.
	resumeTimeout time.Duration
	// publicURL is the API's root as browsers reach it, with no trailing slash.
	publicURL string
}

func New(store Store, workflows Workflows, e2b E2B, resumeTimeout time.Duration, publicURL string) Handler {
	return Handler{
		store:         store,
		workflows:     workflows,
		e2b:           e2b,
		resumeTimeout: resumeTimeout,
		publicURL:     strings.TrimSuffix(publicURL, "/"),
	}
}

// up reports whether the sandbox is running, first resuming it if E2B paused it. A sandbox still
// starting, or that failed to start, is not running. One that was ready and cannot be resumed is
// an error, E2B having deleted it included: that should never happen, so nothing rebuilds it.
func (h Handler) up(ctx context.Context, ws Sandbox) (bool, error) {
	if ws.Status.Phase != apiv1.PhaseReady {
		return false, nil
	}
	if err := h.e2b.ConnectSandbox(ctx, ws.Status.E2BSandboxID, h.resumeTimeout); err != nil {
		err = fmt.Errorf("sandbox %s (E2B sandbox %q) is ready but cannot be resumed: %w", ws.ID, ws.Status.E2BSandboxID, err)
		log.Print(err)
		return false, huma.Error500InternalServerError(err.Error())
	}
	return true, nil
}

// notUp is the answer for a sandbox that cannot be opened yet: 503, ask again, or 409 once it has
// failed to start.
func notUp(status apiv1.SandboxStatus) error {
	if status.Phase == apiv1.PhaseFailed {
		return huma.Error409Conflict("the sandbox failed to start: " + status.Message)
	}
	detail := status.Message
	if detail == "" {
		detail = "Starting the sandbox…"
	}
	return huma.ErrorWithHeaders(huma.Error503ServiceUnavailable(detail), http.Header{"Retry-After": {"2"}})
}

func (h Handler) handleTerminal(ctx context.Context, in *apiv1.SandboxGetInput) (*apiv1.SandboxTerminalOutput, error) {
	ws, err := h.store.Get(ctx, in.ID)
	if err == ErrNotFound {
		return nil, huma.Error404NotFound("sandbox not found")
	} else if err != nil {
		return nil, err
	}
	running, err := h.up(ctx, ws)
	if err != nil {
		return nil, err
	}
	if !running || ws.Status.Terminal == nil {
		return nil, notUp(ws.Status)
	}
	return &apiv1.SandboxTerminalOutput{Body: apiv1.SandboxTerminalResponse{URL: ws.Status.Terminal.URL}}, nil
}

func (h Handler) handleAgent(ctx context.Context, in *apiv1.SandboxGetInput) (*apiv1.SandboxAgentOutput, error) {
	ws, err := h.store.Get(ctx, in.ID)
	if err == ErrNotFound {
		return nil, huma.Error404NotFound("sandbox not found")
	} else if err != nil {
		return nil, err
	}
	running, err := h.up(ctx, ws)
	if err != nil {
		return nil, err
	}
	if !running || ws.Status.Agent == nil {
		return nil, notUp(ws.Status)
	}
	return &apiv1.SandboxAgentOutput{Body: apiv1.SandboxAgentResponse{URL: ws.Status.Agent.URL, Dir: ws.Status.Agent.Dir}}, nil
}

func (h Handler) Register(api huma.API) {
	route.Register(api, apiv1.CreateSandbox, h.handleCreate)
	route.Register(api, apiv1.GetSandbox, h.handleGet)
	route.Register(api, apiv1.OpenSandboxTerminal, h.handleTerminal)
	route.Register(api, apiv1.OpenSandboxAgent, h.handleAgent)
	route.Register(api, apiv1.SetSandboxStatus, h.handleSetStatus)
	// A page for browsers, not part of the Go client's contract.
	huma.Register(api, huma.Operation{OperationID: "open-sandbox-vscode", Method: http.MethodGet, Path: "/sandboxes/{id}/vscode"}, h.handleVSCode)
}

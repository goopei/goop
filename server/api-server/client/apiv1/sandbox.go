// Package apiv1 is the v1 API's contract: each route's Operation and its request and response types.
package apiv1

import "net/http"

var (
	CreateSandbox = Operation[SandboxCreateInput, SandboxCreateOutput]{ID: "create-sandbox", Method: http.MethodPost, Path: "/sandboxes"}
	GetSandbox    = Operation[SandboxGetInput, SandboxGetOutput]{ID: "get-sandbox", Method: http.MethodGet, Path: "/sandboxes/{id}"}
	// SetSandboxStatus records how far the sandbox has come up. The bootstrap workflow calls it.
	// OpenSandboxTerminal is the link GetSandbox hands out as terminal_url.
	OpenSandboxTerminal = Operation[SandboxGetInput, SandboxTerminalOutput]{ID: "open-sandbox-terminal", Method: http.MethodGet, Path: "/sandboxes/{id}/terminal"}
	// OpenSandboxAgent is the link GetSandbox hands out as agent_url.
	OpenSandboxAgent = Operation[SandboxGetInput, SandboxAgentOutput]{ID: "open-sandbox-agent", Method: http.MethodGet, Path: "/sandboxes/{id}/agent"}
	SetSandboxStatus = Operation[SandboxSetStatusInput, SandboxSetStatusOutput]{ID: "set-sandbox-status", Method: http.MethodPut, Path: "/sandboxes/{id}/status"}
)

// A sandbox's phases. A sandbox with no status yet is starting.
const (
	PhaseStarting = "starting"
	PhaseReady    = "ready"
	PhaseFailed   = "failed"
)

type SandboxCreateInput struct {
	IdempotencyKey string `header:"Idempotency-Key"`
	Body    SandboxCreateRequest
}

type SandboxCreateRequest struct {
	Repo string `json:"repo"`
	// Ref is the branch, tag or commit to check out; empty means the repo's default branch.
	Ref string `json:"ref,omitempty"`
}

type SandboxCreateOutput struct {
	Body SandboxGetResponse
}

type SandboxGetInput struct {
	ID string `path:"id"`
}

type SandboxGetOutput struct {
	Body SandboxGetResponse
}

type SandboxGetResponse struct {
	ID   string `json:"id"`
	Repo string `json:"repo,omitempty"`
	Ref  string `json:"ref,omitempty"`
	// Message says what the sandbox is doing, or why it failed: words for people, not for code.
	// How far along the sandbox is, is not part of the response: open the links below instead.
	Message string `json:"message,omitempty"`
	// VSCodeURL opens VS Code for the browser in the sandbox. It always works: it resumes a
	// sandbox that paused, and shows a page that waits until the editor is up.
	VSCodeURL string `json:"vscode_url" format:"uri"`
	// TerminalURL is OpenSandboxTerminal for this sandbox.
	TerminalURL string `json:"terminal_url" format:"uri"`
	// AgentURL is OpenSandboxAgent for this sandbox.
	AgentURL string `json:"agent_url" format:"uri"`
}

type SandboxTerminalOutput struct {
	Body SandboxTerminalResponse
}

// SandboxTerminalResponse is where to open a shell in the sandbox right now. Asking resumes a
// sandbox that paused. While the sandbox is not up the answer is instead 503 with Retry-After
// (ask again), or 409 when it failed to start; the error's detail says what is happening.
type SandboxTerminalResponse struct {
	// URL is a WebSocket; sandbox/sandboxd/internal/terminal says what it carries. Browsers cannot be
	// redirected to a WebSocket, so it comes in the body. Ask again rather than keeping it.
	URL string `json:"url" format:"uri"`
}

type SandboxAgentOutput struct {
	Body SandboxAgentResponse
}

// SandboxAgentResponse is where to talk to the sandbox's coding agent right now. Asking resumes a
// sandbox that paused. While the sandbox is not up the answer is instead 503 with Retry-After
// (ask again), or 409 when it failed to start; the error's detail says what is happening.
type SandboxAgentResponse struct {
	// URL is a WebSocket carrying ACP (the Agent Client Protocol), served by acpd. The agent and
	// its sessions outlive the connection. Ask again rather than keeping it.
	URL string `json:"url" format:"uri"`
	// Dir is the directory the agent should work in: the repository's clone.
	Dir string `json:"dir"`
}

type SandboxSetStatusInput struct {
	ID   string `path:"id"`
	Body SandboxStatus
}

type SandboxStatus struct {
	Phase   string `json:"phase" enum:"starting,ready,failed"`
	Message string `json:"message,omitempty"`
	// E2BSandboxID is E2B's id for the sandbox, set once it is ready; the API resumes it by this.
	// A sandbox E2B paused for being idle stays ready.
	E2BSandboxID string `json:"e2b_sandbox_id,omitempty"`
	// VSCode is set once the editor answers.
	VSCode *VSCode `json:"vscode,omitempty"`
	// Terminal is set once sandboxd serves shells.
	Terminal *Terminal `json:"terminal,omitempty"`
	// Agent is set once acpd serves ACP.
	Agent *Agent `json:"agent,omitempty"`
}

// VSCode is where browsers open the sandbox's openvscode-server.
type VSCode struct {
	URL string `json:"url" format:"uri" pattern:"^https?://"`
}

// Terminal is where browsers open a shell in the sandbox, over WebSocket.
type Terminal struct {
	URL string `json:"url" format:"uri" pattern:"^wss?://"`
}

// Agent is where clients reach the sandbox's coding agent, over ACP on a WebSocket.
type Agent struct {
	URL string `json:"url" format:"uri" pattern:"^wss?://"`
	// Dir is the absolute path, in the sandbox, of the directory the agent works in.
	Dir string `json:"dir" pattern:"^/"`
}

type SandboxSetStatusOutput struct{}

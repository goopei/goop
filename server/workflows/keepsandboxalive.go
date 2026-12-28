package workflows

// KeepSandboxAlive extends a sandbox's E2B timeout while anyone is connected to it, and ends once
// the sandbox is gone. BootstrapSandbox starts it when the sandbox is ready.
const KeepSandboxAlive = "KeepSandboxAlive"

type KeepSandboxAliveInput struct {
	// SandboxID is E2B's id for the sandbox.
	SandboxID string `json:"sandbox_id"`
	// Sandboxd is the agent's absolute path in the sandbox.
	Sandboxd string `json:"sandboxd"`
}

package workflows

const BootstrapSandbox = "BootstrapSandbox"

type BootstrapSandboxInput struct {
	// Sandbox is our id for the sandbox; the workflow loads the rest itself.
	Sandbox string `json:"sandbox"`
}

type BootstrapSandboxOutput struct {
	SandboxID string
}

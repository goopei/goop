package workflows

import (
	"context"

	enumspb "go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/client"
)

// Client starts Goop's workflows. It wraps a Temporal client with the contract's names, task
// queue and workflow ids, so callers never spell those out themselves. Dial the Temporal client
// with client.Dial and close it when done; Client does not own it.
type Client struct {
	temporal client.Client
}

func NewClient(temporal client.Client) *Client {
	return &Client{temporal: temporal}
}

// StartBootstrapSandbox starts bringing the sandbox up, and returns once Temporal has
// recorded the start, not when the sandbox is up. It is safe to repeat: while a bootstrap of the
// sandbox runs or after one succeeded, it starts nothing new; after one failed, it starts again.
func (c *Client) StartBootstrapSandbox(ctx context.Context, sandbox string) error {
	_, err := c.temporal.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID:                       "bootstrap-" + sandbox,
		TaskQueue:                TaskQueue,
		WorkflowIDConflictPolicy: enumspb.WORKFLOW_ID_CONFLICT_POLICY_USE_EXISTING,
		WorkflowIDReusePolicy:    enumspb.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE_FAILED_ONLY,
	}, BootstrapSandbox, BootstrapSandboxInput{Sandbox: sandbox})
	return err
}

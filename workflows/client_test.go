package workflows_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	enumspb "go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/mocks"

	"github.com/qualanwoodard/goop/workflows"
)

func TestStartBootstrapSandbox(t *testing.T) {
	temporal := &mocks.Client{}
	want := client.StartWorkflowOptions{
		ID:                       "bootstrap-ws1",
		TaskQueue:                workflows.TaskQueue,
		WorkflowIDConflictPolicy: enumspb.WORKFLOW_ID_CONFLICT_POLICY_USE_EXISTING,
		WorkflowIDReusePolicy:    enumspb.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE_FAILED_ONLY,
	}
	temporal.On("ExecuteWorkflow", mock.Anything, want, workflows.BootstrapSandbox, workflows.BootstrapSandboxInput{Sandbox: "ws1"}).
		Return(&mocks.WorkflowRun{}, nil).Once()

	assert.NoError(t, workflows.NewClient(temporal).StartBootstrapSandbox(context.Background(), "ws1"))
	temporal.AssertExpectations(t)
}

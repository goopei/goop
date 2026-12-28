package keepsandboxalive

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"

	"github.com/qualanwoodard/goop/e2b"
	"github.com/qualanwoodard/goop/workflows"
	"github.com/qualanwoodard/goop/workflows/worker/internal/config"
)

var in = workflows.KeepSandboxAliveInput{SandboxID: "sb1", Sandboxd: "/home/user/.goop/bin/sandboxd"}

var testWorkflow = Workflow{KeepAlive: config.KeepAlive{Interval: time.Minute, Extension: 5 * time.Minute}}

// The first extension is unconditional; later ones depend on connections; a gone sandbox ends it,
// and a failed check does not.
func TestWorkflowEndsWhenSandboxIsGone(t *testing.T) {
	var s testsuite.WorkflowTestSuite
	env := s.NewTestWorkflowEnvironment()
	a := &Activities{}
	env.RegisterActivity(a)
	env.OnActivity(a.Extend, mock.Anything, in, false).Return(true, nil).Once()
	env.OnActivity(a.Extend, mock.Anything, in, true).Return(true, nil).Once()
	env.OnActivity(a.Extend, mock.Anything, in, true).Return(false, errors.New("envd unreachable")).Times(3) // with its retries
	env.OnActivity(a.Extend, mock.Anything, in, true).Return(false, nil).Once()

	env.ExecuteWorkflow(testWorkflow.Run, in)
	if err := env.GetWorkflowError(); err != nil {
		t.Fatal(err)
	}
	env.AssertExpectations(t)
}

// A sandbox in use for a whole run continues as new, so history stays bounded.
func TestWorkflowContinuesAsNew(t *testing.T) {
	var s testsuite.WorkflowTestSuite
	env := s.NewTestWorkflowEnvironment()
	a := &Activities{}
	env.RegisterActivity(a)
	env.OnActivity(a.Extend, mock.Anything, in, mock.Anything).Return(true, nil).Times(checksPerRun)

	env.ExecuteWorkflow(testWorkflow.Run, in)
	if !workflow.IsContinueAsNewError(env.GetWorkflowError()) {
		t.Fatalf("got %v, want continue-as-new", env.GetWorkflowError())
	}
	env.AssertExpectations(t)
}

func TestExtend(t *testing.T) {
	var timeouts []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /sandboxes/sb1":
			w.Write([]byte(`{"sandboxID":"sb1","envdAccessToken":"tok"}`))
		case "POST /sandboxes/sb1/timeout":
			timeouts = append(timeouts, r.URL.Path)
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	a := &Activities{E2B: e2b.New(srv.URL, "e2b.test", "k", nil), KeepAlive: testWorkflow.KeepAlive}
	ctx := context.Background()

	if alive, err := a.Extend(ctx, in, false); !alive || err != nil || len(timeouts) != 1 {
		t.Errorf("Extend = %v, %v with %d timeouts set; want true, nil, 1", alive, err, len(timeouts))
	}
	gone := workflows.KeepSandboxAliveInput{SandboxID: "gone"}
	if alive, err := a.Extend(ctx, gone, true); alive || err != nil {
		t.Errorf("Extend of a gone sandbox = %v, %v; want false, nil", alive, err)
	}
}

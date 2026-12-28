// Package keepsandboxalive is the KeepSandboxAlive workflow: it keeps a sandbox running while
// anyone is connected to it. The worker asks the sandbox (through E2B's exec API, which the worker
// can always reach) instead of the sandbox calling home, so sandboxes never need to reach Goop.
package keepsandboxalive

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"

	"github.com/qualanwoodard/goop/e2b"
	"github.com/qualanwoodard/goop/workflows"
	"github.com/qualanwoodard/goop/workflows/worker/internal/config"
)

// checksPerRun bounds one run's history (a timer and an activity per check); the workflow then
// continues as new.
const checksPerRun = 500

func Register(r worker.Registry, w Workflow, a *Activities) {
	r.RegisterWorkflowWithOptions(w.Run, workflow.RegisterOptions{Name: workflows.KeepSandboxAlive})
	r.RegisterActivity(a)
}

// Workflow holds the worker's keepalive settings. A change applies to running workflows from
// their next check; it changes only timer lengths, which replay does not compare, so it is safe.
type Workflow struct {
	KeepAlive config.KeepAlive
}

// Run extends the sandbox once, giving whoever asked for it time to connect, then every interval
// extends it again if anyone is connected. Left idle, the sandbox pauses on its own at most an
// extension after the last check that found anyone; this keeps checking, so it is here when the
// sandbox is resumed, and ends once E2B has deleted the sandbox.
func (w Workflow) Run(ctx workflow.Context, in workflows.KeepSandboxAliveInput) error {
	var a *Activities
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy:         &temporal.RetryPolicy{InitialInterval: 2 * time.Second, BackoffCoefficient: 2, MaximumAttempts: 3},
	})
	onlyIfInUse := false
	for range checksPerRun {
		var alive bool
		if err := workflow.ExecuteActivity(ctx, a.Extend, in, onlyIfInUse).Get(ctx, &alive); err != nil {
			// A missed check only lets the sandbox expire sooner; once it has, the next check ends this.
			workflow.GetLogger(ctx).Warn("keepalive check failed", "sandbox", in.SandboxID, "error", err)
		} else if !alive {
			return nil
		}
		onlyIfInUse = true
		if err := workflow.Sleep(ctx, w.KeepAlive.Interval); err != nil {
			return err
		}
	}
	return workflow.NewContinueAsNewError(ctx, workflows.KeepSandboxAlive, in)
}

type Activities struct {
	E2B       *e2b.Client
	Sandboxd  config.Sandboxd
	KeepAlive config.KeepAlive
}

// Extend pushes the sandbox's timeout out to an extension from now: always, or with onlyIfInUse
// only while anyone is connected to it. It returns false once the sandbox is gone.
func (a *Activities) Extend(ctx context.Context, in workflows.KeepSandboxAliveInput, onlyIfInUse bool) (bool, error) {
	sb, err := a.E2B.GetSandbox(ctx, in.SandboxID)
	if isNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if sb.State == e2b.StatePaused {
		// shortcut: a paused sandbox is still checked every interval, so this workflow is running
		// when the API server resumes it; end here and have the resume start it again once paused
		// sandboxes are many.
		return true, nil
	}
	if onlyIfInUse {
		s, err := a.E2B.Sandbox(sb.SandboxID, sb.EnvdAccessToken)
		if err != nil {
			return false, err
		}
		var out strings.Builder
		if _, err := s.Exec(ctx, e2b.ExecInput{Cmd: in.Sandboxd, Args: a.Sandboxd.Connections().Args(), Stdout: &out}); err != nil {
			return false, err
		}
		n, err := strconv.Atoi(strings.TrimSpace(out.String()))
		if err != nil {
			return false, fmt.Errorf("sandboxd connections printed %q: %w", out.String(), err)
		}
		if n == 0 {
			return true, nil
		}
	}
	err = a.E2B.SetSandboxTimeout(ctx, in.SandboxID, a.KeepAlive.Extension)
	if isNotFound(err) {
		return false, nil
	}
	return err == nil, err
}

func isNotFound(err error) bool {
	var e *e2b.Error
	return errors.As(err, &e) && e.StatusCode == http.StatusNotFound
}

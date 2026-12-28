package bootstrapsandbox

import (
	"errors"
	"time"

	enumspb "go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"

	"github.com/qualanwoodard/goop/api-server/client/apiv1"
	"github.com/qualanwoodard/goop/e2b"
	"github.com/qualanwoodard/goop/workflows"
	"github.com/qualanwoodard/goop/workflows/worker/internal/config"
	"github.com/qualanwoodard/goop/workflows/worker/internal/keepsandboxalive"
)

func Register(r worker.Registry, w Workflow, a *Activities) {
	r.RegisterWorkflowWithOptions(w.Run, workflow.RegisterOptions{Name: workflows.BootstrapSandbox})
	r.RegisterActivity(a)
}

// defaultRetry bounds an activity to 3 retries, 2s then 4s then 8s apart. Errors retrying can't
// fix are non-retryable and fail at once. Activity options replace each other whole, so a call
// that sets its own options must set a RetryPolicy too, or it retries forever.
var defaultRetry = &temporal.RetryPolicy{
	InitialInterval:    2 * time.Second,
	BackoffCoefficient: 2,
	MaximumAttempts:    4,
}

// Workflow holds the worker's keepalive settings, which bootstrapping uses too.
type Workflow struct {
	KeepAlive config.KeepAlive
}

// Run brings the sandbox up, recording each step in its status; a failure is recorded too.
func (w Workflow) Run(ctx workflow.Context, in workflows.BootstrapSandboxInput) (workflows.BootstrapSandboxOutput, error) {
	var a *Activities
	// Temporal requires a timeout on every activity; calls needing longer set their own.
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: time.Minute, RetryPolicy: defaultRetry})
	progress := func(msg string) error {
		return workflow.ExecuteActivity(ctx, a.SetStatus, in.Sandbox, apiv1.SandboxStatus{Phase: apiv1.PhaseStarting, Message: msg}).Get(ctx, nil)
	}
	out, err := w.bootstrap(ctx, in, progress)
	if err != nil {
		// Disconnected, so the failure is still recorded when the workflow was cancelled.
		dctx, _ := workflow.NewDisconnectedContext(ctx)
		if serr := workflow.ExecuteActivity(dctx, a.SetStatus, in.Sandbox, apiv1.SandboxStatus{Phase: apiv1.PhaseFailed, Message: failureMessage(err)}).Get(dctx, nil); serr != nil {
			workflow.GetLogger(ctx).Error("record failed status", "error", serr)
		}
	}
	return out, err
}

// keepAliveWhileBootstrapping extends the sandbox every interval, whether or not
// anyone is connected, until stop is called or this workflow ends. Tied to the workflow, it cannot
// outlive a failed or terminated bootstrap, whose sandbox then expires on its own.
func keepAliveWhileBootstrapping(ctx workflow.Context, sandboxID string, interval time.Duration) (stop func()) {
	var ka *keepsandboxalive.Activities
	ctx, stop = workflow.WithCancel(ctx)
	workflow.Go(ctx, func(ctx workflow.Context) {
		for {
			var alive bool
			err := workflow.ExecuteActivity(ctx, ka.Extend, workflows.KeepSandboxAliveInput{SandboxID: sandboxID}, false).Get(ctx, &alive)
			if ctx.Err() != nil || (err == nil && !alive) {
				return
			}
			if err != nil {
				// A missed extension is covered by the last one; the next tick tries again.
				workflow.GetLogger(ctx).Warn("extend sandbox while bootstrapping", "sandbox", sandboxID, "error", err)
			}
			if workflow.Sleep(ctx, interval) != nil {
				return
			}
		}
	})
	return stop
}

// failureMessage is what went wrong, without Temporal's activity wrapping.
func failureMessage(err error) string {
	// Activities' errors arrive as ApplicationErrors, whose Error() adds Temporal's type and retry details.
	var app *temporal.ApplicationError
	if errors.As(err, &app) {
		return app.Message()
	}
	for {
		next := errors.Unwrap(err)
		if next == nil {
			return err.Error()
		}
		err = next
	}
}

func (w Workflow) bootstrap(ctx workflow.Context, in workflows.BootstrapSandboxInput, progress func(string) error) (workflows.BootstrapSandboxOutput, error) {
	var a *Activities

	var ws apiv1.SandboxGetResponse
	if err := workflow.ExecuteActivity(ctx, a.LoadSandbox, in.Sandbox).Get(ctx, &ws); err != nil {
		return workflows.BootstrapSandboxOutput{}, err
	}

	// Every sandbox's template is built the same way, from its repo's devcontainer image or, without
	// one, the default base; see SandboxImage.
	var hasDevcontainer bool
	if ws.Repo != "" {
		if err := workflow.ExecuteActivity(ctx, a.CheckForDevcontainer, ws.Repo, ws.Ref).Get(ctx, &hasDevcontainer); err != nil {
			return workflows.BootstrapSandboxOutput{}, err
		}
	}
	var img SandboxImage
	if err := workflow.ExecuteActivity(ctx, a.FindSandboxImage, ws.Repo, ws.Ref, hasDevcontainer).Get(ctx, &img); err != nil {
		return workflows.BootstrapSandboxOutput{}, err
	}
	if !img.Exists {
		msg := "Building the sandbox image…"
		if !img.BaseExists {
			msg = "Building the devcontainer image…"
		}
		if err := progress(msg); err != nil {
			return workflows.BootstrapSandboxOutput{}, err
		}
		// The build runs inside this one call (Exec blocks until it exits), so the timeout covers a slow build.
		if err := workflow.ExecuteActivity(
			workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
				StartToCloseTimeout: buildDevcontainerTimeout,
				// Builds are slow and a failing one usually fails again: 3 attempts, 30s then 60s apart.
				RetryPolicy: &temporal.RetryPolicy{
					InitialInterval:    30 * time.Second,
					BackoffCoefficient: 2,
					MaximumAttempts:    3,
				},
			}),
			a.BuildSandboxImage,
			ws.Repo,
			img,
		).Get(ctx, nil); err != nil {
			return workflows.BootstrapSandboxOutput{}, err
		}
	}

	if err := progress("Preparing the sandbox image…"); err != nil {
		return workflows.BootstrapSandboxOutput{}, err
	}
	var templateID e2b.TemplateID
	var build e2b.TemplateBuild
	if err := workflow.ExecuteActivity(ctx, a.StartBuildE2BTemplate, img.Ref).Get(ctx, &build); err != nil {
		return workflows.BootstrapSandboxOutput{}, err
	}

	// WaitBuildE2BTemplate fails while the build runs, so these retries are the polling:
	// every 10s, for up to 30 minutes in all.
	if err := workflow.ExecuteActivity(
		workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
			StartToCloseTimeout:    30 * time.Second,
			ScheduleToCloseTimeout: 30 * time.Minute,
			RetryPolicy: &temporal.RetryPolicy{
				InitialInterval:    10 * time.Second,
				BackoffCoefficient: 1,
				MaximumAttempts:    0,
			}}),
		a.WaitBuildE2BTemplate,
		build,
	).Get(ctx, &templateID); err != nil {
		return workflows.BootstrapSandboxOutput{}, err
	}

	if err := progress("Creating the sandbox…"); err != nil {
		return workflows.BootstrapSandboxOutput{}, err
	}
	var sandboxID string
	if err := workflow.ExecuteActivity(ctx, a.CreateSandbox, templateID).Get(ctx, &sandboxID); err != nil {
		return workflows.BootstrapSandboxOutput{}, err
	}
	// Until KeepSandboxAlive takes over below, keep the sandbox up however long bootstrapping takes.
	stopKeepAlive := keepAliveWhileBootstrapping(ctx, sandboxID, w.KeepAlive.Interval)

	// Installed first: every step after this runs in the sandbox through it.
	var sandboxd string
	if err := workflow.ExecuteActivity(ctx, a.InstallSandboxd, sandboxID).Get(ctx, &sandboxd); err != nil {
		return workflows.BootstrapSandboxOutput{}, err
	}

	var folder string // what the editor opens, relative to home
	if ws.Repo != "" {
		if err := progress("Cloning " + ws.Repo + "…"); err != nil {
			return workflows.BootstrapSandboxOutput{}, err
		}
		folder = repoDir
		if err := workflow.ExecuteActivity(
			workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: 10 * time.Minute, RetryPolicy: defaultRetry}),
			a.BootstrapSandbox,
			sandboxID,
			sandboxd,
			ws.Repo,
			ws.Ref,
		).Get(ctx, nil); err != nil {
			return workflows.BootstrapSandboxOutput{}, err
		}
	}

	if err := progress("Starting the editor…"); err != nil {
		return workflows.BootstrapSandboxOutput{}, err
	}
	var urls SandboxURLs
	if err := workflow.ExecuteActivity(
		// The install downloads the editor, about 70MB.
		workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: 10 * time.Minute, RetryPolicy: defaultRetry}),
		a.StartSandboxd,
		sandboxID,
		sandboxd,
		folder,
	).Get(ctx, &urls); err != nil {
		return workflows.BootstrapSandboxOutput{}, err
	}

	// Keeps the sandbox running while it is used, outliving this workflow; waits only for it to start.
	stopKeepAlive()
	keepalive := workflow.WithChildOptions(ctx, workflow.ChildWorkflowOptions{
		WorkflowID:        "keepalive-" + sandboxID,
		ParentClosePolicy: enumspb.PARENT_CLOSE_POLICY_ABANDON,
	})
	if err := workflow.ExecuteChildWorkflow(keepalive, workflows.KeepSandboxAlive, workflows.KeepSandboxAliveInput{
		SandboxID: sandboxID,
		Sandboxd:  sandboxd,
	}).GetChildWorkflowExecution().Get(ctx, nil); err != nil {
		return workflows.BootstrapSandboxOutput{}, err
	}

	if err := workflow.ExecuteActivity(ctx, a.SetStatus, ws.ID, apiv1.SandboxStatus{
		Phase:        apiv1.PhaseReady,
		E2BSandboxID: sandboxID,
		VSCode:       &apiv1.VSCode{URL: urls.VSCode},
		Terminal:     &apiv1.Terminal{URL: urls.Terminal},
		Agent:        &apiv1.Agent{URL: urls.ACP, Dir: urls.AgentDir},
	}).Get(ctx, nil); err != nil {
		return workflows.BootstrapSandboxOutput{}, err
	}

	return workflows.BootstrapSandboxOutput{SandboxID: sandboxID}, nil
}

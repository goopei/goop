package bootstrapsandbox

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"

	"github.com/qualanwoodard/goop/api-server/client/apiv1"
	"github.com/qualanwoodard/goop/e2b"
	"github.com/qualanwoodard/goop/workflows"
	"github.com/qualanwoodard/goop/workflows/worker/internal/config"
	"github.com/qualanwoodard/goop/workflows/worker/internal/keepsandboxalive"
)

// testWorkflow is the workflow with the settings deploy/config.yml has today.
var testWorkflow = Workflow{KeepAlive: config.KeepAlive{Interval: time.Minute, Extension: 5 * time.Minute}}

// The devcontainer path: build the image's template, polling until ready, then clone into the sandbox.
func TestWorkflowWithDevcontainer(t *testing.T) {
	var s testsuite.WorkflowTestSuite
	env := s.NewTestWorkflowEnvironment()
	a := &Activities{}
	env.RegisterActivity(a)
	build := e2b.TemplateBuild{TemplateID: "t1", BuildID: "b1"}

	env.OnActivity(a.LoadSandbox, mock.Anything, "ws1").Return(apiv1.SandboxGetResponse{ID: "ws1", Repo: "o/r", Ref: "main"}, nil)
	env.OnActivity(a.CheckForDevcontainer, mock.Anything, "o/r", "main").Return(true, nil)
	env.OnActivity(a.FindSandboxImage, mock.Anything, "o/r", "main", true).Return(SandboxImage{Base: "img:c", BaseExists: true, Ref: "img:c-acp", Exists: true}, nil)
	env.OnActivity(a.StartBuildE2BTemplate, mock.Anything, "img:c-acp").Return(build, nil).Once()
	env.OnActivity(a.WaitBuildE2BTemplate, mock.Anything, build).Return(e2b.TemplateID("t1"), nil).Once()
	env.OnActivity(a.CreateSandbox, mock.Anything, e2b.TemplateID("t1")).Return("sb1", nil)
	env.OnActivity(a.InstallSandboxd, mock.Anything, "sb1").Return("/home/user/.goop/bin/sandboxd", nil).Once()
	env.OnActivity(a.BootstrapSandbox, mock.Anything, "sb1", "/home/user/.goop/bin/sandboxd", "o/r", "main").Return(nil).Once()
	env.OnActivity(a.StartSandboxd, mock.Anything, "sb1", "/home/user/.goop/bin/sandboxd", "repo").Return(SandboxURLs{VSCode: "https://3000-sb1.e2b.app", Terminal: "wss://3002-sb1.e2b.app", ACP: "wss://3001-sb1.e2b.app/acp", AgentDir: "/home/user/repo"}, nil).Once()
	expectKeepAlive(env, "sb1")
	countExtends(env, "sb1")
	statuses := recordStatuses(env, a)

	env.ExecuteWorkflow(testWorkflow.Run, workflows.BootstrapSandboxInput{Sandbox: "ws1"})
	var out workflows.BootstrapSandboxOutput
	if err := env.GetWorkflowError(); err != nil {
		t.Fatal(err)
	}
	if err := env.GetWorkflowResult(&out); err != nil || out.SandboxID != "sb1" {
		t.Fatalf("got %+v, %v", out, err)
	}
	env.AssertExpectations(t)
	last := (*statuses)[len(*statuses)-1]
	if last.Phase != apiv1.PhaseReady || last.VSCode == nil || last.VSCode.URL != "https://3000-sb1.e2b.app" || last.E2BSandboxID != "sb1" || last.Terminal == nil || last.Terminal.URL != "wss://3002-sb1.e2b.app" ||
		last.Agent == nil || *last.Agent != (apiv1.Agent{URL: "wss://3001-sb1.e2b.app/acp", Dir: "/home/user/repo"}) {
		t.Errorf("last status = %+v, want ready at the sandbox's editor", last)
	}
}

// Without a repo the sandbox is built like any other, from the default base, with nothing to clone.
// Here that image is not built yet, so it is built first.
func TestWorkflowWithoutRepo(t *testing.T) {
	var s testsuite.WorkflowTestSuite
	env := s.NewTestWorkflowEnvironment()
	a := &Activities{}
	env.RegisterActivity(a)
	img := SandboxImage{Base: "base@sha256:x", BaseExists: true, Ref: "default:x-acp"}
	build := e2b.TemplateBuild{TemplateID: "t2", BuildID: "b2"}

	env.OnActivity(a.LoadSandbox, mock.Anything, "ws1").Return(apiv1.SandboxGetResponse{ID: "ws1"}, nil)
	env.OnActivity(a.FindSandboxImage, mock.Anything, "", "", false).Return(img, nil)
	env.OnActivity(a.BuildSandboxImage, mock.Anything, "", img).Return(nil).Once()
	env.OnActivity(a.StartBuildE2BTemplate, mock.Anything, "default:x-acp").Return(build, nil).Once()
	env.OnActivity(a.WaitBuildE2BTemplate, mock.Anything, build).Return(e2b.TemplateID("t2"), nil).Once()
	env.OnActivity(a.CreateSandbox, mock.Anything, e2b.TemplateID("t2")).Return("sb2", nil)
	env.OnActivity(a.InstallSandboxd, mock.Anything, "sb2").Return("/home/user/.goop/bin/sandboxd", nil).Once()
	env.OnActivity(a.StartSandboxd, mock.Anything, "sb2", "/home/user/.goop/bin/sandboxd", "").Return(SandboxURLs{VSCode: "https://3000-sb2.e2b.app", Terminal: "wss://3002-sb2.e2b.app"}, nil).Once()
	expectKeepAlive(env, "sb2")
	countExtends(env, "sb2")
	recordStatuses(env, a)

	env.ExecuteWorkflow(testWorkflow.Run, workflows.BootstrapSandboxInput{Sandbox: "ws1"})
	var out workflows.BootstrapSandboxOutput
	if err := env.GetWorkflowError(); err != nil {
		t.Fatal(err)
	}
	if err := env.GetWorkflowResult(&out); err != nil || out.SandboxID != "sb2" {
		t.Fatalf("got %+v, %v", out, err)
	}
	env.AssertExpectations(t)
}

// recordStatuses accepts every SetStatus and returns what it was sent, in order.
func recordStatuses(env *testsuite.TestWorkflowEnvironment, a *Activities) *[]apiv1.SandboxStatus {
	var got []apiv1.SandboxStatus
	env.OnActivity(a.SetStatus, mock.Anything, "ws1", mock.Anything).Return(func(_ context.Context, _ string, s apiv1.SandboxStatus) error {
		got = append(got, s)
		return nil
	})
	return &got
}

// A failed step is recorded as the sandbox's status, with the step's own error.
func TestWorkflowRecordsFailure(t *testing.T) {
	var s testsuite.WorkflowTestSuite
	env := s.NewTestWorkflowEnvironment()
	a := &Activities{}
	env.RegisterActivity(a)

	env.OnActivity(a.LoadSandbox, mock.Anything, "ws1").Return(apiv1.SandboxGetResponse{ID: "ws1"}, nil)
	expectBuiltImage(env, a, "", false)
	env.OnActivity(a.CreateSandbox, mock.Anything, e2b.TemplateID("t1")).Return("", temporal.NewNonRetryableApplicationError("out of sandboxes", "E2B", nil))
	statuses := recordStatuses(env, a)

	env.ExecuteWorkflow(testWorkflow.Run, workflows.BootstrapSandboxInput{Sandbox: "ws1"})
	if env.GetWorkflowError() == nil {
		t.Fatal("workflow succeeded, want the sandbox error")
	}
	last := (*statuses)[len(*statuses)-1]
	if last.Phase != apiv1.PhaseFailed || last.Message != "out of sandboxes" {
		t.Errorf("last status = %+v, want failed: out of sandboxes", last)
	}
}

// expectBuiltImage stubs a sandbox image for repo that is already built, whose template is t1.
func expectBuiltImage(env *testsuite.TestWorkflowEnvironment, a *Activities, repo string, hasDevcontainer bool) {
	build := e2b.TemplateBuild{TemplateID: "t1", BuildID: "b1"}
	env.OnActivity(a.FindSandboxImage, mock.Anything, repo, "", hasDevcontainer).Return(SandboxImage{Ref: "img:acp", BaseExists: true, Exists: true}, nil)
	env.OnActivity(a.StartBuildE2BTemplate, mock.Anything, "img:acp").Return(build, nil)
	env.OnActivity(a.WaitBuildE2BTemplate, mock.Anything, build).Return(e2b.TemplateID("t1"), nil)
}

// expectKeepAlive expects the workflow to start KeepSandboxAlive for sandboxID, stubbed out.
func expectKeepAlive(env *testsuite.TestWorkflowEnvironment, sandboxID string) {
	env.RegisterWorkflowWithOptions(func(workflow.Context, workflows.KeepSandboxAliveInput) error { return nil },
		workflow.RegisterOptions{Name: workflows.KeepSandboxAlive})
	env.OnWorkflow(workflows.KeepSandboxAlive, mock.Anything, workflows.KeepSandboxAliveInput{
		SandboxID: sandboxID,
		Sandboxd:  "/home/user/.goop/bin/sandboxd",
	}).Return(nil).Once()
}

// countExtends accepts every extension bootstrap makes of sandboxID while it runs, and counts them.
func countExtends(env *testsuite.TestWorkflowEnvironment, sandboxID string) *int {
	var ka *keepsandboxalive.Activities
	env.RegisterActivity(ka)
	n := new(int)
	env.OnActivity(ka.Extend, mock.Anything, workflows.KeepSandboxAliveInput{SandboxID: sandboxID}, false).
		Return(func(context.Context, workflows.KeepSandboxAliveInput, bool) (bool, error) { *n++; return true, nil })
	return n
}

// A bootstrap that runs long keeps extending its sandbox the whole time, not only once.
func TestWorkflowExtendsWhileBootstrapping(t *testing.T) {
	var s testsuite.WorkflowTestSuite
	env := s.NewTestWorkflowEnvironment()
	a := &Activities{}
	env.RegisterActivity(a)

	env.OnActivity(a.LoadSandbox, mock.Anything, "ws1").Return(apiv1.SandboxGetResponse{ID: "ws1", Repo: "o/r"}, nil)
	env.OnActivity(a.CheckForDevcontainer, mock.Anything, "o/r", "").Return(false, nil)
	expectBuiltImage(env, a, "o/r", false)
	env.OnActivity(a.CreateSandbox, mock.Anything, e2b.TemplateID("t1")).Return("sb1", nil)
	env.OnActivity(a.InstallSandboxd, mock.Anything, "sb1").Return("/home/user/.goop/bin/sandboxd", nil)
	// A slow clone: well past the sandbox's first timeout.
	env.OnActivity(a.BootstrapSandbox, mock.Anything, "sb1", "/home/user/.goop/bin/sandboxd", "o/r", "").After(9 * time.Minute).Return(nil)
	env.OnActivity(a.StartSandboxd, mock.Anything, "sb1", "/home/user/.goop/bin/sandboxd", "repo").Return(SandboxURLs{VSCode: "https://3000-sb1.e2b.app", Terminal: "wss://3002-sb1.e2b.app"}, nil)
	expectKeepAlive(env, "sb1")
	extends := countExtends(env, "sb1")
	recordStatuses(env, a)

	env.ExecuteWorkflow(testWorkflow.Run, workflows.BootstrapSandboxInput{Sandbox: "ws1"})
	if err := env.GetWorkflowError(); err != nil {
		t.Fatal(err)
	}
	// One at once, then one a minute through the 9-minute clone.
	if *extends < 9 {
		t.Errorf("extended %d times during a 9-minute bootstrap, want at least 9", *extends)
	}
	env.AssertExpectations(t)
}

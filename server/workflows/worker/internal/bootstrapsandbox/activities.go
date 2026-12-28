package bootstrapsandbox

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/google/go-github/v93/github"
	"github.com/qualanwoodard/goop/api-server/client"
	"github.com/qualanwoodard/goop/api-server/client/apiv1"
	"github.com/qualanwoodard/goop/e2b"
	sandboxdclient "github.com/qualanwoodard/goop/sandboxd/client"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"

	"github.com/qualanwoodard/goop/workflows/worker/internal/config"
	"github.com/qualanwoodard/goop/workflows/worker/internal/githubapp"
)

const (
	buildDevcontainerTimeout = 20 * time.Minute

	cloneRepoCmd = `rm -rf repo && git init -q repo && cd repo && git \
  -c http.extraHeader="Authorization: Basic $(printf 'x-access-token:%s' "$GITHUB_TOKEN" | base64 -w0)" \
  fetch -q --depth 1 "https://github.com/${REPO:?}.git" "${REF:?}" && git checkout -q FETCH_HEAD`

	hasDevcontainerCmd = `test -d .devcontainer`

	registryLoginCmd = `printf '%s' "$REGISTRY_PASSWORD" | docker login "$REGISTRY" --username "$REGISTRY_USERNAME" --password-stdin`

	// Docker's default build driver can't export a build cache, so build with BuildKit in a container.
	buildAndPublishDevcontainerCmd = `docker buildx create --use --driver docker-container >/dev/null && devcontainer build \
  --workspace-folder . \
  --image-name "${IMAGE_NAME:?}" \
  --platform linux/amd64 \
  --cache-from "${CACHE_FROM:?}" \
  --cache-to "${CACHE_TO:?}" \
  --push`

	// Adds the acp-adapters layer to BASE; see SandboxImage.
	deriveSandboxImageCmd = `printf 'ARG BASE\nFROM ${BASE}\nCOPY --from=adapters / /\n' | docker buildx build \
  --platform linux/amd64 \
  --build-arg BASE="${BASE:?}" \
  --build-context adapters="docker-image://${ADAPTERS:?}" \
  --tag "${IMAGE_NAME:?}" \
  --push -`
)

type Activities struct {
	API          *client.Client
	GitHub       *githubapp.App
	E2B          *e2b.Client
	Registry     config.Registry
	SandboxImage config.SandboxImage
	Sandboxd     config.Sandboxd
	KeepAlive    config.KeepAlive
}

func (a *Activities) LoadSandbox(ctx context.Context, id string) (apiv1.SandboxGetResponse, error) {
	out, err := client.Call(ctx, a.API, apiv1.GetSandbox, &apiv1.SandboxGetInput{ID: id})
	if err != nil {
		return apiv1.SandboxGetResponse{}, err
	}
	return out.Body, nil
}

func (a *Activities) CheckForDevcontainer(ctx context.Context, repo string, ref string) (bool, error) {
	gh, err := a.GitHub.Client(ctx, repo)
	if err != nil {
		return false, err
	}
	owner, name, _ := strings.Cut(repo, "/")
	_, _, _, err = gh.Repositories.GetContents(ctx, owner, name, ".devcontainer", &github.RepositoryContentGetOptions{Ref: ref})
	if githubapp.IsNotFound(err) {
		return false, nil
	}
	return err == nil, githubapp.Classify(err)
}

func (a *Activities) CreateSandbox(ctx context.Context, templateID e2b.TemplateID) (string, error) {
	info := activity.GetInfo(ctx)
	sb, err := a.createSandbox(ctx, e2b.CreateSandboxInput{
		Template: templateID,
		// Bootstrap extends it from here on; if the workflow dies first, the sandbox soon expires.
		Timeout: int(a.KeepAlive.Extension.Seconds()),
		// Left idle it pauses, keeping its files and processes; the API server resumes it when
		// someone opens it again (ConnectSandbox).
		AutoPause: true,
		// shortcut: public so browsers can open the editor, which then admits anyone with the URL, as
		// does acpd, where they can run an agent on our credentials; go private (and have Goop's proxy
		// send the traffic token) once that proxy exists.
		Network:        &e2b.Network{AllowPublicTraffic: true},
		IdempotencyKey: info.WorkflowExecution.RunID + "-" + info.ActivityID,
	})
	return sb.SandboxID, err
}

// createSandbox is E2B's CreateSandbox, with errors E2B says not to retry made non-retryable.
func (a *Activities) createSandbox(ctx context.Context, in e2b.CreateSandboxInput) (e2b.Sandbox, error) {
	sb, err := a.E2B.CreateSandbox(ctx, in)
	return sb, e2bError(err)
}

// e2bError makes an error E2B answered Should-Retry: false non-retryable for Temporal.
func e2bError(err error) error {
	if e, ok := err.(*e2b.Error); ok && e.NoRetry {
		// TODO: determine if using E2B's noRetry is sufficient
		return temporal.NewNonRetryableApplicationError(e.Error(), e.Code, e)
	}
	return err
}

// SandboxImage is the image a sandbox's template is built from: Base plus the acp-adapters layer,
// pushed as Ref. Base is the repo's devcontainer image or, without a devcontainer, the default base;
// nothing else differs between the two.
type SandboxImage struct {
	Base string
	// BaseExists is false only for a devcontainer image not yet built; Repo and Commit say what to
	// build it from (Base is Repo:Commit).
	BaseExists bool
	Repo       string
	Commit     string
	Ref        string
	Exists     bool
}

// FindSandboxImage names the image for repo at ref (the default branch when empty), and whether it
// and its base are built yet. Without a devcontainer, the base is the configured default.
func (a *Activities) FindSandboxImage(ctx context.Context, repo, ref string, hasDevcontainer bool) (SandboxImage, error) {
	// The adapters' version is in the tag, so bumping it names a new image, and so a new template.
	suffix := "-acp-adapters-" + a.SandboxImage.ACPAdaptersVersion
	if !hasDevcontainer {
		image := a.Registry.Host + "/" + a.Registry.Namespace + "/sandboxes/default"
		sum := sha256.Sum256([]byte(a.SandboxImage.DefaultBase))
		tag := hex.EncodeToString(sum[:6]) + suffix
		exists, err := manifestExists(ctx, a.Registry, image, tag)
		if err != nil {
			return SandboxImage{}, err
		}
		return SandboxImage{Base: a.SandboxImage.DefaultBase, BaseExists: true, Ref: image + ":" + tag, Exists: exists}, nil
	}

	image, err := imageRepo(a.Registry, repo)
	if err != nil {
		return SandboxImage{}, err
	}
	gh, err := a.GitHub.Client(ctx, repo)
	if err != nil {
		return SandboxImage{}, err
	}
	owner, name, _ := strings.Cut(repo, "/")
	if ref == "" { // a sandbox without a ref means the repo's default branch
		r, _, err := gh.Repositories.Get(ctx, owner, name)
		if err != nil {
			return SandboxImage{}, githubapp.Classify(err)
		}
		ref = r.GetDefaultBranch()
	}
	commit, _, err := gh.Repositories.GetCommitSHA1(ctx, owner, name, ref, "")
	if githubapp.IsNotFound(err) {
		return SandboxImage{}, temporal.NewNonRetryableApplicationError(fmt.Sprintf("%s has no ref %q", repo, ref), "NoRef", err)
	}
	if err != nil {
		return SandboxImage{}, githubapp.Classify(err)
	}
	img := SandboxImage{Base: image + ":" + commit, Repo: image, Commit: commit, Ref: image + ":" + commit + suffix}
	if img.Exists, err = manifestExists(ctx, a.Registry, image, commit+suffix); err != nil || img.Exists {
		return img, err
	}
	img.BaseExists, err = manifestExists(ctx, a.Registry, image, commit)
	return img, err
}

// BuildSandboxImage builds and pushes img.Ref in a builder sandbox, first building repo's
// devcontainer image when img's base is not built yet.
//
// TODO: heartbeat while the build runs (and set a HeartbeatTimeout), so a crashed worker is retried
// promptly instead of after the full buildDevcontainerTimeout.
func (a *Activities) BuildSandboxImage(ctx context.Context, repo string, img SandboxImage) error {
	tag := map[string]string{"bootstrapWorkflowID": activity.GetInfo(ctx).WorkflowExecution.ID}
	stale, err := a.E2B.ListSandboxes(ctx, tag)
	if err != nil {
		return err
	}
	for _, sb := range stale {
		if err := a.E2B.KillSandbox(ctx, sb.SandboxID); err != nil {
			return err
		}
	}

	sb, err := a.createSandbox(ctx, e2b.CreateSandboxInput{
		Template: e2b.TemplateDevcontainerBuilder,
		Timeout:  int((buildDevcontainerTimeout + 5*time.Minute).Seconds()),
		Metadata: tag,
	})
	if err != nil {
		return err
	}
	defer func() {
		// ctx may already be cancelled (timeout, worker shutdown); the kill still has to go out.
		killCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		if err := a.E2B.KillSandbox(killCtx, sb.SandboxID); err != nil {
			activity.GetLogger(ctx).Warn("kill build sandbox", "sandboxID", sb.SandboxID, "error", err)
		}
	}()

	s, err := a.E2B.Sandbox(sb.SandboxID, sb.EnvdAccessToken)
	if err != nil {
		return err
	}

	if _, err := s.Exec(ctx, e2b.ExecInput{
		Cmd: registryLoginCmd,
		Envs: map[string]string{
			"REGISTRY":          a.Registry.Host,
			"REGISTRY_USERNAME": a.Registry.Username,
			"REGISTRY_PASSWORD": a.Registry.Password,
		},
	}); err != nil {
		return err
	}

	if !img.BaseExists {
		if err := a.buildDevcontainer(ctx, s, repo, img); err != nil {
			return err
		}
	}

	_, err = s.Exec(ctx, e2b.ExecInput{
		Cmd: deriveSandboxImageCmd,
		Envs: map[string]string{
			"BASE":       img.Base,
			"ADAPTERS":   a.Registry.Host + "/" + a.Registry.Namespace + "/acp-adapters:" + a.SandboxImage.ACPAdaptersVersion,
			"IMAGE_NAME": img.Ref,
		},
	})
	return err
}

// buildDevcontainer clones repo at img.Commit in the builder sandbox s and pushes its devcontainer
// image as img.Base.
func (a *Activities) buildDevcontainer(ctx context.Context, s *e2b.SandboxClient, repo string, img SandboxImage) error {
	token, err := a.GitHub.Token(ctx, repo)
	if err != nil {
		return err
	}

	if _, err := s.Exec(ctx, e2b.ExecInput{
		Cmd: cloneRepoCmd,
		Envs: map[string]string{
			"GITHUB_TOKEN": token,
			"REPO":         repo,
			"REF":          img.Commit,
		},
	}); err != nil {
		return err
	}

	if _, err := s.Exec(ctx, e2b.ExecInput{Cmd: hasDevcontainerCmd, Cwd: "repo"}); err != nil {
		var exit *e2b.ExitError
		if !errors.As(err, &exit) {
			return err // the check didn't run; let Temporal retry
		}
		return temporal.NewNonRetryableApplicationError(
			fmt.Sprintf("%s@%s has no .devcontainer", repo, img.Commit),
			"NoDevcontainer",
			err,
		)
	}

	cache := "type=registry,ref=" + img.Repo + ":buildcache"
	_, err = s.Exec(ctx, e2b.ExecInput{
		Cmd: buildAndPublishDevcontainerCmd,
		Cwd: "repo",
		Envs: map[string]string{
			"IMAGE_NAME": img.Base,
			"CACHE_FROM": cache,
			"CACHE_TO":   cache + ",mode=max",
		},
	})
	return err
}

// TODO: skip the build when this image's template already exists; today every run rebuilds it.
func (a *Activities) StartBuildE2BTemplate(ctx context.Context, image string) (e2b.TemplateBuild, error) {
	info := activity.GetInfo(ctx)
	// Named by a hash of the image: a ref can be longer than a template name may be, and the
	// same image always maps to the same template.
	sum := sha256.Sum256([]byte(image))
	// TODO: give E2B a read-only (read:packages) registry token; this is the worker's push token,
	// which reaches every package on the account.
	b, err := a.E2B.BuildTemplateFromImage(ctx, e2b.BuildTemplateInput{
		Name:           "sandbox-" + hex.EncodeToString(sum[:8]),
		Image:          image,
		Registry:       &e2b.RegistryAuth{Username: a.Registry.Username, Password: a.Registry.Password},
		IdempotencyKey: info.WorkflowExecution.RunID + "-" + info.ActivityID,
	})
	return b, e2bError(err)
}

func (a *Activities) WaitBuildE2BTemplate(ctx context.Context, b e2b.TemplateBuild) (e2b.TemplateID, error) {
	info, err := a.E2B.GetTemplateBuild(ctx, b)
	if err != nil {
		return "", e2bError(err)
	}
	switch info.Status {
	case e2b.TemplateBuildReady:
		return b.TemplateID, nil
	case e2b.TemplateBuildFailed:
		msg := "template build failed"
		if info.Reason != nil {
			msg += ": " + info.Reason.Message
		}
		return "", temporal.NewNonRetryableApplicationError(msg, "TemplateBuildFailed", nil)
	default:
		return "", errors.New("template still building")
	}
}

// sandboxdPath is where InstallSandboxd puts the agent, relative to the sandbox user's home.
const sandboxdPath = ".goop/bin/sandboxd"

// acpdPath is where InstallSandboxd puts acpd: beside the agent, where sandboxd run looks for it.
const acpdPath = ".goop/bin/acpd.mjs"

// InstallSandboxd uploads the agent binary, and acpd beside it, to the sandbox and returns the
// agent's absolute path there. Every later step runs it directly, without a shell, so they work in
// images without bash.
func (a *Activities) InstallSandboxd(ctx context.Context, sandboxID string) (string, error) {
	sb, err := a.E2B.GetSandbox(ctx, sandboxID)
	if err != nil {
		return "", e2bError(err)
	}
	s, err := a.E2B.Sandbox(sb.SandboxID, sb.EnvdAccessToken)
	if err != nil {
		return "", err
	}
	acpd, err := os.Open(a.Sandboxd.ACPDPath)
	if err != nil {
		return "", err
	}
	defer acpd.Close()
	// Run with node, so it needs no execute bit.
	if _, err := s.WriteFile(ctx, acpdPath, acpd, ""); err != nil {
		return "", e2bError(err)
	}
	bin, err := os.Open(a.Sandboxd.Path)
	if err != nil {
		return "", err
	}
	defer bin.Close()
	path, err := s.WriteFile(ctx, sandboxdPath, bin, "")
	if err != nil {
		return "", e2bError(err)
	}
	// envd uploads files 0666; there is no envd call to change that, so run chmod, without a shell.
	if _, err := s.Exec(ctx, e2b.ExecInput{Cmd: "chmod", Args: []string{"755", path}}); err != nil {
		return "", err
	}
	return path, nil
}

// repoDir is where BootstrapSandbox clones the repository, relative to home.
const repoDir = "repo"

// SandboxURLs are the public ways into a started sandbox.
type SandboxURLs struct {
	VSCode   string
	Terminal string
	// ACP is acpd, as a WebSocket; AgentDir is the absolute directory its agent works in.
	ACP      string
	AgentDir string
}

// StartSandboxd installs the editor and starts the agent, returning once the
// editor, acpd and the terminal answer. folder, if set, is what the editor
// opens; relative to home.
func (a *Activities) StartSandboxd(ctx context.Context, sandboxID, sandboxd, folder string) (SandboxURLs, error) {
	sb, err := a.E2B.GetSandbox(ctx, sandboxID)
	if err != nil {
		return SandboxURLs{}, e2bError(err)
	}
	s, err := a.E2B.Sandbox(sb.SandboxID, sb.EnvdAccessToken)
	if err != nil {
		return SandboxURLs{}, err
	}
	// Every command is safe to repeat, so retries are too.
	if _, err := s.Exec(ctx, e2b.ExecInput{Cmd: sandboxd, Args: a.Sandboxd.VSCodeInstall().Args()}); err != nil {
		return SandboxURLs{}, err
	}
	// sandboxd is <home>/.goop/bin/sandboxd. The agent works in the folder, or in home without one.
	home := strings.TrimSuffix(sandboxd, sandboxdPath)
	agentDir := strings.TrimSuffix(home, "/")
	if folder != "" {
		// The editor wants an absolute folder.
		folder = home + folder
		agentDir = folder
	}
	if _, err := s.Exec(ctx, e2b.ExecInput{
		Cmd:  sandboxd,
		Args: a.Sandboxd.Start(folder).Args(),
		// The agent's credentials; see Start in sandbox/sandboxd/client.
		Envs: a.Sandboxd.ACP.Env,
	}); err != nil {
		return SandboxURLs{}, err
	}
	return SandboxURLs{
		VSCode: a.E2B.SandboxURL(sandboxID, a.Sandboxd.VSCode.Port),
		// The same host scheme as the editor's, as a WebSocket.
		Terminal: "wss" + strings.TrimPrefix(a.E2B.SandboxURL(sandboxID, a.Sandboxd.Terminal.Port), "https"),
		ACP:      "wss" + strings.TrimPrefix(a.E2B.SandboxURL(sandboxID, a.Sandboxd.ACP.Port), "https") + "/acp",
		AgentDir: agentDir,
	}, nil
}

// SetStatus records how far the sandbox has come, for GetSandbox and the editor link.
func (a *Activities) SetStatus(ctx context.Context, sandbox string, status apiv1.SandboxStatus) error {
	_, err := client.Call(ctx, a.API, apiv1.SetSandboxStatus, &apiv1.SandboxSetStatusInput{ID: sandbox, Body: status})
	return err
}

// TODO: make the clone usable for work: check out a branch instead of a detached HEAD, and give the
// sandbox a way to push (the clone's token is not kept).
func (a *Activities) BootstrapSandbox(ctx context.Context, sandboxID, sandboxd, repo, ref string) error {
	sb, err := a.E2B.GetSandbox(ctx, sandboxID)
	if err != nil {
		return e2bError(err)
	}
	s, err := a.E2B.Sandbox(sb.SandboxID, sb.EnvdAccessToken)
	if err != nil {
		return err
	}
	token, err := a.GitHub.Token(ctx, repo)
	if err != nil {
		return err
	}
	// repo clone replaces any repo a failed attempt left, so retries are safe; an empty ref means
	// the repo's default branch.
	_, err = s.Exec(ctx, e2b.ExecInput{
		Cmd:  sandboxd,
		Args: sandboxdclient.RepoClone{Repo: repo, Ref: ref, Dir: repoDir}.Args(),
		Envs: map[string]string{"GITHUB_TOKEN": token},
	})
	return err
}

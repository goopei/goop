package e2b

import (
	"context"
	"embed"
	"io/fs"
	"net/http"
	"net/url"
)

type TemplateID string

// TemplateDevcontainerBuilder is where sandbox images are built. Sandboxes themselves use templates
// built from those images, one per image.
var TemplateDevcontainerBuilder = templateName(devcontainerBuilder)

//go:embed templates/goop-devcontainer-builder
var devcontainerBuilder embed.FS

func templateName(f embed.FS) TemplateID {
	entries, err := fs.ReadDir(f, "templates")
	if err != nil || len(entries) != 1 {
		panic("e2b: an embedded template must be exactly one directory")
	}
	return TemplateID(entries[0].Name())
}

// RegistryAuth logs E2B in to a private image registry. For ghcr.io that is a GitHub username
// and a personal access token (classic) with read:packages, the only token GHCR documents.
type RegistryAuth struct {
	Username string
	Password string
}

type BuildTemplateInput struct {
	// Name is the template's name, optionally with a tag, such as my-template:v1.
	Name string
	// Image is the base image, such as ghcr.io/owner/repo:tag.
	Image string
	// Registry is nil for a public image.
	Registry *RegistryAuth
	// IdempotencyKey, if set, makes retries with the same key and input return the first
	// build instead of starting another. 1-248 of a-z, 0-9 and -; scoped to the team.
	IdempotencyKey string
}

type TemplateBuild struct {
	TemplateID TemplateID `json:"templateID"`
	BuildID    string     `json:"buildID"`
}

// BuildTemplateFromImage creates a template and starts building it from in.Image. The build
// runs on E2B; poll GetTemplateBuild until it is ready or failed.
func (c *Client) BuildTemplateFromImage(ctx context.Context, in BuildTemplateInput) (TemplateBuild, error) {
	// The API ties a key to one request, so the two calls each get their own.
	key := func(suffix string) http.Header {
		if in.IdempotencyKey == "" {
			return nil
		}
		return http.Header{"Idempotency-Key": {in.IdempotencyKey + suffix}}
	}

	var b TemplateBuild
	if err := c.do(ctx, http.MethodPost, "/v3/templates", key("-new"), map[string]string{"name": in.Name}, &b); err != nil {
		return TemplateBuild{}, err
	}

	start := map[string]any{"fromImage": in.Image}
	if in.Registry != nil {
		start["fromImageRegistry"] = map[string]string{
			"type":     "registry",
			"username": in.Registry.Username,
			"password": in.Registry.Password,
		}
	}
	path := "/v2/templates/" + url.PathEscape(string(b.TemplateID)) + "/builds/" + url.PathEscape(b.BuildID)
	if err := c.do(ctx, http.MethodPost, path, key("-run"), start, nil); err != nil {
		return TemplateBuild{}, err
	}
	return b, nil
}

type TemplateBuildStatus string

const (
	TemplateBuildWaiting  TemplateBuildStatus = "waiting"
	TemplateBuildBuilding TemplateBuildStatus = "building"
	TemplateBuildReady    TemplateBuildStatus = "ready"
	TemplateBuildFailed   TemplateBuildStatus = "error"
)

type TemplateBuildInfo struct {
	Status TemplateBuildStatus `json:"status"`
	// Reason says why a build failed; nil otherwise.
	Reason *struct {
		Message string `json:"message"`
		Step    string `json:"step"`
	} `json:"reason"`
}

// GetTemplateBuild reports a build's status.
func (c *Client) GetTemplateBuild(ctx context.Context, b TemplateBuild) (TemplateBuildInfo, error) {
	var info TemplateBuildInfo
	path := "/templates/" + url.PathEscape(string(b.TemplateID)) + "/builds/" + url.PathEscape(b.BuildID) + "/status?limit=0"
	return info, c.do(ctx, http.MethodGet, path, nil, nil, &info)
}

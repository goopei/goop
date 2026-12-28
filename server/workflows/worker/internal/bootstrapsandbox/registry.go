package bootstrapsandbox

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/google/go-containerregistry/pkg/v1/remote/transport"
	"go.temporal.io/sdk/temporal"

	"github.com/qualanwoodard/goop/workflows/worker/internal/config"
)

// ociPathPart is what the OCI distribution spec allows in one path component of an image name.
var ociPathPart = regexp.MustCompile(`^[a-z0-9]+(?:(?:[._]|__|-+)[a-z0-9]+)*$`)

// manifestExists reports whether the registry has image at tag, asking the registry directly so no
// sandbox is needed.
func manifestExists(ctx context.Context, r config.Registry, image, tag string) (bool, error) {
	ref, err := name.NewTag(image + ":" + tag)
	if err != nil {
		return false, temporal.NewNonRetryableApplicationError(err.Error(), "BadImageName", err)
	}

	_, err = remote.Get(ref, remote.WithContext(ctx), remote.WithAuth(&authn.Basic{Username: r.Username, Password: r.Password}))
	if err == nil {
		return true, nil
	}
	var terr *transport.Error
	if errors.As(err, &terr) {
		if terr.StatusCode == http.StatusNotFound {
			return false, nil
		}
		// An image repository nothing has been pushed to yet.
		for _, e := range terr.Errors {
			if e.Code == transport.ManifestUnknownErrorCode || e.Code == transport.NameUnknownErrorCode {
				return false, nil
			}
		}
		// Any other 4xx (a bad login, no access) is the request being refused; retrying won't help.
		// Timeouts and rate limits are worth retrying.
		if c := terr.StatusCode; c >= 400 && c < 500 && c != http.StatusRequestTimeout && c != http.StatusTooManyRequests {
			return false, temporal.NewNonRetryableApplicationError(err.Error(), fmt.Sprintf("Registry%d", c), err)
		}
	}
	return false, err
}

// imageRepo names repo's ("owner/name") devcontainer image, without a tag:
// <host>/<namespace>/devcontainers/<owner>/<name>, lowercased as registries require.
func imageRepo(r config.Registry, repo string) (string, error) {
	repo = strings.ToLower(repo)
	owner, name, _ := strings.Cut(repo, "/")
	if !ociPathPart.MatchString(owner) || !ociPathPart.MatchString(name) {
		return "", temporal.NewNonRetryableApplicationError(fmt.Sprintf("%q can't be an image name", repo), "BadImageName", nil)
	}
	return r.Host + "/" + r.Namespace + "/devcontainers/" + repo, nil
}

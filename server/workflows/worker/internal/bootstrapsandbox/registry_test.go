package bootstrapsandbox

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.temporal.io/sdk/temporal"

	"github.com/qualanwoodard/goop/workflows/worker/internal/config"
)

func TestManifestExists(t *testing.T) {
	// A fake registry that, like GHCR, challenges for a bearer token: the login buys one, and only
	// that token reads manifests. ns/devcontainers/o/r has tag "abc"; ns/devcontainers/o/new has none.
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/token":
			if u, p, _ := r.BasicAuth(); u != "bot" || p != "pat" {
				http.Error(w, "", http.StatusUnauthorized)
				return
			}
			w.Write([]byte(`{"token":"tok"}`))
		case r.Header.Get("Authorization") != "Bearer tok":
			w.Header().Set("WWW-Authenticate", `Bearer realm="`+srv.URL+`/token",service="test"`)
			http.Error(w, "", http.StatusUnauthorized)
		case r.URL.Path == "/v2/":
		case r.URL.Path == "/v2/ns/devcontainers/o/r/manifests/abc":
			w.Header().Set("Content-Type", "application/vnd.oci.image.manifest.v1+json")
			w.Write([]byte(`{}`))
		case strings.HasPrefix(r.URL.Path, "/v2/ns/devcontainers/o/new/"):
			// What a registry may answer for a repository with nothing pushed yet.
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			w.Write([]byte(`{"errors":[{"code":"NAME_UNKNOWN"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	// go-containerregistry speaks plain HTTP to 127.0.0.1, so the test needs no TLS.
	host := strings.TrimPrefix(srv.URL, "http://")
	reg := config.Registry{Host: host, Namespace: "ns", Username: "bot", Password: "pat"}
	image := host + "/ns/devcontainers/o/r"
	ctx := context.Background()

	if ok, err := manifestExists(ctx, reg, image, "abc"); !ok || err != nil {
		t.Errorf("pushed tag: got %v, %v", ok, err)
	}
	if ok, err := manifestExists(ctx, reg, image, "def"); ok || err != nil {
		t.Errorf("missing tag: got %v, %v", ok, err)
	}
	if ok, err := manifestExists(ctx, reg, host+"/ns/devcontainers/o/new", "abc"); ok || err != nil {
		t.Errorf("empty repository: got %v, %v", ok, err)
	}
	reg.Password = "wrong"
	var appErr *temporal.ApplicationError
	if _, err := manifestExists(ctx, reg, image, "abc"); !errors.As(err, &appErr) || !appErr.NonRetryable() {
		t.Errorf("bad login: want a non-retryable error, got %v", err)
	}
}

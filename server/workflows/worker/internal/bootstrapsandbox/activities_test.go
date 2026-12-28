package bootstrapsandbox

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.temporal.io/sdk/temporal"

	"github.com/qualanwoodard/goop/api-server/client"
	"github.com/qualanwoodard/goop/e2b"
	"github.com/qualanwoodard/goop/workflows/worker/internal/config"
	"github.com/qualanwoodard/goop/workflows/worker/internal/githubapp"
)

func TestLoadSandbox(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/sandboxes/ws1" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"ws1","repo":"o/r"}`))
	}))
	defer srv.Close()
	a := &Activities{API: client.New(srv.URL, srv.Client())}

	ws, err := a.LoadSandbox(context.Background(), "ws1")
	if err != nil || ws.ID != "ws1" || ws.Repo != "o/r" {
		t.Fatalf("got %+v, %v", ws, err)
	}
	if _, err := a.LoadSandbox(context.Background(), "missing"); err == nil {
		t.Fatal("want error for 404")
	}
}

func TestCheckForDevcontainer(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	// A fake GitHub: the App's JWT must verify against its public key to get a token, and only that
	// token may read contents. o/r has a .devcontainer, o/bare does not, the App is not on x/y, and
	// its installation on p/q lacks contents:read. o/r's default branch is main, at commit abc123.
	// It also serves as an empty, open image registry for FindSandboxImage.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		switch {
		case r.URL.Path == "/repos/x/y/installation":
			http.NotFound(w, r)
		case r.URL.Path == "/repos/p/q/installation":
			w.Write([]byte(`{"id":8}`))
		case r.URL.Path == "/app/installations/8/access_tokens":
			http.Error(w, `{"message":"The permissions requested are not granted to this installation."}`, http.StatusUnprocessableEntity)
		case strings.HasSuffix(r.URL.Path, "/installation"):
			parts := strings.Split(auth, ".")
			sig, _ := base64.RawURLEncoding.DecodeString(parts[len(parts)-1])
			sum := sha256.Sum256([]byte(strings.Join(parts[:len(parts)-1], ".")))
			if len(parts) != 3 || rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, sum[:], sig) != nil {
				http.Error(w, "bad jwt", http.StatusUnauthorized)
				return
			}
			w.Write([]byte(`{"id":7}`))
		case r.URL.Path == "/app/installations/7/access_tokens":
			body, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(body), `"contents":"read"`) {
				http.Error(w, "token not scoped: "+string(body), http.StatusBadRequest)
				return
			}
			w.Write([]byte(`{"token":"ghs_test"}`))
		case r.URL.Path == "/v2/":
		case strings.HasPrefix(r.URL.Path, "/v2/"):
			http.NotFound(w, r)
		case auth != "ghs_test":
			http.Error(w, "bad token", http.StatusUnauthorized)
		case r.URL.Path == "/repos/o/r":
			w.Write([]byte(`{"default_branch":"main"}`))
		case r.URL.Path == "/repos/o/r/commits/main":
			w.Write([]byte("abc123"))
		case r.URL.Path == "/repos/o/r/contents/.devcontainer":
			w.Write([]byte(`[]`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	pemKey := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	app, err := githubapp.New("app", pemKey, srv.URL+"/")
	if err != nil {
		t.Fatal(err)
	}
	a := &Activities{GitHub: app}

	if ok, err := a.CheckForDevcontainer(context.Background(), "o/r", ""); !ok || err != nil {
		t.Errorf("o/r: got %v, %v; want true", ok, err)
	}
	if ok, err := a.CheckForDevcontainer(context.Background(), "o/bare", ""); ok || err != nil {
		t.Errorf("o/bare: got %v, %v; want false", ok, err)
	}
	var appErr *temporal.ApplicationError
	if _, err := a.CheckForDevcontainer(context.Background(), "x/y", ""); !errors.As(err, &appErr) || !appErr.NonRetryable() {
		t.Errorf("x/y: got %v; want a non-retryable error", err)
	}
	a.Registry = config.Registry{Host: strings.TrimPrefix(srv.URL, "http://"), Namespace: "ns"}
	a.SandboxImage = config.SandboxImage{DefaultBase: "base@sha256:aa", ACPAdaptersVersion: "v1"}
	host := a.Registry.Host
	img, err := a.FindSandboxImage(context.Background(), "o/r", "", true)
	if want := (SandboxImage{Base: host + "/ns/devcontainers/o/r:abc123", Repo: host + "/ns/devcontainers/o/r", Commit: "abc123", Ref: host + "/ns/devcontainers/o/r:abc123-acp-adapters-v1"}); err != nil || img != want {
		t.Errorf("o/r with no ref: got %+v, %v; want main's commit, nothing built yet, %+v", img, err, want)
	}
	// Without a devcontainer, the same repo gets the default base, already there.
	def, err := a.FindSandboxImage(context.Background(), "o/r", "", false)
	if err != nil || def.Base != "base@sha256:aa" || !def.BaseExists || def.Exists || !strings.HasPrefix(def.Ref, host+"/ns/sandboxes/default:") || !strings.HasSuffix(def.Ref, "-acp-adapters-v1") {
		t.Errorf("o/r without a devcontainer: got %+v, %v", def, err)
	}
	// A new adapters version names a new image, so the template is rebuilt rather than reused.
	a.SandboxImage.ACPAdaptersVersion = "v2"
	if bumped, err := a.FindSandboxImage(context.Background(), "o/r", "", false); err != nil || bumped.Ref == def.Ref {
		t.Errorf("after a version bump: got %+v, %v; want a new ref", bumped, err)
	}
	if _, err := a.CheckForDevcontainer(context.Background(), "p/q", ""); !errors.As(err, &appErr) || !appErr.NonRetryable() || appErr.Type() != "PermissionsNotGranted" {
		t.Errorf("p/q: got %v; want a non-retryable PermissionsNotGranted", err)
	}
}

func TestImageRepo(t *testing.T) {
	r := config.Registry{Host: "ghcr.io", Namespace: "goop"}
	if got, err := imageRepo(r, "Octo-Org/My_Repo.go"); err != nil || got != "ghcr.io/goop/devcontainers/octo-org/my_repo.go" {
		t.Errorf("imageRepo = %q, %v", got, err)
	}
	for _, bad := range []string{"o/.github", "o/a..b", "-o/r", "noslash"} {
		if got, err := imageRepo(r, bad); err == nil {
			t.Errorf("imageRepo(%q) = %q, want an error", bad, got)
		}
	}
}

func TestWaitBuildE2BTemplate(t *testing.T) {
	status := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/templates/t1/builds/b1/status" {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(status))
	}))
	defer srv.Close()
	a := &Activities{E2B: e2b.New(srv.URL, "", "k", nil)}
	b := e2b.TemplateBuild{TemplateID: "t1", BuildID: "b1"}
	ctx := context.Background()

	status = `{"status":"building"}`
	var appErr *temporal.ApplicationError
	if _, err := a.WaitBuildE2BTemplate(ctx, b); err == nil || (errors.As(err, &appErr) && appErr.NonRetryable()) {
		t.Fatalf("building: want a retryable error, got %v", err)
	}
	status = `{"status":"ready"}`
	if id, err := a.WaitBuildE2BTemplate(ctx, b); err != nil || id != "t1" {
		t.Fatalf("ready: got %q, %v", id, err)
	}
	status = `{"status":"error","reason":{"message":"pull denied"}}`
	_, err := a.WaitBuildE2BTemplate(ctx, b)
	if !errors.As(err, &appErr) || !appErr.NonRetryable() || !strings.Contains(err.Error(), "pull denied") {
		t.Fatalf("error: want non-retryable with reason, got %v", err)
	}
}

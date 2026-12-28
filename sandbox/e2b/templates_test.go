package e2b

import (
	"context"
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Each name must be a directory holding the e2b.Dockerfile publish.sh looks for.
func TestTemplateNamesAreDirectories(t *testing.T) {
	for name, f := range map[TemplateID]embed.FS{TemplateDevcontainerBuilder: devcontainerBuilder} {
		if _, err := fs.Stat(f, "templates/"+string(name)+"/e2b.Dockerfile"); err != nil {
			t.Errorf("template %q: %v", name, err)
		}
	}
}

func TestBuildTemplateFromImage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		switch r.Method + " " + r.URL.Path {
		case "POST /v3/templates":
			if body["name"] != "tpl" || r.Header.Get("Idempotency-Key") != "k-new" {
				t.Errorf("create: body %v, key %q", body, r.Header.Get("Idempotency-Key"))
			}
			w.WriteHeader(http.StatusAccepted)
			w.Write([]byte(`{"templateID":"t1","buildID":"b1"}`))
		case "POST /v2/templates/t1/builds/b1":
			reg, _ := body["fromImageRegistry"].(map[string]any)
			if body["fromImage"] != "ghcr.io/o/r:1" || reg["type"] != "registry" || reg["username"] != "u" || reg["password"] != "p" ||
				r.Header.Get("Idempotency-Key") != "k-run" {
				t.Errorf("start: body %v, key %q", body, r.Header.Get("Idempotency-Key"))
			}
			w.WriteHeader(http.StatusAccepted)
		case "GET /templates/t1/builds/b1/status":
			w.Write([]byte(`{"templateID":"t1","buildID":"b1","status":"error","reason":{"message":"pull denied"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := New(srv.URL, "", "key", nil)
	ctx := context.Background()

	b, err := c.BuildTemplateFromImage(ctx, BuildTemplateInput{
		Name: "tpl", Image: "ghcr.io/o/r:1", Registry: &RegistryAuth{Username: "u", Password: "p"}, IdempotencyKey: "k",
	})
	if err != nil || b != (TemplateBuild{TemplateID: "t1", BuildID: "b1"}) {
		t.Fatalf("build: %+v %v", b, err)
	}
	info, err := c.GetTemplateBuild(ctx, b)
	if err != nil || info.Status != TemplateBuildFailed || info.Reason == nil || info.Reason.Message != "pull denied" {
		t.Fatalf("status: %+v %v", info, err)
	}
}

package e2b

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCreateAndKill(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != "k" {
			t.Errorf("missing api key")
		}
		switch r.Method + " " + r.URL.Path {
		case "POST /v2/sandboxes":
			if r.Header.Get("Idempotency-Key") != "run-1-act-2" {
				t.Errorf("idempotency key = %q", r.Header.Get("Idempotency-Key"))
			}
			var in CreateSandboxInput
			json.NewDecoder(r.Body).Decode(&in)
			if in.Template != "tpl" || in.Timeout != 60 {
				t.Errorf("bad body %+v", in)
			}
			w.WriteHeader(http.StatusCreated)
			w.Write([]byte(`{"sandboxID":"sb1","templateID":"tpl"}`))
		case "GET /sandboxes/sb1":
			w.Write([]byte(`{"sandboxID":"sb1","envdAccessToken":"tok"}`))
		case "POST /sandboxes/sb1/timeout":
			var in map[string]int
			json.NewDecoder(r.Body).Decode(&in)
			if in["timeout"] != 300 {
				t.Errorf("timeout body = %v, want 300", in)
			}
			w.WriteHeader(http.StatusNoContent)
		case "DELETE /sandboxes/sb1":
			w.WriteHeader(http.StatusNoContent)
		case "DELETE /sandboxes/gone":
			http.Error(w, "not found", http.StatusNotFound)
		default:
			w.Header().Set("Should-Retry", "false")
			w.WriteHeader(http.StatusConflict)
			w.Write([]byte(`{"code":409,"message":"m","error_code":"idempotency_request_mismatch"}`))
		}
	}))
	defer srv.Close()
	c := New(srv.URL, "", "k", nil)
	ctx := context.Background()

	sb, err := c.CreateSandbox(ctx, CreateSandboxInput{Template: "tpl", Timeout: 60, IdempotencyKey: "run-1-act-2"})
	if err != nil || sb.SandboxID != "sb1" {
		t.Fatalf("create: %+v %v", sb, err)
	}
	if got, err := c.GetSandbox(ctx, "sb1"); err != nil || got.EnvdAccessToken != "tok" {
		t.Fatalf("get: %+v %v", got, err)
	}
	if err := c.SetSandboxTimeout(ctx, "sb1", 5*time.Minute); err != nil {
		t.Fatalf("set timeout: %v", err)
	}
	if err := c.KillSandbox(ctx, "sb1"); err != nil {
		t.Fatal(err)
	}
	if err := c.KillSandbox(ctx, "gone"); err != nil {
		t.Fatalf("404 should be nil: %v", err)
	}
	err = c.KillSandbox(ctx, "other")
	if e, ok := err.(*Error); !ok || e.StatusCode != 409 || e.Code != "idempotency_request_mismatch" || !e.NoRetry {
		t.Fatalf("want parsed 409 error, got %#v", err)
	}
}

func TestListSandboxes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/sandboxes" || r.URL.Query().Get("metadata") != "a%26b=c+d" {
			t.Errorf("got %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		w.Write([]byte(`[{"sandboxID":"sb1","templateID":"tpl"}]`))
	}))
	defer srv.Close()
	sbs, err := New(srv.URL, "", "k", nil).ListSandboxes(context.Background(), map[string]string{"a&b": "c d"})
	if err != nil || len(sbs) != 1 || sbs[0].SandboxID != "sb1" {
		t.Fatalf("got %+v, %v", sbs, err)
	}
}

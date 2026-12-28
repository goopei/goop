package client

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/qualanwoodard/goop/api-server/client/apiv1"
)

type testInput struct {
	ID    string `path:"id"`
	Limit int    `query:"limit"`
	Skip  int    `query:"skip"`
	Key   string `header:"Idempotency-Key"`
	Body  struct {
		Name string `json:"name"`
	}
}

type testOutput struct {
	Body struct {
		OK bool `json:"ok"`
	}
}

var testOp = apiv1.Operation[testInput, testOutput]{ID: "test", Method: http.MethodPost, Path: "/things/{id}/parts"}

func TestCallPlacesEveryField(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Name string }
		json.NewDecoder(r.Body).Decode(&body)
		if r.Method != http.MethodPost || r.URL.EscapedPath() != "/things/a%2Fb/parts" || r.URL.RawQuery != "limit=5" ||
			r.Header.Get("Idempotency-Key") != "k1" || body.Name != "n" {
			t.Errorf("got %s %s?%s key=%q body=%+v", r.Method, r.URL.EscapedPath(), r.URL.RawQuery, r.Header.Get("Idempotency-Key"), body)
		}
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	in := testInput{ID: "a/b", Limit: 5, Key: "k1"}
	in.Body.Name = "n"
	out, err := Call(context.Background(), New(srv.URL, srv.Client()), testOp, &in)
	if err != nil || !out.Body.OK {
		t.Fatalf("got %+v, %v", out, err)
	}
}

func TestCallReturnsProblemAsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"status":404,"title":"Not Found","detail":"sandbox not found"}`))
	}))
	defer srv.Close()

	_, err := Call(context.Background(), New(srv.URL, srv.Client()), testOp, &testInput{ID: "x"})
	var e *Error
	if !errors.As(err, &e) || e.Status != 404 || e.Detail != "sandbox not found" {
		t.Fatalf("got %v", err)
	}
}

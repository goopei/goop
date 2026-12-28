package sandboxes_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/qualanwoodard/goop/api-server/client/apiv1"
	"github.com/qualanwoodard/goop/api-server/internal/sandboxes"
	"github.com/qualanwoodard/goop/api-server/internal/sandboxes/testutils"
)

// The editor and terminal links wait while the sandbox starts and, once it is ready, resume it
// and say where it is.
func TestSandboxLinks(t *testing.T) {
	store := testutils.MemoryStore{"ws1": {ID: "ws1"}}
	e2b := &testutils.E2B{Gone: map[string]bool{}}
	_, api := humatest.New(t)
	sandboxes.New(store, &testutils.Workflows{}, e2b, time.Minute, "http://api.test/").Register(api)

	res := api.Get("/sandboxes/ws1/vscode")
	require.Equal(t, http.StatusOK, res.Code, res.Body.String())
	assert.Contains(t, res.Body.String(), `http-equiv="refresh"`)
	assert.Equal(t, http.StatusServiceUnavailable, api.Get("/sandboxes/ws1/agent").Code)
	res = api.Get("/sandboxes/ws1/terminal")
	assert.Equal(t, http.StatusServiceUnavailable, res.Code)
	assert.Equal(t, "2", res.Header().Get("Retry-After"))
	assert.Empty(t, e2b.Connected, "a sandbox still starting is not resumed")

	ready := map[string]any{"phase": "ready", "e2b_sandbox_id": "sbx", "vscode": map[string]any{"url": "https://3000-sbx.e2b.app/"}}
	res = api.Put("/sandboxes/ws1/status", ready)
	assert.Equal(t, http.StatusUnprocessableEntity, res.Code, "ready without terminal")
	ready["terminal"] = map[string]any{"url": "https://3002-sbx.e2b.app"}
	res = api.Put("/sandboxes/ws1/status", ready)
	assert.Equal(t, http.StatusUnprocessableEntity, res.Code, "terminal url that is not a WebSocket")
	ready["terminal"] = map[string]any{"url": "wss://3002-sbx.e2b.app"}
	ready["vscode"] = map[string]any{"url": "javascript:alert(1)"}
	res = api.Put("/sandboxes/ws1/status", ready)
	assert.Equal(t, http.StatusUnprocessableEntity, res.Code, "non-http url")
	res = api.Put("/sandboxes/nope/status", map[string]any{"phase": "starting"})
	assert.Equal(t, http.StatusNotFound, res.Code)

	ready["vscode"] = map[string]any{"url": "https://3000-sbx.e2b.app/"}
	res = api.Put("/sandboxes/ws1/status", ready)
	assert.Equal(t, http.StatusUnprocessableEntity, res.Code, "ready without agent")
	ready["agent"] = map[string]any{"url": "wss://3001-sbx.e2b.app/acp", "dir": "repo"}
	res = api.Put("/sandboxes/ws1/status", ready)
	assert.Equal(t, http.StatusUnprocessableEntity, res.Code, "agent dir that is not absolute")
	ready["agent"] = map[string]any{"url": "wss://3001-sbx.e2b.app/acp", "dir": "/home/user/repo"}
	res = api.Put("/sandboxes/ws1/status", ready)
	require.Equal(t, http.StatusNoContent, res.Code, res.Body.String())

	res = api.Get("/sandboxes/ws1/vscode")
	assert.Equal(t, http.StatusFound, res.Code)
	assert.Equal(t, "https://3000-sbx.e2b.app/", res.Header().Get("Location"))
	assert.Equal(t, "no-store", res.Header().Get("Cache-Control"))
	res = api.Get("/sandboxes/ws1/terminal")
	require.Equal(t, http.StatusOK, res.Code, res.Body.String())
	assert.JSONEq(t, `{"url":"wss://3002-sbx.e2b.app"}`, dropSchema(t, res.Body.Bytes()))
	res = api.Get("/sandboxes/ws1/agent")
	require.Equal(t, http.StatusOK, res.Code, res.Body.String())
	assert.JSONEq(t, `{"url":"wss://3001-sbx.e2b.app/acp","dir":"/home/user/repo"}`, dropSchema(t, res.Body.Bytes()))
	assert.Equal(t, []string{"sbx", "sbx", "sbx"}, e2b.Connected, "each link resumed the sandbox")

	res = api.Get("/sandboxes/ws1")
	var got apiv1.SandboxGetResponse
	require.NoError(t, json.Unmarshal(res.Body.Bytes(), &got))
	assert.Equal(t, "http://api.test/sandboxes/ws1/vscode", got.VSCodeURL)
	assert.Equal(t, "http://api.test/sandboxes/ws1/terminal", got.TerminalURL)
	assert.Equal(t, "http://api.test/sandboxes/ws1/agent", got.AgentURL)
	assert.NotContains(t, res.Body.String(), "phase")

	// A ready sandbox E2B no longer has is an error everywhere, and is not rebuilt.
	e2b.Gone["sbx"] = true
	for _, path := range []string{"/sandboxes/ws1/vscode", "/sandboxes/ws1/terminal", "/sandboxes/ws1/agent"} {
		res = api.Get(path)
		assert.Equal(t, http.StatusInternalServerError, res.Code, path)
		assert.Contains(t, res.Body.String(), "cannot be resumed", path)
	}

	res = api.Put("/sandboxes/ws1/status", map[string]any{"phase": "failed", "message": "<b>clone failed</b>"})
	require.Equal(t, http.StatusNoContent, res.Code)
	res = api.Get("/sandboxes/ws1/vscode")
	assert.NotContains(t, res.Body.String(), "refresh")
	assert.Contains(t, res.Body.String(), "&lt;b&gt;clone failed")
	res = api.Get("/sandboxes/ws1/terminal")
	assert.Equal(t, http.StatusConflict, res.Code)
}

// dropSchema removes the $schema link Huma adds to response bodies.
func dropSchema(t *testing.T, body []byte) string {
	var m map[string]any
	require.NoError(t, json.Unmarshal(body, &m))
	delete(m, "$schema")
	out, err := json.Marshal(m)
	require.NoError(t, err)
	return string(out)
}

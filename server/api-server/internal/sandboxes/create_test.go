package sandboxes_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/qualanwoodard/goop/api-server/client/apiv1"
	"github.com/qualanwoodard/goop/api-server/internal/sandboxes"
	"github.com/qualanwoodard/goop/api-server/internal/sandboxes/testutils"
	"github.com/qualanwoodard/goop/api-server/internal/users"
)

// create sends POST /sandboxes to a fresh API over store and workflows; args are humatest's:
// "Name: value" strings are headers, anything else is the body.
func create(t *testing.T, store sandboxes.Store, workflows sandboxes.Workflows, args ...any) apiv1.SandboxGetResponse {
	t.Helper()
	_, api := humatest.New(t)
	api.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		next(huma.WithContext(ctx, users.NewContext(ctx.Context(), users.User{ID: "u1"})))
	})
	sandboxes.New(store, workflows, &testutils.E2B{}, time.Minute, "http://api.test").Register(api)
	res := api.Post("/sandboxes", args...)
	require.Equal(t, http.StatusOK, res.Code, "POST /sandboxes: %s", res.Body)
	var out apiv1.SandboxGetResponse
	require.NoError(t, json.Unmarshal(res.Body.Bytes(), &out))
	return out
}

func TestCreateSandboxWithoutIdempotencyKey(t *testing.T) {
	store, workflows := testutils.MemoryStore{}, &testutils.Workflows{}
	first := create(t, store, workflows, map[string]any{"repo": "  Owner/Repo "})
	second := create(t, store, workflows, map[string]any{"repo": "  Owner/Repo "})

	// Without a key, the same request twice makes two sandboxes, each bootstrapped.
	assert.NotEqual(t, first.ID, second.ID)
	assert.Len(t, store, 2)
	assert.Equal(t, []string{first.ID, second.ID}, workflows.Bootstrapped)
	// The repo is trimmed and lowercased, and no key is stored.
	assert.Equal(t, "owner/repo", first.Repo)
	assert.Equal(t, sandboxes.Spec{Repo: "owner/repo"}, store[first.ID].Spec)
	assert.Equal(t, "u1", store[first.ID].UserID, "the sandbox belongs to the request's user")
}

func TestCreateSandboxWithoutUser(t *testing.T) {
	store := testutils.MemoryStore{}
	_, api := humatest.New(t)
	sandboxes.New(store, &testutils.Workflows{}, &testutils.E2B{}, time.Minute, "http://api.test").Register(api)

	res := api.Post("/sandboxes", map[string]any{"repo": "o/r"})
	assert.Equal(t, http.StatusUnauthorized, res.Code)
	assert.Empty(t, store)
}

func TestCreateSandboxWithNewIdempotencyKey(t *testing.T) {
	store, workflows := testutils.MemoryStore{}, &testutils.Workflows{}
	out := create(t, store, workflows, "Idempotency-Key: k1", map[string]any{"repo": "o/r"})

	require.Len(t, store, 1)
	require.Contains(t, store, out.ID, "the response's id is the stored sandbox's")
	assert.Equal(t, []string{out.ID}, workflows.Bootstrapped)
	// The key is stored, so that a retry finds this sandbox.
	assert.Equal(t, sandboxes.Spec{Repo: "o/r", IdempotencyKey: "k1"}, store[out.ID].Spec)
}

func TestCreateSandboxWithExistingIdempotencyKey(t *testing.T) {
	store := testutils.MemoryStore{"ws1": {ID: "ws1", Spec: sandboxes.Spec{Repo: "o/r", IdempotencyKey: "k1"}}}
	workflows := &testutils.Workflows{}
	// A retry returns the first sandbox as it was, even when its body differs.
	out := create(t, store, workflows, "Idempotency-Key: k1", map[string]any{"repo": "o/other"})

	assert.Equal(t, apiv1.SandboxGetResponse{ID: "ws1", Repo: "o/r", VSCodeURL: "http://api.test/sandboxes/ws1/vscode", TerminalURL: "http://api.test/sandboxes/ws1/terminal", AgentURL: "http://api.test/sandboxes/ws1/agent"}, out)
	assert.Len(t, store, 1, "no new sandbox is stored")
	// Its bootstrap is started again, which Temporal turns into nothing when it already started.
	assert.Equal(t, []string{"ws1"}, workflows.Bootstrapped)
}

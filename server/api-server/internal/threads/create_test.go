package threads_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/qualanwoodard/goop/api-server/client/apiv1"
	"github.com/qualanwoodard/goop/api-server/internal/threads"
	"github.com/qualanwoodard/goop/api-server/internal/threads/testutils"
	"github.com/qualanwoodard/goop/api-server/internal/users"
)

// newAPI is a fresh API over store whose requests are from user.
func newAPI(t *testing.T, store threads.Store, user string) humatest.TestAPI {
	t.Helper()
	_, api := humatest.New(t)
	api.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		next(huma.WithContext(ctx, users.NewContext(ctx.Context(), users.User{ID: user})))
	})
	threads.New(store, threads.Investigate()).Register(api)
	return api
}

func create(t *testing.T, store threads.Store, kind string, inputs map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	return newAPI(t, store, "u1").Post("/threads", map[string]any{"kind": kind, "inputs": inputs})
}

func TestCreateThread(t *testing.T) {
	store := testutils.MemoryStore{}
	res := create(t, store, "investigate", map[string]any{"repo": "goop-labs/goop", "prompt": "How does goop resume a sandbox?"})
	require.Equal(t, http.StatusOK, res.Code, "POST /threads: %s", res.Body)
	var out apiv1.ThreadGetResponse
	require.NoError(t, json.Unmarshal(res.Body.Bytes(), &out))

	assert.Equal(t, "investigate", out.Kind)
	assert.Equal(t, "How does goop resume a sandbox?", out.Title)
	assert.Equal(t, map[string]any{"repo": "goop-labs/goop", "prompt": "How does goop resume a sandbox?"}, out.Data)
	require.Contains(t, store, out.ID)
	assert.Equal(t, "u1", store[out.ID].UserID, "the thread belongs to the request's user")
	assert.JSONEq(t, `{"repo":"goop-labs/goop","prompt":"How does goop resume a sandbox?"}`, string(store[out.ID].Data))

	// Its owner can read it back; nobody else can.
	assert.Equal(t, http.StatusOK, newAPI(t, store, "u1").Get("/threads/"+out.ID).Code)
	assert.Equal(t, http.StatusNotFound, newAPI(t, store, "u2").Get("/threads/"+out.ID).Code)
}

func TestCreateThreadTitleIsCut(t *testing.T) {
	store := testutils.MemoryStore{}
	res := create(t, store, "investigate", map[string]any{"repo": "o/r", "prompt": strings.Repeat("é", 200)})
	require.Equal(t, http.StatusOK, res.Code, "%s", res.Body)
	assert.Equal(t, strings.Repeat("é", 80)+"…", store["t1"].Title)
}

func TestCreateThreadRefusesBadInputs(t *testing.T) {
	for name, tc := range map[string]struct {
		kind   string
		inputs map[string]any
	}{
		"unknown kind":       {"deploy", map[string]any{"repo": "o/r", "prompt": "p"}},
		"repo without owner": {"investigate", map[string]any{"repo": "goop", "prompt": "p"}},
		"repo is a URL":      {"investigate", map[string]any{"repo": "https://github.com/o/r", "prompt": "p"}},
		"repo missing":       {"investigate", map[string]any{"prompt": "p"}},
		"prompt missing":     {"investigate", map[string]any{"repo": "o/r"}},
		"prompt empty":       {"investigate", map[string]any{"repo": "o/r", "prompt": ""}},
		"prompt not text":    {"investigate", map[string]any{"repo": "o/r", "prompt": 3}},
		"extra field":        {"investigate", map[string]any{"repo": "o/r", "prompt": "p", "branch": "main"}},
		"no inputs":          {"investigate", nil},
	} {
		t.Run(name, func(t *testing.T) {
			store := testutils.MemoryStore{}
			res := create(t, store, tc.kind, tc.inputs)
			assert.Equal(t, http.StatusUnprocessableEntity, res.Code, "%s", res.Body)
			assert.Empty(t, store, "nothing is stored")
		})
	}
}

func TestListThreads(t *testing.T) {
	store := testutils.MemoryStore{}
	for _, prompt := range []string{"first", "second"} {
		require.Equal(t, http.StatusOK, create(t, store, "investigate", map[string]any{"repo": "o/r", "prompt": prompt}).Code)
	}

	list := func(user string) []apiv1.ThreadGetResponse {
		res := newAPI(t, store, user).Get("/threads")
		require.Equal(t, http.StatusOK, res.Code, "GET /threads: %s", res.Body)
		var out apiv1.ThreadListResponse
		require.NoError(t, json.Unmarshal(res.Body.Bytes(), &out))
		require.NotNil(t, out.Threads, "an empty list is [], not null")
		return out.Threads
	}

	mine := list("u1")
	require.Len(t, mine, 2)
	assert.Equal(t, "second", mine[0].Title, "newest first")
	assert.Equal(t, "first", mine[1].Title)
	assert.Empty(t, list("u2"), "nobody else's threads")
}

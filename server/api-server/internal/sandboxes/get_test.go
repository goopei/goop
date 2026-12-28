package sandboxes_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/qualanwoodard/goop/api-server/client/apiv1"
	"github.com/qualanwoodard/goop/api-server/internal/sandboxes"
	"github.com/qualanwoodard/goop/api-server/internal/sandboxes/testutils"
)

// get sends GET /sandboxes/{id} to a fresh API over store. It returns the response whatever its
// status, so that tests can check failures too.
func get(t *testing.T, store sandboxes.Store, id string) *httptest.ResponseRecorder {
	t.Helper()
	_, api := humatest.New(t)
	sandboxes.New(store, &testutils.Workflows{}, &testutils.E2B{}, time.Minute, "http://api.test").Register(api)
	return api.Get("/sandboxes/" + id)
}

func TestGetSandbox(t *testing.T) {
	store := testutils.MemoryStore{}
	sandbox := create(t, store, &testutils.Workflows{}, map[string]any{"repo": "o/r"})

	res := get(t, store, sandbox.ID)
	require.Equal(t, http.StatusOK, res.Code, "GET /sandboxes/%s: %s", sandbox.ID, res.Body)
	var out apiv1.SandboxGetResponse
	require.NoError(t, json.Unmarshal(res.Body.Bytes(), &out))
	assert.Equal(t, sandbox, out)
}

func TestGetSandboxNotFound(t *testing.T) {
	res := get(t, testutils.MemoryStore{}, "non-existent")
	assert.Equal(t, http.StatusNotFound, res.Code)
}

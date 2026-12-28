package sandboxes_test

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/qualanwoodard/goop/api-server/client"
	"github.com/qualanwoodard/goop/api-server/client/apiv1"
	"github.com/qualanwoodard/goop/api-server/internal/sandboxes"
	"github.com/qualanwoodard/goop/api-server/internal/sandboxes/testutils"
	"github.com/qualanwoodard/goop/api-server/internal/users"
)

// The Go client against the real handlers: it builds requests from the same tags Huma reads.
func TestClientRoundTrip(t *testing.T) {
	store := testutils.MemoryStore{}
	_, api := humatest.New(t)
	sandboxes.New(store, &testutils.Workflows{}, &testutils.E2B{}, time.Minute, "http://api.test").Register(api)
	srv := httptest.NewServer(users.Mock(api.Adapter()))
	defer srv.Close()
	c, ctx := client.New(srv.URL, srv.Client()), context.Background()

	created, err := client.Call(ctx, c, apiv1.CreateSandbox, &apiv1.SandboxCreateInput{
		IdempotencyKey: "k1", Body: apiv1.SandboxCreateRequest{Repo: "O/R"},
	})
	require.NoError(t, err)
	assert.Equal(t, "k1", store[created.Body.ID].Spec.IdempotencyKey, "the header arrived")

	got, err := client.Call(ctx, c, apiv1.GetSandbox, &apiv1.SandboxGetInput{ID: created.Body.ID})
	require.NoError(t, err)
	assert.Equal(t, apiv1.SandboxGetResponse{
		ID: created.Body.ID, Repo: "o/r",
		VSCodeURL:   "http://api.test/sandboxes/" + created.Body.ID + "/vscode",
		TerminalURL: "http://api.test/sandboxes/" + created.Body.ID + "/terminal",
		AgentURL:    "http://api.test/sandboxes/" + created.Body.ID + "/agent",
	}, got.Body)

	_, err = client.Call(ctx, c, apiv1.GetSandbox, &apiv1.SandboxGetInput{ID: "missing"})
	var e *client.Error
	require.True(t, errors.As(err, &e), "got %v", err)
	assert.Equal(t, 404, e.Status)
}

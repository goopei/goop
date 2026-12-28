package repos_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/assert"

	"github.com/qualanwoodard/goop/api-server/internal/connect"
	"github.com/qualanwoodard/goop/api-server/internal/repos"
)

func TestListRepos(t *testing.T) {
	var session string
	for name, tc := range map[string]struct {
		err  error
		code int
		body string
	}{
		"lists them":    {nil, http.StatusOK, `"repos":["a/b","c/d"]`},
		"not connected": {connect.ErrNotConnected, http.StatusUnauthorized, "connect GitHub first"},
		"GitHub down":   {errors.New("boom"), http.StatusBadGateway, "GitHub could not be reached"},
	} {
		_, api := humatest.New(t)
		repos.New(func(_ context.Context, s string) ([]string, error) {
			session = s
			return []string{"a/b", "c/d"}, tc.err
		}).Register(api)
		res := api.Get("/repos", "Cookie: goop_session=abc")
		assert.Equal(t, tc.code, res.Code, name)
		assert.Contains(t, res.Body.String(), tc.body, name)
		assert.Equal(t, connect.SessionKey("abc"), session, "the list is the request's session's")
	}
}

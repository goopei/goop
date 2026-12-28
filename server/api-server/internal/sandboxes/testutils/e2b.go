package testutils

import (
	"context"
	"net/http"
	"time"

	"github.com/qualanwoodard/goop/e2b"
)

// E2B is a sandboxes.E2B that records the sandboxes it resumed; E2B has deleted those in Gone.
type E2B struct {
	Connected []string
	Gone      map[string]bool
}

func (e *E2B) ConnectSandbox(_ context.Context, id string, _ time.Duration) error {
	if e.Gone[id] {
		return &e2b.Error{StatusCode: http.StatusNotFound}
	}
	e.Connected = append(e.Connected, id)
	return nil
}

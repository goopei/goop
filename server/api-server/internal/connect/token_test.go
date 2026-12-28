package connect

import (
	"context"
	"errors"
	"testing"
	"time"
)

type memoryStore map[string]Connection

func (m memoryStore) Save(_ context.Context, session string, c Connection) error {
	m[session] = c
	return nil
}

func (m memoryStore) Get(_ context.Context, session, _ string) (Connection, error) {
	c, ok := m[session]
	if !ok {
		return c, ErrNotConnected
	}
	return c, nil
}

type refresher struct{ Service }

func (refresher) Refresh(_ context.Context, token string) (Connection, error) {
	return Connection{AccessToken: "new", RefreshToken: token + "2", AccessExpiresAt: time.Now().Add(time.Hour)}, nil
}

func TestToken(t *testing.T) {
	past, future := time.Now().Add(-time.Hour), time.Now().Add(time.Hour)
	store := memoryStore{
		"fresh":   {Service: "github", Account: "a", AccessToken: "old", AccessExpiresAt: future},
		"forever": {Service: "github", Account: "a", AccessToken: "old"},
		"stale":   {Service: "github", Account: "a", AccessToken: "old", AccessExpiresAt: past, RefreshToken: "r", RefreshExpiresAt: future},
		"lapsed":  {Service: "github", Account: "a", AccessToken: "old", AccessExpiresAt: past, RefreshToken: "r", RefreshExpiresAt: past},
	}
	h := New(map[string]Service{"github": refresher{}}, store, false)

	for session, want := range map[string]string{"fresh": "old", "forever": "old", "stale": "new"} {
		if got, err := h.Token(context.Background(), session, "github"); err != nil || got != want {
			t.Errorf("Token(%s) = %q, %v; want %q", session, got, err, want)
		}
	}
	// The refreshed tokens are kept, with the account they belong to.
	if c := store["stale"]; c.AccessToken != "new" || c.RefreshToken != "r2" || c.Account != "a" || c.Service != "github" {
		t.Errorf("stored after refresh = %+v", c)
	}
	for _, session := range []string{"lapsed", "nobody", ""} {
		if _, err := h.Token(context.Background(), session, "github"); !errors.Is(err, ErrNotConnected) {
			t.Errorf("Token(%q) error = %v, want ErrNotConnected", session, err)
		}
	}
}

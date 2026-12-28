package connect

import (
	"context"
	"time"
)

// Token returns a working access token for the session's sign-in to service,
// refreshing it first if it is about to expire. session is a SessionKey.
// It returns ErrNotConnected when the user has to sign in (again).
func (h *Handler) Token(ctx context.Context, session, service string) (string, error) {
	if session == "" {
		return "", ErrNotConnected
	}
	c, err := h.store.Get(ctx, session, service)
	if err != nil {
		return "", err
	}
	// A minute of margin so the token outlives the request it is about to be used for.
	if c.AccessExpiresAt.IsZero() || time.Until(c.AccessExpiresAt) > time.Minute {
		return c.AccessToken, nil
	}
	if c.RefreshToken == "" || (!c.RefreshExpiresAt.IsZero() && time.Now().After(c.RefreshExpiresAt)) {
		return "", ErrNotConnected
	}
	// shortcut: two requests refreshing at once race, and the service may reject the loser's
	// refresh token; lock the row when one session runs things in parallel.
	fresh, err := h.services[service].Refresh(ctx, c.RefreshToken)
	if err != nil {
		return "", err
	}
	fresh.Service, fresh.Account = c.Service, c.Account
	if err := h.store.Save(ctx, session, fresh); err != nil {
		return "", err
	}
	return fresh.AccessToken, nil
}

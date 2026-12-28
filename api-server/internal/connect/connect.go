// Package connect signs the user in to outside services (GitHub first) and keeps
// the credentials, so that a flow needing them asks the user only once.
// Each service and each store lives in its own package under connect/.
package connect

import (
	"context"
	"errors"
	"time"
)

// Connection is one user's sign-in to one service.
type Connection struct {
	Service string
	// Account is the user's name on the service.
	Account      string
	AccessToken  string
	RefreshToken string
	// A zero time means the token does not expire.
	AccessExpiresAt  time.Time
	RefreshExpiresAt time.Time
}

// Service is an outside service the user can sign in to with an OAuth redirect.
type Service interface {
	// AuthURL is where the browser goes for the user to approve; the service
	// sends them back to our callback with a code and the same state.
	AuthURL(state string) string
	// Exchange turns that code into a Connection.
	Exchange(ctx context.Context, code string) (Connection, error)
	// Refresh trades a refresh token for new tokens; the Connection it returns has no Account.
	Refresh(ctx context.Context, refreshToken string) (Connection, error)
}

// Store keeps connections by session and service.
type Store interface {
	Save(ctx context.Context, session string, c Connection) error
	Get(ctx context.Context, session, service string) (Connection, error)
}

var ErrNotConnected = errors.New("not connected")

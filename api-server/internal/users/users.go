// Package users says who a request is from. Middleware puts the user on the request's context;
// handlers read it with FromContext.
package users

import (
	"context"
	"net/http"
)

type User struct {
	// ID is the user's row in the users table.
	ID string
}

// Middleware puts the request's user on its context, or rejects the request.
type Middleware func(http.Handler) http.Handler

type contextKey struct{}

func NewContext(ctx context.Context, u User) context.Context {
	return context.WithValue(ctx, contextKey{}, u)
}

// FromContext returns the user Middleware put on the request; false means the request has none.
func FromContext(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(contextKey{}).(User)
	return u, ok
}

// MockID is the user every request is from until Goop has sign-in.
const MockID = "mock-user"

// Mock makes every request MockID's.
// shortcut: no authentication at all; replace it with a Middleware that reads the caller's session
// or token and loads their user, once Goop has sign-in.
func Mock(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(NewContext(r.Context(), User{ID: MockID})))
	})
}

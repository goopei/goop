// Package server is the Goop HTTP API; it mounts each service's routes.
package server

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/qualanwoodard/goop/api-server/internal/connect"
	"github.com/qualanwoodard/goop/api-server/internal/repos"
	"github.com/qualanwoodard/goop/api-server/internal/sandboxes"
	"github.com/qualanwoodard/goop/api-server/internal/threads"
	"github.com/qualanwoodard/goop/api-server/internal/users"
)

const (
	title   = "Goop API"
	version = "0.1.0"
)

type Server struct {
	// handler is the mux behind the middleware that says who each request is from.
	handler http.Handler
	api     huma.API
}

func New(wss sandboxes.Handler, ths threads.Handler, rps repos.Handler, conn *connect.Handler, user users.Middleware) *Server {
	mux := http.NewServeMux()
	s := &Server{handler: user(mux), api: humago.New(mux, huma.DefaultConfig(title, version))}
	wss.Register(s.api)
	ths.Register(s.api)
	rps.Register(s.api)
	conn.Register(s.api)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.handler.ServeHTTP(w, r)
}

func (s *Server) ListenAndServe(addr string) error {
	srv := &http.Server{Addr: addr, Handler: s, ReadHeaderTimeout: 10 * time.Second}
	return srv.ListenAndServe()
}

// OpenAPI is the spec of every mounted route.
func (s *Server) OpenAPI() *huma.OpenAPI {
	return s.api.OpenAPI()
}

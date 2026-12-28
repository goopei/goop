package connect

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

const (
	// sessionCookie identifies the browser. shortcut: the session is the user,
	// attach sessions to accounts once Goop has its own login.
	sessionCookie = "goop_session"
	// stateCookie ties a callback to the sign-in this browser started.
	stateCookie = "goop_connect_state"
)

type Handler struct {
	services      map[string]Service
	store         Store
	secureCookies bool
}

// New takes the services by the name used in their routes. secureCookies must be
// true wherever the site is served over HTTPS.
func New(services map[string]Service, store Store, secureCookies bool) *Handler {
	return &Handler{services: services, store: store, secureCookies: secureCookies}
}

// redirect is a response that sends the browser elsewhere.
type redirect struct {
	Status    int
	Location  string        `header:"Location"`
	SetCookie []http.Cookie `header:"Set-Cookie"`
}

func (h *Handler) cookie(name, value string, life time.Duration) http.Cookie {
	return http.Cookie{
		Name: name, Value: value, Path: "/", MaxAge: int(life.Seconds()),
		HttpOnly: true, Secure: h.secureCookies, SameSite: http.SameSiteLaxMode,
	}
}

func randomToken() string {
	b := make([]byte, 32)
	rand.Read(b) // never fails
	return hex.EncodeToString(b)
}

// SessionKey is what stores see in place of the session cookie, so a leaked database cannot be replayed as cookies.
func SessionKey(cookie string) string {
	sum := sha256.Sum256([]byte(cookie))
	return hex.EncodeToString(sum[:])
}

// Register adds the connect routes to api.
func (h *Handler) Register(api huma.API) {
	tags := []string{"connect"}
	huma.Register(api, huma.Operation{
		OperationID: "get-connection",
		Method:      http.MethodGet,
		Path:        "/connect/{service}",
		Tags:        tags,
	}, h.get)
	huma.Register(api, huma.Operation{
		OperationID:   "start-connection",
		Method:        http.MethodGet,
		Path:          "/connect/{service}/start",
		Tags:          tags,
		DefaultStatus: http.StatusFound,
	}, h.start)
	huma.Register(api, huma.Operation{
		OperationID:   "finish-connection",
		Method:        http.MethodGet,
		Path:          "/connect/{service}/callback",
		Tags:          tags,
		DefaultStatus: http.StatusFound,
	}, h.callback)
}

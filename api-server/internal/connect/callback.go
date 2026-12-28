package connect

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

type callbackInput struct {
	Service     string `path:"service"`
	Code        string `query:"code"`
	State       string `query:"state"`
	StateCookie string `cookie:"goop_connect_state"`
	Session     string `cookie:"goop_session"`
}

func (h *Handler) callback(ctx context.Context, in *callbackInput) (*redirect, error) {
	svc, ok := h.services[in.Service]
	if !ok {
		return nil, huma.Error404NotFound("unknown service")
	}
	// The state must be the one this browser was given, or someone else's sign-in could be planted here.
	state, encoded, _ := strings.Cut(in.StateCookie, ".")
	returnTo, err := base64.RawURLEncoding.DecodeString(encoded)
	if state == "" || err != nil || subtle.ConstantTimeCompare([]byte(state), []byte(in.State)) != 1 {
		return nil, huma.Error400BadRequest("this sign-in expired or was not started in this browser, try again")
	}
	out := &redirect{
		Status:    http.StatusFound,
		Location:  string(returnTo),
		SetCookie: []http.Cookie{h.cookie(stateCookie, "", -time.Second)},
	}
	if in.Code == "" {
		return out, nil // the user declined; the page they return to still shows them as not connected
	}

	c, err := svc.Exchange(ctx, in.Code)
	if err != nil {
		log.Printf("connect: %s: %v", in.Service, err)
		return nil, huma.Error502BadGateway("could not finish signing in to " + in.Service)
	}
	c.Service = in.Service
	session := in.Session
	if session == "" {
		session = randomToken()
		out.SetCookie = append(out.SetCookie, h.cookie(sessionCookie, session, 365*24*time.Hour))
	}
	if err := h.store.Save(ctx, SessionKey(session), c); err != nil {
		log.Printf("connect: %v", err)
		return nil, huma.Error500InternalServerError("internal error")
	}
	return out, nil
}

package connect

import (
	"context"
	"encoding/base64"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

type startInput struct {
	Service string `path:"service"`
	// ReturnTo is the page to come back to afterwards, a path on this site.
	ReturnTo string `query:"return_to"`
}

func (h *Handler) start(ctx context.Context, in *startInput) (*redirect, error) {
	svc, ok := h.services[in.Service]
	if !ok {
		return nil, huma.Error404NotFound("unknown service")
	}
	// Only a path on this site, or the callback would be an open redirect.
	if !strings.HasPrefix(in.ReturnTo, "/") || strings.HasPrefix(in.ReturnTo, "//") || strings.Contains(in.ReturnTo, `\`) {
		in.ReturnTo = "/"
	}
	state := randomToken()
	value := state + "." + base64.RawURLEncoding.EncodeToString([]byte(in.ReturnTo))
	return &redirect{
		Status:    http.StatusFound,
		Location:  svc.AuthURL(state),
		SetCookie: []http.Cookie{h.cookie(stateCookie, value, 10*time.Minute)},
	}, nil
}

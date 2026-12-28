package connect

import (
	"context"
	"errors"
	"log"

	"github.com/danielgtaylor/huma/v2"

	"github.com/qualanwoodard/goop/api-server/client/apiv1"
)

type getInput struct {
	Service string `path:"service"`
	Session string `cookie:"goop_session"`
}

type getOutput struct {
	Body apiv1.ConnectionGetResponse
}

func (h *Handler) get(ctx context.Context, in *getInput) (*getOutput, error) {
	if in.Session == "" {
		return nil, huma.Error404NotFound(ErrNotConnected.Error())
	}
	c, err := h.store.Get(ctx, SessionKey(in.Session), in.Service)
	if errors.Is(err, ErrNotConnected) {
		return nil, huma.Error404NotFound(err.Error())
	}
	if err != nil {
		log.Printf("connect: %v", err)
		return nil, huma.Error500InternalServerError("internal error")
	}
	return &getOutput{Body: apiv1.ConnectionGetResponse{Service: c.Service, Account: c.Account}}, nil
}

// Package threads keeps the record of each activity a user started, and knows what each kind of
// activity needs to start with.
package threads

import (
	"context"
	"encoding/json"

	"github.com/danielgtaylor/huma/v2"

	"github.com/qualanwoodard/goop/api-server/client/apiv1"
	"github.com/qualanwoodard/goop/api-server/internal/route"
)

type Store interface {
	Create(ctx context.Context, userID, kind, title string, data json.RawMessage) (Thread, error)
	// Get returns ErrNotFound unless thread id is userID's.
	Get(ctx context.Context, userID, id string) (Thread, error)
	// List returns userID's threads, newest first.
	List(ctx context.Context, userID string) ([]Thread, error)
}

type Handler struct {
	store Store
	kinds map[string]Kind
}

func New(store Store, kinds ...Kind) Handler {
	h := Handler{store: store, kinds: map[string]Kind{}}
	for _, k := range kinds {
		h.kinds[k.Name] = k
	}
	return h
}

func (h Handler) Register(api huma.API) {
	route.Register(api, apiv1.CreateThread, h.handleCreate)
	route.Register(api, apiv1.GetThread, h.handleGet)
	route.Register(api, apiv1.ListThreads, h.handleList)
}

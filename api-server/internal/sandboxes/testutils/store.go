// Package testutils holds test doubles for the sandboxes package, for tests in any package.
package testutils

import (
	"context"
	"fmt"

	"github.com/qualanwoodard/goop/api-server/client/apiv1"
	"github.com/qualanwoodard/goop/api-server/internal/sandboxes"
)

// MemoryStore is a sandboxes.Store in memory, by id. Ids are ws1, ws2, ... in creation order.
// It is a map, so tests can seed it with a literal and inspect what was stored.
type MemoryStore map[string]sandboxes.Sandbox

func (m MemoryStore) Create(_ context.Context, userID string, spec sandboxes.Spec) (sandboxes.Sandbox, error) {
	ws := sandboxes.Sandbox{ID: fmt.Sprintf("ws%d", len(m)+1), UserID: userID, Spec: spec}
	m[ws.ID] = ws
	return ws, nil
}

func (m MemoryStore) Get(_ context.Context, id string) (sandboxes.Sandbox, error) {
	ws, ok := m[id]
	if !ok {
		return ws, sandboxes.ErrNotFound
	}
	return ws, nil
}

func (m MemoryStore) GetByIdempotencyKey(_ context.Context, key string) (sandboxes.Sandbox, error) {
	for _, ws := range m {
		if ws.Spec.IdempotencyKey == key {
			return ws, nil
		}
	}
	return sandboxes.Sandbox{}, sandboxes.ErrNotFound
}

func (m MemoryStore) SetStatus(_ context.Context, id string, status apiv1.SandboxStatus) error {
	ws, ok := m[id]
	if !ok {
		return sandboxes.ErrNotFound
	}
	ws.Status = status
	m[id] = ws
	return nil
}

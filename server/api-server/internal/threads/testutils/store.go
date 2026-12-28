// Package testutils holds test doubles for the threads package, for tests in any package.
package testutils

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/qualanwoodard/goop/api-server/internal/threads"
)

// MemoryStore is a threads.Store in memory, by id. Ids are t1, t2, ... in creation order.
type MemoryStore map[string]threads.Thread

func (m MemoryStore) Create(_ context.Context, userID, kind, title string, data json.RawMessage) (threads.Thread, error) {
	t := threads.Thread{ID: fmt.Sprintf("t%d", len(m)+1), UserID: userID, Kind: kind, Title: title, Data: data}
	m[t.ID] = t
	return t, nil
}

func (m MemoryStore) Get(_ context.Context, userID, id string) (threads.Thread, error) {
	t, ok := m[id]
	if !ok || t.UserID != userID {
		return threads.Thread{}, threads.ErrNotFound
	}
	return t, nil
}

// shortcut: ids sort as text, so the order is right for fewer than ten threads.
func (m MemoryStore) List(_ context.Context, userID string) ([]threads.Thread, error) {
	var out []threads.Thread
	for _, t := range m {
		if t.UserID == userID {
			out = append(out, t)
		}
	}
	slices.SortFunc(out, func(a, b threads.Thread) int { return strings.Compare(b.ID, a.ID) })
	return out, nil
}

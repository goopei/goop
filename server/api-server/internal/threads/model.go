package threads

import (
	"encoding/json"
	"time"
)

// Thread is one activity a user started. It is a record, not a conversation: nothing here runs.
type Thread struct {
	ID     string
	UserID string
	Kind   string
	Title  string
	// Data is the kind's own JSON; only the kind's code looks inside.
	Data      json.RawMessage
	CreatedAt time.Time
}

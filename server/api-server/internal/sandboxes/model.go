package sandboxes

import "github.com/qualanwoodard/goop/api-server/client/apiv1"

type Sandbox struct {
	ID string
	// UserID is the user it belongs to: whoever created it.
	UserID string
	Spec   Spec
	Status apiv1.SandboxStatus
}

type Spec struct {
	Repo           string `json:"repo"`
	Ref            string `json:"ref,omitempty"`
	IdempotencyKey string `json:"idempotency_key"`
}

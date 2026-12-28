package threads

import (
	"encoding/json"

	"github.com/qualanwoodard/goop/api-server/client/apiv1"
)

func threadToResponse(t Thread) (apiv1.ThreadGetResponse, error) {
	out := apiv1.ThreadGetResponse{ID: t.ID, Kind: t.Kind, Title: t.Title, CreatedAt: t.CreatedAt}
	return out, json.Unmarshal(t.Data, &out.Data)
}

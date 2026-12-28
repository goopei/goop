// Package route registers apiv1's operations on the Huma API.
package route

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/qualanwoodard/goop/api-server/client/apiv1"
)

// Register serves op with handler; handler must take and return op's own types.
func Register[I, O any](api huma.API, op apiv1.Operation[I, O], handler func(context.Context, *I) (*O, error)) {
	huma.Register(api, huma.Operation{OperationID: op.ID, Method: op.Method, Path: op.Path, DefaultStatus: op.Status}, handler)
}

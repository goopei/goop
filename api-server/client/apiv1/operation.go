package apiv1

// Operation is one route: its method and path, and the request (I) and response (O) types whose
// Huma struct tags (path, query, header, Body) say where each field goes. The server registers it
// and the Go client calls it, so the two cannot disagree.
type Operation[I, O any] struct {
	ID     string
	Method string
	Path   string
	// Status is the success status; zero means Huma's default (200, or 204 without a body).
	Status int
}

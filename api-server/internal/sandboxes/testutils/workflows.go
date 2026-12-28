package testutils

import "context"

// Workflows is a sandboxes.Workflows that records the sandboxes it was asked to bootstrap,
// in order, repeats included.
type Workflows struct {
	Bootstrapped []string
}

func (w *Workflows) StartBootstrapSandbox(_ context.Context, sandbox string) error {
	w.Bootstrapped = append(w.Bootstrapped, sandbox)
	return nil
}

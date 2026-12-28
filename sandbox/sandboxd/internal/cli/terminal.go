package cli

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/qualanwoodard/goop/sandboxd/internal/terminal"
)

// serveTerminal serves shells opened in folder on port until ctx ends.
func serveTerminal(ctx context.Context, port int, folder string) {
	srv := &http.Server{Addr: fmt.Sprintf(":%d", port), Handler: terminal.Handler(folder)}
	go func() {
		<-ctx.Done()
		srv.Close()
	}()
	if err := srv.ListenAndServe(); ctx.Err() == nil {
		log.Printf("terminal stopped serving: %v", err)
	}
}

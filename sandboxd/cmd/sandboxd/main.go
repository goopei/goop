// Command sandboxd runs inside every sandbox; `sandboxd --help` lists its commands.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	// Root certificates for images without ca-certificates; used only when the system has none.
	_ "golang.org/x/crypto/x509roots/fallback"

	"github.com/qualanwoodard/goop/sandboxd/internal/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	err := cli.New().ExecuteContext(ctx)
	stop()
	if err != nil {
		os.Exit(1)
	}
}

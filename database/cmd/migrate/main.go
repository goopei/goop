// Command migrate manages the database schema; `migrate --help` lists its commands.
// Run it from database/, as the secrets path is relative to it.
package main

import (
	"context"
	"log"
	"os"

	"github.com/qualanwoodard/goop/database/wire"
)

func main() {
	deps, cleanup, err := wire.Initialize()
	if err != nil {
		log.Fatal(err)
	}
	err = deps.CLI.ExecuteContext(context.Background())
	cleanup()
	if err != nil {
		os.Exit(1)
	}
}

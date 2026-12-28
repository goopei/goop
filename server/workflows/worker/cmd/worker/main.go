// Command worker runs the Temporal worker that executes the workflows in internal/.
// It reads ../../deploy/config.yml and runs until interrupted.
package main

import (
	"log"

	"go.temporal.io/sdk/worker"

	"github.com/qualanwoodard/goop/workflows/worker/wire"
)

func main() {
	deps, cleanup, err := wire.Initialize()
	if err != nil {
		log.Fatal(err)
	}
	err = deps.Worker.Run(worker.InterruptCh())
	cleanup()
	if err != nil {
		log.Fatal(err)
	}
}

package main

import (
	"log"

	"github.com/qualanwoodard/goop/api-server/internal/wire"
)

func main() {
	deps, cleanup, err := wire.Initialize()
	if err != nil {
		log.Fatal(err)
	}

	// shortcut: fixed port, read it from config when this is deployed.
	log.Println("listening on :8080, docs at /docs, spec at /openapi.json")
	err = deps.Server.ListenAndServe(":8080")
	cleanup() // before log.Fatal, which skips deferred calls
	log.Fatal(err)
}

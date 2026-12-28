// Command openapi writes the API's OpenAPI spec, which the TypeScript client's types are generated from.
package main

import (
	"log"
	"os"

	"github.com/qualanwoodard/goop/api-server/internal/connect"
	"github.com/qualanwoodard/goop/api-server/internal/repos"
	"github.com/qualanwoodard/goop/api-server/internal/sandboxes"
	"github.com/qualanwoodard/goop/api-server/internal/server"
	"github.com/qualanwoodard/goop/api-server/internal/threads"
	"github.com/qualanwoodard/goop/api-server/internal/users"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: openapi <output file>")
	}
	// Routes only need registering, not serving, so the handlers get no dependencies.
	spec, err := server.New(sandboxes.New(nil, nil, nil, 0, ""), threads.New(nil), repos.New(nil), connect.New(nil, nil, false), users.Mock).OpenAPI().YAML()
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(os.Args[1], spec, 0o644); err != nil {
		log.Fatal(err)
	}
}

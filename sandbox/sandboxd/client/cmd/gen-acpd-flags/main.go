// Command gen-acpd-flags writes acpd's flags, generated from sandbox/sandboxd/client's ACPD, to the file
// its one argument names. `go generate` in sandbox/sandboxd/client runs it.
package main

import (
	"log"
	"os"

	"github.com/qualanwoodard/goop/sandboxd/client"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: gen-acpd-flags <output file>")
	}
	if err := os.WriteFile(os.Args[1], []byte(client.ACPDTypeScript()), 0o644); err != nil {
		log.Fatal(err)
	}
}

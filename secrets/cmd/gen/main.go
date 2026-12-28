// Command gen writes contract.gen.go from contract.json. Run by `go generate` in secrets/.
package main

import (
	"log"
	"os"

	"github.com/qualanwoodard/goop/secrets"
)

func main() {
	in, err := os.ReadFile("contract.json")
	if err != nil {
		log.Fatal(err)
	}
	out, err := secrets.Generate(in)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("contract.gen.go", out, 0o644); err != nil {
		log.Fatal(err)
	}
}

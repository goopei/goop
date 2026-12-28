package client

//go:generate go run ./cmd/gen-acpd-flags ../../acpd/src/flags.gen.ts

import (
	"fmt"
	"reflect"
	"strings"
)

// ACPDTypeScript is acpd's flags as TypeScript, a Commander command with each ACPD field as a
// required option: sandbox/acpd/src/flags.gen.ts. Regenerate that with `go generate` here after changing ACPD.
func ACPDTypeScript() string {
	var b strings.Builder
	b.WriteString(`// Code generated from ACPD in sandbox/sandboxd/client by ` + "`go generate`" + ` there; DO NOT EDIT.
import { Command, InvalidArgumentError } from "@commander-js/extra-typings";

/** acpd's command line. Every option is required: sandboxd, which runs acpd, sets them all. */
export function acpdCommand() {
  return new Command("acpd")
`)
	for _, f := range fields(reflect.TypeFor[ACPD]()) {
		name, usage := f.Tag.Get("flag"), f.Tag.Get("usage")
		parse := ""
		switch f.Type.Kind() {
		case reflect.String:
		case reflect.Int:
			parse = ", parseInteger"
		default:
			panic(fmt.Sprintf("client: ACPD.%s: unsupported flag type %s", f.Name, f.Type))
		}
		fmt.Fprintf(&b, "    .requiredOption(%q, %q%s)\n", "--"+name+" <value>", usage, parse)
	}
	b.WriteString(`    .allowExcessArguments(false);
}

function parseInteger(value: string): number {
  const n = Number(value);
  if (value === "" || !Number.isInteger(n)) throw new InvalidArgumentError("not an integer");
  return n;
}
`)
	return b.String()
}

package secrets

//go:generate go run ./cmd/gen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// Generate turns contract.json into contract.gen.go: a constant for each secret, file and reader,
// and what each reader may read. Regenerate with `go generate` after changing contract.json.
func Generate(contractJSON []byte) ([]byte, error) {
	type entry struct {
		About    string   `json:"about"`
		Readers  []string `json:"readers"`
		Optional bool     `json:"optional"`
	}
	var c struct {
		Secrets      map[string]entry `json:"secrets"`
		Files        map[string]entry `json:"files"`
		DeployEnv    []string         `json:"deploy_env"`
		TerraformEnv []string         `json:"terraform_env"`
	}
	dec := json.NewDecoder(bytes.NewReader(contractJSON))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("contract.json: %w", err)
	}

	var b strings.Builder
	b.WriteString("// Code generated from contract.json by `go generate`; DO NOT EDIT.\n\npackage secrets\n")
	readers := map[string]*access{}
	consts := func(doc string, entries map[string]entry, add func(a *access, name string, e entry)) error {
		fmt.Fprintf(&b, "\n// %s\nconst (\n", doc)
		for _, name := range slices.Sorted(maps.Keys(entries)) {
			e := entries[name]
			if len(e.Readers) == 0 {
				return fmt.Errorf("contract.json: %s has no readers", name)
			}
			if e.About != "" {
				fmt.Fprintf(&b, "// %s\n", e.About)
			}
			fmt.Fprintf(&b, "%s = %q // %s\n", ident(name), name, strings.Join(e.Readers, ", "))
			for _, r := range e.Readers {
				if readers[r] == nil {
					readers[r] = &access{}
				}
				add(readers[r], name, e)
			}
		}
		b.WriteString(")\n")
		return nil
	}
	if err := consts("The named secrets: local.json, and production.json in production.", c.Secrets, func(a *access, name string, e entry) {
		if e.Optional {
			a.optional = append(a.optional, name)
		} else {
			a.required = append(a.required, name)
		}
	}); err != nil {
		return nil, err
	}
	if err := consts("The secrets that are files of their own, beside local.json.", c.Files, func(a *access, name string, _ entry) {
		a.files = append(a.files, name)
	}); err != nil {
		return nil, err
	}

	b.WriteString("\n// The parts of Goop that read secrets.\nconst (\n")
	for _, r := range slices.Sorted(maps.Keys(readers)) {
		fmt.Fprintf(&b, "%s Reader = %q\n", ident(r), r)
	}
	b.WriteString(")\n\n// contract is what each reader may read.\nvar contract = map[Reader]access{\n")
	for _, r := range slices.Sorted(maps.Keys(readers)) {
		a := readers[r]
		fmt.Fprintf(&b, "%s: {required: %#v, optional: %#v, files: %#v},\n", ident(r), a.required, a.optional, a.files)
	}
	fmt.Fprintf(&b, "}\n\n// What infra/deploy/.env and Terraform's environment hold; nothing in Go reads them.\nvar (\ndeployEnv = %#v\nterraformEnv = %#v\n)\n", c.DeployEnv, c.TerraformEnv)
	return format.Source([]byte(b.String()))
}

var initialisms = []string{"API", "AWS", "E2B", "GHCR", "ID", "LLM", "PEM", "URL"}

// ident is name as an exported Go identifier: E2B_API_KEY is E2BAPIKey, api-server is APIServer.
func ident(name string) string {
	var b strings.Builder
	for _, w := range regexp.MustCompile(`[^A-Za-z0-9]+`).Split(strings.ToUpper(name), -1) {
		switch {
		case w == "GITHUB":
			b.WriteString("GitHub")
		case w == "OPENAI":
			b.WriteString("OpenAI")
		case slices.Contains(initialisms, w) || w == "":
			b.WriteString(w)
		default:
			b.WriteString(w[:1] + strings.ToLower(w[1:]))
		}
	}
	return b.String()
}

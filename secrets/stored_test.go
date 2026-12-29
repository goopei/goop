package secrets

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Everything in encrypted/ is committed, so a file put there and not yet encrypted must fail here
// rather than reach git: sops marks what it has encrypted.
func TestEncryptedFilesAreEncrypted(t *testing.T) {
	files, err := filepath.Glob("encrypted/*")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		// JSON and binary files carry a "sops" object, dotenv files sops_ lines; both name the age recipients.
		if !bytes.Contains(data, []byte("sops")) || !bytes.Contains(data, []byte("age1")) {
			t.Errorf("%s is not encrypted: run `sops encrypt -i %s` before committing it", path, path)
		}
	}
}

// What is stored must be what contract.json says is read. sops encrypts values and leaves names
// readable, so this needs no key. A file not yet written is skipped: production is set up in steps.
func TestStoredMatchesContract(t *testing.T) {
	var required, optional []string
	for _, a := range contract {
		required, optional = append(required, a.required...), append(optional, a.optional...)
	}
	if data, err := os.ReadFile("encrypted/production.json"); err == nil {
		var stored map[string]json.RawMessage
		if err := json.Unmarshal(data, &stored); err != nil {
			t.Fatal(err)
		}
		delete(stored, "sops")
		same(t, "encrypted/production.json", slices.Collect(maps.Keys(stored)), required, optional)
	}
	for file, want := range map[string][]string{"production.env": deployEnv, "terraform.env": terraformEnv} {
		if data, err := os.ReadFile("encrypted/" + file); err == nil {
			same(t, "encrypted/"+file, envNames(data), want, nil)
		}
	}
}

// The readers that are not Go say what they read in their own files; those must match too.
func TestOtherReadersMatchContract(t *testing.T) {
	read := func(path string) []byte {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	found := func(data []byte, pattern string) (names []string) {
		for _, m := range regexp.MustCompile(pattern).FindAllSubmatch(data, -1) {
			names = append(names, string(m[1]))
		}
		return names
	}
	// TAG is no secret: deploy.sh sets it to the commit it deploys.
	same(t, "infra/deploy/compose.yml", found(read("../infra/deploy/compose.yml"), `\$\{([A-Z_]+)`), deployEnv, []string{"TAG"})
	same(t, "infra/deploy/.env.example", envNames(read("../infra/deploy/.env.example")), deployEnv, nil)

	same(t, "infra/deploy/deploy.sh", found(read("../infra/deploy/deploy.sh"), `--extract '\["([A-Z_]+)"\]'`), contract[Deploy].required, nil)

	makefile := read("../server/llm-gateway/deploy/Makefile")
	gateway := append(strings.Fields(string(regexp.MustCompile(`PROVIDER_KEYS := (.*)`).FindSubmatch(makefile)[1])),
		found(makefile, `jq -er \.([A-Z_]+)`)...)
	same(t, "server/llm-gateway/deploy/Makefile", gateway, contract[LLMGateway].required, contract[LLMGateway].optional)
}

// envNames is the names a dotenv file sets, without the sops_ lines sops adds to one it encrypted.
func envNames(data []byte) (names []string) {
	for _, m := range regexp.MustCompile(`(?m)^([A-Za-z_][A-Za-z0-9_]*)=`).FindAllSubmatch(data, -1) {
		if name := string(m[1]); !strings.HasPrefix(name, "sops_") {
			names = append(names, name)
		}
	}
	return names
}

// same fails unless got has every name in required and nothing outside required and optional.
func same(t *testing.T, where string, got, required, optional []string) {
	t.Helper()
	for _, name := range required {
		if !slices.Contains(got, name) {
			t.Errorf("%s lacks %s, which secrets/contract.json has", where, name)
		}
	}
	for _, name := range got {
		if !slices.Contains(required, name) && !slices.Contains(optional, name) {
			t.Errorf("%s has %s, which secrets/contract.json does not", where, name)
		}
	}
}

package config

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/qualanwoodard/goop/secrets"
)

func TestParse(t *testing.T) {
	values := map[string]string{"KEY": `a"b: c`}
	lookup := func(name string) (string, error) {
		if v, ok := values[name]; ok {
			return v, nil
		}
		return "", errors.New("unset")
	}

	cfg, err := parse([]byte("registry:\n  password: \"{{ secrets['KEY'] }}\"\n  host: h\n"), lookup)
	if err != nil || cfg.Registry.Password != `a"b: c` || cfg.Registry.Host != "h" {
		t.Errorf("parse = %+v, %v", cfg, err)
	}
	if _, err := parse([]byte("registry:\n  password: \"{{ secrets['NOPE'] }}\"\n"), lookup); err == nil {
		t.Error("parse with an unset secret = nil error, want an error")
	}
	// The real file must load with the secrets secrets/contract.json gives the worker, and no others.
	if cfg, err := Load("../../../deploy/config.yml", secrets.Fake(secrets.Worker).Get); err != nil || cfg.Registry.Host == "" || cfg.E2B.APIURL == "" {
		t.Errorf("Load = %+v, %v", cfg, err)
	}
}

// Production's copy differs from config.yml only in where Temporal and the API server are.
func TestProductionMatchesLocal(t *testing.T) {
	x := secrets.Fake(secrets.Worker).Get
	local, err := Load("../../../deploy/config.yml", x)
	if err != nil {
		t.Fatal(err)
	}
	prod, err := Load("../../../deploy/config.production.yml", x)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(prod.Temporal.Address+prod.API.URL, "localhost") {
		t.Errorf("production points at localhost: %q, %q", prod.Temporal.Address, prod.API.URL)
	}
	prod.Temporal, prod.API = local.Temporal, local.API
	if !reflect.DeepEqual(local, prod) {
		t.Errorf("config.production.yml has drifted from config.yml:\n%+v\n%+v", local, prod)
	}
}

// Settings sandboxd needs, or that would break keepalive, fail at load rather than in a sandbox.
func TestLoadRejectsBadSettings(t *testing.T) {
	real, err := os.ReadFile("../../../deploy/config.yml")
	if err != nil {
		t.Fatal(err)
	}
	for name, edit := range map[string][2]string{
		"short sha256":                {"sha256: b433", "sha256: abc"},
		"acp on the editor's port":    {"port: 3001", "port: 3000"},
		"terminal on acp's port":      {"port: 3002", "port: 3001"},
		"extension not past interval": {"extension: 5m", "extension: 1m"},
		"no temporal address":         {"address: localhost:7233", "address: \"\""},
		"default base not pinned":     {"ubuntu-24.04@sha256:", "ubuntu-24.04#"},
		"no adapters version":         {"acp_adapters_version: ", "acp_adapters_version: \"\" # "},
	} {
		path := filepath.Join(t.TempDir(), "config.yml")
		os.WriteFile(path, []byte(strings.Replace(string(real), edit[0], edit[1], 1)), 0o600)
		if _, err := Load(path, func(string) (string, error) { return "x", nil }); err == nil {
			t.Errorf("%s: Load = nil error, want an error", name)
		}
	}
}

package config

import (
	"errors"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	secrets := map[string]string{"KEY": `a"b: c`}
	lookup := func(name string) (string, error) {
		if v, ok := secrets[name]; ok {
			return v, nil
		}
		return "", errors.New("unset")
	}

	cfg, err := parse([]byte("e2b:\n  api_key: \"{{ secrets['KEY'] }}\"\n  template: t\n"), lookup)
	if err != nil || cfg.E2B.APIKey != `a"b: c` {
		t.Errorf("parse = %+v, %v", cfg, err)
	}
	if _, err := parse([]byte("e2b:\n  api_key: \"{{ secrets['NOPE'] }}\"\n"), lookup); err == nil {
		t.Error("parse with an unset secret = nil error, want an error")
	}
	// The real file must load once its secrets are given.
	if cfg, err := Load("../../deploy/config.yml", func(string) (string, error) { return "x", nil }); err != nil {
		t.Errorf("Load = %+v, %v", cfg, err)
	}
	// So must production's copy, with the SQL console off and no URL left on localhost.
	cfg, err = Load("../../deploy/config.production.yml", func(string) (string, error) { return "x", nil })
	if err != nil || cfg.Dev.SQLConsole || !strings.HasPrefix(cfg.API.PublicURL, "https://") ||
		!strings.HasPrefix(cfg.GitHub.CallbackURL, cfg.API.PublicURL+"/") || strings.Contains(cfg.Temporal.Address, "localhost") {
		t.Errorf("Load production = %+v, %v", cfg, err)
	}
}

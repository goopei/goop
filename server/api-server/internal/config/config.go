// Package config reads the API server's configuration file, deploy/config.yml.
package config

import (
	"fmt"
	"os"
	"regexp"
	"time"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	API struct {
		// PublicURL is the API's root as browsers reach it; links the API hands out start with it.
		PublicURL string `yaml:"public_url"`
	} `yaml:"api"`
	E2B struct {
		APIURL        string `yaml:"api_url"`
		APIKey        string `yaml:"api_key"`
		SandboxDomain string `yaml:"sandbox_domain"`
	} `yaml:"e2b"`
	Sandboxes struct {
		// ResumeTimeout is how long a sandbox opened again runs waiting for someone to connect.
		ResumeTimeout time.Duration `yaml:"resume_timeout"`
	} `yaml:"sandboxes"`
	GitHub struct {
		URL          string `yaml:"url"`
		APIURL       string `yaml:"api_url"`
		ClientID     string `yaml:"client_id"`
		ClientSecret string `yaml:"client_secret"`
		CallbackURL  string `yaml:"callback_url"`
	} `yaml:"github"`
	Connect struct {
		// EncryptionKey is 32 random bytes in base64; it encrypts stored tokens.
		EncryptionKey string `yaml:"encryption_key"`
	} `yaml:"connect"`
	Postgres struct {
		URL string `yaml:"url"`
	} `yaml:"postgres"`
	Temporal struct {
		// Address is the Temporal frontend, host:port.
		Address string `yaml:"address"`
	} `yaml:"temporal"`
	Dev struct {
		// SQLConsole mounts POST /dev/sql, which runs any SQL it is sent. Never set it where the API is public.
		SQLConsole bool `yaml:"sql_console"`
	} `yaml:"dev"`
}

// Load reads the file at path, replacing each {{ secrets['NAME'] }} with what secret returns for NAME.
func Load(path string, secret func(name string) (string, error)) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	return parse(data, secret)
}

var secretRef = regexp.MustCompile(`\{\{\s*secrets\['([^']+)'\]\s*\}\}`)

func parse(data []byte, secret func(string) (string, error)) (Config, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return Config{}, err
	}
	// Secrets go into the parsed values, not the text, so a secret can never change the YAML's structure.
	if err := resolve(&doc, secret); err != nil {
		return Config{}, err
	}
	var cfg Config
	return cfg, doc.Decode(&cfg)
}

func resolve(n *yaml.Node, secret func(string) (string, error)) error {
	var failed error
	if n.Kind == yaml.ScalarNode {
		n.Value = secretRef.ReplaceAllStringFunc(n.Value, func(ref string) string {
			name := secretRef.FindStringSubmatch(ref)[1]
			v, err := secret(name)
			if err != nil {
				failed = fmt.Errorf("config: %w", err)
			}
			return v
		})
	}
	for _, c := range n.Content {
		if err := resolve(c, secret); err != nil {
			return err
		}
	}
	return failed
}

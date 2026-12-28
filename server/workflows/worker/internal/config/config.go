// Package config reads the worker's configuration file, ../deploy/config.yml, as ../api-server/config
// reads the API server's.
package config

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/qualanwoodard/goop/sandboxd/client"
)

type Config struct {
	Temporal struct {
		// Address is the Temporal frontend, host:port.
		Address string `yaml:"address"`
	} `yaml:"temporal"`
	API struct {
		// URL is the API server as the worker reaches it.
		URL string `yaml:"url"`
	} `yaml:"api"`
	E2B struct {
		APIURL        string `yaml:"api_url"`
		APIKey        string `yaml:"api_key"`
		SandboxDomain string `yaml:"sandbox_domain"`
	} `yaml:"e2b"`
	Registry     Registry     `yaml:"registry"`
	SandboxImage SandboxImage `yaml:"sandbox_image"`
	Sandboxd     Sandboxd     `yaml:"sandboxd"`
	KeepAlive    KeepAlive    `yaml:"keepalive"`
}

// SandboxImage is what every sandbox's template is built from: a base image (the repo's
// devcontainer, or DefaultBase without one) plus the acp-adapters layer (../../acp-adapters).
type SandboxImage struct {
	// DefaultBase is the base for repos without a .devcontainer, pinned by digest.
	DefaultBase string `yaml:"default_base"`
	// ACPAdaptersVersion is the tag of <registry>/acp-adapters to add to every base.
	ACPAdaptersVersion string `yaml:"acp_adapters_version"`
}

// Sandboxd is the agent the worker installs in every sandbox, and every setting it runs with:
// sandboxd keeps none of its own, so the methods below turn these into its flags.
type Sandboxd struct {
	// Path is the linux/amd64 sandboxd binary, relative to the worker's working directory.
	Path string `yaml:"path"`
	// ACPDPath is acpd bundled into one file, uploaded beside sandboxd; relative to the working directory.
	ACPDPath string `yaml:"acpd_path"`
	VSCode   struct {
		Version string `yaml:"version"`
		SHA256  string `yaml:"sha256"`
		Port    int    `yaml:"port"`
	} `yaml:"vscode"`
	ACP struct {
		Port int `yaml:"port"`
		// Env is the agent's credentials, set in sandboxd start's environment: secrets, so not flags.
		Env map[string]string `yaml:"env"`
	} `yaml:"acp"`
	Terminal struct {
		Port int `yaml:"port"`
	} `yaml:"terminal"`
}

func (s Sandboxd) VSCodeInstall() client.VSCodeInstall {
	return client.VSCodeInstall{Version: s.VSCode.Version, SHA256: s.VSCode.SHA256}
}

// Start runs the agent with the editor opening folder (absolute; empty for none).
func (s Sandboxd) Start(folder string) client.Start {
	return client.Start{
		VSCodeVersion: s.VSCode.Version,
		VSCodePort:    s.VSCode.Port,
		VSCodeFolder:  folder,
		ACPPort:       s.ACP.Port,
		TerminalPort:  s.Terminal.Port,
	}
}

func (s Sandboxd) Connections() client.Connections { return s.Start("").Connections() }

// KeepAlive is how sandboxes are kept running: see keepalive in deploy/config.yml.
type KeepAlive struct {
	Interval  time.Duration `yaml:"interval"`
	Extension time.Duration `yaml:"extension"`
}

// Registry is where built devcontainer images and their build cache are pushed, and how to log in.
type Registry struct {
	Host string `yaml:"host"`
	// Namespace is the account or org under Host that holds the images; the login must be able to write to it.
	Namespace string `yaml:"namespace"`
	Username  string `yaml:"username"`
	Password  string `yaml:"password"`
}

// Load reads the file at path, replacing each {{ secrets['NAME'] }} with what secret returns for NAME.
func Load(path string, secret func(name string) (string, error)) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	cfg, err := parse(data, secret)
	if err != nil {
		return Config{}, err
	}
	// Without these, image names lose their registry and silently fall back to Docker Hub.
	if cfg.Registry.Host == "" || cfg.Registry.Namespace == "" {
		return Config{}, fmt.Errorf("config: %s: registry.host and registry.namespace are required", path)
	}
	if cfg.Temporal.Address == "" || cfg.API.URL == "" {
		return Config{}, fmt.Errorf("config: %s: temporal.address and api.url are required", path)
	}
	if i := cfg.SandboxImage; !strings.Contains(i.DefaultBase, "@sha256:") || i.ACPAdaptersVersion == "" {
		return Config{}, fmt.Errorf("config: %s: sandbox_image.default_base (pinned by @sha256:) and .acp_adapters_version are required, got %+v", path, i)
	}
	if err := cfg.Sandboxd.validate(); err != nil {
		return Config{}, fmt.Errorf("config: %s: %w", path, err)
	}
	if k := cfg.KeepAlive; k.Interval <= 0 || k.Extension <= k.Interval {
		return Config{}, fmt.Errorf("config: %s: keepalive.interval must be positive and keepalive.extension longer, got %+v", path, k)
	}
	return cfg, nil
}

var sha256Hex = regexp.MustCompile(`^[0-9a-f]{64}$`)

// validate checks every setting sandboxd needs: it requires them all, and an empty one would only
// fail later, inside a sandbox.
func (s Sandboxd) validate() error {
	if s.Path == "" || s.ACPDPath == "" {
		return fmt.Errorf("sandboxd.path and sandboxd.acpd_path are required")
	}
	if v := s.VSCode; v.Version == "" || !sha256Hex.MatchString(v.SHA256) || v.Port <= 0 {
		return fmt.Errorf("sandboxd.vscode.version, .sha256 (64 lowercase hex) and .port are required, got %+v", v)
	}
	if a := s.ACP; a.Port <= 0 || a.Port == s.VSCode.Port {
		return fmt.Errorf("sandboxd.acp.port (not vscode's) is required, got %+v", a)
	}
	if p := s.Terminal.Port; p <= 0 || p == s.VSCode.Port || p == s.ACP.Port {
		return fmt.Errorf("sandboxd.terminal.port (not vscode's or acp's) is required, got %d", p)
	}
	return nil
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

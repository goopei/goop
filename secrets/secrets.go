// Package secrets loads secrets by name.
package secrets

import (
	"encoding/json"
	"fmt"
	"os"
)

// Store gives the value of a named secret. Local development uses File;
// production will use a Store backed by a secret manager.
type Store interface {
	Get(name string) (string, error)
}

// File is a Store read from a JSON file of {"NAME": "value"} pairs.
type File map[string]string

func OpenFile(path string) (File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("secrets: %w", err)
	}
	var f File
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("secrets: %s: %w", path, err)
	}
	return f, nil
}

func (f File) Get(name string) (string, error) {
	v, ok := f[name]
	if !ok {
		return "", fmt.Errorf("secrets: %q is not set", name)
	}
	return v, nil
}

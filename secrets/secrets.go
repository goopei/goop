// Package secrets is how Goop's projects read secrets. contract.json says which secrets exist and
// which part of Goop reads each; contract.gen.go is that contract as Go.
package secrets

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Store gives the value of a named secret. Code that needs secrets takes a Store.
type Store interface {
	Get(name string) (string, error)
}

// Reader is a part of Goop that reads secrets: one of the constants in contract.gen.go.
type Reader string

// access is what contract.json lets one reader read.
type access struct{ required, optional, files []string }

// Set is the secrets one reader may read, and no others.
type Set struct {
	reader Reader
	dir    string
	values map[string]string
}

// Open reads the JSON file of {"NAME": "value"} pairs at path for reader. It fails if the file
// lacks a secret the contract says reader needs, so that is found at startup and not at first use.
func Open(path string, reader Reader) (*Set, error) {
	a, ok := contract[reader]
	if !ok {
		return nil, fmt.Errorf("secrets: no reader %q in contract.json", reader)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("secrets: %w", err)
	}
	s := &Set{reader: reader, dir: filepath.Dir(path)}
	if err := json.Unmarshal(data, &s.values); err != nil {
		return nil, fmt.Errorf("secrets: %s: %w", path, err)
	}
	var missing []string
	for _, name := range a.required {
		if _, ok := s.values[name]; !ok {
			missing = append(missing, name)
		}
	}
	if missing != nil {
		return nil, fmt.Errorf("secrets: %s lacks %s, which %s needs", path, strings.Join(missing, ", "), reader)
	}
	return s, nil
}

// Fake is a Set for tests in which every secret reader may read is "x". It has no files.
func Fake(reader Reader) *Set {
	s := &Set{reader: reader, values: map[string]string{}}
	for _, name := range slices.Concat(contract[reader].required, contract[reader].optional) {
		s.values[name] = "x"
	}
	return s
}

func (s *Set) Get(name string) (string, error) {
	a := contract[s.reader]
	if !slices.Contains(a.required, name) && !slices.Contains(a.optional, name) {
		return "", s.denied(name)
	}
	v, ok := s.values[name]
	if !ok {
		return "", fmt.Errorf("secrets: %q is not set", name)
	}
	return v, nil
}

// File reads a secret that is a file of its own, beside the file Open read.
func (s *Set) File(name string) ([]byte, error) {
	if !slices.Contains(contract[s.reader].files, name) {
		return nil, s.denied(name)
	}
	return os.ReadFile(filepath.Join(s.dir, name))
}

func (s *Set) denied(name string) error {
	return fmt.Errorf("secrets: %q is not %s's to read: add %s to its readers in secrets/contract.json and run go generate", name, s.reader, s.reader)
}

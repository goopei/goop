package secrets

import (
	"bytes"
	"os"
	"path/filepath"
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

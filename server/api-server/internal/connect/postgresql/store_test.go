package postgresql

import (
	"bytes"
	"testing"
)

func TestSeal(t *testing.T) {
	s, err := New(nil, bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatal(err)
	}
	sealed := s.seal("token")
	if bytes.Contains(sealed, []byte("token")) || bytes.Equal(sealed, s.seal("token")) {
		t.Error("seal left the token readable or repeated a ciphertext")
	}
	if got, err := s.open(sealed); err != nil || got != "token" {
		t.Errorf("open = %q, %v; want token", got, err)
	}
	other, _ := New(nil, bytes.Repeat([]byte{2}, 32))
	if _, err := other.open(sealed); err == nil {
		t.Error("open with another key = nil error, want an error")
	}
	if _, err := New(nil, []byte("short")); err == nil {
		t.Error("New with a short key = nil error, want an error")
	}
}

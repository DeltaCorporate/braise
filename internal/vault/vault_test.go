package vault

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func newVault(t *testing.T, fill byte) *Vault {
	t.Helper()
	v, err := New(bytes.Repeat([]byte{fill}, KeySize))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestSealOpen(t *testing.T) {
	v := newVault(t, 1)
	sealed := v.Seal("row:1", []byte("fake-value"))
	if bytes.Contains(sealed, []byte("fake-value")) {
		t.Fatal("the value is readable")
	}
	if bytes.Equal(sealed, v.Seal("row:1", []byte("fake-value"))) {
		t.Fatal("two seals of the same value must differ")
	}
	plain, err := v.Open("row:1", sealed)
	if err != nil || string(plain) != "fake-value" {
		t.Fatalf("%q %v", plain, err)
	}
}

func TestOpenRefuses(t *testing.T) {
	v := newVault(t, 1)
	sealed := v.Seal("row:1", []byte("fake-value"))
	altered := bytes.Clone(sealed)
	altered[len(altered)-1] ^= 1
	for name, open := range map[string]func() ([]byte, error){
		"moved":     func() ([]byte, error) { return v.Open("row:2", sealed) },
		"altered":   func() ([]byte, error) { return v.Open("row:1", altered) },
		"truncated": func() ([]byte, error) { return v.Open("row:1", sealed[:5]) },
		"other key": func() ([]byte, error) { return newVault(t, 2).Open("row:1", sealed) },
	} {
		if _, err := open(); !errors.Is(err, ErrOpen) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestLoadKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "master.key")
	if _, err := LoadKey(path); err == nil {
		t.Fatal("a missing key must be an error")
	}
	os.WriteFile(path, []byte(GenerateKey()+"\n"), 0o600)
	a, err := LoadKey(path)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := LoadKey(path)
	if !bytes.Equal(a.ID(), b.ID()) || bytes.Equal(a.ID(), newVault(t, 1).ID()) {
		t.Fatal("the key id must identify the key")
	}
	os.WriteFile(path, []byte("c2hvcnQ="), 0o600)
	if _, err := LoadKey(path); err == nil {
		t.Fatal("a short key must be refused")
	}
}

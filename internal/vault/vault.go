// Package vault encrypts everything secret that touches the disk.
package vault

import (
	"bytes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"os"

	"golang.org/x/crypto/chacha20poly1305"
)

// KeySize is the length of a master key, in bytes.
const KeySize = 32

// ErrOpen is returned when a sealed value was altered, moved, or sealed with another key.
var ErrOpen = errors.New("sealed data cannot be opened")

// Vault seals and opens values with keys derived from one master key.
type Vault struct {
	aead cipher.AEAD
	id   []byte
}

// New derives the working keys from a master key.
func New(master []byte) (*Vault, error) {
	if len(master) != KeySize {
		return nil, fmt.Errorf("a master key has %d bytes, this one has %d", KeySize, len(master))
	}
	key, err := hkdf.Key(sha256.New, master, nil, "braise v1 seal", chacha20poly1305.KeySize)
	if err != nil {
		return nil, err
	}
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, err
	}
	id, err := hkdf.Key(sha256.New, master, nil, "braise v1 key id", 16)
	if err != nil {
		return nil, err
	}
	return &Vault{aead: aead, id: id}, nil
}

// ID identifies the master key without revealing anything about it.
func (v *Vault) ID() []byte { return bytes.Clone(v.id) }

// Seal encrypts plain. The context is authenticated: opening needs the same one, so a
// sealed value copied to another row is unreadable.
func (v *Vault) Seal(context string, plain []byte) []byte {
	nonce := make([]byte, v.aead.NonceSize(), v.aead.NonceSize()+len(plain)+v.aead.Overhead())
	rand.Read(nonce)
	return v.aead.Seal(nonce, nonce, plain, []byte(context))
}

// Open decrypts what Seal produced with the same context.
func (v *Vault) Open(context string, sealed []byte) ([]byte, error) {
	n := v.aead.NonceSize()
	if len(sealed) < n {
		return nil, ErrOpen
	}
	plain, err := v.aead.Open(nil, sealed[:n], sealed[n:], []byte(context))
	if err != nil {
		return nil, ErrOpen
	}
	return plain, nil
}

// GenerateKey returns a new master key in its file format.
func GenerateKey() string {
	key := make([]byte, KeySize)
	rand.Read(key)
	return base64.StdEncoding.EncodeToString(key)
}

// LoadKey reads a master key file.
func LoadKey(path string) (*Vault, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("master key: %w", err)
	}
	key, err := base64.StdEncoding.DecodeString(string(bytes.TrimSpace(raw)))
	if err != nil || len(key) != KeySize {
		return nil, fmt.Errorf("master key: %s does not hold a key made by the keygen command", path)
	}
	return New(key)
}

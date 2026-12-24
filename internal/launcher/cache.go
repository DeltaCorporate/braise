package launcher

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/DeltaCorporate/braise/internal/brand"
	"github.com/DeltaCorporate/braise/internal/proto"
	"github.com/DeltaCorporate/braise/internal/vault"
)

// memory is what survives a restart of the container.
type memory struct {
	State    *proto.State     `json:"state"`    // last state received
	Good     []item           `json:"good"`     // last values the application worked with
	Refused  map[int64]string `json:"refused"`  // versions the application failed with
	OffsetMS int64            `json:"offsetMs"` // server clock minus ours
}

// cache keeps the memory on disk, sealed with a key derived from the token: the file alone is
// useless, and so is an old file once the token has changed.
type cache struct {
	path  string
	vault *vault.Vault
}

const cacheContext = "launcher cache"

func newCache(dir, token string) (*cache, error) {
	if dir == "" {
		return nil, nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	key := sha256.Sum256([]byte("braise v1 launcher cache " + token))
	v, err := vault.New(key[:])
	if err != nil {
		return nil, err
	}
	return &cache{path: filepath.Join(dir, brand.Slug+".cache"), vault: v}, nil
}

func (c *cache) load() (memory, error) {
	m := memory{Refused: map[int64]string{}}
	if c == nil {
		return m, nil
	}
	sealed, err := os.ReadFile(c.path)
	if errors.Is(err, os.ErrNotExist) {
		return m, nil
	}
	if err != nil {
		return m, err
	}
	plain, err := c.vault.Open(cacheContext, sealed)
	if err != nil {
		return m, errors.New("the local copy was made with another token, it is ignored")
	}
	err = json.Unmarshal(plain, &m)
	if m.Refused == nil {
		m.Refused = map[int64]string{}
	}
	return m, err
}

func (c *cache) save(m memory) error {
	if c == nil {
		return nil
	}
	plain, err := json.Marshal(m)
	if err != nil {
		return err
	}
	tmp := c.path + ".new"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(c.vault.Seal(cacheContext, plain))
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp, c.path)
}

func (c *cache) wipe() {
	if c != nil {
		os.Remove(c.path)
	}
}

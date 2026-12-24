package launcher

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/DeltaCorporate/braise/internal/brand"
)

// hotFile is the file the application reads again when a live value changes. It sits in
// memory, never on a disk.
type hotFile struct {
	dir, path, ack string
	release        int
}

func hotDir(wanted string) (string, error) {
	dir := wanted
	if dir == "" {
		dir = "/dev/shm"
		if !needsTmpfs {
			dir = os.TempDir() // development machines without tmpfs
		}
	}
	if needsTmpfs && !isTmpfs(dir) {
		return "", fmt.Errorf("%sHOT_DIR: %s is not a tmpfs, live values must not touch a disk. Mount one, or set %sHOT=off", brand.EnvPrefix, dir, brand.EnvPrefix)
	}
	return dir, nil
}

func newHotFile(parent string) (*hotFile, error) {
	dir, err := os.MkdirTemp(parent, brand.Slug+"-")
	if err != nil {
		return nil, fmt.Errorf("live values: %w", err)
	}
	return &hotFile{dir: dir, path: filepath.Join(dir, "values.json"), ack: filepath.Join(dir, "ack")}, nil
}

func (h *hotFile) remove() { os.RemoveAll(h.dir) }

// write replaces the file in one step: a reader sees the old content or the new one.
func (h *hotFile) write(vars []item) error {
	h.release++
	values, removed := map[string]string{}, []string{}
	for _, v := range vars {
		if v.Hot && v.Gone {
			removed = append(removed, v.Name)
		} else if v.Hot {
			values[v.Name] = v.Value
		}
	}
	data, err := json.Marshal(map[string]any{"release": strconv.Itoa(h.release), "values": values, "removed": removed})
	if err != nil {
		return err
	}
	tmp := h.path + ".new"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("live values: %w", err)
	}
	return os.Rename(tmp, h.path)
}

// answer is what the application says about the file it read.
type answer struct {
	Release string            `json:"release"`
	Refused map[string]string `json:"refused"` // name to reason
	Unused  []string          `json:"unused"`  // names it does not read again: they stay unconfirmed
}

// read returns the answer to the current file, if there is one. The simplest answer is the
// release number alone, which a shell script can write.
func (h *hotFile) read() (answer, bool) {
	f, err := os.Open(h.ack)
	if err != nil {
		return answer{}, false
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, 16<<10))
	if err != nil {
		return answer{}, false
	}
	raw = bytes.TrimSpace(raw)
	var a answer
	if bytes.HasPrefix(raw, []byte("{")) {
		if json.Unmarshal(raw, &a) != nil {
			return answer{}, false // being written
		}
	} else {
		a.Release = string(raw)
	}
	return a, a.Release == strconv.Itoa(h.release)
}

// scrub removes values from a text written by the application, with the rest of the word around
// them: next to a short value, what is left would tell it ("•••0" for 10 in 100).
func scrub(text string, sets ...[]item) string {
	secrets := map[string]bool{}
	for _, vars := range sets {
		for _, v := range vars {
			if v.Value != "" && (len(v.Value) >= 4 || v.Hot) {
				secrets[v.Value] = true
				for _, form := range forms(v.Value) {
					if len(form) >= 4 {
						secrets[form] = true
					}
				}
			}
		}
	}
	// The longest first: hiding a host must not break the address that contains it.
	all := slices.SortedFunc(maps.Keys(secrets), func(a, b string) int {
		return cmp.Or(len(b)-len(a), strings.Compare(a, b))
	})
	for _, secret := range all {
		text = mask(text, secret)
	}
	return text
}

// forms lists the ways a value usually shows up in an error message: escaped, line by line, or
// the login and password of an address.
func forms(value string) []string {
	quoted, _ := json.Marshal(value)
	out := []string{
		string(quoted[1 : len(quoted)-1]), strings.Trim(strconv.Quote(value), `"`),
		url.QueryEscape(value), url.PathEscape(value),
	}
	if strings.Contains(value, "\n") {
		for line := range strings.Lines(value) {
			out = append(out, strings.TrimSpace(line))
		}
	}
	if _, rest, ok := strings.Cut(value, "://"); ok {
		authority, _, _ := strings.Cut(rest, "/")
		if at := strings.LastIndex(authority, "@"); at > 0 {
			login, password, _ := strings.Cut(authority[:at], ":")
			out = append(out, authority, authority[:at], login, password)
			if clear, err := url.PathUnescape(password); err == nil {
				out = append(out, clear)
			}
		}
	}
	return out
}

func mask(text, value string) string {
	inWord := func(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }
	var out strings.Builder
	for {
		before, after, found := strings.Cut(text, value)
		if !found {
			return out.String() + text
		}
		out.WriteString(strings.TrimRightFunc(before, inWord) + "•••")
		text = strings.TrimLeftFunc(after, inWord)
	}
}

var errHotOff = errors.New("Les changements à chaud sont désactivés pour cette application.")

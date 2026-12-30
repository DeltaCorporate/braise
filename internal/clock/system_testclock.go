//go:build testclock

package clock

import (
	"os"
	"strings"
	"time"
)

// System returns a clock driven by the file named in BRAISE_TEST_CLOCK, which holds an
// RFC 3339 time. It exists only in binaries built for the end-to-end tests.
func System() Clock {
	path := os.Getenv("BRAISE_TEST_CLOCK")
	if path == "" {
		return Real()
	}
	read := func() (time.Time, bool) {
		b, err := os.ReadFile(path)
		if err != nil {
			return time.Time{}, false
		}
		t, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(string(b)))
		return t, err == nil
	}
	start, ok := read()
	if !ok {
		panic("BRAISE_TEST_CLOCK: no readable time in " + path)
	}
	c := NewFake(start)
	go func() {
		for range time.Tick(10 * time.Millisecond) {
			if t, ok := read(); ok && t.After(c.Now()) {
				c.Jump(t)
			}
		}
	}()
	return c
}

//go:build !testclock

package clock

// System returns the clock used by the real programs.
func System() Clock { return Real() }

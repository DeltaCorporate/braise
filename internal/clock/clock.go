// Package clock lets every time-dependent part of the program run on a fixed clock in tests.
package clock

import "time"

// Clock tells the time and wakes callers up.
type Clock interface {
	Now() time.Time
	// AfterFunc runs f in its own goroutine once d has elapsed.
	AfterFunc(d time.Duration, f func()) Timer
	// After returns a channel that receives once d has elapsed.
	After(d time.Duration) <-chan time.Time
}

// Timer can be cancelled.
type Timer interface {
	// Stop reports whether it prevented the function from running.
	Stop() bool
}

type realClock struct{}

func (realClock) Now() time.Time                         { return time.Now() }
func (realClock) After(d time.Duration) <-chan time.Time { return time.After(d) }
func (realClock) AfterFunc(d time.Duration, f func()) Timer {
	return time.AfterFunc(d, f)
}

// Real is the wall clock.
func Real() Clock { return realClock{} }

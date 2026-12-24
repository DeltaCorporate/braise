package launcher

import (
	"sync"
	"sync/atomic"
)

// As process 1 of a container, the launcher inherits orphans and must bury them, without
// stealing the exit code of the application. Starting a process holds the read lock, so that a
// child is never seen before its number is known.
var (
	reaper  sync.RWMutex
	mainPID atomic.Int64
)

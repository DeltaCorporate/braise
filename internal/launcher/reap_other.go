//go:build !linux

package launcher

import "golang.org/x/sys/unix"

func startReaper() {}

func isTTY(fd uintptr) bool {
	_, err := unix.IoctlGetTermios(int(fd), unix.TIOCGETA)
	return err == nil
}

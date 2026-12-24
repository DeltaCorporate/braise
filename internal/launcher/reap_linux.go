package launcher

import (
	"os"
	"os/signal"

	"golang.org/x/sys/unix"
)

func startReaper() {
	if os.Getpid() != 1 {
		return
	}
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, unix.SIGCHLD)
	go func() {
		for range ch {
			reap()
		}
	}()
}

func reap() {
	reaper.Lock()
	defer reaper.Unlock()
	for {
		// Look first, without burying: the application belongs to cmd.Wait.
		var info unix.Siginfo
		if err := unix.Waitid(unix.P_ALL, 0, &info, unix.WEXITED|unix.WNOHANG|unix.WNOWAIT, nil); err != nil {
			return
		}
		pid := siginfoPID(&info)
		if pid == 0 || int64(pid) == mainPID.Load() {
			return // the next SIGCHLD brings the others
		}
		if _, err := unix.Wait4(pid, nil, unix.WNOHANG, nil); err != nil {
			return
		}
	}
}

func isTTY(fd uintptr) bool {
	_, err := unix.IoctlGetTermios(int(fd), unix.TCGETS)
	return err == nil
}

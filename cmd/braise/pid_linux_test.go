package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

func newPIDNamespace(cmd *exec.Cmd) error {
	attr := func() *syscall.SysProcAttr {
		if os.Getuid() == 0 {
			return &syscall.SysProcAttr{Cloneflags: syscall.CLONE_NEWPID}
		}
		return &syscall.SysProcAttr{
			Cloneflags:  syscall.CLONE_NEWPID | syscall.CLONE_NEWUSER,
			UidMappings: []syscall.SysProcIDMap{{ContainerID: os.Getuid(), HostID: os.Getuid(), Size: 1}},
			GidMappings: []syscall.SysProcIDMap{{ContainerID: os.Getgid(), HostID: os.Getgid(), Size: 1}},
		}
	}
	probe := exec.Command("true")
	probe.SysProcAttr = attr()
	if err := probe.Run(); err != nil {
		return err
	}
	cmd.SysProcAttr = attr()
	return nil
}

// zombies counts the dead children of a process that nobody buried.
func zombies(parent int) int {
	n := 0
	files, _ := filepath.Glob("/proc/[0-9]*/stat")
	for _, f := range files {
		raw, _ := os.ReadFile(f)
		_, rest, ok := strings.Cut(string(raw), ") ")
		if ok && strings.HasPrefix(rest, fmt.Sprintf("Z %d ", parent)) {
			n++
		}
	}
	return n
}

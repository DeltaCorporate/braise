//go:build !linux

package main

import (
	"errors"
	"os/exec"
)

func newPIDNamespace(*exec.Cmd) error { return errors.New("not on this system") }
func zombies(int) int                 { return 0 }

//go:build !linux

package launcher

const needsTmpfs = false

func isTmpfs(string) bool { return false }

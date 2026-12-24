package launcher

import "syscall"

const (
	needsTmpfs = true
	tmpfsMagic = 0x01021994
	ramfsMagic = 0x858458f6
)

func isTmpfs(dir string) bool {
	var st syscall.Statfs_t
	if syscall.Statfs(dir, &st) != nil {
		return false
	}
	kind := uint32(st.Type)
	return kind == tmpfsMagic || kind == ramfsMagic
}

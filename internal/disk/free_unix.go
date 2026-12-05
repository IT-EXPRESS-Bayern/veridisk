//go:build linux || darwin

package disk

import (
	"errors"
	"syscall"

	"golang.org/x/sys/unix"
)

// FreeSpace returns the bytes available to the caller on the volume at path.
func FreeSpace(path string) (int64, error) {
	var st unix.Statfs_t
	if err := unix.Statfs(path, &st); err != nil {
		return 0, err
	}
	return int64(st.Bavail) * int64(st.Bsize), nil
}

// IsDiskFull reports whether err means the volume ran out of space.
func IsDiskFull(err error) bool { return errors.Is(err, syscall.ENOSPC) }

// VolumeSpace returns the bytes available to the caller and the total size of
// the volume at path.
func VolumeSpace(path string) (free, total int64, err error) {
	var st unix.Statfs_t
	if err = unix.Statfs(path, &st); err != nil {
		return 0, 0, err
	}
	return int64(st.Bavail) * int64(st.Bsize), int64(st.Blocks) * int64(st.Bsize), nil
}

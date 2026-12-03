// Package disk enumerates physical disks and opens them for unbuffered I/O.
package disk

import (
	"errors"
	"fmt"
	"strings"
	"unsafe"
)

// ErrNotFound is returned by Find when no disk has the requested path.
var ErrNotFound = errors.New("disk not found")

// Disk describes a whole physical disk.
type Disk struct {
	Path      string   `json:"path"`
	Model     string   `json:"model"`
	Serial    string   `json:"serial"`
	Bus       string   `json:"bus"`
	Size      int64    `json:"size"`
	Removable bool     `json:"removable"`
	System    bool     `json:"system"` // backs the running OS (or detection was inconclusive)
	Mounts    []string `json:"mounts"`
}

func (d Disk) String() string {
	s := fmt.Sprintf("%s  %s  %.1f GB", d.Path, d.Model, float64(d.Size)/1e9)
	if len(d.Mounts) > 0 {
		s += "  [" + strings.Join(d.Mounts, ", ") + "]"
	}
	return s
}

// Same reports whether o describes the same physical device as d.
func (d Disk) Same(o Disk) bool {
	return d.Path == o.Path && d.Model == o.Model && d.Serial == o.Serial && d.Size == o.Size
}

// Find returns the disk at path from a fresh enumeration.
func Find(path string) (Disk, error) {
	disks, err := List()
	if err != nil {
		return Disk{}, err
	}
	for _, d := range disks {
		if d.Path == path {
			return d, nil
		}
	}
	return Disk{}, ErrNotFound
}

const alignment = 4096

// AlignedBuffer returns an n-byte buffer aligned for unbuffered I/O
// (O_DIRECT, FILE_FLAG_NO_BUFFERING, raw character devices).
func AlignedBuffer(n int) []byte {
	b := make([]byte, n+alignment)
	off := int(-uintptr(unsafe.Pointer(&b[0])) & (alignment - 1))
	return b[off : off+n : off+n]
}

func firstNonEmpty(s ...string) string {
	for _, v := range s {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return ""
}

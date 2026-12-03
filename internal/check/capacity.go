package check

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/IT-EXPRESS-Bayern/veridisk/internal/disk"
)

const testFileSize = 1 << 30 // stays below the FAT32 file size limit

var (
	ErrSystemDisk  = errors.New("refusing to erase the system disk")
	ErrDiskChanged = errors.New("the disk changed since it was selected")
)

// CapacityResult summarises a capacity test. Sizes are in bytes.
type CapacityResult struct {
	Tested        int64  `json:"tested"`
	Good          int64  `json:"good"`
	FirstBad      int64  `json:"first_bad"` // -1 if every block was good
	WriteErrors   int    `json:"write_errors,omitempty"`
	WriteError    string `json:"write_error,omitempty"`
	Cancelled     bool   `json:"cancelled,omitempty"`
	FormattedSize int64  `json:"formatted_size,omitempty"` // whole-disk test: 0 means full size
	FormatError   string `json:"format_error,omitempty"`
}

func (r *CapacityResult) record(pos int64, ok bool) {
	r.Tested += BlockSize
	if ok {
		r.Good += BlockSize
	} else if r.FirstBad < 0 {
		r.FirstBad = pos
	}
}

// TestFreeSpace fills the free space of the volume mounted at root with test
// files, reads them back and removes them. Existing data is not touched.
func TestFreeSpace(ctx context.Context, root string, report Reporter) (CapacityResult, error) {
	res := CapacityResult{FirstBad: -1}
	free, err := disk.FreeSpace(root)
	if err != nil {
		return res, err
	}
	dir, err := os.MkdirTemp(root, ".veridisk-")
	if err != nil {
		return res, err
	}
	defer os.RemoveAll(dir)
	file := func(i int64) string { return filepath.Join(dir, fmt.Sprintf("%05d.bin", i)) }

	seed := newSeed()
	buf := disk.AlignedBuffer(BlockSize)
	var written int64
	m := newMeter("write", free, report)
writing:
	for i := int64(0); ctx.Err() == nil; i++ {
		f, err := disk.OpenDirect(file(i), true, true)
		if err != nil {
			if !disk.IsDiskFull(err) {
				res.WriteError = err.Error()
			}
			break
		}
		for off := int64(0); off < testFileSize && ctx.Err() == nil; off += BlockSize {
			fill(buf, seed, written)
			if _, err := f.WriteAt(buf, off); err != nil {
				f.Close()
				if !disk.IsDiskFull(err) {
					res.WriteError = err.Error()
				}
				break writing
			}
			written += BlockSize
			m.update(written)
		}
		f.Close()
	}

	want := make([]byte, BlockSize)
	var f *os.File
	defer func() {
		if f != nil {
			f.Close()
		}
	}()
	m = newMeter("verify", written, report)
	for pos := int64(0); pos < written && ctx.Err() == nil; pos += BlockSize {
		if pos%testFileSize == 0 {
			if f != nil {
				f.Close()
			}
			if f, err = disk.OpenDirect(file(pos/testFileSize), false, false); err != nil {
				return res, err
			}
			disk.DropCache(f)
		}
		res.record(pos, verifyBlock(f, buf, want, seed, pos, pos%testFileSize))
		m.update(pos + BlockSize)
	}
	res.Cancelled = ctx.Err() != nil
	return res, nil
}

// TestWholeDisk overwrites all of d with test data, verifies it and then
// creates a single exFAT partition. On a fake drive the partition is limited
// to the area that held its data, so the drive becomes safe to use.
// All data on d is destroyed.
func TestWholeDisk(ctx context.Context, d disk.Disk, report Reporter) (CapacityResult, error) {
	res := CapacityResult{FirstBad: -1}
	cur, err := disk.Find(d.Path) // device numbers change on replug: re-check right before erasing
	if err != nil {
		return res, err
	}
	if cur.System {
		return res, ErrSystemDisk
	}
	if !cur.Same(d) {
		return res, ErrDiskChanged
	}
	if ctx.Err() != nil {
		res.Cancelled = true
		return res, nil
	}
	if report != nil {
		report(Progress{Phase: "prepare"})
	}
	if err := disk.Wipe(cur); err != nil {
		return res, err
	}

	if err := rawPass(ctx, cur, &res, report); err != nil {
		res.WriteError = err.Error() // still reformat below: the partition table is already gone
	}
	res.Cancelled = ctx.Err() != nil

	// Fakes either drop writes past their real capacity or wrap addresses
	// around. Either way the first Good bytes map to distinct cells.
	var size int64
	if res.Good < res.Tested {
		size = res.Good - 64*BlockSize
		if size < 16*BlockSize {
			size = 16 * BlockSize
		}
	}
	if report != nil {
		report(Progress{Phase: "format"})
	}
	if err := disk.Format(cur, size); err != nil {
		res.FormatError = err.Error()
	} else {
		res.FormattedSize = size
	}
	return res, nil
}

func rawPass(ctx context.Context, d disk.Disk, res *CapacityResult, report Reporter) error {
	f, err := disk.OpenDirect(d.Path, true, false)
	if err != nil {
		return err
	}
	defer f.Close()
	size := d.Size / BlockSize * BlockSize
	seed := newSeed()
	buf := disk.AlignedBuffer(BlockSize)

	m := newMeter("write", size, report)
	for pos := int64(0); pos < size && ctx.Err() == nil; pos += BlockSize {
		fill(buf, seed, pos)
		if _, err := f.WriteAt(buf, pos); err != nil {
			res.WriteErrors++ // fakes often fail past their real size; the verify pass counts it
		}
		m.update(pos + BlockSize)
	}
	if ctx.Err() != nil {
		return nil
	}
	want := make([]byte, BlockSize)
	m = newMeter("verify", size, report)
	for pos := int64(0); pos < size && ctx.Err() == nil; pos += BlockSize {
		res.record(pos, verifyBlock(f, buf, want, seed, pos, pos))
		m.update(pos + BlockSize)
	}
	return nil
}

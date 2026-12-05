package disk

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	ioctlDiskGetLengthInfo      = 0x0007405C
	ioctlStorageGetDeviceNumber = 0x002D1080
	ioctlStorageQueryProperty   = 0x002D1400
	maxPhysicalDrives           = 64
	createNoWindow              = 0x08000000
)

// Indexed by STORAGE_BUS_TYPE.
var busTypes = [...]string{"", "SCSI", "ATAPI", "ATA", "IEEE 1394", "SSA", "Fibre Channel", "USB", "RAID", "iSCSI",
	"SAS", "SATA", "SD", "MMC", "Virtual", "File-backed virtual", "Storage Spaces", "NVMe", "SCM", "UFS"}

// List returns all physical disks. It requires administrator rights.
func List() ([]Disk, error) {
	sysDisk, sysOK := deviceNumber(os.Getenv("SystemDrive"))
	volumes := volumesByDisk()
	var disks []Disk
	for i := 0; i < maxPhysicalDrives; i++ {
		path := fmt.Sprintf(`\\.\PhysicalDrive%d`, i)
		h, err := open(path, windows.GENERIC_READ, windows.OPEN_EXISTING, 0)
		if err != nil {
			continue
		}
		d := Disk{Path: path, System: !sysOK || i == sysDisk, Mounts: volumes[i]}
		describe(h, &d)
		windows.CloseHandle(h)
		disks = append(disks, d)
	}
	if len(disks) == 0 {
		return nil, errors.New("no disk accessible, administrator rights required")
	}
	return disks, nil
}

func open(path string, access, mode, flags uint32) (windows.Handle, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return windows.InvalidHandle, err
	}
	return windows.CreateFile(p, access, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, mode, flags, 0)
}

func describe(h windows.Handle, d *Disk) {
	var n uint32
	var length int64
	if windows.DeviceIoControl(h, ioctlDiskGetLengthInfo, nil, 0, (*byte)(unsafe.Pointer(&length)), 8, &n, nil) == nil {
		d.Size = length
	}
	var query [12]byte // STORAGE_PROPERTY_QUERY{StorageDeviceProperty, PropertyStandardQuery}
	buf := make([]byte, 1024)
	if windows.DeviceIoControl(h, ioctlStorageQueryProperty, &query[0], uint32(len(query)), &buf[0], uint32(len(buf)), &n, nil) != nil || n < 32 {
		return
	}
	buf = buf[:n]
	str := func(at int) string { // STORAGE_DEVICE_DESCRIPTOR string offsets; 0 means absent
		off := binary.LittleEndian.Uint32(buf[at:])
		if off == 0 || off >= n {
			return ""
		}
		s := buf[off:]
		if i := bytes.IndexByte(s, 0); i >= 0 {
			s = s[:i]
		}
		return strings.TrimSpace(string(s))
	}
	d.Removable = buf[10] != 0
	d.Model = firstNonEmpty(str(12) + " " + str(16))
	d.Serial = str(24)
	if bus := binary.LittleEndian.Uint32(buf[28:]); int(bus) < len(busTypes) {
		d.Bus = busTypes[bus]
	}
}

// deviceNumber returns the physical drive number holding volume (e.g. "C:").
func deviceNumber(volume string) (int, bool) {
	if volume == "" {
		return 0, false
	}
	h, err := open(`\\.\`+strings.TrimSuffix(volume, `\`), 0, windows.OPEN_EXISTING, 0)
	if err != nil {
		return 0, false
	}
	defer windows.CloseHandle(h)
	var num [3]uint32 // STORAGE_DEVICE_NUMBER{DeviceType, DeviceNumber, PartitionNumber}
	var n uint32
	if windows.DeviceIoControl(h, ioctlStorageGetDeviceNumber, nil, 0, (*byte)(unsafe.Pointer(&num[0])), 12, &n, nil) != nil {
		return 0, false
	}
	return int(num[1]), true
}

func volumesByDisk() map[int][]string {
	m := map[int][]string{}
	mask, err := windows.GetLogicalDrives()
	if err != nil {
		return m
	}
	for i := 0; i < 26; i++ {
		if mask&(1<<uint(i)) == 0 {
			continue
		}
		root := string(rune('A'+i)) + `:\`
		p, _ := windows.UTF16PtrFromString(root)
		if t := windows.GetDriveType(p); t != windows.DRIVE_FIXED && t != windows.DRIVE_REMOVABLE {
			continue
		}
		if n, ok := deviceNumber(root); ok {
			m[n] = append(m[n], root)
		}
	}
	return m
}

// OpenDirect opens a file or device bypassing the OS cache.
func OpenDirect(path string, write, create bool) (*os.File, error) {
	access, mode := uint32(windows.GENERIC_READ), uint32(windows.OPEN_EXISTING)
	if write {
		access |= windows.GENERIC_WRITE
	}
	if create {
		mode = windows.CREATE_NEW
	}
	h, err := open(path, access, mode, windows.FILE_FLAG_NO_BUFFERING|windows.FILE_FLAG_WRITE_THROUGH)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	return os.NewFile(uintptr(h), path), nil
}

// DropCache is a no-op: OpenDirect already bypasses the cache on Windows.
func DropCache(*os.File) {}

// FreeSpace returns the bytes available to the caller on the volume at path.
func FreeSpace(path string) (int64, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	var free uint64
	err = windows.GetDiskFreeSpaceEx(p, &free, nil, nil)
	return int64(free), err
}

// VolumeSpace returns the bytes available to the caller and the total size of
// the volume at path.
func VolumeSpace(path string) (free, total int64, err error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, 0, err
	}
	var f, t uint64
	err = windows.GetDiskFreeSpaceEx(p, &f, &t, nil)
	return int64(f), int64(t), err
}

// IsDiskFull reports whether err means the volume ran out of space.
func IsDiskFull(err error) bool {
	return errors.Is(err, windows.ERROR_DISK_FULL) || errors.Is(err, windows.ERROR_HANDLE_DISK_FULL)
}

// Wipe removes all partitions so the raw device becomes writable.
func Wipe(d Disk) error {
	n, err := number(d)
	if err != nil {
		return err
	}
	return diskpart(fmt.Sprintf("select disk %d\nclean\n", n))
}

// Format creates a single exFAT partition of size bytes (0 = whole disk).
func Format(d Disk, size int64) error {
	n, err := number(d)
	if err != nil {
		return err
	}
	create := "create partition primary"
	if size > 0 {
		create += fmt.Sprintf(" size=%d", size>>20)
	}
	return diskpart(fmt.Sprintf("select disk %d\nclean\n%s\nformat fs=exfat quick label=VERIDISK\nassign\n", n, create))
}

// SmartDevice returns the device name smartctl expects for d.
func SmartDevice(d Disk) string {
	n, _ := number(d)
	return fmt.Sprintf("/dev/pd%d", n)
}

func number(d Disk) (int, error) {
	var n int
	if _, err := fmt.Sscanf(d.Path, `\\.\PhysicalDrive%d`, &n); err != nil {
		return 0, fmt.Errorf("unexpected device path %q", d.Path)
	}
	return n, nil
}

func diskpart(script string) error {
	f, err := os.CreateTemp("", "veridisk-*.txt")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(script)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	cmd := exec.Command("diskpart.exe", "/s", f.Name())
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("diskpart: %v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

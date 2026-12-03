package disk

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// Mount points whose backing disks are never offered for destructive tests.
var criticalMounts = map[string]bool{"/": true, "/boot": true, "/boot/efi": true, "/efi": true, "/usr": true, "/var": true, "/home": true}

var ignoredPrefixes = []string{"loop", "ram", "zram", "dm-", "md", "sr", "fd", "nbd", "nullb", "mtdblock"}

// List returns all physical disks from sysfs.
func List() ([]Disk, error) {
	entries, err := os.ReadDir("/sys/block")
	if err != nil {
		return nil, err
	}
	mounts, critical, rootFound := mountTable()
	var disks []Disk
	for _, e := range entries {
		name := e.Name()
		if ignored(name) {
			continue
		}
		sys := "/sys/block/" + name
		sectors, _ := strconv.ParseInt(read(sys+"/size"), 10, 64)
		if sectors == 0 { // e.g. card reader without card
			continue
		}
		udev := udevProps(read(sys + "/dev"))
		disks = append(disks, Disk{
			Path:      "/dev/" + name,
			Model:     firstNonEmpty(read(sys+"/device/vendor")+" "+read(sys+"/device/model"), read(sys+"/device/name"), udev["ID_MODEL"]),
			Serial:    firstNonEmpty(udev["ID_SERIAL_SHORT"], read(sys+"/device/serial")),
			Bus:       bus(name, udev["ID_BUS"]),
			Size:      sectors * 512, // sysfs always counts 512-byte units
			Removable: read(sys+"/removable") == "1" || udev["ID_BUS"] == "usb",
			System:    !rootFound || critical[name],
			Mounts:    mounts[name],
		})
	}
	return disks, nil
}

func ignored(name string) bool {
	for _, p := range ignoredPrefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

func bus(name, udevBus string) string {
	switch {
	case strings.HasPrefix(name, "nvme"):
		return "NVMe"
	case strings.HasPrefix(name, "mmcblk"):
		return "SD/MMC"
	case udevBus == "usb":
		return "USB"
	case udevBus == "ata":
		return "SATA"
	}
	return strings.ToUpper(udevBus)
}

func read(path string) string {
	b, _ := os.ReadFile(path)
	return strings.TrimSpace(string(b))
}

// udevProps reads the udev database entry for a "major:minor" block device.
func udevProps(dev string) map[string]string {
	props := map[string]string{}
	for _, line := range strings.Split(read("/run/udev/data/b"+dev), "\n") {
		if kv := strings.SplitN(strings.TrimPrefix(line, "E:"), "=", 2); len(kv) == 2 && strings.HasPrefix(line, "E:") {
			props[kv[0]] = kv[1]
		}
	}
	return props
}

// mountTable maps whole-disk names to mount points and marks the disks the
// running system depends on. rootFound is false if "/" could not be traced to
// a disk; callers must then treat every disk as critical.
func mountTable() (mounts map[string][]string, critical map[string]bool, rootFound bool) {
	mounts, critical = map[string][]string{}, map[string]bool{}
	unescape := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
	for _, line := range strings.Split(read("/proc/self/mounts"), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 || !strings.HasPrefix(f[0], "/dev/") {
			continue
		}
		dev, err := filepath.EvalSymlinks(f[0])
		if err != nil {
			continue
		}
		mp := unescape.Replace(f[1])
		for _, d := range wholeDisks(filepath.Base(dev)) {
			mounts[d] = append(mounts[d], mp)
			if criticalMounts[mp] {
				critical[d] = true
				rootFound = rootFound || mp == "/"
			}
		}
	}
	swaps := strings.Split(read("/proc/swaps"), "\n")
	for _, line := range swaps[1:] {
		f := strings.Fields(line)
		if len(f) == 0 || !strings.HasPrefix(f[0], "/dev/") {
			continue
		}
		if dev, err := filepath.EvalSymlinks(f[0]); err == nil {
			for _, d := range wholeDisks(filepath.Base(dev)) {
				critical[d] = true
			}
		}
	}
	return mounts, critical, rootFound
}

// wholeDisks resolves a partition, device-mapper node (LVM, LUKS) or disk to
// the physical disks backing it.
func wholeDisks(name string) []string {
	if _, err := os.Stat("/sys/block/" + name); err == nil {
		slaves, _ := os.ReadDir("/sys/block/" + name + "/slaves")
		if len(slaves) == 0 {
			return []string{name}
		}
		var out []string
		for _, s := range slaves {
			out = append(out, wholeDisks(s.Name())...)
		}
		return out
	}
	p, err := filepath.EvalSymlinks("/sys/class/block/" + name)
	if err != nil {
		return nil
	}
	return wholeDisks(filepath.Base(filepath.Dir(p)))
}

// OpenDirect opens a file or device bypassing the page cache. Block devices
// are opened exclusively, which fails while anything still has them mounted.
//
// shortcut: filesystems without O_DIRECT (FUSE, some exFAT drivers) fall back
// to cached I/O; capacity tests stay correct through DropCache, benchmark
// reads may be optimistic. Use mmap+madvise or a raw device if that matters.
func OpenDirect(path string, write, create bool) (*os.File, error) {
	flag := os.O_RDONLY
	if write {
		flag = os.O_RDWR
	}
	if create {
		flag |= os.O_CREATE | os.O_EXCL
	} else if strings.HasPrefix(path, "/dev/") {
		flag |= os.O_EXCL
	}
	f, err := os.OpenFile(path, flag|syscall.O_DIRECT, 0o644)
	if errors.Is(err, syscall.EINVAL) {
		// the failed attempt may already have created the file
		f, err = os.OpenFile(path, flag&^os.O_EXCL, 0o644)
	}
	return f, err
}

// DropCache flushes f and evicts its pages, so the next read hits the device.
func DropCache(f *os.File) {
	_ = f.Sync()
	_ = unix.Fadvise(int(f.Fd()), 0, 0, unix.FADV_DONTNEED)
}

// Wipe unmounts every filesystem on d.
func Wipe(d Disk) error {
	for i := len(d.Mounts) - 1; i >= 0; i-- {
		if err := run(nil, "umount", d.Mounts[i]); err != nil {
			return err
		}
	}
	return nil
}

// Format creates a single exFAT (or FAT32) partition of size bytes (0 = whole disk).
func Format(d Disk, size int64) error {
	_, err := exec.LookPath("mkfs.exfat")
	exfat := err == nil
	spec := "label: dos\n,"
	if size > 0 {
		spec += strconv.FormatInt(size/512, 10)
	}
	if exfat {
		spec += ",7\n"
	} else {
		spec += ",c\n"
	}
	if err := run(strings.NewReader(spec), "sfdisk", "--wipe", "always", d.Path); err != nil {
		return err
	}
	part := d.Path + "1"
	if last := d.Path[len(d.Path)-1]; last >= '0' && last <= '9' {
		part = d.Path + "p1" // nvme0n1p1, mmcblk0p1
	}
	_ = run(nil, "udevadm", "settle")
	for i := 0; i < 50; i++ {
		if _, err := os.Stat(part); err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if exfat {
		return run(nil, "mkfs.exfat", "-n", "VERIDISK", part)
	}
	return run(nil, "mkfs.vfat", "-F", "32", "-n", "VERIDISK", part)
}

// SmartDevice returns the device name smartctl expects for d.
func SmartDevice(d Disk) string { return d.Path }

func run(stdin io.Reader, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdin = stdin
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %v: %s", name, err, strings.TrimSpace(string(out)))
	}
	return nil
}

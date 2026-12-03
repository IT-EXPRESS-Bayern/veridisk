package disk

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"golang.org/x/sys/unix"
	"howett.net/plist"
)

type diskutilList struct {
	AllDisksAndPartitions []struct {
		DeviceIdentifier string `plist:"DeviceIdentifier"`
		MountPoint       string `plist:"MountPoint"`
		Partitions       []struct {
			MountPoint string `plist:"MountPoint"`
		} `plist:"Partitions"`
	} `plist:"AllDisksAndPartitions"`
}

type diskutilInfo struct {
	MediaName           string `plist:"MediaName"`
	IORegistryEntryName string `plist:"IORegistryEntryName"`
	BusProtocol         string `plist:"BusProtocol"`
	Size                int64  `plist:"Size"`
	TotalSize           int64  `plist:"TotalSize"`
	Internal            bool   `plist:"Internal"`
	Removable           bool   `plist:"Removable"`
	RemovableMedia      bool   `plist:"RemovableMedia"`
	ParentWholeDisk     string `plist:"ParentWholeDisk"`
	APFSPhysicalStores  []struct {
		APFSPhysicalStore string `plist:"APFSPhysicalStore"`
	} `plist:"APFSPhysicalStores"`
}

// List returns all physical disks reported by diskutil. Internal disks are
// always flagged as system disks.
func List() ([]Disk, error) {
	var l diskutilList
	if err := diskutil(&l, "list", "-plist", "physical"); err != nil {
		return nil, err
	}
	roots, rootFound := rootDisks()
	var disks []Disk
	for _, e := range l.AllDisksAndPartitions {
		var info diskutilInfo
		if err := diskutil(&info, "info", "-plist", e.DeviceIdentifier); err != nil {
			continue
		}
		size := info.TotalSize
		if size == 0 {
			size = info.Size
		}
		d := Disk{
			Path:      "/dev/" + e.DeviceIdentifier,
			Model:     firstNonEmpty(info.MediaName, info.IORegistryEntryName),
			Bus:       info.BusProtocol,
			Size:      size,
			Removable: info.Removable || info.RemovableMedia || !info.Internal,
			System:    !rootFound || info.Internal || roots[e.DeviceIdentifier],
		}
		if e.MountPoint != "" {
			d.Mounts = append(d.Mounts, e.MountPoint)
		}
		for _, p := range e.Partitions {
			if p.MountPoint != "" {
				d.Mounts = append(d.Mounts, p.MountPoint)
			}
		}
		disks = append(disks, d)
	}
	return disks, nil
}

// rootDisks returns the physical disks behind the volume mounted at "/".
func rootDisks() (map[string]bool, bool) {
	var info diskutilInfo
	if err := diskutil(&info, "info", "-plist", "/"); err != nil {
		return nil, false
	}
	roots := map[string]bool{}
	if info.ParentWholeDisk != "" {
		roots[info.ParentWholeDisk] = true
	}
	for _, s := range info.APFSPhysicalStores {
		roots[wholeDisk(s.APFSPhysicalStore)] = true
	}
	return roots, len(roots) > 0
}

// wholeDisk turns "disk0s2" into "disk0".
func wholeDisk(id string) string {
	if i := strings.LastIndex(id, "s"); i > len("disk") {
		return id[:i]
	}
	return id
}

func diskutil(v interface{}, args ...string) error {
	out, err := exec.Command("diskutil", args...).Output()
	if err != nil {
		return fmt.Errorf("diskutil %s: %w", strings.Join(args, " "), err)
	}
	_, err = plist.Unmarshal(out, v)
	return err
}

// OpenDirect opens a file or device bypassing the unified buffer cache. Whole
// disks are accessed through their raw /dev/rdiskN node.
func OpenDirect(path string, write, create bool) (*os.File, error) {
	if strings.HasPrefix(path, "/dev/disk") {
		path = "/dev/r" + strings.TrimPrefix(path, "/dev/")
	}
	flag := os.O_RDONLY
	if write {
		flag = os.O_RDWR
	}
	if create {
		flag |= os.O_CREATE | os.O_EXCL
	}
	f, err := os.OpenFile(path, flag, 0o644)
	if err != nil {
		return nil, err
	}
	if _, err := unix.FcntlInt(f.Fd(), unix.F_NOCACHE, 1); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

// DropCache is a no-op: OpenDirect sets F_NOCACHE.
func DropCache(*os.File) {}

// Wipe unmounts every volume on d.
func Wipe(d Disk) error {
	return run("diskutil", "unmountDisk", "force", d.Path)
}

// Format creates a single exFAT partition of size bytes (0 = whole disk).
func Format(d Disk, size int64) error {
	if size == 0 {
		return run("diskutil", "eraseDisk", "ExFAT", "VERIDISK", "MBR", d.Path)
	}
	return run("diskutil", "partitionDisk", d.Path, "2", "MBR",
		"ExFAT", "VERIDISK", fmt.Sprintf("%dB", size),
		"Free Space", "unused", "R")
}

// SmartDevice returns the device name smartctl expects for d.
func SmartDevice(d Disk) string { return d.Path }

func run(name string, args ...string) error {
	if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %v: %s", name, err, strings.TrimSpace(string(out)))
	}
	return nil
}

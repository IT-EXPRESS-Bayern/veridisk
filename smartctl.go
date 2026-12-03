package main

import (
	"fmt"

	"github.com/IT-EXPRESS-Bayern/veridisk/internal/disk"
	"github.com/IT-EXPRESS-Bayern/veridisk/internal/smart"
)

// readSmart runs smartctl with the rights it needs on this platform.
func readSmart(d disk.Disk) (*smart.Report, error) {
	bin, err := smart.Locate()
	if err != nil {
		return nil, err
	}
	dev := disk.SmartDevice(d)
	r, err := runSmartctl(bin, smart.Args(dev))
	if smart.NeedsDeviceType(err) { // unknown USB bridge; most of them speak SAT
		r, err = runSmartctl(bin, smart.Args(dev, "-d", "sat"))
	}
	return r, err
}

func runSmartctl(bin string, args []string) (*smart.Report, error) {
	cmd, err := privileged(bin, args...)
	if err != nil {
		return nil, err
	}
	out, err := cmd.Output()
	if len(out) == 0 && err != nil { // non-zero exit codes also carry health flags
		return nil, fmt.Errorf("smartctl: %w", err)
	}
	return smart.Parse(out)
}

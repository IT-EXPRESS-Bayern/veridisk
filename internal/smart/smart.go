// Package smart reads drive health data through smartctl from smartmontools.
package smart

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Health is an overall verdict in the style of common disk tools.
type Health int

const (
	Unknown Health = iota
	Good
	Caution
	Bad
)

func (h Health) String() string {
	return [...]string{"Unknown", "Good", "Caution", "Bad"}[h]
}

// Report is the subset of `smartctl --json -a` output VeriDisk uses.
type Report struct {
	ModelName       string `json:"model_name"`
	SerialNumber    string `json:"serial_number"`
	FirmwareVersion string `json:"firmware_version"`
	UserCapacity    struct {
		Bytes int64 `json:"bytes"`
	} `json:"user_capacity"`
	SmartStatus *struct {
		Passed bool `json:"passed"`
	} `json:"smart_status"`
	Temperature struct {
		Current int `json:"current"`
	} `json:"temperature"`
	PowerOnTime struct {
		Hours int64 `json:"hours"`
	} `json:"power_on_time"`
	PowerCycleCount int64 `json:"power_cycle_count"`
	ATA             struct {
		Table []Attribute `json:"table"`
	} `json:"ata_smart_attributes"`
	NVMe     *NVMeLog `json:"nvme_smart_health_information_log"`
	Smartctl struct {
		Messages []struct {
			String string `json:"string"`
		} `json:"messages"`
	} `json:"smartctl"`
}

// Attribute is one row of the ATA SMART attribute table.
type Attribute struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Value  int    `json:"value"`
	Worst  int    `json:"worst"`
	Thresh int    `json:"thresh"`
	Raw    struct {
		Value  int64  `json:"value"`
		String string `json:"string"`
	} `json:"raw"`
}

// NVMeLog is the NVMe SMART / health information log.
type NVMeLog struct {
	CriticalWarning  int   `json:"critical_warning"`
	AvailableSpare   int   `json:"available_spare"`
	PercentageUsed   int   `json:"percentage_used"`
	DataUnitsRead    int64 `json:"data_units_read"`
	DataUnitsWritten int64 `json:"data_units_written"`
	UnsafeShutdowns  int64 `json:"unsafe_shutdowns"`
	MediaErrors      int64 `json:"media_errors"`
	NumErrLogEntries int64 `json:"num_err_log_entries"`
}

// Health derives a verdict: Bad if the drive reports failure, Caution if it
// has remapped or pending sectors, media errors or is near its wear limit.
func (r *Report) Health() Health {
	if r.SmartStatus == nil {
		return Unknown
	}
	if !r.SmartStatus.Passed {
		return Bad
	}
	for _, a := range r.ATA.Table {
		switch a.ID {
		case 5, 196, 197, 198: // reallocated, reallocation events, pending, offline uncorrectable
			if a.Raw.Value > 0 {
				return Caution
			}
		}
	}
	if n := r.NVMe; n != nil && (n.CriticalWarning != 0 || n.MediaErrors > 0 || n.PercentageUsed >= 90) {
		return Caution
	}
	return Good
}

// Args returns the smartctl arguments for a full JSON report on device.
func Args(device string, extra ...string) []string {
	return append(append([]string{"--json", "-a"}, extra...), device)
}

// Parse decodes smartctl JSON output. smartctl encodes warnings in its exit
// status, so the output is judged on its content alone.
func Parse(data []byte) (*Report, error) {
	var r Report
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("unexpected smartctl output: %w", err)
	}
	if r.SmartStatus == nil && r.ModelName == "" {
		var msgs []string
		for _, m := range r.Smartctl.Messages {
			msgs = append(msgs, m.String)
		}
		if len(msgs) == 0 {
			msgs = append(msgs, "no SMART data")
		}
		return nil, errors.New(strings.Join(msgs, "; "))
	}
	return &r, nil
}

// NeedsDeviceType reports whether smartctl asked for an explicit -d option,
// which happens with USB bridges it does not recognise.
func NeedsDeviceType(err error) bool {
	return err != nil && strings.Contains(err.Error(), "-d ")
}

// Locate finds smartctl, preferring a copy shipped next to the executable.
func Locate() (string, error) {
	name := "smartctl"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if exe, err := os.Executable(); err == nil {
		if p := filepath.Join(filepath.Dir(exe), name); exists(p) {
			return p, nil
		}
	}
	if p, err := exec.LookPath(name); err == nil {
		return filepath.Abs(p)
	}
	for _, dir := range []string{"/usr/sbin", "/usr/local/sbin", "/opt/homebrew/sbin", "/usr/local/bin", "/opt/homebrew/bin"} {
		if p := filepath.Join(dir, name); exists(p) {
			return p, nil
		}
	}
	return "", errors.New("smartctl not found, please install smartmontools")
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

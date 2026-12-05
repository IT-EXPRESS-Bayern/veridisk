package main

import (
	"fmt"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/IT-EXPRESS-Bayern/veridisk/internal/check"
	"github.com/IT-EXPRESS-Bayern/veridisk/internal/disk"
	"github.com/IT-EXPRESS-Bayern/veridisk/internal/smart"
)

var phaseLabels = map[string]string{
	"prepare": "Preparing",
	"write":   "Writing",
	"verify":  "Verifying",
	"format":  "Formatting",
	"read":    "Reading",
}

// dec formats f with prec decimals and the decimal separator of the language.
func dec(f float64, prec int) string {
	s := strconv.FormatFloat(f, 'f', prec, 64)
	if german {
		s = strings.Replace(s, ".", ",", 1)
	}
	return s
}

// formatBytes uses decimal units, like drive vendors do on the packaging.
func formatBytes(n int64) string {
	switch {
	case n >= 1e12:
		return dec(float64(n)/1e12, 2) + " TB"
	case n >= 1e9:
		return dec(float64(n)/1e9, 2) + " GB"
	case n >= 1e6:
		return dec(float64(n)/1e6, 1) + " MB"
	}
	return fmt.Sprintf("%d B", n)
}

func statusLine(p check.Progress) string {
	label := T(phaseLabels[p.Phase])
	switch {
	case p.Step != "":
		return fmt.Sprintf("%s  %s  %.1f MB/s", p.Step, label, p.Rate/1e6)
	case p.Total == 0:
		return label + " ..."
	}
	return fmt.Sprintf("%s  %s / %s  %.1f MB/s", label, formatBytes(p.Done), formatBytes(p.Total), p.Rate/1e6)
}

func newTable(b *strings.Builder) *tabwriter.Writer {
	return tabwriter.NewWriter(b, 0, 0, 2, ' ', 0)
}

func formatDiskList(disks []disk.Disk) string {
	var b strings.Builder
	w := newTable(&b)
	fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", T("DEVICE"), T("SIZE"), T("BUS"), T("MODEL"), T("VOLUMES"))
	for _, d := range disks {
		vols := strings.Join(d.Mounts, ", ")
		if d.System {
			vols = strings.TrimSpace(vols + " " + T("(system)"))
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", d.Path, formatBytes(d.Size), d.Bus, d.Model, vols)
	}
	w.Flush()
	return b.String()
}

func formatDisk(d disk.Disk) string {
	var b strings.Builder
	w := newTable(&b)
	row := func(k, v string) {
		if v != "" {
			fmt.Fprintf(w, "%s\t%s\n", T(k), v)
		}
	}
	row("Model", d.Model)
	row("Serial number", d.Serial)
	row("Interface", d.Bus)
	row("Capacity (reported)", formatBytes(d.Size))
	row("Device", d.Path)
	if d.Removable {
		row("Removable", T("yes"))
	}
	for _, m := range d.Mounts {
		if free, err := disk.FreeSpace(m); err == nil {
			m = fmt.Sprintf("%s  (%s %s)", m, formatBytes(free), T("free"))
		}
		row("Volume", m)
	}
	w.Flush()
	if d.System {
		b.WriteString("\n" + T("This disk holds the running system. Capacity tests are disabled for it.") + "\n")
	}
	return b.String()
}

func formatCapacity(r check.CapacityResult, whole bool) string {
	var lines []string
	if r.Cancelled {
		lines = append(lines, T("Cancelled, the result covers only the tested part."))
	}
	if r.WriteError != "" {
		lines = append(lines, T("Write error: ")+r.WriteError)
	}
	if r.WriteErrors > 0 {
		lines = append(lines, fmt.Sprintf(T("Blocks that could not be written: %d"), r.WriteErrors))
	}
	switch {
	case r.Tested == 0:
		lines = append(lines, T("Nothing was tested."))
	case r.Good == r.Tested:
		lines = append(lines, fmt.Sprintf(T("OK: %s tested, no errors."), formatBytes(r.Tested)))
	default:
		lines = append(lines,
			fmt.Sprintf(T("FAILED: %s of %s are corrupt, first error at %s."), formatBytes(r.Tested-r.Good), formatBytes(r.Tested), formatBytes(r.FirstBad)),
			fmt.Sprintf(T("Usable without errors: %s. The drive is fake or defective."), formatBytes(r.Good)))
	}
	switch {
	case !whole:
		lines = append(lines, T("Space already in use was not tested."))
	case r.FormatError != "":
		lines = append(lines, T("Reformatting failed, please format the disk manually: ")+r.FormatError)
	case r.FormattedSize > 0:
		lines = append(lines, fmt.Sprintf(T("Reformatted as exFAT with the safe size of %s."), formatBytes(r.FormattedSize)))
	default:
		lines = append(lines, T("Reformatted as exFAT."))
	}
	return strings.Join(lines, "\n")
}

func formatBench(results []check.BenchResult, cancelled bool) string {
	var b strings.Builder
	w := tabwriter.NewWriter(&b, 0, 0, 3, ' ', tabwriter.AlignRight)
	fmt.Fprintf(w, "%s\t%s\t%s\t\n", T("Test"), T("Read MB/s"), T("Write MB/s"))
	for _, r := range results {
		fmt.Fprintf(w, "%s\t%.2f\t%.2f\t\n", r.Name, r.Read/1e6, r.Write/1e6)
	}
	w.Flush()
	b.WriteString(T("SEQ = sequential, RND = random, T = parallel threads, 5 s per test."))
	if cancelled {
		b.WriteString("\n" + T("Cancelled."))
	}
	return b.String()
}

func formatSmart(r *smart.Report) string {
	var b strings.Builder
	w := newTable(&b)
	row := func(k string, v interface{}) { fmt.Fprintf(w, "%s\t%v\n", T(k), v) }
	row("Health", T(r.Health().String()))
	for _, kv := range [][2]string{{"Model", r.ModelName}, {"Serial number", r.SerialNumber}, {"Firmware", r.FirmwareVersion}} {
		if kv[1] != "" {
			row(kv[0], kv[1])
		}
	}
	if r.UserCapacity.Bytes > 0 {
		row("Capacity", formatBytes(r.UserCapacity.Bytes))
	}
	if r.Temperature.Current > 0 {
		row("Temperature", fmt.Sprintf("%d °C", r.Temperature.Current))
	}
	if r.PowerOnTime.Hours > 0 {
		row("Power-on hours", r.PowerOnTime.Hours)
	}
	if r.PowerCycleCount > 0 {
		row("Power cycles", r.PowerCycleCount)
	}
	if n := r.NVMe; n != nil {
		row("Wear", fmt.Sprintf("%d %%", n.PercentageUsed))
		row("Available spare", fmt.Sprintf("%d %%", n.AvailableSpare))
		row("Data read", formatBytes(n.DataUnitsRead*512000)) // NVMe data units are 1000 sectors
		row("Data written", formatBytes(n.DataUnitsWritten*512000))
		row("Unsafe shutdowns", n.UnsafeShutdowns)
		row("Media errors", n.MediaErrors)
		row("Error log entries", n.NumErrLogEntries)
		if n.CriticalWarning != 0 {
			row("Critical warning", fmt.Sprintf("0x%02X", n.CriticalWarning))
		}
	}
	w.Flush()
	if len(r.ATA.Table) > 0 {
		b.WriteString("\n")
		w = newTable(&b)
		fmt.Fprintf(w, "ID\t%s\t%s\t%s\t%s\t%s\n", T("Attribute"), T("Value"), T("Worst"), T("Threshold"), T("Raw"))
		for _, a := range r.ATA.Table {
			fmt.Fprintf(w, "%02X\t%s\t%d\t%d\t%d\t%s\n", a.ID, a.Name, a.Value, a.Worst, a.Thresh, a.Raw.String)
		}
		w.Flush()
	}
	if r.SmartStatus == nil {
		b.WriteString("\n" + T("The drive provides no SMART data (common for USB sticks and memory cards)."))
	}
	return b.String()
}

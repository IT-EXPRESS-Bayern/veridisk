//go:build !nogui

package main

import (
	"fmt"
	"math"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/IT-EXPRESS-Bayern/veridisk/internal/check"
	"github.com/IT-EXPRESS-Bayern/veridisk/internal/smart"
)

// report is one finished test, ready to show as a result card.
type report struct {
	title    string
	disk     string
	when     time.Time
	tone     fyne.ThemeColorName // success, warning, error or info
	headline string
	sub      string
	metrics  [][2]string
	visual   func() fyne.CanvasObject
	details  string
}

func (r *report) plain() string {
	var b strings.Builder
	fmt.Fprintf(&b, "VeriDisk %s\n%s\n%s\n%s\n\n%s\n", version, r.title, r.disk, r.when.Format("2006-01-02 15:04"), r.headline)
	if r.sub != "" {
		b.WriteString(r.sub + "\n")
	}
	b.WriteString("\n")
	for _, m := range r.metrics {
		fmt.Fprintf(&b, "%s: %s\n", m[0], m[1])
	}
	if r.details != "" {
		b.WriteString("\n" + r.details + "\n")
	}
	return b.String()
}

func capacityReport(res check.CapacityResult, whole bool) *report {
	r := &report{details: formatCapacity(res, whole)}
	bad := res.Tested - res.Good
	switch {
	case res.Tested == 0:
		r.tone, r.headline = theme.ColorNameWarning, T("Nothing was tested")
		r.sub = T("The test stopped before any data was checked.")
	case bad > 0:
		r.tone, r.headline = theme.ColorNameError, T("Fake or defective drive")
		r.sub = fmt.Sprintf(T("Only %s of %s hold data reliably. Do not store anything important on this drive."), formatBytes(res.Good), formatBytes(res.Tested))
	case res.Cancelled:
		r.tone, r.headline = theme.ColorNameWarning, T("Cancelled, no errors so far")
		r.sub = fmt.Sprintf(T("%s were checked without errors. The rest of the drive was not tested."), formatBytes(res.Tested))
	case res.WriteErrors > 0 || res.WriteError != "":
		r.tone, r.headline = theme.ColorNameWarning, T("Readable, but writing failed in places")
		r.sub = T("Everything written was read back correctly, but some blocks could not be written. The drive may be failing.")
	default:
		r.tone, r.headline = theme.ColorNameSuccess, T("Genuine, no errors found")
		r.sub = fmt.Sprintf(T("All %s were written and read back correctly."), formatBytes(res.Tested))
		if !whole {
			r.sub += " " + T("Space already in use was not tested.")
		}
	}
	if whole && res.FormatError != "" {
		if r.tone == theme.ColorNameSuccess {
			r.tone = theme.ColorNameWarning
		}
		r.sub += " " + T("Reformatting failed, please format the disk manually.")
	}
	first := T("none")
	if bad > 0 && res.FirstBad >= 0 {
		first = formatBytes(res.FirstBad)
	}
	r.metrics = [][2]string{{T("Tested"), formatBytes(res.Tested)}, {T("Error-free"), formatBytes(res.Good)}, {T("Corrupt"), formatBytes(bad)}, {T("First error at"), first}}
	if whole && res.FormatError == "" && res.FormattedSize > 0 {
		r.metrics = append(r.metrics, [2]string{T("New partition"), formatBytes(res.FormattedSize)})
	}
	if res.Tested > 0 {
		good := float32(float64(res.Good) / float64(res.Tested))
		r.visual = func() fyne.CanvasObject {
			return container.NewVBox(
				newBar(12, segment{good, theme.ColorNameSuccess}, segment{1 - good, theme.ColorNameError}),
				container.NewHBox(legend(theme.ColorNameSuccess, T("error-free")), legend(theme.ColorNameError, T("corrupt"))),
			)
		}
	}
	return r
}

func legend(tone fyne.ThemeColorName, s string) fyne.CanvasObject {
	dot := newBar(10, segment{1, tone})
	return container.NewHBox(container.NewCenter(container.NewGridWrap(fyne.NewSize(10, 10), dot)), text(s, theme.SizeNameCaptionText, theme.ColorNamePlaceHolder, false))
}

func benchReport(results []check.BenchResult, cancelled bool) *report {
	r := &report{tone: colorNameInfo, details: formatBench(results, cancelled)}
	var maxR, maxW float64
	for _, b := range results {
		maxR, maxW = math.Max(maxR, b.Read), math.Max(maxW, b.Write)
	}
	top := math.Max(maxR, maxW)
	if len(results) == 0 {
		r.tone, r.headline, r.sub = theme.ColorNameWarning, T("Nothing was measured"), T("The benchmark was cancelled before the first result.")
		return r
	}
	r.headline = fmt.Sprintf(T("Reads up to %s, writes up to %s"), rate(maxR), rate(maxW))
	r.sub = speedClass(maxR, maxW)
	if cancelled {
		r.tone, r.sub = theme.ColorNameWarning, T("Cancelled, only part of the tests ran.")
	}
	r.visual = func() fyne.CanvasObject {
		rows := container.NewVBox(container.NewHBox(legend(colorNameInfo, T("Read")), legend(theme.ColorNameSuccess, T("Write"))))
		for _, b := range results {
			rows.Add(benchRow(b, top))
		}
		rows.Add(text(T("SEQ = sequential, RND = random, T = parallel threads, 5 s per test."), theme.SizeNameCaptionText, theme.ColorNamePlaceHolder, false))
		return rows
	}
	return r
}

func benchRow(b check.BenchResult, top float64) fyne.CanvasObject {
	line := func(v float64, tone fyne.ThemeColorName) fyne.CanvasObject {
		f := float32(0)
		if top > 0 {
			f = float32(v / top)
		}
		val := text(rate(v), theme.SizeNameText, theme.ColorNameForeground, true)
		return container.NewBorder(nil, nil, nil, container.NewGridWrap(fyne.NewSize(110, val.MinSize().Height), val),
			container.NewVBox(layout.NewSpacer(), newBar(10, segment{f, tone}), layout.NewSpacer()))
	}
	name := text(b.Name, theme.SizeNameText, theme.ColorNameForeground, true)
	return container.NewBorder(nil, nil, container.NewGridWrap(fyne.NewSize(110, name.MinSize().Height), name), nil,
		container.NewGridWithColumns(2, line(b.Read, colorNameInfo), line(b.Write, theme.ColorNameSuccess)))
}

// speedClass puts the figures into words a buyer understands.
func speedClass(read, write float64) string {
	switch {
	case read < 45e6:
		return T("USB 2.0 speed. Fine for documents, slow for large files.")
	case read < 450e6:
		return T("USB 3 or SATA speed. Good for photos, videos and backups.")
	case read < 1500e6:
		return T("Fast SSD speed.")
	}
	return T("Very fast NVMe speed.")
}

func rate(bps float64) string {
	mb := bps / 1e6
	if mb >= 100 {
		return dec(mb, 0) + " MB/s"
	}
	return dec(mb, 1) + " MB/s"
}

func smartReport(s *smart.Report) *report {
	r := &report{details: formatSmart(s)}
	switch s.Health() {
	case smart.Good:
		r.tone, r.headline, r.sub = theme.ColorNameSuccess, T("Healthy"), T("The drive reports no problems.")
	case smart.Caution:
		r.tone, r.headline, r.sub = theme.ColorNameWarning, T("Showing signs of wear"), T("The drive reports remapped sectors, media errors or high wear. Keep a backup and watch it.")
	case smart.Bad:
		r.tone, r.headline, r.sub = theme.ColorNameError, T("Failing, back up your data now"), T("The drive itself reports that it is failing.")
	default:
		r.tone, r.headline, r.sub = colorNameInfo, T("No health data available"), T("USB sticks and memory cards usually report no SMART data. Use the capacity test to check them.")
	}
	add := func(k, v string) { r.metrics = append(r.metrics, [2]string{T(k), v}) }
	if s.Temperature.Current > 0 {
		add("Temperature", fmt.Sprintf("%d °C", s.Temperature.Current))
	}
	if s.PowerOnTime.Hours > 0 {
		add("Power-on hours", fmt.Sprintf("%d h", s.PowerOnTime.Hours))
	}
	if s.PowerCycleCount > 0 {
		add("Power cycles", fmt.Sprint(s.PowerCycleCount))
	}
	if n := s.NVMe; n != nil {
		add("Wear", fmt.Sprintf("%d %%", n.PercentageUsed))
		add("Available spare", fmt.Sprintf("%d %%", n.AvailableSpare))
		add("Data written", formatBytes(n.DataUnitsWritten*512000))
	}
	for _, a := range s.ATA.Table {
		switch a.ID {
		case 5:
			add("Reallocated sectors", a.Raw.String)
		case 197:
			add("Pending sectors", a.Raw.String)
		}
	}
	return r
}

func errorReport(msg string) *report {
	return &report{tone: theme.ColorNameError, headline: T("The test could not run"), sub: friendlyError(msg), details: msg}
}

// friendlyError explains common failures in plain words.
func friendlyError(msg string) string {
	m := strings.ToLower(msg)
	switch {
	case strings.Contains(m, "exit status 126"), strings.Contains(m, "dismissed"), strings.Contains(m, "user canceled"), strings.Contains(m, "-128"):
		return T("The password prompt was closed. This test needs administrator rights.")
	case strings.Contains(m, "exit status 127"), strings.Contains(m, "not authorized"), strings.Contains(m, "permission denied"), strings.Contains(m, "access is denied"):
		return T("VeriDisk did not get administrator rights for this step.")
	case strings.Contains(m, "not enough free space"):
		return T("There is not enough free space. The benchmark needs at least 128 MB.")
	case strings.Contains(m, check.ErrDiskChanged.Error()):
		return T("The drive was replaced or replugged after it was selected. Nothing was erased. Please select it again.")
	case strings.Contains(m, "smartctl"):
		return T("smartctl from smartmontools is missing or failed. Install smartmontools and try again.")
	}
	return msg
}

// resultCard renders a report.
func (u *ui) resultCard(r *report) fyne.CanvasObject {
	var stateIcon fyne.Resource
	switch r.tone {
	case theme.ColorNameSuccess:
		stateIcon = iconShield
	case theme.ColorNameWarning:
		stateIcon = theme.WarningIcon()
	case theme.ColorNameError:
		stateIcon = theme.ErrorIcon()
	default:
		stateIcon = theme.InfoIcon()
	}
	verdict := newPanel(container.NewBorder(nil, nil,
		container.NewCenter(icon(theme.NewColoredResource(stateIcon, r.tone), 36)), nil,
		container.NewVBox(text(r.headline, theme.SizeNameSubHeadingText, theme.ColorNameForeground, true), para(r.sub)),
	), r.tone)

	head := container.NewBorder(nil, nil, nil,
		text(r.when.Format("15:04"), theme.SizeNameCaptionText, theme.ColorNamePlaceHolder, false),
		container.NewVBox(text(r.title, theme.SizeNameText, theme.ColorNameForeground, true)),
	)
	body := container.NewVBox(head, text(r.disk, theme.SizeNameCaptionText, theme.ColorNamePlaceHolder, false), verdict)
	if len(r.metrics) > 0 {
		cols := len(r.metrics)
		if cols > 4 {
			cols = 4
		}
		grid := container.NewGridWithColumns(cols)
		for _, m := range r.metrics {
			grid.Add(container.NewVBox(
				text(m[0], theme.SizeNameCaptionText, theme.ColorNamePlaceHolder, false),
				text(m[1], theme.SizeNameSubHeadingText, theme.ColorNameForeground, true),
			))
		}
		body.Add(grid)
	}
	if r.visual != nil {
		body.Add(r.visual())
	}

	copyBtn := widget.NewButtonWithIcon(T("Copy"), theme.ContentCopyIcon(), nil)
	copyBtn.Importance = widget.LowImportance
	copyBtn.OnTapped = func() {
		u.win.Clipboard().SetContent(r.plain())
		copyBtn.SetText(T("Copied"))
		time.AfterFunc(2*time.Second, func() { copyBtn.SetText(T("Copy")) })
	}
	saveBtn := widget.NewButtonWithIcon(T("Save as file"), theme.DocumentSaveIcon(), func() { u.saveReport(r) })
	saveBtn.Importance = widget.LowImportance

	grid := widget.NewTextGrid()
	grid.SetText(r.details)
	details := widget.NewAccordion(widget.NewAccordionItem(T("Technical details"), container.NewHScroll(grid)))
	if r.details == "" {
		details.Hide()
	}
	body.Add(container.NewBorder(nil, nil, nil, container.NewHBox(copyBtn, saveBtn), details))
	return newPanel(body, "")
}

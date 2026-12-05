//go:build !nogui

package main

import (
	"bufio"
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"image/color"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/IT-EXPRESS-Bayern/veridisk/internal/check"
	"github.com/IT-EXPRESS-Bayern/veridisk/internal/disk"
	"github.com/IT-EXPRESS-Bayern/veridisk/internal/smart"
)

//go:embed assets/icon.png
var iconPNG []byte

var appIcon = fyne.NewStaticResource("icon.png", iconPNG)

// action is one test tile; reason says why it is unavailable for a disk.
type action struct {
	btn    *widget.Button
	note   *widget.RichText
	reason func(d disk.Disk) string
}

type ui struct {
	win     fyne.Window
	disks   []disk.Disk
	sel     int
	list    *widget.List
	actions []*action

	refreshBtn                *widget.Button
	sideList, sideEmpty       fyne.CanvasObject
	page                      *container.Scroll
	empty                     *fyne.Container
	emptyTitle, emptyBody     *widget.RichText
	emptyBox, header, content *fyne.Container
	tip                       *widget.RichText
	prog                      *panel
	progTitle, progPhase      *widget.RichText
	progPct, progStats        *widget.RichText
	progBar                   *bar
	cancelBtn, clearBtn       *widget.Button
	results                   *fyne.Container
	resultsHint               fyne.CanvasObject
	running, runningDisk      string
	mu                        sync.Mutex
	busy, quit                bool
	cancel                    func()
	signature                 string
}

func runGUI() {
	a := app.NewWithID("io.github.it-express-bayern.veridisk")
	a.SetIcon(appIcon)
	a.Settings().SetTheme(appTheme{})
	u := &ui{win: a.NewWindow("VeriDisk " + version), sel: -1}
	u.win.SetContent(u.build())
	u.win.SetCloseIntercept(u.close)
	u.win.Resize(fyne.NewSize(1120, 780))
	u.refresh()
	go u.watch()
	u.win.ShowAndRun()
}

// fixedWidth gives its content a constant width, for the sidebar.
type fixedWidth float32

func (w fixedWidth) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(float32(w), objs[0].MinSize().Height)
}

func (w fixedWidth) Layout(objs []fyne.CanvasObject, s fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(s)
	}
}

func (u *ui) build() fyne.CanvasObject {
	return container.NewPadded(container.NewBorder(nil, nil,
		container.New(fixedWidth(300), u.buildSidebar()), nil, u.buildMain()))
}

func (u *ui) buildSidebar() fyne.CanvasObject {
	brand := container.NewBorder(nil, nil, icon(appIcon, 40), nil, container.NewVBox(
		text("VeriDisk", theme.SizeNameSubHeadingText, theme.ColorNameForeground, true),
		text(T("Is your drive genuine?"), theme.SizeNameCaptionText, theme.ColorNamePlaceHolder, false),
	))
	u.refreshBtn = widget.NewButtonWithIcon("", theme.ViewRefreshIcon(), u.refresh)
	u.refreshBtn.Importance = widget.LowImportance
	head := container.NewVBox(brand, widget.NewSeparator(), container.NewBorder(nil, nil, nil, u.refreshBtn,
		text(T("DRIVES"), theme.SizeNameCaptionText, theme.ColorNamePlaceHolder, true)))

	u.list = widget.NewList(func() int { return len(u.disks) }, u.diskItem, u.updateDiskItem)
	u.list.OnSelected = func(id widget.ListItemID) {
		if id == u.sel {
			return
		}
		if u.isBusy() {
			u.list.Select(u.sel)
			return
		}
		u.sel = id
		u.showDisk()
	}
	u.sideList = u.list
	u.sideEmpty = container.NewVBox(para(T("No drives found yet. Plug in a USB stick, memory card or disk.")))
	foot := text(T("New drives appear automatically."), theme.SizeNameCaptionText, theme.ColorNamePlaceHolder, false)
	return newPanel(container.NewBorder(head, foot, nil, nil, container.NewStack(u.sideList, u.sideEmpty)), "")
}

func (u *ui) diskItem() fyne.CanvasObject {
	name := widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	name.Truncation = fyne.TextTruncateEllipsis
	sub := widget.NewLabel("")
	sub.Truncation = fyne.TextTruncateEllipsis
	info := container.NewVBox(name, sub)
	return container.NewBorder(nil, nil, container.NewCenter(icon(iconHDD, 32)), container.NewCenter(badge(T("System"), theme.ColorNameWarning)), info)
}

func (u *ui) updateDiskItem(id widget.ListItemID, o fyne.CanvasObject) {
	if id >= len(u.disks) {
		return
	}
	d := u.disks[id]
	row := o.(*fyne.Container).Objects
	info := row[0].(*fyne.Container).Objects
	info[0].(*widget.Label).SetText(diskName(d))
	info[1].(*widget.Label).SetText(diskSummary(d))
	img := row[1].(*fyne.Container).Objects[0].(*canvas.Image)
	img.Resource = theme.NewThemedResource(driveIcon(d.Bus, d.Model, d.Removable))
	img.Refresh()
	if d.System {
		row[2].(*fyne.Container).Objects[0].Show()
	} else {
		row[2].(*fyne.Container).Objects[0].Hide()
	}
}

func diskName(d disk.Disk) string {
	if strings.TrimSpace(d.Model) == "" {
		return T("Unknown drive")
	}
	return d.Model
}

func diskSummary(d disk.Disk) string {
	parts := []string{formatBytes(d.Size)}
	if d.Bus != "" {
		parts = append(parts, d.Bus)
	}
	if len(d.Mounts) > 0 {
		parts = append(parts, strings.Join(d.Mounts, ", "))
	}
	return strings.Join(parts, " · ")
}

func (u *ui) buildMain() fyne.CanvasObject {
	u.header = container.NewVBox()
	u.tip = para("")

	notMounted := func(d disk.Disk) string {
		if len(d.Mounts) == 0 {
			return T("Needs a mounted volume. Open the drive in your file manager first.")
		}
		return ""
	}
	notSystem := func(d disk.Disk) string {
		if d.System {
			return T("Locked: this drive runs your system.")
		}
		return ""
	}
	tiles := container.NewGridWithColumns(2,
		u.tile(iconShield, theme.ColorNamePrimary, T("Capacity test: free space"),
			T("Fills the free space with test data, reads it back and deletes it. Your files stay untouched."),
			T("Start test"), widget.HighImportance, u.runFree,
			func(d disk.Disk) string {
				if r := notSystem(d); r != "" {
					return r
				}
				return notMounted(d)
			}),
		u.tile(iconHeart, theme.ColorNameError, T("Health (SMART)"),
			T("Reads condition, temperature and operating hours from the drive. Changes nothing."),
			T("Check health"), widget.MediumImportance, u.runSmart, func(disk.Disk) string { return "" }),
		u.tile(iconGauge, colorNameInfo, T("Benchmark"),
			T("Measures read and write speed, sequential and random. Takes about a minute."),
			T("Measure speed"), widget.MediumImportance, u.runBench, notMounted),
		u.tile(iconErase, theme.ColorNameWarning, T("Capacity test: whole drive"),
			T("Checks every single block and reformats the drive afterwards. The most thorough test, but it ERASES ALL DATA."),
			T("Erase and test..."), widget.DangerImportance, u.confirmWhole, notSystem),
	)

	u.progTitle = text("", theme.SizeNameSubHeadingText, theme.ColorNameForeground, true)
	u.progPhase = text("", theme.SizeNameText, theme.ColorNamePlaceHolder, false)
	u.progPct = text("", theme.SizeNameHeadingText, theme.ColorNamePrimary, true)
	u.progPct.Segments[0].(*widget.TextSegment).Style.Alignment = fyne.TextAlignTrailing
	u.progStats = text("", theme.SizeNameText, theme.ColorNamePlaceHolder, false)
	u.progBar = newBar(10, segment{0, theme.ColorNamePrimary})
	u.cancelBtn = widget.NewButtonWithIcon(T("Cancel"), theme.CancelIcon(), u.stop)
	u.prog = newPanel(container.NewVBox(
		container.NewBorder(nil, nil, nil, u.cancelBtn, u.progTitle),
		container.NewBorder(nil, nil, nil, container.New(fixedWidth(100), u.progPct), container.NewVBox(layout.NewSpacer(), u.progPhase)),
		u.progBar, u.progStats,
	), theme.ColorNamePrimary)
	u.prog.Hide()

	u.clearBtn = widget.NewButtonWithIcon(T("Clear"), theme.DeleteIcon(), func() {
		u.results.RemoveAll()
		u.clearBtn.Disable()
		u.resultsHint.Show()
		u.content.Refresh()
	})
	u.clearBtn.Importance = widget.LowImportance
	u.clearBtn.Disable()
	u.results = container.NewVBox()
	u.resultsHint = para(T("No results yet. Choose a test above; results appear here and stay until you close VeriDisk."))

	u.content = container.NewVBox(
		u.header,
		section(T("Choose a test"), nil), u.tip, tiles,
		u.prog,
		section(T("Results"), u.clearBtn), u.resultsHint, u.results,
	)
	gutter := canvas.NewRectangle(color.Transparent)
	gutter.SetMinSize(fyne.NewSize(theme.Padding()*3, 0))
	u.page = container.NewVScroll(container.NewBorder(nil, nil, nil, gutter, u.content))

	u.emptyTitle = text("", theme.SizeNameHeadingText, theme.ColorNameForeground, true)
	u.emptyBody = text("", theme.SizeNameText, theme.ColorNamePlaceHolder, false)
	u.emptyBody.Segments[0].(*widget.TextSegment).Style.Alignment = fyne.TextAlignCenter
	retry := widget.NewButtonWithIcon(T("Search again"), theme.ViewRefreshIcon(), u.refresh)
	retry.Importance = widget.HighImportance
	u.emptyBox = container.NewVBox(
		container.NewCenter(icon(theme.NewDisabledResource(iconUSB), 72)),
		container.NewCenter(u.emptyTitle), container.NewCenter(u.emptyBody), container.NewCenter(retry))
	u.empty = container.NewCenter(u.emptyBox)
	u.empty.Hide()
	return container.NewStack(u.page, u.empty)
}

func section(title string, right fyne.CanvasObject) fyne.CanvasObject {
	t := text(title, theme.SizeNameSubHeadingText, theme.ColorNameForeground, true)
	if right == nil {
		return t
	}
	return container.NewBorder(nil, nil, nil, right, t)
}

func (u *ui) tile(res fyne.Resource, tone fyne.ThemeColorName, title, desc, label string,
	imp widget.ButtonImportance, run func(), reason func(disk.Disk) string) fyne.CanvasObject {
	a := &action{reason: reason, note: text("", theme.SizeNameCaptionText, theme.ColorNameWarning, false)}
	a.note.Wrapping = fyne.TextWrapWord
	a.btn = widget.NewButton(label, run)
	a.btn.Importance = imp
	u.actions = append(u.actions, a)
	head := container.NewBorder(nil, nil, container.NewCenter(icon(theme.NewColoredResource(res, tone), 30)), nil,
		text(title, theme.SizeNameSubHeadingText, theme.ColorNameForeground, true))
	return newPanel(container.NewBorder(head, container.NewVBox(a.note, container.NewHBox(a.btn)), nil, nil, para(desc)), "")
}

func (u *ui) current() (disk.Disk, bool) {
	if u.sel < 0 || u.sel >= len(u.disks) {
		return disk.Disk{}, false
	}
	return u.disks[u.sel], true
}

func (u *ui) isBusy() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.busy
}

func diskSignature(disks []disk.Disk) string {
	var b strings.Builder
	for _, d := range disks {
		fmt.Fprintf(&b, "%s|%s|%s|%d|%v|%s\n", d.Path, d.Model, d.Serial, d.Size, d.System, strings.Join(d.Mounts, ","))
	}
	return b.String()
}

func (u *ui) refresh() {
	disks, err := disk.List()
	u.apply(disks, err)
}

// watch picks up drives that are plugged in or removed while idle.
func (u *ui) watch() {
	for range time.Tick(3 * time.Second) {
		if u.isBusy() {
			continue
		}
		disks, err := disk.List()
		u.mu.Lock()
		changed := err == nil && diskSignature(disks) != u.signature
		u.mu.Unlock()
		if changed && !u.isBusy() {
			u.apply(disks, nil)
		}
	}
}

func (u *ui) apply(disks []disk.Disk, err error) {
	prev := ""
	if d, ok := u.current(); ok {
		prev = d.Path
	}
	u.mu.Lock()
	u.signature = diskSignature(disks)
	u.mu.Unlock()
	u.disks, u.sel = disks, -1
	for i, d := range disks {
		if d.Path == prev {
			u.sel = i
		}
	}
	if u.sel < 0 {
		u.sel = preferredDisk(disks)
	}
	u.list.UnselectAll()
	u.list.Refresh()
	if err != nil || len(disks) == 0 {
		u.sel = -1
		u.sideList.Hide()
		u.sideEmpty.Show()
		u.page.Hide()
		if err != nil {
			setText(u.emptyTitle, T("Drives cannot be read"))
			setText(u.emptyBody, friendlyError(err.Error()))
		} else {
			setText(u.emptyTitle, T("No drive found"))
			setText(u.emptyBody, T("Plug in a USB stick, memory card or disk.")+"\n"+T("It appears here automatically."))
		}
		u.empty.Show()
		u.emptyBox.Refresh()
		u.empty.Refresh()
		return
	}
	u.empty.Hide()
	u.sideEmpty.Hide()
	u.sideList.Show()
	u.page.Show()
	sel := u.sel
	u.sel = -1
	u.list.Select(sel)
}

// preferredDisk picks the drive people most likely want to test: removable
// drives first, never the system disk if anything else is there.
func preferredDisk(disks []disk.Disk) int {
	best := 0
	for i, d := range disks {
		if !d.System && d.Removable {
			return i
		}
		if !d.System && disks[best].System {
			best = i
		}
	}
	return best
}

func (u *ui) showDisk() {
	d, ok := u.current()
	if !ok {
		return
	}
	badges := container.NewHBox()
	if d.Bus != "" {
		badges.Add(badge(d.Bus, colorNameInfo))
	}
	if d.Removable {
		badges.Add(badge(T("Removable"), colorNameInfo))
	}
	if d.System {
		badges.Add(badge(T("System"), theme.ColorNameWarning))
	}
	facts := []string{formatBytes(d.Size) + " " + T("(reported)")}
	if d.Serial != "" {
		facts = append(facts, T("Serial number")+" "+d.Serial)
	}
	facts = append(facts, d.Path)
	top := container.NewBorder(nil, nil,
		container.NewCenter(icon(theme.NewPrimaryThemedResource(driveIcon(d.Bus, d.Model, d.Removable)), 56)),
		container.NewVBox(badges),
		container.NewVBox(
			text(diskName(d), theme.SizeNameHeadingText, theme.ColorNameForeground, true),
			text(strings.Join(facts, "  ·  "), theme.SizeNameText, theme.ColorNamePlaceHolder, false),
		))
	box := container.NewVBox(top)
	for _, m := range d.Mounts {
		free, total, err := disk.VolumeSpace(m)
		if err != nil || total <= 0 {
			box.Add(text(m, theme.SizeNameText, theme.ColorNameForeground, true))
			continue
		}
		used := float32(1 - float64(free)/float64(total))
		box.Add(container.NewVBox(
			container.NewBorder(nil, nil, text(m, theme.SizeNameText, theme.ColorNameForeground, true),
				text(fmt.Sprintf(T("%s free of %s"), formatBytes(free), formatBytes(total)), theme.SizeNameText, theme.ColorNamePlaceHolder, false)),
			newBar(8, segment{used, theme.ColorNamePrimary}),
		))
	}
	u.header.Objects = []fyne.CanvasObject{newPanel(box, "")}
	if d.System {
		u.header.Add(newPanel(container.NewBorder(nil, nil,
			container.NewCenter(icon(theme.NewWarningThemedResource(theme.WarningIcon()), 24)), nil,
			para(T("This disk holds the running system. Capacity tests are disabled for it."))), theme.ColorNameWarning))
	}
	u.content.Refresh()
	switch {
	case d.System:
		setText(u.tip, T("For the system drive, the health check shows whether it is wearing out."))
	case d.Removable || d.Bus == "USB" || strings.Contains(d.Bus, "SD"):
		setText(u.tip, T("New USB stick or memory card? Run a capacity test: it reveals fake sizes that every file manager believes."))
	default:
		setText(u.tip, T("For internal disks and SSDs, the health check is the best place to start."))
	}
	u.updateButtons()
}

func (u *ui) updateButtons() {
	busy := u.isBusy()
	d, ok := u.current()
	for _, a := range u.actions {
		reason := ""
		if ok {
			reason = a.reason(d)
		}
		if busy || !ok || reason != "" {
			a.btn.Disable()
		} else {
			a.btn.Enable()
		}
		if reason != "" && !busy {
			setText(a.note, reason)
			a.note.Show()
		} else {
			a.note.Hide()
		}
	}
	if busy {
		u.refreshBtn.Disable()
		u.cancelBtn.Enable()
	} else {
		u.refreshBtn.Enable()
	}
}

// reveal scrolls the page so that o is visible at the top.
func (u *ui) reveal(o fyne.CanvasObject) {
	u.page.Offset = fyne.NewPos(0, o.Position().Y-theme.Padding())
	u.page.Refresh()
}

func (u *ui) progress(p check.Progress) {
	label := T(phaseLabels[p.Phase])
	if p.Step != "" {
		label = p.Step + "  ·  " + label
	}
	setText(u.progPhase, label)
	frac := 0.0
	if p.Total > 0 {
		frac = float64(p.Done) / float64(p.Total)
		setText(u.progPct, dec(frac*100, 0)+" %")
	} else {
		setText(u.progPct, "")
	}
	u.progBar.segs[0].frac = float32(frac)
	u.progBar.Refresh()
	var stats []string
	if p.Total > 0 && p.Step == "" {
		stats = append(stats, fmt.Sprintf(T("%s of %s"), formatBytes(p.Done), formatBytes(p.Total)))
	}
	if p.Rate > 0 {
		stats = append(stats, rate(p.Rate))
		if p.Total > p.Done && p.Step == "" {
			left := time.Duration(float64(p.Total-p.Done) / p.Rate * float64(time.Second))
			stats = append(stats, fmt.Sprintf(T("about %s left"), formatDuration(left)))
		}
	}
	setText(u.progStats, strings.Join(stats, "  ·  "))
}

func formatDuration(d time.Duration) string {
	switch {
	case d < time.Minute:
		return T("less than a minute")
	case d < time.Hour:
		return fmt.Sprintf(T("%d min"), int(d.Minutes()+0.5))
	}
	return fmt.Sprintf(T("%d h %d min"), int(d.Hours()), int(d.Minutes())%60)
}

// begin marks the UI busy; cancel is what the Cancel button will call.
func (u *ui) begin(title string, cancel func()) bool {
	u.mu.Lock()
	if u.busy {
		u.mu.Unlock()
		return false
	}
	u.busy, u.cancel = true, cancel
	u.mu.Unlock()
	u.running = title
	if d, ok := u.current(); ok {
		u.runningDisk = diskName(d) + "  ·  " + diskSummary(d)
	}
	setText(u.progTitle, title)
	setText(u.progPhase, T("Starting..."))
	setText(u.progPct, "")
	setText(u.progStats, "")
	u.progBar.segs[0].frac = 0
	u.progBar.Refresh()
	u.prog.Show()
	u.content.Refresh()
	u.updateButtons()
	u.reveal(u.prog)
	return true
}

func (u *ui) end(r *report) {
	u.mu.Lock()
	u.busy, u.cancel = false, nil
	quit := u.quit
	u.mu.Unlock()
	r.title, r.disk, r.when = u.running, u.runningDisk, time.Now()
	u.prog.Hide()
	u.results.Objects = append([]fyne.CanvasObject{u.resultCard(r)}, u.results.Objects...)
	u.resultsHint.Hide()
	u.clearBtn.Enable()
	u.content.Refresh()
	u.updateButtons()
	u.reveal(u.results)
	if quit {
		fyne.CurrentApp().Quit()
	}
}

// fail shows a result for a test that could not start.
func (u *ui) fail(title string, err error) {
	if !u.begin(title, nil) {
		return
	}
	u.end(errorReport(err.Error()))
}

func (u *ui) stop() {
	u.mu.Lock()
	cancel := u.cancel
	u.mu.Unlock()
	if cancel != nil {
		cancel()
		setText(u.progPhase, T("Cancelling..."))
		u.cancelBtn.Disable()
	}
}

func (u *ui) close() {
	if !u.isBusy() {
		u.win.Close()
		return
	}
	dialog.ShowConfirm(T("Test running"),
		T("Cancel the running test and quit?\nA whole-disk test reformats the disk before it stops."),
		func(ok bool) {
			if !ok {
				return
			}
			u.mu.Lock()
			u.quit = true
			u.mu.Unlock()
			u.stop()
		}, u.win)
}

// runLocal runs fn in this process.
func (u *ui) runLocal(title string, fn func(ctx context.Context) (*report, error)) {
	ctx, cancel := context.WithCancel(context.Background())
	if !u.begin(title, cancel) {
		cancel()
		return
	}
	go func() {
		r, err := fn(ctx)
		cancel()
		if err != nil {
			r = errorReport(err.Error())
		}
		u.end(r)
	}()
}

func (u *ui) runSmart() {
	d, ok := u.current()
	if !ok {
		return
	}
	title := T("Health (SMART)")
	// smartctl runs inside a privileged copy of VeriDisk, so the copy bundled
	// with the app is found even where root cannot see the app's files.
	self, err := selfPath()
	if err == nil {
		var cmd *exec.Cmd
		if cmd, err = privileged(self, "info", "--ipc", d.Path); err == nil {
			u.runHelper(title, cmd, func(raw json.RawMessage) (*report, error) {
				var r smart.Report
				if err := json.Unmarshal(raw, &r); err != nil {
					return nil, err
				}
				return smartReport(&r), nil
			})
			return
		}
	}
	u.fail(title, err)
}

// runFree and runBench use the first volume of a disk with several.
func (u *ui) runFree() {
	d, ok := u.current()
	if !ok || len(d.Mounts) == 0 {
		return
	}
	root := d.Mounts[0]
	u.runLocal(fmt.Sprintf(T("Capacity test (free space) on %s"), root), func(ctx context.Context) (*report, error) {
		res, err := check.TestFreeSpace(ctx, root, u.progress)
		if err != nil {
			return nil, err
		}
		return capacityReport(res, false), nil
	})
}

func (u *ui) runBench() {
	d, ok := u.current()
	if !ok || len(d.Mounts) == 0 {
		return
	}
	root := d.Mounts[0]
	u.runLocal(fmt.Sprintf(T("Benchmark on %s"), root), func(ctx context.Context) (*report, error) {
		results, err := check.Bench(ctx, root, u.progress)
		if err != nil {
			return nil, err
		}
		return benchReport(results, ctx.Err() != nil), nil
	})
}

// confirmWhole asks for a typed confirmation, so the erase cannot happen
// by a reflexive click.
func (u *ui) confirmWhole() {
	d, ok := u.current()
	if !ok || d.System {
		return
	}
	word := T("ERASE")
	entry := widget.NewEntry()
	entry.SetPlaceHolder(word)
	var dlg *dialog.CustomDialog
	okBtn := widget.NewButtonWithIcon(T("Erase and test"), theme.DeleteIcon(), func() {
		dlg.Hide()
		u.runWhole(d)
	})
	okBtn.Importance = widget.DangerImportance
	okBtn.Disable()
	cancelBtn := widget.NewButton(T("Cancel"), func() { dlg.Hide() })
	entry.OnChanged = func(s string) {
		if strings.EqualFold(strings.TrimSpace(s), word) {
			okBtn.Enable()
		} else {
			okBtn.Disable()
		}
	}
	entry.OnSubmitted = func(string) {
		if !okBtn.Disabled() {
			okBtn.OnTapped()
		}
	}
	vols := strings.Join(d.Mounts, ", ")
	if vols == "" {
		vols = "-"
	}
	facts := container.New(layout.NewFormLayout())
	for _, kv := range [][2]string{{T("Model"), diskName(d)}, {T("Capacity (reported)"), formatBytes(d.Size)}, {T("Serial number"), d.Serial}, {T("Volume"), vols}, {T("Device"), d.Path}} {
		if kv[1] != "" {
			facts.Add(text(kv[0], theme.SizeNameText, theme.ColorNamePlaceHolder, false))
			facts.Add(text(kv[1], theme.SizeNameText, theme.ColorNameForeground, true))
		}
	}
	content := container.NewVBox(
		newPanel(container.NewBorder(nil, nil, container.NewCenter(icon(theme.NewErrorThemedResource(theme.WarningIcon()), 28)), nil,
			text(T("All data on this drive will be erased."), theme.SizeNameSubHeadingText, theme.ColorNameForeground, true)), theme.ColorNameError),
		facts,
		para(T("Every block is written and verified, then a new exFAT partition is created. Large drives take several hours. Do not unplug the drive while the test runs.")),
		text(fmt.Sprintf(T("Type %s to confirm:"), word), theme.SizeNameText, theme.ColorNameForeground, true),
		entry,
	)
	dlg = dialog.NewCustomWithoutButtons(T("Erase drive and test?"), content, u.win)
	dlg.SetButtons([]fyne.CanvasObject{cancelBtn, okBtn})
	dlg.Resize(fyne.NewSize(560, content.MinSize().Height+140))
	dlg.Show()
	u.win.Canvas().Focus(entry)
}

// runWhole hands the destructive test to a privileged copy of this program,
// which re-validates the disk identity itself.
func (u *ui) runWhole(d disk.Disk) {
	title := fmt.Sprintf(T("Capacity test (whole disk) on %s"), diskName(d))
	self, err := selfPath()
	if err != nil {
		u.fail(title, err)
		return
	}
	cmd, err := privileged(self, "test-disk", "--ipc", "--yes",
		"--model", d.Model, "--serial", d.Serial, "--size", strconv.FormatInt(d.Size, 10), d.Path)
	if err != nil {
		u.fail(title, err)
		return
	}
	u.runHelper(title, cmd, func(raw json.RawMessage) (*report, error) {
		var res check.CapacityResult
		if err := json.Unmarshal(raw, &res); err != nil {
			return nil, err
		}
		return capacityReport(res, true), nil
	})
}

// runHelper streams the JSON lines of a helper process. Closing its stdin
// asks it to stop, which works across privilege boundaries.
func (u *ui) runHelper(title string, cmd *exec.Cmd, render func(json.RawMessage) (*report, error)) {
	stdin, err := cmd.StdinPipe()
	if err != nil {
		u.fail(title, err)
		return
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		u.fail(title, err)
		return
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if !u.begin(title, func() { stdin.Close() }) {
		return
	}
	if err := cmd.Start(); err != nil {
		u.end(errorReport(err.Error()))
		return
	}
	go func() {
		var r *report
		sc := bufio.NewScanner(stdout)
		sc.Buffer(make([]byte, 64<<10), 16<<20)
		for sc.Scan() {
			var m message
			if json.Unmarshal(sc.Bytes(), &m) != nil {
				continue
			}
			switch {
			case m.Progress != nil:
				u.progress(*m.Progress)
			case m.Result != nil:
				var err error
				if r, err = render(m.Result); err != nil {
					r = errorReport(err.Error())
				}
			case m.Error != "":
				r = errorReport(m.Error)
			}
		}
		err := cmd.Wait()
		if r == nil {
			msg := strings.TrimSpace(stderr.String())
			if msg == "" && err != nil {
				msg = err.Error()
			}
			if msg == "" {
				msg = T("The helper ended without a result.")
			}
			r = errorReport(msg)
		}
		u.end(r)
	}()
}

func (u *ui) saveReport(r *report) {
	d := dialog.NewFileSave(func(w fyne.URIWriteCloser, err error) {
		if err != nil {
			dialog.ShowError(err, u.win)
			return
		}
		if w == nil {
			return
		}
		defer w.Close()
		if _, err := w.Write([]byte(r.plain())); err != nil {
			dialog.ShowError(err, u.win)
		}
	}, u.win)
	d.SetFileName("veridisk-" + r.when.Format("2006-01-02-1504") + ".txt")
	d.Show()
}

//go:build !nogui

package main

import (
	"bufio"
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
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

type ui struct {
	win    fyne.Window
	disks  []disk.Disk
	picker *widget.Select
	out    *widget.TextGrid
	scroll *container.Scroll
	bar    *widget.ProgressBar
	status *widget.Label

	refreshBtn, smartBtn, freeBtn, wholeBtn, benchBtn, cancelBtn *widget.Button

	mu     sync.Mutex
	busy   bool
	cancel func()
	quit   bool
}

func runGUI() {
	a := app.NewWithID("io.github.it-express-bayern.veridisk")
	a.SetIcon(fyne.NewStaticResource("icon.png", iconPNG))
	u := &ui{win: a.NewWindow("VeriDisk " + version)}
	u.build()
	u.win.Resize(fyne.NewSize(920, 640))
	u.refresh()
	u.win.ShowAndRun()
}

func (u *ui) build() {
	u.picker = widget.NewSelect(nil, func(string) { u.showDisk() })
	u.refreshBtn = widget.NewButtonWithIcon(T("Refresh"), theme.ViewRefreshIcon(), u.refresh)
	u.smartBtn = widget.NewButtonWithIcon(T("Health (SMART)"), theme.InfoIcon(), u.runSmart)
	u.freeBtn = widget.NewButtonWithIcon(T("Capacity: free space"), theme.StorageIcon(), u.runFree)
	u.wholeBtn = widget.NewButtonWithIcon(T("Capacity: whole disk"), theme.WarningIcon(), u.confirmWhole)
	u.benchBtn = widget.NewButtonWithIcon(T("Benchmark"), theme.MediaFastForwardIcon(), u.runBench)
	u.cancelBtn = widget.NewButtonWithIcon(T("Cancel"), theme.CancelIcon(), u.stop)
	u.out = widget.NewTextGrid()
	u.scroll = container.NewScroll(u.out)
	u.bar = widget.NewProgressBar()
	u.status = widget.NewLabel("")

	top := container.NewVBox(
		container.NewBorder(nil, nil, widget.NewLabel(T("Disk")), u.refreshBtn, u.picker),
		container.NewHBox(u.smartBtn, u.freeBtn, u.wholeBtn, u.benchBtn, layout.NewSpacer(), u.cancelBtn),
	)
	u.win.SetContent(container.NewBorder(top, container.NewVBox(u.bar, u.status), nil, nil, u.scroll))
	u.win.SetCloseIntercept(u.close)
	u.updateButtons()
}

func (u *ui) current() (disk.Disk, bool) {
	i := u.picker.SelectedIndex()
	if i < 0 || i >= len(u.disks) {
		return disk.Disk{}, false
	}
	return u.disks[i], true
}

func (u *ui) isBusy() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.busy
}

func (u *ui) refresh() {
	disks, err := disk.List()
	u.disks = disks
	names := make([]string, len(disks))
	for i, d := range disks {
		names[i] = d.String()
	}
	u.picker.Options = names
	u.picker.ClearSelected()
	switch {
	case err != nil:
		u.setText(T("Cannot list disks: ") + err.Error())
	case len(names) == 0:
		u.setText(T("No disks found."))
	default:
		u.picker.SetSelectedIndex(0)
	}
	u.updateButtons()
}

func (u *ui) showDisk() {
	if d, ok := u.current(); ok {
		u.setText(formatDisk(d))
	}
	u.updateButtons()
}

func (u *ui) updateButtons() {
	idle := !u.isBusy()
	d, ok := u.current()
	enable := func(b *widget.Button, on bool) {
		if on {
			b.Enable()
		} else {
			b.Disable()
		}
	}
	enable(u.refreshBtn, idle)
	enable(u.smartBtn, idle && ok)
	enable(u.freeBtn, idle && ok && !d.System && len(d.Mounts) > 0)
	enable(u.wholeBtn, idle && ok && !d.System)
	enable(u.benchBtn, idle && ok && len(d.Mounts) > 0)
	enable(u.cancelBtn, !idle)
	if idle {
		u.picker.Enable()
	} else {
		u.picker.Disable()
	}
}

func (u *ui) setText(s string) {
	u.out.SetText(s)
	u.scroll.ScrollToTop()
}

func (u *ui) appendText(s string) {
	if cur := u.out.Text(); cur != "" {
		s = cur + "\n\n" + s
	}
	u.out.SetText(s)
	u.scroll.ScrollToBottom()
}

func (u *ui) progress(p check.Progress) {
	u.status.SetText(statusLine(p))
	if p.Total > 0 {
		u.bar.SetValue(float64(p.Done) / float64(p.Total))
	}
}

// begin marks the UI busy; cancel is what the Cancel button will call.
func (u *ui) begin(cancel func()) bool {
	u.mu.Lock()
	if u.busy {
		u.mu.Unlock()
		return false
	}
	u.busy, u.cancel = true, cancel
	u.mu.Unlock()
	u.bar.SetValue(0)
	u.updateButtons()
	return true
}

func (u *ui) end(title, text string) {
	u.mu.Lock()
	u.busy, u.cancel = false, nil
	quit := u.quit
	u.mu.Unlock()
	u.appendText(title + "\n" + text)
	u.status.SetText("")
	u.bar.SetValue(0)
	u.updateButtons()
	if quit {
		fyne.CurrentApp().Quit()
	}
}

func (u *ui) stop() {
	u.mu.Lock()
	cancel := u.cancel
	u.mu.Unlock()
	if cancel != nil {
		cancel()
		u.status.SetText(T("Cancelling..."))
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
func (u *ui) runLocal(title string, fn func(ctx context.Context) (string, error)) {
	ctx, cancel := context.WithCancel(context.Background())
	if !u.begin(cancel) {
		cancel()
		return
	}
	go func() {
		text, err := fn(ctx)
		cancel()
		if err != nil {
			text = strings.TrimSpace(text + "\n" + T("Error: ") + err.Error())
		}
		u.end(title, text)
	}()
}

func (u *ui) runSmart() {
	d, ok := u.current()
	if !ok {
		return
	}
	title := T("Health (SMART)") + ": " + d.Model
	// smartctl runs inside a privileged copy of VeriDisk, so the copy bundled
	// with the app is found even where root cannot see the app's files.
	self, err := selfPath()
	if err == nil {
		var cmd *exec.Cmd
		if cmd, err = privileged(self, "info", "--ipc", d.Path); err == nil {
			u.runHelper(title, cmd, func(raw json.RawMessage) (string, error) {
				var r smart.Report
				if err := json.Unmarshal(raw, &r); err != nil {
					return "", err
				}
				return formatSmart(&r), nil
			})
			return
		}
	}
	u.appendText(title + "\n" + T("Error: ") + err.Error())
}

// runFree and runBench use the first volume of a disk with several.
func (u *ui) runFree() {
	d, ok := u.current()
	if !ok || len(d.Mounts) == 0 {
		return
	}
	root := d.Mounts[0]
	u.runLocal(fmt.Sprintf(T("Capacity test (free space) on %s"), root), func(ctx context.Context) (string, error) {
		res, err := check.TestFreeSpace(ctx, root, u.progress)
		if err != nil {
			return "", err
		}
		return formatCapacity(res, false), nil
	})
}

func (u *ui) runBench() {
	d, ok := u.current()
	if !ok || len(d.Mounts) == 0 {
		return
	}
	root := d.Mounts[0]
	u.runLocal(fmt.Sprintf(T("Benchmark on %s"), root), func(ctx context.Context) (string, error) {
		results, err := check.Bench(ctx, root, u.progress)
		if err != nil {
			return "", err
		}
		return formatBench(results, ctx.Err() != nil), nil
	})
}

func (u *ui) confirmWhole() {
	d, ok := u.current()
	if !ok || d.System {
		return
	}
	msg := fmt.Sprintf(T("ALL DATA on this disk will be erased:\n\n%s, %s\nSerial number: %s\nVolumes: %s\n\nEvery block is written and verified, then a new exFAT partition is created.\nLarge disks take several hours.\n\nContinue?"),
		d.Model, formatBytes(d.Size), d.Serial, strings.Join(d.Mounts, ", "))
	dlg := dialog.NewConfirm(T("Erase disk?"), msg, func(ok bool) {
		if ok {
			u.runWhole(d)
		}
	}, u.win)
	dlg.SetConfirmText(T("Erase and test"))
	dlg.SetDismissText(T("Cancel"))
	dlg.Show()
}

// runWhole hands the destructive test to a privileged copy of this program,
// which re-validates the disk identity itself.
func (u *ui) runWhole(d disk.Disk) {
	title := fmt.Sprintf(T("Capacity test (whole disk) on %s"), d.Model)
	self, err := selfPath()
	if err != nil {
		u.appendText(title + "\n" + T("Error: ") + err.Error())
		return
	}
	cmd, err := privileged(self, "test-disk", "--ipc", "--yes",
		"--model", d.Model, "--serial", d.Serial, "--size", strconv.FormatInt(d.Size, 10), d.Path)
	if err != nil {
		u.appendText(title + "\n" + T("Error: ") + err.Error())
		return
	}
	u.runHelper(title, cmd, func(raw json.RawMessage) (string, error) {
		var res check.CapacityResult
		if err := json.Unmarshal(raw, &res); err != nil {
			return "", err
		}
		return formatCapacity(res, true), nil
	})
}

// runHelper streams the JSON lines of a helper process. Closing its stdin
// asks it to stop, which works across privilege boundaries.
func (u *ui) runHelper(title string, cmd *exec.Cmd, render func(json.RawMessage) (string, error)) {
	fail := func(err error) { u.appendText(title + "\n" + T("Error: ") + err.Error()) }
	stdin, err := cmd.StdinPipe()
	if err != nil {
		fail(err)
		return
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		fail(err)
		return
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if !u.begin(func() { stdin.Close() }) {
		return
	}
	if err := cmd.Start(); err != nil {
		u.end(title, T("Error: ")+err.Error())
		return
	}
	go func() {
		var text []string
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
				s, err := render(m.Result)
				if err != nil {
					s = T("Error: ") + err.Error()
				}
				text = append(text, s)
			case m.Error != "":
				text = append(text, T("Error: ")+m.Error)
			}
		}
		err := cmd.Wait()
		if len(text) == 0 {
			msg := strings.TrimSpace(stderr.String())
			if msg == "" && err != nil {
				msg = err.Error()
			}
			if msg == "" {
				msg = T("The helper ended without a result.")
			}
			text = append(text, T("Error: ")+msg)
		}
		u.end(title, strings.Join(text, "\n"))
	}()
}

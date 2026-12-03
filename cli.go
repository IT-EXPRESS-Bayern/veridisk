package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"

	"github.com/IT-EXPRESS-Bayern/veridisk/internal/check"
	"github.com/IT-EXPRESS-Bayern/veridisk/internal/disk"
)

const usage = `VeriDisk %s - checks real capacity, health and speed of drives

Usage:
  veridisk                          start the graphical interface
  veridisk list                     list disks
  veridisk info <device>            show disk details and SMART data
  veridisk test-free <path>         test the free space of a mounted volume
  veridisk test-disk [--yes] <dev>  test the whole disk (ERASES ALL DATA)
  veridisk bench <path>             measure read and write speed
  veridisk version

Options (before the argument):
  --json    print JSON lines instead of text
`

// message is one JSON line on stdout in --json mode.
type message struct {
	Progress *check.Progress `json:"progress,omitempty"`
	Result   json.RawMessage `json:"result,omitempty"`
	Error    string          `json:"error,omitempty"`
}

type expect struct {
	model, serial string
	size          int64
}

func runCLI(args []string) int {
	attachConsole()
	name := args[0]
	switch name {
	case "version", "--version":
		fmt.Println(version)
		return 0
	case "help", "-h", "--help":
		fmt.Printf(usage, version)
		return 0
	}

	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "print JSON lines")
	ipc := fs.Bool("ipc", false, "internal: JSON output, cancel when stdin closes")
	yes := fs.Bool("yes", false, "do not ask for confirmation")
	model := fs.String("model", "", "abort unless the disk model matches")
	serial := fs.String("serial", "", "abort unless the serial number matches")
	size := fs.Int64("size", 0, "abort unless the disk size in bytes matches")
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if *ipc {
		*asJSON = true
		ctx = cancelOnEOF(ctx)
	}
	out := &output{json: *asJSON, enc: json.NewEncoder(os.Stdout)}

	var err error
	switch name {
	case "list":
		err = cmdList(out)
	case "info":
		err = cmdInfo(out, fs.Arg(0))
	case "test-free":
		err = cmdTestFree(ctx, out, fs.Arg(0))
	case "test-disk":
		err = cmdTestDisk(ctx, out, fs.Arg(0), expect{*model, *serial, *size}, *yes)
	case "bench":
		err = cmdBench(ctx, out, fs.Arg(0))
	default:
		fmt.Fprintf(os.Stderr, usage, version)
		return 2
	}
	if err != nil {
		out.fail(err)
		return 1
	}
	return 0
}

// cancelOnEOF cancels ctx once stdin is closed. The GUI uses this to stop a
// privileged helper it is not allowed to signal.
func cancelOnEOF(ctx context.Context) context.Context {
	ctx, cancel := context.WithCancel(ctx)
	go func() {
		_, _ = io.Copy(io.Discard, os.Stdin)
		cancel()
	}()
	return ctx
}

func cmdList(out *output) error {
	disks, err := disk.List()
	if err != nil {
		return err
	}
	out.result(disks, formatDiskList(disks))
	return nil
}

func lookup(path string) (disk.Disk, error) {
	if path == "" {
		return disk.Disk{}, errors.New(T("missing device, see 'veridisk list'"))
	}
	return disk.Find(path)
}

func cmdInfo(out *output, path string) error {
	d, err := lookup(path)
	if err != nil {
		return err
	}
	r, err := readSmart(d)
	if err != nil {
		return err
	}
	out.result(r, formatDisk(d)+"\n"+formatSmart(r))
	return nil
}

func cmdTestFree(ctx context.Context, out *output, root string) error {
	if root == "" {
		return errors.New(T("missing path of a mounted volume"))
	}
	res, err := check.TestFreeSpace(ctx, root, out.progress)
	if err != nil {
		return err
	}
	out.result(res, formatCapacity(res, false))
	return nil
}

func cmdTestDisk(ctx context.Context, out *output, path string, want expect, yes bool) error {
	if !isAdmin() {
		return errors.New(T("administrator or root rights required"))
	}
	d, err := lookup(path)
	if err != nil {
		return err
	}
	if d.System {
		return check.ErrSystemDisk
	}
	if (want.model != "" && want.model != d.Model) || (want.serial != "" && want.serial != d.Serial) || (want.size != 0 && want.size != d.Size) {
		return check.ErrDiskChanged
	}
	if !yes {
		if out.json {
			return errors.New(T("confirmation required, pass --yes"))
		}
		fmt.Fprintf(os.Stderr, T("ALL DATA on %s will be erased:")+"\n  %s  %s  %s\n"+T("Type YES to continue: "),
			d.Path, d.Model, d.Serial, formatBytes(d.Size))
		answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		if strings.TrimSpace(answer) != "YES" {
			return errors.New(T("aborted, nothing was changed"))
		}
	}
	res, err := check.TestWholeDisk(ctx, d, out.progress)
	if err != nil {
		return err
	}
	out.result(res, formatCapacity(res, true))
	return nil
}

func cmdBench(ctx context.Context, out *output, root string) error {
	if root == "" {
		return errors.New(T("missing path of a mounted volume"))
	}
	results, err := check.Bench(ctx, root, out.progress)
	if err != nil {
		return err
	}
	out.result(results, formatBench(results, ctx.Err() != nil))
	return nil
}

// output prints progress and results either as text or as JSON lines.
type output struct {
	json  bool
	enc   *json.Encoder
	width int
}

func (o *output) progress(p check.Progress) {
	if o.json {
		_ = o.enc.Encode(message{Progress: &p})
		return
	}
	line := statusLine(p)
	fmt.Fprintf(os.Stderr, "\r%-*s", o.width, line)
	if len(line) > o.width {
		o.width = len(line)
	}
}

func (o *output) result(v interface{}, text string) {
	if o.json {
		raw, err := json.Marshal(v)
		if err != nil {
			o.fail(err)
			return
		}
		_ = o.enc.Encode(message{Result: raw})
		return
	}
	o.endLine()
	fmt.Println(text)
}

func (o *output) fail(err error) {
	if o.json {
		_ = o.enc.Encode(message{Error: err.Error()})
		return
	}
	o.endLine()
	fmt.Fprintln(os.Stderr, "veridisk: "+err.Error())
}

func (o *output) endLine() {
	if o.width > 0 {
		fmt.Fprintln(os.Stderr)
		o.width = 0
	}
}

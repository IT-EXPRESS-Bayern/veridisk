package main

import (
	"os"
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

const createNoWindow = 0x08000000

// privileged returns a command for name. The application manifest already
// requires administrator rights, which child processes inherit.
func privileged(name string, args ...string) (*exec.Cmd, error) {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	return cmd, nil
}

func isAdmin() bool { return windows.GetCurrentProcessToken().IsElevated() }

// attachConsole gives the GUI-subsystem binary the parent's console when it
// is used from a command prompt. Redirected output is left alone.
func attachConsole() {
	if _, err := windows.GetFileType(windows.Handle(os.Stdout.Fd())); err == nil {
		return
	}
	attach := windows.NewLazySystemDLL("kernel32.dll").NewProc("AttachConsole")
	if r, _, _ := attach.Call(uintptr(^uint32(0))); r == 0 { // ATTACH_PARENT_PROCESS
		return
	}
	if f, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
		os.Stdout, os.Stderr = f, f
	}
	if f, err := os.OpenFile("CONIN$", os.O_RDONLY, 0); err == nil {
		os.Stdin = f
	}
}

func systemLanguage() string {
	id, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	if id&0x3ff == 0x07 { // LANG_GERMAN
		return "de"
	}
	return "en"
}

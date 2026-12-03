package main

import (
	"errors"
	"os"
	"os/exec"
)

// privileged returns a command that runs name as root through polkit.
func privileged(name string, args ...string) (*exec.Cmd, error) {
	if isAdmin() {
		return exec.Command(name, args...), nil
	}
	pkexec, err := exec.LookPath("pkexec")
	if err != nil {
		return nil, errors.New(T("pkexec not found, please start VeriDisk as root"))
	}
	return exec.Command(pkexec, append([]string{name}, args...)...), nil
}

func isAdmin() bool { return os.Geteuid() == 0 }

func attachConsole() {}

func systemLanguage() string { return envLanguage() }

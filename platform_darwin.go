package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// privileged returns a command that runs name as root through sudo, asking
// for the password with a native dialog. Unlike osascript's "with
// administrator privileges", this keeps stdin and stdout streaming.
func privileged(name string, args ...string) (*exec.Cmd, error) {
	if isAdmin() {
		return exec.Command(name, args...), nil
	}
	askpass, err := writeAskpass()
	if err != nil {
		return nil, err
	}
	cmd := exec.Command("/usr/bin/sudo", append([]string{"-A", "--", name}, args...)...)
	cmd.Env = append(os.Environ(), "SUDO_ASKPASS="+askpass)
	return cmd, nil
}

func writeAskpass() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir = filepath.Join(dir, "veridisk")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	script := fmt.Sprintf("#!/bin/sh\nexec /usr/bin/osascript -e 'text returned of (display dialog \"%s\" default answer \"\" with hidden answer with title \"VeriDisk\" with icon caution)'\n",
		T("VeriDisk needs administrator rights for this step. Please enter your password."))
	p := filepath.Join(dir, "askpass")
	if err := os.WriteFile(p, []byte(script), 0o700); err != nil {
		return "", err
	}
	return p, os.Chmod(p, 0o700)
}

func isAdmin() bool { return os.Geteuid() == 0 }

func attachConsole() {}

// systemLanguage falls back to the macOS locale, as apps started from the
// Finder do not inherit LANG.
func systemLanguage() string {
	if l := envLanguage(); l != "" {
		return l
	}
	out, _ := exec.Command("defaults", "read", "-g", "AppleLocale").Output()
	return strings.TrimSpace(string(out))
}

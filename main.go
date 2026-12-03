// VeriDisk checks whether drives really hold what they claim, reads their
// SMART health data and measures their speed.
package main

import (
	"os"
	"strings"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	// Finder on older macOS passes a process serial number as first argument.
	if len(os.Args) > 1 && !strings.HasPrefix(os.Args[1], "-psn_") {
		os.Exit(runCLI(os.Args[1:]))
	}
	runGUI()
}

// selfPath returns the program to re-launch for privileged work. Inside an
// AppImage the binary lives on a per-user FUSE mount that root cannot read,
// so the AppImage file itself is used.
func selfPath() (string, error) {
	if p := os.Getenv("APPIMAGE"); p != "" {
		return p, nil
	}
	return os.Executable()
}

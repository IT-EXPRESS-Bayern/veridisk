//go:build nogui

package main

import (
	"fmt"
	"os"
)

// runGUI is replaced by the usage text in builds without a graphical interface.
func runGUI() {
	fmt.Fprintf(os.Stderr, usage, version)
	os.Exit(2)
}

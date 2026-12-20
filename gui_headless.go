//go:build (!desktop && !bindings) || (!windows && !darwin)

package main

import (
	"os"
)

func canStartGUI() bool {
	return false
}

func runGUI() int {
	if isTerminal(os.Stdin) {
		return runTUI(cliOptions{})
	}
	targets := DiscoverTargets("", "", "")
	return cmdStatus(targets, false, true)
}

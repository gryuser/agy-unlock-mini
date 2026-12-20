package main

import "os"

func main() {
	CleanupOldBinary()
	if len(os.Args) > 1 {
		ensureConsole()
		os.Exit(runCLI(os.Args[1:]))
	}
	os.Exit(runGUI())
}

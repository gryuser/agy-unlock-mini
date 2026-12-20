//go:build windows

package main

import (
	"os"

	"golang.org/x/sys/windows"
)

const attachParentProcess = ^uint32(0) // 0xFFFFFFFF

var (
	modKernel32       = windows.NewLazySystemDLL("kernel32.dll")
	procAttachConsole = modKernel32.NewProc("AttachConsole")
)

// ensureConsole attaches to the parent console when launched as a Windows GUI
// subsystem binary from an interactive cmd/PowerShell window, while leaving
// redirected pipes and files completely untouched.
func ensureConsole() {
	outHandle, err := windows.GetStdHandle(windows.STD_OUTPUT_HANDLE)
	outUnknown := err != nil || outHandle == 0 || outHandle == windows.InvalidHandle
	if !outUnknown {
		ft, ftErr := windows.GetFileType(outHandle)
		outUnknown = ftErr != nil || ft == windows.FILE_TYPE_UNKNOWN
	}
	if !outUnknown {
		// stdout is already connected to a pipe, disk file, or console.
		return
	}

	r1, _, _ := procAttachConsole.Call(uintptr(attachParentProcess))
	if r1 == 0 {
		return
	}

	if conOut, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
		os.Stdout = conOut
		os.Stderr = conOut
	}

	inHandle, inErr := windows.GetStdHandle(windows.STD_INPUT_HANDLE)
	inUnknown := inErr != nil || inHandle == 0 || inHandle == windows.InvalidHandle
	if !inUnknown {
		ft, ftErr := windows.GetFileType(inHandle)
		inUnknown = ftErr != nil || ft == windows.FILE_TYPE_UNKNOWN
	}
	if inUnknown {
		if conIn, err := os.OpenFile("CONIN$", os.O_RDONLY, 0); err == nil {
			os.Stdin = conIn
		}
	}
}

//go:build windows

package main

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
)

const autoPatchWinTask = "AgyUnlockAutoPatch"

// AutoPatchState describes whether scheduled/watcher auto-patching is enabled.
type AutoPatchState struct {
	Enabled bool   `json:"enabled"`
	Backend string `json:"backend"`
}

func decodeWinOutput(b []byte) string {
	b = bytes.TrimSpace(b)
	if len(b) == 0 {
		return ""
	}
	if utf8.Valid(b) {
		return strings.TrimSpace(string(b))
	}
	return strings.TrimSpace(strings.ToValidUTF8(string(b), "\uFFFD"))
}

func formatWinCmdLine(args []string) string {
	quoted := make([]string, 0, len(args))
	for _, a := range args {
		quoted = append(quoted, syscall.EscapeArg(a))
	}
	return strings.Join(quoted, " ")
}

func runSchtasks(timeout time.Duration, args ...string) (int, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "schtasks", args...)
	cmd.Stdin = nil
	configureHiddenCmd(cmd)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	out := decodeWinOutput(stderr.Bytes())
	if out == "" {
		out = decodeWinOutput(stdout.Bytes())
	}
	if err == nil {
		return 0, out, nil
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		return exitErr.ExitCode(), out, err
	}
	return -1, out, err
}

// AutoPatchStatus checks whether the Windows Task Scheduler auto-patch task exists.
func AutoPatchStatus() AutoPatchState {
	code, _, err := runSchtasks(10*time.Second, "/Query", "/TN", autoPatchWinTask)
	if err == nil && code == 0 {
		return AutoPatchState{Enabled: true, Backend: "Task Scheduler (15m)"}
	}
	return AutoPatchState{Enabled: false, Backend: "off"}
}

// AutoPatchEnable registers a 15-minute Task Scheduler job to re-run `patch`.
func AutoPatchEnable(_ []Target) (bool, string) {
	selfCmd := SelfCommand()
	if len(selfCmd) == 0 {
		return false, "failed to resolve executable path"
	}
	patchCmd := append(append([]string{}, selfCmd...), "patch")
	trCmd := formatWinCmdLine(patchCmd)

	code, out, err := runSchtasks(
		15*time.Second,
		"/Create", "/F",
		"/SC", "MINUTE", "/MO", "15",
		"/TN", autoPatchWinTask,
		"/TR", trCmd,
	)
	if err == nil && code == 0 {
		return true, "Task Scheduler (every 15 min)"
	}
	if out != "" {
		return false, out
	}
	if err != nil {
		return false, fmt.Sprintf("schtasks failed: %v", err)
	}
	return false, "schtasks failed"
}

// AutoPatchDisable removes the Windows Task Scheduler auto-patch job.
func AutoPatchDisable() (bool, string) {
	code, _, err := runSchtasks(15*time.Second, "/Delete", "/F", "/TN", autoPatchWinTask)
	if err == nil && code == 0 {
		return true, "Task Scheduler"
	}
	return true, "already off"
}

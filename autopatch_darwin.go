//go:build darwin

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const autoPatchLaunchdLabel = "dev.agyunlock.autopatch"

// AutoPatchState describes whether scheduled/watcher auto-patching is enabled.
type AutoPatchState struct {
	Enabled bool   `json:"enabled"`
	Backend string `json:"backend"`
}

func autoPatchPlistPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "Library", "LaunchAgents", autoPatchLaunchdLabel+".plist")
}

func buildAutoPatchPlist(label string, args []string, watchPaths []string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\n")
	b.WriteString(`<plist version="1.0">` + "\n<dict>\n")
	b.WriteString("\t<key>Label</key>\n\t<string>" + xmlEscape(label) + "</string>\n")
	b.WriteString("\t<key>ProgramArguments</key>\n\t<array>\n")
	for _, a := range args {
		b.WriteString("\t\t<string>" + xmlEscape(a) + "</string>\n")
	}
	b.WriteString("\t</array>\n")
	b.WriteString("\t<key>WatchPaths</key>\n\t<array>\n")
	for _, p := range watchPaths {
		b.WriteString("\t\t<string>" + xmlEscape(p) + "</string>\n")
	}
	b.WriteString("\t</array>\n")
	b.WriteString("\t<key>RunAtLoad</key>\n\t<true/>\n")
	b.WriteString("\t<key>ProcessType</key>\n\t<string>Background</string>\n")
	b.WriteString("</dict>\n</plist>\n")
	return b.String()
}

func runLaunchctl(timeout time.Duration, args ...string) (bool, string) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "launchctl", args...)
	out, err := cmd.CombinedOutput()
	msg := strings.TrimSpace(string(out))
	if err != nil {
		if msg == "" {
			msg = err.Error()
		}
		return false, msg
	}
	return true, msg
}

// AutoPatchStatus checks whether the macOS LaunchAgent plist is installed.
func AutoPatchStatus() AutoPatchState {
	p := autoPatchPlistPath()
	if p != "" {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return AutoPatchState{Enabled: true, Backend: "launchd"}
		}
	}
	return AutoPatchState{Enabled: false, Backend: "off"}
}

// AutoPatchEnable installs and loads a macOS LaunchAgent watching target binaries.
func AutoPatchEnable(targets []Target) (bool, string) {
	seen := make(map[string]struct{}, len(targets))
	watchPaths := make([]string, 0, len(targets))
	for _, t := range targets {
		p := strings.TrimSpace(t.Resolved)
		if p == "" {
			p = strings.TrimSpace(t.Path)
		}
		if p == "" {
			continue
		}
		if _, ok := seen[p]; !ok {
			seen[p] = struct{}{}
			watchPaths = append(watchPaths, p)
		}
	}
	if len(watchPaths) == 0 {
		return false, "no targets found"
	}
	sort.Strings(watchPaths)

	plistPath := autoPatchPlistPath()
	if plistPath == "" {
		return false, "failed to resolve home directory"
	}
	if err := os.MkdirAll(filepath.Dir(plistPath), 0o755); err != nil {
		return false, err.Error()
	}

	selfCmd := SelfCommand()
	if len(selfCmd) == 0 {
		return false, "failed to resolve executable path"
	}
	cmd := append(append([]string{}, selfCmd...), "patch")
	content := buildAutoPatchPlist(autoPatchLaunchdLabel, cmd, watchPaths)
	if err := os.WriteFile(plistPath, []byte(content), 0o644); err != nil {
		return false, err.Error()
	}

	domain := fmt.Sprintf("gui/%d", os.Getuid())
	_, _ = runLaunchctl(10*time.Second, "bootout", domain+"/"+autoPatchLaunchdLabel)
	_, _ = runLaunchctl(10*time.Second, "unload", plistPath)

	ok, msg := runLaunchctl(10*time.Second, "bootstrap", domain, plistPath)
	if !ok {
		ok, msg = runLaunchctl(10*time.Second, "load", plistPath)
	}
	if ok {
		return true, fmt.Sprintf("launchd (%d target(s))", len(watchPaths))
	}
	if msg == "" {
		msg = "launchctl load failed"
	}
	return false, msg
}

// AutoPatchDisable unloads and removes the macOS LaunchAgent.
func AutoPatchDisable() (bool, string) {
	plistPath := autoPatchPlistPath()
	if plistPath == "" {
		return false, "failed to resolve home directory"
	}
	if _, err := os.Stat(plistPath); err == nil {
		domain := fmt.Sprintf("gui/%d", os.Getuid())
		_, _ = runLaunchctl(10*time.Second, "bootout", domain+"/"+autoPatchLaunchdLabel)
		_, _ = runLaunchctl(10*time.Second, "unload", plistPath)
		_ = os.Remove(plistPath)
		return true, "launchd"
	}
	return true, "already off"
}

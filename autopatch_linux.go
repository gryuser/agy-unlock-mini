//go:build !windows && !darwin

package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	autoPatchUnit    = "agy-unlock-autopatch"
	autoPatchCronTag = "# agy-unlock-autopatch"
)

// AutoPatchState describes whether scheduled/watcher auto-patching is enabled.
type AutoPatchState struct {
	Enabled bool   `json:"enabled"`
	Backend string `json:"backend"`
}

func systemdUserDir() string {
	xdg := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME"))
	if xdg != "" {
		return filepath.Join(xdg, "systemd", "user")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "systemd", "user")
}

func systemctlUserEnv() []string {
	env := os.Environ()
	hasRuntime := os.Getenv("XDG_RUNTIME_DIR") != ""
	hasBus := os.Getenv("DBUS_SESSION_BUS_ADDRESS") != ""
	runtimeDir := fmt.Sprintf("/run/user/%d", os.Getuid())
	if info, err := os.Stat(runtimeDir); err == nil && info.IsDir() {
		if !hasRuntime {
			env = append(env, "XDG_RUNTIME_DIR="+runtimeDir)
		}
		bus := filepath.Join(runtimeDir, "bus")
		if !hasBus {
			if _, err := os.Stat(bus); err == nil {
				env = append(env, "DBUS_SESSION_BUS_ADDRESS=unix:path="+bus)
			}
		}
	}
	return env
}

func runSystemctlUser(args ...string) (bool, string) {
	if _, err := exec.LookPath("systemctl"); err != nil {
		return false, "systemctl not found"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	fullArgs := append([]string{"--user"}, args...)
	cmd := exec.CommandContext(ctx, "systemctl", fullArgs...)
	cmd.Env = systemctlUserEnv()
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	out := strings.TrimSpace(stdout.String())
	if out == "" {
		out = strings.TrimSpace(stderr.String())
	}
	return err == nil, out
}

func crontabRead() (string, bool) {
	if _, err := exec.LookPath("crontab"); err != nil {
		return "", false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "crontab", "-l")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		return stdout.String(), true
	}
	if strings.Contains(strings.ToLower(stderr.String()), "no crontab") {
		return "", true
	}
	return "", false
}

func crontabWrite(content string) bool {
	if _, err := exec.LookPath("crontab"); err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "crontab", "-")
	cmd.Stdin = strings.NewReader(content)
	return cmd.Run() == nil
}

func filterCronLines(cron string) []string {
	var lines []string
	for _, ln := range strings.Split(cron, "\n") {
		ln = strings.TrimRight(ln, "\r")
		if ln == "" {
			continue
		}
		if strings.Contains(ln, autoPatchCronTag) {
			continue
		}
		lines = append(lines, ln)
	}
	return lines
}

// AutoPatchStatus checks systemd --user path unit first, then crontab fallback.
func AutoPatchStatus() AutoPatchState {
	unitDir := systemdUserDir()
	if unitDir != "" {
		pathUnit := filepath.Join(unitDir, autoPatchUnit+".path")
		if info, err := os.Stat(pathUnit); err == nil && !info.IsDir() {
			if ok, out := runSystemctlUser("is-enabled", autoPatchUnit+".path"); ok && strings.Contains(out, "enabled") {
				return AutoPatchState{Enabled: true, Backend: "systemd.path"}
			}
		}
	}
	if cron, ok := crontabRead(); ok && strings.Contains(cron, autoPatchCronTag) {
		return AutoPatchState{Enabled: true, Backend: "cron (10m)"}
	}
	return AutoPatchState{Enabled: false, Backend: "off"}
}

// AutoPatchEnable installs systemd --user .path+.service units, falling back to 10m cron.
func AutoPatchEnable(targets []Target) (bool, string) {
	selfCmd := SelfCommand()
	if len(selfCmd) == 0 {
		return false, "failed to resolve executable path"
	}
	cmd := append(append([]string{}, selfCmd...), "patch")
	execLine := shellJoin(cmd)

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
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		for _, binRoot := range remoteServerBinRoots(home) {
			if !isDir(binRoot) {
				continue
			}
			rp := resolvePath(binRoot)
			if _, ok := seen[rp]; !ok {
				seen[rp] = struct{}{}
				watchPaths = append(watchPaths, rp)
			}
		}
	}
	sort.Strings(watchPaths)

	unitDir := systemdUserDir()
	if len(watchPaths) > 0 && unitDir != "" {
		if err := os.MkdirAll(unitDir, 0o755); err == nil {
			pathUnit := filepath.Join(unitDir, autoPatchUnit+".path")
			svcUnit := filepath.Join(unitDir, autoPatchUnit+".service")

			var pathBuf strings.Builder
			pathBuf.WriteString("[Unit]\nDescription=Agy Unlock auto-patch watcher\n\n[Path]\n")
			for _, p := range watchPaths {
				pathBuf.WriteString("PathChanged=" + p + "\n")
			}
			pathBuf.WriteString("Unit=" + autoPatchUnit + ".service\n\n[Install]\nWantedBy=default.target\n")

			var svcBuf strings.Builder
			svcBuf.WriteString("[Unit]\nDescription=Agy Unlock auto-patch runner\n\n[Service]\nType=oneshot\n")
			svcBuf.WriteString("ExecStart=" + execLine + "\n")

			errP := os.WriteFile(pathUnit, []byte(pathBuf.String()), 0o644)
			errS := os.WriteFile(svcUnit, []byte(svcBuf.String()), 0o644)
			if errP == nil && errS == nil {
				okReload, _ := runSystemctlUser("daemon-reload")
				okEnable, _ := runSystemctlUser("enable", "--now", autoPatchUnit+".path")
				if okReload && okEnable {
					if cron, ok := crontabRead(); ok && strings.Contains(cron, autoPatchCronTag) {
						lines := filterCronLines(cron)
						if len(lines) > 0 {
							_ = crontabWrite(strings.Join(lines, "\n") + "\n")
						} else {
							_ = crontabWrite("")
						}
					}
					return true, fmt.Sprintf("systemd.path (%d target(s))", len(watchPaths))
				}
			}
			_ = os.Remove(pathUnit)
			_ = os.Remove(svcUnit)
		}
	}

	cron, ok := crontabRead()
	if !ok {
		return false, "Neither systemd --user nor crontab is available"
	}
	lines := filterCronLines(cron)
	lines = append(lines, fmt.Sprintf("*/10 * * * * %s >/dev/null 2>&1 %s", execLine, autoPatchCronTag))
	if crontabWrite(strings.Join(lines, "\n") + "\n") {
		return true, "cron (every 10 min)"
	}
	return false, "Failed to update crontab"
}

// AutoPatchDisable removes systemd --user units and any crontab entry.
func AutoPatchDisable() (bool, string) {
	var removed []string
	_, _ = runSystemctlUser("disable", "--now", autoPatchUnit+".path")
	if unitDir := systemdUserDir(); unitDir != "" {
		for _, name := range []string{autoPatchUnit + ".path", autoPatchUnit + ".service"} {
			p := filepath.Join(unitDir, name)
			if _, err := os.Stat(p); err == nil {
				_ = os.Remove(p)
				removed = append(removed, name)
			}
		}
		_, _ = runSystemctlUser("daemon-reload")
	}

	if cron, ok := crontabRead(); ok && strings.Contains(cron, autoPatchCronTag) {
		lines := filterCronLines(cron)
		content := ""
		if len(lines) > 0 {
			content = strings.Join(lines, "\n") + "\n"
		}
		if crontabWrite(content) {
			removed = append(removed, "cron")
		}
	}

	if len(removed) > 0 {
		return true, strings.Join(removed, ", ")
	}
	return true, "already off"
}

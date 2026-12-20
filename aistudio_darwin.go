//go:build darwin

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const aiStudioLaunchdLabel = "dev.agyunlock.aistudio"

func configureHiddenCmd(_ *exec.Cmd) {}

func configureDetachedCmd(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid: true,
	}
}

func terminateProcess(pid int) {
	if p, err := os.FindProcess(pid); err == nil {
		_ = p.Signal(syscall.SIGTERM)
	}
}

func macosAIStudioPlistPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "Library", "LaunchAgents", aiStudioLaunchdLabel+".plist")
}

func beforeMacOSUpdateSwap() {
	domain := fmt.Sprintf("gui/%d", os.Getuid())
	_, _ = runLaunchctl(10*time.Second, "bootout", domain+"/"+aiStudioLaunchdLabel)
	if plistPath := macosAIStudioPlistPath(); plistPath != "" {
		_, _ = runLaunchctl(10*time.Second, "unload", plistPath)
	}
}

func macosListNetworkServices() []string {
	if _, err := exec.LookPath("networksetup"); err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "networksetup", "-listallnetworkservices").Output()
	if err != nil {
		return nil
	}
	var services []string
	for idx, line := range strings.Split(string(out), "\n") {
		s := strings.TrimSpace(line)
		if s == "" || (idx == 0 && strings.HasPrefix(strings.ToLower(s), "an asterisk")) {
			continue
		}
		if strings.HasPrefix(s, "*") {
			continue
		}
		services = append(services, s)
	}
	return services
}

func macosGetAutoProxy(service string) (bool, string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "networksetup", "-getautoproxyurl", service).Output()
	if err != nil {
		return false, ""
	}
	var rawURL string
	enabled := false
	for _, line := range strings.Split(string(out), "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		kl := strings.ToLower(strings.TrimSpace(k))
		vs := strings.TrimSpace(v)
		switch kl {
		case "url":
			if vs != "(null)" && vs != "null" {
				rawURL = vs
			}
		case "enabled":
			enabled = strings.EqualFold(vs, "yes")
		}
	}
	return enabled, rawURL
}

func macosApplyAutoProxyBatch(cmds [][]string) (bool, string) {
	if len(cmds) == 0 {
		return true, ""
	}
	needAdmin := false
	lastErr := ""
	for _, c := range cmds {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		out, err := exec.CommandContext(ctx, c[0], c[1:]...).CombinedOutput()
		cancel()
		if err != nil {
			lastErr = strings.TrimSpace(string(out))
			if lastErr == "" {
				lastErr = err.Error()
			}
			needAdmin = true
			break
		}
	}
	if !needAdmin {
		return true, ""
	}
	joined := make([]string, 0, len(cmds))
	for _, c := range cmds {
		joined = append(joined, shellJoin(c))
	}
	ok, adminErr := MacOSRunAdmin(strings.Join(joined, "; "))
	if ok {
		return true, ""
	}
	if adminErr != "" {
		return false, adminErr
	}
	if lastErr != "" {
		return false, lastErr
	}
	return false, "networksetup failed"
}

func buildAIStudioPlist(label string, args []string) string {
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
	b.WriteString("\t<key>RunAtLoad</key>\n\t<true/>\n")
	b.WriteString("\t<key>KeepAlive</key>\n\t<true/>\n")
	b.WriteString("\t<key>ProcessType</key>\n\t<string>Background</string>\n")
	b.WriteString("</dict>\n</plist>\n")
	return b.String()
}

func aiStudioPlatformSystemActive() bool {
	for _, svc := range macosListNetworkServices() {
		en, rawURL := macosGetAutoProxy(svc)
		if en && strings.Contains(rawURL, PacPath) {
			return true
		}
	}
	return false
}

func aiStudioPlatformEnable(cfg *AIStudioConfig, pacURL string) (bool, string) {
	services := macosListNetworkServices()
	if len(services) == 0 {
		return false, "No active macOS network services found"
	}

	prevMap := make(map[string]MacServicePrev, len(cfg.PrevMacOSServices))
	for k, v := range cfg.PrevMacOSServices {
		prevMap[k] = v
	}
	upstreamURL := cfg.UpstreamPacURL
	for _, svc := range services {
		en, curURL := macosGetAutoProxy(svc)
		if !strings.Contains(curURL, PacPath) {
			prevMap[svc] = MacServicePrev{Enabled: en, URL: curURL}
			if en && curURL != "" && upstreamURL == "" {
				upstreamURL = curURL
			}
		}
	}
	cfg.PrevMacOSServices = prevMap
	cfg.UpstreamPacURL = upstreamURL
	if _, err := SaveAIStudioConfig(*cfg); err != nil {
		return false, err.Error()
	}

	selfCmd := SelfCommand()
	if len(selfCmd) == 0 {
		return false, "failed to resolve executable path"
	}
	cmd := append(append([]string{}, selfCmd...), "pac", "serve", "--pac-port", strconv.Itoa(cfg.PacPort))

	plistPath := macosAIStudioPlistPath()
	if plistPath == "" {
		return false, "failed to resolve home directory"
	}
	if err := os.MkdirAll(filepath.Dir(plistPath), 0o755); err != nil {
		return false, err.Error()
	}
	if err := os.WriteFile(plistPath, []byte(buildAIStudioPlist(aiStudioLaunchdLabel, cmd)), 0o644); err != nil {
		return false, err.Error()
	}

	domain := fmt.Sprintf("gui/%d", os.Getuid())
	_, _ = runLaunchctl(10*time.Second, "bootout", domain+"/"+aiStudioLaunchdLabel)
	_, _ = runLaunchctl(10*time.Second, "unload", plistPath)
	okLoad, errLoad := runLaunchctl(10*time.Second, "bootstrap", domain, plistPath)
	if !okLoad {
		okLoad, errLoad = runLaunchctl(10*time.Second, "load", plistPath)
	}
	if !okLoad {
		if errLoad == "" {
			errLoad = "launchctl load failed"
		}
		return false, errLoad
	}

	h := waitForPACHealth(cfg.PacPort, 3500*time.Millisecond)
	if h == nil {
		return false, fmt.Sprintf("PAC server did not respond on 127.0.0.1:%d", cfg.PacPort)
	}
	cfg.ServerPID = h.PID

	var cmds [][]string
	for _, svc := range services {
		cmds = append(cmds, []string{"networksetup", "-setautoproxyurl", svc, pacURL})
		cmds = append(cmds, []string{"networksetup", "-setautoproxystate", svc, "on"})
	}
	okNet, errNet := macosApplyAutoProxyBatch(cmds)
	if !okNet {
		_, _ = runLaunchctl(10*time.Second, "bootout", domain+"/"+aiStudioLaunchdLabel)
		_, _ = runLaunchctl(10*time.Second, "unload", plistPath)
		_ = os.Remove(plistPath)
		return false, errNet
	}

	cfg.Enabled = true
	if _, err := SaveAIStudioConfig(*cfg); err != nil {
		return false, err.Error()
	}
	return true, pacURL
}

func aiStudioPlatformDisable(cfg *AIStudioConfig) (bool, string) {
	var cmds [][]string
	handled := make(map[string]struct{}, len(cfg.PrevMacOSServices))
	for svc, state := range cfg.PrevMacOSServices {
		handled[svc] = struct{}{}
		prevURL := strings.TrimSpace(state.URL)
		if state.Enabled && prevURL != "" && !strings.Contains(prevURL, PacPath) {
			cmds = append(cmds, []string{"networksetup", "-setautoproxyurl", svc, prevURL})
			cmds = append(cmds, []string{"networksetup", "-setautoproxystate", svc, "on"})
		} else {
			cmds = append(cmds, []string{"networksetup", "-setautoproxystate", svc, "off"})
		}
	}
	for _, svc := range macosListNetworkServices() {
		if _, ok := handled[svc]; ok {
			continue
		}
		en, curURL := macosGetAutoProxy(svc)
		if en && strings.Contains(curURL, PacPath) {
			cmds = append(cmds, []string{"networksetup", "-setautoproxystate", svc, "off"})
		}
	}

	okNet, errNet := macosApplyAutoProxyBatch(cmds)
	plistPath := macosAIStudioPlistPath()
	if plistPath != "" {
		if _, err := os.Stat(plistPath); err == nil {
			domain := fmt.Sprintf("gui/%d", os.Getuid())
			_, _ = runLaunchctl(10*time.Second, "bootout", domain+"/"+aiStudioLaunchdLabel)
			_, _ = runLaunchctl(10*time.Second, "unload", plistPath)
			_ = os.Remove(plistPath)
		}
	}

	stopPACServer(cfg.PacPort, cfg.ShutdownToken, cfg.ServerPID)
	cfg.Enabled = false
	cfg.UpstreamPacURL = ""
	cfg.PrevMacOSServices = map[string]MacServicePrev{}
	cfg.ServerPID = 0
	_, _ = SaveAIStudioConfig(*cfg)

	if !okNet {
		return false, errNet
	}
	return true, "off"
}

//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows/registry"
)

const (
	winCreateNoWindow        = 0x08000000
	winDetachedProcess       = 0x00000008
	winCreateNewProcessGroup = 0x00000200

	winInternetSettingsPath = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`
	aiStudioWinTask         = "AgyUnlockAIStudioProxy"

	internetOptionSettingsChanged = 39
	internetOptionRefresh         = 37
)

var (
	wininetDLL          = syscall.NewLazyDLL("wininet.dll")
	procInternetSetOptW = wininetDLL.NewProc("InternetSetOptionW")
)

func configureHiddenCmd(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: winCreateNoWindow,
	}
}

func configureDetachedCmd(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: winCreateNoWindow | winDetachedProcess | winCreateNewProcessGroup,
	}
}

func terminateProcess(pid int) {
	if p, err := os.FindProcess(pid); err == nil {
		_ = p.Kill()
	}
}

func beforeMacOSUpdateSwap() {}

func winNotifyProxyChange() {
	_, _, _ = procInternetSetOptW.Call(0, internetOptionSettingsChanged, 0, 0)
	_, _, _ = procInternetSetOptW.Call(0, internetOptionRefresh, 0, 0)
}

func winGetAutoConfigURL() string {
	k, err := registry.OpenKey(registry.CURRENT_USER, winInternetSettingsPath, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()

	val, _, err := k.GetStringValue("AutoConfigURL")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(val)
}

func winSetAutoConfigURL(pacURL string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, winInternetSettingsPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()

	if pacURL != "" {
		if err := k.SetStringValue("AutoConfigURL", pacURL); err != nil {
			return err
		}
	} else {
		if err := k.DeleteValue("AutoConfigURL"); err != nil && err != registry.ErrNotExist {
			return err
		}
	}
	winNotifyProxyChange()
	return nil
}

func aiStudioPlatformSystemActive() bool {
	return strings.Contains(winGetAutoConfigURL(), PacPath)
}

func winStartPACDaemon(port int) (bool, int, string) {
	if h := aiStudioServerHealth(port, 800*time.Millisecond); h != nil {
		return true, h.PID, ""
	}
	selfCmd := SelfCommand()
	if len(selfCmd) == 0 {
		return false, 0, "failed to resolve executable path"
	}
	args := append(append([]string{}, selfCmd...), "pac", "serve", "--pac-port", strconv.Itoa(port))
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = cleanChildEnv()
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil
	configureDetachedCmd(cmd)

	if err := cmd.Start(); err != nil {
		return false, 0, err.Error()
	}
	pid := 0
	if cmd.Process != nil {
		pid = cmd.Process.Pid
		_ = cmd.Process.Release()
	}

	h := waitForPACHealth(port, 3500*time.Millisecond)
	if h == nil {
		return false, 0, fmt.Sprintf("PAC server did not respond on 127.0.0.1:%d", port)
	}
	if h.PID > 0 {
		pid = h.PID
	}

	// Best-effort ONLOGON persistence (non-fatal if restricted).
	trCmd := formatWinCmdLine(args)
	_, _, _ = runSchtasks(
		10*time.Second,
		"/Create", "/F",
		"/SC", "ONLOGON",
		"/TN", aiStudioWinTask,
		"/TR", trCmd,
	)
	return true, pid, ""
}

func aiStudioPlatformEnable(cfg *AIStudioConfig, pacURL string) (bool, string) {
	if cur := winGetAutoConfigURL(); cur != "" && !strings.Contains(cur, PacPath) {
		prev := cur
		cfg.PrevWinAutoConfigURL = &prev
		cfg.UpstreamPacURL = cur
	}
	if _, err := SaveAIStudioConfig(*cfg); err != nil {
		return false, err.Error()
	}

	okSrv, pid, errSrv := winStartPACDaemon(cfg.PacPort)
	if !okSrv {
		return false, errSrv
	}
	cfg.ServerPID = pid

	if err := winSetAutoConfigURL(pacURL); err != nil {
		stopPACServer(cfg.PacPort, cfg.ShutdownToken, pid)
		return false, err.Error()
	}

	cfg.Enabled = true
	if _, err := SaveAIStudioConfig(*cfg); err != nil {
		return false, err.Error()
	}
	return true, pacURL
}

func aiStudioPlatformDisable(cfg *AIStudioConfig) (bool, string) {
	restore := ""
	if cfg.PrevWinAutoConfigURL != nil {
		prev := strings.TrimSpace(*cfg.PrevWinAutoConfigURL)
		if prev != "" && !strings.Contains(prev, PacPath) {
			restore = prev
		}
	}
	regErr := winSetAutoConfigURL(restore)

	_, _, _ = runSchtasks(10*time.Second, "/Delete", "/F", "/TN", aiStudioWinTask)
	stopPACServer(cfg.PacPort, cfg.ShutdownToken, cfg.ServerPID)

	cfg.Enabled = false
	cfg.UpstreamPacURL = ""
	cfg.PrevWinAutoConfigURL = nil
	cfg.ServerPID = 0
	_, _ = SaveAIStudioConfig(*cfg)

	if regErr != nil {
		return false, regErr.Error()
	}
	return true, "off"
}

//go:build !windows && !darwin

package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"time"
)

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

func beforeMacOSUpdateSwap() {}

func aiStudioPlatformSystemActive() bool {
	cfg := LoadAIStudioConfig()
	port := cfg.PacPort
	if port <= 0 {
		port = DefaultPacPort
	}
	return cfg.Enabled && aiStudioServerHealth(port, 350*time.Millisecond) != nil
}

func aiStudioPlatformEnable(cfg *AIStudioConfig, pacURL string) (bool, string) {
	if _, err := SaveAIStudioConfig(*cfg); err != nil {
		return false, err.Error()
	}

	if h := aiStudioServerHealth(cfg.PacPort, 800*time.Millisecond); h == nil {
		selfCmd := SelfCommand()
		if len(selfCmd) == 0 {
			return false, "failed to resolve executable path"
		}
		args := append(append([]string{}, selfCmd...), "pac", "serve", "--pac-port", strconv.Itoa(cfg.PacPort))
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Env = cleanChildEnv()
		cmd.Stdin = nil
		cmd.Stdout = nil
		cmd.Stderr = nil
		configureDetachedCmd(cmd)

		if err := cmd.Start(); err != nil {
			return false, err.Error()
		}
		pid := 0
		if cmd.Process != nil {
			pid = cmd.Process.Pid
			_ = cmd.Process.Release()
		}
		h = waitForPACHealth(cfg.PacPort, 3*time.Second)
		if h == nil {
			return false, fmt.Sprintf("PAC server did not respond on 127.0.0.1:%d", cfg.PacPort)
		}
		if h.PID > 0 {
			cfg.ServerPID = h.PID
		} else {
			cfg.ServerPID = pid
		}
	} else if h.PID > 0 {
		cfg.ServerPID = h.PID
	}

	cfg.Enabled = true
	if _, err := SaveAIStudioConfig(*cfg); err != nil {
		return false, err.Error()
	}
	return true, pacURL
}

func aiStudioPlatformDisable(cfg *AIStudioConfig) (bool, string) {
	stopPACServer(cfg.PacPort, cfg.ShutdownToken, cfg.ServerPID)
	cfg.Enabled = false
	cfg.ServerPID = 0
	_, _ = SaveAIStudioConfig(*cfg)
	return true, "off"
}

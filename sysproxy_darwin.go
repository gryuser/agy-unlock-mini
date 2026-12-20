//go:build darwin

package main

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

func detectSystemProxyOS() string {
	scutil, err := exec.LookPath("scutil")
	if err != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, scutil, "--proxy").Output()
	if err != nil {
		return ""
	}
	data := make(map[string]string)
	for _, line := range strings.Split(string(out), "\n") {
		if idx := strings.IndexByte(line, ':'); idx >= 0 {
			k := strings.TrimSpace(line[:idx])
			v := strings.TrimSpace(line[idx+1:])
			data[k] = v
		}
	}
	specs := []struct {
		prefix string
		scheme string
	}{
		{"HTTPS", "http"},
		{"HTTP", "http"},
		{"SOCKS", "socks5"},
	}
	for _, spec := range specs {
		if data[spec.prefix+"Enable"] == "1" {
			host := data[spec.prefix+"Proxy"]
			port := data[spec.prefix+"Port"]
			if host != "" && isAllDigits(port) {
				return spec.scheme + "://" + host + ":" + port
			}
		}
	}
	return ""
}

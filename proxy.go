package main

import (
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

var proxyEnvKeys = []string{
	"HTTPS_PROXY", "https_proxy",
	"HTTP_PROXY", "http_proxy",
	"ALL_PROXY", "all_proxy",
	"AG_LS_PROXY",
}

// PingResult reports local proxy port reachability and 1-RTT Google TLS probe latency.
type PingResult struct {
	PortOpen   bool   `json:"portOpen"`
	LatencyMs  int    `json:"latencyMs"`
	HasLatency bool   `json:"hasLatency"`
	Error      string `json:"error"`
	URL        string `json:"url"`
}

func hostBase(host string) string {
	h := strings.TrimRight(strings.TrimSpace(host), "/")
	if !strings.Contains(h, "://") {
		h = "http://" + h
	}
	return h
}

func normalizeProxyURL(value string) string {
	v := strings.TrimSpace(value)
	if v == "" {
		return ""
	}
	if !strings.Contains(v, "://") {
		v = "http://" + v
	}
	return v
}

// BuildProxyURL constructs a proxy URL without duplicating the port when already present.
func BuildProxyURL(host string, port int) string {
	base := hostBase(host)
	parts := strings.SplitN(base, "://", 2)
	scheme, tail := parts[0], parts[1]
	hostPort := tail
	pathSuffix := ""
	if slash := strings.IndexByte(tail, '/'); slash >= 0 {
		hostPort = tail[:slash]
		pathSuffix = tail[slash:]
	}
	if strings.HasPrefix(hostPort, "[") {
		if end := strings.IndexByte(hostPort, ']'); end > 0 {
			rest := hostPort[end+1:]
			if strings.HasPrefix(rest, ":") && isAllDigits(rest[1:]) {
				return base
			}
			return fmt.Sprintf("%s://%s:%d%s", scheme, hostPort, port, pathSuffix)
		}
	}
	if ip := net.ParseIP(hostPort); ip != nil && ip.To4() == nil {
		return fmt.Sprintf("%s://[%s]:%d%s", scheme, hostPort, port, pathSuffix)
	}
	if idx := strings.LastIndexByte(hostPort, ':'); idx >= 0 && isAllDigits(hostPort[idx+1:]) {
		return base
	}
	return fmt.Sprintf("%s://%s:%d%s", scheme, hostPort, port, pathSuffix)
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// ProxyHostPort extracts host and port from a host or URL string (e.g. http://127.0.0.1:8000).
func ProxyHostPort(host string, port int) (string, int) {
	if port <= 0 {
		port = DefaultProxyPort
	}
	if strings.TrimSpace(host) == "" {
		host = DefaultProxyHost
	}
	base := hostBase(host)
	parts := strings.SplitN(base, "://", 2)
	tail := strings.SplitN(parts[1], "/", 2)[0]
	if strings.HasPrefix(tail, "[") {
		if end := strings.Index(tail, "]"); end > 0 {
			h := tail[1:end]
			if h == "" {
				h = DefaultProxyHost
			}
			rest := tail[end+1:]
			p := port
			if strings.HasPrefix(rest, ":") && isAllDigits(rest[1:]) {
				if parsed, err := strconv.Atoi(rest[1:]); err == nil && parsed > 0 {
					p = parsed
				}
			}
			return h, p
		}
	}
	if idx := strings.LastIndex(tail, ":"); idx >= 0 {
		h := tail[:idx]
		pStr := tail[idx+1:]
		if isAllDigits(pStr) {
			if parsed, err := strconv.Atoi(pStr); err == nil && parsed > 0 {
				if h == "" {
					h = DefaultProxyHost
				}
				return h, parsed
			}
		}
	}
	if tail == "" {
		tail = DefaultProxyHost
	}
	return tail, port
}

// IsPortOpen checks whether the target TCP host:port accepts connections within 350ms.
func IsPortOpen(host string, port int) bool {
	h, p := ProxyHostPort(host, port)
	if h == "" || p <= 0 || p > 65535 {
		return false
	}
	addr := net.JoinHostPort(h, strconv.Itoa(p))
	conn, err := net.DialTimeout("tcp", addr, 350*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

// DetectEnvProxy returns the first proxy URL configured in standard environment variables.
func DetectEnvProxy() string {
	for _, key := range proxyEnvKeys {
		if key == "AG_LS_PROXY" {
			continue
		}
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			return v
		}
	}
	return ""
}

// PickWindowsProxy parses Windows WinINET ProxyServer syntax: host:port or http=...;https=...;socks=...
func PickWindowsProxy(server string) string {
	s := strings.TrimSpace(server)
	if s == "" {
		return ""
	}
	entries := make(map[string]string)
	if strings.Contains(s, "=") {
		for _, part := range strings.Split(s, ";") {
			if !strings.Contains(part, "=") {
				continue
			}
			kv := strings.SplitN(part, "=", 2)
			k := strings.ToLower(strings.TrimSpace(kv[0]))
			v := strings.TrimSpace(kv[1])
			if k != "" && v != "" {
				entries[k] = v
			}
		}
	} else {
		entries["http"] = s
	}
	for _, scheme := range []string{"https", "http"} {
		if v := entries[scheme]; v != "" {
			if strings.Contains(v, "://") {
				return v
			}
			return "http://" + v
		}
	}
	if v := entries["socks"]; v != "" {
		if strings.Contains(v, "://") {
			return v
		}
		return "socks5://" + v
	}
	return ""
}

// DetectSystemProxy reads the OS system proxy configuration.
func DetectSystemProxy() string {
	return detectSystemProxyOS()
}

// ResolveProxySettings chooses the effective proxy URL and returns its reason code.
func ResolveProxySettings(host string, port int, mode string) (proxyURL string, reasonCode string) {
	url := BuildProxyURL(host, port)
	switch mode {
	case "off":
		return "", "proxy_why_off"
	case "on":
		if IsPortOpen(host, port) {
			return url, "proxy_why_on_open"
		}
		return url, "proxy_why_on_closed"
	default:
		if IsPortOpen(host, port) {
			return url, "proxy_why_auto_local"
		}
		if envProxy := DetectEnvProxy(); envProxy != "" {
			if normalized := normalizeProxyURL(envProxy); normalized != "" {
				return normalized, "proxy_why_auto_env"
			}
		}
		if sysProxy := DetectSystemProxy(); sysProxy != "" {
			return sysProxy, "proxy_why_auto_sys"
		}
		return "", "proxy_why_auto_direct"
	}
}

func socks5Connect(conn net.Conn, destHost string, destPort int) error {
	if _, err := conn.Write([]byte{0x05, 0x01, 0x00}); err != nil {
		return err
	}
	greeting := make([]byte, 2)
	if _, err := io.ReadFull(conn, greeting); err != nil {
		return err
	}
	if greeting[0] != 5 || greeting[1] != 0 {
		return errors.New("SOCKS5 handshake rejected")
	}
	if len(destHost) > 255 {
		return errors.New("destination host too long")
	}
	req := make([]byte, 0, 7+len(destHost))
	req = append(req, 0x05, 0x01, 0x00, 0x03, byte(len(destHost)))
	req = append(req, destHost...)
	portBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(portBytes, uint16(destPort))
	req = append(req, portBytes...)
	if _, err := conn.Write(req); err != nil {
		return err
	}
	head := make([]byte, 4)
	if _, err := io.ReadFull(conn, head); err != nil {
		return err
	}
	if head[1] != 0 {
		return fmt.Errorf("SOCKS5 connect failed (code %d)", head[1])
	}
	switch head[3] {
	case 1:
		_, err := io.ReadFull(conn, make([]byte, 6))
		return err
	case 3:
		ln := make([]byte, 1)
		if _, err := io.ReadFull(conn, ln); err != nil {
			return err
		}
		_, err := io.ReadFull(conn, make([]byte, int(ln[0])+2))
		return err
	case 4:
		_, err := io.ReadFull(conn, make([]byte, 18))
		return err
	default:
		return fmt.Errorf("SOCKS5 unknown atyp %d", head[3])
	}
}

func httpConnect(conn net.Conn, destHost string, destPort int) error {
	req := fmt.Sprintf("CONNECT %s:%d HTTP/1.1\r\nHost: %s:%d\r\n\r\n", destHost, destPort, destHost, destPort)
	if _, err := io.WriteString(conn, req); err != nil {
		return err
	}
	var buf []byte
	tmp := make([]byte, 1024)
	for !bytesContainsHeaderEnd(buf) {
		n, err := conn.Read(tmp)
		if n > 0 {
			buf = append(buf, tmp[:n]...)
			if len(buf) > 16384 {
				return errors.New("HTTP CONNECT header too large")
			}
		}
		if err != nil {
			return errors.New("HTTP CONNECT closed")
		}
	}
	statusLine := string(buf)
	if idx := strings.Index(statusLine, "\r\n"); idx >= 0 {
		statusLine = statusLine[:idx]
	}
	if !strings.Contains(statusLine, " 200 ") && !strings.HasSuffix(statusLine, " 200") {
		return errors.New(statusLine)
	}
	return nil
}

func bytesContainsHeaderEnd(b []byte) bool {
	return strings.Contains(string(b), "\r\n\r\n")
}

// MeasureProxyPing tests the proxy port and measures a real 1-RTT HTTPS probe to www.gstatic.com.
func MeasureProxyPing(proxyURL string) PingResult {
	const (
		probeHost = "www.gstatic.com"
		probePort = 443
		timeout   = 4 * time.Second
	)

	res := PingResult{URL: proxyURL}
	host, port := ProxyHostPort(proxyURL, DefaultProxyPort)
	if host == "" || port <= 0 || port > 65535 {
		return res
	}
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(port)), timeout)
	if err != nil {
		return res
	}
	res.PortOpen = true
	defer func() { _ = conn.Close() }()

	if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
		res.Error = err.Error()
		return res
	}

	isSocks := strings.HasPrefix(strings.ToLower(strings.TrimSpace(proxyURL)), "socks")
	if isSocks {
		err = socks5Connect(conn, probeHost, probePort)
	} else {
		err = httpConnect(conn, probeHost, probePort)
	}
	if err != nil {
		res.Error = err.Error()
		return res
	}

	tlsConn := tls.Client(conn, &tls.Config{ServerName: probeHost})
	defer func() { _ = tlsConn.Close() }()
	if err := tlsConn.Handshake(); err != nil {
		res.Error = err.Error()
		return res
	}

	t0 := time.Now()
	req := fmt.Sprintf("GET /generate_204 HTTP/1.1\r\nHost: %s\r\nConnection: close\r\n\r\n", probeHost)
	if _, err := io.WriteString(tlsConn, req); err != nil {
		res.Error = err.Error()
		return res
	}
	resp := make([]byte, 128)
	n, err := tlsConn.Read(resp)
	if n == 0 {
		if err != nil && err != io.EOF {
			res.Error = err.Error()
		} else {
			res.Error = "empty response"
		}
		return res
	}
	ms := int(time.Since(t0).Milliseconds())
	if ms < 1 {
		ms = 1
	}
	res.LatencyMs = ms
	res.HasLatency = true
	return res
}

func mergeNoProxy(old string) string {
	var parts []string
	seen := make(map[string]struct{})
	for _, p := range strings.Split(old, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			if _, ok := seen[p]; !ok {
				seen[p] = struct{}{}
				parts = append(parts, p)
			}
		}
	}
	for _, item := range strings.Split(NoProxyValue, ",") {
		if _, ok := seen[item]; !ok {
			seen[item] = struct{}{}
			parts = append(parts, item)
		}
	}
	return strings.Join(parts, ",")
}

func envKeyEqual(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// MakeProxyEnv builds the child process environment with or without proxy variables.
func MakeProxyEnv(proxyURL string) []string {
	var out []string
	existingNoProxy := ""

	shouldDrop := func(k string) bool {
		if strings.HasPrefix(k, "_MEI") || strings.HasPrefix(k, "_PYI") {
			return true
		}
		if k == "TCL_LIBRARY" || k == "TK_LIBRARY" {
			return true
		}
		if proxyURL == "" {
			for _, pk := range proxyEnvKeys {
				if envKeyEqual(k, pk) {
					return true
				}
			}
			return false
		}
		for _, pk := range []string{"AG_LS_PROXY", "HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "NO_PROXY", "no_proxy"} {
			if envKeyEqual(k, pk) {
				return true
			}
		}
		return false
	}

	for _, kv := range os.Environ() {
		idx := strings.IndexByte(kv, '=')
		if idx < 0 {
			continue
		}
		k, v := kv[:idx], kv[idx+1:]
		if (k == "NO_PROXY" || k == "no_proxy" || (runtime.GOOS == "windows" && strings.EqualFold(k, "NO_PROXY"))) && existingNoProxy == "" {
			existingNoProxy = v
		}
		if shouldDrop(k) {
			continue
		}
		out = append(out, kv)
	}

	if proxyURL != "" {
		noProxy := mergeNoProxy(existingNoProxy)
		if runtime.GOOS == "windows" {
			out = append(out,
				"AG_LS_PROXY="+proxyURL,
				"HTTPS_PROXY="+proxyURL,
				"HTTP_PROXY="+proxyURL,
				"NO_PROXY="+noProxy,
			)
		} else {
			out = append(out,
				"AG_LS_PROXY="+proxyURL,
				"HTTPS_PROXY="+proxyURL,
				"https_proxy="+proxyURL,
				"HTTP_PROXY="+proxyURL,
				"http_proxy="+proxyURL,
				"NO_PROXY="+noProxy,
				"no_proxy="+noProxy,
			)
		}
	}
	return out
}

// LaunchDesktop spawns the Antigravity desktop client with the configured proxy environment.
func LaunchDesktop(antigravityDir string, proxyURL string) (exePath string, err error) {
	exe := FindDesktopExe(antigravityDir)
	if exe == "" {
		return "", errors.New("Antigravity executable not found")
	}
	cmd := exec.Command(exe)
	cmd.Env = MakeProxyEnv(proxyURL)
	cmd.Dir = filepath.Dir(exe)
	if err := cmd.Start(); err != nil {
		return exe, err
	}
	return exe, nil
}

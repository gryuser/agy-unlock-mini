package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const maxUpdateAssetBytes = 256 << 20 // 256 MiB safety cap

// UpdateInfo describes the latest GitHub release comparison against AppVersion.
type UpdateInfo struct {
	Available      bool   `json:"available"`
	LatestTag      string `json:"latestTag"`
	CurrentVersion string `json:"currentVersion"`
	Error          string `json:"error"`
}

type githubReleaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

type githubReleasePayload struct {
	TagName string               `json:"tag_name"`
	Assets  []githubReleaseAsset `json:"assets"`
}

// ParseSemver extracts numeric version components, stripping leading "v"/"V" and prerelease tags.
func ParseSemver(v string) []int {
	cleaned := strings.TrimLeft(strings.TrimSpace(v), "vV")
	if idx := strings.IndexByte(cleaned, '-'); idx >= 0 {
		cleaned = cleaned[:idx]
	}
	if idx := strings.IndexByte(cleaned, '+'); idx >= 0 {
		cleaned = cleaned[:idx]
	}
	if cleaned == "" {
		return []int{0}
	}
	rawParts := strings.Split(cleaned, ".")
	parts := make([]int, 0, len(rawParts))
	for _, p := range rawParts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			parts = append(parts, 0)
			continue
		}
		parts = append(parts, n)
	}
	if len(parts) == 0 {
		return []int{0}
	}
	return parts
}

// CompareSemver compares two version strings, returning -1 if a<b, 0 if a==b, 1 if a>b.
func CompareSemver(a, b string) int {
	pa := ParseSemver(a)
	pb := ParseSemver(b)
	maxLen := len(pa)
	if len(pb) > maxLen {
		maxLen = len(pb)
	}
	for i := 0; i < maxLen; i++ {
		va, vb := 0, 0
		if i < len(pa) {
			va = pa[i]
		}
		if i < len(pb) {
			vb = pb[i]
		}
		if va < vb {
			return -1
		}
		if va > vb {
			return 1
		}
	}
	return 0
}

var allowedUpdateHosts = map[string]struct{}{
	"github.com":                          {},
	"api.github.com":                      {},
	"objects.githubusercontent.com":       {},
	"release-assets.githubusercontent.com": {},
}

func isAllowedUpdateURL(rawURL string) bool {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return false
	}
	if !strings.EqualFold(u.Scheme, "https") {
		return false
	}
	host := strings.ToLower(u.Hostname())
	_, ok := allowedUpdateHosts[host]
	return ok
}

func updaterHTTPClient(timeout time.Duration) (*http.Client, func()) {
	tr := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
	}
	s := LoadSettings()
	if proxyStr, _ := ResolveProxySettings(s.ProxyHost, s.ProxyPort, s.ProxyMode); proxyStr != "" {
		if u, err := url.Parse(proxyStr); err == nil {
			tr.Proxy = http.ProxyURL(u)
		}
	}
	client := &http.Client{
		Timeout:   timeout,
		Transport: tr,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("too many redirects")
			}
			if !isAllowedUpdateURL(req.URL.String()) {
				return fmt.Errorf("blocked redirect to disallowed update host: %s", req.URL.Host)
			}
			return nil
		},
	}
	return client, tr.CloseIdleConnections
}

func fetchLatestRelease(timeout time.Duration) (string, []githubReleaseAsset, error) {
	endpoint := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", GitHubRepo)
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return "", nil, err
	}
	req.Header.Set("User-Agent", "AgyUnlock/"+AppVersion)
	req.Header.Set("Accept", "application/vnd.github+json")

	client, closeIdle := updaterHTTPClient(timeout)
	defer closeIdle()
	resp, err := client.Do(req)
	if err != nil {
		return "", nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", nil, fmt.Errorf("GitHub API HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", nil, err
	}
	var payload githubReleasePayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return "", nil, err
	}
	tag := strings.TrimSpace(payload.TagName)
	if tag == "" {
		return "", nil, fmt.Errorf("empty tag_name")
	}
	return tag, payload.Assets, nil
}

// CheckLatestRelease queries GitHub Releases (respecting active proxy) and compares versions.
func CheckLatestRelease() UpdateInfo {
	tag, _, err := fetchLatestRelease(10 * time.Second)
	if err != nil {
		return UpdateInfo{
			Available:      false,
			CurrentVersion: AppVersion,
			Error:          err.Error(),
		}
	}
	return UpdateInfo{
		Available:      CompareSemver(tag, AppVersion) > 0,
		LatestTag:      tag,
		CurrentVersion: AppVersion,
	}
}

func downloadUpdateAsset(assetURL, destPath string, timeout time.Duration) error {
	if !isAllowedUpdateURL(assetURL) {
		return fmt.Errorf("disallowed update asset URL")
	}
	req, err := http.NewRequest(http.MethodGet, assetURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "AgyUnlock/"+AppVersion)

	client, closeIdle := updaterHTTPClient(timeout)
	defer closeIdle()
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download HTTP %d", resp.StatusCode)
	}
	f, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o700)
	if err != nil {
		return err
	}
	n, err := io.Copy(f, io.LimitReader(resp.Body, maxUpdateAssetBytes+1))
	if err != nil {
		_ = f.Close()
		_ = os.Remove(destPath)
		return err
	}
	if n > maxUpdateAssetBytes {
		_ = f.Close()
		_ = os.Remove(destPath)
		return fmt.Errorf("update asset exceeds maximum allowed size (%d bytes)", maxUpdateAssetBytes)
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(destPath)
		return err
	}
	return f.Close()
}

func validateUpdateMagic(path string, goos string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	head := make([]byte, 4)
	n, err := io.ReadFull(f, head)
	if err != nil && n < 2 {
		return fmt.Errorf("downloaded file too small (%d bytes)", n)
	}
	switch goos {
	case "windows":
		if n < 2 || head[0] != 'M' || head[1] != 'Z' {
			return fmt.Errorf("invalid Windows executable magic bytes")
		}
	case "darwin":
		if n < 4 || head[0] != 'P' || head[1] != 'K' {
			return fmt.Errorf("invalid macOS zip archive magic bytes")
		}
	default:
		if n < 4 || head[0] != 0x7f || head[1] != 'E' || head[2] != 'L' || head[3] != 'F' {
			return fmt.Errorf("invalid Linux ELF magic bytes")
		}
	}
	return nil
}

func runStagedSmokeTest(binPath string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binPath, "--smoke-test")
	cmd.Env = cleanChildEnv()
	cmd.Stdin = nil
	configureHiddenCmd(cmd)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg != "" {
			return fmt.Errorf("smoke test failed: %v (%s)", err, msg)
		}
		return fmt.Errorf("smoke test failed: %v", err)
	}
	return nil
}

func findReleaseAssetURL(assets []githubReleaseAsset, suffix string) string {
	for _, a := range assets {
		if strings.HasSuffix(a.Name, suffix) && isAllowedUpdateURL(a.BrowserDownloadURL) {
			return a.BrowserDownloadURL
		}
	}
	return ""
}

func currentExecutablePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		return resolved, nil
	}
	return exe, nil
}

func findAppBundle(curPath string) string {
	dir := filepath.Dir(curPath)
	for {
		if strings.EqualFold(filepath.Ext(dir), ".app") {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// CleanupOldBinary removes any leftover <executable>.old file created during a Windows self-update.
func CleanupOldBinary() {
	exe, err := currentExecutablePath()
	if err != nil {
		return
	}
	_ = os.Remove(exe + ".old")
}

// RunSelfUpdate downloads, verifies, swaps in the latest GitHub release asset, and launches it.
func RunSelfUpdate(onProgress func(string)) (updated bool, shouldExit bool, msg string) {
	notify := func(s string) {
		if onProgress != nil {
			onProgress(s)
		}
	}

	notify("checking")
	tag, assets, err := fetchLatestRelease(10 * time.Second)
	if err != nil {
		return false, false, fmt.Sprintf("update check failed: %v", err)
	}
	if CompareSemver(tag, AppVersion) <= 0 {
		return false, false, fmt.Sprintf("already up to date (%s)", AppVersion)
	}

	curExe, err := currentExecutablePath()
	if err != nil {
		return false, false, fmt.Sprintf("failed to resolve current binary: %v", err)
	}

	switch runtime.GOOS {
	case "windows":
		assetURL := findReleaseAssetURL(assets, "-win64.exe")
		if assetURL == "" {
			return false, false, fmt.Sprintf("no Windows asset found for %s", tag)
		}
		notify("downloading:" + tag)
		newExe := curExe + ".new"
		if err := downloadUpdateAsset(assetURL, newExe, 120*time.Second); err != nil {
			return false, false, fmt.Sprintf("download failed: %v", err)
		}
		if err := validateUpdateMagic(newExe, "windows"); err != nil {
			_ = os.Remove(newExe)
			return false, false, err.Error()
		}
		notify("verifying:" + tag)
		if err := runStagedSmokeTest(newExe); err != nil {
			_ = os.Remove(newExe)
			return false, false, err.Error()
		}
		oldExe := curExe + ".old"
		_ = os.Remove(oldExe)
		if err := os.Rename(curExe, oldExe); err != nil {
			_ = os.Remove(newExe)
			return false, false, fmt.Sprintf("failed to backup current binary: %v", err)
		}
		if err := os.Rename(newExe, curExe); err != nil {
			_ = os.Rename(oldExe, curExe)
			_ = os.Remove(newExe)
			return false, false, fmt.Sprintf("failed to replace binary: %v", err)
		}
		notify("restarting:" + tag)
		relaunch := exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", "Start-Sleep -Milliseconds 1200; Start-Process -FilePath $env:AGY_RELAUNCH_EXE")
		relaunch.Dir = filepath.Dir(curExe)
		relaunch.Env = append(cleanChildEnv(), "AGY_RELAUNCH_EXE="+curExe)
		relaunch.Stdin = nil
		relaunch.Stdout = nil
		relaunch.Stderr = nil
		configureDetachedCmd(relaunch)
		if err := relaunch.Start(); err != nil {
			return true, true, fmt.Sprintf("updated to %s (please relaunch manually: %v)", tag, err)
		}
		if relaunch.Process != nil {
			_ = relaunch.Process.Release()
		}
		return true, true, fmt.Sprintf("restarting to %s", tag)

	case "linux":
		assetURL := findReleaseAssetURL(assets, "-linux-x64")
		if assetURL == "" {
			return false, false, fmt.Sprintf("no Linux asset found for %s", tag)
		}
		notify("downloading:" + tag)
		tmpExe := curExe + ".update.tmp"
		if err := downloadUpdateAsset(assetURL, tmpExe, 120*time.Second); err != nil {
			return false, false, fmt.Sprintf("download failed: %v", err)
		}
		if err := validateUpdateMagic(tmpExe, "linux"); err != nil {
			_ = os.Remove(tmpExe)
			return false, false, err.Error()
		}
		if err := os.Chmod(tmpExe, 0o755); err != nil {
			_ = os.Remove(tmpExe)
			return false, false, err.Error()
		}
		notify("verifying:" + tag)
		if err := runStagedSmokeTest(tmpExe); err != nil {
			_ = os.Remove(tmpExe)
			return false, false, err.Error()
		}
		if err := os.Rename(tmpExe, curExe); err != nil {
			_ = os.Remove(tmpExe)
			return false, false, fmt.Sprintf("failed to replace binary: %v", err)
		}
		return true, true, fmt.Sprintf("updated to %s", tag)

	case "darwin":
		arch := "x64"
		if runtime.GOARCH == "arm64" {
			arch = "arm64"
		}
		assetURL := findReleaseAssetURL(assets, fmt.Sprintf("-macos-%s.zip", arch))
		if assetURL == "" {
			return false, false, fmt.Sprintf("no macOS (%s) asset found for %s", arch, tag)
		}
		notify("downloading:" + tag)
		zf, err := os.CreateTemp("", "AgyUnlock-*.zip")
		if err != nil {
			return false, false, fmt.Sprintf("failed to create temp file: %v", err)
		}
		zipTmp := zf.Name()
		_ = zf.Close()
		defer os.Remove(zipTmp)
		if err := downloadUpdateAsset(assetURL, zipTmp, 120*time.Second); err != nil {
			return false, false, fmt.Sprintf("download failed: %v", err)
		}
		if err := validateUpdateMagic(zipTmp, "darwin"); err != nil {
			return false, false, err.Error()
		}

		appBundle := findAppBundle(curExe)
		destDir := "/Applications"
		if appBundle != "" {
			destDir = filepath.Dir(appBundle)
		}
		beforeMacOSUpdateSwap()

		notify("installing:" + tag)
		ctxDitto, cancelDitto := context.WithTimeout(context.Background(), 60*time.Second)
		dittoOut, err := exec.CommandContext(ctxDitto, "ditto", "-xk", zipTmp, destDir).CombinedOutput()
		cancelDitto()
		if err != nil {
			msg := strings.TrimSpace(string(dittoOut))
			if msg != "" {
				return false, false, fmt.Sprintf("ditto failed: %v (%s)", err, msg)
			}
			return false, false, fmt.Sprintf("ditto failed: %v", err)
		}

		appPath := filepath.Join(destDir, "AgyUnlock.app")
		ctxXattr, cancelXattr := context.WithTimeout(context.Background(), 15*time.Second)
		_ = exec.CommandContext(ctxXattr, "xattr", "-dr", "com.apple.quarantine", appPath).Run()
		cancelXattr()

		notify("restarting:" + tag)
		relaunch := exec.Command("sh", "-c", `sleep 1.2 && open -n "$1"`, "_", appPath)
		configureDetachedCmd(relaunch)
		if err := relaunch.Start(); err == nil && relaunch.Process != nil {
			_ = relaunch.Process.Release()
		}
		return true, true, fmt.Sprintf("restarting to %s", tag)

	default:
		return false, false, fmt.Sprintf("self-update unsupported on %s", runtime.GOOS)
	}
}

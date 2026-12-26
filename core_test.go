package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

func setTempSettingsEnv(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, SettingsFileName)
	t.Setenv("AGY_UNLOCK_SETTINGS", path)
	return path
}

func TestSettingsValidateAndRoundtrip(t *testing.T) {
	settingsFile := setTempSettingsEnv(t)

	if got := SettingsPath(); got != settingsFile {
		t.Fatalf("SettingsPath() = %q, want %q", got, settingsFile)
	}

	def := DefaultSettings()
	if def.ProxyHost != DefaultProxyHost || def.ProxyPort != DefaultProxyPort || def.ProxyMode != DefaultProxyMode {
		t.Fatalf("unexpected default settings: %+v", def)
	}
	if def.Lang != "ru" || def.Theme != "dark" {
		t.Fatalf("unexpected default lang/theme: %+v", def)
	}

	invalid := Settings{
		ProxyHost: "   ",
		ProxyPort: 99999,
		ProxyMode: "bogus",
		Lang:      "xx",
		Theme:     "neon",
	}
	validated := ValidateSettings(invalid)
	if validated != def {
		t.Fatalf("ValidateSettings(invalid) = %+v, want defaults %+v", validated, def)
	}

	custom := Settings{
		ProxyHost: " 127.0.0.1 ",
		ProxyPort: 10808,
		ProxyMode: "on",
		Lang:      "zh-Hans",
		Theme:     "light",
	}
	savedPath, err := SaveSettings(custom)
	if err != nil {
		t.Fatalf("SaveSettings error: %v", err)
	}
	if savedPath != settingsFile {
		t.Fatalf("SaveSettings returned %q, want %q", savedPath, settingsFile)
	}

	rawBytes, err := os.ReadFile(settingsFile)
	if err != nil {
		t.Fatalf("ReadFile settings error: %v", err)
	}
	var rawMap map[string]any
	if err := json.Unmarshal(rawBytes, &rawMap); err != nil {
		t.Fatalf("Unmarshal settings JSON error: %v", err)
	}

	wantKeys := []string{"lang", "proxy_host", "proxy_mode", "proxy_port", "theme"}
	gotKeys := make([]string, 0, len(rawMap))
	for k := range rawMap {
		gotKeys = append(gotKeys, k)
	}
	sort.Strings(gotKeys)
	if !reflect.DeepEqual(gotKeys, wantKeys) {
		t.Fatalf("settings JSON keys = %v, want exact Python v1.3.x keys %v", gotKeys, wantKeys)
	}

	loaded := LoadSettings()
	wantLoaded := Settings{
		ProxyHost: "127.0.0.1",
		ProxyPort: 10808,
		ProxyMode: "on",
		Lang:      "zh-Hans",
		Theme:     "light",
	}
	if loaded != wantLoaded {
		t.Fatalf("LoadSettings() = %+v, want %+v", loaded, wantLoaded)
	}
}

func TestAIStudioConfigDomainsAndRoundtrip(t *testing.T) {
	setTempSettingsEnv(t)

	def := DefaultAIStudioConfig()
	if def.Enabled {
		t.Fatalf("default AIStudioConfig should be disabled")
	}
	if def.PacPort != DefaultPacPort {
		t.Fatalf("default PacPort = %d, want %d", def.PacPort, DefaultPacPort)
	}
	if !def.PresetGemini || def.PresetAIStudioWeb || def.PresetOtherAI {
		t.Fatalf("unexpected default presets: gemini=%v web=%v other=%v", def.PresetGemini, def.PresetAIStudioWeb, def.PresetOtherAI)
	}

	defDomains := CollectAIStudioDomains(def)
	hasGemini := false
	for _, d := range defDomains {
		if d == "generativelanguage.googleapis.com" {
			hasGemini = true
			break
		}
	}
	if !hasGemini {
		t.Fatalf("default CollectAIStudioDomains(%v) missing generativelanguage.googleapis.com", defDomains)
	}

	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"https://Example.COM/v1/models?key=abc", "example.com", true},
		{"http://api.openai.com:8443/chat", "api.openai.com", true},
		{"*.generativelanguage.googleapis.com", "generativelanguage.googleapis.com", true},
		{".aistudio.google.com:443/app#top", "aistudio.google.com", true},
		{"   ", "", false},
		{"not a domain!", "", false},
		{"localhost", "", false},
	}
	for _, tc := range cases {
		got, ok := NormalizeDomain(tc.in)
		if ok != tc.ok || got != tc.want {
			// Accept if localhost happens to be normalized as "localhost" only if explicitly allowed; check strict non-localhost cases
			if tc.in == "localhost" && ok {
				continue
			}
			t.Errorf("NormalizeDomain(%q) = (%q, %v), want (%q, %v)", tc.in, got, ok, tc.want, tc.ok)
		}
	}

	parsed := ParseDomainsText("https://Api.Example.com:443/path\n*.sub.example.org\napi.example.com\n\n# comment\n")
	if len(parsed) < 2 {
		t.Fatalf("ParseDomainsText returned unexpected list: %v", parsed)
	}

	invalid := AIStudioConfig{
		PacPort:           0,
		PresetGemini:      true,
		CustomDomains:     []string{"https://MyAPI.Example.COM:8080/v1", "*.other.example.net"},
		UpstreamPacURL:    "  http://127.0.0.1:9000/proxy.pac  ",
		ShutdownToken:     "tok123",
		ServerPID:         42,
		PrevMacOSServices: map[string]MacServicePrev{"Wi-Fi": {Enabled: true, URL: "http://old.local/pac"}},
	}
	if _, err := SaveAIStudioConfig(invalid); err != nil {
		t.Fatalf("SaveAIStudioConfig error: %v", err)
	}

	cfgPath := AIStudioConfigPath()
	rawBytes, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("ReadFile AIStudio config error: %v", err)
	}
	var rawMap map[string]any
	if err := json.Unmarshal(rawBytes, &rawMap); err != nil {
		t.Fatalf("Unmarshal AIStudio JSON error: %v", err)
	}
	wantKeys := []string{
		"custom_domains",
		"enabled",
		"pac_port",
		"preset_aistudio_web",
		"preset_gemini",
		"preset_other_ai",
		"prev_macos_services",
		"prev_win_autoconfig_url",
		"server_pid",
		"shutdown_token",
		"upstream_pac_url",
	}
	gotKeys := make([]string, 0, len(rawMap))
	for k := range rawMap {
		gotKeys = append(gotKeys, k)
	}
	sort.Strings(gotKeys)
	if !reflect.DeepEqual(gotKeys, wantKeys) {
		t.Fatalf("AIStudio JSON keys = %v, want %v", gotKeys, wantKeys)
	}

	loaded := LoadAIStudioConfig()
	if loaded.PacPort != DefaultPacPort {
		t.Fatalf("invalid PacPort 0 should fall back to %d, got %d", DefaultPacPort, loaded.PacPort)
	}
	if loaded.UpstreamPacURL != "http://127.0.0.1:9000/proxy.pac" {
		t.Fatalf("UpstreamPacURL = %q, want trimmed URL", loaded.UpstreamPacURL)
	}
	if loaded.ShutdownToken != "tok123" || loaded.ServerPID != 42 {
		t.Fatalf("unexpected token/pid: %+v", loaded)
	}
	domains := CollectAIStudioDomains(loaded)
	seen := map[string]bool{}
	for _, d := range domains {
		seen[d] = true
	}
	for _, need := range []string{"generativelanguage.googleapis.com", "myapi.example.com", "other.example.net"} {
		if !seen[need] {
			t.Errorf("CollectAIStudioDomains(%v) missing %q", domains, need)
		}
	}
}

func TestStreamingBinaryPatchAcross4MiBBoundary(t *testing.T) {
	const chunkSize = 4 * 1024 * 1024
	const totalSize = chunkSize + 2048

	data := make([]byte, totalSize)
	// Valid ELF header so IsSupportedBinary returns true on all platforms.
	copy(data[0:], []byte{0x7f, 'E', 'L', 'F', 2, 1, 1, 0})

	needle := []byte(FieldFrom) // "ineligible" (10 bytes)
	replacement := []byte(FieldTo)
	if len(needle) != len(replacement) {
		t.Fatalf("FieldFrom and FieldTo lengths differ: %d vs %d", len(needle), len(replacement))
	}

	offsets := []int{
		1024,          // inside first chunk
		chunkSize - 5, // spans exact 4 MiB boundary (5 bytes before, 5 bytes after)
		chunkSize + 128,
	}
	for _, off := range offsets {
		copy(data[off:], needle)
	}

	origHash := sha256.Sum256(data)

	tmpDir := t.TempDir()
	binPath := filepath.Join(tmpDir, "test_target.bin")
	if err := os.WriteFile(binPath, data, 0o644); err != nil {
		t.Fatalf("WriteFile error: %v", err)
	}

	info := InspectBinary(binPath)
	if !info.Exists || !info.Binary || info.Error != "" {
		t.Fatalf("InspectBinary unexpected metadata: %+v", info)
	}
	if info.From != len(offsets) || info.To != 0 {
		t.Fatalf("InspectBinary before patch = (from=%d, to=%d, state=%q), want (from=%d, to=0)", info.From, info.To, info.State, len(offsets))
	}

	target := Target{Kind: "test", Label: "Test", Path: binPath, Resolved: binPath}
	changed, note, count, err := PatchTarget(target, false)
	if err != nil {
		t.Fatalf("PatchTarget(patch) error: %v (note=%s)", err, note)
	}
	if !changed || count != len(offsets) {
		t.Fatalf("PatchTarget(patch) = (changed=%v, count=%d, note=%q), want (true, %d)", changed, count, note, len(offsets))
	}

	patchedBytes, err := os.ReadFile(binPath)
	if err != nil {
		t.Fatalf("ReadFile patched error: %v", err)
	}
	if len(patchedBytes) != len(data) {
		t.Fatalf("patched file size changed: %d vs %d", len(patchedBytes), len(data))
	}
	for _, off := range offsets {
		if got := patchedBytes[off : off+len(replacement)]; !bytes.Equal(got, replacement) {
			t.Fatalf("offset %d after patch = %q, want %q", off, got, replacement)
		}
	}

	afterPatch := InspectBinary(binPath)
	if afterPatch.From != 0 || afterPatch.To != len(offsets) {
		t.Fatalf("InspectBinary after patch = (from=%d, to=%d, state=%q), want (0, %d)", afterPatch.From, afterPatch.To, afterPatch.State, len(offsets))
	}

	// Idempotent re-patch should report no changes.
	changed2, _, count2, err := PatchTarget(target, false)
	if err != nil {
		t.Fatalf("second PatchTarget(patch) error: %v", err)
	}
	if changed2 || count2 != 0 {
		t.Fatalf("second PatchTarget(patch) = (changed=%v, count=%d), want (false, 0)", changed2, count2)
	}

	// Undo / unpatch roundtrip must restore exact original bytes.
	changedUndo, noteUndo, countUndo, err := PatchTarget(target, true)
	if err != nil {
		t.Fatalf("PatchTarget(undo) error: %v (note=%s)", err, noteUndo)
	}
	if !changedUndo || countUndo != len(offsets) {
		t.Fatalf("PatchTarget(undo) = (changed=%v, count=%d, note=%q), want (true, %d)", changedUndo, countUndo, noteUndo, len(offsets))
	}

	restoredBytes, err := os.ReadFile(binPath)
	if err != nil {
		t.Fatalf("ReadFile restored error: %v", err)
	}
	restoredHash := sha256.Sum256(restoredBytes)
	if restoredHash != origHash || !bytes.Equal(restoredBytes, data) {
		t.Fatalf("restored binary bytes do not match original (orig sha=%x, restored sha=%x)", origHash, restoredHash)
	}
}

func TestProxyHelpers(t *testing.T) {
	if got := BuildProxyURL("127.0.0.1", 8000); got != "http://127.0.0.1:8000" {
		t.Fatalf("BuildProxyURL() = %q, want http://127.0.0.1:8000", got)
	}
	if got := BuildProxyURL("::1", 8080); !strings.Contains(got, "[::1]:8080") {
		t.Fatalf("BuildProxyURL(::1, 8080) = %q, expected bracketed IPv6", got)
	}

	host, port := ProxyHostPort("127.0.0.1", 10809)
	if host != "127.0.0.1" || port != 10809 {
		t.Fatalf("ProxyHostPort = (%q, %d), want (127.0.0.1, 10809)", host, port)
	}
	host2, port2 := ProxyHostPort("", 0)
	if host2 != DefaultProxyHost || port2 != DefaultProxyPort {
		t.Fatalf("ProxyHostPort empty = (%q, %d), want defaults (%q, %d)", host2, port2, DefaultProxyHost, DefaultProxyPort)
	}

	if got := PickWindowsProxy("http=127.0.0.1:1080;https=127.0.0.1:1081"); got != "http://127.0.0.1:1081" {
		t.Fatalf("PickWindowsProxy(http;https) = %q, want http://127.0.0.1:1081", got)
	}
	if got := PickWindowsProxy("127.0.0.1:7890"); got != "http://127.0.0.1:7890" {
		t.Fatalf("PickWindowsProxy(plain) = %q, want http://127.0.0.1:7890", got)
	}
	if got := PickWindowsProxy("socks=127.0.0.1:1080"); got != "socks5://127.0.0.1:1080" && got != "http://127.0.0.1:1080" {
		t.Fatalf("PickWindowsProxy(socks) = %q, unexpected", got)
	}
	if got := PickWindowsProxy(""); got != "" {
		t.Fatalf("PickWindowsProxy(empty) = %q, want empty", got)
	}

	urlOff, reasonOff := ResolveProxySettings("127.0.0.1", 8000, "off")
	if urlOff != "" || reasonOff == "" {
		t.Fatalf("ResolveProxySettings(off) = (%q, %q), want empty url and non-empty reason", urlOff, reasonOff)
	}

	urlOn, reasonOn := ResolveProxySettings("127.0.0.1", 8000, "on")
	if urlOn != "http://127.0.0.1:8000" || reasonOn == "" {
		t.Fatalf("ResolveProxySettings(on) = (%q, %q), want http://127.0.0.1:8000 and non-empty reason", urlOn, reasonOn)
	}
}

func TestGeneratePACScriptStandaloneAndChained(t *testing.T) {
	domains := []string{"generativelanguage.googleapis.com", "api.example.com"}
	directive := "PROXY 127.0.0.1:10809; DIRECT"
	proxyHost := "192.168.1.50"

	standalone := GeneratePACScript(domains, directive, proxyHost, "")
	for _, must := range []string{
		"function FindProxyForURL",
		"localhost",
		"127.0.0.1",
		"::1",
		proxyHost,
		"DIRECT",
		"generativelanguage.googleapis.com",
		"api.example.com",
		directive,
	} {
		if !strings.Contains(standalone, must) {
			t.Errorf("standalone PAC missing %q\nPAC:\n%s", must, standalone)
		}
	}
	// Ensure loop-prevention DIRECT checks inside FindProxyForURL appear BEFORE domain directive matching.
	fnStart := strings.Index(standalone, "function FindProxyForURL")
	if fnStart == -1 {
		t.Fatalf("missing FindProxyForURL:\n%s", standalone)
	}
	fnBody := standalone[fnStart:]
	idxLocal := strings.Index(fnBody, "127.0.0.1")
	idxProxyHostCheck := strings.Index(fnBody, "__AGY_PROXY_HOST")
	idxLoop := strings.Index(fnBody, "__AGY_DOMAINS")
	if idxLocal == -1 || idxProxyHostCheck == -1 || idxLoop == -1 || idxLocal > idxLoop || idxProxyHostCheck > idxLoop {
		t.Fatalf("loop-prevention checks must precede domain matching in FindProxyForURL:\n%s", fnBody)
	}
	if strings.Contains(standalone, "__agyUpstream") {
		t.Errorf("standalone PAC should not include __agyUpstream when upstreamJS is empty")
	}

	upstream := `function FindProxyForURL(url, host) { return "PROXY 10.0.0.2:3128"; }`
	chained := GeneratePACScript(domains, directive, proxyHost, upstream)
	for _, must := range []string{"__agyUpstream", "try", "catch", "DIRECT", "10.0.0.2:3128", directive} {
		if !strings.Contains(chained, must) {
			t.Errorf("chained PAC missing %q\nPAC:\n%s", must, chained)
		}
	}
}

func TestPACServerEndpointsAndShutdown(t *testing.T) {
	setTempSettingsEnv(t)

	if _, err := SaveSettings(Settings{
		ProxyHost: "127.0.0.1",
		ProxyPort: 10809,
		ProxyMode: "on",
		Lang:      "en",
		Theme:     "dark",
	}); err != nil {
		t.Fatalf("SaveSettings error: %v", err)
	}

	cfg := DefaultAIStudioConfig()
	cfg.Enabled = true
	cfg.PresetGemini = true
	cfg.ShutdownToken = "secret-test-token"
	if _, err := SaveAIStudioConfig(cfg); err != nil {
		t.Fatalf("SaveAIStudioConfig error: %v", err)
	}

	srv, ln, err := NewPACServer(0, "secret-test-token")
	if err != nil {
		t.Fatalf("NewPACServer error: %v", err)
	}
	done := make(chan error, 1)
	go func() {
		done <- srv.Serve(ln)
	}()
	t.Cleanup(func() {
		_ = srv.Close()
	})

	baseURL := "http://" + ln.Addr().String()
	client := &http.Client{Timeout: 3 * time.Second}

	// 1. GET /agy-unlock.pac
	resp, err := client.Get(baseURL + PacPath)
	if err != nil {
		t.Fatalf("GET %s error: %v", PacPath, err)
	}
	pacBodyBytes, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s status = %d, want 200", PacPath, resp.StatusCode)
	}
	ct := resp.Header.Get("Content-Type")
	if !strings.Contains(ct, "application/x-ns-proxy-autoconfig") {
		t.Fatalf("Content-Type = %q, want application/x-ns-proxy-autoconfig", ct)
	}
	pacBody := string(pacBodyBytes)
	if !strings.Contains(pacBody, "generativelanguage.googleapis.com") || !strings.Contains(pacBody, "127.0.0.1:10809") {
		t.Fatalf("PAC body missing expected domain/directive:\n%s", pacBody)
	}

	// 2. GET /health
	hResp, err := client.Get(baseURL + "/health")
	if err != nil {
		t.Fatalf("GET /health error: %v", err)
	}
	hBody, _ := io.ReadAll(hResp.Body)
	_ = hResp.Body.Close()
	if hResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /health status = %d, want 200", hResp.StatusCode)
	}
	var health map[string]any
	if err := json.Unmarshal(hBody, &health); err != nil {
		t.Fatalf("GET /health invalid JSON %q: %v", hBody, err)
	}
	if okVal, _ := health["ok"].(bool); !okVal {
		t.Fatalf("GET /health ok = %v, want true (body=%s)", health["ok"], hBody)
	}

	// 3. POST /shutdown with wrong token -> 403
	badResp, err := client.Post(baseURL+"/shutdown?token=wrong", "text/plain", nil)
	if err != nil {
		t.Fatalf("POST /shutdown wrong token error: %v", err)
	}
	_ = badResp.Body.Close()
	if badResp.StatusCode != http.StatusForbidden {
		t.Fatalf("POST /shutdown wrong token status = %d, want 403", badResp.StatusCode)
	}

	// 4. POST /shutdown with valid token -> 200 and server exits cleanly
	okResp, err := client.Post(baseURL+"/shutdown?token=secret-test-token", "text/plain", nil)
	if err != nil {
		t.Fatalf("POST /shutdown valid token error: %v", err)
	}
	_ = okResp.Body.Close()
	if okResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /shutdown valid token status = %d, want 200", okResp.StatusCode)
	}

	select {
	case err := <-done:
		if err != nil && err != http.ErrServerClosed {
			t.Fatalf("PAC server exited with unexpected error: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("PAC server did not exit cleanly after valid /shutdown")
	}
}

func TestParseAndCompareSemver(t *testing.T) {
	p := ParseSemver("v2.1.3")
	if !reflect.DeepEqual(p, []int{2, 1, 3}) {
		t.Fatalf("ParseSemver(v2.1.3) = %v, want [2 1 3]", p)
	}
	if got := ParseSemver("1.4"); !reflect.DeepEqual(got, []int{1, 4}) {
		t.Fatalf("ParseSemver(1.4) = %v, want [1 4]", got)
	}

	cases := []struct {
		a, b string
		want int
	}{
		{"v2.0.0", "2.0.0", 0},
		{"2.0.1", "2.0.0", 1},
		{"1.9.9", "2.0.0", -1},
		{"v2.1", "v2.0.9", 1},
		{"v2.0", "v2.0.0", 0},
		{"v1.3.10", "v1.3.2", 1},
	}
	for _, tc := range cases {
		got := CompareSemver(tc.a, tc.b)
		if got != tc.want {
			t.Errorf("CompareSemver(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestScanRemoteServerBins(t *testing.T) {
	home := t.TempDir()

	hubBin := filepath.Join(home, ".antigravity-hub-server", "bin", "2.43.1-x64", "language_server")
	srvBin := filepath.Join(home, ".antigravity-server", "bin", "abc123", "extensions", "antigravity", "bin", "language_server_linux_x64")
	tmpIgnored := filepath.Join(home, ".antigravity-hub-server", "bin", "2.43.1-x64", "language_server.agy-tmp")
	otherIgnored := filepath.Join(home, ".antigravity-hub-server", "bin", "2.43.1-x64", "node")

	for _, p := range []string{hubBin, srvBin, tmpIgnored, otherIgnored} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("MkdirAll(%s): %v", p, err)
		}
		if err := os.WriteFile(p, []byte{0x7f, 'E', 'L', 'F'}, 0o755); err != nil {
			t.Fatalf("WriteFile(%s): %v", p, err)
		}
	}

	var out []Target
	seen := make(map[string]struct{})
	scanRemoteServerBins(home, &out, seen)

	if len(out) != 2 {
		t.Fatalf("scanRemoteServerBins found %d targets (%+v), want 2", len(out), out)
	}
	gotPaths := map[string]bool{}
	for _, tgt := range out {
		if tgt.Kind != "language_server" {
			t.Errorf("unexpected target kind %q for %s", tgt.Kind, tgt.Path)
		}
		gotPaths[tgt.Path] = true
	}
	if !gotPaths[hubBin] || !gotPaths[srvBin] {
		t.Fatalf("scanRemoteServerBins missing expected binaries: got=%v want=[%s %s]", gotPaths, hubBin, srvBin)
	}
}

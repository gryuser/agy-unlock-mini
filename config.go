package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

const (
	AppName            = "Antigravity Unlocker App"
	AppVersion         = "2.0.2"
	GitHubRepo         = "gryuser/antigravity-unlock-app"
	FieldFrom          = "ineligible"
	FieldTo            = "inexigible"
	DefaultProxyHost   = "127.0.0.1"
	DefaultProxyPort   = 8000
	DefaultProxyMode   = "auto"
	DefaultPacPort     = 20899
	PacPath            = "/agy-unlock.pac"
	SettingsFileName   = "agy_unlock_settings.json"
	AIStudioConfigFile = "agy_unlock_aistudio.json"
	NoProxyValue       = "localhost,127.0.0.1,::1"
)

var (
	SupportedLangs  = []string{"ru", "en", "fa", "zh-Hans", "zh-Hant"}
	SupportedThemes = []string{"dark", "light"}

	AIStudioPresets = map[string][]string{
		"gemini":       {"generativelanguage.googleapis.com"},
		"aistudio_web": {"aistudio.google.com", "alkalimakersuite-pa.clients6.google.com"},
		"other_ai":     {"openrouter.ai", "api.groq.com", "ollama.com"},
	}

	domainRegexp    = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]*[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]*[a-z0-9])?)+$`)
	domainSplitRe   = regexp.MustCompile(`[\s,;]+`)
	settingsMutex   sync.Mutex
	aiStudioMutex   sync.Mutex
)

// Settings mirrors agy_unlock_settings.json from agy_unlock.py.
type Settings struct {
	ProxyHost string `json:"proxy_host"`
	ProxyPort int    `json:"proxy_port"`
	ProxyMode string `json:"proxy_mode"`
	Lang      string `json:"lang"`
	Theme     string `json:"theme"`
}

// MacServicePrev stores the prior PAC configuration of a macOS network service.
type MacServicePrev struct {
	Enabled bool   `json:"enabled"`
	URL     string `json:"url"`
}

// AIStudioConfig mirrors agy_unlock_aistudio.json from agy_unlock.py.
type AIStudioConfig struct {
	Enabled              bool                      `json:"enabled"`
	PacPort              int                       `json:"pac_port"`
	PresetGemini         bool                      `json:"preset_gemini"`
	PresetAIStudioWeb    bool                      `json:"preset_aistudio_web"`
	PresetOtherAI        bool                      `json:"preset_other_ai"`
	CustomDomains        []string                  `json:"custom_domains"`
	UpstreamPacURL       string                    `json:"upstream_pac_url"`
	PrevWinAutoConfigURL *string                   `json:"prev_win_autoconfig_url"`
	PrevMacOSServices    map[string]MacServicePrev `json:"prev_macos_services"`
	ShutdownToken        string                    `json:"shutdown_token"`
	ServerPID            int                       `json:"server_pid"`
}

func expandUserPath(p string) string {
	if p == "" {
		return p
	}
	if p == "~" {
		if home, err := os.UserHomeDir(); err == nil {
			return home
		}
		return p
	}
	if strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

func containsString(list []string, target string) bool {
	for _, s := range list {
		if s == target {
			return true
		}
	}
	return false
}

func legacyLocalSettingsPath() string {
	exe, err := os.Executable()
	if err != nil {
		return SettingsFileName
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return filepath.Join(filepath.Dir(exe), SettingsFileName)
}

// SettingsPath resolves the canonical settings file path, honoring AGY_UNLOCK_SETTINGS.
func SettingsPath() string {
	if env := strings.TrimSpace(os.Getenv("AGY_UNLOCK_SETTINGS")); env != "" {
		return expandUserPath(env)
	}
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "AgyUnlock", SettingsFileName)
	case "windows":
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			base = filepath.Join(home, "AppData", "Local")
		}
		return filepath.Join(base, "AgyUnlock", SettingsFileName)
	default:
		base := os.Getenv("XDG_CONFIG_HOME")
		if base == "" {
			base = filepath.Join(home, ".config")
		}
		return filepath.Join(base, "agy-unlock", SettingsFileName)
	}
}

// DefaultSettings returns default user settings.
func DefaultSettings() Settings {
	return Settings{
		ProxyHost: DefaultProxyHost,
		ProxyPort: DefaultProxyPort,
		ProxyMode: DefaultProxyMode,
		Lang:      "ru",
		Theme:     "dark",
	}
}

// ValidateSettings sanitizes settings values, replacing invalid fields with defaults.
func ValidateSettings(s Settings) Settings {
	out := DefaultSettings()
	if h := strings.TrimSpace(s.ProxyHost); h != "" {
		out.ProxyHost = h
	}
	if s.ProxyPort >= 1 && s.ProxyPort <= 65535 {
		out.ProxyPort = s.ProxyPort
	}
	switch s.ProxyMode {
	case "auto", "on", "off":
		out.ProxyMode = s.ProxyMode
	}
	if containsString(SupportedLangs, s.Lang) {
		out.Lang = s.Lang
	}
	if containsString(SupportedThemes, s.Theme) {
		out.Theme = s.Theme
	}
	return out
}

// LoadSettings reads settings from disk in a thread-safe manner.
func LoadSettings() Settings {
	settingsMutex.Lock()
	defer settingsMutex.Unlock()

	candidates := []string{SettingsPath()}
	if strings.TrimSpace(os.Getenv("AGY_UNLOCK_SETTINGS")) == "" {
		candidates = append(candidates, legacyLocalSettingsPath())
	}
	for _, path := range candidates {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		// Overlay onto defaults so omitted keys retain default values rather than zero values.
		merged := DefaultSettings()
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(data, &fields); err != nil {
			continue
		}
		if v, ok := fields["proxy_host"]; ok {
			var host string
			if json.Unmarshal(v, &host) == nil {
				merged.ProxyHost = host
			}
		}
		if v, ok := fields["proxy_port"]; ok {
			merged.ProxyPort = parseJSONInt(v, merged.ProxyPort)
		}
		if v, ok := fields["proxy_mode"]; ok {
			var mode string
			if json.Unmarshal(v, &mode) == nil {
				merged.ProxyMode = mode
			}
		}
		if v, ok := fields["lang"]; ok {
			var lang string
			if json.Unmarshal(v, &lang) == nil {
				merged.Lang = lang
			}
		}
		if v, ok := fields["theme"]; ok {
			var theme string
			if json.Unmarshal(v, &theme) == nil {
				merged.Theme = theme
			}
		}
		return ValidateSettings(merged)
	}
	return DefaultSettings()
}

func parseJSONInt(raw json.RawMessage, fallback int) int {
	var i int
	if err := json.Unmarshal(raw, &i); err == nil {
		return i
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		if n, err := strconv.Atoi(strings.TrimSpace(s)); err == nil {
			return n
		}
	}
	return fallback
}

func atomicWriteFile(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		// Best-effort on filesystems that don't support chmod.
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// SaveSettings atomically persists validated settings to disk.
func SaveSettings(s Settings) (string, error) {
	settingsMutex.Lock()
	defer settingsMutex.Unlock()

	data := ValidateSettings(s)
	path := SettingsPath()
	encoded, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return path, err
	}
	encoded = append(encoded, '\n')
	if err := atomicWriteFile(path, encoded, 0o600); err != nil {
		return path, err
	}
	return path, nil
}

// AIStudioConfigPath returns the path to agy_unlock_aistudio.json next to settings.
func AIStudioConfigPath() string {
	return filepath.Join(filepath.Dir(SettingsPath()), AIStudioConfigFile)
}

// DefaultAIStudioConfig returns default AI Studio PAC settings.
func DefaultAIStudioConfig() AIStudioConfig {
	return AIStudioConfig{
		Enabled:              false,
		PacPort:              DefaultPacPort,
		PresetGemini:         true,
		PresetAIStudioWeb:    false,
		PresetOtherAI:        false,
		CustomDomains:        []string{},
		UpstreamPacURL:       "",
		PrevWinAutoConfigURL: nil,
		PrevMacOSServices:    map[string]MacServicePrev{},
		ShutdownToken:        "",
		ServerPID:            0,
	}
}

// ValidateAIStudioConfig sanitizes an AIStudioConfig instance.
func ValidateAIStudioConfig(c AIStudioConfig) AIStudioConfig {
	out := DefaultAIStudioConfig()
	out.Enabled = c.Enabled
	if c.PacPort >= 1024 && c.PacPort <= 65535 {
		out.PacPort = c.PacPort
	}
	out.PresetGemini = c.PresetGemini
	out.PresetAIStudioWeb = c.PresetAIStudioWeb
	out.PresetOtherAI = c.PresetOtherAI
	if len(c.CustomDomains) > 0 {
		out.CustomDomains = ParseDomainsText(strings.Join(c.CustomDomains, "\n"))
	} else {
		out.CustomDomains = []string{}
	}
	out.UpstreamPacURL = strings.TrimSpace(c.UpstreamPacURL)
	if c.PrevWinAutoConfigURL != nil {
		v := *c.PrevWinAutoConfigURL
		out.PrevWinAutoConfigURL = &v
	}
	if len(c.PrevMacOSServices) > 0 {
		clean := make(map[string]MacServicePrev, len(c.PrevMacOSServices))
		for k, v := range c.PrevMacOSServices {
			if k != "" {
				clean[k] = MacServicePrev{Enabled: v.Enabled, URL: v.URL}
			}
		}
		out.PrevMacOSServices = clean
	} else {
		out.PrevMacOSServices = map[string]MacServicePrev{}
	}
	out.ShutdownToken = c.ShutdownToken
	out.ServerPID = c.ServerPID
	return out
}

// LoadAIStudioConfig reads AI Studio config from disk in a thread-safe manner.
func LoadAIStudioConfig() AIStudioConfig {
	aiStudioMutex.Lock()
	defer aiStudioMutex.Unlock()

	path := AIStudioConfigPath()
	data, err := os.ReadFile(path)
	if err != nil {
		return DefaultAIStudioConfig()
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return DefaultAIStudioConfig()
	}
	cfg := DefaultAIStudioConfig()
	if v, ok := fields["enabled"]; ok {
		_ = json.Unmarshal(v, &cfg.Enabled)
	}
	if v, ok := fields["pac_port"]; ok {
		cfg.PacPort = parseJSONInt(v, cfg.PacPort)
	}
	if v, ok := fields["preset_gemini"]; ok {
		_ = json.Unmarshal(v, &cfg.PresetGemini)
	}
	if v, ok := fields["preset_aistudio_web"]; ok {
		_ = json.Unmarshal(v, &cfg.PresetAIStudioWeb)
	}
	if v, ok := fields["preset_other_ai"]; ok {
		_ = json.Unmarshal(v, &cfg.PresetOtherAI)
	}
	if v, ok := fields["custom_domains"]; ok {
		var list []string
		if json.Unmarshal(v, &list) == nil {
			cfg.CustomDomains = list
		} else {
			var s string
			if json.Unmarshal(v, &s) == nil {
				cfg.CustomDomains = ParseDomainsText(s)
			}
		}
	}
	if v, ok := fields["upstream_pac_url"]; ok {
		_ = json.Unmarshal(v, &cfg.UpstreamPacURL)
	}
	if v, ok := fields["prev_win_autoconfig_url"]; ok {
		var s *string
		if json.Unmarshal(v, &s) == nil {
			cfg.PrevWinAutoConfigURL = s
		}
	}
	if v, ok := fields["prev_macos_services"]; ok {
		var m map[string]MacServicePrev
		if json.Unmarshal(v, &m) == nil {
			cfg.PrevMacOSServices = m
		}
	}
	if v, ok := fields["shutdown_token"]; ok {
		_ = json.Unmarshal(v, &cfg.ShutdownToken)
	}
	if v, ok := fields["server_pid"]; ok {
		cfg.ServerPID = parseJSONInt(v, 0)
	}
	return ValidateAIStudioConfig(cfg)
}

// SaveAIStudioConfig atomically persists AI Studio config to disk.
func SaveAIStudioConfig(c AIStudioConfig) (string, error) {
	aiStudioMutex.Lock()
	defer aiStudioMutex.Unlock()

	data := ValidateAIStudioConfig(c)
	path := AIStudioConfigPath()
	encoded, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return path, err
	}
	encoded = append(encoded, '\n')
	if err := atomicWriteFile(path, encoded, 0o600); err != nil {
		return path, err
	}
	return path, nil
}

// NormalizeDomain strips scheme, path, query, fragment, port, wildcard prefix and validates syntax.
func NormalizeDomain(raw string) (string, bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return "", false
	}
	if idx := strings.Index(s, "://"); idx >= 0 {
		s = s[idx+3:]
	}
	for _, sep := range []string{"/", "?", "#"} {
		if idx := strings.Index(s, sep); idx >= 0 {
			s = s[:idx]
		}
	}
	if idx := strings.Index(s, ":"); idx >= 0 {
		s = s[:idx]
	}
	s = strings.TrimPrefix(s, "*.")
	s = strings.Trim(s, ".")
	if s == "" || len(s) > 253 {
		return "", false
	}
	if !domainRegexp.MatchString(s) {
		return "", false
	}
	return s, true
}

// ParseDomainsText extracts unique normalized domains from whitespace/comma/semicolon separated text.
func ParseDomainsText(text string) []string {
	out := []string{}
	seen := make(map[string]struct{})
	for _, token := range domainSplitRe.Split(text, -1) {
		if dom, ok := NormalizeDomain(token); ok {
			if _, exists := seen[dom]; !exists {
				seen[dom] = struct{}{}
				out = append(out, dom)
			}
		}
	}
	return out
}

// CollectAIStudioDomains returns the ordered, deduplicated domain list for the given config.
func CollectAIStudioDomains(cfg AIStudioConfig) []string {
	out := []string{}
	seen := make(map[string]struct{})
	add := func(dom string) {
		if _, exists := seen[dom]; !exists {
			seen[dom] = struct{}{}
			out = append(out, dom)
		}
	}
	if cfg.PresetGemini {
		for _, dom := range AIStudioPresets["gemini"] {
			add(dom)
		}
	}
	if cfg.PresetAIStudioWeb {
		for _, dom := range AIStudioPresets["aistudio_web"] {
			add(dom)
		}
	}
	if cfg.PresetOtherAI {
		for _, dom := range AIStudioPresets["other_ai"] {
			add(dom)
		}
	}
	for _, item := range cfg.CustomDomains {
		if dom, ok := NormalizeDomain(item); ok {
			add(dom)
		}
	}
	return out
}

// SelfCommand returns the command slice pointing to the running executable.
func SelfCommand() []string {
	exe, err := os.Executable()
	if err != nil {
		if len(os.Args) > 0 {
			return []string{os.Args[0]}
		}
		return []string{"AgyUnlock"}
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return []string{exe}
}

// CompactPath shortens a filesystem path preserving head and tail segments.
func CompactPath(pathStr string, maxLen int) string {
	if maxLen <= 0 {
		maxLen = 58
	}
	runes := []rune(pathStr)
	if len(runes) <= maxLen {
		return pathStr
	}
	sep := "/"
	if strings.Contains(pathStr, `\`) {
		sep = `\`
	}
	parts := strings.Split(pathStr, sep)
	if len(parts) >= 4 {
		head := parts[0] + sep + parts[1]
		tail := strings.Join(parts[len(parts)-2:], sep)
		candidate := head + sep + "..." + sep + tail
		if len([]rune(candidate)) <= maxLen {
			return candidate
		}
	}
	keep := (maxLen - 3) / 2
	if keep < 10 {
		keep = 10
	}
	tailKeep := maxLen - keep - 3
	if tailKeep < 1 {
		tailKeep = 1
	}
	if keep+tailKeep > len(runes) {
		return pathStr
	}
	return string(runes[:keep]) + "..." + string(runes[len(runes)-tailKeep:])
}

//go:build (desktop || bindings) && (windows || darwin)

package main

import (
	"context"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	stdruntime "runtime"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/dist
var embeddedAssets embed.FS

func canStartGUI() bool {
	return true
}

// ---------- JSON DTOs matching frontend/dist/app.js contract ----------

type SettingsDTO struct {
	ProxyHost string `json:"proxy_host"`
	ProxyPort int    `json:"proxy_port"`
	ProxyMode string `json:"proxy_mode"`
	Lang      string `json:"lang"`
	Theme     string `json:"theme"`
}

type TargetDTO struct {
	Kind        string `json:"kind"`
	Label       string `json:"label"`
	ClientTag   string `json:"clientTag"`
	State       string `json:"state"`
	Path        string `json:"path"`
	CompactPath string `json:"compactPath"`
	From        int    `json:"from"`
	To          int    `json:"to"`
	Error       string `json:"error"`
}

type DesktopAppDTO struct {
	Found       bool   `json:"found"`
	Path        string `json:"path"`
	CompactPath string `json:"compactPath"`
	State       string `json:"state"`
}

type VSCodeExtDTO struct {
	Name  string `json:"name"`
	State string `json:"state"`
}

type AppSnapshot struct {
	AppVersion      string         `json:"appVersion"`
	Platform        string         `json:"platform"`
	SettingsPath    string         `json:"settingsPath"`
	Settings        SettingsDTO    `json:"settings"`
	Targets         []TargetDTO    `json:"targets"`
	DesktopApp      DesktopAppDTO  `json:"desktopApp"`
	VSCodeExts      []VSCodeExtDTO `json:"vscodeExts"`
	ProxyURL        string         `json:"proxyURL"`
	ProxyReasonCode string         `json:"proxyReasonCode"`
	ProxyReasonHost string         `json:"proxyReasonHost"`
	ProxyReasonPort int            `json:"proxyReasonPort"`
	AutoPatch       AutoPatchState `json:"autoPatch"`
	AIStudio        AIStudioStatus `json:"aiStudio"`
}

type LogEntry struct {
	Key  string                 `json:"key,omitempty"`
	Raw  string                 `json:"raw,omitempty"`
	Args map[string]interface{} `json:"args,omitempty"`
}

type ActionResult struct {
	OK       bool        `json:"ok"`
	Entries  []LogEntry  `json:"entries"`
	Snapshot AppSnapshot `json:"snapshot"`
}

type AIStudioConfigDTO struct {
	Enabled           bool     `json:"enabled"`
	PacPort           int      `json:"pac_port"`
	PresetGemini      bool     `json:"preset_gemini"`
	PresetAIStudioWeb bool     `json:"preset_aistudio_web"`
	PresetOtherAI     bool     `json:"preset_other_ai"`
	CustomDomains     []string `json:"custom_domains"`
	UpstreamPacURL    string   `json:"upstream_pac_url"`
}

type AIStudioView struct {
	Config AIStudioConfigDTO `json:"config"`
	Status AIStudioStatus    `json:"status"`
}

type AIStudioToggleResult struct {
	OK      bool         `json:"ok"`
	Message string       `json:"message"`
	Error   string       `json:"error"`
	View    AIStudioView `json:"view"`
}

// ---------- App & Lifecycle ----------

type App struct {
	ctx        context.Context
	mu         sync.Mutex
	lastTheme  string
	hasCache   bool
	cachedTgts []TargetDTO
	cachedDesk DesktopAppDTO
	cachedExts []VSCodeExtDTO
	cachedAP   AutoPatchState
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.mu.Lock()
	a.ctx = ctx
	a.lastTheme = LoadSettings().Theme
	a.mu.Unlock()
}

func bgColorForTheme(theme string) *options.RGBA {
	if strings.EqualFold(theme, "light") {
		return &options.RGBA{R: 0xee, G: 0xf2, B: 0xf7, A: 0xff}
	}
	return &options.RGBA{R: 0x0c, G: 0x0f, B: 0x14, A: 0xff}
}

func winThemeFor(theme string) windows.Theme {
	if strings.EqualFold(theme, "light") {
		return windows.Light
	}
	return windows.Dark
}

func macAppearanceFor(theme string) mac.AppearanceType {
	if strings.EqualFold(theme, "light") {
		return mac.NSAppearanceNameAqua
	}
	return mac.NSAppearanceNameDarkAqua
}

func webviewDataPath() string {
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		return filepath.Join(local, "AgyUnlock", "WebView2")
	}
	if cfg, err := os.UserConfigDir(); err == nil && cfg != "" {
		return filepath.Join(cfg, "AgyUnlock", "WebView2")
	}
	return filepath.Join(os.TempDir(), "AgyUnlock", "WebView2")
}

func runGUI() int {
	settings := LoadSettings()
	app := NewApp()
	app.lastTheme = settings.Theme

	err := wails.Run(&options.App{
		Title:            AppName,
		Width:            940,
		Height:           680,
		MinWidth:         780,
		MinHeight:        560,
		BackgroundColour: bgColorForTheme(settings.Theme),
		AssetServer: &assetserver.Options{
			Assets: embeddedAssets,
		},
		OnStartup: app.startup,
		Bind: []interface{}{
			app,
		},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "dev.agyunlock.app",
			OnSecondInstanceLaunch: func(data options.SecondInstanceData) {
				app.mu.Lock()
				ctx := app.ctx
				app.mu.Unlock()
				if ctx != nil {
					runtime.WindowUnminimise(ctx)
					runtime.Show(ctx)
				}
			},
		},
		Windows: &windows.Options{
			WebviewUserDataPath: webviewDataPath(),
			Theme:               winThemeFor(settings.Theme),
		},
		Mac: &mac.Options{
			TitleBar:   mac.TitleBarDefault(),
			Appearance: macAppearanceFor(settings.Theme),
			About: &mac.AboutInfo{
				Title:   AppName,
				Message: fmt.Sprintf("v%s", AppVersion),
			},
		},
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "GUI error: %v\n", err)
		return 1
	}
	return 0
}

// ---------- Helpers ----------

func clientTagForKind(kind string) string {
	switch kind {
	case "language_server":
		return "DESKTOP LS"
	case "agy":
		return "AGY CLI"
	default:
		return strings.ToUpper(kind)
	}
}

func (a *App) buildSnapshot() AppSnapshot {
	return a.buildSnapshotOpt(true)
}

func (a *App) buildSnapshotOpt(rescanTargets bool) AppSnapshot {
	s := LoadSettings()

	a.mu.Lock()
	useCache := !rescanTargets && a.hasCache
	var targetDTOs []TargetDTO
	var desktop DesktopAppDTO
	var extDTOs []VSCodeExtDTO
	var apState AutoPatchState
	if useCache {
		targetDTOs = a.cachedTgts
		desktop = a.cachedDesk
		extDTOs = a.cachedExts
		apState = a.cachedAP
	}
	a.mu.Unlock()

	if !useCache {
		targets := DiscoverTargets("", "", "")
		targetDTOs = make([]TargetDTO, 0, len(targets))

		lsState := ""
		agyState := ""
		for _, t := range targets {
			info := InspectBinary(t.Resolved)
			targetDTOs = append(targetDTOs, TargetDTO{
				Kind:        t.Kind,
				Label:       t.Label,
				ClientTag:   clientTagForKind(t.Kind),
				State:       info.State,
				Path:        t.Path,
				CompactPath: CompactPath(t.Path, 58),
				From:        info.From,
				To:          info.To,
				Error:       info.Error,
			})
			if t.Kind == "language_server" && lsState == "" {
				lsState = info.State
			}
			if t.Kind == "agy" && agyState == "" {
				agyState = info.State
			}
		}

		desktopPath := FindDesktopExe("")
		desktop = DesktopAppDTO{
			Found: desktopPath != "",
		}
		if desktopPath != "" {
			desktop.Path = desktopPath
			desktop.CompactPath = CompactPath(desktopPath, 58)
			switch lsState {
			case "patched":
				desktop.State = "ready"
			case "unpatched":
				desktop.State = "need_patch"
			default:
				desktop.State = "found"
			}
		}

		extPaths := FindVSCodeExtensions()
		extDTOs = make([]VSCodeExtDTO, 0, len(extPaths))
		for _, p := range extPaths {
			st := "agy_missing"
			switch agyState {
			case "patched":
				st = "ready"
			case "unpatched":
				st = "need_patch"
			case "":
				st = "agy_missing"
			default:
				st = "unknown_short"
			}
			extDTOs = append(extDTOs, VSCodeExtDTO{
				Name:  filepath.Base(p),
				State: st,
			})
		}

		apState = AutoPatchStatus()

		a.mu.Lock()
		a.cachedTgts = targetDTOs
		a.cachedDesk = desktop
		a.cachedExts = extDTOs
		a.cachedAP = apState
		a.hasCache = true
		a.mu.Unlock()
	}

	proxyURL, reasonCode := ResolveProxySettings(s.ProxyHost, s.ProxyPort, s.ProxyMode)

	return AppSnapshot{
		AppVersion:   AppVersion,
		Platform:     stdruntime.GOOS,
		SettingsPath: SettingsPath(),
		Settings: SettingsDTO{
			ProxyHost: s.ProxyHost,
			ProxyPort: s.ProxyPort,
			ProxyMode: s.ProxyMode,
			Lang:      s.Lang,
			Theme:     s.Theme,
		},
		Targets:         targetDTOs,
		DesktopApp:      desktop,
		VSCodeExts:      extDTOs,
		ProxyURL:        proxyURL,
		ProxyReasonCode: reasonCode,
		ProxyReasonHost: s.ProxyHost,
		ProxyReasonPort: s.ProxyPort,
		AutoPatch:       apState,
		AIStudio:        GetAIStudioStatus(),
	}
}

func (a *App) buildAIStudioView() AIStudioView {
	cfg := LoadAIStudioConfig()
	custom := cfg.CustomDomains
	if custom == nil {
		custom = []string{}
	}
	return AIStudioView{
		Config: AIStudioConfigDTO{
			Enabled:           cfg.Enabled,
			PacPort:           cfg.PacPort,
			PresetGemini:      cfg.PresetGemini,
			PresetAIStudioWeb: cfg.PresetAIStudioWeb,
			PresetOtherAI:     cfg.PresetOtherAI,
			CustomDomains:     custom,
			UpstreamPacURL:    cfg.UpstreamPacURL,
		},
		Status: GetAIStudioStatus(),
	}
}

func (a *App) emitLog(entry LogEntry) {
	a.mu.Lock()
	ctx := a.ctx
	a.mu.Unlock()
	if ctx != nil {
		runtime.EventsEmit(ctx, "log", entry)
	}
}

// ---------- 14 Bound Methods ----------

func (a *App) GetBootstrap() AppSnapshot {
	return a.buildSnapshot()
}

func (a *App) Refresh() AppSnapshot {
	return a.buildSnapshot()
}

func (a *App) SaveSettings(host string, port int, mode, lang, theme string) AppSnapshot {
	cur := LoadSettings()
	cur.ProxyHost = strings.TrimSpace(host)
	cur.ProxyPort = port
	cur.ProxyMode = mode
	cur.Lang = lang
	cur.Theme = theme
	valid := ValidateSettings(cur)
	_, err := SaveSettings(valid)
	if err != nil {
		a.emitLog(LogEntry{
			Key:  "log_not_saved",
			Args: map[string]interface{}{"err": err.Error()},
		})
	}

	a.mu.Lock()
	ctx := a.ctx
	themeChanged := a.lastTheme != valid.Theme
	a.lastTheme = valid.Theme
	a.mu.Unlock()

	if ctx != nil && themeChanged {
		c := bgColorForTheme(valid.Theme)
		if strings.EqualFold(valid.Theme, "light") {
			runtime.WindowSetLightTheme(ctx)
		} else {
			runtime.WindowSetDarkTheme(ctx)
		}
		runtime.WindowSetBackgroundColour(ctx, c.R, c.G, c.B, c.A)
	}
	return a.buildSnapshotOpt(false)
}

func (a *App) CheckPort(host string, port int) PingResult {
	h, p := ProxyHostPort(host, port)
	return MeasureProxyPing(BuildProxyURL(h, p))
}

func (a *App) patchAllInternal(undo bool) ActionResult {
	hdr := "log_patch_hdr"
	if undo {
		hdr = "log_unpatch_hdr"
	}
	entries := []LogEntry{{Key: hdr}}

	targets := DiscoverTargets("", "", "")
	if len(targets) == 0 {
		entries = append(entries, LogEntry{Key: "log_no_targets"})
		return ActionResult{OK: false, Entries: entries, Snapshot: a.buildSnapshot()}
	}

	allOK := true
	for _, t := range targets {
		_, noteCode, count, err := PatchTarget(t, undo)
		if err != nil {
			allOK = false
			entries = append(entries, LogEntry{
				Key:  "log_err",
				Args: map[string]interface{}{"label": t.Label, "err": err.Error()},
			})
			continue
		}
		entries = append(entries, LogEntry{
			Key: noteCode,
			Raw: fmt.Sprintf("%s: %s (n=%d)", t.Label, noteCode, count),
			Args: map[string]interface{}{
				"label": t.Label,
				"n":     count,
				"path":  t.Path,
			},
		})
	}
	return ActionResult{OK: allOK, Entries: entries, Snapshot: a.buildSnapshot()}
}

func (a *App) PatchAll() ActionResult {
	return a.patchAllInternal(false)
}

func (a *App) UnpatchAll() ActionResult {
	return a.patchAllInternal(true)
}

func (a *App) ToggleAutoPatch() ActionResult {
	st := AutoPatchStatus()
	var entries []LogEntry
	ok := false

	if st.Enabled {
		var desc string
		ok, desc = AutoPatchDisable()
		entries = append(entries, LogEntry{
			Key:  "ap_log_off",
			Raw:  desc,
			Args: map[string]interface{}{"desc": desc},
		})
	} else {
		targets := DiscoverTargets("", "", "")
		for _, t := range targets {
			_, noteCode, count, err := PatchTarget(t, false)
			if err != nil {
				entries = append(entries, LogEntry{
					Key:  "log_err",
					Args: map[string]interface{}{"label": t.Label, "err": err.Error()},
				})
			} else {
				entries = append(entries, LogEntry{
					Key:  noteCode,
					Raw:  fmt.Sprintf("%s: %s (n=%d)", t.Label, noteCode, count),
					Args: map[string]interface{}{"label": t.Label, "n": count, "path": t.Path},
				})
			}
		}
		var desc string
		ok, desc = AutoPatchEnable(targets)
		key := "ap_log_on"
		if !ok {
			key = "ap_log_err"
		}
		entries = append(entries, LogEntry{
			Key:  key,
			Raw:  desc,
			Args: map[string]interface{}{"desc": desc},
		})
	}

	return ActionResult{OK: ok, Entries: entries, Snapshot: a.buildSnapshot()}
}

func (a *App) LaunchAntigravity() ActionResult {
	entries := []LogEntry{{Key: "log_launch_hdr"}}
	targets := DiscoverTargets("", "", "")

	if FindDesktopExe("") == "" {
		entries = append(entries, LogEntry{Key: "log_ag_missing"})
		return ActionResult{OK: false, Entries: entries, Snapshot: a.buildSnapshot()}
	}

	var lsTargets []Target
	for _, t := range targets {
		if t.Kind == "language_server" {
			lsTargets = append(lsTargets, t)
		}
	}
	if len(lsTargets) == 0 {
		entries = append(entries, LogEntry{Key: "log_ls_missing"})
		return ActionResult{OK: false, Entries: entries, Snapshot: a.buildSnapshot()}
	}

	for _, t := range lsTargets {
		_, noteCode, count, err := PatchTarget(t, false)
		if err != nil {
			entries = append(entries, LogEntry{
				Key:  "log_err",
				Args: map[string]interface{}{"label": t.Label, "err": err.Error()},
			})
		} else {
			entries = append(entries, LogEntry{
				Key:  noteCode,
				Raw:  fmt.Sprintf("%s: %s (n=%d)", t.Label, noteCode, count),
				Args: map[string]interface{}{"label": t.Label, "n": count, "path": t.Path},
			})
		}
	}

	s := LoadSettings()
	proxyURL, _ := ResolveProxySettings(s.ProxyHost, s.ProxyPort, s.ProxyMode)
	if proxyURL != "" {
		entries = append(entries, LogEntry{
			Key:  "log_proxy",
			Args: map[string]interface{}{"proxy": proxyURL},
		})
	} else {
		entries = append(entries, LogEntry{Key: "log_proxy_direct"})
	}

	exePath, err := LaunchDesktop("", proxyURL)
	if err != nil {
		entries = append(entries, LogEntry{
			Key:  "log_launch_err",
			Args: map[string]interface{}{"err": err.Error()},
		})
		return ActionResult{OK: false, Entries: entries, Snapshot: a.buildSnapshot()}
	}
	entries = append(entries, LogEntry{
		Key:  "log_launched",
		Args: map[string]interface{}{"exe": exePath},
	})
	return ActionResult{OK: true, Entries: entries, Snapshot: a.buildSnapshot()}
}

func (a *App) CheckUpdate() UpdateInfo {
	return CheckLatestRelease()
}

func (a *App) RunSelfUpdate() ActionResult {
	var entries []LogEntry
	updated, shouldExit, msg := RunSelfUpdate(func(progress string) {
		a.emitLog(LogEntry{Raw: progress})
	})
	if msg != "" {
		entries = append(entries, LogEntry{Raw: msg})
	}
	if updated && shouldExit {
		a.mu.Lock()
		ctx := a.ctx
		a.mu.Unlock()
		if ctx != nil {
			go func() {
				time.Sleep(450 * time.Millisecond)
				runtime.Quit(ctx)
			}()
		}
	}
	return ActionResult{OK: updated || msg != "", Entries: entries, Snapshot: a.buildSnapshot()}
}

func (a *App) GetAIStudioView() AIStudioView {
	return a.buildAIStudioView()
}

func (a *App) SaveAIStudioDomains(presetGemini, presetWeb, presetOther bool, customText string) AIStudioView {
	cfg := LoadAIStudioConfig()
	cfg.PresetGemini = presetGemini
	cfg.PresetAIStudioWeb = presetWeb
	cfg.PresetOtherAI = presetOther
	cfg.CustomDomains = ParseDomainsText(customText)
	_, _ = SaveAIStudioConfig(ValidateAIStudioConfig(cfg))
	return a.buildAIStudioView()
}

func (a *App) ToggleAIStudio(presetGemini, presetWeb, presetOther bool, customText string) AIStudioToggleResult {
	cur := LoadAIStudioConfig()
	cur.PresetGemini = presetGemini
	cur.PresetAIStudioWeb = presetWeb
	cur.PresetOtherAI = presetOther
	cur.CustomDomains = ParseDomainsText(customText)
	cur = ValidateAIStudioConfig(cur)
	_, _ = SaveAIStudioConfig(cur)

	var ok bool
	var msg string
	if cur.Enabled {
		ok, msg = DisableAIStudio()
	} else {
		ok, msg = EnableAIStudio(&cur)
	}

	res := AIStudioToggleResult{
		OK:   ok,
		View: a.buildAIStudioView(),
	}
	if ok {
		res.Message = msg
	} else {
		res.Error = msg
	}
	return res
}

func (a *App) VerifyAIStudio() VerifyResult {
	return VerifyAIStudio()
}

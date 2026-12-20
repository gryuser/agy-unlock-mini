package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

type cliOptions struct {
	antigravityDir string
	languageServer string
	agy            string
	proxy          string
	noProxy        bool
	proxyHost      string
	port           int
	hasPort        bool
	proxyMode      string
	asJSON         bool
	pacPort        int
	hasPacPort     bool
	smokeTest      bool
	smokeReport    string
	showHelp       bool
	command        string
	rest           []string
}

func parseCLIArgs(args []string) (cliOptions, error) {
	var opts cliOptions
	var positional []string
	afterDash := false

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if afterDash {
			positional = append(positional, arg)
			continue
		}
		if arg == "--" {
			afterDash = true
			// Preserve "--" inside positional when parsing `run`
			if len(positional) > 0 && positional[0] == "run" {
				positional = append(positional, "--")
			}
			continue
		}

		// Handle --flag=value syntax
		name, val, hasEq := strings.Cut(arg, "=")
		nextVal := func() (string, error) {
			if hasEq {
				return val, nil
			}
			if i+1 >= len(args) {
				return "", fmt.Errorf("missing value for %s", name)
			}
			i++
			return args[i], nil
		}

		switch name {
		case "-h", "--help":
			opts.showHelp = true
		case "--json":
			opts.asJSON = true
		case "--no-proxy":
			opts.noProxy = true
		case "--smoke-test":
			opts.smokeTest = true
		case "--antigravity-dir":
			v, err := nextVal()
			if err != nil {
				return opts, err
			}
			opts.antigravityDir = v
		case "--language-server":
			v, err := nextVal()
			if err != nil {
				return opts, err
			}
			opts.languageServer = v
		case "--agy":
			v, err := nextVal()
			if err != nil {
				return opts, err
			}
			opts.agy = v
		case "--proxy":
			v, err := nextVal()
			if err != nil {
				return opts, err
			}
			opts.proxy = v
		case "--proxy-host":
			v, err := nextVal()
			if err != nil {
				return opts, err
			}
			opts.proxyHost = v
		case "--port":
			v, err := nextVal()
			if err != nil {
				return opts, err
			}
			n, err := strconv.Atoi(v)
			if err != nil {
				return opts, fmt.Errorf("invalid --port: %s", v)
			}
			opts.port = n
			opts.hasPort = true
		case "--proxy-mode":
			v, err := nextVal()
			if err != nil {
				return opts, err
			}
			v = strings.ToLower(strings.TrimSpace(v))
			if v != "auto" && v != "on" && v != "off" {
				return opts, fmt.Errorf("invalid --proxy-mode: %s (expected auto, on, or off)", v)
			}
			opts.proxyMode = v
		case "--pac-port":
			v, err := nextVal()
			if err != nil {
				return opts, err
			}
			n, err := strconv.Atoi(v)
			if err != nil {
				return opts, fmt.Errorf("invalid --pac-port: %s", v)
			}
			opts.pacPort = n
			opts.hasPacPort = true
		case "--smoke-report":
			v, err := nextVal()
			if err != nil {
				return opts, err
			}
			opts.smokeReport = v
		default:
			if strings.HasPrefix(arg, "-") && len(positional) == 0 {
				return opts, fmt.Errorf("unknown flag: %s", arg)
			}
			positional = append(positional, arg)
		}
	}

	if len(positional) > 0 {
		opts.command = strings.ToLower(positional[0])
		opts.rest = positional[1:]
	}
	return opts, nil
}

func printCLIHelp() {
	fmt.Printf(`%s v%s — local unlocker for Antigravity / Agy CLI (%s -> %s)

Usage:
  AgyUnlock [flags] [command] [args...]

Commands:
  status [--json]                     Show discovered targets and patch status
  patch                               Patch all discovered targets
  unpatch                             Revert patch on all discovered targets
  autopatch [on|off|status]           Manage automatic re-patching after updates
  pac [on|off|status|serve]           Manage Google AI Studio API local PAC server
  update                              Check and install update from GitHub Releases
  run [desktop|cli] [-- args...]      Patch and launch Antigravity desktop or agy CLI
  gui                                 Launch desktop GUI
  tui                                 Launch interactive terminal menu
  help                                Show this help message

Flags:
  --antigravity-dir <dir>             Antigravity install directory
  --language-server <path>            Explicit path to language_server binary
  --agy <path>                        Explicit path to agy binary
  --proxy <url>                       Explicit proxy URL (overrides settings)
  --no-proxy                          Run without proxy
  --proxy-host <host>                 Proxy host override
  --port <port>                       Proxy port override
  --proxy-mode <auto|on|off>          Proxy mode override
  --pac-port <port>                   Local PAC server port (default %d)
  --json                              Output JSON (status / pac status)
  --smoke-test                        Run self-check and print JSON report
  --smoke-report <path>               Write --smoke-test JSON report to file
  -h, --help                          Show this help message
`, AppName, AppVersion, FieldFrom, FieldTo, DefaultPacPort)
}

func resolveCLIProxy(opts cliOptions) (string, string) {
	if opts.noProxy {
		return "", "proxy_why_off"
	}
	if strings.TrimSpace(opts.proxy) != "" {
		return strings.TrimSpace(opts.proxy), "cli_override"
	}
	s := LoadSettings()
	host := s.ProxyHost
	port := s.ProxyPort
	mode := s.ProxyMode
	if opts.proxyHost != "" {
		host = opts.proxyHost
	}
	if opts.hasPort {
		port = opts.port
	}
	if opts.proxyMode != "" {
		mode = opts.proxyMode
	}
	return ResolveProxySettings(host, port, mode)
}

func runCLI(args []string) int {
	opts, err := parseCLIArgs(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		printCLIHelp()
		return 2
	}

	if opts.showHelp || opts.command == "help" {
		printCLIHelp()
		return 0
	}

	if opts.smokeTest {
		return runSmokeTest(opts)
	}

	switch opts.command {
	case "":
		return runGUI()
	case "gui":
		return runGUI()
	case "tui":
		return runTUI(opts)
	}

	targets := DiscoverTargets(opts.antigravityDir, opts.languageServer, opts.agy)

	switch opts.command {
	case "status":
		showDesktop := (opts.agy == "" && opts.languageServer == "") || opts.antigravityDir != ""
		return cmdStatus(targets, opts.asJSON, showDesktop)

	case "patch", "unpatch":
		if len(targets) == 0 {
			fmt.Fprintln(os.Stderr, "No targets found. Specify --antigravity-dir / --language-server / --agy.")
			return 1
		}
		undo := opts.command == "unpatch"
		if undo {
			fmt.Println("Unpatch:")
		} else {
			fmt.Println("Patch:")
		}
		okAny := false
		for _, t := range targets {
			changed, noteCode, count, err := PatchTarget(t, undo)
			if err != nil {
				fmt.Fprintf(os.Stderr, "  %s: ERROR: %v\n", t.Label, err)
				return 2
			}
			fmt.Printf("  %s: %s (n=%d)\n", t.Label, noteCode, count)
			if changed {
				okAny = true
			}
		}
		if okAny || len(targets) > 0 {
			return 0
		}
		return 1

	case "autopatch":
		sub := "status"
		if len(opts.rest) > 0 {
			sub = strings.ToLower(opts.rest[0])
		}
		switch sub {
		case "on":
			if len(targets) == 0 {
				fmt.Fprintln(os.Stderr, "No targets found. Specify --antigravity-dir / --language-server / --agy.")
				return 1
			}
			for _, t := range targets {
				_, noteCode, count, err := PatchTarget(t, false)
				if err != nil {
					fmt.Fprintf(os.Stderr, "  %s: ERROR: %v\n", t.Label, err)
				} else {
					fmt.Printf("  %s: %s (n=%d)\n", t.Label, noteCode, count)
				}
			}
			ok, desc := AutoPatchEnable(targets)
			if ok {
				fmt.Printf("Auto-patch: ON (%s)\n", desc)
				return 0
			}
			fmt.Printf("Auto-patch: ERROR (%s)\n", desc)
			return 1
		case "off":
			ok, desc := AutoPatchDisable()
			fmt.Printf("Auto-patch: OFF (%s)\n", desc)
			if ok {
				return 0
			}
			return 1
		default:
			st := AutoPatchStatus()
			state := "OFF"
			if st.Enabled {
				state = "ON"
			}
			fmt.Printf("Auto-patch: %s (%s)\n", state, st.Backend)
			return 0
		}

	case "pac":
		sub := "status"
		if len(opts.rest) > 0 {
			sub = strings.ToLower(opts.rest[0])
		}
		switch sub {
		case "serve":
			port := opts.pacPort
			if !opts.hasPacPort || port <= 0 {
				port = LoadAIStudioConfig().PacPort
			}
			return RunPACServer(port)
		case "on":
			cfg := LoadAIStudioConfig()
			if opts.hasPacPort && opts.pacPort >= 1024 && opts.pacPort <= 65535 {
				cfg.PacPort = opts.pacPort
			}
			ok, msg := EnableAIStudio(&cfg)
			if ok {
				fmt.Printf("AI Studio API PAC: ON (%s)\n", msg)
				return 0
			}
			fmt.Printf("AI Studio API PAC: ERROR (%s)\n", msg)
			return 1
		case "off":
			ok, msg := DisableAIStudio()
			if ok {
				fmt.Printf("AI Studio API PAC: OFF (%s)\n", msg)
				return 0
			}
			fmt.Printf("AI Studio API PAC: ERROR (%s)\n", msg)
			return 1
		default:
			st := GetAIStudioStatus()
			if opts.asJSON {
				b, _ := json.MarshalIndent(st, "", "  ")
				fmt.Println(string(b))
				return 0
			}
			enabledStr := "OFF"
			if st.Enabled {
				enabledStr = "ON"
			}
			runningStr := "stopped"
			if st.Running {
				runningStr = "running"
			}
			sysStr := "no"
			if st.SystemActive {
				sysStr = "yes"
			}
			domainsStr := "(none)"
			if len(st.Domains) > 0 {
				domainsStr = strings.Join(st.Domains, ", ")
			}
			fmt.Printf("AI Studio API PAC: %s\n", enabledStr)
			fmt.Printf("  Server: %s (%s)\n", runningStr, st.PacURL)
			fmt.Printf("  System proxy active: %s\n", sysStr)
			fmt.Printf("  Target proxy: %s\n", st.Proxy)
			fmt.Printf("  Domains: %s\n", domainsStr)
			if st.UpstreamPacURL != "" {
				fmt.Printf("  Chained upstream PAC: %s\n", st.UpstreamPacURL)
			}
			return 0
		}

	case "update":
		updated, shouldExit, msg := RunSelfUpdate(func(s string) {
			fmt.Println(s)
		})
		fmt.Println(msg)
		if updated || shouldExit || strings.Contains(strings.ToLower(msg), "latest") || strings.Contains(strings.ToLower(msg), "up to date") {
			return 0
		}
		return 1

	case "run":
		kind, extra := parseRunArgs(opts.rest)
		return cmdRunClient(opts, targets, kind, extra)

	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", opts.command)
		printCLIHelp()
		return 2
	}
}

func parseRunArgs(rest []string) (string, []string) {
	var kind string
	idx := 0
	if idx < len(rest) {
		first := strings.ToLower(rest[idx])
		switch first {
		case "desktop":
			kind = "desktop"
			idx++
		case "cli", "agy":
			kind = "cli"
			idx++
		}
	}
	if idx < len(rest) && rest[idx] == "--" {
		idx++
	}
	if idx >= len(rest) {
		return kind, nil
	}
	return kind, rest[idx:]
}

func cmdRunClient(opts cliOptions, targets []Target, kind string, extra []string) int {
	if kind == "" {
		if runtime.GOOS == "windows" {
			kind = "desktop"
		} else {
			kind = "cli"
		}
	}

	proxyURL, why := resolveCLIProxy(opts)
	if proxyURL != "" {
		fmt.Printf("Proxy: %s (%s)\n", proxyURL, why)
	} else {
		fmt.Printf("Proxy: direct (%s)\n", why)
	}

	if kind == "desktop" {
		var lsTargets []Target
		for _, t := range targets {
			if t.Kind == "language_server" {
				lsTargets = append(lsTargets, t)
			}
		}
		if len(lsTargets) == 0 {
			fmt.Fprintln(os.Stderr, "Error: language_server not found. Specify --language-server.")
			return 1
		}
		fmt.Println("Patching before launch:")
		for _, t := range lsTargets {
			_, noteCode, count, err := PatchTarget(t, false)
			if err != nil {
				fmt.Fprintf(os.Stderr, "  %s: ERROR: %v\n", t.Label, err)
			} else {
				fmt.Printf("  %s: %s (n=%d)\n", t.Label, noteCode, count)
			}
		}
		exe, err := LaunchDesktop(opts.antigravityDir, proxyURL)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		fmt.Printf("Launched: %s\n", exe)
		return 0
	}

	var agyTarget *Target
	for i := range targets {
		if targets[i].Kind == "agy" {
			agyTarget = &targets[i]
			break
		}
	}
	if agyTarget == nil {
		fmt.Fprintln(os.Stderr, "Error: agy not found. Specify --agy /path/to/agy.")
		return 1
	}
	fmt.Println("Patching before launch:")
	_, noteCode, count, err := PatchTarget(*agyTarget, false)
	if err != nil {
		fmt.Fprintf(os.Stderr, "  %s: ERROR: %v\n", agyTarget.Label, err)
	} else {
		fmt.Printf("  %s: %s (n=%d)\n", agyTarget.Label, noteCode, count)
	}
	cmd := exec.Command(agyTarget.Path, extra...)
	cmd.Env = MakeProxyEnv(proxyURL)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return exitErr.ExitCode()
		}
		fmt.Fprintf(os.Stderr, "Launch error: %v\n", err)
		return 1
	}
	return 0
}

type statusRow struct {
	Kind       string `json:"kind"`
	Label      string `json:"label"`
	Path       string `json:"path"`
	Resolved   string `json:"resolved"`
	State      string `json:"state"`
	Ineligible int    `json:"ineligible"`
	Inexigible int    `json:"inexigible"`
	Error      string `json:"error,omitempty"`
}

func cmdStatus(targets []Target, asJSON bool, showDesktop bool) int {
	rows := make([]statusRow, 0, len(targets))
	for _, t := range targets {
		info := InspectBinary(t.Resolved)
		rows = append(rows, statusRow{
			Kind:       t.Kind,
			Label:      t.Label,
			Path:       t.Path,
			Resolved:   t.Resolved,
			State:      info.State,
			Ineligible: info.From,
			Inexigible: info.To,
			Error:      info.Error,
		})
	}
	if asJSON {
		b, _ := json.MarshalIndent(rows, "", "  ")
		fmt.Println(string(b))
		return 0
	}
	if len(rows) == 0 {
		fmt.Println("No targets found. Specify --antigravity-dir / --language-server / --agy")
		return 1
	}
	fmt.Println("Discovered targets:")
	for _, r := range rows {
		extra := ""
		if r.State == "patched" || r.State == "unpatched" || r.State == "mixed" {
			extra = fmt.Sprintf("  (ineligible=%d, inexigible=%d)", r.Ineligible, r.Inexigible)
		}
		fmt.Printf("  [%s] %s: %s%s\n", r.State, r.Kind, r.Path, extra)
		if r.Resolved != r.Path {
			fmt.Printf("      -> %s\n", r.Resolved)
		}
	}
	if showDesktop {
		if desktop := FindDesktopExe(""); desktop != "" {
			fmt.Printf("  [desktop] %s\n", desktop)
		}
		for _, ext := range FindVSCodeExtensions() {
			fmt.Printf("  [vs code extension] %s\n", filepath.Base(ext))
		}
	}
	return 0
}

type smokeReport struct {
	App          string `json:"app"`
	Version      string `json:"version"`
	Platform     string `json:"platform"`
	Arch         string `json:"arch"`
	SettingsPath string `json:"settings_path"`
	TargetsCount int    `json:"targets_count"`
	Proxy        string `json:"proxy"`
	ProxyReason  string `json:"proxy_reason"`
	GUIAvailable bool   `json:"gui_available"`
}

func runSmokeTest(opts cliOptions) int {
	targets := DiscoverTargets(opts.antigravityDir, opts.languageServer, opts.agy)
	settings := LoadSettings()
	savedTo, err := SaveSettings(settings)
	if err != nil {
		savedTo = SettingsPath()
	}
	proxyURL, why := resolveCLIProxy(opts)
	rep := smokeReport{
		App:          AppName,
		Version:      AppVersion,
		Platform:     runtime.GOOS,
		Arch:         runtime.GOARCH,
		SettingsPath: savedTo,
		TargetsCount: len(targets),
		Proxy:        proxyURL,
		ProxyReason:  why,
		GUIAvailable: canStartGUI(),
	}
	data, _ := json.MarshalIndent(rep, "", "  ")
	text := string(data) + "\n"
	if opts.smokeReport != "" {
		if mkErr := os.MkdirAll(filepath.Dir(opts.smokeReport), 0o755); mkErr == nil {
			_ = os.WriteFile(opts.smokeReport, []byte(text), 0o644)
		} else {
			fmt.Fprintf(os.Stderr, "Failed to create report directory: %v\n", mkErr)
			return 1
		}
	}
	fmt.Print(text)
	return 0
}

func isTerminal(f *os.File) bool {
	if f == nil {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

func runTUI(opts cliOptions) int {
	reader := bufio.NewReader(os.Stdin)
	readLine := func(prompt string) string {
		fmt.Print(prompt)
		line, _ := reader.ReadString('\n')
		return strings.TrimSpace(line)
	}

	modes := []string{"auto", "on", "off"}
	langs := []string{"ru", "en", "fa", "zh-Hans", "zh-Hant"}

	for {
		s := LoadSettings()
		targets := DiscoverTargets(opts.antigravityDir, opts.languageServer, opts.agy)
		proxyURL, why := ResolveProxySettings(s.ProxyHost, s.ProxyPort, s.ProxyMode)
		ap := AutoPatchStatus()
		ai := GetAIStudioStatus()

		fmt.Println()
		fmt.Printf("=== %s v%s (%s/%s) ===\n", AppName, AppVersion, runtime.GOOS, runtime.GOARCH)
		if len(targets) == 0 {
			fmt.Println("Targets: (none found)")
		} else {
			for _, t := range targets {
				info := InspectBinary(t.Resolved)
				fmt.Printf("  - [%s] %s: %s (in=%d, ex=%d)\n", info.State, t.Label, CompactPath(t.Path, 54), info.From, info.To)
			}
		}
		if proxyURL != "" {
			fmt.Printf("Proxy: %s [%s] (%s)\n", proxyURL, s.ProxyMode, why)
		} else {
			fmt.Printf("Proxy: direct [%s] (%s)\n", s.ProxyMode, why)
		}
		fmt.Printf("Auto-patch: %v (%s) | AI Studio PAC: %v (%d domains) | Lang: %s\n",
			ap.Enabled, ap.Backend, ai.Enabled, len(ai.Domains), s.Lang)
		fmt.Println("----------------------------------------")
		fmt.Println("  1) Patch all targets")
		fmt.Println("  2) Unpatch all targets")
		fmt.Println("  3) Toggle auto-patch")
		fmt.Println("  4) Check proxy port")
		fmt.Println("  5) Toggle AI Studio API PAC")
		fmt.Println("  6) Cycle proxy mode (auto / on / off)")
		fmt.Println("  7) Edit proxy host & port")
		fmt.Println("  8) Cycle language")
		fmt.Println("  9) Check / install update")
		fmt.Println("  0) Exit")

		choice := readLine("> ")
		switch choice {
		case "1":
			for _, t := range targets {
				_, note, n, err := PatchTarget(t, false)
				if err != nil {
					fmt.Printf("  %s: ERROR: %v\n", t.Label, err)
				} else {
					fmt.Printf("  %s: %s (n=%d)\n", t.Label, note, n)
				}
			}
		case "2":
			for _, t := range targets {
				_, note, n, err := PatchTarget(t, true)
				if err != nil {
					fmt.Printf("  %s: ERROR: %v\n", t.Label, err)
				} else {
					fmt.Printf("  %s: %s (n=%d)\n", t.Label, note, n)
				}
			}
		case "3":
			if ap.Enabled {
				_, msg := AutoPatchDisable()
				fmt.Printf("Auto-patch OFF: %s\n", msg)
			} else {
				for _, t := range targets {
					_, _, _, _ = PatchTarget(t, false)
				}
				ok, msg := AutoPatchEnable(targets)
				fmt.Printf("Auto-patch ON (ok=%v): %s\n", ok, msg)
			}
		case "4":
			url := BuildProxyURL(s.ProxyHost, s.ProxyPort)
			res := MeasureProxyPing(url)
			if res.PortOpen && res.HasLatency {
				fmt.Printf("Port OPEN: %s (%d ms)\n", res.URL, res.LatencyMs)
			} else if res.PortOpen {
				fmt.Printf("Port OPEN, proxy failed: %s (%s)\n", res.URL, res.Error)
			} else {
				fmt.Printf("Port CLOSED: %s:%d\n", s.ProxyHost, s.ProxyPort)
			}
		case "5":
			if ai.Enabled {
				_, msg := DisableAIStudio()
				fmt.Printf("AI Studio PAC OFF: %s\n", msg)
			} else {
				ok, msg := EnableAIStudio(nil)
				fmt.Printf("AI Studio PAC ON (ok=%v): %s\n", ok, msg)
			}
		case "6":
			idx := 0
			for i, m := range modes {
				if m == s.ProxyMode {
					idx = i
					break
				}
			}
			s.ProxyMode = modes[(idx+1)%len(modes)]
			_, _ = SaveSettings(s)
		case "7":
			nh := readLine(fmt.Sprintf("Host [%s]: ", s.ProxyHost))
			if nh != "" {
				s.ProxyHost = nh
			}
			np := readLine(fmt.Sprintf("Port [%d]: ", s.ProxyPort))
			if n, err := strconv.Atoi(np); err == nil && n >= 1 && n <= 65535 {
				s.ProxyPort = n
			}
			_, _ = SaveSettings(s)
		case "8":
			idx := 0
			for i, l := range langs {
				if l == s.Lang {
					idx = i
					break
				}
			}
			s.Lang = langs[(idx+1)%len(langs)]
			_, _ = SaveSettings(s)
		case "9":
			updated, shouldExit, msg := RunSelfUpdate(func(m string) { fmt.Println(m) })
			fmt.Println(msg)
			if updated && shouldExit {
				return 0
			}
		case "0", "q", "Q", "exit":
			return 0
		}
	}
}

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// Target describes a discovered patchable binary.
type Target struct {
	Kind     string `json:"kind"`
	Label    string `json:"label"`
	Path     string `json:"path"`
	Resolved string `json:"resolved"`
}

func isRegularFile(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.Mode().IsRegular()
}

func isDir(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}

func resolvePath(p string) string {
	abs, err := filepath.Abs(p)
	if err != nil {
		abs = p
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return resolved
	}
	return abs
}

func programsDir() string {
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		return filepath.Join(local, "Programs")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "AppData", "Local", "Programs")
}

func addTarget(out *[]Target, seen map[string]struct{}, kind, label, path string) {
	if path == "" || !isRegularFile(path) {
		return
	}
	rp := resolvePath(path)
	key := rp
	if runtime.GOOS == "windows" {
		key = strings.ToLower(rp)
	}
	if _, exists := seen[key]; exists {
		return
	}
	seen[key] = struct{}{}
	*out = append(*out, Target{
		Kind:     kind,
		Label:    label,
		Path:     path,
		Resolved: rp,
	})
}

func findAntigravityDirs(explicit string) []string {
	var cands []string
	if explicit != "" {
		cands = append(cands, explicit)
	}
	if env := os.Getenv("ANTIGRAVITY_HOME"); env != "" {
		cands = append(cands, env)
	}
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		progs := programsDir()
		cands = append(cands,
			filepath.Join(progs, "antigravity"),
			filepath.Join(progs, "Antigravity"),
		)
	case "darwin":
		cands = append(cands,
			"/Applications/Antigravity.app",
			filepath.Join(home, "Applications", "Antigravity.app"),
		)
	default:
		cands = append(cands,
			filepath.Join(home, ".local", "share", "antigravity"),
			filepath.Join(home, ".local", "opt", "antigravity"),
			filepath.Join(home, "antigravity"),
			"/opt/antigravity",
			"/usr/share/antigravity",
			"/usr/lib/antigravity",
		)
	}

	var out []string
	seen := make(map[string]struct{})
	for _, c := range cands {
		if !isDir(c) {
			continue
		}
		rp := resolvePath(c)
		key := rp
		if runtime.GOOS == "windows" {
			key = strings.ToLower(rp)
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, c)
	}
	return out
}

func resourceRoots(base string) []string {
	return []string{
		filepath.Join(base, "resources"),
		filepath.Join(base, "Contents", "Resources"),
	}
}

func sortedLanguageServerFiles(dir string, skipTemp bool) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, "language_server") {
			continue
		}
		if skipTemp && (strings.HasSuffix(name, ".agtmp") || strings.HasSuffix(name, ".agy-tmp")) {
			continue
		}
		full := filepath.Join(dir, name)
		if isRegularFile(full) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

func remoteServerBinRoots(home string) []string {
	if home == "" {
		return nil
	}
	return []string{
		filepath.Join(home, ".antigravity-hub-server", "bin"),
		filepath.Join(home, ".antigravity-server", "bin"),
	}
}

func scanRemoteServerBins(home string, out *[]Target, seen map[string]struct{}) {
	for _, binRoot := range remoteServerBinRoots(home) {
		if !isDir(binRoot) {
			continue
		}
		for _, name := range sortedLanguageServerFiles(binRoot, true) {
			addTarget(out, seen, "language_server", name, filepath.Join(binRoot, name))
		}
		entries, err := os.ReadDir(binRoot)
		if err != nil {
			continue
		}
		var subDirs []string
		for _, e := range entries {
			if e.IsDir() {
				subDirs = append(subDirs, e.Name())
			}
		}
		sort.Strings(subDirs)
		for _, sub := range subDirs {
			verDir := filepath.Join(binRoot, sub)
			for _, name := range sortedLanguageServerFiles(verDir, true) {
				addTarget(out, seen, "language_server", name, filepath.Join(verDir, name))
			}
			extBin := filepath.Join(verDir, "extensions", "antigravity", "bin")
			if isDir(extBin) {
				for _, name := range sortedLanguageServerFiles(extBin, true) {
					addTarget(out, seen, "language_server", name, filepath.Join(extBin, name))
				}
			}
		}
	}
}

// DiscoverTargets locates language_server and agy binaries matching agy_unlock.py.
func DiscoverTargets(antigravityDir, languageServer, agy string) []Target {
	out := []Target{}
	seen := make(map[string]struct{})

	explicitMode := antigravityDir != "" || languageServer != "" || agy != ""
	if languageServer != "" {
		addTarget(&out, seen, "language_server", "language_server", languageServer)
	}
	if agy != "" {
		addTarget(&out, seen, "agy", "agy", agy)
	}
	if explicitMode && antigravityDir == "" {
		return out
	}

	dirs := findAntigravityDirs(antigravityDir)
	for _, base := range dirs {
		if languageServer == "" {
			for _, res := range resourceRoots(base) {
				binDir := filepath.Join(res, "bin")
				if isDir(binDir) {
					for _, name := range []string{"language_server.exe", "language_server"} {
						addTarget(&out, seen, "language_server", name, filepath.Join(binDir, name))
					}
					for _, name := range sortedLanguageServerFiles(binDir, true) {
						addTarget(&out, seen, "language_server", name, filepath.Join(binDir, name))
					}
				}
				extBin := filepath.Join(res, "app", "extensions", "antigravity", "bin")
				if isDir(extBin) {
					for _, name := range sortedLanguageServerFiles(extBin, true) {
						addTarget(&out, seen, "language_server", name, filepath.Join(extBin, name))
					}
				}
			}
		}
		if !explicitMode && agy == "" {
			addTarget(&out, seen, "agy", "agy.exe", filepath.Join(base, "agy.exe"))
			addTarget(&out, seen, "agy", "agy", filepath.Join(base, "agy"))
		}
	}

	if !explicitMode && languageServer == "" && runtime.GOOS == "linux" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			scanRemoteServerBins(home, &out, seen)
		}
	}

	if !explicitMode && agy == "" {
		home, _ := os.UserHomeDir()
		cliCands := []string{
			filepath.Join(home, ".gemini", "bin", "agy.exe"),
			filepath.Join(home, ".gemini", "bin", "agy"),
			filepath.Join(home, ".local", "bin", "agy"),
			filepath.Join(home, "bin", "agy"),
		}
		for _, p := range cliCands {
			addTarget(&out, seen, "agy", filepath.Base(p), p)
		}
		if which, err := exec.LookPath("agy"); err == nil && which != "" {
			ext := strings.ToLower(filepath.Ext(which))
			if ext != ".cmd" && ext != ".bat" && ext != ".ps1" {
				addTarget(&out, seen, "agy", "agy (PATH)", which)
			}
		}
	}

	return out
}

// FindDesktopExe locates the Antigravity desktop executable.
func FindDesktopExe(antigravityDir string) string {
	for _, base := range findAntigravityDirs(antigravityDir) {
		for _, name := range []string{
			"Antigravity.exe",
			"Antigravity",
			"antigravity",
			filepath.Join("Contents", "MacOS", "Antigravity"),
			filepath.Join("Contents", "MacOS", "antigravity"),
		} {
			p := filepath.Join(base, name)
			if isRegularFile(p) {
				return p
			}
		}
	}
	return ""
}

// FindVSCodeExtensions locates installed Antigravity VS Code extension directories.
func FindVSCodeExtensions() []string {
	out := []string{}
	home, err := os.UserHomeDir()
	if err != nil {
		return out
	}
	for _, rootName := range []string{".vscode", ".vscode-insiders", ".vscode-oss"} {
		extRoot := filepath.Join(home, rootName, "extensions")
		entries, err := os.ReadDir(extRoot)
		if err != nil {
			continue
		}
		var names []string
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			low := strings.ToLower(e.Name())
			if strings.HasPrefix(low, "google.antigravity-") || strings.HasPrefix(low, "google.google-antigravity-") {
				names = append(names, e.Name())
			}
		}
		sort.Strings(names)
		for _, n := range names {
			out = append(out, filepath.Join(extRoot, n))
		}
	}
	return out
}

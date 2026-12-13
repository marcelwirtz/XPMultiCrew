package main

import (
	"os"
	"path/filepath"
	"regexp"
	goruntime "runtime"
	"strings"
)

// First-start assistant: finds X-Plane, installs the plugin, sets the
// callsign and a server - so a new buddy is ready in a few minutes.

// OnboardingState is what the assistant starts from.
type OnboardingState struct {
	Needed     bool          `json:"needed"` // show it on start
	XPlanePath string        `json:"xplanePath"`
	Found      []string      `json:"found"` // X-Plane installs found on this machine
	Installed  string        `json:"installed"`
	Newer      bool          `json:"newer"` // the installed plugin is newer than the one this app brings
	Available  string        `json:"available"`
	Callsign   string        `json:"callsign"`
	Servers    []SavedServer `json:"servers"`
	Running    bool          `json:"running"` // X-Plane with the plugin runs right now
}

// xplaneInstallLists: X-Plane writes every install it ran from into these.
func xplaneInstallLists(home, localAppData, goos string) []string {
	out := []string{}
	for _, v := range []string{"12", "11"} {
		name := "x-plane_install_" + v + ".txt"
		switch goos {
		case "windows":
			if localAppData != "" {
				out = append(out, filepath.Join(localAppData, name))
			}
		case "darwin":
			out = append(out, filepath.Join(home, "Library", "Preferences", name))
		default:
			out = append(out, filepath.Join(home, ".x-plane", name))
		}
	}
	return out
}

var reSteamLibrary = regexp.MustCompile(`"path"\s+"([^"]+)"`)

// steamLibraries: Steam's library folders (X-Plane 12 from Steam lives in
// <library>/steamapps/common/X-Plane 12).
func steamLibraries(home, goos string) []string {
	var roots []string
	switch goos {
	case "windows":
		roots = []string{`C:\Program Files (x86)\Steam`, `C:\Program Files\Steam`}
	case "darwin":
		roots = []string{filepath.Join(home, "Library", "Application Support", "Steam")}
	default:
		roots = []string{filepath.Join(home, ".steam", "steam"), filepath.Join(home, ".local", "share", "Steam"),
			filepath.Join(home, ".var", "app", "com.valvesoftware.Steam", ".local", "share", "Steam")}
	}
	libs := append([]string{}, roots...)
	for _, r := range roots {
		if raw, err := os.ReadFile(filepath.Join(r, "steamapps", "libraryfolders.vdf")); err == nil {
			for _, m := range reSteamLibrary.FindAllStringSubmatch(string(raw), -1) {
				libs = append(libs, strings.ReplaceAll(m[1], `\\`, `\`))
			}
		}
	}
	return libs
}

// findXPlaneInstalls lists X-Plane folders on this machine, X-Plane 12
// first, no duplicates, only ones that are really there.
func findXPlaneInstalls(home, localAppData, goos string) []string {
	cands := []string{}
	for _, list := range xplaneInstallLists(home, localAppData, goos) {
		raw, err := os.ReadFile(list)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(raw), "\n") {
			if p := strings.TrimSpace(line); p != "" {
				cands = append(cands, p)
			}
		}
	}
	for _, lib := range steamLibraries(home, goos) {
		cands = append(cands, filepath.Join(lib, "steamapps", "common", "X-Plane 12"))
	}
	if goos == "windows" {
		for _, d := range "CDEFG" {
			cands = append(cands, string(d)+`:\X-Plane 12`)
		}
	} else {
		cands = append(cands, filepath.Join(home, "X-Plane 12"))
	}
	out := []string{}
	seen := map[string]bool{}
	for _, c := range cands {
		c = filepath.Clean(c)
		key := c
		if goos == "windows" {
			key = strings.ToLower(c)
		}
		if seen[key] || !LooksLikeXPlaneRoot(c) {
			continue
		}
		seen[key] = true
		out = append(out, c)
	}
	return out
}

// GetOnboardingState: what the first-start assistant needs.
func (a *App) GetOnboardingState() OnboardingState {
	cfg := loadConfig()
	home, _ := os.UserHomeDir()
	st := OnboardingState{
		Needed:     !cfg.OnboardingDone && cfg.XPlanePath == "",
		XPlanePath: cfg.XPlanePath,
		Found:      findXPlaneInstalls(home, os.Getenv("LOCALAPPDATA"), goruntime.GOOS),
		Available:  AvailablePluginVersion(),
		Callsign:   cfg.Callsign,
		Servers:    a.GetSavedServers(),
		Running:    a.plugin.RunningVersion() != "",
	}
	if st.XPlanePath != "" {
		st.Installed = InstalledPluginVersion(st.XPlanePath)
		st.Newer = st.Installed != "" && st.Installed != st.Available && isNewerVersion(st.Installed, st.Available)
	}
	return st
}

// SetXPlanePath sets the X-Plane folder without the folder dialog (the
// assistant offers the ones it found).
func (a *App) SetXPlanePath(path string) (*ChooseXPlaneResult, error) {
	path = filepath.Clean(strings.TrimSpace(path))
	if err := updateConfig(func(cfg *companionConfig) { cfg.XPlanePath = path }); err != nil {
		return nil, err
	}
	res := &ChooseXPlaneResult{Path: path}
	if !LooksLikeXPlaneRoot(path) {
		res.Warning = "This doesn't look like an X-Plane installation (no Resources/ folder found here) - double check before installing."
	}
	return res, nil
}

// SetCallsign saves just the callsign (keeps the other preferences).
func (a *App) SetCallsign(callsign string) (PluginPrefs, error) {
	p := a.GetPrefs()
	return a.SetPrefs(callsign, p.ShowLabels, p.EnvSync, p.RightSeat, p.DirectP2P, p.DebugLog)
}

// GetUILanguage returns the interface language: "en" or "de".
func (a *App) GetUILanguage() string {
	if loadConfig().UILanguage == "de" {
		return "de"
	}
	return "en"
}

// SetUILanguage saves the interface language ("en" or "de").
func (a *App) SetUILanguage(lang string) error {
	if lang != "de" {
		lang = "en"
	}
	return updateConfig(func(cfg *companionConfig) { cfg.UILanguage = lang })
}

// FinishOnboarding remembers that the assistant ran.
func (a *App) FinishOnboarding() error {
	return updateConfig(func(cfg *companionConfig) { cfg.OnboardingDone = true })
}

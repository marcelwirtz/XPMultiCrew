package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// ChooseXPlaneResult is what ChooseXPlanePath returns to the frontend.
type ChooseXPlaneResult struct {
	Path    string `json:"path"`
	Warning string `json:"warning,omitempty"`
}

// statusEvent is what "status" events carry to the frontend (see
// frontend/src/main.js's runtime.EventsOn("status", ...)). Replaces the old
// HTTP-server version's polling GET /api/status.
type statusEvent struct {
	Formation              string             `json:"formation"`
	FormationCode          string             `json:"formationCode"`
	SharedCockpit          string             `json:"sharedCockpit"`
	SharedCockpitCode      string             `json:"sharedCockpitCode"`
	SharedCockpitOwnership map[string]string  `json:"sharedCockpitOwnership"`
	Peers                  []FormationPeer    `json:"peers"`
	LinkQuality            LinkQuality        `json:"linkQuality"`
	SharedCockpitMismatch  string             `json:"sharedCockpitMismatch"`
	SimReady               bool               `json:"simReady"`
	RunningVersion         string             `json:"runningVersion"`
	CslStatus              string             `json:"cslStatus"`
	OwnIcao                string             `json:"ownIcao"`
	TcasStatus             string             `json:"tcasStatus"`
	Learn                  LearnStatus        `json:"learn"`
	AirspaceAlert          *AirspaceAlert     `json:"airspaceAlert,omitempty"`
	SharedRoute            *SharedRoute       `json:"sharedRoute,omitempty"`
	Wind                   []WindLayer        `json:"wind"`
	ChecklistRemote        string             `json:"checklistRemote"`
	WatchValues            map[string]float64 `json:"watchValues"`
	ScDesync               *ScDesync          `json:"scDesync,omitempty"`
	SelfPos                *MapPosition       `json:"selfPos"`
	PeerPos                []MapPosition      `json:"peerPos"`
	LandingsVersion        int                `json:"landingsVersion"` // Landings page refetches when it changes
	TaxiGuide              *TaxiGuideStatus   `json:"taxiGuide"`
	AcfPerf                *AcfPerf           `json:"acfPerf"`
	ApproachCoach          *bool              `json:"approachCoach"` // nil = plugin hasn't said (not running / too old)
	Recording              *RecordingInfo     `json:"recording,omitempty"`
	FlightsVersion         int                `json:"flightsVersion"` // a flight was saved
	Perf                   *PluginPerf        `json:"perf,omitempty"`
}

// App is bound to the frontend via wails.Run's Bind option - every exported
// method becomes an async JS function in frontend/wailsjs/go/main/App.js.
type App struct {
	ctx    context.Context
	plugin *PluginClient

	// Session-persistence bookkeeping (see maybePersistFormation/
	// maybePersistSharedCockpit/maybeAutoRejoin) - guarded by mu since
	// pollStatus's goroutine and the Create/Join/Start/Disconnect methods
	// (called from the Wails/JS bridge) can race on these.
	mu                         sync.Mutex
	lastFormationServer        string // set by CreateSession/JoinSession
	lastFormationIsSpectator   bool
	lastSharedCockpitServer    string // set by StartSharedCockpit
	lastSharedCockpitRole      string
	persistedFormationCode     string // cache of what's currently on disk, to skip redundant writes
	persistedSharedCockpitCode string
	autoRejoinAttempted        bool

	windowReady bool // set once OnDomReady restored the position, guarded by mu

	// The mini map (minimap.go), guarded by miniMu.
	miniMu     sync.Mutex
	miniActive bool
	miniArea   screenRect
	miniScale  float64
	miniLeftAt time.Time

	landings       landingBook
	recMu          sync.Mutex
	sightsMu       sync.Mutex // sights.json (sightcollection.go)
	recorder       flightRecorder
	flights        flightIndex
	flightsVersion int // guarded by recMu
}

func NewApp() *App {
	return &App{plugin: NewPluginClient()}
}

// startup is called once the native window/webview is ready. It starts
// talking to the X-Plane plugin's control listener (see plugin_client.go)
// and pushes every status change to the frontend as a "status" event,
// instead of the frontend polling an HTTP endpoint.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	go a.plugin.ListenForStatus()
	go a.pollStatus()
}

// pollStatus periodically asks the plugin for its current status (in case
// it started after us, or a push was lost) and emits whatever PluginClient
// currently holds as a "status" event every tick, so the frontend doesn't
// need its own polling loop at all.
func (a *App) pollStatus() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		_ = a.plugin.Send("GET_STATUS")
		formation, sharedCockpit := a.plugin.Status()
		formationCode, sharedCockpitCode := a.plugin.Codes()

		a.maybePersistFormation(formation, formationCode)
		a.maybePersistSharedCockpit(sharedCockpit, sharedCockpitCode)
		if a.plugin.SimReady() {
			a.maybeAutoRejoin()
		}
		a.maybeSyncPrefs()
		a.trackWindow()

		selfPos, peerPos := a.plugin.Positions()
		a.processLandings()
		recording := a.recordFlight(selfPos, peerPos)
		a.recMu.Lock()
		flightsVersion := a.flightsVersion
		a.recMu.Unlock()
		checklistRemote, watchValues, scDesync := a.plugin.ChecklistState()
		runtime.EventsEmit(a.ctx, "status", statusEvent{
			Formation:              formation,
			FormationCode:          formationCode,
			SharedCockpit:          sharedCockpit,
			SharedCockpitCode:      sharedCockpitCode,
			SharedCockpitOwnership: a.plugin.SharedCockpitOwnership(),
			Peers:                  a.plugin.FormationPeers(),
			LinkQuality:            a.plugin.LinkQuality(),
			SharedCockpitMismatch:  a.plugin.SharedCockpitAircraftMismatch(),
			SimReady:               a.plugin.SimReady(),
			RunningVersion:         a.plugin.RunningVersion(),
			CslStatus:              a.plugin.CslStatus(),
			OwnIcao:                a.plugin.OwnIcao(),
			TcasStatus:             a.plugin.TcasStatus(),
			Learn:                  a.describedLearnStatus(),
			AirspaceAlert:          a.airspaceAlertFor(selfPos),
			SharedRoute:            a.plugin.SharedRoute(),
			Wind:                   a.plugin.Wind(),
			ChecklistRemote:        checklistRemote,
			WatchValues:            watchValues,
			ScDesync:               scDesync,
			SelfPos:                selfPos,
			PeerPos:                peerPos,
			LandingsVersion:        a.landings.currentVersion(),
			TaxiGuide:              a.plugin.TaxiGuide(),
			AcfPerf:                a.plugin.AcfPerf(),
			ApproachCoach:          a.plugin.ApproachCoach(),
			Recording:              recording,
			FlightsVersion:         flightsVersion,
			Perf:                   a.plugin.Perf(),
		})
	}
}

// maybeSyncPrefs re-sends the saved settings whenever the plugin reports
// different ones (it forgets them on an X-Plane restart, and starts with
// its own defaults). Only once the plugin has been seen at all.
func (a *App) maybeSyncPrefs() {
	current := a.plugin.PrefsEncoded()
	if current == "" {
		return
	}
	wanted := loadConfig().pluginPrefs().encode()
	if current != wanted {
		_ = a.plugin.Send("SET_PREFS " + wanted)
	}
}

// GetPrefs returns the saved callsign/label/time-&-weather settings.
func (a *App) GetPrefs() PluginPrefs {
	return loadConfig().pluginPrefs()
}

// SetPrefs saves the settings and pushes them to the plugin right away.
// The callsign is upper-cased and cut to what the wire format carries
// (8 characters of A-Z, 0-9 and '-').
func (a *App) SetPrefs(callsign string, showLabels, envSync, rightSeat, directP2P, debugLog bool) (PluginPrefs, error) {
	callsign = sanitizeCallsign(callsign)
	var prefs PluginPrefs
	if err := updateConfig(func(cfg *companionConfig) {
		cfg.Callsign = callsign
		cfg.ShowLabels = &showLabels
		cfg.EnvSync = &envSync
		cfg.RightSeat = &rightSeat
		cfg.DirectP2P = &directP2P
		cfg.DebugLog = debugLog
		prefs = cfg.pluginPrefs()
	}); err != nil {
		return PluginPrefs{}, err
	}
	_ = a.plugin.Send("SET_PREFS " + prefs.encode())
	return prefs, nil
}

func sanitizeCallsign(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(strings.TrimSpace(s)) {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
			if b.Len() == 8 {
				break
			}
		}
	}
	return b.String()
}

// isIdleStatus mirrors frontend/src/main.js's isIdle() - the plugin's
// exact idle-state strings (control_listener.h's formation_status_/
// shared_cockpit_status_ defaults, and DISCONNECT_*'s reset) - anything
// else means a session is active or in progress.
func isIdleStatus(status string) bool {
	if status == "not connected" || status == "not started" {
		return true
	}
	return strings.Contains(strings.ToLower(status), "plugin not seen yet")
}

// maybePersistFormation saves the current Formation session (server +
// code) to disk once it's actually active, so a future SIM_READY (see
// maybeAutoRejoin) can rejoin it automatically. Cheap to call every
// pollStatus tick: a no-op once the current code is already the one on
// disk, so an active session doesn't rewrite config.json every second.
func (a *App) maybePersistFormation(status, code string) {
	if isIdleStatus(status) || code == "" {
		return
	}
	a.mu.Lock()
	server := a.lastFormationServer
	isSpectator := a.lastFormationIsSpectator
	alreadySaved := a.persistedFormationCode == code
	if !alreadySaved {
		a.persistedFormationCode = code
	}
	a.mu.Unlock()
	if alreadySaved || server == "" {
		return
	}
	_ = persistLastFormation(&PersistedSession{Server: server, Code: code, IsSpectator: isSpectator})
}

// maybePersistSharedCockpit is maybePersistFormation's Shared Cockpit
// equivalent - see PersistedSession.Role's comment for why a MASTER
// session is still recorded here even though maybeAutoRejoin never acts
// on one.
func (a *App) maybePersistSharedCockpit(status, code string) {
	if isIdleStatus(status) || code == "" {
		return
	}
	a.mu.Lock()
	server := a.lastSharedCockpitServer
	role := a.lastSharedCockpitRole
	alreadySaved := a.persistedSharedCockpitCode == code
	if !alreadySaved {
		a.persistedSharedCockpitCode = code
	}
	a.mu.Unlock()
	if alreadySaved || server == "" {
		return
	}
	_ = persistLastSharedCockpit(&PersistedSession{Server: server, Code: code, Role: role})
}

// maybeAutoRejoin fires once per app launch, the first time SIM_READY
// becomes true, and re-sends whatever Create/Join/Start click the user
// would otherwise have to make by hand - see PersistedSession's comment
// for why this only ever acts on Formation and a persisted Shared-
// Cockpit-CLIENT session, never a persisted MASTER one. Harmless if the
// remembered session no longer exists server-side (120s clientTimeout,
// see server/session.go's clientTimeout): JOIN_SESSION/
// START_SHARED_COCKPIT just come back with an ordinary "no such session"
// error, the same as a stale manual attempt would - this doesn't loop or
// retry beyond that (the plugin's own ReconnectGate takes over from here
// exactly as it would for a manually-triggered Join/Start).
func (a *App) maybeAutoRejoin() {
	a.mu.Lock()
	if a.autoRejoinAttempted {
		a.mu.Unlock()
		return
	}
	a.autoRejoinAttempted = true
	a.mu.Unlock()

	cfg := loadConfig()
	if cfg.LastFormation != nil {
		a.mu.Lock()
		a.lastFormationServer = cfg.LastFormation.Server
		a.lastFormationIsSpectator = cfg.LastFormation.IsSpectator
		a.persistedFormationCode = cfg.LastFormation.Code
		a.mu.Unlock()
		cmd := "JOIN_SESSION " + cfg.LastFormation.Server + " " + cfg.LastFormation.Code
		if cfg.LastFormation.IsSpectator {
			cmd += " SPECTATOR"
		}
		_ = a.plugin.Send(cmd)
	}
	if cfg.LastSharedCockpit != nil && cfg.LastSharedCockpit.Role == "CLIENT" {
		a.mu.Lock()
		a.lastSharedCockpitServer = cfg.LastSharedCockpit.Server
		a.lastSharedCockpitRole = "CLIENT"
		a.persistedSharedCockpitCode = cfg.LastSharedCockpit.Code
		a.mu.Unlock()
		_ = a.plugin.Send("START_SHARED_COCKPIT CLIENT " + cfg.LastSharedCockpit.Server + " " +
			cfg.LastSharedCockpit.Code)
	}
}

// CreateSession asks the plugin to open a new Formation/rendezvous session
// on the given server. `asSpectator` - see control_listener.h's
// CREATE_SESSION SPECTATOR token - watches the session without
// broadcasting this side's own aircraft. Bound to the frontend's "Create
// Session" button.
func (a *App) CreateSession(server string, asSpectator bool) error {
	server = strings.TrimSpace(server)
	if server == "" {
		return errors.New("server address is required")
	}
	a.mu.Lock()
	a.lastFormationServer = server
	a.lastFormationIsSpectator = asSpectator
	a.mu.Unlock()
	cmd := "CREATE_SESSION " + server
	if asSpectator {
		cmd += " SPECTATOR"
	}
	return a.plugin.Send(cmd)
}

// JoinSession asks the plugin to join an existing Formation/rendezvous
// session. `asSpectator` - see CreateSession's comment. Bound to the
// frontend's "Join Session" button.
func (a *App) JoinSession(server, code string, asSpectator bool) error {
	server = strings.TrimSpace(server)
	code = strings.TrimSpace(code)
	if server == "" || code == "" {
		return errors.New("server address and session code are required")
	}
	a.mu.Lock()
	a.lastFormationServer = server
	a.lastFormationIsSpectator = asSpectator
	a.mu.Unlock()
	cmd := "JOIN_SESSION " + server + " " + code
	if asSpectator {
		cmd += " SPECTATOR"
	}
	return a.plugin.Send(cmd)
}

// StartSharedCockpit asks the plugin to start Shared Cockpit with the given
// role (MASTER/CLIENT), using the same rendezvous-server session-code flow
// as Formation's CreateSession/JoinSession (see control_listener.h's
// protocol comment) - this is what makes it work over the internet, not
// just LAN with manually-typed peer addresses. MASTER can leave code blank
// (the plugin creates a new session and reports the code back via
// status); CLIENT must supply one. Bound to the frontend's "Start Shared
// Cockpit" button.
func (a *App) StartSharedCockpit(role, server, code string) error {
	server = strings.TrimSpace(server)
	code = strings.TrimSpace(code)
	if server == "" {
		return errors.New("server address is required")
	}
	if role != "MASTER" {
		role = "CLIENT"
		if code == "" {
			return errors.New("session code is required to join as CLIENT")
		}
	}
	a.mu.Lock()
	a.lastSharedCockpitServer = server
	a.lastSharedCockpitRole = role
	a.mu.Unlock()
	return a.plugin.Send("START_SHARED_COCKPIT " + role + " " + server + " " + code)
}

// ClaimOwnership asks the plugin to immediately take over a Shared Cockpit
// "systems" dataref category (engine/avionics/systems) for this side - see
// control_listener.h's CLAIM_OWNERSHIP and
// shared_cockpit/ownership_tracker.h's claim-and-tell model (no
// permission step - the peer yields as soon as the claim arrives). Bound
// to the frontend's ownership buttons. Unlike StartSharedCockpit's role
// validation, an unrecognized category is the plugin's problem to ignore
// (see ControlListener::HandleLine), not this method's - the frontend
// only ever sends the three fixed category names its buttons carry.
func (a *App) ClaimOwnership(category string) error {
	return a.plugin.Send("CLAIM_OWNERSHIP " + strings.TrimSpace(category))
}

// ReloadCsl asks the plugin to re-scan its CSL model folders without an
// X-Plane restart - see control_listener.h's RELOAD_CSL. Bound to the
// frontend's "Reload CSL" button in the Multiplayer panel; the result
// comes back asynchronously as CSL_STATUS.
func (a *App) ReloadCsl() error {
	return a.plugin.Send("RELOAD_CSL")
}

// SyncEnv asks the plugin to take over the session host's time & weather
// once more - see control_listener.h's SYNC_ENV. A follower only does that
// on its own right after joining.
func (a *App) SyncEnv() error {
	return a.plugin.Send("SYNC_ENV")
}

// DisconnectFormation asks the plugin to leave its current Formation
// session (if any) and stop auto-reconnecting - see control_listener.h's
// DISCONNECT_FORMATION and RendezvousClient::on_disconnected's comment.
// Bound to the frontend's "Disconnect" button in the Formation panel.
func (a *App) DisconnectFormation() error {
	a.mu.Lock()
	a.persistedFormationCode = ""
	a.mu.Unlock()
	// An explicit Disconnect means the user does NOT want this resumed on
	// the next launch - clear it rather than leaving maybeAutoRejoin to
	// rejoin a session they just deliberately left.
	_ = persistLastFormation(nil)
	return a.plugin.Send("DISCONNECT_FORMATION")
}

// DisconnectSharedCockpit is DisconnectFormation's Shared Cockpit
// equivalent. Bound to the frontend's "Disconnect" button in the Shared
// Cockpit panel.
func (a *App) DisconnectSharedCockpit() error {
	a.mu.Lock()
	a.persistedSharedCockpitCode = ""
	a.mu.Unlock()
	_ = persistLastSharedCockpit(nil)
	return a.plugin.Send("DISCONNECT_SHARED_COCKPIT")
}

// GetSavedServers returns the address book - previously-saved rendezvous
// server addresses (see config.go's SavedServer) - so reconnecting to a
// server used before doesn't mean retyping it. Never nil, so it marshals
// to JSON `[]` rather than `null`.
func (a *App) GetSavedServers() []SavedServer {
	servers := loadConfig().SavedServers
	if servers == nil {
		servers = []SavedServer{}
	}
	return servers
}

// SaveServer adds a server to the address book, or updates its address if
// a saved entry with the same label already exists (label is the dedup
// key - saving under a label you've already used just updates that
// entry's address rather than creating a duplicate). Bound to the
// frontend's "save this address" action.
func (a *App) SaveServer(label, hostPort string) error {
	label = strings.TrimSpace(label)
	hostPort = strings.TrimSpace(hostPort)
	if label == "" || hostPort == "" {
		return errors.New("a label and a server address are both required")
	}
	return updateConfig(func(cfg *companionConfig) {
		for i, s := range cfg.SavedServers {
			if s.Label == label {
				cfg.SavedServers[i].HostPort = hostPort
				return
			}
		}
		cfg.SavedServers = append(cfg.SavedServers, SavedServer{Label: label, HostPort: hostPort})
	})
}

// DeleteSavedServer removes a server from the address book by label. A
// no-op (not an error) if no saved server has that label - deleting
// something already gone isn't a failure. Bound to the frontend's address
// book entries' delete action.
func (a *App) DeleteSavedServer(label string) error {
	return updateConfig(func(cfg *companionConfig) {
		for i, s := range cfg.SavedServers {
			if s.Label == label {
				cfg.SavedServers = append(cfg.SavedServers[:i], cfg.SavedServers[i+1:]...)
				return
			}
		}
	})
}

// GetRecentLogLines returns the plugin's own new lines from X-Plane's
// Log.txt since sinceOffset (see diagnostics.go's GetRecentLogLines) -
// bound to the frontend's Diagnostics panel, polled every second the same
// way pollStatus() already polls plugin status.
func (a *App) GetRecentLogLines(sinceOffset int64) (LogLinesResult, error) {
	return GetRecentLogLines(loadConfig().XPlanePath, sinceOffset)
}

// GetXPlanePath returns the previously chosen X-Plane installation path,
// or "" if none has been chosen yet. Called by the frontend on load to
// prefill the Setup panel.
func (a *App) GetXPlanePath() string {
	return loadConfig().XPlanePath
}

// ChooseXPlanePath opens a native folder picker for the user to select
// their X-Plane installation, and remembers the choice (see config.go) so
// it only has to be done once. Returns nil (no error) if the user
// cancelled the dialog - that's not a failure, just nothing to do.
func (a *App) ChooseXPlanePath() (*ChooseXPlaneResult, error) {
	path, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select your X-Plane 12 installation folder",
	})
	if err != nil {
		return nil, err
	}
	if path == "" {
		return nil, nil
	}

	if err := updateConfig(func(cfg *companionConfig) { cfg.XPlanePath = path }); err != nil {
		return nil, err
	}

	result := &ChooseXPlaneResult{Path: path}
	if !LooksLikeXPlaneRoot(path) {
		result.Warning = "This doesn't look like an X-Plane installation (no Resources/ folder found here) - double check before installing."
	}
	return result, nil
}

// InstallPlugin copies the plugin embedded in this companion binary (see
// plugin_install.go) into the previously chosen X-Plane installation's
// Resources/plugins/ folder. Bound to the frontend's "Install/Update
// Plugin" button.
func (a *App) InstallPlugin() error {
	path := loadConfig().XPlanePath
	if path == "" {
		return errors.New("choose your X-Plane folder first")
	}
	return InstallPlugin(path)
}

// GetDuplicatePluginInstalls clears leftovers of earlier installs (see
// CleanupStaleInstalls) and then lists every other copy of the plugin in
// the chosen X-Plane's plugins/ folder - X-Plane loads only one of them,
// possibly not the real install. Empty when everything is in order.
func (a *App) GetDuplicatePluginInstalls() []string {
	path := loadConfig().XPlanePath
	if path == "" {
		return nil
	}
	CleanupStaleInstalls(path)
	return DuplicatePluginInstalls(path)
}

// GetAvailablePluginVersion returns the version of the plugin embedded in
// this companion build - i.e. what Install/Update Plugin would give you.
func (a *App) GetAvailablePluginVersion() string {
	return AvailablePluginVersion()
}

// CheckForUpdate asks GitHub for the latest companion app release and
// compares it against this build's own version (see updater.go's
// CheckForUpdate) - called by the frontend on load and every 6 hours, not
// on the 1s status-poll ticker (an API call that often would be wasteful
// and eat into GitHub's unauthenticated rate limit; updater.go falls back
// to the release page when the API refuses anyway). Returns nil (no error)
// if already up to date or this is a local dev build.
func (a *App) CheckForUpdate() (*UpdateInfo, error) {
	return CheckForUpdate()
}

// ApplyUpdate downloads, verifies and applies the latest release (see
// updater.go's applyUpdate), then relaunches the freshly-updated
// executable as a new, detached process and quits this one - bound to
// the frontend's "Update & Restart" button. The relaunch is what
// actually starts running the new code: applyUpdate only swaps the file
// on disk out from under this still-running (old-code) process, it
// doesn't change what's already loaded into memory.
func (a *App) ApplyUpdate() error {
	// Resolved BEFORE applying: on Linux os.Executable() reads
	// /proc/self/exe, which after selfupdate's swap points at the old,
	// renamed-and-deleted ".xpmulticrew-companion.old" file - relaunching
	// that path fails, so the app used to just close after an update and
	// never come back.
	exe, exeErr := os.Executable()
	if exeErr == nil {
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
	}

	if err := applyUpdate(); err != nil {
		return err
	}

	if exeErr != nil {
		return fmt.Errorf("update installed, but restarting failed - please start XPMultiCrew again: %w", exeErr)
	}
	if err := exec.Command(exe).Start(); err != nil {
		return fmt.Errorf("update installed, but restarting failed - please start XPMultiCrew again: %w", err)
	}
	runtime.Quit(a.ctx)
	return nil
}

// GetInstalledPluginVersion returns the version of whatever plugin is
// currently on disk in the chosen X-Plane installation, or "" if no
// X-Plane folder has been chosen yet or nothing is installed there.
// Works without X-Plane running - reads version.txt straight off disk.
func (a *App) GetInstalledPluginVersion() string {
	path := loadConfig().XPlanePath
	if path == "" {
		return ""
	}
	return InstalledPluginVersion(path)
}

// ListProfiles returns every Shared Cockpit profile found (yours and the
// ones bundled with the installed plugin) - bound to the Profiles page.
func (a *App) ListProfiles() ([]ProfileInfo, error) {
	root := loadConfig().XPlanePath
	if root == "" {
		return nil, errors.New("choose your X-Plane folder first (Setup)")
	}
	return listProfiles(root), nil
}

// LoadProfile opens a profile for editing: your override if there is one,
// else the bundled default, else an empty new profile.
func (a *App) LoadProfile(icao string) (ProfileData, error) {
	root := loadConfig().XPlanePath
	if root == "" {
		return ProfileData{}, errors.New("choose your X-Plane folder first (Setup)")
	}
	return loadProfile(root, icao)
}

// SaveProfile writes your override for this aircraft type. Takes effect
// the next time Shared Cockpit is started.
func (a *App) SaveProfile(icao string, entries []ProfileEntry) (ProfileData, error) {
	root := loadConfig().XPlanePath
	if root == "" {
		return ProfileData{}, errors.New("choose your X-Plane folder first (Setup)")
	}
	return saveProfile(root, icao, entries)
}

// DeleteUserProfile removes your override, falling back to the bundled
// profile (if any).
func (a *App) DeleteUserProfile(icao string) error {
	root := loadConfig().XPlanePath
	if root == "" {
		return errors.New("choose your X-Plane folder first (Setup)")
	}
	return deleteUserProfile(root, icao)
}

// GetAirports returns airports and runways from the chosen X-Plane
// installation for the map page (see airports.go). The first call parses
// apt.dat (a few seconds), later ones hit the cache.
func (a *App) GetAirports() (AirportData, error) {
	root := loadConfig().XPlanePath
	if root == "" {
		return AirportData{}, errors.New("choose your X-Plane folder first (Setup)")
	}
	return loadAirports(root)
}

// describedLearnStatus adds DataRefs.txt descriptions and a suggested
// category to what the plugin learned.
func (a *App) describedLearnStatus() LearnStatus {
	status := a.plugin.Learn()
	root := loadConfig().XPlanePath
	for i := range status.Changes {
		info := describeDataref(root, status.Changes[i].Name)
		if status.Changes[i].Kind == "command" {
			info = describeCommand(root, status.Changes[i].Name)
		}
		status.Changes[i].Description = info.Description
		status.Changes[i].Category = info.Category
	}
	return status
}

// StartLearn asks the plugin to start "learn from the cockpit" (see
// control_listener.h's LEARN_START).
func (a *App) StartLearn() error {
	return a.plugin.Send("LEARN_START")
}

// StopLearn ends it; the learned list stays until the next start.
func (a *App) StopLearn() error {
	return a.plugin.Send("LEARN_STOP")
}

// SearchDatarefs finds writable X-Plane datarefs by name or description for
// the profile editor's suggestions.
func (a *App) SearchDatarefs(query string) []DatarefInfo {
	root := loadConfig().XPlanePath
	if root == "" {
		return []DatarefInfo{}
	}
	return searchDatarefs(root, query, 20)
}

// --- Map: VFR data, airspace warnings, route planning (navdata.go, routes.go) ---

var navLoading sync.Mutex // held while a background loadNav runs

// GetNavData returns VFR reporting points, VORs and NDBs from the chosen
// X-Plane installation.
func (a *App) GetNavData() (NavData, error) {
	root := loadConfig().XPlanePath
	if root == "" {
		return NavData{}, errors.New("choose your X-Plane folder first (Setup)")
	}
	c, err := loadNav(root)
	if err != nil {
		return NavData{}, err
	}
	return NavData{Points: c.points}, nil
}

// GetAirspaces returns the airspaces overlapping the visible map area.
func (a *App) GetAirspaces(minLon, minLat, maxLon, maxLat float64) ([]Airspace, error) {
	root := loadConfig().XPlanePath
	if root == "" {
		return []Airspace{}, nil
	}
	c, err := loadNav(root)
	if err != nil {
		return []Airspace{}, err
	}
	return airspacesInBox(c.airspaces, minLon, minLat, maxLon, maxLat, 3000), nil
}

// AirportInfo is the map's airport popup.
type AirportInfo struct {
	Ident  string        `json:"ident"`
	Detail AirportDetail `json:"detail"`
	Vrps   []NavPoint    `json:"vrps"`
}

// GetAirportInfo returns elevation, runways, frequencies and the VFR
// reporting points belonging to an airport.
func (a *App) GetAirportInfo(ident string) (AirportInfo, error) {
	root := loadConfig().XPlanePath
	if root == "" {
		return AirportInfo{}, errors.New("choose your X-Plane folder first (Setup)")
	}
	data, err := loadAirports(root)
	if err != nil {
		return AirportInfo{}, err
	}
	info := AirportInfo{Ident: ident, Detail: data.Details[ident], Vrps: []NavPoint{}}
	if c, err := loadNav(root); err == nil {
		for _, p := range c.points {
			if p.Kind == "VRP" && p.Airport == ident {
				info.Vrps = append(info.Vrps, p)
			}
		}
	}
	return info, nil
}

// airspaceAlertFor computes the map's airspace warning for the latest own
// position. Nav data is loaded in the background the first time a
// position arrives, so warnings work without opening the map first.
func (a *App) airspaceAlertFor(self *MapPosition) *AirspaceAlert {
	if self == nil {
		return nil
	}
	root := loadConfig().XPlanePath
	if root == "" {
		return nil
	}
	navMu.Lock()
	c := navState
	navMu.Unlock()
	if c == nil {
		if navLoading.TryLock() {
			go func() {
				defer navLoading.Unlock()
				_, _ = loadNav(root)
			}()
		}
		return nil
	}
	alert := airspaceAlert(c.airspaces, self.Lat, self.Lon, self.AltFt, self.Heading, self.GroundspeedKt, 120)
	return &alert
}

// ExportFms writes the route as an X-Plane .fms flight plan into
// <X-Plane>/Output/FMS plans, where the G1000/GNS/FMS load it from.
// Returns the file name.
func (a *App) ExportFms(route PlannedRoute) (string, error) {
	root := loadConfig().XPlanePath
	if root == "" {
		return "", errors.New("choose your X-Plane folder first (Setup)")
	}
	return exportFms(root, route)
}

// ShareRoute sends the route to everyone in the Multiplayer session.
func (a *App) ShareRoute(route PlannedRoute) error {
	payload, err := encodeRoute(route)
	if err != nil {
		return err
	}
	return a.plugin.Send("ROUTE_SHARE " + payload)
}

// ClearSharedRoute stops sharing / removes it for everyone.
func (a *App) ClearSharedRoute() error {
	return a.plugin.Send("ROUTE_CLEAR")
}

// ImportFms lets the user pick an X-Plane .fms flight plan (default folder:
// <X-Plane>/Output/FMS plans) and returns it as a planner route. Returns
// nil without an error if the dialog was cancelled.
func (a *App) ImportFms() (*PlannedRoute, error) {
	dir := ""
	if root := loadConfig().XPlanePath; root != "" {
		dir = filepath.Join(root, "Output", "FMS plans")
	}
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            "Import an X-Plane flight plan",
		DefaultDirectory: dir,
		Filters:          []runtime.FileFilter{{DisplayName: "X-Plane flight plans (*.fms)", Pattern: "*.fms"}},
	})
	if err != nil || path == "" {
		return nil, err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	route, err := parseFms(string(raw), name)
	if err != nil {
		return nil, err
	}
	return &route, nil
}

// PlanAutoRoute plans a VFR route between two airports around restricted
// and (optionally) controlled airspace - see autoroute.go.
func (a *App) PlanAutoRoute(req AutoRouteRequest) (AutoRouteResult, error) {
	root := loadConfig().XPlanePath
	if root == "" {
		return AutoRouteResult{}, errors.New("choose your X-Plane folder first (Setup)")
	}
	airports, err := loadAirports(root)
	if err != nil {
		return AutoRouteResult{}, err
	}
	nav, err := loadNav(root)
	if err != nil {
		return AutoRouteResult{}, err
	}
	return autoRoute(root, airports, nav, req)
}

// SuggestDestinations returns "where to tonight?" ideas - see
// destinations.go. Airports from recorded flights count as visited.
func (a *App) SuggestDestinations(req DestinationRequest) (DestinationIdeas, error) {
	root := loadConfig().XPlanePath
	if root == "" {
		return DestinationIdeas{}, errors.New("choose your X-Plane folder first (Setup)")
	}
	airports, err := loadAirports(root)
	if err != nil {
		return DestinationIdeas{}, err
	}
	visited := map[string]bool{}
	if flights, err := a.flights.list(); err == nil {
		for _, f := range flights {
			for _, id := range []string{f.Departure, f.Arrival} {
				if id != "" {
					visited[id] = true
				}
			}
		}
	}
	return destinationIdeas(root, airports, visited, req)
}

// GetRouteSights returns well-known sights near a route - see sights.go.
func (a *App) GetRouteSights(route PlannedRoute) ([]Sight, error) {
	return routeSights(route)
}

// GetRouteBriefing returns the weather along a route - see weather.go.
func (a *App) GetRouteBriefing(route PlannedRoute) (RouteBriefing, error) {
	root := loadConfig().XPlanePath
	if root == "" {
		return RouteBriefing{}, errors.New("choose your X-Plane folder first (Setup)")
	}
	airports, err := loadAirports(root)
	if err != nil {
		return RouteBriefing{}, err
	}
	return routeBriefing(root, airports, route)
}

// --- Shared Cockpit: checklists, desync, resync (checklists.go) ---

// LoadChecklists returns the checklists for an aircraft type (yours, else
// the bundled ones).
func (a *App) LoadChecklists(icao string) (ChecklistFile, error) {
	root := loadConfig().XPlanePath
	if root == "" {
		return ChecklistFile{}, errors.New("choose your X-Plane folder first (Setup)")
	}
	return loadChecklists(root, icao)
}

// SaveChecklists validates and writes your own checklist file.
func (a *App) SaveChecklists(icao, text string) (ChecklistFile, error) {
	root := loadConfig().XPlanePath
	if root == "" {
		return ChecklistFile{}, errors.New("choose your X-Plane folder first (Setup)")
	}
	return saveChecklists(root, icao, text)
}

// DeleteUserChecklists removes your own copy (the bundled one applies again).
func (a *App) DeleteUserChecklists(icao string) error {
	root := loadConfig().XPlanePath
	if root == "" {
		return errors.New("choose your X-Plane folder first (Setup)")
	}
	return deleteUserChecklists(root, icao)
}

// SetChecklistWatch tells the plugin which dataref values the open
// checklist needs (WATCH) - they come back as watchValues in the status.
func (a *App) SetChecklistWatch(keys []string) error {
	clean := make([]string, 0, len(keys))
	for _, k := range keys {
		if k != "" && !strings.ContainsAny(k, " ;\n") {
			clean = append(clean, k)
		}
	}
	return a.plugin.Send("WATCH " + strings.Join(clean, ";"))
}

// ShareChecklistState sends the shared checklist state to the co-pilot.
func (a *App) ShareChecklistState(payload string) error {
	if payload == "" || strings.ContainsAny(payload, " \n") || len(payload) > 2000 {
		return errors.New("invalid checklist state")
	}
	return a.plugin.Send("CHECKLIST_SYNC " + payload)
}

// ScResync makes both sides re-send the values they own (SC_RESYNC).
func (a *App) ScResync() error {
	return a.plugin.Send("SC_RESYNC")
}

// TerrainProfile is the ground along a route for the map's live profile.
type TerrainProfile struct {
	Profile [][2]float64 `json:"profile"` // [along NM, highest ground within 1 NM, ft]
	Source  string       `json:"source"`
}

// GetRouteTerrain samples the ground along the route (terrain.go): from
// X-Plane's own scenery, open-meteo.com where none is installed.
func (a *App) GetRouteTerrain(route PlannedRoute) (TerrainProfile, error) {
	if len(route.Waypoints) < 2 {
		return TerrainProfile{}, errors.New("plan a route first")
	}
	rt, err := routeTerrain(loadConfig().XPlanePath, route.Waypoints, 0)
	if err != nil {
		return TerrainProfile{}, err
	}
	return TerrainProfile{Profile: rt.Profile, Source: rt.Source}, nil
}

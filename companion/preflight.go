package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Evening check: everything that tends to go wrong before flying together,
// checked in one go - X-Plane folder, installed vs running plugin, CSL
// models, the rendezvous servers, and (once connected) the buddy's plugin
// and the link. Each item says what to do about it.

// ownPacketProtocol mirrors netcore's kAircraftStateProtocolVersion (a test
// keeps the two in step).
const ownPacketProtocol = 3

// rendezvousClientVersion mirrors server/protocol.go's ProtocolVersion.
const rendezvousClientVersion = 3

// CheckItem is one line of the check.
type CheckItem struct {
	ID     string `json:"id"`
	Status string `json:"status"` // ok, warn, fail, info
	Title  string `json:"title"`
	Detail string `json:"detail"`
	Fix    string `json:"fix,omitempty"`    // what to do
	Action string `json:"action,omitempty"` // a button the page offers: install, reload-csl, setup
}

// PreflightResult is the whole check.
type PreflightResult struct {
	At      int64       `json:"at"`
	Overall string      `json:"overall"` // ok, warn, fail
	Items   []CheckItem `json:"items"`
}

// serverProbe is one rendezvous server's answer.
type serverProbe struct {
	Label    string
	HostPort string
	OK       bool
	RttMs    int64
	Err      string
}

// preflightInput: everything the check looks at - gathered by
// RunPreflightCheck, kept apart so the rules can be tested.
type preflightInput struct {
	XPlanePath    string
	PathExists    bool
	Installed     string // plugin version on disk, "" none
	Available     string // plugin version this companion ships
	Duplicates    []string
	Running       string // running plugin version, "" = not seen (X-Plane not running)
	SimReady      bool
	Csl           string
	Servers       []serverProbe
	DirectP2P     bool
	Formation     string
	SharedCockpit string
	Peers         []FormationPeer
	Link          LinkQuality
	ScMismatch    string
	Perf          *PluginPerf
}

var reCslModels = regexp.MustCompile(`^(\d+) model`)

func buildPreflight(in preflightInput) []CheckItem {
	items := []CheckItem{}
	add := func(it CheckItem) { items = append(items, it) }

	// --- X-Plane folder and plugin on disk
	switch {
	case in.XPlanePath == "":
		add(CheckItem{ID: "xplane", Status: "fail", Title: "X-Plane folder", Detail: "No X-Plane folder chosen yet.",
			Fix: "Choose your X-Plane 12 folder under Setup.", Action: "setup"})
	case !in.PathExists:
		add(CheckItem{ID: "xplane", Status: "fail", Title: "X-Plane folder", Detail: "The folder " + in.XPlanePath + " isn't there (drive not mounted?).",
			Fix: "Connect the drive or choose the folder again under Setup.", Action: "setup"})
	default:
		add(CheckItem{ID: "xplane", Status: "ok", Title: "X-Plane folder", Detail: in.XPlanePath})
	}
	if in.XPlanePath != "" && in.PathExists {
		switch {
		case in.Installed == "":
			add(CheckItem{ID: "plugin", Status: "fail", Title: "Plugin installed", Detail: "The XPMultiCrew plugin isn't installed in this X-Plane.",
				Fix: "Install it - X-Plane must not be running.", Action: "install"})
		case in.Available != "" && in.Installed != in.Available && isNewerVersion(in.Installed, in.Available):
			add(CheckItem{ID: "plugin", Status: "warn", Title: "Plugin installed", Detail: fmt.Sprintf("Installed %s is newer than the %s this app brings.", in.Installed, in.Available),
				Fix: "Update this companion app so both match (don't install its older plugin)."})
		case in.Available != "" && in.Installed != in.Available:
			add(CheckItem{ID: "plugin", Status: "warn", Title: "Plugin installed", Detail: fmt.Sprintf("Installed %s, this app brings %s.", in.Installed, in.Available),
				Fix: "Install the plugin again (with X-Plane closed) so both match.", Action: "install"})
		default:
			add(CheckItem{ID: "plugin", Status: "ok", Title: "Plugin installed", Detail: in.Installed})
		}
		if len(in.Duplicates) > 0 {
			add(CheckItem{ID: "duplicates", Status: "warn", Title: "Old plugin copies", Detail: "Found: " + strings.Join(in.Duplicates, ", "),
				Fix: "Remove these folders from Resources/plugins - two copies fight over the same port."})
		}
	}

	// --- Running plugin
	switch {
	case in.Running == "":
		add(CheckItem{ID: "running", Status: "info", Title: "X-Plane running", Detail: "X-Plane isn't running (or the plugin didn't load).",
			Fix: "Start X-Plane and run the check again for the in-sim checks."})
	case in.Installed != "" && in.Running != in.Installed:
		add(CheckItem{ID: "running", Status: "warn", Title: "X-Plane running", Detail: fmt.Sprintf("X-Plane runs plugin %s, but %s is installed.", in.Running, in.Installed),
			Fix: "Restart X-Plane to load the new plugin."})
	case !in.SimReady:
		add(CheckItem{ID: "running", Status: "info", Title: "X-Plane running", Detail: "Plugin " + in.Running + " is loaded, X-Plane is still loading the flight."})
	default:
		add(CheckItem{ID: "running", Status: "ok", Title: "X-Plane running", Detail: "Plugin " + in.Running + ", flight loaded."})
	}
	if in.Running != "" {
		switch m := reCslModels.FindStringSubmatch(in.Csl); {
		case strings.HasPrefix(in.Csl, "error"):
			add(CheckItem{ID: "csl", Status: "fail", Title: "Aircraft models (CSL)", Detail: in.Csl,
				Fix: "Without models you won't see your buddy. Reinstall the plugin, then reload the models.", Action: "reload-csl"})
		case m != nil && m[1] == "0":
			add(CheckItem{ID: "csl", Status: "fail", Title: "Aircraft models (CSL)", Detail: "No models loaded - your buddy would be invisible.",
				Fix: "Reload the models; if that doesn't help, install the plugin again.", Action: "reload-csl"})
		case m != nil:
			add(CheckItem{ID: "csl", Status: "ok", Title: "Aircraft models (CSL)", Detail: in.Csl})
		default:
			add(CheckItem{ID: "csl", Status: "info", Title: "Aircraft models (CSL)", Detail: "Not loaded yet - they load with the first flight."})
		}
	}

	if in.Running != "" && in.Perf != nil {
		detail := fmt.Sprintf("%.2f ms per frame on average, %.1f ms at most (last 5 s).", in.Perf.AvgUs/1000, in.Perf.MaxUs/1000)
		switch {
		case in.Perf.AvgUs >= 2000 || in.Perf.MaxUs >= 25000:
			add(CheckItem{ID: "perf", Status: "warn", Title: "Plugin load", Detail: detail,
				Fix: "That costs frames. Note when it happens (how many aircraft, Shared Cockpit?) and send the Diagnostics log."})
		default:
			add(CheckItem{ID: "perf", Status: "ok", Title: "Plugin load", Detail: detail})
		}
	}

	// --- Rendezvous servers
	if len(in.Servers) == 0 {
		add(CheckItem{ID: "server", Status: "warn", Title: "Rendezvous server", Detail: "No server saved.",
			Fix: "Add your server (host:port) on the Multiplayer page."})
	}
	for _, s := range in.Servers {
		name := s.HostPort
		if s.Label != "" && s.Label != s.HostPort {
			name = s.Label + " (" + s.HostPort + ")"
		}
		if s.OK {
			add(CheckItem{ID: "server", Status: "ok", Title: "Server " + name, Detail: fmt.Sprintf("Answers in %d ms.", s.RttMs)})
		} else {
			add(CheckItem{ID: "server", Status: "warn", Title: "Server " + name, Detail: "Doesn't answer: " + s.Err + ".",
				Fix: "If you start it only when needed: start it now. Otherwise check host, port and your internet connection."})
		}
	}
	if !in.DirectP2P {
		add(CheckItem{ID: "p2p", Status: "info", Title: "Direct connection", Detail: "Direct P2P is switched off - everything goes through the server.",
			Fix: "Fine if direct didn't work for you; switch it on under Setup for lower latency."})
	}

	// --- Buddy and link (only while connected)
	for _, p := range in.Peers {
		name := p.Callsign
		if name == "" {
			name = fmt.Sprintf("#%d", p.ID)
		}
		loss, hasLoss := in.Link.FormationPeerLossPct[p.ID]
		path := in.Link.FormationPeerPath[p.ID]
		detail := strings.TrimSpace(fmt.Sprintf("%s · %s", p.ICAO, path))
		if hasLoss {
			detail += fmt.Sprintf(" · %d %% packet loss", loss)
		}
		switch {
		case p.Protocol > 0 && p.Protocol < ownPacketProtocol:
			add(CheckItem{ID: "peer", Status: "warn", Title: "Buddy " + name, Detail: detail + fmt.Sprintf(" · older plugin (data format v%d, yours v%d)", p.Protocol, ownPacketProtocol),
				Fix: "Your buddy should update XPMultiCrew - some things (e.g. ground height) only work when both match."})
		case p.Protocol > ownPacketProtocol:
			add(CheckItem{ID: "peer", Status: "warn", Title: "Buddy " + name, Detail: detail + fmt.Sprintf(" · newer plugin (data format v%d, yours v%d)", p.Protocol, ownPacketProtocol),
				Fix: "Update your XPMultiCrew to the same version as your buddy."})
		case hasLoss && loss >= 10:
			add(CheckItem{ID: "peer", Status: "warn", Title: "Buddy " + name, Detail: detail,
				Fix: "A lot of packets get lost - close downloads/streams, or try with direct P2P off (relay)."})
		default:
			add(CheckItem{ID: "peer", Status: "ok", Title: "Buddy " + name, Detail: detail})
		}
	}
	if rtt := in.Link.FormationServerRttMs; rtt != nil && *rtt >= 250 {
		add(CheckItem{ID: "rtt", Status: "warn", Title: "Server latency", Detail: fmt.Sprintf("%d ms to the server.", *rtt),
			Fix: "High - other aircraft may jump a little. A server closer to both of you helps."})
	}
	if in.ScMismatch != "" {
		add(CheckItem{ID: "sc", Status: "fail", Title: "Shared Cockpit aircraft", Detail: in.ScMismatch,
			Fix: "Both must load the same aircraft for Shared Cockpit."})
	}
	if len(in.Peers) == 0 && in.Running != "" && in.Formation == "" && in.SharedCockpit == "" {
		add(CheckItem{ID: "session", Status: "info", Title: "Session", Detail: "Not connected yet - the buddy checks show up once you're in a session."})
	}
	return items
}

func overallStatus(items []CheckItem) string {
	out := "ok"
	for _, it := range items {
		if it.Status == "fail" {
			return "fail"
		}
		if it.Status == "warn" {
			out = "warn"
		}
	}
	return out
}

// probeRendezvous asks a server about a session that doesn't exist - any
// answer (an error message) shows it's up. Creates nothing on the server.
func probeRendezvous(hostPort string, timeout time.Duration) (int64, error) {
	if _, _, err := net.SplitHostPort(hostPort); err != nil {
		return 0, fmt.Errorf("not host:port")
	}
	conn, err := net.DialTimeout("udp", hostPort, timeout)
	if err != nil {
		if strings.Contains(err.Error(), "no such host") {
			return 0, fmt.Errorf("name not found")
		}
		return 0, err
	}
	defer conn.Close()
	msg, _ := json.Marshal(map[string]interface{}{"type": "join_session", "code": "PREFLIGHT-CHECK", "client_version": rendezvousClientVersion})
	start := time.Now()
	_ = conn.SetDeadline(time.Now().Add(timeout))
	if _, err := conn.Write(msg); err != nil {
		return 0, err
	}
	buf := make([]byte, 2048)
	n, err := conn.Read(buf)
	if err != nil {
		if ne, ok := err.(net.Error); ok && ne.Timeout() {
			return 0, fmt.Errorf("no answer within %d s", int(timeout.Seconds()))
		}
		return 0, fmt.Errorf("refused")
	}
	var reply struct {
		Type string `json:"type"`
	}
	if json.Unmarshal(buf[:n], &reply) != nil || reply.Type == "" {
		return 0, fmt.Errorf("something else answers on this port")
	}
	return time.Since(start).Milliseconds(), nil
}

// RunPreflightCheck runs the evening check.
func (a *App) RunPreflightCheck() PreflightResult {
	cfg := loadConfig()
	in := preflightInput{
		XPlanePath: cfg.XPlanePath,
		Available:  AvailablePluginVersion(),
		Running:    a.plugin.RunningVersion(),
		SimReady:   a.plugin.SimReady(),
		Csl:        a.plugin.CslStatus(),
		DirectP2P:  cfg.pluginPrefs().DirectP2P,
		Peers:      a.plugin.FormationPeers(),
		Link:       a.plugin.LinkQuality(),
		ScMismatch: a.plugin.SharedCockpitAircraftMismatch(),
		Perf:       a.plugin.Perf(),
	}
	in.Formation, in.SharedCockpit = a.plugin.Status()
	if in.XPlanePath != "" {
		if st, err := os.Stat(in.XPlanePath); err == nil && st.IsDir() {
			in.PathExists = true
			in.Installed = InstalledPluginVersion(in.XPlanePath)
			in.Duplicates = DuplicatePluginInstalls(in.XPlanePath)
		}
	}
	servers := a.GetSavedServers()
	in.Servers = make([]serverProbe, len(servers))
	var wg sync.WaitGroup
	for i, s := range servers {
		wg.Add(1)
		go func(i int, s SavedServer) {
			defer wg.Done()
			p := serverProbe{Label: s.Label, HostPort: s.HostPort}
			if rtt, err := probeRendezvous(s.HostPort, 3*time.Second); err != nil {
				p.Err = err.Error()
			} else {
				p.OK, p.RttMs = true, rtt
			}
			in.Servers[i] = p
		}(i, s)
	}
	wg.Wait()
	items := buildPreflight(in)
	return PreflightResult{At: nowUTC().Unix(), Overall: overallStatus(items), Items: items}
}

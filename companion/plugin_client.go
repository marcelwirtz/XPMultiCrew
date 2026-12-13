package main

import (
	"fmt"
	"log"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Fixed local ports agreed with the plugin - see
// plugin/include/control/control_listener.h. Both sides always talk over
// 127.0.0.1: this app controls the X-Plane instance running on the same
// machine, not a remote one.
const pluginPort = 49030
const companionPort = 49031

// FormationPeer is one entry in PluginClient's connected-peers list - see
// control_listener.h's PEERS line. ID is the packet's sender_id, not the
// rendezvous session's small peer_id: the plugin doesn't currently
// correlate the two, so this is the best available stable identifier for
// "which aircraft is this" across updates.
type FormationPeer struct {
	ID       uint32 `json:"id"`
	ICAO     string `json:"icao"`
	Callsign string `json:"callsign"`
	Protocol int    `json:"protocol,omitempty"` // the peer's packet protocol_version (plugin v0.5.5+), 0 = unknown
}

// MapPosition is one aircraft on the map page - see control_listener.h's
// SELF_POS/PEER_POS lines. ID is 0 for your own aircraft.
type MapPosition struct {
	ID            uint32  `json:"id"`
	Lat           float64 `json:"lat"`
	Lon           float64 `json:"lon"`
	AltFt         float64 `json:"altFt"`
	Heading       float64 `json:"heading"`
	GroundspeedKt float64 `json:"groundspeedKt,omitempty"`
	MagVar        float64 `json:"magVar,omitempty"` // own aircraft only: local variation, east positive
	// Own aircraft only, since v0.4.0 (for the flight recorder): HasFlight
	// says whether the plugin sent on_ground/IAS/VS, HasEngine whether it
	// sent the engine state too.
	HasFlight      bool    `json:"-"`
	HasEngine      bool    `json:"-"`
	OnGround       bool    `json:"onGround,omitempty"`
	IasKt          float64 `json:"iasKt,omitempty"`
	VsFpm          float64 `json:"vsFpm,omitempty"`
	EnginesRunning bool    `json:"enginesRunning,omitempty"`
}

// LearnStatus mirrors control_listener.h's LEARN / LEARN_CHANGES lines -
// "learn from the cockpit" in the profile editor.
type LearnStatus struct {
	State      string        `json:"state"` // idle, baseline, watching
	Candidates int           `json:"candidates"`
	Noisy      int           `json:"noisy"`
	Changes    []LearnChange `json:"changes"`
}

// LearnChange is one dataref the user changed while learning. Description
// and Category are filled in by app.go from DataRefs.txt.
type LearnChange struct {
	Kind        string `json:"kind"` // "dataref" or "command" (Before "CMD", After = press count)
	Name        string `json:"name"`
	Before      string `json:"before"`
	After       string `json:"after"`
	Description string `json:"description,omitempty"`
	Category    string `json:"category"`
}

// PluginPrefs mirrors control_listener.h's PREFS line / SET_PREFS command.
type PluginPrefs struct {
	Callsign   string `json:"callsign"` // "" = aircraft tail number
	ShowLabels bool   `json:"showLabels"`
	EnvSync    bool   `json:"envSync"`
	RightSeat  bool   `json:"rightSeat"` // Shared Cockpit: the co-pilot (joined as CLIENT) sits right
	DirectP2P  bool   `json:"directP2P"` // hole punching; off = everything relayed through the server
	DebugLog   bool   `json:"debugLog"`  // periodic position/peer lines in X-Plane's Log.txt
}

// encode renders the SET_PREFS/PREFS argument form.
func (p PluginPrefs) encode() string {
	cs := p.Callsign
	if cs == "" {
		cs = "-"
	}
	b := func(v bool) string {
		if v {
			return "1"
		}
		return "0"
	}
	return cs + " " + b(p.ShowLabels) + " " + b(p.EnvSync) + " " + b(p.RightSeat) + " " + b(p.DirectP2P) + " " + b(p.DebugLog)
}

// PluginClient sends commands to the X-Plane plugin's control listener and
// keeps track of the latest status it has pushed back.
type PluginClient struct {
	mu                  sync.Mutex
	formationStatus     string
	formationCode       string
	sharedCockpitStatus string
	sharedCockpitCode   string
	// sharedCockpitOwnership maps a category name ("engine"/"avionics"/
	// "systems") to "me" or "peer" - see control_listener.h's
	// SHARED_COCKPIT_OWNERSHIP line. Nil until the plugin has pushed one.
	sharedCockpitOwnership map[string]string
	formationPeers         []FormationPeer
	linkQuality            LinkQuality
	sharedCockpitMismatch  string // "" if none - see control_listener.h's SHARED_COCKPIT_AIRCRAFT_MISMATCH
	simReady               bool
	runningVersion         string
	cslStatus              string // "" until the plugin has pushed one - see control_listener.h's CSL_STATUS
	prefsEncoded           string // raw PREFS value, "" until pushed
	ownIcao                string
	perf                   *PluginPerf
	tcasStatus             string // see control_listener.h's TCAS_STATUS
	learn                  LearnStatus
	sharedRoute            *SharedRoute
	wind                   []WindLayer
	checklistRemote        string
	watchValues            map[string]float64
	scDesync               *ScDesync
	selfPos                *MapPosition
	peerPos                []MapPosition
	landings               []Landing
	approachCoach          *bool // nil until the plugin reported it (older plugins never do)
	taxiGuide              *TaxiGuideStatus
	acfPerf                *AcfPerf
	approaches             []ApproachRating
}

// LinkQuality mirrors control_listener.h's LINK_QUALITY line - each RTT is
// nil when the plugin reported "?" (not yet measured, e.g. no session or no
// keepalive round trip completed yet), and PeerLoss/MasterLoss are omitted
// (nil map / nil pointer) the same way, rather than defaulting to a
// misleading 0.
type LinkQuality struct {
	FormationServerRttMs *int64         `json:"formationServerRttMs,omitempty"`
	FormationPeerLossPct map[uint32]int `json:"formationPeerLossPct,omitempty"`
	// "direct" or "relay" per aircraft (sender_id) - see LINK_QUALITY's
	// formation_peer_path. Missing for LAN peers and before the first packet.
	FormationPeerPath          map[uint32]string `json:"formationPeerPath,omitempty"`
	SharedCockpitServerRttMs   *int64            `json:"sharedCockpitServerRttMs,omitempty"`
	SharedCockpitMasterLossPct *int              `json:"sharedCockpitMasterLossPct,omitempty"`
	SharedCockpitPath          string            `json:"sharedCockpitPath,omitempty"` // "direct"/"relay", "" = unknown
}

func NewPluginClient() *PluginClient {
	return &PluginClient{
		formationStatus:     "unknown (plugin not seen yet)",
		sharedCockpitStatus: "unknown (plugin not seen yet)",
		// Starts false rather than true: until the plugin actually says
		// otherwise, assume X-Plane might still be on a loading screen -
		// see control_listener.h's SIM_READY comment.
		simReady: false,
	}
}

// Send fires a single command line at the plugin. UDP is fire-and-forget -
// a successful Send only means the packet left this machine's loopback
// interface, not that the plugin is actually running/listening.
// pluginSendAddr is where commands go - a var so tests can listen on a
// port of their own instead of the real plugin port (a running companion
// or X-Plane would talk into the test otherwise).
var pluginSendAddr = fmt.Sprintf("127.0.0.1:%d", pluginPort)

func (c *PluginClient) Send(line string) error {
	conn, err := net.Dial("udp", pluginSendAddr)
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Write([]byte(line + "\n"))
	return err
}

func (c *PluginClient) Status() (formation, sharedCockpit string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.formationStatus, c.sharedCockpitStatus
}

// Codes returns the current Formation/Shared Cockpit session codes (each
// "" if none is active yet) - see control_listener.h's *_CODE lines. Used
// to auto-fill the session-code input field when you create a session,
// instead of you reading it out of the status text.
func (c *PluginClient) Codes() (formationCode, sharedCockpitCode string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.formationCode, c.sharedCockpitCode
}

// FormationPeers returns the currently-tracked Formation peers and their
// aircraft types (see control_listener.h's PEERS line). Never nil (an
// empty slice when there are none), so it marshals to JSON `[]` rather
// than `null`.
func (c *PluginClient) FormationPeers() []FormationPeer {
	c.mu.Lock()
	defer c.mu.Unlock()
	peers := make([]FormationPeer, len(c.formationPeers))
	copy(peers, c.formationPeers)
	return peers
}

// SimReady reports whether the plugin last said X-Plane has finished
// loading a flight (see control_listener.h's SIM_READY line). False
// (including before the plugin has ever been seen) means "don't know
// yet, assume not ready".
func (c *PluginClient) SimReady() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.simReady
}

// SharedCockpitOwnership returns the last-pushed per-category ownership
// ("me"/"peer" keyed by "engine"/"avionics"/"systems" - see
// control_listener.h's SHARED_COCKPIT_OWNERSHIP line), or an empty map
// before Shared Cockpit's dataref sync has actually started. Never nil,
// so it marshals to JSON `{}` rather than `null`.
func (c *PluginClient) SharedCockpitOwnership() map[string]string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]string, len(c.sharedCockpitOwnership))
	for k, v := range c.sharedCockpitOwnership {
		out[k] = v
	}
	return out
}

// RunningVersion returns the version of the plugin currently loaded and
// running in X-Plane (see control_listener.h's PLUGIN_VERSION line), or
// "" if the plugin hasn't been seen yet (X-Plane not running, or not
// loaded there). Distinct from InstalledPluginVersion/
// AvailablePluginVersion: installing an update doesn't take effect until
// X-Plane is restarted, so this can legitimately lag behind those for a
// while.
func (c *PluginClient) RunningVersion() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.runningVersion
}

// CslStatus returns the plugin's last-pushed CSL_STATUS (e.g. "3 model(s)
// loaded" - see control_listener.h), or "" before the plugin has been seen.
func (c *PluginClient) CslStatus() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cslStatus
}

// PrefsEncoded returns the plugin's last-pushed PREFS value ("" before the
// plugin has been seen) - compared against the wanted settings so they can
// be re-sent after an X-Plane restart.
func (c *PluginClient) PrefsEncoded() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.prefsEncoded
}

// Positions returns your own aircraft (nil if unknown) and the Formation
// peers' dead-reckoned positions for the map page.
func (c *PluginClient) Positions() (*MapPosition, []MapPosition) {
	c.mu.Lock()
	defer c.mu.Unlock()
	peers := make([]MapPosition, len(c.peerPos))
	copy(peers, c.peerPos)
	if c.selfPos == nil {
		return nil, peers
	}
	self := *c.selfPos
	return &self, peers
}

// ScDesync mirrors control_listener.h's SC_DESYNC line: Shared Cockpit
// datarefs whose value differs from the peer's.
type ScDesync struct {
	ProfilesDiffer bool          `json:"profilesDiffer"`
	Items          []DesyncEntry `json:"items"`
}

// DesyncEntry is one out-of-sync dataref with this side's value.
type DesyncEntry struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

func parseScDesync(value string) *ScDesync {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	flag, rest, _ := strings.Cut(value, " ")
	d := &ScDesync{ProfilesDiffer: flag == "1", Items: []DesyncEntry{}}
	for _, entry := range strings.Split(strings.TrimSpace(rest), ";") {
		name, val, ok := strings.Cut(entry, "=")
		if ok && name != "" {
			d.Items = append(d.Items, DesyncEntry{Name: name, Value: val})
		}
	}
	return d
}

func parseWatchValues(value string) map[string]float64 {
	out := map[string]float64{}
	for _, entry := range strings.Split(value, ";") {
		key, val, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		if v, err := strconv.ParseFloat(val, 64); err == nil {
			out[key] = v
		}
	}
	return out
}

// ChecklistState returns the peer's shared checklist state, its latest
// watched dataref values and the desync report (all zero values if none).
func (c *PluginClient) ChecklistState() (remote string, values map[string]float64, desync *ScDesync) {
	c.mu.Lock()
	defer c.mu.Unlock()
	values = map[string]float64{}
	for k, v := range c.watchValues {
		values[k] = v
	}
	if c.scDesync != nil {
		d := *c.scDesync
		desync = &d
	}
	return c.checklistRemote, values, desync
}

// ApproachCoach returns whether the plugin's Approach Coach is on - nil if
// the plugin hasn't said (not running, or too old to have one).
func (c *PluginClient) ApproachCoach() *bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.approachCoach == nil {
		return nil
	}
	on := *c.approachCoach
	return &on
}

// TaxiGuideStatus is the plugin's taxi guidance state (TAXI_GUIDE).
type TaxiGuideStatus struct {
	On      bool    `json:"on"`
	State   string  `json:"state"` // idle, active, done
	AlongM  float64 `json:"alongM"`
	LengthM float64 `json:"lengthM"`
}

func parseTaxiGuide(v string) *TaxiGuideStatus {
	f := strings.Fields(v)
	if len(f) < 4 {
		return nil
	}
	along, _ := strconv.ParseFloat(f[2], 64)
	length, _ := strconv.ParseFloat(f[3], 64)
	return &TaxiGuideStatus{On: f[0] == "1", State: f[1], AlongM: along, LengthM: length}
}

// AcfPerf is what the runway check needs from the sim (ACF_PERF).
type AcfPerf struct {
	VsoKt       float64 `json:"vsoKt"`
	WeightKg    float64 `json:"weightKg"`
	MaxWeightKg float64 `json:"maxWeightKg"`
	OatC        float64 `json:"oatC"`
}

func parseAcfPerf(v string) *AcfPerf {
	f := strings.Fields(v)
	if len(f) < 4 {
		return nil
	}
	n := make([]float64, 4)
	for i := range n {
		x, err := strconv.ParseFloat(f[i], 64)
		if err != nil {
			return nil
		}
		n[i] = x
	}
	return &AcfPerf{VsoKt: n[0], WeightKg: n[1], MaxWeightKg: n[2], OatC: n[3]}
}

// TaxiGuide returns the plugin's taxi guidance state, nil if unknown.
func (c *PluginClient) TaxiGuide() *TaxiGuideStatus {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.taxiGuide == nil {
		return nil
	}
	t := *c.taxiGuide
	return &t
}

// AcfPerf returns the aircraft data for the runway check, nil if unknown.
func (c *PluginClient) AcfPerf() *AcfPerf {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.acfPerf == nil {
		return nil
	}
	p := *c.acfPerf
	return &p
}

// Approaches returns the plugin's latest APPROACHES list.
func (c *PluginClient) Approaches() []ApproachRating {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]ApproachRating{}, c.approaches...)
}

// Landings returns the plugin's latest LANDINGS list (unrated).
func (c *PluginClient) Landings() []Landing {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]Landing{}, c.landings...)
}

// WindLayer is one of X-Plane's wind layers around the aircraft - see
// control_listener.h's WIND line.
type WindLayer struct {
	AltFt   float64 `json:"altFt"`
	FromDeg float64 `json:"fromDeg"` // true
	SpeedKt float64 `json:"speedKt"`
}

// Wind returns the latest wind layers (empty before the plugin sent them).
func (c *PluginClient) Wind() []WindLayer {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]WindLayer{}, c.wind...)
}

func parseWind(value string) []WindLayer {
	out := []WindLayer{}
	for _, entry := range strings.Split(value, ";") {
		f := strings.Split(entry, ":")
		if len(f) != 3 {
			continue
		}
		var v [3]float64
		ok := true
		for i := range f {
			x, err := strconv.ParseFloat(f[i], 64)
			if err != nil {
				ok = false
				break
			}
			v[i] = x
		}
		if ok {
			out = append(out, WindLayer{AltFt: v[0], FromDeg: v[1], SpeedKt: v[2]})
		}
	}
	return out
}

// SharedRoute returns the route shared in the Multiplayer session (nil if
// none) - see control_listener.h's ROUTE_SHARED.
func (c *PluginClient) SharedRoute() *SharedRoute {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.sharedRoute == nil {
		return nil
	}
	r := *c.sharedRoute
	return &r
}

// parseSharedRoute decodes ROUTE_SHARED "<sender_id> <payload>" (empty =
// none).
func parseSharedRoute(value string) *SharedRoute {
	idStr, payload, ok := strings.Cut(strings.TrimSpace(value), " ")
	if !ok {
		return nil
	}
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return nil
	}
	route, ok := decodeRoute(strings.TrimSpace(payload))
	if !ok {
		return nil
	}
	return &SharedRoute{FromSenderID: uint32(id), Route: route}
}

// Learn returns the latest learn-from-the-cockpit status (a copy).
func (c *PluginClient) Learn() LearnStatus {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := c.learn
	out.Changes = append([]LearnChange{}, c.learn.Changes...)
	if out.State == "" {
		out.State = "idle"
	}
	return out
}

// parseLearnChanges decodes LEARN_CHANGES "<name>|<before>|<after>;...".
func parseLearnChanges(value string) []LearnChange {
	out := []LearnChange{}
	if value == "" {
		return out
	}
	for _, entry := range strings.Split(value, ";") {
		f := strings.Split(entry, "|")
		if len(f) != 3 || f[0] == "" {
			continue
		}
		kind := "dataref"
		if f[1] == "CMD" {
			kind = "command"
		}
		out = append(out, LearnChange{Kind: kind, Name: f[0], Before: f[1], After: f[2]})
	}
	return out
}

// TcasStatus returns control_listener.h's TCAS_STATUS ("ok", "remote",
// "blocked:<plugin>" or "" before the plugin reported it).
func (c *PluginClient) TcasStatus() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.tcasStatus
}

// OwnIcao returns the ICAO type of the aircraft currently loaded in
// X-Plane, "" if unknown.
// PluginPerf is the plugin's own time per X-Plane frame (PERF line): the
// average and the slowest frame over the last 5 s.
type PluginPerf struct {
	AvgUs  float64 `json:"avgUs"`
	MaxUs  float64 `json:"maxUs"`
	Frames int     `json:"frames"`
}

func parsePluginPerf(v string) *PluginPerf {
	f := strings.Fields(v)
	if len(f) != 3 {
		return nil
	}
	avg, err1 := strconv.ParseFloat(f[0], 64)
	mx, err2 := strconv.ParseFloat(f[1], 64)
	n, err3 := strconv.Atoi(f[2])
	if err1 != nil || err2 != nil || err3 != nil || n <= 0 {
		return nil
	}
	return &PluginPerf{AvgUs: avg, MaxUs: mx, Frames: n}
}

// Perf returns the plugin's last PERF window, nil before one arrived (or
// from a plugin older than v0.5.5).
func (c *PluginClient) Perf() *PluginPerf {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.perf == nil {
		return nil
	}
	p := *c.perf
	return &p
}

func (c *PluginClient) OwnIcao() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ownIcao
}

// LinkQuality returns the last-pushed LINK_QUALITY reading (see
// control_listener.h's wire-format comment) - a zero-value LinkQuality
// (every field nil/empty) before the plugin has ever pushed one.
func (c *PluginClient) LinkQuality() LinkQuality {
	c.mu.Lock()
	defer c.mu.Unlock()
	// Shallow copy is enough: FormationPeerLossPct is only ever replaced
	// wholesale by applyStatusMessage below, never mutated in place.
	return c.linkQuality
}

// SharedCockpitAircraftMismatch returns "<own icao>:<master icao>" if the
// client detected it's flying a different aircraft type than the master
// (see control_listener.h's SHARED_COCKPIT_AIRCRAFT_MISMATCH), or "" if
// there's no mismatch (including "not a client", "no session", or "not
// measured yet" - the plugin doesn't distinguish those cases either).
func (c *PluginClient) SharedCockpitAircraftMismatch() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.sharedCockpitMismatch
}

// applyStatusMessage updates stored status from one received UDP payload
// (which may contain multiple "KEY value" lines). Pure/side-effect-only on
// the receiver, so it's testable without a real socket - see
// plugin_client_test.go.
func (c *PluginClient) applyStatusMessage(payload string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, rawLine := range strings.Split(payload, "\n") {
		// Only trim CRLF line-ending noise, not all whitespace: an
		// intentionally-empty value (e.g. "FORMATION_CODE " when there's
		// no session yet) ends in exactly one space that
		// strings.TrimSpace would eat, which used to make key/value
		// splitting below silently fail to match at all for that case.
		line := strings.TrimRight(rawLine, "\r")
		key, value, found := strings.Cut(line, " ")
		if !found {
			continue // not a "KEY value" line (also skips blank lines)
		}
		switch key {
		case "FORMATION_CODE":
			c.formationCode = value
		case "FORMATION":
			c.formationStatus = value
		case "SHARED_COCKPIT_CODE":
			c.sharedCockpitCode = value
		case "SHARED_COCKPIT":
			c.sharedCockpitStatus = value
		case "SHARED_COCKPIT_OWNERSHIP":
			c.sharedCockpitOwnership = parseSharedCockpitOwnership(value)
		case "PEERS":
			c.formationPeers = parseFormationPeers(value)
		case "LINK_QUALITY":
			c.linkQuality = parseLinkQuality(value)
		case "SHARED_COCKPIT_AIRCRAFT_MISMATCH":
			c.sharedCockpitMismatch = value
		case "SIM_READY":
			c.simReady = value == "1"
		case "PLUGIN_VERSION":
			c.runningVersion = value
		case "CSL_STATUS":
			c.cslStatus = value
		case "PREFS":
			c.prefsEncoded = value
		case "PERF":
			c.perf = parsePluginPerf(value)
		case "OWN_ICAO":
			c.ownIcao = value
		case "TCAS_STATUS":
			c.tcasStatus = value
		case "LEARN":
			f := strings.Fields(value)
			if len(f) == 3 {
				c.learn.State = f[0]
				c.learn.Candidates, _ = strconv.Atoi(f[1])
				c.learn.Noisy, _ = strconv.Atoi(f[2])
			}
		case "LEARN_CHANGES":
			c.learn.Changes = parseLearnChanges(value)
		case "ROUTE_SHARED":
			c.sharedRoute = parseSharedRoute(value)
		case "WIND":
			c.wind = parseWind(value)
		case "CHECKLIST_REMOTE":
			c.checklistRemote = strings.TrimSpace(value)
		case "WATCH_VALUES":
			c.watchValues = parseWatchValues(value)
		case "SC_DESYNC":
			c.scDesync = parseScDesync(value)
		case "SELF_POS":
			c.selfPos = parseSelfPos(value)
		case "PEER_POS":
			c.peerPos = parsePeerPos(value)
		case "LANDINGS":
			c.landings = parseLandings(value)
		case "APPROACH_COACH":
			on := strings.TrimSpace(value) == "1"
			c.approachCoach = &on
		case "TAXI_GUIDE":
			c.taxiGuide = parseTaxiGuide(value)
		case "ACF_PERF":
			c.acfPerf = parseAcfPerf(value)
		case "APPROACHES":
			c.approaches = parseApproachRatings(value)
		}
	}
}

// parseFormationPeers decodes control_listener.h's PEERS wire format:
// "<sender_id>:<icao>:<callsign>;..." (empty string means no peers; the
// callsign part is missing from pre-v0.3 plugins). Malformed entries are skipped rather than failing the whole
// line - a forward-compatible plugin build sending something this
// version doesn't expect shouldn't take down status parsing entirely.
func parseFormationPeers(encoded string) []FormationPeer {
	peers := []FormationPeer{}
	if encoded == "" {
		return peers
	}
	for _, entry := range strings.Split(encoded, ";") {
		idStr, icao, found := strings.Cut(entry, ":")
		if !found {
			continue
		}
		id, err := strconv.ParseUint(idStr, 10, 32)
		if err != nil {
			continue
		}
		icao, callsign, _ := strings.Cut(icao, ":")
		protocol := 0
		if i := strings.LastIndex(callsign, ":"); i >= 0 {
			if v, err := strconv.Atoi(callsign[i+1:]); err == nil {
				callsign, protocol = callsign[:i], v
			}
		}
		peers = append(peers, FormationPeer{ID: uint32(id), ICAO: icao, Callsign: callsign, Protocol: protocol})
	}
	return peers
}

// parseSharedCockpitOwnership decodes control_listener.h's
// SHARED_COCKPIT_OWNERSHIP wire format: "engine:me avionics:peer
// systems:me" (space-separated "<category>:<me|peer>" pairs; empty string
// before a session has actually started). Malformed entries are skipped
// rather than failing the whole line, same reasoning as
// parseFormationPeers.
func parseSharedCockpitOwnership(encoded string) map[string]string {
	out := map[string]string{}
	if encoded == "" {
		return out
	}
	for _, entry := range strings.Fields(encoded) {
		category, owner, found := strings.Cut(entry, ":")
		if !found {
			continue
		}
		out[category] = owner
	}
	return out
}

// parseLinkQuality decodes control_listener.h's LINK_QUALITY wire format:
// "formation_server_rtt_ms:<ms|?> formation_peer_loss_pct:<id>:<pct>;...
// sc_server_rtt_ms:<ms|?> sc_master_loss_pct:<pct|?>" - "?" for any field
// not yet measured (see the plugin's MaybePushLinkQuality), decoded here as
// a nil pointer/omitted map entry rather than a misleading 0. Malformed
// entries are skipped rather than failing the whole line, same reasoning
// as parseFormationPeers/parseSharedCockpitOwnership.
func parseLinkQuality(encoded string) LinkQuality {
	var lq LinkQuality
	for _, field := range strings.Fields(encoded) {
		key, value, found := strings.Cut(field, ":")
		if !found {
			continue
		}
		switch key {
		case "formation_server_rtt_ms":
			lq.FormationServerRttMs = parseOptionalMs(value)
		case "sc_server_rtt_ms":
			lq.SharedCockpitServerRttMs = parseOptionalMs(value)
		case "sc_master_loss_pct":
			lq.SharedCockpitMasterLossPct = parseOptionalPct(value)
		case "formation_peer_loss_pct":
			lq.FormationPeerLossPct = parsePeerLossPct(value)
		case "formation_peer_path":
			lq.FormationPeerPath = parsePeerPath(value)
		case "sc_path":
			if value == "direct" || value == "relay" {
				lq.SharedCockpitPath = value
			}
		}
	}
	return lq
}

// parseOptionalMs parses a LINK_QUALITY millisecond field, or nil for "?".
func parseOptionalMs(value string) *int64 {
	if value == "?" {
		return nil
	}
	ms, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return nil
	}
	return &ms
}

// parseOptionalPct parses a LINK_QUALITY percentage field, or nil for "?".
func parseOptionalPct(value string) *int {
	if value == "?" {
		return nil
	}
	pct, err := strconv.Atoi(value)
	if err != nil {
		return nil
	}
	return &pct
}

// parseSelfPos decodes SELF_POS "<lat> <lon> <alt_ft> <heading> <gs_kt>
// [<magvar> [<on_ground> <ias_kt> <vs_fpm> [<engines_running>]]]" (magvar
// since v0.3.3, the rest since v0.4.0), nil if empty or malformed.
func parseSelfPos(value string) *MapPosition {
	f := strings.Fields(value)
	if len(f) != 5 && len(f) != 6 && len(f) != 9 && len(f) != 10 {
		return nil
	}
	var v [10]float64
	for i := range f {
		x, err := strconv.ParseFloat(f[i], 64)
		if err != nil {
			return nil
		}
		v[i] = x
	}
	return &MapPosition{Lat: v[0], Lon: v[1], AltFt: v[2], Heading: v[3], GroundspeedKt: v[4], MagVar: v[5],
		HasFlight: len(f) >= 9, OnGround: v[6] != 0, IasKt: v[7], VsFpm: v[8],
		HasEngine: len(f) == 10, EnginesRunning: v[9] != 0}
}

// parsePeerPos decodes PEER_POS "<id>:<lat>:<lon>:<alt_ft>:<heading>;...".
// Never nil, malformed entries skipped.
func parsePeerPos(value string) []MapPosition {
	out := []MapPosition{}
	if value == "" {
		return out
	}
	for _, entry := range strings.Split(value, ";") {
		f := strings.Split(entry, ":")
		if len(f) != 5 {
			continue
		}
		id, err := strconv.ParseUint(f[0], 10, 32)
		if err != nil {
			continue
		}
		var v [4]float64
		ok := true
		for i := 0; i < 4; i++ {
			x, err := strconv.ParseFloat(f[i+1], 64)
			if err != nil {
				ok = false
				break
			}
			v[i] = x
		}
		if ok {
			out = append(out, MapPosition{ID: uint32(id), Lat: v[0], Lon: v[1], AltFt: v[2], Heading: v[3]})
		}
	}
	return out
}

// parsePeerPath decodes formation_peer_path's "<sender_id>:<direct|relay>;..."
// sub-field.
func parsePeerPath(encoded string) map[uint32]string {
	if encoded == "" {
		return nil
	}
	out := map[uint32]string{}
	for _, entry := range strings.Split(encoded, ";") {
		idStr, path, found := strings.Cut(entry, ":")
		if !found || (path != "direct" && path != "relay") {
			continue
		}
		id, err := strconv.ParseUint(idStr, 10, 32)
		if err != nil {
			continue
		}
		out[uint32(id)] = path
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// parsePeerLossPct decodes the "formation_peer_loss_pct" sub-field's own
// "<sender_id>:<pct>;<sender_id>:<pct>;..." format - same shape as
// control_listener.h's top-level PEERS line, just nested one level here
// since LINK_QUALITY packs several independent readings onto one line.
func parsePeerLossPct(encoded string) map[uint32]int {
	if encoded == "" {
		return nil
	}
	out := map[uint32]int{}
	for _, entry := range strings.Split(encoded, ";") {
		idStr, pctStr, found := strings.Cut(entry, ":")
		if !found {
			continue
		}
		id, err := strconv.ParseUint(idStr, 10, 32)
		if err != nil {
			continue
		}
		pct, err := strconv.Atoi(pctStr)
		if err != nil {
			continue
		}
		out[uint32(id)] = pct
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// ListenForStatus blocks forever applying every status push the plugin
// sends to 127.0.0.1:companionPort. Run it in a goroutine.
//
// Keeps retrying the bind instead of giving up on the first failure: right
// after "Update & Restart" the new process starts while the old one may
// still hold the port for a moment, and a single failed attempt used to
// leave the freshly updated app permanently without plugin status.
func (c *PluginClient) ListenForStatus() {
	addr := net.UDPAddr{Port: companionPort, IP: net.ParseIP("127.0.0.1")}
	var conn *net.UDPConn
	for attempt := 0; ; attempt++ {
		var err error
		conn, err = net.ListenUDP("udp", &addr)
		if err == nil {
			break
		}
		if attempt == 0 {
			log.Printf("failed to listen for plugin status on :%d (retrying): %v", companionPort, err)
		}
		time.Sleep(500 * time.Millisecond)
	}
	defer conn.Close()

	// Max UDP payload: with learned datarefs and many peers' positions the
	// status can grow well past a few KB.
	buf := make([]byte, 65536)
	for {
		n, _, err := conn.ReadFromUDP(buf)
		if err != nil {
			continue
		}
		c.applyStatusMessage(string(buf[:n]))
	}
}

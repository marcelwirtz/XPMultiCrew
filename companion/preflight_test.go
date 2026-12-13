package main

import (
	"net"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

func itemByID(items []CheckItem, id string) *CheckItem {
	for i := range items {
		if items[i].ID == id {
			return &items[i]
		}
	}
	return nil
}

func TestPreflightAllGood(t *testing.T) {
	rtt := int64(40)
	items := buildPreflight(preflightInput{
		XPlanePath: "/x", PathExists: true, Installed: "v0.5.5", Available: "v0.5.5", Running: "v0.5.5", SimReady: true,
		Csl: "3 model(s) loaded", DirectP2P: true, Formation: "connected",
		Servers: []serverProbe{{Label: "home", HostPort: "example.org:45000", OK: true, RttMs: 30}},
		Peers:   []FormationPeer{{ID: 7, ICAO: "C172", Callsign: "BUDDY", Protocol: ownPacketProtocol}},
		Link:    LinkQuality{FormationServerRttMs: &rtt, FormationPeerLossPct: map[uint32]int{7: 1}, FormationPeerPath: map[uint32]string{7: "direct"}},
	})
	if got := overallStatus(items); got != "ok" {
		t.Fatalf("overall %s: %+v", got, items)
	}
	if p := itemByID(items, "peer"); p == nil || !strings.Contains(p.Detail, "direct") || !strings.Contains(p.Detail, "1 %") {
		t.Fatalf("peer %+v", p)
	}
}

func TestPreflightProblems(t *testing.T) {
	cases := []struct {
		name   string
		in     preflightInput
		id     string
		status string
		action string
	}{
		{"no folder", preflightInput{}, "xplane", "fail", "setup"},
		{"folder gone", preflightInput{XPlanePath: "/x"}, "xplane", "fail", "setup"},
		{"not installed", preflightInput{XPlanePath: "/x", PathExists: true, Available: "v0.5.5"}, "plugin", "fail", "install"},
		{"old install", preflightInput{XPlanePath: "/x", PathExists: true, Installed: "v0.5.3", Available: "v0.5.5"}, "plugin", "warn", "install"},
		{"app older than install", preflightInput{XPlanePath: "/x", PathExists: true, Installed: "v0.5.5", Available: "v0.4.7-dirty"}, "plugin", "warn", ""},
		{"duplicates", preflightInput{XPlanePath: "/x", PathExists: true, Installed: "v1", Available: "v1", Duplicates: []string{"FlyTogether"}}, "duplicates", "warn", ""},
		{"restart needed", preflightInput{XPlanePath: "/x", PathExists: true, Installed: "v0.5.5", Available: "v0.5.5", Running: "v0.5.4"}, "running", "warn", ""},
		{"not running", preflightInput{}, "running", "info", ""},
		{"no models", preflightInput{Running: "v1", Csl: "0 model(s) loaded"}, "csl", "fail", "reload-csl"},
		{"csl error", preflightInput{Running: "v1", Csl: "error: no CSL folder"}, "csl", "fail", "reload-csl"},
		{"no server", preflightInput{}, "server", "warn", ""},
		{"server down", preflightInput{Servers: []serverProbe{{HostPort: "a:1", Err: "no answer"}}}, "server", "warn", ""},
		{"p2p off", preflightInput{}, "p2p", "info", ""},
		{"old buddy", preflightInput{Peers: []FormationPeer{{ID: 1, Protocol: ownPacketProtocol - 1}}}, "peer", "warn", ""},
		{"newer buddy", preflightInput{Peers: []FormationPeer{{ID: 1, Protocol: ownPacketProtocol + 1}}}, "peer", "warn", ""},
		{"lossy buddy", preflightInput{Peers: []FormationPeer{{ID: 1}}, Link: LinkQuality{FormationPeerLossPct: map[uint32]int{1: 25}}}, "peer", "warn", ""},
		{"unknown buddy version", preflightInput{Peers: []FormationPeer{{ID: 1}}}, "peer", "ok", ""},
		{"plugin fast", preflightInput{Running: "v1", Perf: &PluginPerf{AvgUs: 300, MaxUs: 2000, Frames: 300}}, "perf", "ok", ""},
		{"plugin slow", preflightInput{Running: "v1", Perf: &PluginPerf{AvgUs: 2500, MaxUs: 9000, Frames: 300}}, "perf", "warn", ""},
		{"plugin spike", preflightInput{Running: "v1", Perf: &PluginPerf{AvgUs: 300, MaxUs: 40000, Frames: 300}}, "perf", "warn", ""},
		{"sc mismatch", preflightInput{ScMismatch: "you: A320, master: B738"}, "sc", "fail", ""},
		{"not connected", preflightInput{Running: "v1"}, "session", "info", ""},
	}
	for _, c := range cases {
		it := itemByID(buildPreflight(c.in), c.id)
		if it == nil || it.Status != c.status || it.Action != c.action {
			t.Errorf("%s: got %+v", c.name, it)
		}
		if it != nil && it.Status != "ok" && it.Status != "info" && it.Fix == "" {
			t.Errorf("%s: no fix given", c.name)
		}
	}
}

func TestProbeRendezvous(t *testing.T) {
	srv, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	go func() {
		buf := make([]byte, 2048)
		n, addr, err := srv.ReadFromUDP(buf)
		if err != nil || !strings.Contains(string(buf[:n]), `"join_session"`) {
			return
		}
		_, _ = srv.WriteToUDP([]byte(`{"type":"error","message":"no such session: PREFLIGHT-CHECK"}`), addr)
	}()
	if _, err := probeRendezvous(srv.LocalAddr().String(), 2*time.Second); err != nil {
		t.Fatalf("probe: %v", err)
	}

	silent, _ := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
	defer silent.Close()
	if _, err := probeRendezvous(silent.LocalAddr().String(), 300*time.Millisecond); err == nil {
		t.Fatal("a silent server passed")
	}
	if _, err := probeRendezvous("no-port", time.Second); err == nil {
		t.Fatal("bad address passed")
	}
}

// The constants mirror the plugin's and the server's - keep them in step.
func TestPreflightProtocolConstantsMatch(t *testing.T) {
	h, err := os.ReadFile("../netcore/include/flytogether/aircraft_state.h")
	if err != nil {
		t.Skip("netcore not next to the companion")
	}
	m := regexp.MustCompile(`kAircraftStateProtocolVersion = (\d+);`).FindSubmatch(h)
	if m == nil || string(m[1]) != itoa(ownPacketProtocol) {
		t.Fatalf("netcore says %s, ownPacketProtocol is %d", m, ownPacketProtocol)
	}
	p, err := os.ReadFile("../server/protocol.go")
	if err != nil {
		t.Skip("server not next to the companion")
	}
	m = regexp.MustCompile(`const ProtocolVersion = (\d+)`).FindSubmatch(p)
	if m == nil || string(m[1]) != itoa(rendezvousClientVersion) {
		t.Fatalf("server says %s, rendezvousClientVersion is %d", m, rendezvousClientVersion)
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestParseFormationPeersProtocol(t *testing.T) {
	got := parseFormationPeers("5:C172:BUDDY:3;6:A320:X:Y;7:B738")
	if len(got) != 3 {
		t.Fatalf("%+v", got)
	}
	byID := map[uint32]FormationPeer{}
	for _, p := range got {
		byID[p.ID] = p
	}
	if byID[5].Callsign != "BUDDY" || byID[5].Protocol != 3 || byID[6].Callsign != "X:Y" || byID[6].Protocol != 0 || byID[7].Protocol != 0 {
		t.Fatalf("%+v", byID)
	}
}

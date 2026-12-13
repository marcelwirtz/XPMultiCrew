package main

import (
	"fmt"
	"strings"
	"testing"
)

// A trimmed OFP in SimBrief's json=1 shape: numbers as strings, navlog
// fixes as an array.
func simbriefSample(fixes int) string {
	var fx []string
	for i := 0; i < fixes; i++ {
		kind := "wpt"
		ident := fmt.Sprintf("WP%03d", i)
		switch i {
		case 1:
			ident, kind = "TOC", "ltlg"
		case 2:
			ident, kind = "FFM", "vor"
		}
		fx = append(fx, fmt.Sprintf(`{"ident":"%s","name":"Fix %d","type":"%s","pos_lat":"%f","pos_long":"%f","altitude_feet":"%d","via_airway":"UN850"}`,
			ident, i, kind, 50.0+float64(i)*0.05, 8.6+float64(i)*0.1, 35000))
	}
	return `{"fetch":{"status":"Success"},
	 "params":{"time_generated":"1765600000"},
	 "general":{"icao_airline":"DLH","flight_number":"123","route":"ANEKI1L ANEKI UN850 ...","initial_altitude":"35000","route_distance":"390"},
	 "origin":{"icao_code":"EDDF","name":"Frankfurt/Main","pos_lat":"50.033306","pos_long":"8.570456"},
	 "destination":{"icao_code":"LOWW","name":"Vienna","pos_lat":"48.110278","pos_long":"16.569722"},
	 "alternate":{"icao_code":"LOWL"},
	 "aircraft":{"icaocode":"A320"},
	 "navlog":{"fix":[` + strings.Join(fx, ",") + `]}}`
}

func TestParseSimbrief(t *testing.T) {
	p, err := parseSimbrief([]byte(simbriefSample(5)))
	if err != nil {
		t.Fatal(err)
	}
	if p.Origin != "EDDF" || p.Destination != "LOWW" || p.Alternate != "LOWL" || p.Callsign != "DLH123" || p.Aircraft != "A320" ||
		p.CruiseFt != 35000 || p.DistanceNm != 390 || p.Generated != 1765600000 {
		t.Fatalf("plan %+v", p)
	}
	if len(p.Fixes) != 7 || p.Fixes[0].Ident != "EDDF" || p.Fixes[0].Kind != "APT" || p.Fixes[6].Ident != "LOWW" {
		t.Fatalf("fixes %+v", p.Fixes)
	}
	if p.Fixes[2].Kind != "USR" || p.Fixes[3].Kind != "VOR" || p.Fixes[4].AltFt != 35000 {
		t.Fatalf("kinds %+v", p.Fixes[1:5])
	}
	r := simbriefRoute(p)
	if r.Name != "DLH123 EDDF-LOWW" || r.CruiseFt != 35000 || len(r.Waypoints) != 6 { // TOC dropped
		t.Fatalf("route %+v", r)
	}
	if _, err := encodeRoute(r); err != nil {
		t.Fatalf("route can't be shared: %v", err)
	}
}

func TestSimbriefLongRouteFitsSharing(t *testing.T) {
	p, err := parseSimbrief([]byte(simbriefSample(150)))
	if err != nil {
		t.Fatal(err)
	}
	r := simbriefRoute(p)
	if len(r.Waypoints) != maxRouteWaypoints || r.Waypoints[0].Ident != "EDDF" || r.Waypoints[len(r.Waypoints)-1].Ident != "LOWW" {
		t.Fatalf("%d waypoints, %s..%s", len(r.Waypoints), r.Waypoints[0].Ident, r.Waypoints[len(r.Waypoints)-1].Ident)
	}
	seen := map[string]bool{}
	for _, w := range r.Waypoints {
		if seen[w.Ident] {
			t.Fatalf("%s twice", w.Ident)
		}
		seen[w.Ident] = true
	}
	if _, err := encodeRoute(r); err != nil {
		t.Fatalf("route can't be shared: %v", err)
	}
}

func TestParseSimbriefErrors(t *testing.T) {
	for _, raw := range []string{`not json`, `{"fetch":{"status":"Error: Unknown UserID"}}`, `{"fetch":{"status":"Success"}}`,
		`{"origin":{"icao_code":""},"destination":{"icao_code":"LOWW"}}`} {
		if _, err := parseSimbrief([]byte(raw)); err == nil {
			t.Errorf("%s: no error", raw)
		}
	}
	// a single navlog fix comes as an object, not an array
	one := strings.Replace(simbriefSample(1), `"fix":[`, `"fix":`, 1)
	one = strings.Replace(one, `]}}`, `}}`, 1)
	p, err := parseSimbrief([]byte(one))
	if err != nil || len(p.Fixes) != 3 {
		t.Fatalf("single fix: %v %+v", err, p.Fixes)
	}
}

func TestSimbriefPlanForFlight(t *testing.T) {
	dir := t.TempDir()
	old := userConfigDir
	userConfigDir = func() (string, error) { return dir, nil }
	defer func() { userConfigDir = old }()

	keepSimbriefPlan(SimbriefPlan{Generated: 1000, Origin: "EDDF", Destination: "LOWW", Callsign: "OLD"})
	keepSimbriefPlan(SimbriefPlan{Generated: 9000, Origin: "EDDF", Destination: "LOWW", Callsign: "NEW"})
	keepSimbriefPlan(SimbriefPlan{Generated: 9500, Origin: "EDDF", Destination: "EGLL"})

	if p := simbriefPlanFor("EDDF", "LOWW", 9800); p == nil || p.Callsign != "NEW" {
		t.Fatalf("got %+v", p)
	}
	if p := simbriefPlanFor("EDDF", "LOWW", 2000); p == nil || p.Callsign != "OLD" {
		t.Fatalf("a plan made after the flight must not count: %+v", p)
	}
	if p := simbriefPlanFor("EDDF", "LOWW", 9000+4*86400); p != nil {
		t.Fatalf("plan too old still matched: %+v", p)
	}
	if p := simbriefPlanFor("LOWW", "EDDF", 9800); p != nil {
		t.Fatal("wrong direction matched")
	}
	for i := 0; i < simbriefKeepPlans+5; i++ {
		keepSimbriefPlan(SimbriefPlan{Generated: int64(20000 + i), Origin: "KJFK", Destination: "KBOS"})
	}
	if n := len(simbriefPlanNames(dir + "/xpmulticrew-companion/simbrief")); n != simbriefKeepPlans {
		t.Fatalf("%d plans kept", n)
	}
}

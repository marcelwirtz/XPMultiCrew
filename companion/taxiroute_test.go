package main

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

// A 2000 m runway 09/27 along y=0, a parallel taxiway A at y=-200 with
// connectors at both ends, and a stand south of the taxiway's middle.
func taxiTestAirport(t *testing.T, extra string) *AirportLayout {
	t.Helper()
	ll := func(x, y float64) string {
		p := localToLatLon(50, 8, x, y)
		return fmt.Sprintf("%.8f %.8f", p[0], p[1])
	}
	block := strings.Join([]string{
		"1   400 0 0 XTAX Taxi Field",
		"100 30.00 1 0 0.25 1 1 1 09  " + ll(0, 0) + "  0.00  0.00 3 10 1 1 27  " + ll(2000, 0) + "  0.00  0.00 3 10 1 1",
		"1201 " + ll(0, -200) + " both 0 T0",
		"1201 " + ll(1000, -200) + " both 1 T1",
		"1201 " + ll(2000, -200) + " both 2 T2",
		"1201 " + ll(0, 0) + " both 3 E0",
		"1201 " + ll(2000, 0) + " both 4 E2",
		"1202 0 1 twoway taxiway A",
		"1202 1 2 twoway taxiway A",
		"1202 0 3 twoway taxiway B",
		"1202 2 4 twoway taxiway C",
		"1202 3 4 twoway runway 09/27",
		"1300 " + ll(1000, -300) + " 0.0 tie_down props Stand 1",
		extra,
		"99",
	}, "\n")
	lay, err := parseAirportBlock(strings.NewReader(block), 50, 8)
	if err != nil {
		t.Fatal(err)
	}
	return lay
}

func TestTaxiRouteStandToRunway(t *testing.T) {
	lay := taxiTestAirport(t, "")
	r, err := planTaxiRoute(lay, TaxiRequest{FromStand: "Stand 1", ToRunway: "09"})
	if err != nil {
		t.Fatal(err)
	}
	if r.Target != "RWY 09" {
		t.Errorf("target %q", r.Target)
	}
	if got := strings.Join(r.Names, ","); got != "A,B" {
		t.Errorf("names %q, want A,B", got)
	}
	last := r.Points[len(r.Points)-1]
	if math.Abs(last[0]) > 1 || math.Abs(last[1]) > 1 {
		t.Errorf("should end at the 09 threshold, got %v", last)
	}
	if len(r.Stops) != 1 {
		t.Fatalf("want one stop bar, got %v", r.Stops)
	}
	stop := r.Points[r.Stops[0]]
	// 30 m wide: protected area 1.5 widths + 20 = 65 m, bar 2 m before.
	if math.Abs(stop[0]) > 1 || stop[1] > -64 || stop[1] < -70 {
		t.Errorf("stop bar at %v, want about (0,-67)", stop)
	}
	if r.LengthM < 1290 || r.LengthM > 1310 {
		t.Errorf("length %.0f, want ~1300 (100 stand + 1000 A + 200 B)", r.LengthM)
	}
	if len(r.LatLon) != len(r.Points) {
		t.Fatal("latLon must match points")
	}
	enc := encodeTaxiRoute(r)
	if strings.Count(enc, ",S") != 1 || strings.Count(enc, ";") != len(r.Points)-1 {
		t.Errorf("payload %q", enc)
	}
}

func TestTaxiRouteOtherEnd(t *testing.T) {
	lay := taxiTestAirport(t, "")
	r, err := planTaxiRoute(lay, TaxiRequest{FromStand: "Stand 1", ToRunway: "27"})
	if err != nil {
		t.Fatal(err)
	}
	last := r.Points[len(r.Points)-1]
	if math.Abs(last[0]-2000) > 1 || math.Abs(last[1]) > 1 {
		t.Errorf("should end at the 27 threshold, got %v", last)
	}
}

func TestTaxiRouteVacateToStand(t *testing.T) {
	lay := taxiTestAirport(t, "")
	// Landed on 27, rolling out at x=300: vacate via B, no stop bar for
	// the runway being vacated.
	p := localToLatLon(50, 8, 300, 0)
	r, err := planTaxiRoute(lay, TaxiRequest{FromLat: p[0], FromLon: p[1], ToStand: "Stand 1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Stops) != 0 {
		t.Errorf("no stop bar when vacating, got %v", r.Stops)
	}
	last := r.Points[len(r.Points)-1]
	if math.Abs(last[0]-1000) > 1 || math.Abs(last[1]+300) > 1 {
		t.Errorf("should end at the stand, got %v", last)
	}
	if r.Names[0] != "RWY 09/27" || r.Names[len(r.Names)-1] != "A" {
		t.Errorf("names %v", r.Names)
	}
}

func TestTaxiRouteOneway(t *testing.T) {
	// B one-way from the runway to the taxiway: departures to 09 must use C
	// and backtrack the runway.
	lay := taxiTestAirport(t, "")
	for i := range lay.graph.edges {
		e := &lay.graph.edges[i]
		if e.name == "B" {
			e.a, e.b, e.oneway = e.b, e.a, true // E0 -> T0 only
			if lay.graph.nodes[e.a][1] != 0 {
				e.a, e.b = e.b, e.a
			}
		}
	}
	r, err := planTaxiRoute(lay, TaxiRequest{FromStand: "Stand 1", ToRunway: "09"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(r.Names, ",") != "A,C,RWY 09/27" {
		t.Errorf("names %v, want A,C,RWY 09/27", r.Names)
	}
}

func TestTaxiRouteNotHere(t *testing.T) {
	lay := taxiTestAirport(t, "")
	p := localToLatLon(50, 8, 5000, 5000)
	if _, err := planTaxiRoute(lay, TaxiRequest{FromLat: p[0], FromLon: p[1], ToRunway: "09"}); err == nil {
		t.Fatal("far away should fail")
	}
}

package main

import (
	"math"
	"testing"
)

func exploredAirportsFixture() AirportData {
	return AirportData{
		Airports: [][]interface{}{
			{"EDDF", "Frankfurt", 50.03, 8.57, 1},
			{"EDFE", "Egelsbach", 49.98, 8.62, 1.0},      // ~3.5 NM from the track start: seen from above
			{"EDFZ", "Mainz", 49.97, 8.15, 1.0},          // ~16 NM off: not seen
			{"EDXC", "[X] Closed field", 50.0, 9.0, 1.0}, // closed: not counted
			{"EDHE", "Heliport", 50.0, 9.0, 17.0},        // heliport: not counted
			{"EDQM", "Hof", 50.29, 11.86, 1.0},           // on the way, ~0 NM
			{"LKKV", "Karlovy Vary", 50.20, 12.91, 1.0},
		},
		Details: map[string]AirportDetail{
			"EDDF": {Country: "DEU"}, "EDFE": {Country: "DEU"}, "EDFZ": {Country: "DEU"}, "EDXC": {Country: "DEU"},
			"EDHE": {Country: "DEU"}, "EDQM": {Country: "DEU"}, "LKKV": {Country: "CZE"},
		},
	}
}

func TestBuildExplored(t *testing.T) {
	entries := []LogbookEntry{{Departure: "EDDF", Arrival: "LKKV", Track: [][2]float64{{8.57, 50.03}, {11.86, 50.29}, {12.91, 50.20}}}}
	ex := buildExplored(entries, exploredAirportsFixture())
	if ex.Visited != 2 || ex.Overflown != 2 {
		t.Fatalf("visited %d overflown %d", ex.Visited, ex.Overflown)
	}
	if len(ex.Countries) != 2 || ex.Countries[0].ISO3 != "DEU" || ex.Countries[0].Total != 4 || ex.Countries[0].Visited != 1 || ex.Countries[0].Overflown != 2 {
		t.Fatalf("countries %+v", ex.Countries)
	}
	// ~185 NM long, 10 NM wide plus the round ends
	want := (185*10 + math.Pi*25) * 1.852 * 1.852
	if ex.AreaKm2 < want*0.8 || ex.AreaKm2 > want*1.25 {
		t.Fatalf("area %v km², want about %v", ex.AreaKm2, want)
	}
	again := buildExplored(append(entries, entries[0]), exploredAirportsFixture())
	if again.AreaKm2 != ex.AreaKm2 {
		t.Fatalf("flying the same route twice explored more: %v vs %v", again.AreaKm2, ex.AreaKm2)
	}

	aps := exploredAirports(entries, exploredAirportsFixture(), "DEU")
	status := map[string]int{}
	for _, a := range aps {
		status[a[0].(string)] = a[4].(int)
	}
	if len(aps) != 4 || status["EDDF"] != 2 || status["EDFE"] != 1 || status["EDFZ"] != 0 || status["EDQM"] != 1 {
		t.Fatalf("airports %v", status)
	}
}

func TestExploredEdgeCases(t *testing.T) {
	ex := buildExplored(nil, AirportData{})
	if ex.AreaKm2 != 0 || len(ex.Countries) != 0 || ex.Tracks == nil {
		t.Fatalf("empty %+v", ex)
	}
	// a reposition across the globe is no flight; near the pole and across
	// the date line nothing blows up
	far := []LogbookEntry{{Track: [][2]float64{{8.5, 50}, {-122, 37}, {179.99, 89.9}, {-179.99, 89.9}}}}
	if ex := buildExplored(far, AirportData{}); ex.AreaKm2 <= 0 || ex.AreaKm2 > 5000 {
		t.Fatalf("area %v", ex.AreaKm2)
	}
}

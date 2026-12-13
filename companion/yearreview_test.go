package main

import (
	"testing"
	"time"
)

func TestBuildYearReview(t *testing.T) {
	at := func(y int, m time.Month, d int) int64 { return time.Date(y, m, d, 18, 0, 0, 0, time.UTC).Unix() }
	entries := []LogbookEntry{
		{ID: "a", Start: at(2025, 6, 1), Icao: "C172", Departure: "EDDF", Arrival: "EDDF", AirborneMin: 60, Landings: 1},
		{ID: "b", Start: at(2026, 3, 2), Icao: "C172", Departure: "EDDF", Arrival: "LOWI", AirborneMin: 120, DistanceNm: 250, MaxAltFt: 9500, Landings: 1, BestScore: 80, Buddies: []string{"Marco"},
			Track: [][2]float64{{8.5, 50}, {11.3, 47.2}}},
		{ID: "c", Start: at(2026, 3, 9), Icao: "BE58", Departure: "LOWI", Arrival: "LSZS", AirborneMin: 45, DistanceNm: 80, MaxAltFt: 12000, Landings: 1, BestScore: 93, Night: true},
		{ID: "d", Start: at(2026, 7, 4), Icao: "C172", Departure: "LSZS", Arrival: "LOWI", AirborneMin: 50, DistanceNm: 80, MaxAltFt: 11000, Landings: 2, BestScore: 60, Buddies: []string{"Marco", "Jan"}},
	}
	yr := buildYearReview(entries, passportAirports(), 2026, time.UTC)

	if yr.Year != 2026 || yr.Flights != 3 || yr.Landings != 4 || yr.DistanceNm != 410 || yr.Hours != 3.6 {
		t.Fatalf("totals %+v", yr)
	}
	if len(yr.Years) != 2 || yr.Years[0] != 2026 || yr.Years[1] != 2025 {
		t.Fatalf("years %v", yr.Years)
	}
	if yr.MonthHours[2] != 2.8 || yr.MonthHours[6] != 0.8 || yr.BusiestMonth != 3 {
		t.Fatalf("months %v busiest %d", yr.MonthHours, yr.BusiestMonth)
	}
	if yr.Airports != 3 || yr.NewAirports != 2 || yr.FavAirport != "LOWI" || yr.FavVisits != 3 { // EDDF visited in 2025
		t.Fatalf("airports %d new %d fav %s x%d", yr.Airports, yr.NewAirports, yr.FavAirport, yr.FavVisits)
	}
	if len(yr.Countries) != 3 || yr.NewCountries != 2 { // DE from 2025, AT and CH new
		t.Fatalf("countries %+v new %d", yr.Countries, yr.NewCountries)
	}
	if len(yr.Aircraft) != 2 || yr.Aircraft[0].Icao != "C172" || yr.Aircraft[0].Flights != 2 || yr.Aircraft[0].Hours != 2.8 {
		t.Fatalf("aircraft %+v", yr.Aircraft)
	}
	if len(yr.Buddies) != 2 || yr.Buddies[0].Callsign != "Marco" || yr.Buddies[0].Hours != 2.8 || yr.TogetherHours != 2.8 {
		t.Fatalf("buddies %+v together %v", yr.Buddies, yr.TogetherHours)
	}
	if yr.Longest == nil || yr.Longest.FlightID != "b" || yr.Highest == nil || yr.Highest.Value != 12000 || yr.BestLanding == nil || yr.BestLanding.FlightID != "c" {
		t.Fatalf("records %+v %+v %+v", yr.Longest, yr.Highest, yr.BestLanding)
	}
	if yr.NightLandings != 1 || yr.Butters != 1 || len(yr.Tracks) != 1 || yr.First != entries[1].Start || yr.Last != entries[3].Start {
		t.Fatalf("misc %+v", yr)
	}
	if yr.BadgesUp == 0 {
		t.Fatal("no badges levelled up in 2026")
	}

	empty := buildYearReview(entries, passportAirports(), 2024, time.UTC)
	if empty.Flights != 0 || empty.BusiestMonth != 0 || empty.Longest != nil || len(empty.Years) != 2 {
		t.Fatalf("empty year %+v", empty)
	}
}

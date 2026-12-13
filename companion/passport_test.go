package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

func passportAirports() AirportData {
	return AirportData{
		Airports: [][]interface{}{
			{"EDDF", "Frankfurt", 50.03, 8.57, 1.0},
			{"LOWI", "Innsbruck", 47.26, 11.34, 1.0},
			{"LSZS", "Samedan", 46.53, 9.88, 1.0},
			{"EDXX", "No metadata", 50.0, 9.0, 1.0},
			{"SEAP", "Lake", 47.0, 9.0, 16.0},
		},
		Details: map[string]AirportDetail{
			"EDDF": {ElevationFt: 364, Country: "DEU"},
			"LOWI": {ElevationFt: 1906, Country: "AUT"},
			"LSZS": {ElevationFt: 5600, Country: "CHE"},
			"EDXX": {ElevationFt: 500},
			"SEAP": {ElevationFt: 1300, Country: "CHE"},
		},
		RunwayGeometry: []RunwayGeometry{
			// ~1,850 m and ~555 m long
			{Airport: "EDDF", Ends: [2]RunwayEnd{{Lat: 50.0, Lon: 8.5}, {Lat: 50.0166, Lon: 8.5}}},
			{Airport: "LSZS", Ends: [2]RunwayEnd{{Lat: 46.5, Lon: 9.8}, {Lat: 46.505, Lon: 9.8}}},
		},
	}
}

func badgeByID(p Passport, id string) PassportBadge {
	for _, b := range p.Badges {
		if b.ID == id {
			return b
		}
	}
	return PassportBadge{}
}

func TestBuildPassport(t *testing.T) {
	entries := []LogbookEntry{
		// given out of order on purpose
		{ID: "3", Start: 3000, Icao: "C172", Departure: "LOWI", Arrival: "LSZS", AirborneMin: 50, DistanceNm: 80, MaxAltFt: 11000, Landings: 1, BestScore: 95, Buddies: []string{"Marco"}},
		{ID: "1", Start: 1000, Icao: "C172", Departure: "EDDF", Arrival: "EDDF", AirborneMin: 60, DistanceNm: 100, MaxAltFt: 4000, Landings: 2, BestScore: 70,
			Track: [][2]float64{{-0.5, 51.0}, {0.5, 51.2}}},
		{ID: "2", Start: 2000, Icao: "PA28", Departure: "EDDF", Arrival: "LOWI", AirborneMin: 130, DistanceNm: 250, MaxAltFt: 9500, Landings: 1, Night: true, Buddies: []string{"Marco"}},
		{ID: "4", Start: 4000, Icao: "C172", Departure: "LSZS", Arrival: "SEAP", AirborneMin: 20, DistanceNm: 20, Landings: 1},
	}
	p := buildPassport("Pyro", entries, passportAirports(), time.Unix(5000, 0))

	if p.Flights != 4 || p.Since != 1000 || p.Callsign != "Pyro" {
		t.Fatalf("flights %d since %d", p.Flights, p.Since)
	}
	if len(p.Stamps) != 3 || p.Stamps[0].ISO3 != "DEU" || p.Stamps[1].ISO3 != "AUT" || p.Stamps[2].ISO3 != "CHE" {
		t.Fatalf("stamps %+v", p.Stamps)
	}
	if p.Stamps[1].First != 2000 || p.Stamps[1].Airport != "LOWI" || p.Stamps[1].ISO2 != "AT" || p.Stamps[1].FlightID != "2" {
		t.Fatalf("Austria stamp %+v", p.Stamps[1])
	}
	if p.Stamps[2].Airports != 2 { // LSZS and the seaplane base
		t.Fatalf("Switzerland airports = %d", p.Stamps[2].Airports)
	}
	if len(p.Continents) != 1 || p.Continents[0] != "Europe" {
		t.Fatalf("continents %v", p.Continents)
	}

	checks := map[string]struct {
		value float64
		level int
	}{
		"countries":  {3, 1},
		"borders":    {2, 1}, // DE->AT, AT->CH
		"together":   {2, 0},
		"buddies":    {1, 1},
		"butter":     {1, 1},
		"night":      {1, 1},
		"types":      {2, 0},
		"mountain":   {5600, 2},
		"altitude":   {11000, 1},
		"endurance":  {2.2, 1},
		"longest":    {250, 1},
		"shortfield": {555, 2},
		"seaplane":   {1, 1},
		"meridian":   {1, 1},
		"equator":    {0, 0},
	}
	for id, want := range checks {
		b := badgeByID(p, id)
		if b.ID == "" {
			t.Fatalf("badge %s missing", id)
		}
		if (b.Value < want.value-1 || b.Value > want.value+1) || b.Level != want.level {
			t.Errorf("%s: value %v level %d, want ~%v level %d", id, b.Value, b.Level, want.value, want.level)
		}
	}
	if b := badgeByID(p, "mountain"); b.Achieved != 3000 || b.FlightID != "3" {
		t.Errorf("mountain achieved %d by %q, want flight 3", b.Achieved, b.FlightID)
	}
	if p.Score <= 0 || p.MaxScore <= p.Score {
		t.Errorf("score %d / %d", p.Score, p.MaxScore)
	}
}

func TestPassportEmptyLogbook(t *testing.T) {
	p := buildPassport("Me", nil, AirportData{}, time.Unix(1, 0))
	if p.Flights != 0 || len(p.Stamps) != 0 || len(p.Badges) != len(badgeDefs) || p.Score != 0 {
		t.Fatalf("unexpected %+v", p)
	}
	if b := badgeByID(p, "shortfield"); b.Level != 0 {
		t.Fatalf("no runway yet must not count as a short one: %+v", b)
	}
}

func TestPassportCodeRoundTrip(t *testing.T) {
	p := buildPassport("Marco", []LogbookEntry{{ID: "x", Start: 10, Departure: "EDDF", Arrival: "LOWI", Landings: 1, AirborneMin: 90}}, passportAirports(), time.Unix(20, 0))
	code, err := passportCode(p)
	if err != nil {
		t.Fatal(err)
	}
	back, err := parsePassportCode(" " + code[:20] + "\n" + code[20:] + " ")
	if err != nil {
		t.Fatal(err)
	}
	if back.Callsign != "Marco" || len(back.Stamps) != 2 || back.Stamps[0].FlightID != "" || back.Score != p.Score {
		t.Fatalf("round trip %+v", back)
	}
	if _, err := parsePassportCode("XPMCTOUR1:abc"); err == nil {
		t.Fatal("a tour code must not parse as a passport")
	}
}

func TestBuddyPassportStore(t *testing.T) {
	dir := t.TempDir()
	old := userConfigDir
	userConfigDir = func() (string, error) { return dir, nil }
	defer func() { userConfigDir = old }()

	p := buildPassport("Marco/../x", nil, AirportData{}, time.Unix(1, 0))
	if err := saveBuddyPassport(p); err != nil {
		t.Fatal(err)
	}
	p.Flights = 7
	if err := saveBuddyPassport(p); err != nil { // replaces, not adds
		t.Fatal(err)
	}
	list, err := listBuddyPassports()
	if err != nil || len(list) != 1 || list[0].Flights != 7 {
		t.Fatalf("list %+v %v", list, err)
	}
	if entries, _ := os.ReadDir(dir + "/xpmulticrew-companion/passports"); len(entries) != 1 || entries[0].Name() != "Marco_x.json" {
		t.Fatalf("files %v", entries)
	}
	if err := deleteBuddyPassport(p.Callsign); err != nil {
		t.Fatal(err)
	}
	if list, _ := listBuddyPassports(); len(list) != 0 {
		t.Fatalf("not deleted: %+v", list)
	}
}

func TestParseAptDatCountries(t *testing.T) {
	apt := `I
1200 test
1 364 0 0 EDDF Frankfurt
1302 country DEU
1302 datum_lat 50.0
1302 datum_lon 8.5
1 300 0 0 EDFE Egelsbach
1302 country Germany (free text)
1302 datum_lat 49.9
1302 datum_lon 8.6
1 500 0 0 EHAM Schiphol
1302 country NLD Netherlands
1302 datum_lat 52.3
1302 datum_lon 4.7
1 1069 0 0 N96 Bellefonte
1302 region_code K6
1302 datum_lat 40.8
1302 datum_lon -77.6
1 80 0 0 KFRG Republic
1302 country USA
1302 region_code K6
1302 datum_lat 40.7
1302 datum_lon -73.4
99
`
	data, err := parseAptDat(strings.NewReader(apt))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"EDDF": "DEU", "EDFE": "DEU", "EHAM": "NLD", "N96": "USA", "KFRG": "USA"}
	for id, c := range want {
		if got := data.Details[id].Country; got != c {
			t.Errorf("%s: country %q, want %q", id, got, c)
		}
		if data.Details[id].Region != "" {
			t.Errorf("%s: region kept after parsing", id)
		}
	}
}

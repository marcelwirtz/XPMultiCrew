package main

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Pilot passport: built from the logbook (logbook.go) - a stamp for every
// country landed in, and badges in up to three levels (bronze, silver,
// gold) for hours, landings, mountain airfields, night landings and so on.
// A passport is shared as a code to paste, so buddies can put theirs side
// by side; imported ones are kept in the config folder.

// PassportStamp is one country.
type PassportStamp struct {
	ISO3      string `json:"iso3"`
	ISO2      string `json:"iso2"`
	Name      string `json:"name"`
	Continent string `json:"continent"`
	First     int64  `json:"first"`   // first landing there
	Airport   string `json:"airport"` // where
	FlightID  string `json:"flightId,omitempty"`
	Airports  int    `json:"airports"` // different airports there
}

// PassportBadge is one badge with its levels.
type PassportBadge struct {
	ID       string    `json:"id"`
	Icon     string    `json:"icon"`
	Title    string    `json:"title"`
	Desc     string    `json:"desc"`
	Unit     string    `json:"unit"`
	Tiers    []float64 `json:"tiers"` // 1 (single) or 3 (bronze, silver, gold)
	Lower    bool      `json:"lower"` // smaller is better (shortest runway)
	Value    float64   `json:"value"`
	Level    int       `json:"level"` // tiers reached
	Achieved int64     `json:"achieved,omitempty"`
	FlightID string    `json:"flightId,omitempty"`
}

// Passport is one pilot's passport.
type Passport struct {
	Callsign   string          `json:"callsign"`
	Since      int64           `json:"since"` // first recorded flight
	Updated    int64           `json:"updated"`
	Flights    int             `json:"flights"`
	Hours      float64         `json:"hours"`
	Stamps     []PassportStamp `json:"stamps"`     // in the order first visited
	Continents []string        `json:"continents"` // names
	Badges     []PassportBadge `json:"badges"`
	Score      int             `json:"score"` // badge levels reached, for the comparison
	MaxScore   int             `json:"maxScore"`
}

const passportCodeMagic = "XPMCPASS1:"

// passportState is what the badges are computed from, accumulated over the
// flights in order.
type passportState struct {
	minutes, nm                float64
	landings, together, nights int
	butters, borders           int
	airports, types, buddies   map[string]bool
	countries, continents      map[string]bool
	longestNm, longestMin      float64
	highestFt, highestFieldFt  float64
	shortestRwyM               float64
	seaplane, heliport         bool
	equator, arctic, meridian  bool
}

type badgeDef struct {
	id, icon, title, desc, unit string
	tiers                       []float64
	lower                       bool
	value                       func(s *passportState) float64
}

func flag(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

var badgeDefs = []badgeDef{
	{"hours", "⏱", "Hours in the air", "Total time airborne", "h", []float64{10, 50, 200}, false, func(s *passportState) float64 { return s.minutes / 60 }},
	{"landings", "🛬", "Landings", "Every touchdown counts", "", []float64{25, 100, 500}, false, func(s *passportState) float64 { return float64(s.landings) }},
	{"airports", "📍", "Airport collector", "Different airports landed at", "", []float64{10, 50, 150}, false, func(s *passportState) float64 { return float64(len(s.airports)) }},
	{"countries", "🌍", "Globetrotter", "Countries in your passport", "", []float64{3, 10, 25}, false, func(s *passportState) float64 { return float64(len(s.countries)) }},
	{"continents", "🧭", "Continents", "Continents landed on", "", []float64{2, 4, 6}, false, func(s *passportState) float64 { return float64(len(s.continents)) }},
	{"borders", "🛂", "Border crosser", "Flights from one country to another", "", []float64{1, 10, 25}, false, func(s *passportState) float64 { return float64(s.borders) }},
	{"together", "🤝", "Crew", "Flights together with a buddy", "", []float64{5, 25, 100}, false, func(s *passportState) float64 { return float64(s.together) }},
	{"buddies", "👥", "Wingmen", "Different buddies flown with", "", []float64{1, 3, 5}, false, func(s *passportState) float64 { return float64(len(s.buddies)) }},
	{"butter", "🧈", "Butter", "Landings rated 90 points or better", "", []float64{1, 10, 50}, false, func(s *passportState) float64 { return float64(s.butters) }},
	{"night", "🌙", "Night owl", "Landings in the dark", "", []float64{1, 10, 50}, false, func(s *passportState) float64 { return float64(s.nights) }},
	{"distance", "🌐", "Around the world", "Total distance - once around the equator is 21,600 NM", "NM", []float64{1000, 10000, 21600}, false, func(s *passportState) float64 { return s.nm }},
	{"longest", "📏", "Long haul", "Longest single flight", "NM", []float64{200, 500, 1000}, false, func(s *passportState) float64 { return s.longestNm }},
	{"endurance", "☕", "Endurance", "Longest time in the air in one flight", "h", []float64{2, 4, 8}, false, func(s *passportState) float64 { return s.longestMin / 60 }},
	{"altitude", "🏔", "High flyer", "Highest altitude flown", "ft", []float64{10000, 18000, 30000}, false, func(s *passportState) float64 { return s.highestFt }},
	{"mountain", "⛰", "Mountain pilot", "Highest airfield landed at", "ft", []float64{2000, 5000, 8000}, false, func(s *passportState) float64 { return s.highestFieldFt }},
	{"shortfield", "🌾", "Bush pilot", "Shortest runway landed on (the airport's longest)", "m", []float64{800, 600, 400}, true, func(s *passportState) float64 { return s.shortestRwyM }},
	{"types", "✈", "Type rating", "Different aircraft types flown", "", []float64{3, 10, 20}, false, func(s *passportState) float64 { return float64(len(s.types)) }},
	{"seaplane", "🌊", "Splashdown", "Landed at a seaplane base", "", []float64{1}, false, func(s *passportState) float64 { return flag(s.seaplane) }},
	{"heliport", "🚁", "Helipad", "Landed at a heliport", "", []float64{1}, false, func(s *passportState) float64 { return flag(s.heliport) }},
	{"meridian", "🕛", "Prime meridian", "Crossed 0° longitude", "", []float64{1}, false, func(s *passportState) float64 { return flag(s.meridian) }},
	{"equator", "🌴", "Line crossing", "Crossed the equator", "", []float64{1}, false, func(s *passportState) float64 { return flag(s.equator) }},
	{"arctic", "❄", "Polar circle", "Flew beyond the Arctic or Antarctic Circle", "", []float64{1}, false, func(s *passportState) float64 { return flag(s.arctic) }},
}

func badgeLevel(d badgeDef, v float64) int {
	n := 0
	for _, t := range d.tiers {
		if (!d.lower && v >= t) || (d.lower && v > 0 && v <= t) {
			n++
		}
	}
	return n
}

// buildPassport makes the passport from the logbook entries (any order) -
// pure, see passport_test.go.
func buildPassport(callsign string, entries []LogbookEntry, airports AirportData, now time.Time) Passport {
	p := Passport{Callsign: callsign, Updated: now.Unix(), Stamps: []PassportStamp{}, Continents: []string{}, Badges: []PassportBadge{}}
	chrono := append([]LogbookEntry{}, entries...)
	sort.Slice(chrono, func(i, j int) bool { return chrono[i].Start < chrono[j].Start })

	kinds := map[string]int{}
	for _, a := range airports.Airports {
		if len(a) >= 5 {
			id, _ := a[0].(string)
			kinds[id] = int(toFloat(a[4]))
		}
	}
	rwy := longestRunways(airports.RunwayGeometry)
	s := &passportState{airports: map[string]bool{}, types: map[string]bool{}, buddies: map[string]bool{},
		countries: map[string]bool{}, continents: map[string]bool{}}
	badges := make([]PassportBadge, len(badgeDefs))
	for i, d := range badgeDefs {
		badges[i] = PassportBadge{ID: d.id, Icon: d.icon, Title: d.title, Desc: d.desc, Unit: d.unit, Tiers: d.tiers, Lower: d.lower}
	}
	stampIdx := map[string]int{}
	stampAirports := map[string]map[string]bool{}

	for _, e := range chrono {
		if p.Since == 0 {
			p.Since = e.Start
		}
		p.Flights++
		s.minutes += e.AirborneMin
		s.nm += e.DistanceNm
		s.landings += e.Landings
		if len(e.Buddies) > 0 {
			s.together++
		}
		for _, b := range e.Buddies {
			s.buddies[b] = true
		}
		if e.Night {
			s.nights++
		}
		if e.BestScore >= butterScore {
			s.butters++
		}
		if e.Icao != "" {
			s.types[strings.ToUpper(e.Icao)] = true
		}
		s.longestNm = math.Max(s.longestNm, e.DistanceNm)
		s.longestMin = math.Max(s.longestMin, e.AirborneMin)
		s.highestFt = math.Max(s.highestFt, e.MaxAltFt)
		for i := 1; i < len(e.Track); i++ {
			a, b := e.Track[i-1], e.Track[i]
			if (a[1] < 0) != (b[1] < 0) {
				s.equator = true
			}
			if (a[0] < 0) != (b[0] < 0) && math.Abs(a[0]) < 20 && math.Abs(b[0]) < 20 {
				s.meridian = true
			}
		}
		for _, pt := range e.Track {
			if math.Abs(pt[1]) >= 66.5634 {
				s.arctic = true
			}
		}

		// Airports landed at: the arrival, and the departure (you landed
		// there some time too - it's where the recording started).
		depCountry := airports.Details[e.Departure].Country
		arrCountry := airports.Details[e.Arrival].Country
		if e.Arrival != "" && e.Landings > 0 && depCountry != "" && arrCountry != "" && depCountry != arrCountry {
			s.borders++
		}
		for _, id := range []string{e.Departure, e.Arrival} {
			if id == "" {
				continue
			}
			s.airports[id] = true
			d, known := airports.Details[id]
			if !known {
				continue
			}
			s.highestFieldFt = math.Max(s.highestFieldFt, float64(d.ElevationFt))
			switch kinds[id] {
			case 16:
				s.seaplane = true
			case 17:
				s.heliport = true
			}
			if m := float64(rwy[id]); m > 0 && (s.shortestRwyM == 0 || m < s.shortestRwyM) {
				s.shortestRwyM = m
			}
			c, ok := countryByISO3(d.Country)
			if !ok {
				continue
			}
			s.countries[c.ISO3] = true
			s.continents[c.Continent] = true
			if stampAirports[c.ISO3] == nil {
				stampAirports[c.ISO3] = map[string]bool{}
				stampIdx[c.ISO3] = len(p.Stamps)
				p.Stamps = append(p.Stamps, PassportStamp{ISO3: c.ISO3, ISO2: c.ISO2, Name: c.Name, Continent: c.Continent,
					First: e.Start, Airport: id, FlightID: e.ID})
			}
			stampAirports[c.ISO3][id] = true
			p.Stamps[stampIdx[c.ISO3]].Airports = len(stampAirports[c.ISO3])
		}

		for i, d := range badgeDefs {
			v := d.value(s)
			if lvl := badgeLevel(d, v); lvl > badges[i].Level {
				badges[i].Level, badges[i].Achieved, badges[i].FlightID = lvl, e.Start, e.ID
			}
			badges[i].Value = v
		}
	}
	for i := range badges {
		badges[i].Value = math.Round(badges[i].Value*10) / 10
		p.Score += badges[i].Level
		p.MaxScore += len(badges[i].Tiers)
	}
	p.Badges = badges
	p.Hours = math.Round(s.minutes/6) / 10
	for _, k := range []string{"EU", "AS", "AF", "NA", "SA", "OC", "AN"} {
		if s.continents[k] {
			p.Continents = append(p.Continents, continentNames[k])
		}
	}
	return p
}

// --- Sharing ------------------------------------------------------------------

func passportCode(p Passport) (string, error) {
	share := p
	share.Stamps = append([]PassportStamp{}, p.Stamps...)
	for i := range share.Stamps {
		share.Stamps[i].FlightID = ""
	}
	share.Badges = append([]PassportBadge{}, p.Badges...)
	for i := range share.Badges {
		share.Badges[i].FlightID = ""
	}
	raw, err := json.Marshal(share)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(raw); err != nil {
		return "", err
	}
	if err := zw.Close(); err != nil {
		return "", err
	}
	return passportCodeMagic + base64.RawURLEncoding.EncodeToString(buf.Bytes()), nil
}

func parsePassportCode(code string) (Passport, error) {
	code = strings.Join(strings.Fields(code), "")
	payload, ok := strings.CutPrefix(code, passportCodeMagic)
	if !ok {
		return Passport{}, errors.New("that's not a passport code (it starts with " + passportCodeMagic + ")")
	}
	gz, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return Passport{}, errors.New("the passport code is damaged - copy it again")
	}
	zr, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		return Passport{}, errors.New("the passport code is damaged - copy it again")
	}
	raw, err := io.ReadAll(io.LimitReader(zr, 1<<20))
	if err != nil {
		return Passport{}, errors.New("the passport code is damaged - copy it again")
	}
	var p Passport
	if err := json.Unmarshal(raw, &p); err != nil || p.Badges == nil {
		return Passport{}, errors.New("the passport code doesn't contain a passport")
	}
	p.Callsign = strings.TrimSpace(p.Callsign)
	if p.Callsign == "" {
		p.Callsign = "Buddy"
	}
	if p.Stamps == nil {
		p.Stamps = []PassportStamp{}
	}
	if p.Continents == nil {
		p.Continents = []string{}
	}
	return p, nil
}

// --- Buddies' passports on disk -------------------------------------------------

var passportFileUnsafe = regexp.MustCompile(`[^A-Za-z0-9_-]+`)

func passportsDir() (string, error) {
	dir, err := userConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "xpmulticrew-companion", "passports"), nil
}

func passportFileName(callsign string) string {
	name := strings.Trim(passportFileUnsafe.ReplaceAllString(callsign, "_"), "_")
	if name == "" {
		name = "buddy"
	}
	if len(name) > 40 {
		name = name[:40]
	}
	return name + ".json"
}

// saveBuddyPassport keeps a buddy's passport (replacing their older one).
func saveBuddyPassport(p Passport) error {
	dir, err := passportsDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(dir, passportFileName(p.Callsign))
	if err := os.WriteFile(path+".tmp", raw, 0644); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

func listBuddyPassports() ([]Passport, error) {
	dir, err := passportsDir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []Passport{}, nil
		}
		return nil, err
	}
	out := []Passport{}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var p Passport
		if json.Unmarshal(raw, &p) == nil && p.Badges != nil {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Callsign) < strings.ToLower(out[j].Callsign) })
	return out, nil
}

func deleteBuddyPassport(callsign string) error {
	dir, err := passportsDir()
	if err != nil {
		return err
	}
	return os.Remove(filepath.Join(dir, passportFileName(callsign)))
}

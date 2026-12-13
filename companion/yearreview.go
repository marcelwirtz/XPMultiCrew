package main

import (
	"math"
	"sort"
	"strings"
	"time"
)

// Year in review: a "your year in the air" slideshow on the Logbook page,
// built from the logbook entries of one calendar year (local time).

// YearAircraft is one aircraft type in the year.
type YearAircraft struct {
	Icao    string  `json:"icao"`
	Flights int     `json:"flights"`
	Hours   float64 `json:"hours"`
}

// YearBuddy is one flying buddy in the year.
type YearBuddy struct {
	Callsign string  `json:"callsign"`
	Flights  int     `json:"flights"`
	Hours    float64 `json:"hours"`
}

// YearRecord is a record flight.
type YearRecord struct {
	Value    float64 `json:"value"`
	Route    string  `json:"route"`
	Date     int64   `json:"date"`
	FlightID string  `json:"flightId"`
}

// YearReview is one year.
type YearReview struct {
	Year          int             `json:"year"`
	Years         []int           `json:"years"` // every year with flights, newest first
	Flights       int             `json:"flights"`
	Hours         float64         `json:"hours"`
	DistanceNm    float64         `json:"distanceNm"`
	Landings      int             `json:"landings"`
	NightLandings int             `json:"nightLandings"`
	Butters       int             `json:"butters"`
	Airports      int             `json:"airports"`
	NewAirports   int             `json:"newAirports"` // never landed at before this year
	FavAirport    string          `json:"favAirport"`
	FavVisits     int             `json:"favVisits"`
	Countries     []PassportStamp `json:"countries"`    // landed in this year
	NewCountries  int             `json:"newCountries"` // first stamp this year
	MonthHours    [12]float64     `json:"monthHours"`
	BusiestMonth  int             `json:"busiestMonth"` // 1-12, 0 = none
	Aircraft      []YearAircraft  `json:"aircraft"`     // most hours first
	Buddies       []YearBuddy     `json:"buddies"`      // most hours first
	TogetherHours float64         `json:"togetherHours"`
	Longest       *YearRecord     `json:"longest,omitempty"`     // NM
	Highest       *YearRecord     `json:"highest,omitempty"`     // ft
	BestLanding   *YearRecord     `json:"bestLanding,omitempty"` // points
	First         int64           `json:"first"`
	Last          int64           `json:"last"`
	Tracks        [][][2]float64  `json:"tracks"`
	BadgesUp      int             `json:"badgesUp"` // passport badges that reached a new level this year
}

func entryRoute(e LogbookEntry) string {
	return strings.Trim(e.Departure+" → "+e.Arrival, " →")
}

// buildYearReview: the year's numbers - pure, see yearreview_test.go. loc
// decides which year (and month) a flight belongs to.
func buildYearReview(entries []LogbookEntry, airports AirportData, year int, loc *time.Location) YearReview {
	yr := YearReview{Year: year, Years: []int{}, Countries: []PassportStamp{}, Aircraft: []YearAircraft{}, Buddies: []YearBuddy{}, Tracks: [][][2]float64{}}
	chrono := append([]LogbookEntry{}, entries...)
	sort.Slice(chrono, func(i, j int) bool { return chrono[i].Start < chrono[j].Start })
	yearOf := func(e LogbookEntry) int { return time.Unix(e.Start, 0).In(loc).Year() }

	seenYears := map[int]bool{}
	visitedBefore := map[string]bool{}
	visits := map[string]int{}
	types := map[string]*YearAircraft{}
	buddies := map[string]*YearBuddy{}
	var minutes float64
	for _, e := range chrono {
		y := yearOf(e)
		if !seenYears[y] {
			seenYears[y] = true
			yr.Years = append(yr.Years, y)
		}
		if y != year {
			if y < year {
				for _, id := range []string{e.Departure, e.Arrival} {
					if id != "" {
						visitedBefore[id] = true
					}
				}
			}
			continue
		}
		if yr.First == 0 {
			yr.First = e.Start
		}
		yr.Last = e.Start
		yr.Flights++
		minutes += e.AirborneMin
		yr.DistanceNm += e.DistanceNm
		yr.Landings += e.Landings
		if e.Night {
			yr.NightLandings++
		}
		if e.BestScore >= butterScore {
			yr.Butters++
		}
		yr.MonthHours[time.Unix(e.Start, 0).In(loc).Month()-1] += e.AirborneMin / 60
		for _, id := range []string{e.Departure, e.Arrival} {
			if id == "" {
				continue
			}
			if visits[id] == 0 && !visitedBefore[id] {
				yr.NewAirports++
			}
			visits[id]++
		}
		if icao := strings.ToUpper(e.Icao); icao != "" {
			t := types[icao]
			if t == nil {
				t = &YearAircraft{Icao: icao}
				types[icao] = t
			}
			t.Flights++
			t.Hours += e.AirborneMin / 60
		}
		if len(e.Buddies) > 0 {
			yr.TogetherHours += e.AirborneMin / 60
		}
		for _, b := range e.Buddies {
			st := buddies[b]
			if st == nil {
				st = &YearBuddy{Callsign: b}
				buddies[b] = st
			}
			st.Flights++
			st.Hours += e.AirborneMin / 60
		}
		rec := func(r **YearRecord, v float64, better bool) {
			if *r == nil || better {
				*r = &YearRecord{Value: v, Route: entryRoute(e), Date: e.Start, FlightID: e.ID}
			}
		}
		if e.DistanceNm > 0 {
			rec(&yr.Longest, e.DistanceNm, yr.Longest != nil && e.DistanceNm > yr.Longest.Value)
		}
		if e.MaxAltFt > 0 {
			rec(&yr.Highest, e.MaxAltFt, yr.Highest != nil && e.MaxAltFt > yr.Highest.Value)
		}
		if e.BestScore >= 0 && e.Landings > 0 {
			rec(&yr.BestLanding, float64(e.BestScore), yr.BestLanding != nil && float64(e.BestScore) > yr.BestLanding.Value)
		}
		if len(e.Track) >= 2 {
			yr.Tracks = append(yr.Tracks, e.Track)
		}
	}
	sort.Slice(yr.Years, func(i, j int) bool { return yr.Years[i] > yr.Years[j] })

	yr.Hours = math.Round(minutes/6) / 10
	yr.DistanceNm = math.Round(yr.DistanceNm)
	yr.TogetherHours = math.Round(yr.TogetherHours*10) / 10
	yr.Airports = len(visits)
	ids := make([]string, 0, len(visits))
	for id := range visits {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if visits[id] > yr.FavVisits {
			yr.FavAirport, yr.FavVisits = id, visits[id]
		}
	}
	best := 0.0
	for m, h := range yr.MonthHours {
		yr.MonthHours[m] = math.Round(h*10) / 10
		if h > best {
			best, yr.BusiestMonth = h, m+1
		}
	}
	for _, t := range types {
		t.Hours = math.Round(t.Hours*10) / 10
		yr.Aircraft = append(yr.Aircraft, *t)
	}
	sort.Slice(yr.Aircraft, func(i, j int) bool {
		if yr.Aircraft[i].Hours != yr.Aircraft[j].Hours {
			return yr.Aircraft[i].Hours > yr.Aircraft[j].Hours
		}
		return yr.Aircraft[i].Icao < yr.Aircraft[j].Icao
	})
	for _, b := range buddies {
		b.Hours = math.Round(b.Hours*10) / 10
		yr.Buddies = append(yr.Buddies, *b)
	}
	sort.Slice(yr.Buddies, func(i, j int) bool {
		if yr.Buddies[i].Hours != yr.Buddies[j].Hours {
			return yr.Buddies[i].Hours > yr.Buddies[j].Hours
		}
		return yr.Buddies[i].Callsign < yr.Buddies[j].Callsign
	})

	// Countries and badge levels from the passport over all flights.
	pp := buildPassport("", chrono, airports, time.Now())
	yearCountries := map[string]bool{}
	for _, id := range ids {
		if c, ok := countryByISO3(airports.Details[id].Country); ok {
			yearCountries[c.ISO3] = true
		}
	}
	for _, s := range pp.Stamps {
		if !yearCountries[s.ISO3] {
			continue
		}
		yr.Countries = append(yr.Countries, s)
		if time.Unix(s.First, 0).In(loc).Year() == year {
			yr.NewCountries++
		}
	}
	for _, b := range pp.Badges {
		if b.Level > 0 && b.Achieved > 0 && time.Unix(b.Achieved, 0).In(loc).Year() == year {
			yr.BadgesUp++
		}
	}
	return yr
}

package main

import (
	"math"
	"sort"
	"strings"
)

// Explored: fog of war over the world map. Everything within
// exploredRadiusNm of a track you flew counts as explored - a ~10 NM wide
// swath along every flight. Counted on a grid of ~2x2 NM cells, so flying
// the same route twice doesn't explore more. Airports in the swath count
// as "seen from above", airports you took off or landed at as "visited".

const (
	exploredRadiusNm = 5.0
	exploredCellNm   = 2.0
	exploredRows     = 60 / exploredCellNm // cells per degree of latitude
	exploredMaxJump  = 250.0               // NM; a longer step between track points is a reposition, not flown
)

type exploredCell struct{ row, col int }

func exploredCellWidth(row int) float64 {
	lat := (float64(row) + 0.5) / exploredRows
	return (1 / exploredRows) / math.Max(math.Cos(lat*math.Pi/180), 0.05)
}

func exploredCellOf(lat, lon float64) exploredCell {
	row := int(math.Floor(lat * exploredRows))
	return exploredCell{row, int(math.Floor(lon / exploredCellWidth(row)))}
}

// exploredCells marks every cell whose centre lies within the radius of a
// track.
func exploredCells(tracks [][][2]float64) map[exploredCell]bool {
	cells := map[exploredCell]bool{}
	mark := func(lat, lon float64) {
		r0 := int(math.Floor(lat * exploredRows))
		span := int(math.Ceil(exploredRadiusNm/exploredCellNm)) + 1
		for row := r0 - span; row <= r0+span; row++ {
			w := exploredCellWidth(row)
			latc := (float64(row) + 0.5) / exploredRows
			c0 := int(math.Floor(lon / w))
			cspan := int(math.Ceil(exploredRadiusNm/(w*60*math.Max(math.Cos(latc*math.Pi/180), 0.05)))) + 1
			for col := c0 - cspan; col <= c0+cspan; col++ {
				lonc := (float64(col) + 0.5) * w
				if greatCircleNm(lat, lon, latc, lonc) <= exploredRadiusNm {
					cells[exploredCell{row, col}] = true
				}
			}
		}
	}
	for _, t := range tracks {
		for i, p := range t {
			if i == 0 {
				mark(p[1], p[0])
				continue
			}
			q := t[i-1]
			d := greatCircleNm(q[1], q[0], p[1], p[0])
			if d > exploredMaxJump || math.Abs(p[0]-q[0]) > 180 {
				mark(p[1], p[0])
				continue
			}
			steps := int(math.Ceil(d / 1.0)) // a sample every NM
			for s := 1; s <= steps; s++ {
				f := float64(s) / float64(steps)
				mark(q[1]+(p[1]-q[1])*f, q[0]+(p[0]-q[0])*f)
			}
		}
	}
	return cells
}

// ExploredCountry is the airport progress in one country.
type ExploredCountry struct {
	ISO3      string `json:"iso3"`
	ISO2      string `json:"iso2"`
	Name      string `json:"name"`
	Total     int    `json:"total"`     // airports (land, open)
	Visited   int    `json:"visited"`   // took off or landed there
	Overflown int    `json:"overflown"` // in the explored swath, not visited
}

// Explored is the whole picture.
type Explored struct {
	Flights   int               `json:"flights"`
	AreaKm2   float64           `json:"areaKm2"`
	Visited   int               `json:"visited"`
	Overflown int               `json:"overflown"`
	Countries []ExploredCountry `json:"countries"` // with any progress, most explored first
	Tracks    [][][2]float64    `json:"tracks"`    // [lon, lat]
	RadiusNm  float64           `json:"radiusNm"`
}

// countedAirport: a land airport that is open (X-Plane marks closed ones
// "[X]" in the name).
func countedAirport(a []interface{}) (ident string, lat, lon float64, ok bool) {
	if len(a) < 5 {
		return "", 0, 0, false
	}
	ident, _ = a[0].(string)
	name, _ := a[1].(string)
	lat, _ = a[2].(float64)
	lon, _ = a[3].(float64)
	kind := 0
	switch k := a[4].(type) {
	case int:
		kind = k
	case float64:
		kind = int(k)
	}
	return ident, lat, lon, kind == 1 && ident != "" && !strings.HasPrefix(strings.TrimSpace(name), "[X]")
}

func visitedIdents(entries []LogbookEntry) map[string]bool {
	v := map[string]bool{}
	for _, e := range entries {
		for _, id := range []string{e.Departure, e.Arrival} {
			if id != "" {
				v[id] = true
			}
		}
	}
	return v
}

func entryTracks(entries []LogbookEntry) [][][2]float64 {
	tracks := [][][2]float64{}
	for _, e := range entries {
		if len(e.Track) >= 2 {
			tracks = append(tracks, e.Track)
		}
	}
	return tracks
}

// buildExplored: pure, see explored_test.go.
func buildExplored(entries []LogbookEntry, airports AirportData) Explored {
	ex := Explored{Flights: len(entries), Countries: []ExploredCountry{}, Tracks: entryTracks(entries), RadiusNm: exploredRadiusNm}
	cells := exploredCells(ex.Tracks)
	ex.AreaKm2 = math.Round(float64(len(cells)) * math.Pow(exploredCellNm*1.852, 2))
	visited := visitedIdents(entries)

	byCountry := map[string]*ExploredCountry{}
	for _, a := range airports.Airports {
		ident, lat, lon, ok := countedAirport(a)
		if !ok {
			continue
		}
		c, known := countryByISO3(airports.Details[ident].Country)
		if !known {
			continue
		}
		st := byCountry[c.ISO3]
		if st == nil {
			st = &ExploredCountry{ISO3: c.ISO3, ISO2: c.ISO2, Name: c.Name}
			byCountry[c.ISO3] = st
		}
		st.Total++
		switch {
		case visited[ident]:
			st.Visited++
			ex.Visited++
		case cells[exploredCellOf(lat, lon)]:
			st.Overflown++
			ex.Overflown++
		}
	}
	for _, st := range byCountry {
		if st.Visited+st.Overflown > 0 {
			ex.Countries = append(ex.Countries, *st)
		}
	}
	sort.Slice(ex.Countries, func(i, j int) bool {
		a, b := ex.Countries[i], ex.Countries[j]
		if a.Visited+a.Overflown != b.Visited+b.Overflown {
			return a.Visited+a.Overflown > b.Visited+b.Overflown
		}
		return a.Name < b.Name
	})
	return ex
}

// exploredAirports lists a country's airports as [ident, name, lat, lon,
// status] with status 2 = visited, 1 = seen from above, 0 = not yet.
func exploredAirports(entries []LogbookEntry, airports AirportData, iso3 string) [][]interface{} {
	cells := exploredCells(entryTracks(entries))
	visited := visitedIdents(entries)
	out := [][]interface{}{}
	for _, a := range airports.Airports {
		ident, lat, lon, ok := countedAirport(a)
		if !ok || airports.Details[ident].Country != iso3 {
			continue
		}
		status := 0
		if visited[ident] {
			status = 2
		} else if cells[exploredCellOf(lat, lon)] {
			status = 1
		}
		out = append(out, []interface{}{ident, a[1], lat, lon, status})
	}
	return out
}

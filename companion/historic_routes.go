package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
)

// Historic routes: hand-written tours along real routes from aviation
// history (the Berlin Airlift, the US air mail, the Aéropostale...), each
// leg with its story and a flying tip. Starting one makes an ordinary tour
// (tours.go) - progress from the logbook, travel journal, share code - that
// remembers which historic route it came from, so the stories are filled
// in from the bundled file rather than stored or shared.

//go:embed historic_routes.json
var historicRoutesJSON []byte

// HistoricPoint is a place worth flying over on a leg (no runway there).
type HistoricPoint struct {
	Name string  `json:"name"`
	Lat  float64 `json:"lat"`
	Lon  float64 `json:"lon"`
}

// HistoricLeg is one leg of a historic route as written in the file.
type HistoricLeg struct {
	From     string          `json:"from"`
	To       string          `json:"to"`
	Title    string          `json:"title"`
	Story    string          `json:"story"`
	Tip      string          `json:"tip"`
	CruiseFt int             `json:"cruiseFt,omitempty"`
	Points   []HistoricPoint `json:"points,omitempty"`
}

// HistoricRoute is one route from the file.
type HistoricRoute struct {
	ID       string        `json:"id"`
	Title    string        `json:"title"`
	Era      string        `json:"era"`
	Region   string        `json:"region"`
	Summary  string        `json:"summary"`
	Intro    string        `json:"intro"`
	Aircraft string        `json:"aircraft"`
	CruiseFt int           `json:"cruiseFt"`
	Legs     []HistoricLeg `json:"legs"`

	// Filled in for the list (from apt.dat), not in the file.
	TotalNm float64  `json:"totalNm"`
	Missing []string `json:"missing,omitempty"` // airports this X-Plane doesn't have
}

var (
	historicOnce   sync.Once
	historicRoutes []HistoricRoute
	historicErr    error
)

func loadHistoricRoutes() ([]HistoricRoute, error) {
	historicOnce.Do(func() {
		historicErr = json.Unmarshal(historicRoutesJSON, &historicRoutes)
	})
	return historicRoutes, historicErr
}

func historicRouteByID(id string) (HistoricRoute, bool) {
	routes, err := loadHistoricRoutes()
	if err != nil {
		return HistoricRoute{}, false
	}
	for _, r := range routes {
		if r.ID == id {
			return r, true
		}
	}
	return HistoricRoute{}, false
}

// listHistoricRoutes returns the routes with their length, and which of
// their airports this X-Plane's apt.dat lacks.
func listHistoricRoutes(airports AirportData) ([]HistoricRoute, error) {
	routes, err := loadHistoricRoutes()
	if err != nil {
		return nil, err
	}
	out := make([]HistoricRoute, 0, len(routes))
	for _, r := range routes {
		r.Legs = append([]HistoricLeg{}, r.Legs...)
		r.TotalNm, r.Missing = 0, nil
		seen := map[string]bool{}
		var prev *RouteWaypoint
		for i, l := range r.Legs {
			for _, id := range []string{l.From, l.To} {
				if i > 0 && id == l.From {
					continue
				}
				w, ok := airportByIdent(airports, id)
				if !ok {
					if !seen[id] {
						seen[id] = true
						r.Missing = append(r.Missing, id)
					}
					prev = nil
					continue
				}
				if prev != nil {
					r.TotalNm += greatCircleNm(prev.Lat, prev.Lon, w.Lat, w.Lon)
				}
				prev = &w
			}
		}
		r.TotalNm = math.Round(r.TotalNm)
		out = append(out, r)
	}
	return out, nil
}

// historicTour makes a tour (not saved yet) from a historic route.
func historicTour(airports AirportData, id string, tasKt int, now time.Time) (Tour, error) {
	r, ok := historicRouteByID(id)
	if !ok {
		return Tour{}, fmt.Errorf("unknown historic route %q", id)
	}
	if tasKt < 40 {
		tasKt = 100
	}
	from, ok := airportByIdent(airports, r.Legs[0].From)
	if !ok {
		return Tour{}, fmt.Errorf("your X-Plane doesn't have the start airport %s", r.Legs[0].From)
	}
	rwy := longestRunways(airports.RunwayGeometry)
	t := Tour{Name: r.Title, Created: now.Unix(), From: from.Ident, FromName: from.Name, FromLat: from.Lat, FromLon: from.Lon,
		Mode: "historic", TasKt: tasKt, Historic: r.ID, Legs: []TourLeg{}}
	t.Style = TourStyle{CruiseFt: r.CruiseFt}
	cur := from
	for _, l := range r.Legs {
		to, ok := airportByIdent(airports, l.To)
		if !ok {
			return Tour{}, fmt.Errorf("your X-Plane doesn't have %s (%s)", l.To, l.Title)
		}
		leg := tourLeg(airports, cur, to, rwy, nil, nil, tasKt)
		leg.Tags = []string{}
		t.Legs = append(t.Legs, leg)
		cur = to
	}
	fillHistoric(&t)
	return t, nil
}

// fillHistoric puts the stories of the tour's historic route into it (when
// listed, imported or created) - from the bundled file, so a newer version
// of the app brings its improved texts to old tours too.
func fillHistoric(t *Tour) {
	if t.Historic == "" {
		return
	}
	r, ok := historicRouteByID(t.Historic)
	if !ok {
		return
	}
	t.Intro, t.Era, t.Aircraft = r.Intro, r.Era, r.Aircraft
	for i := range t.Legs {
		if i >= len(r.Legs) || !strings.EqualFold(t.Legs[i].To, r.Legs[i].To) {
			continue
		}
		h := r.Legs[i]
		t.Legs[i].Title, t.Legs[i].Story, t.Legs[i].Tip, t.Legs[i].CruiseFt, t.Legs[i].Points = h.Title, h.Story, h.Tip, h.CruiseFt, h.Points
	}
}

// stripHistoric removes what fillHistoric adds, for storing and sharing.
func stripHistoric(t *Tour) {
	if t.Historic == "" {
		return
	}
	t.Intro, t.Era, t.Aircraft = "", "", ""
	for i := range t.Legs {
		t.Legs[i].Title, t.Legs[i].Story, t.Legs[i].Tip, t.Legs[i].CruiseFt, t.Legs[i].Points = "", "", "", 0, nil
	}
}

package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestHistoricRoutesFile(t *testing.T) {
	routes, err := loadHistoricRoutes()
	if err != nil {
		t.Fatal(err)
	}
	if len(routes) < 3 {
		t.Fatalf("only %d historic routes", len(routes))
	}
	ids := map[string]bool{}
	for _, r := range routes {
		if r.ID == "" || ids[r.ID] {
			t.Fatalf("missing or duplicate id %q", r.ID)
		}
		ids[r.ID] = true
		if r.Title == "" || r.Intro == "" || r.Summary == "" || r.Era == "" || r.CruiseFt <= 0 {
			t.Errorf("%s: title, intro, summary, era and cruise altitude are required", r.ID)
		}
		if len(r.Legs) == 0 || len(r.Legs) > tourMaxLegs {
			t.Errorf("%s: %d legs", r.ID, len(r.Legs))
		}
		for i, l := range r.Legs {
			if l.From != strings.ToUpper(l.From) || l.To != strings.ToUpper(l.To) || l.From == l.To {
				t.Errorf("%s leg %d: bad airports %s -> %s", r.ID, i+1, l.From, l.To)
			}
			if i > 0 && l.From != r.Legs[i-1].To {
				t.Errorf("%s leg %d starts at %s, the previous one ended at %s", r.ID, i+1, l.From, r.Legs[i-1].To)
			}
			if l.Title == "" || l.Story == "" || l.Tip == "" {
				t.Errorf("%s leg %d: title, story and tip are required", r.ID, i+1)
			}
			for _, p := range l.Points {
				if p.Name == "" || p.Lat < -90 || p.Lat > 90 || p.Lon < -180 || p.Lon > 180 || (p.Lat == 0 && p.Lon == 0) {
					t.Errorf("%s leg %d: bad point %+v", r.ID, i+1, p)
				}
			}
		}
	}
}

// fakeAirportsFor has every airport of the route, spaced 1 degree apart.
func fakeAirportsFor(r HistoricRoute) AirportData {
	data := AirportData{}
	add := func(id string) {
		data.Airports = append(data.Airports, []interface{}{id, "Field " + id, 50.0, float64(len(data.Airports)), 1.0})
	}
	add(r.Legs[0].From)
	for _, l := range r.Legs {
		add(l.To)
	}
	return data
}

func TestHistoricTourAndRoundTrip(t *testing.T) {
	r, ok := historicRouteByID("berlin-airlift")
	if !ok {
		t.Fatal("berlin-airlift missing")
	}
	airports := fakeAirportsFor(r)
	tour, err := historicTour(airports, r.ID, 120, time.Unix(1700000000, 0))
	if err != nil {
		t.Fatal(err)
	}
	if tour.Mode != "historic" || tour.Historic != r.ID || tour.Intro == "" || len(tour.Legs) != len(r.Legs) {
		t.Fatalf("unexpected tour %+v", tour)
	}
	if tour.Legs[0].Story == "" || tour.Legs[0].DistanceNm <= 0 || tour.Legs[0].FlightMin <= 0 {
		t.Fatalf("first leg incomplete: %+v", tour.Legs[0])
	}

	// Sharing drops the stories; importing brings them back from the file.
	code, err := tourCode(tour)
	if err != nil {
		t.Fatal(err)
	}
	back, err := parseTourCode(code, time.Unix(1700000100, 0))
	if err != nil {
		t.Fatal(err)
	}
	if back.Historic != r.ID || back.Intro != tour.Intro || back.Legs[2].Story != r.Legs[2].Story {
		t.Fatalf("stories not restored after import: %+v", back)
	}

	stored := tour
	stored.Legs = append([]TourLeg{}, tour.Legs...)
	stripHistoric(&stored)
	if stored.Intro != "" || stored.Legs[0].Story != "" || stored.Historic == "" {
		t.Fatalf("strip left stories or lost the id: %+v", stored)
	}
}

func TestHistoricRoutesMissingAirport(t *testing.T) {
	r, _ := historicRouteByID("channel-pioneers")
	airports := fakeAirportsFor(r)
	airports.Airports = airports.Airports[:len(airports.Airports)-1] // no destination
	list, err := listHistoricRoutes(airports)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range list {
		if x.ID == r.ID && (len(x.Missing) != 1 || x.Missing[0] != r.Legs[len(r.Legs)-1].To) {
			t.Fatalf("missing = %v", x.Missing)
		}
	}
	if _, err := historicTour(airports, r.ID, 100, time.Now()); err == nil {
		t.Fatal("expected an error for a missing airport")
	}
}

// With XPMC_XPLANE set to an X-Plane folder: every airport of every route
// exists in its apt.dat.
func TestHistoricRoutesInLocalXPlane(t *testing.T) {
	root := os.Getenv("XPMC_XPLANE")
	if root == "" {
		t.Skip("set XPMC_XPLANE to check against a real X-Plane")
	}
	airports, err := loadAirports(root)
	if err != nil {
		t.Fatal(err)
	}
	list, err := listHistoricRoutes(airports)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range list {
		if len(r.Missing) > 0 {
			t.Errorf("%s: X-Plane lacks %v", r.ID, r.Missing)
		}
		t.Logf("%s: %d legs, %.0f NM", r.ID, len(r.Legs), r.TotalNm)
	}
}

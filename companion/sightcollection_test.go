package main

import (
	"errors"
	"testing"
)

func TestSightsSeenAlong(t *testing.T) {
	track := [][2]float64{{7.0, 51.0}, {8.0, 51.0}} // ~38 NM due east
	all := []Sight{
		{ID: "Q1", Name: "Castle on track", Kind: "castle", Lat: 51.02, Lon: 7.5, Links: 10},    // ~1.2 NM off
		{ID: "Q2", Name: "Castle too far", Kind: "castle", Lat: 51.08, Lon: 7.5, Links: 20},     // ~4.8 NM off
		{ID: "Q3", Name: "Lake further out", Kind: "lake", Lat: 51.08, Lon: 7.6, Links: 5},      // ~4.8 NM, big: seen
		{ID: "Q4", Name: "Mountain too far", Kind: "mountain", Lat: 51.15, Lon: 7.6, Links: 50}, // ~9 NM
		{ID: "Q5", Name: "Castle twice", Kind: "castle", Lat: 51.0201, Lon: 7.5001, Links: 3},   // duplicate of Q1
		{ID: "Q1", Name: "Castle on track", Kind: "castle", Lat: 51.02, Lon: 7.5, Links: 10},    // same id again
		{ID: "Q6", Name: "Past the end", Kind: "tower", Lat: 51.0, Lon: 8.2, Links: 9},          // ~7.5 NM past the end
	}
	got := sightsSeenAlong(track, all)
	ids := map[string]bool{}
	for _, s := range got {
		ids[s.ID] = true
	}
	if len(got) != 2 || !ids["Q1"] || !ids["Q3"] {
		t.Fatalf("got %+v", got)
	}
}

func TestTrackBoxes(t *testing.T) {
	// ~200 NM: about 5 boxes, each covering its piece plus padding
	track := [][2]float64{}
	for i := 0; i <= 50; i++ {
		track = append(track, [2]float64{6 + float64(i)*0.106, 50})
	}
	boxes := trackBoxes(track)
	if len(boxes) < 4 || len(boxes) > 8 {
		t.Fatalf("%d boxes", len(boxes))
	}
	for _, p := range track {
		in := false
		for _, b := range boxes {
			if p[1] >= b[0] && p[1] <= b[2] && p[0] >= b[1] && p[0] <= b[3] {
				in = true
			}
		}
		if !in {
			t.Fatalf("%v not covered", p)
		}
	}
	if len(trackBoxes(nil)) != 0 {
		t.Fatal("boxes for no track")
	}
}

func TestSightStoreAndCollection(t *testing.T) {
	dir := t.TempDir()
	old := userConfigDir
	userConfigDir = func() (string, error) { return dir, nil }
	defer func() { userConfigDir = old }()

	e1 := LogbookEntry{ID: "f1", Start: 2000, Departure: "EDDF", Arrival: "EDDK", Track: [][2]float64{{8, 50}, {7, 51}}}
	e2 := LogbookEntry{ID: "f2", Start: 1000, Departure: "EDLM", Arrival: "EDLM", Track: [][2]float64{{7, 51}, {7.1, 51}}}
	e3 := LogbookEntry{ID: "f3", Start: 3000} // no track: nothing to scan
	st := loadSightStore()
	addFlightSights(&st, e1, []Sight{{ID: "Q1", Kind: "castle", Links: 5}, {ID: "Q2", Kind: "lake", Links: 9}}, map[string]string{"Q1": "img1"})
	addFlightSights(&st, e2, []Sight{{ID: "Q1", Kind: "castle", Links: 5}}, nil)
	if err := saveSightStore(st); err != nil {
		t.Fatal(err)
	}
	col := sightCollection(loadSightStore(), []LogbookEntry{e1, e2, e3, {ID: "f4", Start: 500, Track: [][2]float64{{1, 1}, {2, 2}}}})
	if len(col.Sights) != 2 || col.Sights[0].ID != "Q2" || col.Kinds["castle"] != 1 || col.Kinds["lake"] != 1 {
		t.Fatalf("collection %+v", col)
	}
	q1 := col.Sights[1]
	if q1.Times != 2 || q1.FlightID != "f2" || q1.Seen != 1000 || q1.Image != "img1" || q1.Route != "EDLM → EDLM" {
		t.Fatalf("Q1 %+v", q1)
	}
	if len(col.Pending) != 1 || col.Pending[0] != "f4" {
		t.Fatalf("pending %v", col.Pending)
	}
}

func TestParseSightImages(t *testing.T) {
	body := `{"results":{"bindings":[
	 {"item":{"value":"http://www.wikidata.org/entity/Q1"},"image":{"value":"http://commons.wikimedia.org/wiki/Special:FilePath/Burg%20Eltz.jpg"}},
	 {"item":{"value":"http://www.wikidata.org/entity/Q1"},"image":{"value":"http://commons.wikimedia.org/wiki/Special:FilePath/Other.jpg"}},
	 {"item":{"value":"http://www.wikidata.org/entity/Q2"},"image":{"value":"not a commons url"}}]}}`
	got := parseSightImages([]byte(body))
	if len(got) != 1 || got["Q1"] != "https://commons.wikimedia.org/wiki/Special:FilePath/Burg%20Eltz.jpg?width=360" {
		t.Fatalf("%v", got)
	}
}

func TestScanFlightSightsRetriesAndFails(t *testing.T) {
	cache := t.TempDir()
	oldCache, oldFetch := userCacheDir, fetchURL
	userCacheDir = func() (string, error) { return cache, nil }
	defer func() { userCacheDir, fetchURL = oldCache, oldFetch }()

	calls := 0
	fetchURL = func(u string) ([]byte, error) {
		calls++
		if calls == 1 {
			return nil, errors.New("context deadline exceeded")
		}
		return []byte(`{"results":{"bindings":[{"item":{"value":"http://www.wikidata.org/entity/Q1"},"itemLabel":{"value":"Burg"},
			"coord":{"value":"Point(7.5 51.01)"},"type":{"value":"http://www.wikidata.org/entity/Q23413"},"links":{"value":"7"}}]}}`), nil
	}
	got, err := scanFlightSights([][2]float64{{7.4, 51}, {7.6, 51}})
	if err != nil || len(got) != 1 || got[0].Name != "Burg" || calls != 2 {
		t.Fatalf("%v %+v calls %d", err, got, calls)
	}
	fetchURL = func(u string) ([]byte, error) { return nil, errors.New("Client.Timeout exceeded") }
	if _, err := scanFlightSights([][2]float64{{9.4, 48}, {9.6, 48}}); err == nil || len(err.Error()) > 80 {
		t.Fatalf("error %v", err)
	}
}

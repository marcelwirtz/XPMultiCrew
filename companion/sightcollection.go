package main

import (
	"encoding/json"
	"errors"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Sights collection: every castle, lake, dam, mountain... (see sights.go)
// you flew past, collected from the logbook tracks. A sight counts as seen
// within sightSeenNm of a track - big landscape things further out.
// Results are kept in the config dir, so each flight is looked up once.

const (
	sightSeenNm    = 3.0
	sightSeenBigNm = 6.0
	sightBoxNm     = 40.0 // track pieces per Wikidata query
	sightMaxBoxes  = 30
)

var sightBigKinds = map[string]bool{"mountain": true, "volcano": true, "glacier": true, "lake": true, "reservoir": true, "island": true, "fjord": true}

func sightSeenRadius(kind string) float64 {
	if sightBigKinds[kind] {
		return sightSeenBigNm
	}
	return sightSeenNm
}

// CollectedSight is a sight with when you first saw it.
type CollectedSight struct {
	Sight
	Image    string `json:"image,omitempty"` // Wikimedia Commons thumbnail URL
	Seen     int64  `json:"seen"`            // first flight's start, unix
	FlightID string `json:"flightId"`
	Route    string `json:"route"`
	Times    int    `json:"times"` // flights that passed it
}

// SightCollection is the whole collection, best known first.
type SightCollection struct {
	Sights  []CollectedSight `json:"sights"`
	Kinds   map[string]int   `json:"kinds"`
	Pending []string         `json:"pending"` // flights not looked at yet, oldest first
}

type sightStore struct {
	Scanned map[string]bool            `json:"scanned"`
	Sights  map[string]*CollectedSight `json:"sights"`
}

func sightStorePath() (string, error) {
	dir, err := userConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "xpmulticrew-companion", "sights.json"), nil
}

func loadSightStore() sightStore {
	st := sightStore{Scanned: map[string]bool{}, Sights: map[string]*CollectedSight{}}
	path, err := sightStorePath()
	if err != nil {
		return st
	}
	if raw, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(raw, &st)
	}
	if st.Scanned == nil {
		st.Scanned = map[string]bool{}
	}
	if st.Sights == nil {
		st.Sights = map[string]*CollectedSight{}
	}
	return st
}

func saveSightStore(st sightStore) error {
	path, err := sightStorePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	raw, err := json.Marshal(st)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".tmp", raw, 0644); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

// trackBoxes covers a track ([lon, lat]) with boxes of about sightBoxNm,
// padded by the largest seen radius.
func trackBoxes(track [][2]float64) [][4]float64 {
	out := [][4]float64{}
	if len(track) == 0 {
		return out
	}
	box := [4]float64{track[0][1], track[0][0], track[0][1], track[0][0]} // minLat minLon maxLat maxLon
	flush := func() {
		padLat := sightSeenBigNm / 60
		padLon := padLat / math.Max(0.2, math.Cos((box[0]+box[2])/2*math.Pi/180))
		out = append(out, [4]float64{box[0] - padLat, box[1] - padLon, box[2] + padLat, box[3] + padLon})
	}
	for _, p := range track[1:] {
		lat, lon := p[1], p[0]
		next := [4]float64{math.Min(box[0], lat), math.Min(box[1], lon), math.Max(box[2], lat), math.Max(box[3], lon)}
		if greatCircleNm(next[0], next[1], next[2], next[3]) > sightBoxNm {
			flush()
			box = [4]float64{lat, lon, lat, lon}
			continue
		}
		box = next
	}
	flush()
	return out
}

// sightsSeenAlong keeps the sights within their seen radius of the track,
// one per thing (Wikidata sometimes has the same thing twice).
func sightsSeenAlong(track [][2]float64, all []Sight) []Sight {
	if len(track) == 0 {
		return []Sight{}
	}
	wps := make([]RouteWaypoint, len(track))
	for i, p := range track {
		wps[i] = RouteWaypoint{Lat: p[1], Lon: p[0]}
	}
	if len(wps) == 1 {
		wps = append(wps, wps[0])
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].Links > all[j].Links })
	out := []Sight{}
	seen := map[string]bool{}
	for _, s := range all {
		if seen[s.ID] {
			continue
		}
		seen[s.ID] = true
		_, off := alongRoute(wps, s.Lat, s.Lon)
		if off > sightSeenRadius(s.Kind) {
			continue
		}
		dup := false
		for _, o := range out {
			if greatCircleNm(o.Lat, o.Lon, s.Lat, s.Lon) < sightsMinGapNm {
				dup = true
				break
			}
		}
		if !dup {
			s.OffNm = math.Round(off*10) / 10
			out = append(out, s)
		}
	}
	return out
}

// commonsThumb: a small picture from a Wikimedia Commons file URL
// (http://commons.wikimedia.org/wiki/Special:FilePath/<name>).
func commonsThumb(fileURL string) string {
	i := strings.LastIndex(fileURL, "/Special:FilePath/")
	if i < 0 {
		return ""
	}
	return "https://commons.wikimedia.org/wiki/Special:FilePath/" + fileURL[i+len("/Special:FilePath/"):] + "?width=360"
}

func parseSightImages(body []byte) map[string]string {
	var res struct {
		Results struct {
			Bindings []map[string]sparqlValue `json:"bindings"`
		} `json:"results"`
	}
	out := map[string]string{}
	if json.Unmarshal(body, &res) != nil {
		return out
	}
	for _, b := range res.Results.Bindings {
		id := b["item"].Value[strings.LastIndex(b["item"].Value, "/")+1:]
		if thumb := commonsThumb(b["image"].Value); thumb != "" && out[id] == "" {
			out[id] = thumb
		}
	}
	return out
}

// sightImages looks up a picture (Wikidata P18) for each sight.
func sightImages(ids []string) map[string]string {
	out := map[string]string{}
	for start := 0; start < len(ids); start += 60 {
		end := min(len(ids), start+60)
		vals := make([]string, 0, end-start)
		for _, id := range ids[start:end] {
			vals = append(vals, "wd:"+id)
		}
		q := "SELECT ?item ?image WHERE { VALUES ?item { " + strings.Join(vals, " ") + " } ?item wdt:P18 ?image . }"
		body, err := fetchSightsCached(wikidataSparql + "?format=json&query=" + url.QueryEscape(q))
		if err != nil {
			continue // pictures are a bonus
		}
		for id, img := range parseSightImages(body) {
			out[id] = img
		}
	}
	return out
}

// scanFlightSights finds the sights along one flight (asks Wikidata).
func scanFlightSights(track [][2]float64) ([]Sight, error) {
	boxes := trackBoxes(track)
	if len(boxes) > sightMaxBoxes {
		// a very long flight: every n-th box (the long cruise has fewer sights anyway)
		step := int(math.Ceil(float64(len(boxes)) / sightMaxBoxes))
		thin := [][4]float64{}
		for i := 0; i < len(boxes); i += step {
			thin = append(thin, boxes[i])
		}
		boxes = thin
	}
	// Every piece must answer (one retry each) - otherwise the flight is
	// looked at again later; the pieces that did answer are cached on disk.
	all := []Sight{}
	for _, b := range boxes {
		u := wikidataSparql + "?format=json&query=" + url.QueryEscape(sightsQuery(b[0], b[1], b[2], b[3]))
		var found []Sight
		var err error
		for try := 0; try < 2; try++ {
			var body []byte
			if body, err = fetchSightsCached(u); err == nil {
				if found, err = parseSights(body); err == nil {
					break
				}
			}
		}
		if err != nil {
			if strings.Contains(err.Error(), "Timeout") || strings.Contains(err.Error(), "deadline") {
				return nil, errors.New("Wikidata didn't answer in time - it's busy sometimes")
			}
			return nil, errors.New("Wikidata not reachable - are you online?")
		}
		all = append(all, found...)
	}
	return sightsSeenAlong(track, all), nil
}

// addFlightSights puts one flight's sights into the store.
func addFlightSights(st *sightStore, e LogbookEntry, found []Sight, images map[string]string) {
	for _, s := range found {
		c := st.Sights[s.ID]
		if c == nil {
			c = &CollectedSight{Sight: s, Seen: e.Start, FlightID: e.ID, Route: entryRoute(e)}
			c.AlongNm = 0
			st.Sights[s.ID] = c
		} else if e.Start < c.Seen {
			c.Seen, c.FlightID, c.Route = e.Start, e.ID, entryRoute(e)
		}
		if img := images[s.ID]; img != "" {
			c.Image = img
		}
		c.Times++
	}
	st.Scanned[e.ID] = true
}

// sightCollection: the store as shown, plus the flights still to look at.
func sightCollection(st sightStore, entries []LogbookEntry) SightCollection {
	col := SightCollection{Sights: []CollectedSight{}, Kinds: map[string]int{}, Pending: []string{}}
	for _, c := range st.Sights {
		col.Sights = append(col.Sights, *c)
		col.Kinds[c.Kind]++
	}
	sort.Slice(col.Sights, func(i, j int) bool {
		if col.Sights[i].Links != col.Sights[j].Links {
			return col.Sights[i].Links > col.Sights[j].Links
		}
		return col.Sights[i].ID < col.Sights[j].ID
	})
	chrono := append([]LogbookEntry{}, entries...)
	sort.Slice(chrono, func(i, j int) bool { return chrono[i].Start < chrono[j].Start })
	for _, e := range chrono {
		if !st.Scanned[e.ID] && len(e.Track) >= 2 {
			col.Pending = append(col.Pending, e.ID)
		}
	}
	return col
}

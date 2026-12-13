package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// SimBrief: load your latest flight plan (OFP) from simbrief.com into the
// map's route - the full plan is kept, so the Debrief can draw it next to
// the track actually flown. Uses SimBrief's public OFP fetcher with your
// SimBrief username or pilot ID; no login, no API key.

// SimbriefPlan is the part of an OFP we use.
type SimbriefPlan struct {
	Generated   int64           `json:"generated"` // unix seconds
	Origin      string          `json:"origin"`
	Destination string          `json:"destination"`
	Alternate   string          `json:"alternate,omitempty"`
	Callsign    string          `json:"callsign,omitempty"`
	Aircraft    string          `json:"aircraft,omitempty"` // ICAO type
	Route       string          `json:"route,omitempty"`    // the ATC route string
	CruiseFt    int             `json:"cruiseFt"`
	DistanceNm  float64         `json:"distanceNm"`
	Fixes       []RouteWaypoint `json:"fixes"` // origin, every navlog fix, destination
}

const (
	simbriefURL       = "https://www.simbrief.com/api/xml.fetcher.php"
	simbriefKeepPlans = 50
	simbriefTimeout   = 20 * time.Second
)

var simbriefPlanFile = regexp.MustCompile(`^[0-9]{1,12}-[A-Z0-9]{3,4}-[A-Z0-9]{3,4}\.json$`)

// str reads a JSON value SimBrief may send as a string or a number.
func str(v interface{}) string {
	switch x := v.(type) {
	case string:
		return strings.TrimSpace(x)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	}
	return ""
}

func num(v interface{}) float64 {
	f, _ := strconv.ParseFloat(str(v), 64)
	return f
}

func obj(v interface{}, key string) map[string]interface{} {
	m, _ := v.(map[string]interface{})
	if m == nil {
		return nil
	}
	o, _ := m[key].(map[string]interface{})
	return o
}

// parseSimbrief turns SimBrief's JSON OFP (json=1) into a plan.
func parseSimbrief(raw []byte) (SimbriefPlan, error) {
	var doc map[string]interface{}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return SimbriefPlan{}, errors.New("SimBrief sent something that isn't a flight plan")
	}
	if fetch := obj(doc, "fetch"); fetch != nil {
		if status := str(fetch["status"]); status != "" && !strings.EqualFold(status, "success") {
			return SimbriefPlan{}, fmt.Errorf("SimBrief: %s", status)
		}
	}
	origin, dest := obj(doc, "origin"), obj(doc, "destination")
	if origin == nil || dest == nil {
		return SimbriefPlan{}, errors.New("SimBrief sent no flight plan - generate one on simbrief.com first")
	}
	general, aircraft, params := obj(doc, "general"), obj(doc, "aircraft"), obj(doc, "params")
	p := SimbriefPlan{
		Origin:      strings.ToUpper(str(origin["icao_code"])),
		Destination: strings.ToUpper(str(dest["icao_code"])),
		Fixes:       []RouteWaypoint{},
	}
	if alt := obj(doc, "alternate"); alt != nil {
		p.Alternate = strings.ToUpper(str(alt["icao_code"]))
	}
	if general != nil {
		p.Callsign = str(general["icao_airline"]) + str(general["flight_number"])
		p.Route = str(general["route"])
		p.CruiseFt = int(num(general["initial_altitude"]))
		p.DistanceNm = num(general["route_distance"])
	}
	if aircraft != nil {
		p.Aircraft = strings.ToUpper(str(aircraft["icaocode"]))
	}
	if params != nil {
		p.Generated = int64(num(params["time_generated"]))
	}
	if p.Origin == "" || p.Destination == "" {
		return SimbriefPlan{}, errors.New("the SimBrief plan has no departure or destination")
	}

	p.Fixes = append(p.Fixes, RouteWaypoint{Kind: "APT", Ident: p.Origin, Name: str(origin["name"]),
		Lat: num(origin["pos_lat"]), Lon: num(origin["pos_long"])})
	var fixes []interface{}
	if nav := obj(doc, "navlog"); nav != nil {
		switch f := nav["fix"].(type) {
		case []interface{}:
			fixes = f
		case map[string]interface{}:
			fixes = []interface{}{f} // a single fix comes as an object
		}
	}
	for _, f := range fixes {
		m, _ := f.(map[string]interface{})
		if m == nil {
			continue
		}
		ident := strings.ToUpper(str(m["ident"]))
		kind := strings.ToLower(str(m["type"]))
		lat, lon := num(m["pos_lat"]), num(m["pos_long"])
		if ident == "" || (lat == 0 && lon == 0) || ident == p.Destination || ident == p.Origin {
			continue
		}
		w := RouteWaypoint{Kind: "FIX", Ident: ident, Name: str(m["name"]), Lat: lat, Lon: lon, AltFt: int(num(m["altitude_feet"]))}
		switch {
		case kind == "vor":
			w.Kind = "VOR"
		case kind == "ndb":
			w.Kind = "NDB"
		case kind == "ltlg" || ident == "TOC" || ident == "TOD":
			w.Kind = "USR"
		}
		p.Fixes = append(p.Fixes, w)
	}
	p.Fixes = append(p.Fixes, RouteWaypoint{Kind: "APT", Ident: p.Destination, Name: str(dest["name"]),
		Lat: num(dest["pos_lat"]), Lon: num(dest["pos_long"])})
	if p.DistanceNm == 0 {
		for i := 1; i < len(p.Fixes); i++ {
			p.DistanceNm += greatCircleNm(p.Fixes[i-1].Lat, p.Fixes[i-1].Lon, p.Fixes[i].Lat, p.Fixes[i].Lon)
		}
		p.DistanceNm = math.Round(p.DistanceNm)
	}
	return p, nil
}

// simbriefRoute makes the map route from a plan: at most maxRouteWaypoints
// points (what sharing with the group carries) - first the top of climb/
// descent and lat/lon points go, then evenly spread points are kept. The
// airports always stay.
func simbriefRoute(p SimbriefPlan) PlannedRoute {
	pts := []RouteWaypoint{}
	for i, w := range p.Fixes {
		if w.Kind == "USR" && i > 0 && i < len(p.Fixes)-1 {
			continue
		}
		pts = append(pts, w)
	}
	if len(pts) > maxRouteWaypoints {
		inner := pts[1 : len(pts)-1]
		n := maxRouteWaypoints - 2
		thinned := []RouteWaypoint{pts[0]}
		for k := 0; k < n; k++ {
			thinned = append(thinned, inner[int(math.Round(float64(k)*float64(len(inner)-1)/float64(n-1)))])
		}
		pts = append(thinned, pts[len(pts)-1])
	}
	cruise := p.CruiseFt
	if cruise <= 0 {
		cruise = 3500
	}
	name := p.Origin + "-" + p.Destination
	if p.Callsign != "" {
		name = p.Callsign + " " + name
	}
	return PlannedRoute{Name: name, CruiseFt: cruise, Waypoints: pts}
}

// fetchSimbrief loads the latest OFP of a SimBrief username or pilot ID.
func fetchSimbrief(user string) (SimbriefPlan, error) {
	user = strings.TrimSpace(user)
	if user == "" {
		return SimbriefPlan{}, errors.New("enter your SimBrief username or pilot ID first")
	}
	q := url.Values{"json": {"1"}}
	if _, err := strconv.Atoi(user); err == nil {
		q.Set("userid", user)
	} else {
		q.Set("username", user)
	}
	client := &http.Client{Timeout: simbriefTimeout}
	resp, err := client.Get(simbriefURL + "?" + q.Encode())
	if err != nil {
		return SimbriefPlan{}, fmt.Errorf("SimBrief not reachable: %v", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return SimbriefPlan{}, err
	}
	if resp.StatusCode == http.StatusBadRequest {
		// SimBrief answers 400 for an unknown user or one without a plan.
		var doc map[string]interface{}
		if json.Unmarshal(raw, &doc) == nil {
			if fetch := obj(doc, "fetch"); fetch != nil && str(fetch["status"]) != "" {
				return SimbriefPlan{}, fmt.Errorf("SimBrief: %s", str(fetch["status"]))
			}
		}
		return SimbriefPlan{}, errors.New("SimBrief doesn't know this user, or there's no flight plan yet")
	}
	if resp.StatusCode != http.StatusOK {
		return SimbriefPlan{}, fmt.Errorf("SimBrief answered %s", resp.Status)
	}
	return parseSimbrief(raw)
}

// --- Plans kept for the Debrief ------------------------------------------------------

func simbriefDir() (string, error) {
	dir, err := userConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "xpmulticrew-companion", "simbrief"), nil
}

func safeIdent(s string) string {
	s = strings.ToUpper(s)
	if ok, _ := regexp.MatchString(`^[A-Z0-9]{3,4}$`, s); ok {
		return s
	}
	return "XXXX"
}

// keepSimbriefPlan stores a loaded plan (the newest simbriefKeepPlans).
func keepSimbriefPlan(p SimbriefPlan) error {
	dir, err := simbriefDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	if p.Generated <= 0 {
		p.Generated = nowUTC().Unix()
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return err
	}
	name := fmt.Sprintf("%d-%s-%s.json", p.Generated, safeIdent(p.Origin), safeIdent(p.Destination))
	if err := os.WriteFile(filepath.Join(dir, name+".tmp"), raw, 0644); err != nil {
		return err
	}
	if err := os.Rename(filepath.Join(dir, name+".tmp"), filepath.Join(dir, name)); err != nil {
		return err
	}
	names := simbriefPlanNames(dir)
	for len(names) > simbriefKeepPlans {
		_ = os.Remove(filepath.Join(dir, names[0]))
		names = names[1:]
	}
	return nil
}

// simbriefPlanNames: the stored plans, oldest first.
func simbriefPlanNames(dir string) []string {
	entries, _ := os.ReadDir(dir)
	var names []string
	for _, e := range entries {
		if simbriefPlanFile.MatchString(e.Name()) {
			names = append(names, e.Name())
		}
	}
	sort.Slice(names, func(i, j int) bool {
		a, _ := strconv.ParseInt(strings.SplitN(names[i], "-", 2)[0], 10, 64)
		b, _ := strconv.ParseInt(strings.SplitN(names[j], "-", 2)[0], 10, 64)
		return a < b
	})
	return names
}

// simbriefPlanFor finds the plan a recorded flight was flown with: the
// newest one between the same airports made before the flight started
// (up to 3 days before, or an hour after for a plan made in flight).
func simbriefPlanFor(dep, arr string, start int64) *SimbriefPlan {
	dir, err := simbriefDir()
	if err != nil || dep == "" {
		return nil
	}
	names := simbriefPlanNames(dir)
	for i := len(names) - 1; i >= 0; i-- {
		f := strings.SplitN(strings.TrimSuffix(names[i], ".json"), "-", 3)
		gen, _ := strconv.ParseInt(f[0], 10, 64)
		if gen > start+3600 || gen < start-3*86400 || f[1] != dep || (arr != "" && f[2] != arr) {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, names[i]))
		if err != nil {
			continue
		}
		var p SimbriefPlan
		if json.Unmarshal(raw, &p) == nil {
			return &p
		}
	}
	return nil
}

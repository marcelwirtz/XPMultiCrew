package main

import (
	"container/heap"
	"errors"
	"fmt"
	"math"
	"strings"
)

// Taxi guidance ("Follow the Greens"): a route over the airport's taxi
// network from apt.dat (rows 1201 nodes, 1202 edges, 1204 runway active
// zones), from the aircraft or a parking position to a runway or a parking
// position. The companion draws it on the airport diagram; the plugin
// lights it in the sim (green centreline lights ahead of the aircraft, red
// stop bars where the route enters a runway). See the plugin's
// guide/taxi_guide.h for the sim side.

type rawTaxiEdge struct {
	a, b   string
	oneway bool
	runway bool
	name   string
	zones  []string // runways whose active zone this edge is in (1204)
}

type graphEdge struct {
	a, b   int
	oneway bool // only a -> b
	runway bool
	name   string
	zones  []string
}

type taxiGraph struct {
	nodes [][2]float64 // airport metres
	edges []graphEdge
}

func buildTaxiGraph(nodes map[string][2]float64, raw []rawTaxiEdge) *taxiGraph {
	g := &taxiGraph{}
	index := map[string]int{}
	id := func(name string) (int, bool) {
		if i, ok := index[name]; ok {
			return i, true
		}
		p, ok := nodes[name]
		if !ok {
			return 0, false
		}
		index[name] = len(g.nodes)
		g.nodes = append(g.nodes, p)
		return index[name], true
	}
	for _, e := range raw {
		a, ok1 := id(e.a)
		b, ok2 := id(e.b)
		if ok1 && ok2 && a != b {
			g.edges = append(g.edges, graphEdge{a: a, b: b, oneway: e.oneway, runway: e.runway, name: e.name, zones: e.zones})
		}
	}
	return g
}

// TaxiRequest is what the Airports page asks for. From is the aircraft
// position (FromLat/FromLon) unless FromStand names a parking position;
// the goal is ToRunway (a runway end, e.g. "25") or ToStand.
type TaxiRequest struct {
	Ident     string  `json:"ident"`
	FromLat   float64 `json:"fromLat"`
	FromLon   float64 `json:"fromLon"`
	FromStand string  `json:"fromStand"`
	ToRunway  string  `json:"toRunway"`
	ToStand   string  `json:"toStand"`
}

// TaxiRoute is the planned route. Points are airport metres (x east, y
// north), LatLon the same points for the sim. Stops are indices into
// Points where a red stop bar stands (the route enters a runway's
// protected area), StopRunways the runway each one protects.
type TaxiRoute struct {
	Ident       string       `json:"ident"`
	Points      [][2]float64 `json:"points"`
	LatLon      [][2]float64 `json:"latLon"`
	Stops       []int        `json:"stops"`
	StopRunways []string     `json:"stopRunways"`
	Names       []string     `json:"names"` // taxiways in order, e.g. ["A", "B", "RWY 07/25"]
	LengthM     float64      `json:"lengthM"`
	Target      string       `json:"target"` // "RWY 25" or the stand's name
}

const (
	kRunwayEdgeCost   = 3.0  // taxiing along a runway is allowed, but avoided
	kFullLengthWeight = 1.5  // metres of extra cost per metre an entry is down the runway
	kMaxStartOffsetM  = 300  // farther from any taxi line = not at this airport
	maxTaxiPayload    = 7600 // the plugin's kMaxTaxiPayload
)

func (lay *AirportLayout) runwayEnd(name string) (*LayoutRunway, *LayoutRunwayEnd, *LayoutRunwayEnd) {
	for i := range lay.Runways {
		r := &lay.Runways[i]
		for j := range r.Ends {
			if strings.EqualFold(r.Ends[j].Name, name) {
				return r, &r.Ends[j], &r.Ends[1-j]
			}
		}
	}
	return nil, nil, nil
}

func (lay *AirportLayout) stand(name string) *ParkingSpot {
	for i := range lay.Parking {
		if lay.Parking[i].Name == name {
			return &lay.Parking[i]
		}
	}
	return nil
}

// projectOnSegment returns the closest point of a-b to p, its fraction
// along a-b and the distance.
func projectOnSegment(p, a, b [2]float64) ([2]float64, float64, float64) {
	dx, dy := b[0]-a[0], b[1]-a[1]
	l2 := dx*dx + dy*dy
	t := 0.0
	if l2 > 0 {
		t = math.Max(0, math.Min(1, ((p[0]-a[0])*dx+(p[1]-a[1])*dy)/l2))
	}
	q := [2]float64{a[0] + dx*t, a[1] + dy*t}
	return q, t, math.Hypot(p[0]-q[0], p[1]-q[1])
}

func dist(a, b [2]float64) float64 { return math.Hypot(a[0]-b[0], a[1]-b[1]) }

// nearestEdge is the edge closest to p; taxiways win over runways when
// preferTaxiway and one is within 30 m extra.
func (g *taxiGraph) nearestEdge(p [2]float64, preferTaxiway bool) (int, [2]float64, float64) {
	best, bestD := -1, math.Inf(1)
	var bestQ [2]float64
	for i, e := range g.edges {
		q, _, d := projectOnSegment(p, g.nodes[e.a], g.nodes[e.b])
		if preferTaxiway && e.runway {
			d += 30
		}
		if d < bestD {
			best, bestD, bestQ = i, d, q
		}
	}
	return best, bestQ, bestD
}

type adjEdge struct {
	to   int
	edge int // -1 for the virtual connectors
	cost float64
}

type taxiPQItem struct {
	node int
	cost float64
}
type taxiPQ []taxiPQItem

func (q taxiPQ) Len() int            { return len(q) }
func (q taxiPQ) Less(i, j int) bool  { return q[i].cost < q[j].cost }
func (q taxiPQ) Swap(i, j int)       { q[i], q[j] = q[j], q[i] }
func (q *taxiPQ) Push(x interface{}) { *q = append(*q, x.(taxiPQItem)) }
func (q *taxiPQ) Pop() interface{} {
	old := *q
	it := old[len(old)-1]
	*q = old[:len(old)-1]
	return it
}

// planTaxiRoute finds the route on lay's taxi network.
func planTaxiRoute(lay *AirportLayout, req TaxiRequest) (*TaxiRoute, error) {
	g := lay.graph
	if g == nil || len(g.edges) == 0 {
		return nil, errors.New("this airport has no taxi route network in X-Plane's data - no guidance possible")
	}
	// Start point.
	var start [2]float64
	if req.FromStand != "" {
		s := lay.stand(req.FromStand)
		if s == nil {
			return nil, fmt.Errorf("no parking position %q", req.FromStand)
		}
		start = [2]float64{s.X, s.Y}
	} else {
		x, y := localXY(lay.Lat, lay.Lon, req.FromLat, req.FromLon)
		start = [2]float64{x, y}
	}
	startEdge, startQ, startD := g.nearestEdge(start, false)
	if startD > kMaxStartOffsetM {
		return nil, errors.New("your aircraft isn't on this airport - pick a parking position as the start")
	}

	// Nodes: graph nodes, then S (start projection), then G (goal projection, stand goals only).
	n := len(g.nodes)
	S := n
	adj := make([][]adjEdge, n+2)
	nodePos := append(append([][2]float64{}, g.nodes...), startQ, [2]float64{})
	for i, e := range g.edges {
		l := dist(g.nodes[e.a], g.nodes[e.b])
		c := l
		if e.runway {
			c *= kRunwayEdgeCost
		}
		adj[e.a] = append(adj[e.a], adjEdge{e.b, i, c})
		if !e.oneway {
			adj[e.b] = append(adj[e.b], adjEdge{e.a, i, c})
		}
	}
	connect := func(v int, edge int, q [2]float64, fromV bool) {
		e := g.edges[edge]
		for _, end := range []int{e.a, e.b} {
			c := dist(q, g.nodes[end])
			if e.runway {
				c *= kRunwayEdgeCost
			}
			allowed := !e.oneway || (fromV && end == e.b) || (!fromV && end == e.a)
			if !allowed {
				continue
			}
			if fromV {
				adj[v] = append(adj[v], adjEdge{end, edge, c})
			} else {
				adj[end] = append(adj[end], adjEdge{v, edge, c})
			}
		}
	}
	connect(S, startEdge, startQ, true)

	// Goal: a set of nodes, each with an extra cost.
	goalExtra := map[int]float64{}
	var tail [][2]float64 // appended after the goal node
	target := ""
	switch {
	case req.ToStand != "":
		s := lay.stand(req.ToStand)
		if s == nil {
			return nil, fmt.Errorf("no parking position %q", req.ToStand)
		}
		target = s.Name
		G := n + 1
		ge, gq, _ := g.nearestEdge([2]float64{s.X, s.Y}, true)
		nodePos[G] = gq
		connect(G, ge, gq, false)
		goalExtra[G] = 0
		if dist(gq, [2]float64{s.X, s.Y}) > 2 {
			tail = append(tail, [2]float64{s.X, s.Y})
		}
	case req.ToRunway != "":
		r, e, o := lay.runwayEnd(req.ToRunway)
		if r == nil {
			return nil, fmt.Errorf("no runway %q", req.ToRunway)
		}
		target = "RWY " + e.Name
		ex, ey := e.X, e.Y
		ux, uy := o.X-ex, o.Y-ey
		l := math.Hypot(ux, uy)
		if l == 0 {
			return nil, errors.New("runway has no length")
		}
		ux, uy = ux/l, uy/l
		for i, p := range g.nodes {
			along := (p[0]-ex)*ux + (p[1]-ey)*uy
			perp := math.Abs((p[0]-ex)*uy - (p[1]-ey)*ux)
			if perp < r.WidthM/2+3 && along > -60 && along < l*0.75 {
				goalExtra[i] = math.Max(0, along) * kFullLengthWeight
			}
		}
		if len(goalExtra) == 0 {
			// Runway not part of the network: go to the node nearest the threshold.
			best, bestD := -1, math.Inf(1)
			for i, p := range g.nodes {
				if d := dist(p, [2]float64{ex, ey}); d < bestD {
					best, bestD = i, d
				}
			}
			goalExtra[best] = 0
		}
	default:
		return nil, errors.New("choose a runway or a parking position as the destination")
	}

	// Dijkstra; the goal is reached with its extra cost added.
	costs := make([]float64, len(adj))
	prev := make([]int, len(adj))
	prevEdge := make([]int, len(adj))
	for i := range costs {
		costs[i], prev[i], prevEdge[i] = math.Inf(1), -1, -1
	}
	costs[S] = 0
	q := &taxiPQ{{S, 0}}
	bestGoal, bestTotal := -1, math.Inf(1)
	for q.Len() > 0 {
		it := heap.Pop(q).(taxiPQItem)
		if it.cost > costs[it.node] || it.cost >= bestTotal {
			continue
		}
		if extra, ok := goalExtra[it.node]; ok && it.cost+extra < bestTotal {
			bestGoal, bestTotal = it.node, it.cost+extra
		}
		for _, a := range adj[it.node] {
			c := it.cost + a.cost
			if c < costs[a.to] {
				costs[a.to], prev[a.to], prevEdge[a.to] = c, it.node, a.edge
				heap.Push(q, taxiPQItem{a.to, c})
			}
		}
	}
	if bestGoal < 0 {
		return nil, errors.New("no taxi route found (the network may be disconnected or one-way)")
	}

	// Walk back.
	var nodesRev []int
	var edgesRev []int
	for v := bestGoal; v != -1; v = prev[v] {
		nodesRev = append(nodesRev, v)
		edgesRev = append(edgesRev, prevEdge[v])
	}
	route := &TaxiRoute{Ident: lay.Ident, Target: target, Stops: []int{}, StopRunways: []string{}, Names: []string{}}
	pts := [][2]float64{}
	if dist(start, startQ) > 2 {
		pts = append(pts, start)
	}
	var edgeOfPoint []int // the edge leading to pts[i], -1 if none
	for range pts {
		edgeOfPoint = append(edgeOfPoint, -1)
	}
	for i := len(nodesRev) - 1; i >= 0; i-- {
		pts = append(pts, nodePos[nodesRev[i]])
		edgeOfPoint = append(edgeOfPoint, edgesRev[i])
	}
	for _, t := range tail {
		pts = append(pts, t)
		edgeOfPoint = append(edgeOfPoint, -1)
	}

	// Taxiway names in order.
	for _, ei := range edgeOfPoint {
		if ei < 0 {
			continue
		}
		e := g.edges[ei]
		name := e.name
		if e.runway {
			name = "RWY"
			for _, r := range lay.Runways {
				_, _, d := projectOnSegment(g.nodes[e.a], [2]float64{r.Ends[0].X, r.Ends[0].Y}, [2]float64{r.Ends[1].X, r.Ends[1].Y})
				if d < r.WidthM {
					name = "RWY " + r.Ends[0].Name + "/" + r.Ends[1].Name
					break
				}
			}
		}
		if name != "" && (len(route.Names) == 0 || route.Names[len(route.Names)-1] != name) {
			route.Names = append(route.Names, name)
		}
	}

	pts, stops, stopRwys := insertStopBars(lay, pts, start)
	route.Points = pts
	route.Stops = stops
	route.StopRunways = stopRwys
	for i := 1; i < len(pts); i++ {
		route.LengthM += dist(pts[i-1], pts[i])
	}
	route.LengthM = math.Round(route.LengthM)
	for _, p := range pts {
		route.LatLon = append(route.LatLon, localToLatLon(lay.Lat, lay.Lon, p[0], p[1]))
	}
	return route, nil
}

func localToLatLon(lat0, lon0, x, y float64) [2]float64 {
	lat := lat0 + y/earthRadiusM*180/math.Pi
	lon := lon0 + x/(earthRadiusM*math.Cos(lat0*math.Pi/180))*180/math.Pi
	return [2]float64{math.Round(lat*1e7) / 1e7, math.Round(lon*1e7) / 1e7}
}

// runwayZone reports whether p is inside a runway's protected area - the
// area behind the hold-short line. Real hold lines sit 30-90 m from the
// centreline depending on the runway; this uses one and a half widths plus
// 20 m, at least 40 m.
func runwayZone(r LayoutRunway, p [2]float64) bool {
	a := [2]float64{r.Ends[0].X, r.Ends[0].Y}
	b := [2]float64{r.Ends[1].X, r.Ends[1].Y}
	l := dist(a, b)
	if l == 0 {
		return false
	}
	ux, uy := (b[0]-a[0])/l, (b[1]-a[1])/l
	along := (p[0]-a[0])*ux + (p[1]-a[1])*uy
	perp := math.Abs((p[0]-a[0])*uy - (p[1]-a[1])*ux)
	return along > -60 && along < l+60 && perp < math.Max(40, r.WidthM*1.5+20)
}

// insertStopBars walks the route and puts a stop bar where it enters a
// runway's protected area (except the runway the aircraft starts on - it
// is vacating that one). The point is inserted into the polyline.
func insertStopBars(lay *AirportLayout, pts [][2]float64, start [2]float64) ([][2]float64, []int, []string) {
	out := [][2]float64{}
	stops := []int{}
	stopRwys := []string{}
	inside := make([]bool, len(lay.Runways))
	for i, r := range lay.Runways {
		inside[i] = runwayZone(r, start)
	}
	for i, p := range pts {
		if i > 0 {
			// Sample the segment every 2 m for zone entries.
			a := pts[i-1]
			l := dist(a, p)
			steps := max(1, int(l/2))
			for k := 1; k <= steps; k++ {
				f := float64(k) / float64(steps)
				s := [2]float64{a[0] + (p[0]-a[0])*f, a[1] + (p[1]-a[1])*f}
				for ri, r := range lay.Runways {
					now := runwayZone(r, s)
					if now && !inside[ri] {
						// Stop bar a few metres before the entry sample.
						back := math.Min(f*l, 2)
						bp := [2]float64{s[0] - (p[0]-a[0])/l*back, s[1] - (p[1]-a[1])/l*back}
						if l == 0 {
							bp = s
						}
						if len(out) == 0 || dist(out[len(out)-1], bp) > 0.5 {
							out = append(out, [2]float64{round1(bp[0]), round1(bp[1])})
						}
						stops = append(stops, len(out)-1)
						stopRwys = append(stopRwys, r.Ends[0].Name+"/"+r.Ends[1].Name)
					}
					inside[ri] = now
				}
			}
		}
		if len(out) == 0 || dist(out[len(out)-1], p) > 0.5 {
			out = append(out, p)
		}
	}
	return out, stops, stopRwys
}

// encodeTaxiRoute is the plugin's TAXI_ROUTE payload: "lat,lon;..." with
// ",S" after a stop bar point.
func encodeTaxiRoute(r *TaxiRoute) string {
	stop := map[int]bool{}
	for _, s := range r.Stops {
		stop[s] = true
	}
	parts := make([]string, len(r.LatLon))
	for i, p := range r.LatLon {
		parts[i] = fmt.Sprintf("%.6f,%.6f", p[0], p[1])
		if stop[i] {
			parts[i] += ",S"
		}
	}
	return strings.Join(parts, ";")
}

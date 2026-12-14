package match

import (
	"fmt"
	"math"
	"strings"
)

// Point is where an endpoint was placed.
type Point struct {
	Endpoint
	Node   int64   `json:"osm_node,omitempty"`
	Lat    float64 `json:"lat,omitempty"`
	Lon    float64 `json:"lon,omitempty"`
	Method string  `json:"method"` // junction, crossing, nearby-junction, hint, border, road-end, none
	Note   string  `json:"note,omitempty"`
}

// Result is one placed (or not placed) segment.
type Result struct {
	Road     string  `json:"road"`
	Segment  Segment `json:"-"`
	Text     string  `json:"text"`
	Status   string  `json:"status"` // matched, approx, unmatched
	Reason   string  `json:"reason,omitempty"`
	Points   []Point `json:"points"`
	KM       float64 `json:"km,omitempty"`
	OffRefKM float64 `json:"off_ref_km,omitempty"` // driven on ways not tagged with the road number
	// Restrictions found on the OSM ways of the section (closures, weight
	// limits below 40 t). From OSM, not from the regulation.
	Restrictions []Restriction `json:"restrictions,omitempty"`
	// Interchanges (Kreuz, Dreieck) the section passes: where it connects to
	// other motorways.
	Interchanges []Interchange `json:"interchanges,omitempty"`
	Path         [][]float64   `json:"-"` // lon, lat
}

// Interchange is a motorway junction node named Kreuz or Dreieck.
type Interchange struct {
	Name string  `json:"name"`
	Key  string  `json:"key"` // normalised name, the same on every road
	Node int64   `json:"osm_node"`
	Lat  float64 `json:"lat"`
	Lon  float64 `json:"lon"`
}

// Restriction is a closure or weight limit on part of a section.
type Restriction struct {
	Kind  string  `json:"kind"` // closed, hgv-no, maxweight
	Value float64 `json:"value,omitempty"`
	KM    float64 `json:"km"`
	Ways  []int64 `json:"osm_ways"`
	Lat   float64 `json:"lat"` // where it starts
	Lon   float64 `json:"lon"`
}

// approximate centres of the neighbour countries, used to pick the right
// road end for a "BG" (border) endpoint
var countryPt = map[string][2]float64{
	"Dänemark": {56.0, 9.5}, "Niederlande": {52.2, 5.5}, "Belgien": {50.6, 4.6}, "Luxemburg": {49.8, 6.1},
	"Frankreich": {48.0, 5.0}, "Schweiz": {46.8, 8.2}, "Österreich": {47.6, 13.8}, "Tschechien": {49.8, 15.0},
	"Tschechische Republik": {49.8, 15.0}, "Polen": {52.0, 18.0},
}

// Routing lists the highway types a route may use, per road class.
var Routing = map[string]map[string]bool{
	"A": {"motorway": true, "motorway_link": true, "trunk": true, "trunk_link": true},
	"B": {"motorway": true, "motorway_link": true, "trunk": true, "trunk_link": true, "primary": true,
		"primary_link": true, "secondary": true, "secondary_link": true, "tertiary": true, "tertiary_link": true},
}

// Place puts one segment of road ref on graph g.
func (ix *Index) Place(g *Graph, road string, s Segment) Result {
	allowed := Routing["B"]
	if strings.HasPrefix(road, "A ") {
		allowed = Routing["A"]
	}
	r := Result{Road: road, Segment: s, Text: s.Text}
	if g.Empty() {
		r.Status, r.Reason = "unmatched", "no OSM motorway carries ref "+road
		return r
	}
	if s.All {
		r.Status = "matched"
		r.Points = []Point{{Endpoint: Endpoint{Text: "gesamt"}, Method: "whole-road"}}
		for _, wi := range g.ways {
			w := ix.D.Ways[wi]
			var line [][]float64
			for _, n := range w.Nodes {
				if la, lo, ok := ix.D.Coord(n); ok {
					line = append(line, []float64{lo, la})
				}
			}
			r.Path = append(r.Path, nil) // way separator
			r.Path = append(r.Path, line...)
		}
		return r
	}
	eps := []Endpoint{s.From}
	for _, v := range s.Via {
		if v.Kind == "road" && len(v.Cross) == 1 && v.Cross[0] == road {
			continue // "über B 4" on the B 4 itself says nothing
		}
		eps = append(eps, v)
	}
	if s.To.Text != "" {
		eps = append(eps, s.To)
	}
	if len(eps) < 2 {
		r.Status, r.Reason = "unmatched", "could not read a start and an end"
		r.Points = []Point{{Endpoint: s.From, Method: "none"}}
		return r
	}
	cands := make([][]int64, len(eps))
	r.Points = make([]Point, len(eps))
	for i, e := range eps {
		cands[i], r.Points[i] = ix.resolve(g, road, e)
	}
	// road ends: decide once the other end is known
	for i, e := range eps {
		if e.Kind == "start" && len(cands[i]) == 0 {
			other := len(eps) - 1
			if i == other {
				other = 0
			}
			if n := ix.farthestEnd(g, cands[other]); n != 0 {
				cands[i] = []int64{n}
				r.Points[i].Method, r.Points[i].Note = "road-end", "road end farthest from the other endpoint"
			}
		}
	}
	for i := range eps {
		if len(cands[i]) == 0 {
			r.Status = "unmatched"
			r.Reason = fmt.Sprintf("endpoint not found: %q (%s)", eps[i].Text, r.Points[i].Note)
			return r
		}
	}
	var total, off float64
	cur := cands[0]
	var path []int64
	for i := 1; i < len(eps); i++ {
		p, d, o := ix.shortest(road, allowed, cur, cands[i])
		if p == nil {
			r.Status = "unmatched"
			r.Reason = fmt.Sprintf("no connected OSM route for %s from %q to %q", road, eps[i-1].Text, eps[i].Text)
			return r
		}
		if i == 1 {
			r.Points[0].Node = p[0]
		}
		last := p[len(p)-1]
		r.Points[i].Node = last
		total += d
		off += o
		if len(path) > 0 {
			p = p[1:]
		}
		path = append(path, p...)
		cur = []int64{last}
	}
	for i := range r.Points {
		r.Points[i].Lat, r.Points[i].Lon, _ = ix.D.Coord(r.Points[i].Node)
	}
	seenX := map[string]bool{}
	for _, n := range path {
		la, lo, _ := ix.D.Coord(n)
		r.Path = append(r.Path, []float64{lo, la})
		if j, ok := ix.jByID[n]; ok && j.Name != "" {
			for _, part := range strings.Split(j.Name, ";") {
				if isInterchange(part) && !seenX[norm(part)] {
					seenX[norm(part)] = true
					r.Interchanges = append(r.Interchanges, Interchange{Name: part, Key: norm(part), Node: n, Lat: la, Lon: lo})
				}
			}
		}
	}
	if rs := ix.restrictions(road, path); len(rs) > 0 {
		// Only report restrictions the section cannot avoid: often a parallel
		// carriageway or collector lane carries the trucks instead.
		// ends are widened to 500 m: at borders the end node can sit on a
		// car-only lane while trucks use the lane beside it
		rad := func(p Point) float64 {
			if p.Method == "border" { // truck customs lanes can be far from the car lanes
				return 2000
			}
			return 500
		}
		from := ix.around(g, path[0], rad(r.Points[0]))
		to := ix.around(g, path[len(path)-1], rad(r.Points[len(r.Points)-1]))
		if p, d, _ := ix.shortestAvoid(road, allowed, restricted, from, to); p == nil || d > 1.1*total+1000 {
			r.Restrictions = rs
		}
	}
	r.KM = math.Round(total/100) / 10
	r.OffRefKM = math.Round(off/100) / 10
	r.Status = "matched"
	for _, p := range r.Points {
		exact := p.Method == "junction" || p.Method == "crossing" || p.Method == "state-border" ||
			(p.Method == "border" && ix.Border != nil)
		if !exact {
			r.Status = "approx"
		}
	}
	// A route that mostly leaves the road is not the road: do not draw it.
	if total > 0 && off/total > 0.25 && r.OffRefKM > 1 {
		r.Status, r.Path = "unmatched", nil
		r.Reason = fmt.Sprintf("OSM route leaves %s for %.1f of %.1f km; not drawn", road, r.OffRefKM, r.KM)
		return r
	}
	if r.OffRefKM > 2 {
		r.Status = "approx"
		r.Reason = fmt.Sprintf("check: %.1f km of the route are on OSM ways not tagged %s", r.OffRefKM, road)
	}
	first, last := r.Points[0], r.Points[len(r.Points)-1]
	if len(eps) == 2 {
		straight := haversine(first.Lat, first.Lon, last.Lat, last.Lon) / 1000
		// a long route that stays on the road's own ways is the road's shape
		// (rings like the A 99); one that also uses other roads is a detour
		if straight > 1 && r.KM > 2.2*straight && off > 0.1*total {
			r.Status, r.Path = "unmatched", nil
			r.Reason = fmt.Sprintf("OSM route is %.1f km for ends %.1f km apart and uses %.1f km of other roads; not drawn", r.KM, straight, r.OffRefKM)
			return r
		}
	}
	return r
}

func (ix *Index) resolve(g *Graph, road string, e Endpoint) ([]int64, Point) {
	p := Point{Endpoint: e}
	switch e.Kind {
	case "LG":
		ns, note := ix.stateBorder(g, e.Name)
		if len(ns) == 0 {
			p.Method, p.Note = "none", note
			return nil, p
		}
		p.Method, p.Note = "state-border", note
		return ns, p
	case "local":
		p.Method, p.Note = "none", "street-level place; tried again on the street network of the Land"
		return nil, p
	case "BG":
		pt, ok := countryPt[e.Country]
		if !ok {
			p.Method, p.Note = "none", "unknown country"
			return nil, p
		}
		var ends []int64
		for _, n := range g.deadEnds() {
			if !ix.onRestricted(n) { // not a car-only customs lane
				ends = append(ends, n)
			}
		}
		note := "open road end nearest to " + e.Country
		if ix.Border != nil {
			var near []int64
			for _, n := range ends {
				la, lo, _ := ix.D.Coord(n)
				if ix.Border.Distance(la, lo) < 5000 {
					near = append(near, n)
				}
			}
			ends = near
			note = "open road end at the German border, on the " + e.Country + " side"
		}
		best, bestD := int64(0), math.Inf(1)
		for _, n := range ends {
			la, lo, _ := ix.D.Coord(n)
			if d := haversine(la, lo, pt[0], pt[1]); d < bestD {
				best, bestD = n, d
			}
		}
		if best == 0 {
			p.Method, p.Note = "none", "road has no open end at the border"
			return nil, p
		}
		p.Method, p.Note = "border", note
		return []int64{best}, p
	case "start":
		if e.Name != "" {
			if js := ix.junctionsAnywhere(e.Name); len(js) > 0 {
				best, bestD := int64(0), math.Inf(1)
				for _, n := range g.deadEnds() {
					la, lo, _ := ix.D.Coord(n)
					for _, j := range js {
						jl, jo, _ := ix.D.Coord(j)
						if d := haversine(la, lo, jl, jo); d < bestD {
							best, bestD = n, d
						}
					}
				}
				if best != 0 && bestD < 15000 {
					p.Method, p.Note = "road-end", "open road end nearest to junction "+e.Name
					return []int64{best}, p
				}
			}
		}
		p.Method, p.Note = "road-end", "decided later"
		return nil, p
	}
	if e.Kind != "road" && e.Name != "" {
		if js := ix.junctionsOn(g, e.Name, e.Kind); len(js) > 0 {
			p.Method = "junction"
			return js, p
		}
		// "AS Haiger/Burbach (A 45)" on a B road: the junction is on the A road
		for _, c := range e.Cross {
			if c == road {
				continue
			}
			if js := ix.junctionsOn(ix.RoadGraph(c), e.Name, e.Kind); len(js) > 0 {
				if ns := ix.nearestOn(g, js, 3000); len(ns) > 0 {
					p.Method, p.Note = "crossing", "where "+road+" meets "+c+" at "+e.Kind+" "+e.Name
					return ns, p
				}
			}
		}
	}
	if e.Kind == "road" && e.Hint != "" && len(e.Cross) > 0 {
		kind, name, _ := strings.Cut(e.Hint, " ")
		for _, c := range e.Cross {
			if c == road {
				continue
			}
			if js := ix.junctionsOn(ix.RoadGraph(c), name, kind); len(js) > 0 {
				if ns := ix.nearestOn(g, js, 3000); len(ns) > 0 {
					p.Method, p.Note = "crossing", "where "+road+" meets "+c+" at "+e.Hint
					return ns, p
				}
			}
		}
	}
	for _, c := range e.Cross {
		if c == road {
			continue
		}
		cg := ix.RoadGraph(c)
		if cg.Empty() {
			continue
		}
		if ns := ix.crossing(g, cg, 1500); len(ns) > 0 {
			if e.Hint != "" { // several crossings possible: keep the one nearest the hint
				if hs := ix.junctionsOn(g, strings.TrimSpace(e.Hint[3:]), e.Hint[:2]); len(hs) > 0 {
					ns = ix.closestTo(ns, hs)
				}
			}
			if len(ns) == 1 || e.Hint != "" {
				p.Method, p.Note = "crossing", "where "+road+" meets "+c
				return ns[:1], p
			}
			if e.Name != "" || e.Kind == "road" {
				p.Method, p.Note = "crossing", "where "+road+" meets "+c+" (several places; nearest used)"
				return ns, p
			}
		}
	}
	if e.Hint != "" {
		if hs := ix.junctionsOn(g, strings.TrimSpace(e.Hint[3:]), e.Hint[:2]); len(hs) > 0 {
			p.Method, p.Note = "hint", "placed at "+e.Hint+", the point the text says it is near"
			return hs, p
		}
	}
	if e.Name != "" {
		if js := ix.junctionsAnywhere(e.Name); len(js) > 0 {
			if ns := ix.nearestOn(g, js, 3000); len(ns) > 0 {
				p.Method, p.Note = "nearby-junction", "junction of that name is on another road; nearest point used"
				return ns, p
			}
		}
	}
	if e.Name != "" && (e.Kind == "AS" || e.Kind == "") {
		if ns := ix.signedExit(g, e.Name); len(ns) > 0 {
			p.Method, p.Note = "exit-sign", "no junction of that name in OSM; placed where the slip road signed \""+e.Name+"\" meets the road"
			return ns, p
		}
	}
	p.Method, p.Note = "none", "no OSM junction or crossing found"
	return nil, p
}

// crossing returns nodes of g within maxM of graph c, one per place.
func (ix *Index) crossing(g, c *Graph, maxM float64) []int64 {
	type cell [2]int
	grid := map[cell][]int64{}
	key := func(la, lo float64) cell { return cell{int(math.Floor(la * 50)), int(math.Floor(lo * 30))} }
	for _, n := range c.nodes {
		la, lo, _ := ix.D.Coord(n)
		grid[key(la, lo)] = append(grid[key(la, lo)], n)
	}
	type hit struct {
		n int64
		d float64
	}
	var hits []hit
	for _, n := range g.nodes {
		la, lo, _ := ix.D.Coord(n)
		k := key(la, lo)
		best := math.Inf(1)
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				for _, m := range grid[cell{k[0] + dy, k[1] + dx}] {
					ml, mo, _ := ix.D.Coord(m)
					if d := haversine(la, lo, ml, mo); d < best {
						best = d
					}
				}
			}
		}
		if best <= maxM {
			hits = append(hits, hit{n, best})
		}
	}
	// cluster: keep the closest node per 3 km
	var out []int64
	used := make([]bool, len(hits))
	for {
		bi := -1
		for i, h := range hits {
			if !used[i] && (bi < 0 || h.d < hits[bi].d) {
				bi = i
			}
		}
		if bi < 0 {
			break
		}
		out = append(out, hits[bi].n)
		bl, bo, _ := ix.D.Coord(hits[bi].n)
		for i, h := range hits {
			hl, ho, _ := ix.D.Coord(h.n)
			if haversine(bl, bo, hl, ho) < 3000 {
				used[i] = true
			}
		}
	}
	return out
}

func (ix *Index) closestTo(ns, ref []int64) []int64 {
	best, bestD := int64(0), math.Inf(1)
	for _, n := range ns {
		la, lo, _ := ix.D.Coord(n)
		for _, r := range ref {
			rl, ro, _ := ix.D.Coord(r)
			if d := haversine(la, lo, rl, ro); d < bestD {
				best, bestD = n, d
			}
		}
	}
	return []int64{best}
}

func (ix *Index) farthestEnd(g *Graph, other []int64) int64 {
	if len(other) == 0 {
		return 0
	}
	ol, oo, _ := ix.D.Coord(other[0])
	best, bestD := int64(0), -1.0
	for _, n := range g.deadEnds() {
		la, lo, _ := ix.D.Coord(n)
		if d := haversine(la, lo, ol, oo); d > bestD {
			best, bestD = n, d
		}
	}
	return best
}

var states = []string{"Baden-Württemberg", "Bayern", "Berlin", "Brandenburg", "Bremen", "Hamburg", "Hessen",
	"Mecklenburg-Vorpommern", "Niedersachsen", "Nordrhein-Westfalen", "Rheinland-Pfalz", "Saarland", "Sachsen-Anhalt",
	"Sachsen", "Schleswig-Holstein", "Thüringen"}

// stateBorder finds where g crosses the border between the two states named
// in text ("Bayern/Thüringen").
func (ix *Index) stateBorder(g *Graph, text string) ([]int64, string) {
	t := strings.ReplaceAll(text, "Baden Württemberg", "Baden-Württemberg")
	var found []string
	for _, st := range states {
		if strings.Contains(t, st) && !(st == "Sachsen" && strings.Contains(t, "Sachsen-Anhalt") && strings.Count(t, "Sachsen") == 1) {
			found = append(found, st)
			t = strings.Replace(t, st, "", 1)
		}
	}
	if len(found) != 2 {
		return nil, "could not read two state names"
	}
	a, b := ix.D.Boundaries[found[0]], ix.D.Boundaries[found[1]]
	if len(a) == 0 || len(b) == 0 {
		return nil, "state boundary not in the OSM extract"
	}
	inA := map[int64]bool{}
	for _, w := range a {
		inA[w] = true
	}
	border := &Graph{adj: map[int64][]edge{}}
	for _, w := range b {
		if !inA[w] {
			continue
		}
		nodes := ix.D.BoundaryWays[w]
		for k := 1; k < len(nodes); k++ {
			border.adj[nodes[k-1]] = append(border.adj[nodes[k-1]], edge{nodes[k], 0})
			border.adj[nodes[k]] = append(border.adj[nodes[k]], edge{nodes[k-1], 0})
		}
	}
	for n := range border.adj {
		border.nodes = append(border.nodes, n)
	}
	if len(border.nodes) == 0 {
		return nil, "no shared border between " + found[0] + " and " + found[1]
	}
	ns := ix.crossing(g, border, 400)
	if len(ns) == 0 {
		return nil, "road does not reach the " + found[0] + "/" + found[1] + " border in OSM"
	}
	note := "where the road crosses the " + found[0] + "/" + found[1] + " border"
	if len(ns) > 1 {
		note += fmt.Sprintf(" (%d places; the one that gives the shortest section is used)", len(ns))
	}
	return ns, note
}

// restrictions sums closures and weight limits (< 40 t) along a node path,
// on ways that carry the road's own number only.
func (ix *Index) restrictions(road string, path []int64) []Restriction {
	acc := map[string]*Restriction{}
	var order []string
	for i := 1; i < len(path); i++ {
		a, b := path[i-1], path[i]
		for _, e := range ix.adj[a] {
			if e.to != b {
				continue
			}
			w := ix.D.Ways[e.way]
			onRoad := false
			for _, r := range w.Ref {
				if r == road {
					onRoad = true
				}
			}
			if !onRoad {
				break
			}
			var key, kind string
			var val float64
			switch {
			case w.Access == "no":
				key, kind = "closed", "closed"
			case w.Access == "hgv=no":
				key, kind = "hgv-no", "hgv-no"
			case w.MaxWeight > 0 && w.MaxWeight < 40:
				key, kind, val = fmt.Sprintf("maxweight-%g", w.MaxWeight), "maxweight", w.MaxWeight
			}
			if key != "" {
				r, ok := acc[key]
				if !ok {
					r = &Restriction{Kind: kind, Value: val}
					r.Lat, r.Lon, _ = ix.D.Coord(a)
					acc[key] = r
					order = append(order, key)
				}
				r.KM += e.len / 1000
				if len(r.Ways) == 0 || r.Ways[len(r.Ways)-1] != w.ID {
					r.Ways = append(r.Ways, w.ID)
				}
			}
			break
		}
	}
	var out []Restriction
	for _, k := range order {
		r := *acc[k]
		r.KM = math.Round(r.KM*10) / 10
		if r.KM < 0.05 {
			continue
		}
		out = append(out, r)
	}
	return out
}

// onRestricted reports whether every way at node n is closed or limited.
func (ix *Index) onRestricted(n int64) bool {
	es := ix.adj[n]
	if len(es) == 0 {
		return false
	}
	for _, e := range es {
		if !restricted(&ix.D.Ways[e.way]) {
			return false
		}
	}
	return true
}

// around returns the nodes of g within m metres of node n (n included).
func (ix *Index) around(g *Graph, n int64, m float64) []int64 {
	la, lo, _ := ix.D.Coord(n)
	out := []int64{n}
	for _, x := range g.nodes {
		xl, xo, _ := ix.D.Coord(x)
		if math.Abs(xl-la) < 0.03 && math.Abs(xo-lo) < 0.05 && x != n && haversine(la, lo, xl, xo) <= m {
			out = append(out, x)
		}
	}
	return out
}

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
	Road     string      `json:"road"`
	Segment  Segment     `json:"-"`
	Text     string      `json:"text"`
	Status   string      `json:"status"` // matched, approx, unmatched
	Reason   string      `json:"reason,omitempty"`
	Points   []Point     `json:"points"`
	KM       float64     `json:"km,omitempty"`
	OffRefKM float64     `json:"off_ref_km,omitempty"` // driven on ways not tagged with the road number
	Path     [][]float64 `json:"-"`                    // lon, lat
}

// approximate centres of the neighbour countries, used to pick the right
// road end for a "BG" (border) endpoint
var countryPt = map[string][2]float64{
	"Dänemark": {56.0, 9.5}, "Niederlande": {52.2, 5.5}, "Belgien": {50.6, 4.6}, "Luxemburg": {49.8, 6.1},
	"Frankreich": {48.0, 5.0}, "Schweiz": {46.8, 8.2}, "Österreich": {47.6, 13.8}, "Tschechien": {49.8, 15.0},
	"Tschechische Republik": {49.8, 15.0}, "Polen": {52.0, 18.0},
}

// Place puts one segment of road ref on graph g.
func (ix *Index) Place(g *Graph, road string, s Segment) Result {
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
	eps := append([]Endpoint{s.From}, s.Via...)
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
		p, d, o := ix.shortest(road, cur, cands[i])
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
	for _, n := range path {
		la, lo, _ := ix.D.Coord(n)
		r.Path = append(r.Path, []float64{lo, la})
	}
	r.KM = math.Round(total/100) / 10
	r.OffRefKM = math.Round(off/100) / 10
	r.Status = "matched"
	for _, p := range r.Points {
		if p.Method != "junction" && p.Method != "crossing" {
			r.Status = "approx"
		}
	}
	if r.OffRefKM > 2 {
		r.Status = "approx"
		r.Reason = fmt.Sprintf("check: %.1f km of the route are on OSM ways not tagged %s", r.OffRefKM, road)
	}
	first, last := r.Points[0], r.Points[len(r.Points)-1]
	if len(eps) == 2 {
		straight := haversine(first.Lat, first.Lon, last.Lat, last.Lon) / 1000
		if straight > 1 && r.KM > 2.2*straight {
			r.Status = "approx"
			r.Reason = fmt.Sprintf("check: route is %.1f km but the ends are only %.1f km apart", r.KM, straight)
		}
	}
	return r
}

func (ix *Index) resolve(g *Graph, road string, e Endpoint) ([]int64, Point) {
	p := Point{Endpoint: e}
	switch e.Kind {
	case "LG":
		p.Method, p.Note = "none", "state borders (LG) are not supported yet"
		return nil, p
	case "BG":
		pt, ok := countryPt[e.Country]
		if !ok {
			p.Method, p.Note = "none", "unknown country"
			return nil, p
		}
		ends := g.deadEnds()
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

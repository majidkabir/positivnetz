package local

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Override places one section from waypoints that research found (a start,
// points on the named roads, an end), instead of from the regulation text
// alone. The line is routed on OSM through the points, preferring the
// roads listed.
type Override struct {
	ID      string     `json:"id"`
	Points  []Waypoint `json:"points"`
	Roads   []string   `json:"roads,omitempty"`
	Sources []string   `json:"sources,omitempty"`
	Note    string     `json:"note,omitempty"`
	// Parts splits the points into separate pieces that must not be
	// joined: each entry is an inclusive [first, last] point index range.
	Parts [][2]int `json:"parts,omitempty"`
}

// Waypoint is a point the section passes, with what it is.
type Waypoint struct {
	Lat   float64 `json:"lat"`
	Lon   float64 `json:"lon"`
	Label string  `json:"label"`
}

// InBounds reports whether the override's first point lies in this index.
func (ix *Index) InBounds(o Override, land box) bool {
	return len(o.Points) > 0 && land.has(o.Points[0].Lat, o.Points[0].Lon)
}

// PlaceOverride routes the section through the waypoints.
func (ix *Index) PlaceOverride(o Override) Result {
	res := Result{Status: "unmatched"}
	if len(o.Points) < 2 {
		res.Reason = "individual placement needs at least two points"
		return res
	}
	area := emptyBox()
	for _, p := range o.Points {
		area.add(p.Lat, p.Lon)
	}
	area = area.grow(3000)
	pref := map[int]bool{}
	for _, r := range o.Roads {
		for _, wi := range ix.waysNamed(r, area) {
			pref[wi] = true
		}
	}
	// snap each point to a routable node near it. Research points are
	// sometimes a little off the road (read from a map, or the address of a
	// building), so a named road may be up to 400 m away; any other road
	// must be within 150 m, and within 60 m to win over a named road that
	// is further than 150 m.
	// A dual carriageway has the point's road on both sides. When the
	// nearest road is one-way, the nearest node of every other one-way way of
	// the same kind within 60 m more is also a candidate, and the router
	// picks the side that needs no turn through ramps. Elsewhere the point
	// snaps to its nearest node.
	oneway := func(wi int) bool {
		w := ix.D.Ways[wi]
		return w.Oneway == "yes" || w.Oneway == "1" || w.Oneway == "-1" || w.Highway == "motorway"
	}
	snap := func(p Waypoint) ([]int64, float64) {
		pb := emptyBox()
		pb.add(p.Lat, p.Lon)
		pb = pb.grow(400)
		type cand struct {
			n   int64
			d   float64 // to the nearest node of the way
			seg float64 // to the way itself
			wi  int
		}
		nearN := map[int]cand{} // nearest node per named way
		nearA := map[int]cand{} // nearest node per way
		for wi := range ix.D.Ways {
			if !pb.meets(ix.wayBox[wi]) {
				continue
			}
			seg := math.Inf(1)
			var pla, plo float64
			for k, n := range ix.D.Ways[wi].Nodes {
				la, lo, ok := ix.D.Coord(n)
				if !ok {
					continue
				}
				if k > 0 {
					seg = math.Min(seg, segDist(p.Lat, p.Lon, pla, plo, la, lo))
				}
				pla, plo = la, lo
				if len(ix.adj[n]) == 0 {
					continue
				}
				d := hav(p.Lat, p.Lon, la, lo)
				if d > 400 {
					continue
				}
				if c, ok := nearA[wi]; !ok || d < c.d {
					nearA[wi] = cand{n, d, 0, wi}
				}
			}
			if c, ok := nearA[wi]; ok {
				c.seg = math.Min(seg, c.d)
				nearA[wi] = c
				if pref[wi] {
					nearN[wi] = c
				}
			}
		}
		pick := func(cs map[int]cand) ([]int64, float64) {
			best := cand{d: math.Inf(1)}
			for _, c := range cs {
				// ties (a node shared by two ways): lower node, then lower
				// way, so every run picks the same
				if c.d < best.d || c.d == best.d && (c.n < best.n || c.n == best.n && c.wi < best.wi) {
					best = c
				}
			}
			out := []int64{best.n}
			if oneway(best.wi) {
				for _, c := range cs {
					// the other carriageway: its line is close, even if
					// its nearest node is further along the road
					if c.n != best.n && oneway(c.wi) && c.seg <= best.d+60 {
						out = append(out, c.n)
					}
				}
				sort.Slice(out[1:], func(i, j int) bool { return out[1+i] < out[1+j] })
			}
			return out, best.d
		}
		bestOf := func(cs map[int]cand) float64 {
			m := math.Inf(1)
			for _, c := range cs {
				m = math.Min(m, c.d)
			}
			return m
		}
		bestN, bestA := bestOf(nearN), bestOf(nearA)
		switch {
		case bestN <= 150:
			return pick(nearN)
		case bestA <= 60:
			return pick(nearA)
		case bestN <= 400:
			return pick(nearN)
		case bestA <= 150:
			return pick(nearA)
		}
		return nil, 0
	}
	pieces := o.Parts
	if len(pieces) == 0 {
		pieces = [][2]int{{0, len(o.Points) - 1}}
	}
	for _, pc := range pieces {
		if pc[0] < 0 || pc[1] >= len(o.Points) || pc[0] >= pc[1] {
			res.Reason = fmt.Sprintf("individual placement: bad piece %v", pc)
			return res
		}
	}
	var lines [][]int64
	var gaps []string
	var total, onNamed, worst float64
	for _, pc := range pieces {
		var path, cur []int64
		for i := pc[0]; i <= pc[1]; i++ {
			p := o.Points[i]
			ns, d := snap(p)
			er := ElementResult{Text: p.Label, Found: "point"}
			if ns == nil {
				er.Found, er.Note = "skipped", "no road within 150 m of this point (400 m for a named road)"
				res.Elements = append(res.Elements, er)
				res.Reason = fmt.Sprintf("individual placement: no road near point %q", p.Label)
				return res
			}
			res.Elements = append(res.Elements, er)
			worst = math.Max(worst, d)
			if i == pc[0] {
				cur = ns
				continue
			}
			q, l, ln := ix.route(cur, ns, pref, area, true)
			if q == nil {
				res.Reason = fmt.Sprintf("individual placement: no OSM route from %q to %q", o.Points[i-1].Label, p.Label)
				return res
			}
			if len(pref) > 0 && len(q) > 1 {
				// a long way round on other roads means the named road is cut
				// in OSM here (a closed bridge, a construction site): leave a
				// gap instead of drawing the detour
				la1, lo1, _ := ix.D.Coord(q[0])
				la2, lo2, _ := ix.D.Coord(q[len(q)-1])
				if straight := hav(la1, lo1, la2, lo2); l > 2.5*straight+1000 && ln < 0.5*l {
					if len(path) > 1 {
						lines = append(lines, path)
					}
					path, cur = nil, ns
					gaps = append(gaps, fmt.Sprintf("%q – %q", o.Points[i-1].Label, p.Label))
					continue
				}
			}
			if len(path) > 0 && len(q) > 0 && path[len(path)-1] == q[0] {
				q = q[1:]
			}
			path = append(path, q...)
			total += l
			onNamed += ln
			if len(path) > 0 {
				cur = []int64{path[len(path)-1]}
			}
		}
		if len(path) > 1 {
			lines = append(lines, path)
		}
	}
	// a point placed a little past the turn the line takes (or before it)
	// makes the line run along a street and back the same way: cut that
	// stub off, and count the length again
	trimmed := 0.0
	for i, path := range lines {
		t := ix.trimSpikes(path, pref)
		trimmed += ix.pathLen(path) - ix.pathLen(t)
		lines[i] = t
	}
	if trimmed > 0 {
		kept := math.Max(total-trimmed, 0)
		if total > 0 {
			onNamed *= kept / total
		}
		total = kept
	}
	if total < 10 {
		res.Reason = "individual placement: the points are on the same spot; nothing to draw"
		return res
	}
	for _, path := range lines {
		var line [][2]float64
		for _, n := range path {
			la, lo, _ := ix.D.Coord(n)
			line = append(line, [2]float64{lo, la})
		}
		res.Lines = append(res.Lines, line)
	}
	res.KM = math.Round(total/100) / 10
	res.Status = "matched"
	res.Reason = "placed individually from points found by research (AI, not checked by a person)"
	if len(pref) > 0 && onNamed/total < 0.5 {
		res.Status = "approx"
		res.Reason += fmt.Sprintf("; only %.0f%% on the named roads", 100*onNamed/total)
	}
	if len(gaps) > 0 {
		res.Status = "approx"
		res.Reason += fmt.Sprintf("; left a gap where OSM has no way along the named roads: %s", strings.Join(gaps, "; "))
	}
	if worst > 50 {
		res.Status = "approx"
		res.Reason += fmt.Sprintf("; a point is %.0f m from the nearest road", worst)
	}
	res.Sources = o.Sources
	return res
}

// LoadOverrides reads the individual placements (*.json in dir), by section id.
func LoadOverrides(dir string) (map[string]Override, error) {
	out := map[string]Override{}
	files, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		var list []Override
		if err := json.Unmarshal(b, &list); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		for _, o := range list {
			out[o.ID] = o
		}
	}
	return out, nil
}

// segDist is the distance in metres from a point to the segment a–b
// (flat approximation, fine at these distances).
func segDist(la, lo, la1, lo1, la2, lo2 float64) float64 {
	k := math.Cos(la * math.Pi / 180)
	x, y := lo*k*111320, la*111320
	x1, y1 := lo1*k*111320, la1*111320
	x2, y2 := lo2*k*111320, la2*111320
	dx, dy := x2-x1, y2-y1
	t := 0.0
	if l := dx*dx + dy*dy; l > 0 {
		t = math.Max(0, math.Min(1, ((x-x1)*dx+(y-y1)*dy)/l))
	}
	return math.Hypot(x-(x1+t*dx), y-(y1+t*dy))
}

// trimSpikes removes stretches where a path runs out and back over the
// same nodes because a point lies past the turn the section takes: the stub
// runs along a road the rest of the line also uses, or along a road the
// text does not name. A stub along a named road that the rest of the line
// does not use is an arm the text names (several streets of an estate),
// and stays.
func (ix *Index) trimSpikes(path []int64, named map[int]bool) []int64 {
	wayOf := func(u, v int64) int {
		for _, e := range ix.adj[u] {
			if e.to == v {
				return int(e.way)
			}
		}
		return -1
	}
	key := func(w int) string {
		if w < 0 {
			return ""
		}
		x := ix.D.Ways[w]
		return strings.Join(x.Ref, ";") + "|" + x.Name
	}
	kept := map[int]bool{} // tips already judged to be arms
	for {
		changed := false
		for t := 1; t+1 < len(path); t++ {
			if kept[t] || path[t-1] != path[t+1] {
				continue
			}
			k := 1
			for t-k-1 >= 0 && t+k+1 < len(path) && path[t-k-1] == path[t+k+1] {
				k++
			}
			// spike: path[t-k .. t] out, path[t .. t+k] back
			spike := map[string]bool{}
			arm := false
			for i := t - k; i < t; i++ {
				w := wayOf(path[i], path[i+1])
				if w >= 0 && named[w] {
					spike[key(w)] = true
				}
			}
			rest := map[string]bool{}
			for i := 0; i+1 < len(path); i++ {
				if i >= t-k && i < t+k {
					continue
				}
				if w := wayOf(path[i], path[i+1]); w >= 0 {
					rest[key(w)] = true
				}
			}
			for kk := range spike {
				if !rest[kk] {
					arm = true
				}
			}
			if arm {
				kept[t] = true
				continue
			}
			path = append(append([]int64{}, path[:t-k+1]...), path[t+k+1:]...)
			changed = true
			break
		}
		if !changed {
			return path
		}
		kept = map[int]bool{} // indices moved: judge again
	}
}

// pathLen is the length of a node path in metres.
func (ix *Index) pathLen(path []int64) float64 {
	var l float64
	for i := 1; i < len(path); i++ {
		a1, o1, _ := ix.D.Coord(path[i-1])
		a2, o2, _ := ix.D.Coord(path[i])
		l += hav(a1, o1, a2, o2)
	}
	return l
}

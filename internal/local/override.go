package local

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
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
	snap := func(p Waypoint) ([]int64, float64) {
		pb := emptyBox()
		pb.add(p.Lat, p.Lon)
		pb = pb.grow(400)
		var named, any int64
		bestN, bestA := math.Inf(1), math.Inf(1)
		for wi := range ix.D.Ways {
			if !pb.meets(ix.wayBox[wi]) {
				continue
			}
			for _, n := range ix.D.Ways[wi].Nodes {
				if len(ix.adj[n]) == 0 {
					continue
				}
				la, lo, ok := ix.D.Coord(n)
				if !ok {
					continue
				}
				d := hav(p.Lat, p.Lon, la, lo)
				if pref[wi] && d < bestN {
					bestN, named = d, n
				}
				if d < bestA {
					bestA, any = d, n
				}
			}
		}
		switch {
		case bestN <= 150:
			return []int64{named}, bestN
		case bestA <= 60:
			return []int64{any}, bestA
		case bestN <= 400:
			return []int64{named}, bestN
		case bestA <= 150:
			return []int64{any}, bestA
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

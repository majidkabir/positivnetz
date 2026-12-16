// Package evidence describes a drawn line in plain OSM terms, for checking
// it against the regulation's wording: which road lies under each stretch,
// what is at both ends, and where the streets the text names really are.
// It does not use the matcher's code or its verdicts, only OSM data, so a
// reviewer can judge a section independently of how it was placed.
package evidence

import (
	"math"
	"regexp"
	"sort"
	"strings"

	"github.com/majidkabir/positivnetz/internal/osm"
)

// Run is a stretch of the drawn line on one road.
type Run struct {
	FromKM float64 `json:"from_km"`
	ToKM   float64 `json:"to_km"`
	Road   string  `json:"road"`
}

// End describes the start or end of the line.
type End struct {
	Lat    float64  `json:"lat"`
	Lon    float64  `json:"lon"`
	Place  string   `json:"place,omitempty"`
	PlaceM int      `json:"place_m,omitempty"`
	Town   string   `json:"town,omitempty"`
	TownM  int      `json:"town_m,omitempty"`
	Roads  []string `json:"roads_within_60m,omitempty"`
}

// Named is where a name from the text is found in OSM.
type Named struct {
	Name     string `json:"name"`
	NearestM int    `json:"nearest_m"`
	Place    string `json:"near_place,omitempty"`
}

// Item is the evidence for one drawn section.
type Item struct {
	ID    string  `json:"id"`
	Road  string  `json:"road_cell,omitempty"`
	Text  string  `json:"text"`
	KM    float64 `json:"km"`
	Parts int     `json:"line_parts"`
	// Pieces counts the parts that do not touch each other (an end within
	// 30 m of another part): a whole street that branches is one piece.
	Pieces int     `json:"separate_pieces"`
	Runs   []Run   `json:"runs"`
	OffKM  float64 `json:"km_not_on_any_road,omitempty"`
	// BackKM is how far the line runs back over itself (out along a street
	// and back the same way): drawn twice, so not a stretch of the section.
	BackKM   float64  `json:"km_doubled_back,omitempty"`
	Start    End      `json:"start"`
	End      End      `json:"end"`
	Named    []Named  `json:"names_in_osm,omitempty"`
	NotFound []string `json:"names_not_in_osm_nearby,omitempty"`
	Note     string   `json:"note,omitempty"`
}

type seg struct {
	way  int
	a, b [2]float64 // lat, lon
}

// Index holds OSM roads and places for lookups.
type Index struct {
	d      *osm.Data
	grid   map[[2]int32][]seg
	byName map[string][]int
	places []osm.Place
}

const cellLat, cellLon = 0.002, 0.003

func cellOf(lat, lon float64) [2]int32 {
	return [2]int32{int32(math.Floor(lat / cellLat)), int32(math.Floor(lon / cellLon))}
}

// NewIndex indexes every road of d.
func NewIndex(d *osm.Data) *Index {
	ix := &Index{d: d, grid: map[[2]int32][]seg{}, byName: map[string][]int{}}
	for wi, w := range d.Ways {
		if w.Highway == "" {
			continue
		}
		for _, n := range strings.Split(w.Name, ";") {
			if k := key(n); k != "" {
				ix.byName[k] = append(ix.byName[k], wi)
			}
		}
		for _, r := range w.Ref {
			if k := key(r); k != "" {
				ix.byName[k] = append(ix.byName[k], wi)
			}
		}
		var prev [2]float64
		for i, n := range w.Nodes {
			la, lo, ok := d.Coord(n)
			if !ok {
				continue
			}
			p := [2]float64{la, lo}
			if i > 0 && prev != [2]float64{} {
				s := seg{way: wi, a: prev, b: p}
				c0, c1 := cellOf(math.Min(prev[0], la), math.Min(prev[1], lo)), cellOf(math.Max(prev[0], la), math.Max(prev[1], lo))
				for y := c0[0]; y <= c1[0]; y++ {
					for x := c0[1]; x <= c1[1]; x++ {
						ix.grid[[2]int32{y, x}] = append(ix.grid[[2]int32{y, x}], s)
					}
				}
			}
			prev = p
		}
	}
	for _, p := range d.Places {
		switch p.Kind {
		case "city", "town", "village", "suburb", "hamlet", "quarter":
			ix.places = append(ix.places, p)
		}
	}
	return ix
}

var reNonWord = regexp.MustCompile(`[^\pL\pN]+`)

// key normalises a street name or road number for comparison.
func key(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "str.", "straße")
	s = strings.ReplaceAll(s, "strasse", "straße")
	return reNonWord.ReplaceAllString(s, "")
}

// metres between two lat/lon points
func dist(a, b [2]float64) float64 {
	const r = 6371000.0
	la1, la2 := a[0]*math.Pi/180, b[0]*math.Pi/180
	dla, dlo := la2-la1, (b[1]-a[1])*math.Pi/180
	h := math.Sin(dla/2)*math.Sin(dla/2) + math.Cos(la1)*math.Cos(la2)*math.Sin(dlo/2)*math.Sin(dlo/2)
	return 2 * r * math.Asin(math.Sqrt(h))
}

// distance from p to segment a–b, metres (flat projection around p)
func segDist(p, a, b [2]float64) float64 {
	k := math.Cos(p[0] * math.Pi / 180)
	ax, ay := (a[1]-p[1])*k, a[0]-p[0]
	bx, by := (b[1]-p[1])*k, b[0]-p[0]
	dx, dy := bx-ax, by-ay
	t := 0.0
	if l := dx*dx + dy*dy; l > 0 {
		t = math.Max(0, math.Min(1, -(ax*dx+ay*dy)/l))
	}
	x, y := ax+t*dx, ay+t*dy
	return math.Sqrt(x*x+y*y) * 111320
}

func (ix *Index) label(wi int) string {
	w := ix.d.Ways[wi]
	var parts []string
	if len(w.Ref) > 0 {
		parts = append(parts, strings.Join(w.Ref, "/"))
	}
	if w.Name != "" {
		parts = append(parts, strings.ReplaceAll(w.Name, ";", " / "))
	}
	if len(parts) == 0 {
		return "(ohne Namen, " + w.Highway + ")"
	}
	if strings.HasSuffix(w.Highway, "_link") {
		parts = append(parts, "(Rampe)")
	}
	return strings.Join(parts, " ")
}

// near returns the ways within r metres of p, nearest first.
func (ix *Index) near(p [2]float64, r float64) []int {
	c := cellOf(p[0], p[1])
	best := map[int]float64{}
	for dy := int32(-1); dy <= 1; dy++ {
		for dx := int32(-1); dx <= 1; dx++ {
			for _, s := range ix.grid[[2]int32{c[0] + dy, c[1] + dx}] {
				if d := segDist(p, s.a, s.b); d <= r {
					if old, ok := best[s.way]; !ok || d < old {
						best[s.way] = d
					}
				}
			}
		}
	}
	ws := make([]int, 0, len(best))
	for w := range best {
		ws = append(ws, w)
	}
	sort.Slice(ws, func(i, j int) bool {
		if best[ws[i]] != best[ws[j]] {
			return best[ws[i]] < best[ws[j]]
		}
		return ws[i] < ws[j]
	})
	return ws
}

func (ix *Index) town(p [2]float64) (string, int) {
	name, bd := "", 20000.0
	for _, pl := range ix.places {
		if pl.Kind != "city" && pl.Kind != "town" {
			continue
		}
		if d := dist(p, [2]float64{pl.Lat, pl.Lon}); d < bd {
			name, bd = pl.Name, d
		}
	}
	return name, int(bd)
}

func (ix *Index) place(p [2]float64) (string, int) {
	name, bd := "", 10000.0
	for _, pl := range ix.places {
		if d := dist(p, [2]float64{pl.Lat, pl.Lon}); d < bd {
			name, bd = pl.Name, d
		}
	}
	return name, int(bd)
}

// sample returns points along the lines (lat, lon) and their km positions.
func sample(lines [][][2]float64) ([][2]float64, []float64, float64) {
	total := 0.0
	for _, l := range lines {
		for i := 1; i < len(l); i++ {
			total += dist([2]float64{l[i-1][1], l[i-1][0]}, [2]float64{l[i][1], l[i][0]})
		}
	}
	step := 250.0
	if total/step > 80 {
		step = total / 80
	}
	var pts [][2]float64
	var kms []float64
	at := 0.0
	for _, l := range lines {
		for i := range l {
			p := [2]float64{l[i][1], l[i][0]}
			if i == 0 {
				pts, kms = append(pts, p), append(kms, at)
				continue
			}
			q := [2]float64{l[i-1][1], l[i-1][0]}
			d := dist(q, p)
			for n := 1; float64(n)*step < d; n++ {
				f := float64(n) * step / d
				pts = append(pts, [2]float64{q[0] + f*(p[0]-q[0]), q[1] + f*(p[1]-q[1])})
				kms = append(kms, at+float64(n)*step)
			}
			at += d
			pts, kms = append(pts, p), append(kms, at)
		}
	}
	return pts, kms, total
}

var reSplit = regexp.MustCompile(`\s*(?:[(),;/–]|\bund\b|\bbis\b|\bvon\b|\büber\b|\bin\b|\bauf\b)\s*`)
var reStreetish = regexp.MustCompile(`(?i)(straße|str\.|weg|allee|ring|platz|damm|chaussee|gasse|ufer|brücke|steig|pfad|kamp|feld)$|^(?:[ABLKS]|St|SR|[A-ZÄÖÜ]{2,3})\s?\d+[a-z]?$`)

// candidates are names from the text worth looking up in OSM.
func candidates(texts []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range texts {
		for _, p := range reSplit.Split(t, -1) {
			p = strings.TrimSpace(strings.Trim(p, " .:-"))
			if !reStreetish.MatchString(p) || len(p) < 3 {
				continue
			}
			if k := key(p); k != "" && !seen[k] {
				seen[k] = true
				out = append(out, p)
			}
		}
	}
	return out
}

// Describe builds the evidence for one drawn section. lines are GeoJSON
// (lon, lat); texts are the regulation's wording (row and first cell).
func (ix *Index) Describe(id, road, text string, km float64, lines [][][2]float64) Item {
	it := Item{ID: id, Road: road, Text: text, KM: km, Parts: len(lines), Pieces: pieces(lines), BackKM: doubledBack(lines)}
	pts, kms, total := sample(lines)
	if len(pts) == 0 {
		return it
	}
	it.KM = math.Round(total/100) / 10
	// roads under the line
	cur, from := "", 0.0
	off := 0.0
	for i, p := range pts {
		lab := "(keine Straße in 40 m)"
		if ws := ix.near(p, 40); len(ws) > 0 {
			lab = ix.label(ws[0])
			// stay on the current road while it is still within reach: a
			// ramp running alongside is not a change of road
			for _, w := range ws {
				if ix.label(w) == cur {
					lab = cur
				}
			}
		} else if i > 0 {
			off += kms[i] - kms[i-1]
		}
		if lab != cur {
			if cur != "" {
				it.Runs = append(it.Runs, Run{round(from), round(kms[i]), cur})
			}
			cur, from = lab, kms[i]
		}
	}
	it.Runs = append(it.Runs, Run{round(from), round(kms[len(kms)-1]), cur})
	it.OffKM = round(off)
	end := func(p [2]float64) End {
		e := End{Lat: math.Round(p[0]*1e5) / 1e5, Lon: math.Round(p[1]*1e5) / 1e5}
		e.Place, e.PlaceM = ix.place(p)
		if e.Town, e.TownM = ix.town(p); e.Town == e.Place {
			e.Town, e.TownM = "", 0
		}
		seen := map[string]bool{}
		for _, w := range ix.near(p, 60) {
			if l := ix.label(w); !seen[l] {
				seen[l] = true
				e.Roads = append(e.Roads, l)
			}
		}
		return e
	}
	it.Start, it.End = end(pts[0]), end(pts[len(pts)-1])
	// where the names in the text are
	for _, c := range candidates([]string{road, text}) {
		ws := ix.byName[key(c)]
		if len(ws) == 0 {
			it.NotFound = append(it.NotFound, c)
			continue
		}
		bd, bp := math.Inf(1), [2]float64{}
		for _, wi := range ws {
			for _, n := range ix.d.Ways[wi].Nodes {
				la, lo, ok := ix.d.Coord(n)
				if !ok {
					continue
				}
				q := [2]float64{la, lo}
				for _, p := range pts {
					if d := dist(p, q); d < bd {
						bd, bp = d, q
					}
				}
			}
		}
		if bd > 30000 {
			it.NotFound = append(it.NotFound, c)
			continue
		}
		pl, _ := ix.place(bp)
		it.Named = append(it.Named, Named{c, int(bd), pl})
	}
	return it
}

func pieces(lines [][][2]float64) int {
	parent := make([]int, len(lines))
	for i := range parent {
		parent[i] = i
	}
	find := func(i int) int {
		for parent[i] != i {
			i = parent[i]
		}
		return i
	}
	touch := func(a, b [][2]float64) bool {
		for _, e := range [][2]float64{a[0], a[len(a)-1]} {
			for _, p := range b {
				if dist([2]float64{e[1], e[0]}, [2]float64{p[1], p[0]}) <= 30 {
					return true
				}
			}
		}
		return false
	}
	for i := range lines {
		for j := i + 1; j < len(lines); j++ {
			if len(lines[i]) > 0 && len(lines[j]) > 0 && (touch(lines[i], lines[j]) || touch(lines[j], lines[i])) {
				parent[find(i)] = find(j)
			}
		}
	}
	n := 0
	for i := range lines {
		if find(i) == i {
			n++
		}
	}
	return n
}

func round(km float64) float64 { return math.Round(km/100) / 10 }

// doubledBack measures, in km, how much of each line part runs back over
// itself: points every 20 m that lie within 12 m of a point of the same
// part more than 120 m further along. Both legs count, so the sum is halved.
func doubledBack(lines [][][2]float64) float64 {
	const step, near, apart = 20.0, 12.0, 120.0
	hits := 0
	for _, l := range lines {
		var pts [][2]float64 // lat, lon
		var along []float64
		at := 0.0
		for i := range l {
			p := [2]float64{l[i][1], l[i][0]}
			if i == 0 {
				pts, along = append(pts, p), append(along, 0)
				continue
			}
			q := [2]float64{l[i-1][1], l[i-1][0]}
			d := dist(q, p)
			for n := 1; float64(n)*step < d; n++ {
				f := float64(n) * step / d
				pts = append(pts, [2]float64{q[0] + f*(p[0]-q[0]), q[1] + f*(p[1]-q[1])})
				along = append(along, at+float64(n)*step)
			}
			at += d
			pts, along = append(pts, p), append(along, at)
		}
		if at < apart {
			continue
		}
		type cell struct{ a, b int }
		key := func(p [2]float64) cell {
			return cell{int(math.Floor(p[0] * 111320 / near)), int(math.Floor(p[1] * 111320 * math.Cos(p[0]*math.Pi/180) / near))}
		}
		grid := map[cell][]int{}
		for i, p := range pts {
			k := key(p)
			grid[k] = append(grid[k], i)
		}
		for i, p := range pts {
			k := key(p)
			found := false
			for da := -1; da <= 1 && !found; da++ {
				for db := -1; db <= 1 && !found; db++ {
					for _, j := range grid[cell{k.a + da, k.b + db}] {
						if math.Abs(along[j]-along[i]) > apart && dist(p, pts[j]) < near {
							found = true
							break
						}
					}
				}
			}
			if found {
				hits++
			}
		}
	}
	return math.Round(float64(hits)*step/2/100) / 10
}

package local

import (
	"container/heap"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/majidkabir/positivnetz/internal/match"
	"github.com/majidkabir/positivnetz/internal/osm"
)

// Index is the street network of one Land (or any area) with lookups.
type Index struct {
	D       *osm.Data
	byName  map[string][]int // normalised street name -> way indices
	byRef   map[string][]int
	adj     map[int64][]edge
	wayBox  []box
	plzBox  map[string]box
	addrBy  map[string][]osm.Address // normalised street -> addresses
	places  map[string][]osm.Place   // normalised name -> places
	jByName map[string][]int64       // normalised junction core -> nodes
	pois    []osm.Place              // rest areas, services, fuel stations
	// destBy: slip roads by the exit name on their sign (destination tag)
	destBy map[string][]int
	// Net holds the points of the Positivnetz already placed (federal roads
	// and other Länder sections), to find the missing start of a section.
	Net map[[2]int64]bool
	// Hint holds the ends of the neighbouring rows in the table: rows often
	// chain ("Krieger Straße bis Abzweig Waldstraße", "Waldstraße bis …").
	Hint map[[2]int64]bool
	// addrPick chooses among addresses that fit a house number equally well
	// (a node and a building, or the same street in two villages); addrAlts
	// counts them during one placement.
	addrPick, addrAlts int
	// fuzzyExit is set by junction lookups that matched a name one letter off
	fuzzyExit string
	// Land is the name of the Land this index covers (for "LG" borders).
	Land string
}

type edge struct {
	to  int64
	len float64
	way int32
}

type box struct{ minLat, minLon, maxLat, maxLon float64 }

func (b box) empty() bool { return b.minLat > b.maxLat }
func emptyBox() box       { return box{90, 180, -90, -180} }
func (b *box) add(la, lo float64) {
	b.minLat, b.maxLat = math.Min(b.minLat, la), math.Max(b.maxLat, la)
	b.minLon, b.maxLon = math.Min(b.minLon, lo), math.Max(b.maxLon, lo)
}
func (b box) union(o box) box {
	if b.empty() {
		return o
	}
	if o.empty() {
		return b
	}
	return box{math.Min(b.minLat, o.minLat), math.Min(b.minLon, o.minLon), math.Max(b.maxLat, o.maxLat), math.Max(b.maxLon, o.maxLon)}
}

// grow by m metres
func (b box) grow(m float64) box {
	if b.empty() {
		return b
	}
	dla := m / 111000
	dlo := m / (111000 * math.Cos((b.minLat+b.maxLat)/2*math.Pi/180))
	return box{b.minLat - dla, b.minLon - dlo, b.maxLat + dla, b.maxLon + dlo}
}
func (b box) has(la, lo float64) bool {
	return la >= b.minLat && la <= b.maxLat && lo >= b.minLon && lo <= b.maxLon
}
func (b box) meets(o box) bool {
	return !(o.minLat > b.maxLat || o.maxLat < b.minLat || o.minLon > b.maxLon || o.maxLon < b.minLon)
}

// StreetKey normalises a street name: case, "str."/"strasse", spaces and
// hyphens do not matter.
func StreetKey(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "strasse", "straße")
	if strings.HasSuffix(s, "str.") {
		s = strings.TrimSuffix(s, "str.") + "straße"
	}
	s = strings.ReplaceAll(s, "str. ", "straße ")
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '-' || r == '.' || r == '–' {
			return -1
		}
		return r
	}, s)
}

func refKey(s string) string { return strings.ReplaceAll(strings.ToUpper(s), " ", "") }

// NewIndex builds the lookups for one area.
func NewIndex(d *osm.Data) *Index {
	ix := &Index{D: d, byName: map[string][]int{}, byRef: map[string][]int{}, adj: map[int64][]edge{},
		plzBox: map[string]box{}, addrBy: map[string][]osm.Address{}, places: map[string][]osm.Place{},
		jByName: map[string][]int64{}, destBy: map[string][]int{}}
	ix.wayBox = make([]box, len(d.Ways))
	for i, w := range d.Ways {
		b := emptyBox()
		if w.Highway == "services" || w.Highway == "rest_area" {
			// an area, not a road: keep its centre as a point of interest
			for _, n := range w.Nodes {
				if la, lo, ok := d.Coord(n); ok {
					b.add(la, lo)
				}
			}
			ix.wayBox[i] = emptyBox()
			if w.Name != "" && !b.empty() {
				ix.pois = append(ix.pois, osm.Place{Name: w.Name, Kind: w.Highway, Lat: (b.minLat + b.maxLat) / 2, Lon: (b.minLon + b.maxLon) / 2})
			}
			continue
		}
		for k, n := range w.Nodes {
			la, lo, ok := d.Coord(n)
			if !ok {
				continue
			}
			b.add(la, lo)
			if k > 0 {
				pl, po, ok := d.Coord(w.Nodes[k-1])
				if ok {
					l := hav(pl, po, la, lo)
					ix.adj[w.Nodes[k-1]] = append(ix.adj[w.Nodes[k-1]], edge{n, l, int32(i)})
					ix.adj[n] = append(ix.adj[n], edge{w.Nodes[k-1], l, int32(i)})
				}
			}
		}
		ix.wayBox[i] = b
		if w.Name != "" {
			for _, nm := range strings.Split(w.Name, ";") {
				k := StreetKey(nm)
				ix.byName[k] = append(ix.byName[k], i)
			}
		}
		for _, r := range w.Ref {
			ix.byRef[refKey(r)] = append(ix.byRef[refKey(r)], i)
		}
		for _, d := range w.Destination {
			k := match.NormName(d)
			ix.destBy[k] = append(ix.destBy[k], i)
		}
	}
	for plz, ws := range d.Postcodes {
		b := emptyBox()
		for _, w := range ws {
			for _, n := range d.BoundaryWays[w] {
				if la, lo, ok := d.Coord(n); ok {
					b.add(la, lo)
				}
			}
		}
		ix.plzBox[plz] = b
	}
	for _, a := range d.Addresses {
		k := StreetKey(a.Street)
		ix.addrBy[k] = append(ix.addrBy[k], a)
	}
	for _, p := range d.Places {
		switch p.Kind {
		case "services", "rest_area", "fuel":
			ix.pois = append(ix.pois, p)
			continue
		}
		k := StreetKey(p.Name)
		ix.places[k] = append(ix.places[k], p)
	}
	for n, j := range d.Junctions {
		for _, part := range strings.Split(j.Name, ";") {
			k := match.NormName(part)
			ix.jByName[k] = append(ix.jByName[k], n)
		}
	}
	// d.Junctions is a map: its order differs on every run, so sort, or
	// two junctions of the same name win in turn from build to build
	for _, ns := range ix.jByName {
		sort.Slice(ns, func(a, b int) bool { return ns[a] < ns[b] })
	}
	return ix
}

func hav(lat1, lon1, lat2, lon2 float64) float64 {
	const r = 6371000.0
	p1, p2 := lat1*math.Pi/180, lat2*math.Pi/180
	dp, dl := p2-p1, (lon2-lon1)*math.Pi/180
	h := math.Sin(dp/2)*math.Sin(dp/2) + math.Cos(p1)*math.Cos(p2)*math.Sin(dl/2)*math.Sin(dl/2)
	return 2 * r * math.Asin(math.Sqrt(h))
}

// ElementResult says how one element was found.
type ElementResult struct {
	Text  string `json:"text"`
	Found string `json:"found"` // street, ref, junction, address, skipped
	Note  string `json:"note,omitempty"`
}

// Result is one placed (or not placed) Länder section.
type Result struct {
	Status   string          `json:"status"` // matched, approx, unmatched
	Reason   string          `json:"reason,omitempty"`
	KM       float64         `json:"km,omitempty"`
	Elements []ElementResult `json:"elements"`
	Lines    [][][2]float64  `json:"-"` // lon, lat
	// Sources: web pages that research used for an individual placement
	Sources []string `json:"sources,omitempty"`
}

// Box is an area; the zero Box means "no limit".
type Box = box

// Covers reports whether any of the postcodes has an area in this index.
func (ix *Index) Covers(plz []string) bool {
	for _, p := range plz {
		if _, ok := ix.plzBox[p]; ok {
			return true
		}
	}
	return false
}

// placeCount is the number of towns, villages and districts of that name.
func (ix *Index) placeCount(name string) int {
	n := 0
	for _, pl := range ix.places[StreetKey(name)] {
		if pl.Kind == "city" || pl.Kind == "town" || pl.Kind == "village" || pl.Kind == "suburb" {
			n++
		}
	}
	return n
}

// TownOnRoad reports whether one of the towns is in this index and road
// runs within 10 km of it.
func (ix *Index) TownOnRoad(towns []string, road string) bool {
	for _, t := range towns {
		for _, pl := range ix.places[StreetKey(t)] {
			if pl.Kind != "city" && pl.Kind != "town" && pl.Kind != "village" {
				continue
			}
			p := emptyBox()
			p.add(pl.Lat, pl.Lon)
			p = p.grow(10000)
			for _, wi := range ix.byRef[refKey(road)] {
				if p.meets(ix.wayBox[wi]) {
					return true
				}
			}
		}
	}
	return false
}

// Place puts one route on the street network.
func (ix *Index) Place(rt Route, land box) Result {
	ix.addrPick, ix.addrAlts = 0, 0
	res := ix.place(rt, land)
	// a house number OSM has more than once (a node and a building, or the
	// same street in two villages): if the usual match gives no line, try
	// the others in turn
	if res.Status == "unmatched" && ix.addrAlts > 1 {
		for k, n := 1, ix.addrAlts; k < n && k < 6; k++ {
			ix.addrPick = k
			if r2 := ix.place(rt, land); r2.Status != "unmatched" {
				res = r2
				break
			}
		}
		ix.addrPick, ix.addrAlts = 0, 0
	}
	// "Gewerbestraße 3 – 9, 32275 Lehrte": Lehrte is 31275. When little is
	// found in the postcode and the town is one place in this Land, try it.
	if res.Status == "unmatched" && len(rt.PLZ) > 0 && len(rt.Towns) > 0 &&
		(strings.HasPrefix(res.Reason, "only ") && strings.Contains(res.Reason, "places found") || strings.HasPrefix(res.Reason, "street not found")) {
		unique := true
		for _, t := range rt.Towns {
			n := 0
			for _, pl := range ix.places[StreetKey(t)] {
				if pl.Kind == "city" || pl.Kind == "town" || pl.Kind == "village" {
					n++
				}
			}
			if n != 1 {
				unique = false
			}
		}
		if unique {
			r2 := rt
			r2.PLZ = nil
			if res2 := ix.place(r2, land); res2.Status != "unmatched" {
				res2.Status = "approx"
				res2.Reason = strings.TrimPrefix(res2.Reason+"; ", "; ") + "the postcode in the text does not fit; placed by the town name"
				return res2
			}
		}
	}
	return res
}

func (ix *Index) place(rt Route, land box) Result {
	if land == (box{}) {
		land = emptyBox()
	}
	res := Result{Elements: []ElementResult{}}
	area := ix.areaOf(rt)
	if area.empty() {
		// no postcode or town: a row like this starts at an exit and stays
		// local, so search near that exit, not the whole Land
		for _, e := range rt.Elements {
			if e.Junction == "" {
				continue
			}
			if ns := ix.junction(e, land); len(ns) > 0 {
				for _, n := range ns {
					if la, lo, ok := ix.D.Coord(n); ok {
						area.add(la, lo)
					}
				}
				area = area.grow(25000)
			}
			break
		}
	}
	if area.empty() {
		area = land
	}
	wideArea := emptyBox()
	// road numbers ("St 2194", "S 201") are looked up between the postcode and
	// the exits the row names, not only inside the postcode: the route runs
	// on them from the exit
	refArea := area
	for _, e := range rt.Elements {
		if e.Junction == "" {
			continue
		}
		for _, n := range ix.junction(e, area.grow(15000)) {
			if la, lo, ok := ix.D.Coord(n); ok {
				p := emptyBox()
				p.add(la, lo)
				refArea = refArea.union(p)
			}
		}
	}
	refArea = refArea.grow(3000)
	// resolve every element to a set of ways (or nodes for junctions)
	type found struct {
		ways   map[int]bool
		nodes  []int64
		el     Element
		border string
	}
	var fs []found
	named := map[int]bool{}
	for _, e := range rt.Elements {
		er := ElementResult{Text: e.Text}
		f := found{ways: map[int]bool{}, el: e}
		if e.Border != "" {
			f.border = e.Border
			er.Found = "border"
		} else if e.Junction != "" {
			ix.fuzzyExit = ""
			f.nodes = ix.junction(e, area.grow(15000))
			if len(f.nodes) == 0 && e.Motorway != "" {
				// "AS Zierenberg (A 44)" 30 km from the postcode: an exit
				// named with its motorway is safe to look up in the whole Land
				if ns := ix.junction(e, land); oneCluster(ix, ns, 3000) {
					f.nodes = ns
				}
			}
			if len(f.nodes) > 0 {
				er.Found = "junction"
				if ix.fuzzyExit != "" {
					er.Note = "spelled \"" + ix.fuzzyExit + "\" in OSM"
				}
			}
		} else {
			for _, nm := range e.Names {
				a := area
				if reRefL.MatchString(nm) {
					a = refArea
				}
				for _, wi := range ix.waysNamed(nm, a) {
					f.ways[wi] = true
					named[wi] = true
				}
			}
			if len(f.ways) == 0 {
				// a federal road ("B 72") is one road in the Land: if it is not
				// near the postcode, the route reaches it from further away
				for _, nm := range e.Names {
					if reFederalRef.MatchString(nm) {
						for _, wi := range ix.waysNamed(nm, land) {
							f.ways[wi] = true
							named[wi] = true
							wideArea = wideArea.union(ix.wayBox[wi])
						}
					}
				}
			}
			if len(f.ways) == 0 {
				// one letter off ("Otto-Lillienthal-Straße"): only if one OSM
				// street in the area is that close
				for _, nm := range e.Names {
					if ws, osmName := ix.fuzzyNamed(nm, area); len(ws) > 0 {
						for _, wi := range ws {
							f.ways[wi] = true
							named[wi] = true
						}
						er.Note = "spelled \"" + osmName + "\" in OSM"
						break
					}
				}
			}
			if len(f.ways) > 0 {
				er.Found = "street"
			} else if ix.isPlace(e.Names, area) {
				// a town or district named on the way: no stop of its own
				er.Found = "place"
				res.Elements = append(res.Elements, er)
				continue
			}
		}
		if er.Found == "" {
			er.Found = "skipped"
			er.Note = "not found in OSM in this area"
			res.Elements = append(res.Elements, er)
			continue
		}
		res.Elements = append(res.Elements, er)
		fs = append(fs, f)
	}
	// a Land border: where the neighbouring element's road crosses it
	for i := range fs {
		if fs[i].border == "" {
			continue
		}
		var next map[int]bool
		if i+1 < len(fs) && len(fs[i+1].ways) > 0 {
			next = fs[i+1].ways
		} else if i > 0 && len(fs[i-1].ways) > 0 {
			next = fs[i-1].ways
		}
		fs[i].nodes = ix.borderNodes(fs[i].border, next)
		if len(fs[i].nodes) == 0 {
			// the border is often outside the postcode area: follow the
			// neighbouring road number through the whole Land to it
			for _, j := range []int{i + 1, i - 1} {
				if j < 0 || j >= len(fs) || len(fs[i].nodes) > 0 {
					continue
				}
				wide := map[int]bool{}
				for _, nm := range fs[j].el.Names {
					if reRefL.MatchString(nm) {
						for _, wi := range ix.waysNamed(nm, land) {
							wide[wi] = true
						}
					}
				}
				if ns := ix.borderNodes(fs[i].border, wide); len(ns) > 0 {
					fs[i].nodes = ns
					// the road from the area to the border counts as named
					reach := area
					for _, n := range ns {
						if la, lo, ok := ix.D.Coord(n); ok {
							p := emptyBox()
							p.add(la, lo)
							reach = reach.union(p)
						}
					}
					reach = reach.grow(2000)
					for wi := range wide {
						if reach.meets(ix.wayBox[wi]) {
							fs[j].ways[wi] = true
							named[wi] = true
						}
					}
				}
			}
		}
		if len(fs[i].nodes) == 0 {
			for k := range res.Elements {
				if res.Elements[k].Text == fs[i].el.Text && res.Elements[k].Found == "border" {
					res.Elements[k].Found, res.Elements[k].Note = "skipped", "Land border not found on the named road"
				}
			}
		}
	}
	var kept []found
	for _, f := range fs {
		if f.border != "" && len(f.nodes) == 0 {
			continue
		}
		kept = append(kept, f)
	}
	fs = kept
	// "B 207 … über B 207": the same road twice in a row is one element
	dedup := fs[:0:0]
	for _, f := range fs {
		if n := len(dedup); n > 0 && len(f.nodes) == 0 && f.el.HouseNo == "" && len(dedup[n-1].nodes) == 0 &&
			dedup[n-1].el.HouseNo == "" && sameWays(f.ways, dedup[n-1].ways) {
			continue
		}
		dedup = append(dedup, f)
	}
	fs = dedup
	skipped := 0
	for _, e := range res.Elements {
		if e.Found == "skipped" {
			skipped++
		}
	}
	if rt.Whole {
		if len(fs) == 0 {
			res.Status, res.Reason = "unmatched", "street not found in OSM in this area"
			return res
		}
		var total float64
		ws := make([]int, 0, len(fs[0].ways))
		for wi := range fs[0].ways {
			ws = append(ws, wi)
		}
		sort.Ints(ws)
		var lines [][][2]float64
		for _, wi := range ws {
			line, l := ix.wayLine(wi)
			lines = append(lines, line)
			total += l
		}
		// the street's ways joined end to end: one line per stretch, not
		// one per OSM way
		res.Lines = chainLines(lines)
		res.KM = math.Round(total/100) / 10
		res.Status = "matched"
		if total < 50 {
			// "B 64 an Auffahrt A 33 AS Paderborn-Zentrum": a point, no line
			res.Status, res.Lines, res.KM = "unmatched", nil, 0
			res.Reason = "the text names a single point, not a stretch of road; nothing to draw"
			return res
		}
		if fs[0].el.HouseNo != "" {
			res.Status = "approx"
			res.Reason = "whole street drawn; the house number limit is not applied"
		}
		return res
	}
	if len(fs) < 2 {
		res.Status = "unmatched"
		res.Reason = fmt.Sprintf("only %d of %d places found in OSM", len(fs), len(rt.Elements))
		return res
	}
	nodesOf := func(f found, exclude map[int]bool) []int64 {
		if len(f.nodes) > 0 {
			return f.nodes
		}
		var out []int64
		seen := map[int64]bool{}
		// in way order, so ties break the same way on every run
		ws := make([]int, 0, len(f.ways))
		for wi := range f.ways {
			ws = append(ws, wi)
		}
		sort.Ints(ws)
		for _, wi := range ws {
			if exclude[wi] {
				continue
			}
			for _, n := range ix.D.Ways[wi].Nodes {
				if !seen[n] {
					seen[n] = true
					out = append(out, n)
				}
			}
		}
		return out
	}
	// routes may run anywhere near the area and the places found (an exit
	// can lie well outside the postcode)
	searchArea := area
	for _, f := range fs {
		for _, n := range f.nodes {
			if la, lo, ok := ix.D.Coord(n); ok {
				p := emptyBox()
				p.add(la, lo)
				searchArea = searchArea.union(p)
			}
		}
	}
	if !wideArea.empty() {
		searchArea = searchArea.union(wideArea)
	}
	searchArea = searchArea.grow(3000)
	// "von Kreisverkehr L 74/Dieselstraße" with "Dieselstraße" next: the start
	// is where L 74 meets it, not the whole of Dieselstraße
	startExcl := map[int]bool{}
	if len(fs) > 1 {
		for wi := range fs[0].ways {
			if fs[1].ways[wi] {
				startExcl[wi] = true
			}
		}
		if len(startExcl) == len(fs[0].ways) {
			startExcl = nil
		}
	}
	cur := nodesOf(fs[0], startExcl)
	if fs[0].el.HouseNo != "" && len(fs[0].nodes) == 0 {
		// "von Große Rampe 10 bis L 22": start at the address
		if n, exact, ok := ix.addressNode(fs[0], rt.PLZ); ok {
			cur = []int64{n}
			ix.markAddress(&res, fs[0].el.Text, exact)
		} else {
			ix.markNote(&res, fs[0].el.Text, "house number not found; section starts where the street is left")
		}
	}
	var path []int64
	var total, onNamed float64
	oneEnd := ""
	for i := 1; i < len(fs); i++ {
		// an element that repeats the previous road means where they meet:
		// leave out the shared ways if something else remains
		excl := map[int]bool{}
		for wi := range fs[i].ways {
			if fs[i-1].ways[wi] {
				excl[wi] = true
			}
		}
		if len(excl) == len(fs[i].ways) {
			excl = nil
		}
		var targets []int64
		last := i == len(fs)-1
		if last && fs[i].el.HouseNo != "" {
			if n, exact, ok := ix.addressNode(fs[i], rt.PLZ); ok {
				targets = []int64{n}
				ix.markAddress(&res, fs[i].el.Text, exact)
			} else {
				ix.markNote(&res, fs[i].el.Text, "house number not found; section ends where the street is reached")
			}
		}
		if targets == nil {
			targets = nodesOf(fs[i], excl)
		}
		// prefer the road this stretch runs along and the one it heads for,
		// not every road the row names (the start road would pull it away)
		pref := map[int]bool{}
		for wi := range fs[i-1].ways {
			pref[wi] = true
		}
		for wi := range fs[i].ways {
			pref[wi] = true
		}
		if i == 1 && last && len(rt.Elements) == 2 && fs[0].el.Role == "from" && fs[1].el.Text != "" &&
			strings.HasPrefix(strings.TrimSpace(rt.Text), fs[1].el.Text+" von ") &&
			len(fs[0].nodes) == 0 && len(fs[1].nodes) == 0 && fs[1].el.HouseNo == "" {
			// "Dieselstraße von Borsigstraße bis Ausbauende": the street from
			// where the first road meets it to its end
			own := map[int]bool{}
			for wi := range fs[1].ways {
				if !fs[0].ways[wi] {
					own[wi] = true
				}
			}
			var best []int64
			var bestL float64
			found := 0
			for _, m := range intersect(cur, nodesOf(fs[1], nil)) {
				if p, l := ix.farEnd(m, own); l >= 50 {
					found++
					best, bestL = p, l
				}
			}
			if found == 1 {
				// farEnd runs from the far end to m: turn it round
				for a, b := 0, len(best)-1; a < b; a, b = a+1, b-1 {
					best[a], best[b] = best[b], best[a]
				}
				path, total, onNamed = best, bestL, bestL
				oneEnd = "the text gives the start and the street; drawn to the end of the street"
				break
			}
		}
		if i == 1 && last && len(fs[0].nodes) == 0 && fs[0].el.HouseNo == "" && len(fs[i].nodes) == 0 && fs[i].el.HouseNo == "" {
			// "Krieger Straße bis Abzweig Waldstraße": a street and where it
			// ends. If they meet, the start is not given: use the street's far
			// end, but only if the street stops at the meeting point.
			if meet := intersect(cur, targets); len(meet) > 0 {
				own := map[int]bool{}
				for wi := range fs[0].ways {
					if !fs[1].ways[wi] {
						own[wi] = true
					}
				}
				var best []int64
				var bestL float64
				found := 0
				seen := map[int64]bool{}
				for _, m := range meet {
					if p, l := ix.farEnd(m, own); l >= 50 && !seen[p[0]] {
						seen[p[0]] = true
						found++
						best, bestL = p, l
					}
				}
				if found != 1 {
					// the street goes on: start where it meets the network
					var netHits [][]int64
					var netLen float64
					for _, m := range meet {
						if p, l, ok := ix.toNetwork(m, own); ok {
							netHits, netLen = append(netHits, p), l
						}
					}
					if len(netHits) == 1 {
						path, total, onNamed = netHits[0], netLen, netLen
						oneEnd = "the text gives only one end; start taken where the street meets the next placed Positivnetz section"
						break
					}
					res.Status = "unmatched"
					res.Reason = "the text gives only one end, and in OSM the street goes on past it (or meets it more than once); not drawn"
					return res
				}
				path, total, onNamed = best, bestL, bestL
				oneEnd = "the text gives only one end; drawn from the far end of the street"
				break
			}
		}
		var p []int64
		var l, ln float64
		if i >= 2 && fs[i-1].el.Role == "along" && len(fs[i-1].nodes) == 0 && len(fs[i-1].ways) > 0 {
			// "Merianstraße von Edsel-Ford-Straße bis Industriestraße": the
			// section is the named street itself, so stay on it to where the
			// next road meets it, if it gets there
			if meetNext := intersect(nodesOf(fs[i-1], nil), targets); len(meetNext) > 0 {
				if q, ql := ix.routeOnly(cur, meetNext, fs[i-1].ways); q != nil && ql > 0 {
					p, l, ln = q, ql, ql
				}
			}
		}
		if p == nil {
			p, l, ln = ix.route(cur, targets, pref, searchArea, false)
		}
		if p == nil {
			p, l, ln = ix.route(cur, targets, pref, searchArea, true)
		}
		if p == nil {
			res.Status = "unmatched"
			res.Reason = fmt.Sprintf("no connected OSM route from %q to %q", fs[i-1].el.Text, fs[i].el.Text)
			return res
		}
		if l == 0 && i < len(fs)-1 {
			// only touched the next road: every place where the two roads
			// meet is a possible start of the next stretch
			meet := intersect(nodesOf(fs[i-1], nil), nodesOf(fs[i], nil))
			if len(meet) > 0 {
				cur = meet
				continue
			}
		}
		if len(path) > 0 && len(p) > 0 && path[len(path)-1] == p[0] {
			p = p[1:]
		}
		path = append(path, p...)
		total += l
		onNamed += ln
		cur = []int64{path[len(path)-1]}
	}
	reason := oneEnd
	// "von Abzweig L 347 über L 174 bis Abzweig L 347": the middle road
	// between its two meeting points with the road named at both ends
	between := func() ([]int64, float64, bool) {
		if len(fs) != 3 || !sameWays(fs[0].ways, fs[2].ways) || len(fs[1].ways) == 0 {
			return nil, 0, false
		}
		meet := intersect(nodesOf(fs[0], nil), nodesOf(fs[1], nil))
		var spots []int64
		for _, m := range meet {
			la, lo, _ := ix.D.Coord(m)
			near := false
			for _, o := range spots {
				ol, oo, _ := ix.D.Coord(o)
				if hav(la, lo, ol, oo) < 150 {
					near = true
				}
			}
			if !near {
				spots = append(spots, m)
			}
		}
		if len(spots) != 2 {
			return nil, 0, false
		}
		p, l, ln := ix.route(spots[:1], spots[1:], fs[1].ways, searchArea, false)
		if p == nil || l < 50 || ln < 0.8*l {
			return nil, 0, false
		}
		return p, l, true
	}
	if total < 50 && len(path) > 0 {
		// "Krieger Straße bis Abzweig Waldstraße": only the end is given. If
		// the street stops there, the section is the street from its far end.
		own := map[int]bool{}
		for _, f := range fs[:len(fs)-1] {
			for wi := range f.ways {
				if !fs[len(fs)-1].ways[wi] {
					own[wi] = true
				}
			}
		}
		if p, l := ix.farEnd(path[len(path)-1], own); l >= 50 {
			path, total, onNamed = p, l, l
			reason = "the text gives only one end; drawn from the far end of the street"
		} else if p, l, ok := between(); ok {
			path, total, onNamed = p, l, l
			reason = "drawn between the two places where the road meets the road named at both ends"
		} else if p, l, ok := ix.toNetwork(path[len(path)-1], own); ok && l >= 50 {
			path, total, onNamed = p, l, l
			reason = "the text gives only one end; start taken where the street meets the next placed Positivnetz section"
		}
	}
	var line [][2]float64
	for _, n := range path {
		la, lo, _ := ix.D.Coord(n)
		line = append(line, [2]float64{lo, la})
	}
	res.Lines = [][][2]float64{line}
	res.KM = math.Round(total/100) / 10
	res.Status = "matched"
	if total < 50 {
		// nothing to draw: do not count it as placed
		res.Status, res.Lines, res.KM = "unmatched", nil, 0
		res.Reason = "start and end fall on the same point in OSM; not drawn"
		return res
	}
	if reason != "" {
		res.Status, res.Reason = "approx", reason
	}
	if skipped > 0 {
		res.Status = "approx"
		res.Reason = strings.TrimPrefix(res.Reason+"; ", "; ") + fmt.Sprintf("%d of %d places not found in OSM and left out", skipped, len(rt.Elements))
	}
	for _, e := range res.Elements {
		if strings.HasPrefix(e.Note, "house number not found") || strings.HasPrefix(e.Note, "nearest house number") {
			res.Status = "approx"
		}
		if strings.HasPrefix(e.Note, "spelled ") {
			res.Status = "approx"
			res.Reason = strings.TrimPrefix(res.Reason+"; ", "; ") + "a street name is spelled differently in OSM"
		}
	}
	if total > 1000 && onNamed/total < 0.2 {
		// most of the line would be a guess: say so instead of drawing it
		res.Status, res.Lines = "unmatched", nil
		res.Reason = fmt.Sprintf("only %.0f%% of the OSM route is on the named roads; not drawn", 100*onNamed/total)
		return res
	}
	if total > 1000 && onNamed/total < 0.5 {
		res.Status = "approx"
		res.Reason = strings.TrimPrefix(res.Reason+"; ", "; ") + fmt.Sprintf("only %.0f%% of the route is on the named roads", 100*onNamed/total)
	}
	if len(line) >= 2 && !wideArea.empty() {
		// a federal road found only by a Land-wide search: the route must
		// follow the named roads closely, or it is not drawn
		a, b := line[0], line[len(line)-1]
		if straight := hav(a[1], a[0], b[1], b[0]); onNamed/total < 0.5 || total > 2*straight+5000 {
			res.Status, res.Lines = "unmatched", nil
			res.Reason = fmt.Sprintf("a road was found only far from the postcode, and the OSM route (%.1f km) does not follow the named roads closely; not drawn", total/1000)
			return res
		}
	}
	if len(line) >= 2 {
		a, b := line[0], line[len(line)-1]
		if straight := hav(a[1], a[0], b[1], b[0]); straight > 500 && total > 3*straight+2000 {
			res.Status, res.Lines = "unmatched", nil
			res.Reason = fmt.Sprintf("OSM route is %.1f km for ends %.1f km apart; not drawn", total/1000, straight/1000)
		}
	}
	return res
}

// NetKey is how points of placed lines are compared with OSM nodes.
func NetKey(lon, lat float64) [2]int64 {
	return [2]int64{int64(math.Round(lon * 1e6)), int64(math.Round(lat * 1e6))}
}

// AddNet adds placed lines (lon, lat) to the network used by toNetwork.
func (ix *Index) AddNet(lines [][][2]float64) {
	if ix.Net == nil {
		ix.Net = map[[2]int64]bool{}
	}
	for _, l := range lines {
		for _, p := range l {
			ix.Net[NetKey(p[0], p[1])] = true
		}
	}
}

// toNetwork looks for the start of a section whose text gives only its end
// m: walking along the street (own ways) away from m, the nearest point that
// is already on the Positivnetz. It answers only if exactly one direction
// reaches the network within 10 km; the path runs from there to m.
func (ix *Index) toNetwork(m int64, own map[int]bool) ([]int64, float64, bool) {
	if len(own) == 0 {
		return nil, 0, false
	}
	// first try the neighbouring rows' ends, then the whole network
	for _, set := range []map[[2]int64]bool{ix.Hint, ix.Net} {
		if p, l, ok := ix.walkTo(m, own, set); ok {
			return p, l, true
		}
	}
	return nil, 0, false
}

func (ix *Index) walkTo(m int64, own map[int]bool, set map[[2]int64]bool) ([]int64, float64, bool) {
	if len(set) == 0 {
		return nil, 0, false
	}
	var hits [][]int64
	var hitLen float64
	seenFirst := map[int64]bool{}
	for _, first := range ix.adj[m] {
		if !own[int(first.way)] || seenFirst[first.to] {
			continue
		}
		seenFirst[first.to] = true
		dist := map[int64]float64{m: 0, first.to: first.len}
		prev := map[int64]int64{first.to: m}
		h := &pq{}
		heap.Push(h, item{first.to, first.len})
		found := int64(0)
		for h.Len() > 0 {
			it := heap.Pop(h).(item)
			if it.d > dist[it.n] || it.d > 10000 {
				continue
			}
			if la, lo, ok := ix.D.Coord(it.n); ok && it.d >= 30 && set[NetKey(lo, la)] {
				found = it.n
				break
			}
			for _, e := range ix.adj[it.n] {
				if !own[int(e.way)] || e.to == m {
					continue
				}
				nd := it.d + e.len
				if d, ok := dist[e.to]; !ok || nd < d {
					dist[e.to] = nd
					prev[e.to] = it.n
					heap.Push(h, item{e.to, nd})
				}
			}
		}
		if found == 0 {
			continue
		}
		var p []int64
		for n := found; ; n = prev[n] {
			p = append(p, n)
			if n == m {
				break
			}
		}
		hits = append(hits, p)
		hitLen = dist[found]
	}
	if len(hits) != 1 {
		return nil, 0, false
	}
	return hits[0], hitLen, true
}

// routeOnly finds the shortest path from src to dst using only the given
// ways (nil if there is none, or only a zero-length one).
func (ix *Index) routeOnly(src, dst []int64, ways map[int]bool) ([]int64, float64) {
	want := map[int64]bool{}
	for _, n := range dst {
		want[n] = true
	}
	dist := map[int64]float64{}
	prev := map[int64]int64{}
	h := &pq{}
	for _, n := range src {
		dist[n] = 0
		heap.Push(h, item{n, 0})
	}
	for h.Len() > 0 {
		it := heap.Pop(h).(item)
		if it.d > dist[it.n] {
			continue
		}
		if want[it.n] && it.d > 0 {
			var p []int64
			for n := it.n; ; {
				p = append(p, n)
				q, ok := prev[n]
				if !ok {
					break
				}
				n = q
			}
			for a, b := 0, len(p)-1; a < b; a, b = a+1, b-1 {
				p[a], p[b] = p[b], p[a]
			}
			return p, it.d
		}
		for _, e := range ix.adj[it.n] {
			if !ways[int(e.way)] {
				continue
			}
			nd := it.d + e.len
			if d, ok := dist[e.to]; !ok || nd < d {
				dist[e.to] = nd
				prev[e.to] = it.n
				heap.Push(h, item{e.to, nd})
			}
		}
	}
	return nil, 0
}

// chainLines joins lines that meet end to end (in either direction) into
// longer lines.
func chainLines(lines [][][2]float64) [][][2]float64 {
	var out [][][2]float64
	used := make([]bool, len(lines))
	rev := func(l [][2]float64) [][2]float64 {
		r := make([][2]float64, len(l))
		for i := range l {
			r[i] = l[len(l)-1-i]
		}
		return r
	}
	for i := range lines {
		if used[i] || len(lines[i]) == 0 {
			continue
		}
		used[i] = true
		cur := append([][2]float64(nil), lines[i]...)
		for grown := true; grown; {
			grown = false
			for j := range lines {
				if used[j] || len(lines[j]) == 0 {
					continue
				}
				l := lines[j]
				switch {
				case l[0] == cur[len(cur)-1]:
					cur = append(cur, l[1:]...)
				case l[len(l)-1] == cur[len(cur)-1]:
					cur = append(cur, rev(l)[1:]...)
				case l[len(l)-1] == cur[0]:
					cur = append(append([][2]float64(nil), l...), cur[1:]...)
				case l[0] == cur[0]:
					cur = append(rev(l), cur[1:]...)
				default:
					continue
				}
				used[j], grown = true, true
			}
		}
		out = append(out, cur)
	}
	return out
}

func sameWays(a, b map[int]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

// farEnd walks from m along the given ways to their farthest point, if m
// is an end of those ways (the street does not go on past m).
func (ix *Index) farEnd(m int64, ways map[int]bool) ([]int64, float64) {
	if len(ways) == 0 {
		return nil, 0
	}
	deg := map[int64]bool{}
	for _, e := range ix.adj[m] {
		if ways[int(e.way)] {
			deg[e.to] = true
		}
	}
	if len(deg) != 1 {
		return nil, 0 // not on the street, or the street goes on both ways
	}
	dist := map[int64]float64{m: 0}
	prev := map[int64]int64{}
	queue := []int64{m}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		for _, e := range ix.adj[n] {
			if !ways[int(e.way)] {
				continue
			}
			if d := dist[n] + e.len; func() bool { old, ok := dist[e.to]; return !ok || d < old }() {
				dist[e.to] = d
				prev[e.to] = n
				queue = append(queue, e.to)
			}
		}
	}
	far, best := m, 0.0
	for n, d := range dist {
		// equal distances: the lower node id, the same on every run
		if d > best || d == best && d > 0 && n < far {
			far, best = n, d
		}
	}
	var p []int64
	for n := far; ; n = prev[n] {
		p = append(p, n)
		if n == m {
			break
		}
	}
	return p, best // from the far end to m
}

// areaOf is the box of the route's postcodes and the towns it names.
func (ix *Index) areaOf(rt Route) box {
	b := emptyBox()
	for _, p := range rt.PLZ {
		if pb, ok := ix.plzBox[p]; ok {
			b = b.union(pb)
		}
	}
	names := append([]string{}, rt.Towns...)
	for _, e := range rt.Elements {
		names = append(names, e.Names...) // "Frechen" in a list of places
	}
	for _, t := range names {
		name := strings.TrimSpace(strings.Split(strings.Split(t, "/")[0], " (")[0])
		if b.empty() && ix.placeCount(name) > 1 {
			continue // "Hainichen": a town and a village; without a postcode, do not guess
		}
		for _, pl := range ix.places[StreetKey(name)] {
			if pl.Kind == "city" || pl.Kind == "town" || pl.Kind == "village" || pl.Kind == "suburb" {
				p := emptyBox()
				p.add(pl.Lat, pl.Lon)
				p = p.grow(4000)
				// only towns near the postcodes, if there are postcodes
				if b.empty() || b.grow(15000).meets(p) {
					b = b.union(p)
				}
			}
		}
	}
	if !b.empty() {
		return b.grow(2000)
	}
	return b
}

// waysNamed finds ways by street name or road ref inside the area.
func (ix *Index) waysNamed(name string, area box) []int {
	var cand []int
	if reRefL.MatchString(name) {
		cand = ix.byRef[refKey(name)]
	} else {
		cand = ix.byName[StreetKey(name)]
	}
	var out []int
	for _, wi := range cand {
		if area.empty() || area.meets(ix.wayBox[wi]) {
			out = append(out, wi)
		}
	}
	if len(out) == 0 && strings.HasPrefix(name, "Straße ") && len(name) > 10 {
		// "Straße Am Lilograben" is "Am Lilograben" in OSM
		return ix.waysNamed(strings.TrimPrefix(name, "Straße "), area)
	}
	return out
}

var reFederalRef = regexp.MustCompile(`^[AB] \d+[a-z]?$`)

// fuzzyNamed finds the one street in the area whose name is one letter
// away from name. Short names and road numbers are never guessed.
func (ix *Index) fuzzyNamed(name string, area box) ([]int, string) {
	if reRefL.MatchString(name) || area.empty() {
		return nil, ""
	}
	want := []rune(StreetKey(name))
	if len(want) < 12 {
		return nil, "" // "Burgstraße"/"Bergstraße": too easy to mix up
	}
	hit := ""
	var ways []int
	for k, ws := range ix.byName {
		kr := []rune(k)
		if d := len(kr) - len(want); d > 1 || d < -1 || kr[0] != want[0] || !within1(kr, want) {
			continue
		}
		var in []int
		for _, wi := range ws {
			if area.meets(ix.wayBox[wi]) {
				in = append(in, wi)
			}
		}
		if len(in) == 0 {
			continue
		}
		if hit != "" && hit != k {
			return nil, "" // two near names: do not guess
		}
		hit, ways = k, in
	}
	if hit == "" {
		return nil, ""
	}
	return ways, ix.D.Ways[ways[0]].Name
}

// within1 reports whether a and b differ by at most one edit.
func within1(a, b []rune) bool {
	if len(a) < len(b) {
		a, b = b, a
	}
	i, j, edits := 0, 0, 0
	for i < len(a) && j < len(b) {
		if a[i] == b[j] {
			i++
			j++
			continue
		}
		edits++
		if edits > 1 {
			return false
		}
		if len(a) == len(b) {
			i++
			j++
		} else {
			i++
		}
	}
	return edits+(len(a)-i)+(len(b)-j) <= 1
}

// junction finds motorway junction nodes by name near the area.
func (ix *Index) junction(e Element, near box) []int64 {
	if strings.Contains(e.Junction, "/") {
		// "Salzgitter-Lichtenberg/Ost", "Hof/Töpen": try the name as written,
		// with a hyphen, and the first part
		for _, alt := range []string{e.Junction, strings.ReplaceAll(e.Junction, "/", "-"), strings.Split(e.Junction, "/")[0]} {
			x := e
			x.Junction = alt
			if ns := ix.junctionOne(x, near); len(ns) > 0 {
				return ns
			}
		}
		return nil
	}
	return ix.junctionOne(e, near)
}

// city codes the annex uses in exit names ("AS D-Flughafen", "AK S-Zuffenhausen")
var cityCode = map[string]string{"D": "Düsseldorf", "K": "Köln", "E": "Essen", "DO": "Dortmund", "DU": "Duisburg",
	"BO": "Bochum", "S": "Stuttgart", "M": "München", "F": "Frankfurt", "H": "Hannover", "B": "Berlin", "HH": "Hamburg",
	"N": "Nürnberg", "HB": "Bremen", "KR": "Krefeld", "W": "Wuppertal", "GE": "Gelsenkirchen", "OB": "Oberhausen"}

var reCityCode = regexp.MustCompile(`^([A-Z]{1,2})-(\pL.*)$`)

func (ix *Index) junctionOne(e Element, near box) []int64 {
	if m := reCityCode.FindStringSubmatch(e.Junction); m != nil && cityCode[m[1]] != "" {
		e2 := e
		e2.Junction = cityCode[m[1]] + "-" + m[2]
		if out := ix.junctionOne(e2, near); len(out) > 0 {
			return out
		}
	}
	var out []int64
	for _, n := range ix.jByName[match.NormName(e.Junction)] {
		la, lo, _ := ix.D.Coord(n)
		if near.empty() || near.has(la, lo) {
			out = append(out, n)
		}
	}
	if len(out) == 0 {
		// OSM often adds a suffix: "Saarwellingen" is "Saarwellingen-Mitte"
		want := match.NormName(e.Junction)
		for k, ns := range ix.jByName {
			if strings.HasPrefix(k, want+" ") || strings.HasSuffix(k, " "+want) {
				for _, n := range ns {
					la, lo, _ := ix.D.Coord(n)
					if near.empty() || near.has(la, lo) {
						out = append(out, n)
					}
				}
			}
		}
		// collected from a map: same order on every run
		sort.Slice(out, func(a, b int) bool { return out[a] < out[b] })
		if !oneCluster(ix, out, 3000) {
			out = nil
		}
	}
	if len(out) == 0 {
		// a new exit with no junction node yet: where the slip road signed
		// with its name leaves the road
		for _, wi := range ix.destBy[match.NormName(e.Junction)] {
			n := ix.D.Ways[wi].Nodes[0]
			la, lo, _ := ix.D.Coord(n)
			if near.empty() || near.has(la, lo) {
				out = append(out, n)
			}
		}
		if !oneCluster(ix, out, 3000) {
			out = nil
		}
	}
	if len(out) == 0 {
		// "AS Heinberg" for OSM "Heinsberg": one letter off, one place only
		want := []rune(match.NormName(e.Junction))
		if len(want) >= 8 {
			hit := ""
			var hs []int64
			for k, ns := range ix.jByName {
				kr := []rune(k)
				if d := len(kr) - len(want); d > 1 || d < -1 || !within1(kr, want) {
					continue
				}
				var in []int64
				for _, n := range ns {
					la, lo, _ := ix.D.Coord(n)
					if near.empty() || near.has(la, lo) {
						in = append(in, n)
					}
				}
				if len(in) == 0 {
					continue
				}
				if hit != "" && hit != k {
					hs = nil
					break
				}
				hit, hs = k, in
			}
			if oneCluster(ix, hs, 3000) && len(hs) > 0 {
				out = hs
				ix.fuzzyExit = ix.D.Junctions[hs[0]].Name
			}
		}
	}
	if len(out) == 0 && strings.Contains(e.Junction, " ") {
		// "Mannheim Sandhofen" vs OSM "Mannheim-Sandhofen"
		k := match.NormName(strings.ReplaceAll(e.Junction, " ", "-"))
		for _, n := range ix.jByName[k] {
			la, lo, _ := ix.D.Coord(n)
			if near.empty() || near.has(la, lo) {
				out = append(out, n)
			}
		}
	}
	return out
}

// addressNode finds the graph node on the element's ways nearest to the
// address "street number". If that number is not in OSM, the nearest
// number on the same street (within 20) is used and exact is false.
func (ix *Index) addressNode(f struct {
	ways   map[int]bool
	nodes  []int64
	el     Element
	border string
}, plz []string) (node int64, exact bool, ok bool) {
	want := leadingNumber(f.el.HouseNo)
	var best osm.Address
	bestDiff := 21
	for _, nm := range f.el.Names {
		for _, a := range ix.addrBy[StreetKey(nm)] {
			if len(plz) > 0 && a.Postcode != "" && !contains(plz, a.Postcode) {
				continue
			}
			n := leadingNumber(a.HouseNo)
			if n < 0 || want < 0 {
				continue
			}
			d := n - want
			if d < 0 {
				d = -d
			}
			if d < bestDiff || d == bestDiff && strings.EqualFold(a.HouseNo, f.el.HouseNo) {
				best, bestDiff = a, d
			}
		}
	}
	if bestDiff > 20 {
		return 0, false, false
	}
	// every address as good as the best: try them in a fixed order (see Place)
	var alts []osm.Address
	for _, nm := range f.el.Names {
		for _, a := range ix.addrBy[StreetKey(nm)] {
			if len(plz) > 0 && a.Postcode != "" && !contains(plz, a.Postcode) {
				continue
			}
			d := leadingNumber(a.HouseNo) - want
			if d < 0 {
				d = -d
			}
			if d == bestDiff && strings.EqualFold(a.HouseNo, best.HouseNo) && leadingNumber(a.HouseNo) >= 0 {
				dup := false
				for _, b := range alts {
					if hav(a.Lat, a.Lon, b.Lat, b.Lon) < 5 {
						dup = true
					}
				}
				if !dup {
					alts = append(alts, a)
				}
			}
		}
	}
	sort.Slice(alts, func(i, j int) bool {
		if alts[i].Lat != alts[j].Lat {
			return alts[i].Lat < alts[j].Lat
		}
		return alts[i].Lon < alts[j].Lon
	})
	// the usual choice first, so rows that work stay as they are
	for i, a := range alts {
		if hav(a.Lat, a.Lon, best.Lat, best.Lon) < 5 {
			alts = append([]osm.Address{a}, append(alts[:i:i], alts[i+1:]...)...)
			break
		}
	}
	if len(alts) > ix.addrAlts {
		ix.addrAlts = len(alts)
	}
	if ix.addrPick > 0 && len(alts) > 0 {
		best = alts[ix.addrPick%len(alts)]
	}
	bn, bd := int64(0), math.Inf(1)
	for wi := range f.ways {
		for _, n := range ix.D.Ways[wi].Nodes {
			la, lo, _ := ix.D.Coord(n)
			if d := hav(la, lo, best.Lat, best.Lon); d < bd {
				bn, bd = n, d
			}
		}
	}
	return bn, bestDiff == 0, bn != 0 && bd < 1000
}

// leadingNumber reads "12a", "5–7", "32/34" as 12, 5, 32 (-1 if none).
func leadingNumber(s string) int {
	n, seen := 0, false
	for _, r := range strings.TrimSpace(s) {
		if r < '0' || r > '9' {
			break
		}
		n, seen = n*10+int(r-'0'), true
	}
	if !seen {
		return -1
	}
	return n
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func (ix *Index) wayLine(wi int) ([][2]float64, float64) {
	var line [][2]float64
	var l float64
	for k, n := range ix.D.Ways[wi].Nodes {
		la, lo, ok := ix.D.Coord(n)
		if !ok {
			continue
		}
		if k > 0 && len(line) > 0 {
			p := line[len(line)-1]
			l += hav(p[1], p[0], la, lo)
		}
		line = append(line, [2]float64{lo, la})
	}
	return line, l
}

// OffNamedPenalty multiplies the length of ways the row does not name.
const OffNamedPenalty = 4.0

type item struct {
	n int64
	d float64
}
type pq []item

func (p pq) Len() int           { return len(p) }
func (p pq) Less(i, j int) bool { return p[i].d < p[j].d }
func (p pq) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }
func (p *pq) Push(x any)        { *p = append(*p, x.(item)) }
func (p *pq) Pop() any          { o := *p; x := o[len(o)-1]; *p = o[:len(o)-1]; return x }

// route is Dijkstra inside the area, preferring the named ways. It returns
// the node path, its real length and the length on named ways.
func (ix *Index) route(src, dst []int64, named map[int]bool, area box, allowZero bool) ([]int64, float64, float64) {
	target := map[int64]bool{}
	for _, t := range dst {
		target[t] = true
	}
	start := map[int64]bool{}
	for _, s := range src {
		start[s] = true
	}
	type back struct {
		n    int64
		len  float64
		name bool
	}
	dist := map[int64]float64{}
	prev := map[int64]back{}
	h := &pq{}
	for _, s := range src {
		dist[s] = 0
		heap.Push(h, item{s, 0})
	}
	for h.Len() > 0 {
		it := heap.Pop(h).(item)
		if it.d > dist[it.n] {
			continue
		}
		if target[it.n] && (allowZero || !start[it.n] || it.d > 0) {
			path := []int64{it.n}
			var l, ln float64
			for {
				b, ok := prev[path[len(path)-1]]
				if !ok {
					break
				}
				l += b.len
				if b.name {
					ln += b.len
				}
				path = append(path, b.n)
			}
			for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
				path[i], path[j] = path[j], path[i]
			}
			return path, l, ln
		}
		for _, e := range ix.adj[it.n] {
			la, lo, _ := ix.D.Coord(e.to)
			if !area.empty() && !area.has(la, lo) {
				continue
			}
			c := e.len
			// exit ramps carry no name: they belong to any route that uses them
			isNamed := named[int(e.way)] || strings.HasSuffix(ix.D.Ways[e.way].Highway, "_link")
			if !isNamed {
				c *= OffNamedPenalty
			}
			nd := it.d + c
			if d, ok := dist[e.to]; !ok || nd < d {
				dist[e.to] = nd
				prev[e.to] = back{it.n, e.len, isNamed}
				heap.Push(h, item{e.to, nd})
			}
		}
	}
	return nil, 0, 0
}

// Bounds is the box of all ways, the fallback area.
func (ix *Index) Bounds() box {
	b := emptyBox()
	for _, wb := range ix.wayBox {
		b = b.union(wb)
	}
	return b
}

var _ = sort.Ints

// oneCluster reports whether all nodes lie within m metres of the first.
func oneCluster(ix *Index, ns []int64, m float64) bool {
	if len(ns) == 0 {
		return true
	}
	la, lo, _ := ix.D.Coord(ns[0])
	for _, n := range ns[1:] {
		xl, xo, _ := ix.D.Coord(n)
		if hav(la, lo, xl, xo) > m {
			return false
		}
	}
	return true
}

// isPlace reports whether a name is a town, village or district near the area.
func (ix *Index) isPlace(names []string, area box) bool {
	near := area.grow(10000)
	for _, n := range names {
		for _, p := range ix.places[StreetKey(n)] {
			if near.empty() || near.has(p.Lat, p.Lon) {
				return true
			}
		}
	}
	return false
}

var landNames = []string{"Baden-Württemberg", "Bayern", "Berlin", "Brandenburg", "Bremen", "Hamburg", "Hessen",
	"Mecklenburg-Vorpommern", "Niedersachsen", "Nordrhein-Westfalen", "Rheinland-Pfalz", "Saarland", "Sachsen-Anhalt",
	"Sachsen", "Schleswig-Holstein", "Thüringen"}

// borderNodes are nodes of the given ways within 300 m of the border
// between this Land and the one named in text ("Nordrhein-Westfalen",
// "Bayern/Thüringen").
func (ix *Index) borderNodes(text string, ways map[int]bool) []int64 {
	var other []string
	t := strings.ReplaceAll(text, "Baden Württemberg", "Baden-Württemberg")
	for _, l := range landNames {
		if strings.Contains(t, l) && l != ix.Land && !(l == "Sachsen" && strings.Contains(t, "Sachsen-Anhalt") && strings.Count(t, "Sachsen") == 1) {
			other = append(other, l)
			t = strings.Replace(t, l, "", 1)
		}
	}
	national := len(other) == 0 && (strings.HasPrefix(strings.TrimSpace(text), "BG") || strings.Contains(text, "Deutschland/"))
	if (len(other) == 0 && !national) || len(ways) == 0 {
		return nil
	}
	mine := map[int64]bool{}
	for _, w := range ix.D.Boundaries[ix.Land] {
		mine[w] = true
	}
	if national {
		// "BG Deutschland/Niederlande": the national border, where it is
		// also this Land's border
		other = []string{"Deutschland"}
	}
	type pt struct{ la, lo float64 }
	var border []pt
	for _, o := range other {
		for _, w := range ix.D.Boundaries[o] {
			if !mine[w] {
				continue
			}
			for _, n := range ix.D.BoundaryWays[w] {
				if la, lo, ok := ix.D.Coord(n); ok {
					border = append(border, pt{la, lo})
				}
			}
		}
	}
	var out []int64
	for wi := range ways {
		for _, n := range ix.D.Ways[wi].Nodes {
			la, lo, ok := ix.D.Coord(n)
			if !ok {
				continue
			}
			for _, b := range border {
				if math.Abs(b.la-la) < 0.004 && math.Abs(b.lo-lo) < 0.006 && hav(la, lo, b.la, b.lo) < 300 {
					out = append(out, n)
					break
				}
			}
		}
	}
	return out
}

func (ix *Index) markAddress(res *Result, text string, exact bool) {
	for k := range res.Elements {
		if res.Elements[k].Text == text {
			res.Elements[k].Found = "address"
			if !exact {
				res.Elements[k].Note = "nearest house number in OSM used"
			}
			return
		}
	}
}

func (ix *Index) markNote(res *Result, text, note string) {
	for k := range res.Elements {
		if res.Elements[k].Text == text {
			res.Elements[k].Note = note
			return
		}
	}
}

func intersect(a, b []int64) []int64 {
	in := map[int64]bool{}
	for _, x := range a {
		in[x] = true
	}
	var out []int64
	for _, x := range b {
		if in[x] {
			out = append(out, x)
		}
	}
	return out
}

package match

import (
	"container/heap"
	"math"
	"regexp"
	"sort"
	"strings"

	"github.com/majidkabir/positivnetz/internal/osm"
)

// Index gives fast access to the OSM data by road ref.
type Index struct {
	D     *osm.Data
	byRef map[string][]int // ref -> way indices
	jByID map[int64]osm.Junction
	// all motorway/trunk ways and their links, for routing
	adj map[int64][]gedge
	// Border is Germany's outline; without it BG ends use a rougher rule.
	Border *Outline
}

type gedge struct {
	to  int64
	len float64
	way int
}

// OffRefPenalty multiplies the length of ways that do not carry the road's
// number, so routes follow the road and only bridge short gaps in tagging.
const OffRefPenalty = 5.0

// NewIndex builds the lookup tables.
func NewIndex(d *osm.Data) *Index {
	ix := &Index{D: d, byRef: map[string][]int{}, jByID: d.Junctions, adj: map[int64][]gedge{}}
	route := map[string]bool{"motorway": true, "motorway_link": true, "trunk": true, "trunk_link": true,
		"primary": true, "primary_link": true, "secondary": true, "secondary_link": true, "tertiary": true, "tertiary_link": true}
	for i, w := range d.Ways {
		for _, r := range w.Ref {
			ix.byRef[r] = append(ix.byRef[r], i)
		}
		if !route[w.Highway] {
			continue
		}
		for k := 1; k < len(w.Nodes); k++ {
			a, b := w.Nodes[k-1], w.Nodes[k]
			l := ix.dist(a, b)
			if math.IsNaN(l) {
				continue
			}
			ix.adj[a] = append(ix.adj[a], gedge{b, l, i})
			ix.adj[b] = append(ix.adj[b], gedge{a, l, i})
		}
	}
	return ix
}

// Graph is an undirected road graph for one road ref.
type Graph struct {
	Ref   string
	adj   map[int64][]edge
	ways  []int
	nodes []int64
}

type edge struct {
	to  int64
	len float64
}

// RoadGraph is the graph of all motorway/trunk ways carrying ref.
func (ix *Index) RoadGraph(ref string, highways ...string) *Graph {
	hw := map[string]bool{}
	for _, h := range highways {
		hw[h] = true
	}
	g := &Graph{Ref: ref, adj: map[int64][]edge{}}
	for _, wi := range ix.byRef[ref] {
		w := ix.D.Ways[wi]
		if len(hw) > 0 && !hw[w.Highway] {
			continue
		}
		g.ways = append(g.ways, wi)
		for k := 1; k < len(w.Nodes); k++ {
			a, b := w.Nodes[k-1], w.Nodes[k]
			l := ix.dist(a, b)
			if math.IsNaN(l) {
				continue
			}
			g.adj[a] = append(g.adj[a], edge{b, l})
			g.adj[b] = append(g.adj[b], edge{a, l})
		}
	}
	for n := range g.adj {
		g.nodes = append(g.nodes, n)
	}
	sort.Slice(g.nodes, func(i, j int) bool { return g.nodes[i] < g.nodes[j] })
	return g
}

// Empty reports whether the graph has no ways.
func (g *Graph) Empty() bool { return len(g.adj) == 0 }

func (ix *Index) dist(a, b int64) float64 {
	la, lo, ok1 := ix.D.Coord(a)
	lb, lob, ok2 := ix.D.Coord(b)
	if !ok1 || !ok2 {
		return math.NaN()
	}
	return haversine(la, lo, lb, lob)
}

func haversine(lat1, lon1, lat2, lon2 float64) float64 {
	const r = 6371000.0
	p1, p2 := lat1*math.Pi/180, lat2*math.Pi/180
	dp, dl := p2-p1, (lon2-lon1)*math.Pi/180
	h := math.Sin(dp/2)*math.Sin(dp/2) + math.Cos(p1)*math.Cos(p2)*math.Sin(dl/2)*math.Sin(dl/2)
	return 2 * r * math.Asin(math.Sqrt(h))
}

// norm reduces a junction name to a comparable core.
var reParenPart = regexp.MustCompile(`\s*\([^()]*\)`)

func norm(s string) string {
	s = strings.ToLower(reParenPart.ReplaceAllString(s, ""))
	s = strings.ReplaceAll(s, "st. ", "sankt ")
	s = strings.ReplaceAll(s, "st.", "sankt ")
	s = strings.ReplaceAll(s, "frankfurt am main", "frankfurt")
	s = strings.ReplaceAll(s, "süd-west", "südwest")
	s = strings.ReplaceAll(s, "nord-west", "nordwest")
	s = strings.ReplaceAll(s, "süd-ost", "südost")
	s = strings.ReplaceAll(s, "nord-ost", "nordost")
	r := strings.NewReplacer("ß", "ss", "autobahnkreuz", " ", "autobahndreieck", " ", "kreuz", " ", "dreieck", " ",
		"anschlussstelle", " ", "(", " ", ")", " ", ".", " ", "-", " ", "–", " ", "/", " ", ",", " ")
	s = r.Replace(s)
	f := strings.Fields(s)
	var out []string
	for _, w := range f {
		switch w {
		case "ak", "ad", "as", "a", "am", "an", "der", "die", "im":
			continue
		case "mg":
			w = "mönchengladbach"
		}
		out = append(out, w)
	}
	return strings.Join(out, " ")
}

func isInterchange(name string) bool {
	n := strings.ToLower(name)
	return strings.Contains(n, "kreuz") || strings.Contains(n, "dreieck")
}

// junctions on g whose name matches. Kind decides the preference between
// interchanges (AK/AD) and exits (AS).
func (ix *Index) junctionsOn(g *Graph, name, kind string) []int64 {
	want := norm(name)
	if want == "" {
		return nil
	}
	var exact, pref []int64
	for _, n := range g.nodes {
		j, ok := ix.jByID[n]
		if !ok || j.Name == "" {
			continue
		}
		for _, part := range strings.Split(j.Name, ";") {
			if norm(part) == want {
				exact = append(exact, n)
				inter := isInterchange(part)
				if (kind == "AS") != inter {
					pref = append(pref, n)
				}
				break
			}
		}
	}
	if len(pref) > 0 {
		return pref
	}
	if len(exact) > 0 {
		return exact
	}
	return ix.fuzzyOn(g, want)
}

// fuzzyOn accepts junctions whose name is the end of the wanted name or the
// other way round ("Ehrenfeld" for "Köln-Ehrenfeld"), if all hits are in one
// place.
func (ix *Index) fuzzyOn(g *Graph, want string) []int64 {
	w := strings.ReplaceAll(want, " ", "")
	var hits []int64
	for _, n := range g.nodes {
		j, ok := ix.jByID[n]
		if !ok || j.Name == "" {
			continue
		}
		for _, part := range strings.Split(j.Name, ";") {
			p := strings.ReplaceAll(norm(part), " ", "")
			if len(p) < 4 || len(w) < 4 {
				continue
			}
			if p == w || strings.HasSuffix(w, p) || strings.HasSuffix(p, w) {
				hits = append(hits, n)
				break
			}
		}
	}
	if len(hits) == 0 {
		return nil
	}
	la, lo, _ := ix.D.Coord(hits[0])
	for _, h := range hits[1:] {
		hl, ho, _ := ix.D.Coord(h)
		if haversine(la, lo, hl, ho) > 5000 {
			return nil // same name in two places: do not guess
		}
	}
	return hits
}

// signedExit finds where slip roads signed with the exit's name (the
// destination tag) meet g. It is used when OSM has no junction node of that
// name, as at newly opened exits. Hits in two places are not used.
func (ix *Index) signedExit(g *Graph, name string) []int64 {
	want := norm(name)
	if want == "" {
		return nil
	}
	var hits []int64
	for _, w := range ix.D.Ways {
		match := false
		for _, d := range w.Destination {
			if norm(d) == want {
				match = true
				break
			}
		}
		if !match {
			continue
		}
		for _, n := range w.Nodes {
			if _, ok := g.adj[n]; ok {
				hits = append(hits, n)
			}
		}
	}
	if len(hits) == 0 {
		return nil
	}
	la, lo, _ := ix.D.Coord(hits[0])
	for _, h := range hits[1:] {
		hl, ho, _ := ix.D.Coord(h)
		if haversine(la, lo, hl, ho) > 3000 {
			return nil
		}
	}
	return hits
}

// junctionsAnywhere finds matching junction nodes on any road.
func (ix *Index) junctionsAnywhere(name string) []int64 {
	want := norm(name)
	var out []int64
	for n, j := range ix.jByID {
		for _, part := range strings.Split(j.Name, ";") {
			if norm(part) == want {
				out = append(out, n)
				break
			}
		}
	}
	// from a map: same order on every run, so ties break the same way
	sort.Slice(out, func(a, b int) bool { return out[a] < out[b] })
	return out
}

// nearestOn returns the nodes of g closest to any of pts, within maxM metres.
func (ix *Index) nearestOn(g *Graph, pts []int64, maxM float64) []int64 {
	best, bestD := int64(0), math.Inf(1)
	for _, p := range pts {
		pl, po, ok := ix.D.Coord(p)
		if !ok {
			continue
		}
		for _, n := range g.nodes {
			nl, no, _ := ix.D.Coord(n)
			if math.Abs(nl-pl) > 0.05 || math.Abs(no-po) > 0.08 {
				continue
			}
			if d := haversine(pl, po, nl, no); d < bestD {
				best, bestD = n, d
			}
		}
	}
	if bestD > maxM {
		return nil
	}
	return []int64{best}
}

// deadEnds are nodes of g with a single neighbour.
func (g *Graph) deadEnds() []int64 {
	var out []int64
	for _, n := range g.nodes {
		seen := map[int64]bool{}
		for _, e := range g.adj[n] {
			seen[e.to] = true
		}
		if len(seen) == 1 {
			out = append(out, n)
		}
	}
	return out
}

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

// shortest returns the node path from any source to any target on the whole
// motorway network, preferring ways that carry ref. It also returns the
// real length and the length driven on ways without ref.
func (ix *Index) shortest(ref string, allowed map[string]bool, src, dst []int64) (path []int64, length, offRef float64) {
	return ix.shortestAvoid(ref, allowed, nil, src, dst)
}

// restricted reports whether a way is closed or limited below 40 t.
func restricted(w *osm.Way) bool {
	return w.Access == "no" || w.Access == "hgv=no" || (w.MaxWeight > 0 && w.MaxWeight < 40)
}

// shortestAvoid is shortest without the ways for which avoid returns true.
func (ix *Index) shortestAvoid(ref string, allowed map[string]bool, avoid func(*osm.Way) bool, src, dst []int64) (path []int64, length, offRef float64) {
	if len(src) == 0 || len(dst) == 0 {
		return nil, 0, 0
	}
	target := map[int64]bool{}
	for _, t := range dst {
		target[t] = true
	}
	hasRef := func(wi int) bool {
		for _, r := range ix.D.Ways[wi].Ref {
			if r == ref {
				return true
			}
		}
		return false
	}
	refCache := map[int]bool{}
	dist := map[int64]float64{}
	type back struct {
		n   int64
		way int
		len float64
	}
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
		if target[it.n] {
			path = []int64{it.n}
			for {
				b, ok := prev[path[len(path)-1]]
				if !ok {
					break
				}
				length += b.len
				if !refCache[b.way] {
					offRef += b.len
				}
				path = append(path, b.n)
			}
			for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
				path[i], path[j] = path[j], path[i]
			}
			return path, length, offRef
		}
		for _, e := range ix.adj[it.n] {
			if !allowed[ix.D.Ways[e.way].Highway] || (avoid != nil && avoid(&ix.D.Ways[e.way])) {
				continue
			}
			on, ok := refCache[e.way]
			if !ok {
				on = hasRef(e.way)
				refCache[e.way] = on
			}
			c := e.len
			if !on {
				c *= OffRefPenalty
			}
			nd := it.d + c
			if d, ok := dist[e.to]; !ok || nd < d {
				dist[e.to] = nd
				prev[e.to] = back{it.n, e.way, e.len}
				heap.Push(h, item{e.to, nd})
			}
		}
	}
	return nil, 0, 0
}

// NormName reduces a junction name to a comparable core ("AK Köln-Ost",
// "Kreuz Köln-Ost" and "Köln-Ost" give the same result).
func NormName(s string) string { return norm(s) }

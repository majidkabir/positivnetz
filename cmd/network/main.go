// Command network places the Autobahn rows of the annex on OpenStreetMap and
// writes GeoJSON plus a report of every segment it could not place.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/majidkabir/positivnetz/internal/annex"
	"github.com/majidkabir/positivnetz/internal/evidence"
	"github.com/majidkabir/positivnetz/internal/local"
	"github.com/majidkabir/positivnetz/internal/match"
	"github.com/majidkabir/positivnetz/internal/osm"
)

func main() {
	oplPath := flag.String("opl", "", "OPL road extracts (osmium cat -f opl), comma-separated")
	polyPath := flag.String("poly", "", "Geofabrik germany.poly (optional, for border ends)")
	annexPath := flag.String("annex", "data/annex/2026-I-345.json", "parsed annex")
	evid := flag.Bool("evidence", false, "also write federal-evidence.json: each drawn line described in OSM terms, for an independent check")
	osmDate := flag.String("osm-date", "", "date of the OSM data, for the report")
	out := flag.String("out", "data/network", "output folder")
	ovDir := flag.String("overrides", "data/overrides", "folder with individual placements: federal sections are routed through researched points on the main-road network (the Länder step may still place them with local streets)")
	flag.Parse()

	var a annex.Annex
	b, err := os.ReadFile(*annexPath)
	must(err)
	must(json.Unmarshal(b, &a))
	version := strings.TrimSuffix(filepath.Base(*annexPath), ".json")

	var readers []io.Reader
	for _, p := range strings.Split(*oplPath, ",") {
		f, err := os.Open(p)
		must(err)
		defer f.Close()
		readers = append(readers, bufio.NewReaderSize(f, 1<<20))
	}
	d, err := osm.Read(readers...)
	must(err)
	log.Printf("osm: %d ways, %d junctions", len(d.Ways), len(d.Junctions))
	ix := match.NewIndex(d)
	if *polyPath != "" {
		pf, err := os.Open(*polyPath)
		must(err)
		ix.Border, err = match.ReadPoly(pf)
		pf.Close()
		must(err)
	}

	overrides, err := local.LoadOverrides(*ovDir)
	must(err)
	var lix *local.Index // built only if a federal section has a researched placement

	type feature struct {
		Type       string         `json:"type"`
		Geometry   map[string]any `json:"geometry"`
		Properties map[string]any `json:"properties"`
	}
	must(os.MkdirAll(*out, 0o755))
	var evRows []evidence.Item
	ev := (*evidence.Index)(nil)
	if *evid {
		ev = evidence.NewIndex(d)
	}
	for _, kind := range []string{"autobahn", "bundesstrasse"} {
		var feats []feature
		var results []row
		for _, t := range a.Tables {
			if t.Kind != kind {
				continue
			}
			for _, r := range t.Rows {
				road := roadRef(r.Cells[0])
				g := ix.RoadGraph(road, "motorway", "trunk")
				if kind == "bundesstrasse" {
					g = ix.RoadGraph(road, "motorway", "trunk", "primary", "secondary")
				}
				for si, s := range match.ParseRow(r.Cells[1]) {
					res := ix.Place(g, road, s)
					id := fmt.Sprintf("%s/t%d/r%d/s%d", version, t.N, r.N, si+1)
					var sources []string
					placed := false
					if o, ok := overrides[id]; ok {
						if lix == nil {
							lix = local.NewIndex(d)
						}
						// a long road across several Länder can only be routed here,
						// where the whole main-road network is in one piece
						if pr := lix.PlaceOverride(o); pr.Status != "unmatched" {
							res = match.Result{Road: road, Segment: res.Segment, Text: res.Text, Status: pr.Status,
								Reason: pr.Reason, KM: pr.KM, Path: joinLines(pr.Lines)}
							sources, placed = pr.Sources, true
						} else {
							log.Printf("override %s not placed on main roads: %s", id, pr.Reason)
						}
					}
					results = append(results, row{ID: id, Table: t.N, Row: r.N, Res: res, Sources: sources, Override: placed})
					if len(res.Path) < 2 {
						continue
					}
					if ev != nil {
						// main roads only: ends at local streets show as unnamed
						it := ev.Describe(id, road, s.Text, res.KM, splitPath(res.Path))
						it.Note = "OSM extract with main roads only (motorway to tertiary)"
						evRows = append(evRows, it)
					}
					feats = append(feats, feature{
						Type:     "Feature",
						Geometry: geometry(res.Path),
						Properties: map[string]any{
							"id": id, "road": road, "table": t.N, "row": r.N, "segment": si + 1,
							"text": s.Text, "row_text": r.Cells[1], "status": res.Status, "km": res.KM,
							"points": res.Points, "note": res.Reason, "source": a.Fundstelle,
							"restrictions": res.Restrictions, "interchanges": res.Interchanges,
							"sources": sources, "override": placed,
						},
					})
				}
			}
		}
		counts := map[string]int{}
		for _, r := range results {
			counts[r.Res.Status]++
		}
		fc := map[string]any{"type": "FeatureCollection", "features": feats,
			"license": "ODbL-1.0; contains OpenStreetMap data © OpenStreetMap contributors",
			"source":  a.Fundstelle, "osm_date": *osmDate, "counts": counts}
		jb, err := json.Marshal(fc)
		must(err)
		must(os.WriteFile(filepath.Join(*out, kind+".geojson"), jb, 0o644))
		must(os.WriteFile(filepath.Join(*out, kind+"-report.md"), []byte(report(a, kind, results, *osmDate)), 0o644))
		// every section, placed or not, without geometry: for the lists on the site
		type item struct {
			ID      string        `json:"id"`
			Road    string        `json:"road"`
			Table   int           `json:"table"`
			Row     int           `json:"row"`
			Text    string        `json:"text"`
			Status  string        `json:"status"`
			Reason  string        `json:"reason,omitempty"`
			KM      float64       `json:"km,omitempty"`
			Points  []match.Point `json:"points"`
			Sources []string      `json:"sources,omitempty"`
		}
		var items []item
		for _, r := range results {
			items = append(items, item{r.ID, r.Res.Road, r.Table, r.Row, r.Res.Text, r.Res.Status, r.Res.Reason, r.Res.KM, r.Res.Points, r.Sources})
		}
		ib, err := json.Marshal(items)
		must(err)
		must(os.WriteFile(filepath.Join(*out, kind+"-sections.json"), ib, 0o644))
		log.Printf("%s: %d segments", kind, len(results))
	}
	if ev != nil {
		b, err := json.Marshal(evRows)
		must(err)
		must(os.WriteFile(filepath.Join(*out, "federal-evidence.json"), b, 0o644))
	}
}

// roadRef turns "B 5 (Bergedorfer Straße)" or "B 16 B 2 B 25" into "B 5"/"B 16".
func roadRef(s string) string {
	if i := strings.Index(s, " ("); i > 0 {
		s = s[:i]
	}
	f := strings.Fields(s)
	if len(f) >= 2 {
		return f[0] + " " + f[1]
	}
	return s
}

type row struct {
	ID         string
	Table, Row int
	Res        match.Result
	Sources    []string // researched placement
	Override   bool
}

// joinLines turns lines of (lon, lat) into a path with nil separators.
func joinLines(lines [][][2]float64) [][]float64 {
	var p [][]float64
	for i, l := range lines {
		if i > 0 {
			p = append(p, nil)
		}
		for _, c := range l {
			p = append(p, []float64{c[0], c[1]})
		}
	}
	return p
}

// splitPath turns a path with nil separators into lines of (lon, lat).
func splitPath(path [][]float64) [][][2]float64 {
	var out [][][2]float64
	var cur [][2]float64
	for _, p := range path {
		if p == nil {
			if len(cur) > 1 {
				out = append(out, cur)
			}
			cur = nil
			continue
		}
		cur = append(cur, [2]float64{p[0], p[1]})
	}
	if len(cur) > 1 {
		out = append(out, cur)
	}
	return out
}

func geometry(path [][]float64) map[string]any {
	var lines [][][]float64
	var cur [][]float64
	for _, p := range path {
		if p == nil {
			if len(cur) > 1 {
				lines = append(lines, cur)
			}
			cur = nil
			continue
		}
		cur = append(cur, []float64{round(p[0]), round(p[1])})
	}
	if len(cur) > 1 {
		lines = append(lines, cur)
	}
	if len(lines) == 1 {
		return map[string]any{"type": "LineString", "coordinates": lines[0]}
	}
	return map[string]any{"type": "MultiLineString", "coordinates": lines}
}

func round(x float64) float64 { return math.Round(x*1e6) / 1e6 }

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

var kindName = map[string]string{"autobahn": "Autobahn", "bundesstrasse": "Bundesstraße"}

func report(a annex.Annex, kind string, rs []row, osmDate string) string {
	var b strings.Builder
	count := map[string]int{}
	for _, r := range rs {
		count[r.Res.Status]++
	}
	fmt.Fprintf(&b, "# %s sections on OpenStreetMap\n\n", kindName[kind])
	fmt.Fprintf(&b, "Regulation: %s. OSM data: %s.\n\n", a.Fundstelle, osmDate)
	fmt.Fprintf(&b, "| status | segments |\n|---|---:|\n| matched (each end at a named junction, a road crossing, a state border or the national border) | %d |\n| approx (an end was placed by a rule, see notes) | %d |\n| unmatched (not placed) | %d |\n\n",
		count["matched"], count["approx"], count["unmatched"])
	b.WriteString("Nothing here is guessed silently: every end says how it was placed. Check `approx` rows before relying on them.\n\n")
	b.WriteString("This is the first step only, on the main road network. Rows whose end is a street-level place (an address or a junction with a local street) are tried again on the full street network of each Land; the map and the list page (abschnitte.html) show the combined result, so their counts are higher than here.\n\n")
	sections := []string{"unmatched", "approx", "matched"}
	for _, st := range sections {
		fmt.Fprintf(&b, "## %s\n\n| row | segment | km | from | to | note |\n|---|---|---:|---|---|---|\n", st)
		sorted := append([]row(nil), rs...)
		sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Row < sorted[j].Row })
		for _, r := range sorted {
			if r.Res.Status != st {
				continue
			}
			from, to := "", ""
			if len(r.Res.Points) > 0 {
				from = pt(r.Res.Points[0])
				to = pt(r.Res.Points[len(r.Res.Points)-1])
			}
			fmt.Fprintf(&b, "| %s (Z. %d) | %s | %.1f | %s | %s | %s |\n", r.Res.Road, r.Row, esc(r.Res.Text), r.Res.KM, from, to, esc(r.Res.Reason))
		}
		b.WriteString("\n")
	}
	return b.String()
}

func pt(p match.Point) string {
	s := p.Method
	if p.Node != 0 {
		s = fmt.Sprintf("[%s](https://www.openstreetmap.org/node/%d)", p.Method, p.Node)
	}
	if p.Note != "" && p.Method != "junction" {
		s += ": " + esc(p.Note)
	}
	return s
}

func esc(s string) string { return strings.ReplaceAll(s, "|", "\\|") }

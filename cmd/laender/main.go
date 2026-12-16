// Command laender places the rows of one Land's list ("Nachgeordnetes
// Streckennetz") on that Land's OSM street network.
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
	"strings"

	"github.com/majidkabir/positivnetz/internal/annex"
	"github.com/majidkabir/positivnetz/internal/evidence"
	"github.com/majidkabir/positivnetz/internal/local"
	"github.com/majidkabir/positivnetz/internal/osm"
)

func main() {
	land := flag.String("land", "", "Land name as in the annex, e.g. Saarland")
	oplPath := flag.String("opl", "", "OPL extract of that Land (comma-separated files allowed)")
	annexPath := flag.String("annex", "data/annex/2026-I-345.json", "parsed annex")
	out := flag.String("out", "data/network/laender", "output folder")
	ovDir := flag.String("overrides", "data/overrides", "folder with individual placements (overrides.json): sections placed from researched points")
	evid := flag.Bool("evidence", false, "also write <land>-evidence.json: each drawn line described in OSM terms, for an independent check")
	federal := flag.String("federal", "", "folder with autobahn/bundesstrasse-sections.json: retry their street-level sections in this Land")
	flag.Parse()
	if *land == "" || *oplPath == "" {
		log.Fatal("need -land and -opl")
	}
	var a annex.Annex
	b, err := os.ReadFile(*annexPath)
	must(err)
	must(json.Unmarshal(b, &a))
	version := strings.TrimSuffix(filepath.Base(*annexPath), ".json")

	var rs []io.Reader
	for _, p := range strings.Split(*oplPath, ",") {
		if p == "-" {
			rs = append(rs, bufio.NewReaderSize(os.Stdin, 1<<20))
			continue
		}
		f, err := os.Open(p)
		must(err)
		defer f.Close()
		rs = append(rs, bufio.NewReaderSize(f, 1<<20))
	}
	d, err := osm.Read(rs...)
	must(err)
	ix := local.NewIndex(d)
	overrides := loadOverrides(*ovDir)
	ix.Land = *land
	bounds := ix.Bounds()
	log.Printf("%s: %d ways, %d addresses, %d postcodes, %d places", *land, len(d.Ways), len(d.Addresses), len(d.Postcodes), len(d.Places))

	type item struct {
		ID       string                `json:"id"`
		Land     string                `json:"land"`
		Table    int                   `json:"table"`
		Row      int                   `json:"row"`
		Section  int                   `json:"section"`
		Road     string                `json:"road"`
		Text     string                `json:"text"`
		Status   string                `json:"status"`
		Reason   string                `json:"reason,omitempty"`
		KM       float64               `json:"km,omitempty"`
		OneWay   bool                  `json:"one_way,omitempty"`
		Elements []local.ElementResult `json:"elements"`
		Sources  []string              `json:"sources,omitempty"`
	}
	type feature struct {
		Type       string         `json:"type"`
		Geometry   map[string]any `json:"geometry"`
		Properties item           `json:"properties"`
	}
	items := []item{}
	var feats []feature
	counts := map[string]int{}
	type placedRow struct {
		it  item
		rt  local.Route
		res local.Result
	}
	var placed []placedRow
	for _, t := range a.Tables {
		if t.Kind != "land" || t.Land != *land {
			continue
		}
		for _, r := range t.Rows {
			road, house, text := "", "", r.Cells[len(r.Cells)-1]
			if len(r.Cells) >= 2 {
				road = r.Cells[0]
			}
			if len(r.Cells) == 3 {
				house = r.Cells[1]
			}
			for si, rt := range local.ParseRow(road, house, text) {
				res := ix.Place(rt, bounds)
				id := fmt.Sprintf("%s/t%d/r%d/s%d", version, t.N, r.N, si+1)
				if o, ok := overrides[id]; ok {
					if r2 := ix.PlaceOverride(o); r2.Status != "unmatched" {
						res = r2
					} else {
						log.Printf("override %s not placed: %s", id, r2.Reason)
					}
				}
				it := item{ID: fmt.Sprintf("%s/t%d/r%d/s%d", version, t.N, r.N, si+1), Land: *land, Table: t.N, Row: r.N,
					Section: si + 1, Road: road, Text: rt.Text, Status: res.Status, Reason: res.Reason, KM: res.KM,
					OneWay: rt.OneWay, Elements: res.Elements, Sources: res.Sources}
				placed = append(placed, placedRow{it, rt, res})
			}
		}
	}
	// second pass: a row that gives only its end starts where its street meets
	// the rest of the Positivnetz (federal roads and the rows placed above)
	for _, p := range placed {
		ix.AddNet(p.res.Lines)
	}
	if *federal != "" {
		for _, kind := range []string{"autobahn", "bundesstrasse"} {
			ix.AddNet(federalLines(filepath.Join(*federal, kind+".geojson")))
		}
	}
	ends := func(p placedRow) map[[2]int64]bool {
		m := map[[2]int64]bool{}
		for _, l := range p.res.Lines {
			if len(l) > 0 {
				m[local.NetKey(l[0][0], l[0][1])] = true
				m[local.NetKey(l[len(l)-1][0], l[len(l)-1][1])] = true
			}
		}
		return m
	}
	// a few rounds: a chain of rows resolves one after another
	for round := 0; round < 4; round++ {
		changed := false
		for i, p := range placed {
			if p.res.Status != "unmatched" || !(strings.Contains(p.res.Reason, "only one end") || strings.Contains(p.res.Reason, "same point")) {
				continue
			}
			ix.Hint = map[[2]int64]bool{}
			for _, j := range []int{i - 1, i + 1} {
				if j >= 0 && j < len(placed) && placed[j].it.Table == p.it.Table {
					for k := range ends(placed[j]) {
						ix.Hint[k] = true
					}
				}
			}
			if res := ix.Place(p.rt, bounds); res.Status != "unmatched" {
				placed[i].res = res
				placed[i].it.Status, placed[i].it.Reason, placed[i].it.KM, placed[i].it.Elements, placed[i].it.Sources = res.Status, res.Reason, res.KM, res.Elements, res.Sources
				ix.AddNet(res.Lines)
				changed = true
			}
		}
		ix.Hint = nil
		if !changed {
			break
		}
	}
	for _, p := range placed {
		items = append(items, p.it)
		counts[p.res.Status]++
		if g := geometry(p.res.Lines); g != nil {
			feats = append(feats, feature{"Feature", g, p.it})
		}
	}
	if *federal != "" {
		retryFederal(ix, *federal, *out, *land, a.Fundstelle, overrides, bounds)
	}
	// Autohöfe and Rastplätze of this Land: points
	var stops []map[string]any
	for _, t := range a.Tables {
		if (t.Kind != "autohof" && t.Kind != "rastplatz") || t.Land != *land {
			continue
		}
		for _, r := range t.Rows {
			if len(r.Cells) < 3 {
				continue // e.g. "In Schleswig-Holstein sind sämtliche Autohöfe ... anfahrbar."
			}
			st := ix.PlaceStop(r.Cells[0], r.Cells[1], r.Cells[2])
			props := map[string]any{"id": fmt.Sprintf("%s/t%d/r%d", version, t.N, r.N), "kind": t.Kind, "land": *land,
				"table": t.N, "row": r.N, "name": st.Name, "exit": st.Exit, "road": st.Road, "status": st.Status,
				"method": st.Method, "note": st.Note}
			f := map[string]any{"type": "Feature", "properties": props, "geometry": nil}
			if st.Status != "unmatched" {
				f["geometry"] = map[string]any{"type": "Point", "coordinates": []float64{round(st.Lon), round(st.Lat)}}
			}
			stops = append(stops, f)
		}
	}
	must(os.MkdirAll(*out, 0o755))
	slug := strings.ToLower(strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", " ", "-").Replace(*land))
	fc := map[string]any{"type": "FeatureCollection", "features": feats, "counts": counts, "land": *land,
		"license": "ODbL-1.0; contains OpenStreetMap data © OpenStreetMap contributors", "source": a.Fundstelle}
	jb, err := json.Marshal(fc)
	must(err)
	must(os.WriteFile(filepath.Join(*out, slug+".geojson"), jb, 0o644))
	ib, err := json.Marshal(items)
	must(err)
	must(os.WriteFile(filepath.Join(*out, slug+"-sections.json"), ib, 0o644))
	if len(stops) > 0 {
		sb, err := json.Marshal(map[string]any{"type": "FeatureCollection", "features": stops})
		must(err)
		must(os.WriteFile(filepath.Join(*out, slug+"-stops.geojson"), sb, 0o644))
	}
	if *evid {
		var rows []evRow
		for _, p := range placed {
			if len(p.res.Lines) > 0 {
				rows = append(rows, evRow{p.it.ID, p.it.Road, p.it.Text, p.res.KM, p.res.Lines})
			}
		}
		writeEvidence(d, *out, slug, rows)
	}
	log.Printf("%s: %v", *land, counts)
}

// loadOverrides reads the individual placements, by section id.
func loadOverrides(dir string) map[string]local.Override {
	out := map[string]local.Override{}
	files, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	for _, f := range files {
		b, err := os.ReadFile(f)
		must(err)
		var os_ []local.Override
		must(json.Unmarshal(b, &os_))
		for _, o := range os_ {
			out[o.ID] = o
		}
	}
	if len(out) > 0 {
		log.Printf("%d individual placements", len(out))
	}
	return out
}

type evRow struct {
	id, road, text string
	km             float64
	lines          [][][2]float64
}

// writeEvidence describes every drawn line in plain OSM terms for an
// independent check: the Land's rows and the federal rows placed here.
func writeEvidence(d *osm.Data, out, slug string, rows []evRow) {
	if b, err := os.ReadFile(filepath.Join(out, "federal-"+slug+".geojson")); err == nil {
		var fc struct {
			Features []struct {
				Geometry *struct {
					Type        string          `json:"type"`
					Coordinates json.RawMessage `json:"coordinates"`
				} `json:"geometry"`
				Properties struct {
					ID   string  `json:"id"`
					Road string  `json:"road"`
					Text string  `json:"text"`
					KM   float64 `json:"km"`
				} `json:"properties"`
			} `json:"features"`
		}
		must(json.Unmarshal(b, &fc))
		for _, f := range fc.Features {
			if f.Geometry == nil {
				continue
			}
			var ls [][][2]float64
			if f.Geometry.Type == "LineString" {
				var l [][2]float64
				if json.Unmarshal(f.Geometry.Coordinates, &l) == nil {
					ls = [][][2]float64{l}
				}
			} else {
				_ = json.Unmarshal(f.Geometry.Coordinates, &ls)
			}
			if len(ls) > 0 {
				rows = append(rows, evRow{f.Properties.ID, f.Properties.Road, f.Properties.Text, f.Properties.KM, ls})
			}
		}
	}
	ev := evidence.NewIndex(d)
	items := make([]evidence.Item, 0, len(rows))
	for _, r := range rows {
		items = append(items, ev.Describe(r.id, r.road, r.text, r.km, r.lines))
	}
	b, err := json.Marshal(items)
	must(err)
	must(os.WriteFile(filepath.Join(out, slug+"-evidence.json"), b, 0o644))
}

// federalLines reads the lines of a federal GeoJSON file (missing file: none).
func federalLines(path string) [][][2]float64 {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var fc struct {
		Features []struct {
			Geometry struct {
				Type        string          `json:"type"`
				Coordinates json.RawMessage `json:"coordinates"`
			} `json:"geometry"`
		} `json:"features"`
	}
	must(json.Unmarshal(b, &fc))
	var out [][][2]float64
	for _, f := range fc.Features {
		switch f.Geometry.Type {
		case "LineString":
			var l [][2]float64
			if json.Unmarshal(f.Geometry.Coordinates, &l) == nil {
				out = append(out, l)
			}
		case "MultiLineString":
			var ls [][][2]float64
			if json.Unmarshal(f.Geometry.Coordinates, &ls) == nil {
				out = append(out, ls...)
			}
		}
	}
	return out
}

func geometry(lines [][][2]float64) map[string]any {
	var out [][][]float64
	for _, l := range lines {
		if len(l) < 2 {
			continue
		}
		var c [][]float64
		for _, p := range l {
			c = append(c, []float64{round(p[0]), round(p[1])})
		}
		out = append(out, c)
	}
	switch len(out) {
	case 0:
		return nil
	case 1:
		return map[string]any{"type": "LineString", "coordinates": out[0]}
	}
	return map[string]any{"type": "MultiLineString", "coordinates": out}
}

func round(x float64) float64 { return math.Round(x*1e6) / 1e6 }

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

// retryFederal places federal sections that ended at a street address, if
// their postcodes lie in this Land. It writes federal-<land>.geojson with
// the same properties the federal files use.
func retryFederal(ix *local.Index, dir, out, land, source string, overrides map[string]local.Override, bounds local.Box) {
	type section struct {
		ID     string `json:"id"`
		Road   string `json:"road"`
		Table  int    `json:"table"`
		Row    int    `json:"row"`
		Text   string `json:"text"`
		Status string `json:"status"`
		Reason string `json:"reason"`
	}
	var feats []map[string]any
	var items []map[string]any
	for _, kind := range []string{"autobahn", "bundesstrasse"} {
		b, err := os.ReadFile(filepath.Join(dir, kind+"-sections.json"))
		if err != nil {
			continue
		}
		var ss []section
		must(json.Unmarshal(b, &ss))
		for _, s := range ss {
			if o, ok := overrides[s.ID]; ok && ix.InBounds(o, bounds) {
				// placed from researched points: replaces the federal result
				res := ix.PlaceOverride(o)
				if res.Status != "unmatched" {
					it := map[string]any{"id": s.ID, "road": s.Road, "table": s.Table, "row": s.Row, "text": s.Text,
						"status": res.Status, "reason": res.Reason, "km": res.KM, "kind": kind, "elements": res.Elements,
						"source": source, "placed_by": "street network of " + land, "override": true, "sources": res.Sources}
					items = append(items, it)
					if g := geometry(res.Lines); g != nil {
						feats = append(feats, map[string]any{"type": "Feature", "geometry": g, "properties": it})
					}
					continue
				}
				// keep the federal result (or another Land's placement)
				log.Printf("override %s not placed in %s: %s", s.ID, land, res.Reason)
			}
			if s.Status != "unmatched" || !(strings.Contains(s.Reason, "street-level") || strings.Contains(s.Reason, "no OSM junction or crossing")) {
				continue
			}
			routes := local.ParseRow(s.Road, "", "von "+s.Text)
			// in this Land: by postcode, or a named town with the road nearby
			if len(routes) == 0 || !(ix.Covers(routes[0].PLZ) || len(routes[0].PLZ) == 0 && ix.TownOnRoad(routes[0].Towns, s.Road)) {
				continue
			}
			rt := routes[0]
			// the federal road itself runs along the section
			rt.Elements = append([]local.Element{rt.Elements[0], {Text: s.Road, Names: []string{s.Road}, Role: "along"}}, rt.Elements[1:]...)
			res := ix.Place(rt, local.Box{})
			it := map[string]any{"id": s.ID, "road": s.Road, "table": s.Table, "row": s.Row, "text": s.Text,
				"status": res.Status, "reason": res.Reason, "km": res.KM, "kind": kind, "elements": res.Elements,
				"source": source, "placed_by": "street network of " + land}
			items = append(items, it)
			if g := geometry(res.Lines); g != nil {
				feats = append(feats, map[string]any{"type": "Feature", "geometry": g, "properties": it})
			}
		}
	}
	if len(items) == 0 {
		return
	}
	must(os.MkdirAll(out, 0o755))
	slug := strings.ToLower(strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", " ", "-").Replace(land))
	jb, err := json.Marshal(map[string]any{"type": "FeatureCollection", "features": feats, "sections": items})
	must(err)
	must(os.WriteFile(filepath.Join(out, "federal-"+slug+".geojson"), jb, 0o644))
	log.Printf("%s: retried %d federal sections", land, len(items))
}

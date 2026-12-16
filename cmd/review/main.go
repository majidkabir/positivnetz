// Command review applies the verdicts of an independent check to the data:
// every drawn section that a reviewer judged gets a "review" field; a line
// judged wrong is no longer drawn, and a line judged partly right is marked
// approximate. A verdict applies only to the exact line it was given for
// (same geometry hash): when the next OSM run draws a section differently,
// its old verdict is dropped and the section counts as not yet reviewed.
package main

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type verdict struct {
	ID      string `json:"id"`
	Geom    string `json:"geom"`
	Verdict string `json:"verdict"`
	Problem string `json:"problem,omitempty"`
	Why     string `json:"why,omitempty"`
}

// GeomHash identifies a drawn line: SHA-1 of its coordinates at 5 decimals.
func GeomHash(g json.RawMessage) string {
	var gg struct {
		Type        string          `json:"type"`
		Coordinates json.RawMessage `json:"coordinates"`
	}
	if json.Unmarshal(g, &gg) != nil {
		return ""
	}
	var lines [][][2]float64
	if gg.Type == "LineString" {
		var l [][2]float64
		if json.Unmarshal(gg.Coordinates, &l) != nil {
			return ""
		}
		lines = [][][2]float64{l}
	} else if json.Unmarshal(gg.Coordinates, &lines) != nil {
		return ""
	}
	var b strings.Builder
	for i, l := range lines {
		if i > 0 {
			b.WriteString("|")
		}
		for j, p := range l {
			if j > 0 {
				b.WriteString(";")
			}
			fmt.Fprintf(&b, "%.5f,%.5f", p[0], p[1])
		}
	}
	h := sha1.Sum([]byte(b.String()))
	return hex.EncodeToString(h[:])[:16]
}

type review struct {
	Verdict string `json:"verdict"`
	Problem string `json:"problem,omitempty"`
	Why     string `json:"why,omitempty"`
}

func main() {
	data := flag.String("data", "data", "data folder")
	vfile := flag.String("verdicts", "data/review/verdicts.json", "verdicts of the independent check")
	flag.Parse()
	vb, err := os.ReadFile(*vfile)
	if err != nil {
		log.Printf("no verdicts: %v", err)
		return
	}
	var vs []verdict
	must(json.Unmarshal(vb, &vs))
	byID := map[string]verdict{}
	for _, v := range vs {
		byID[v.ID] = v
	}
	applied := map[string]review{} // section id -> review, for lines that still match
	// 1. features: tag, drop wrong ones
	geoFiles, _ := filepath.Glob(filepath.Join(*data, "network", "*.geojson"))
	lf, _ := filepath.Glob(filepath.Join(*data, "network", "laender", "*.geojson"))
	geoFiles = append(geoFiles, lf...)
	for _, f := range geoFiles {
		if strings.HasSuffix(f, "-stops.geojson") {
			continue
		}
		b, err := os.ReadFile(f)
		must(err)
		var fc map[string]json.RawMessage
		must(json.Unmarshal(b, &fc))
		var feats []map[string]json.RawMessage
		if fc["features"] == nil || string(fc["features"]) == "null" {
			continue
		}
		must(json.Unmarshal(fc["features"], &feats))
		changed := false
		var keep []map[string]json.RawMessage
		for _, ft := range feats {
			var props map[string]any
			must(json.Unmarshal(ft["properties"], &props))
			id, _ := props["id"].(string)
			v, ok := byID[id]
			if !ok || ft["geometry"] == nil || GeomHash(ft["geometry"]) != v.Geom {
				keep = append(keep, ft)
				continue
			}
			r := review{v.Verdict, v.Problem, v.Why}
			applied[id] = r
			if _, done := props["review"]; done {
				keep = append(keep, ft)
				continue
			}
			changed = true
			props["review"] = r
			if v.Verdict == "wrong" {
				continue // not drawn
			}
			if v.Verdict == "partly" && props["status"] == "matched" {
				props["status"] = "approx"
			}
			pb, _ := json.Marshal(props)
			ft["properties"] = pb
			keep = append(keep, ft)
		}
		if !changed {
			continue
		}
		if keep == nil {
			keep = []map[string]json.RawMessage{}
		}
		fb, _ := json.Marshal(keep)
		fc["features"] = fb
		out, _ := json.Marshal(fc)
		must(os.WriteFile(f, out, 0o644))
	}
	// 2. section lists, and the section lists inside federal-<land>.geojson
	secFiles, _ := filepath.Glob(filepath.Join(*data, "network", "*-sections.json"))
	ls, _ := filepath.Glob(filepath.Join(*data, "network", "laender", "*-sections.json"))
	secFiles = append(secFiles, ls...)
	n := 0
	fix := func(items []map[string]any) bool {
		changed := false
		for _, it := range items {
			id, _ := it["id"].(string)
			r, ok := applied[id]
			if !ok {
				continue
			}
			if _, done := it["review"]; done {
				continue
			}
			changed = true
			n++
			it["review"] = r
			reason, _ := it["reason"].(string)
			add := func(s string) {
				if reason == "" {
					reason = s
				} else {
					reason += "; " + s
				}
			}
			switch r.Verdict {
			case "wrong":
				it["status"] = "unmatched"
				it["km"] = 0
				add("AI review: the drawn line was judged wrong (" + r.Problem + "); not drawn")
			case "partly":
				if it["status"] == "matched" {
					it["status"] = "approx"
				}
				add("AI review: partly right (" + r.Problem + ")")
			}
			if reason != "" {
				it["reason"] = reason
			}
		}
		return changed
	}
	for _, f := range secFiles {
		b, err := os.ReadFile(f)
		must(err)
		var items []map[string]any
		must(json.Unmarshal(b, &items))
		if fix(items) {
			out, _ := json.Marshal(items)
			must(os.WriteFile(f, out, 0o644))
		}
	}
	fed, _ := filepath.Glob(filepath.Join(*data, "network", "laender", "federal-*.geojson"))
	for _, f := range fed {
		b, err := os.ReadFile(f)
		must(err)
		var fc map[string]json.RawMessage
		must(json.Unmarshal(b, &fc))
		var items []map[string]any
		if json.Unmarshal(fc["sections"], &items) != nil {
			continue
		}
		if fix(items) {
			sb, _ := json.Marshal(items)
			fc["sections"] = sb
			out, _ := json.Marshal(fc)
			must(os.WriteFile(f, out, 0o644))
		}
	}
	log.Printf("review: %d verdicts, %d lines still as reviewed, %d sections updated", len(vs), len(applied), n)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

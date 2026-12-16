package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// laender combines data/network/laender/<land>.geojson and
// <land>-sections.json into one collection and one list.
func laender(dir string) (geo, sections []byte, counts map[string]map[string]int, err error) {
	files, err := filepath.Glob(filepath.Join(dir, "*-sections.json"))
	if err != nil || len(files) == 0 {
		return nil, nil, nil, err
	}
	sort.Strings(files)
	counts = map[string]map[string]int{}
	var feats []json.RawMessage
	var all []json.RawMessage
	for _, sf := range files {
		slug := strings.TrimSuffix(filepath.Base(sf), "-sections.json")
		sb, err := os.ReadFile(sf)
		if err != nil {
			return nil, nil, nil, err
		}
		var items []struct {
			Land   string `json:"land"`
			Status string `json:"status"`
		}
		if err := json.Unmarshal(sb, &items); err != nil {
			return nil, nil, nil, err
		}
		var raw []json.RawMessage
		json.Unmarshal(sb, &raw)
		all = append(all, raw...)
		for _, it := range items {
			if counts[it.Land] == nil {
				counts[it.Land] = map[string]int{}
			}
			counts[it.Land][it.Status]++
		}
		gb, err := os.ReadFile(filepath.Join(dir, slug+".geojson"))
		if err != nil {
			return nil, nil, nil, err
		}
		var fc struct {
			Features []json.RawMessage `json:"features"`
		}
		if err := json.Unmarshal(gb, &fc); err != nil {
			return nil, nil, nil, err
		}
		feats = append(feats, fc.Features...)
	}
	if all == nil {
		all = []json.RawMessage{}
	}
	if feats == nil {
		feats = []json.RawMessage{}
	}
	geo, err = json.Marshal(map[string]any{"type": "FeatureCollection", "features": feats})
	if err != nil {
		return nil, nil, nil, err
	}
	sections, err = json.Marshal(all)
	return geo, sections, counts, err
}

// federalFixes reads federal-<land>.geojson: federal sections placed on a
// Land's street network. It returns features per kind and sections by id.
func federalFixes(dir string) (map[string][]json.RawMessage, map[string]json.RawMessage) {
	overrideIDs = map[string]bool{}
	feats := map[string][]json.RawMessage{}
	secs := map[string]json.RawMessage{}
	files, _ := filepath.Glob(filepath.Join(dir, "federal-*.geojson"))
	sort.Strings(files)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var fc struct {
			Features []struct {
				Properties struct {
					Kind string `json:"kind"`
				} `json:"properties"`
			} `json:"features"`
			Sections []json.RawMessage `json:"sections"`
		}
		var raw struct {
			Features []json.RawMessage `json:"features"`
		}
		if json.Unmarshal(b, &fc) != nil || json.Unmarshal(b, &raw) != nil {
			continue
		}
		for i, ft := range fc.Features {
			feats[ft.Properties.Kind] = append(feats[ft.Properties.Kind], raw.Features[i])
		}
		for _, s := range fc.Sections {
			var id struct {
				ID       string `json:"id"`
				Status   string `json:"status"`
				Override bool   `json:"override"`
			}
			json.Unmarshal(s, &id)
			if id.Override {
				// an individual placement always replaces the federal result
				overrideIDs[id.ID] = true
				secs[id.ID] = s
				continue
			}
			if overrideIDs[id.ID] {
				continue
			}
			// a section can be tried by two Länder: keep the better result
			if old, ok := secs[id.ID]; ok {
				var o struct {
					Status string `json:"status"`
				}
				json.Unmarshal(old, &o)
				if rank(o.Status) >= rank(id.Status) {
					continue
				}
			}
			secs[id.ID] = s
		}
	}
	return feats, secs
}

// overrideIDs are federal sections placed individually (set by federalFixes)
var overrideIDs = map[string]bool{}

func rank(status string) int {
	switch status {
	case "matched":
		return 3
	case "approx":
		return 2
	case "unmatched":
		return 1
	}
	return 0
}

// mergeFeatures adds features to a FeatureCollection.
func mergeFeatures(b []byte, extra []json.RawMessage) ([]byte, error) {
	if len(extra) == 0 {
		return b, nil
	}
	var fc map[string]json.RawMessage
	if err := json.Unmarshal(b, &fc); err != nil {
		return nil, err
	}
	var base []json.RawMessage
	json.Unmarshal(fc["features"], &base)
	fid := func(f json.RawMessage) string {
		var x struct {
			Properties struct {
				ID       string `json:"id"`
				Override bool   `json:"override"`
			} `json:"properties"`
		}
		json.Unmarshal(f, &x)
		return x.Properties.ID
	}
	var feats []json.RawMessage
	for _, f := range base {
		if !overrideIDs[fid(f)] {
			feats = append(feats, f)
		}
	}
	// a section placed by two Länder is drawn once
	seen := map[string]bool{}
	for _, wantOverride := range []bool{true, false} {
		for _, f := range extra {
			id := fid(f)
			if seen[id] || overrideIDs[id] != wantOverride {
				continue
			}
			seen[id] = true
			feats = append(feats, f)
		}
	}
	fb, _ := json.Marshal(feats)
	fc["features"] = fb
	delete(fc, "counts") // recomputed from the merged list
	return json.Marshal(fc)
}

// mergeSections replaces sections the Länder runs placed better, and
// recounts.
func mergeSections(b []byte, fixes map[string]json.RawMessage, counts map[string]int) ([]byte, map[string]int) {
	var list []json.RawMessage
	if json.Unmarshal(b, &list) != nil {
		return b, counts
	}
	out := map[string]int{}
	for i, s := range list {
		var it struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		}
		json.Unmarshal(s, &it)
		if f, ok := fixes[it.ID]; ok {
			var fs struct {
				Status string `json:"status"`
			}
			json.Unmarshal(f, &fs)
			if overrideIDs[it.ID] || rank(fs.Status) > rank(it.Status) {
				list[i] = f
				it.Status = fs.Status
			}
		}
		out[it.Status]++
	}
	nb, err := json.Marshal(list)
	if err != nil {
		return b, counts
	}
	return nb, out
}

// stops combines <land>-stops.geojson (Autohöfe, Rastplätze).
func stops(dir string) ([]byte, map[string]int, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*-stops.geojson"))
	if err != nil || len(files) == 0 {
		return nil, nil, err
	}
	sort.Strings(files)
	var feats []json.RawMessage
	counts := map[string]int{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, nil, err
		}
		var fc struct {
			Features []json.RawMessage `json:"features"`
		}
		if err := json.Unmarshal(b, &fc); err != nil {
			return nil, nil, err
		}
		for _, ft := range fc.Features {
			var x struct {
				Geometry   json.RawMessage `json:"geometry"`
				Properties struct {
					Status string `json:"status"`
				} `json:"properties"`
			}
			json.Unmarshal(ft, &x)
			counts[x.Properties.Status]++
			if string(x.Geometry) != "null" && len(x.Geometry) > 0 {
				feats = append(feats, ft)
			}
		}
	}
	if feats == nil {
		feats = []json.RawMessage{}
	}
	b, err := json.Marshal(map[string]any{"type": "FeatureCollection", "features": feats})
	return b, counts, err
}

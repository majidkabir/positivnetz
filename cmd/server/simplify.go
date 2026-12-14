package main

import (
	"encoding/json"
	"math"
)

type fc struct {
	Type     string         `json:"type"`
	Features []feature      `json:"features"`
	License  string         `json:"license,omitempty"`
	Source   string         `json:"source,omitempty"`
	OSMDate  string         `json:"osm_date,omitempty"`
	Counts   map[string]int `json:"counts,omitempty"` // per status, sections without geometry included
	Extra    map[string]any `json:"-"`
}

type feature struct {
	Type       string          `json:"type"`
	Geometry   geometry        `json:"geometry"`
	Properties json.RawMessage `json:"properties"`
}

type geometry struct {
	Type        string          `json:"type"`
	Coordinates json.RawMessage `json:"coordinates"`
}

// forWeb simplifies the lines (about 10 m tolerance, 5 decimals) and counts
// features per status.
func forWeb(b []byte) ([]byte, map[string]int, map[string]any, error) {
	var c fc
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, nil, nil, err
	}
	counts := map[string]int{}
	for i, f := range c.Features {
		var p struct {
			Status string `json:"status"`
		}
		json.Unmarshal(f.Properties, &p)
		counts[p.Status]++
		var lines [][][]float64
		switch f.Geometry.Type {
		case "LineString":
			var l [][]float64
			if err := json.Unmarshal(f.Geometry.Coordinates, &l); err != nil {
				return nil, nil, nil, err
			}
			lines = [][][]float64{l}
		case "MultiLineString":
			if err := json.Unmarshal(f.Geometry.Coordinates, &lines); err != nil {
				return nil, nil, nil, err
			}
		}
		for j := range lines {
			lines[j] = dp(lines[j], 10)
			for k := range lines[j] {
				lines[j][k] = []float64{r5(lines[j][k][0]), r5(lines[j][k][1])}
			}
		}
		g := geometry{Type: "MultiLineString"}
		var raw []byte
		if len(lines) == 1 {
			g.Type = "LineString"
			raw, _ = json.Marshal(lines[0])
		} else {
			raw, _ = json.Marshal(lines)
		}
		g.Coordinates = raw
		c.Features[i].Geometry = g
	}
	if c.Counts != nil {
		counts = c.Counts
	}
	out, err := json.Marshal(c)
	return out, counts, map[string]any{"source": c.Source, "osm_date": c.OSMDate}, err
}

func r5(x float64) float64 { return math.Round(x*1e5) / 1e5 }

// dp is Douglas–Peucker with a tolerance in metres.
func dp(pts [][]float64, tol float64) [][]float64 {
	if len(pts) < 3 {
		return pts
	}
	keep := make([]bool, len(pts))
	keep[0], keep[len(pts)-1] = true, true
	type span struct{ a, b int }
	stack := []span{{0, len(pts) - 1}}
	kx := math.Cos(pts[0][1]*math.Pi/180) * 111320
	const ky = 110540.0
	for len(stack) > 0 {
		s := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		ax, ay := pts[s.a][0]*kx, pts[s.a][1]*ky
		bx, by := pts[s.b][0]*kx, pts[s.b][1]*ky
		best, bi := 0.0, -1
		for i := s.a + 1; i < s.b; i++ {
			px, py := pts[i][0]*kx, pts[i][1]*ky
			d := segDist(px, py, ax, ay, bx, by)
			if d > best {
				best, bi = d, i
			}
		}
		if bi >= 0 && best > tol {
			keep[bi] = true
			stack = append(stack, span{s.a, bi}, span{bi, s.b})
		}
	}
	var out [][]float64
	for i, k := range keep {
		if k {
			out = append(out, pts[i])
		}
	}
	return out
}

func segDist(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	t := 0.0
	if l := dx*dx + dy*dy; l > 0 {
		t = math.Max(0, math.Min(1, ((px-ax)*dx+(py-ay)*dy)/l))
	}
	return math.Hypot(px-ax-t*dx, py-ay-t*dy)
}

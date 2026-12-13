package match

import (
	"bufio"
	"io"
	"math"
	"strconv"
	"strings"
)

// Outline is a polygon in Osmosis .poly format (Geofabrik's extract outline).
type Outline struct {
	rings [][][2]float64 // lon, lat
}

// ReadPoly parses a .poly file.
func ReadPoly(r io.Reader) (*Outline, error) {
	o := &Outline{}
	sc := bufio.NewScanner(r)
	var cur [][2]float64
	line := 0
	for sc.Scan() {
		t := strings.TrimSpace(sc.Text())
		line++
		if line == 1 || t == "" {
			continue
		}
		if t == "END" {
			if cur != nil {
				o.rings = append(o.rings, cur)
				cur = nil
			}
			continue
		}
		f := strings.Fields(t)
		if len(f) == 2 {
			x, e1 := strconv.ParseFloat(f[0], 64)
			y, e2 := strconv.ParseFloat(f[1], 64)
			if e1 == nil && e2 == nil {
				cur = append(cur, [2]float64{x, y})
				continue
			}
		}
		cur = [][2]float64{} // ring name line
	}
	return o, sc.Err()
}

// Distance in metres from a point to the outline's edge.
func (o *Outline) Distance(lat, lon float64) float64 {
	best := math.Inf(1)
	kx := math.Cos(lat*math.Pi/180) * 111320
	const ky = 110540.0
	for _, r := range o.rings {
		for i := 1; i < len(r); i++ {
			ax, ay := (r[i-1][0]-lon)*kx, (r[i-1][1]-lat)*ky
			bx, by := (r[i][0]-lon)*kx, (r[i][1]-lat)*ky
			dx, dy := bx-ax, by-ay
			t := 0.0
			if l := dx*dx + dy*dy; l > 0 {
				t = math.Max(0, math.Min(1, -(ax*dx+ay*dy)/l))
			}
			px, py := ax+t*dx, ay+t*dy
			if d := math.Hypot(px, py); d < best {
				best = d
			}
		}
	}
	return best
}

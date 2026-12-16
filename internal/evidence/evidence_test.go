package evidence

import (
	"strings"
	"testing"

	"github.com/majidkabir/positivnetz/internal/osm"
)

func TestDescribe(t *testing.T) {
	const opl = `n1 x8.000 y53.000
n2 x8.010 y53.000
n3 x8.020 y53.000
n4 x8.020 y53.010
n5 Tplace=town,name=Neustadt x8.012 y53.002
n6 x8.050 y53.050
n7 x8.051 y53.050
w1 Thighway=primary,ref=B%20%51 Nn1,n2,n3
w2 Thighway=residential,name=Bergstraße Nn3,n4
w3 Thighway=residential,name=Edsel-Ford-Straße Nn6,n7
`
	d, err := osm.Read(strings.NewReader(opl))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	it := ix.Describe("x", "B 51", "von B 51 bis Bergstraße, Edsel-Ford-Straße, Gibtsnichtweg", 0,
		[][][2]float64{{{8.000, 53.000}, {8.020, 53.000}, {8.020, 53.010}}})
	if len(it.Runs) != 2 || it.Runs[0].Road != "B 51" || it.Runs[1].Road != "Bergstraße" {
		t.Errorf("runs %+v", it.Runs)
	}
	if it.KM < 2.4 || it.KM > 2.5 || it.Start.Place != "Neustadt" {
		t.Errorf("km %v start %+v", it.KM, it.Start)
	}
	var ford *Named
	for i := range it.Named {
		if it.Named[i].Name == "Edsel-Ford-Straße" {
			ford = &it.Named[i]
		}
	}
	if ford == nil || ford.NearestM < 4000 {
		t.Errorf("named %+v", it.Named)
	}
	if len(it.NotFound) != 1 || it.NotFound[0] != "Gibtsnichtweg" {
		t.Errorf("not found %v", it.NotFound)
	}
}

func TestDoubledBack(t *testing.T) {
	// 1 km east, then 0.4 km back west the same way
	out := [][2]float64{{8.000, 53.0}, {8.015, 53.0}, {8.009, 53.0}}
	if got := doubledBack([][][2]float64{out}); got < 0.3 || got > 0.5 {
		t.Errorf("out and back: got %v km, want about 0.4", got)
	}
	// a straight line and a loop that does not retrace
	if got := doubledBack([][][2]float64{{{8.0, 53.0}, {8.02, 53.0}}, {{8.0, 53.01}, {8.01, 53.01}, {8.01, 53.02}, {8.0, 53.02}}}); got != 0 {
		t.Errorf("no retrace: got %v", got)
	}
}

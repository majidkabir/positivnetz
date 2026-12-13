package osm

import (
	"strings"
	"testing"
)

const sample = `n1 v1 dV c0 t2020-01-01T00:00:00Z i0 u T x7.0 y51.0
n2 v1 dV c0 t2020-01-01T00:00:00Z i0 u Thighway=motorway_junction,name=Kreuz%20%Oberhausen,ref=3 x7.1 y51.1
n3 v1 dV c0 t2020-01-01T00:00:00Z i0 u T x7.2 y51.2
w10 v1 dV c0 t2020-01-01T00:00:00Z i0 u Thighway=motorway,ref=A%20%2;E%20%34,oneway=yes Nn1,n2,n3
w11 v1 dV c0 t2020-01-01T00:00:00Z i0 u Tbuilding=yes Nn1,n2
n4 T x7.3 y51.3
w12 Thighway=trunk,ref=B%20%1 Nn3,n4
`

func TestRead(t *testing.T) {
	d, err := Read(strings.NewReader(sample))
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Ways) != 2 || d.Ways[1].Ref[0] != "B 1" {
		t.Fatalf("no-metadata way not read: %+v", d.Ways)
	}
	if lat, _, ok := d.Coord(4); !ok || lat != 51.3 {
		t.Errorf("no-metadata node not read")
	}
	if d.Ways[0].Ref[0] != "A 2" || d.Ways[0].Ref[1] != "E 34" || len(d.Ways[0].Nodes) != 3 {
		t.Fatalf("ways = %+v", d.Ways)
	}
	if j := d.Junctions[2]; j.Name != "Kreuz Oberhausen" || j.Ref != "3" {
		t.Errorf("junction = %+v", j)
	}
	if lat, lon, ok := d.Coord(3); !ok || lat != 51.2 || lon != 7.2 {
		t.Errorf("coord = %v %v %v", lat, lon, ok)
	}
	if _, _, ok := d.Coord(99); ok {
		t.Error("missing node found")
	}
}

func TestBoundariesAndFiles(t *testing.T) {
	a := `n1 x10.0 y50.0
n2 x10.1 y50.0
w5 Tboundary=administrative Nn1,n2
w6 Tbuilding=yes Nn1,n2
r9 Tboundary=administrative,admin_level=4,name=Bayern Mw5@outer
`
	b := `n1 x10.0 y50.0
n3 x10.2 y50.0
w7 Thighway=primary,ref=B%20%4 Nn1,n3
`
	d, err := Read(strings.NewReader(a), strings.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if ws := d.Boundaries["Bayern"]; len(ws) != 1 || ws[0] != 5 {
		t.Errorf("boundaries = %v", d.Boundaries)
	}
	if _, ok := d.BoundaryWays[5]; !ok || len(d.BoundaryWays) != 1 {
		t.Errorf("boundary ways = %v", d.BoundaryWays)
	}
	if _, _, ok := d.Coord(3); !ok {
		t.Error("node from second file missing")
	}
	if len(d.Ways) != 1 {
		t.Errorf("ways = %d", len(d.Ways))
	}
}

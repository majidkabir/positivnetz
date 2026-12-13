package match

import (
	"strings"
	"testing"

	"github.com/majidkabir/positivnetz/internal/osm"
)

// A tiny motorway: A 1 from n1 to n4 with a gap (n2-n3 not tagged A 1),
// exit "Kreuz Nord" at n2 and an open end at n4 near the outline edge.
const net = `n1 x7.00 y51.00
n2 Thighway=motorway_junction,name=Kreuz%20%Nord x7.00 y51.10
n3 Thighway=motorway_junction,name=Köln-Ehrenfeld x7.00 y51.11
n4 x7.00 y51.20
w1 Thighway=motorway,ref=A%20%1 Nn1,n2
w2 Thighway=motorway Nn2,n3
w3 Thighway=motorway,ref=A%20%1 Nn3,n4
`

const poly = `test
1
   6.0 50.0
   8.0 50.0
   8.0 51.2
   6.0 51.2
   6.0 50.0
END
END
`

func testIndex(t *testing.T) *Index {
	d, err := osm.Read(strings.NewReader(net))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	ix.Border, err = ReadPoly(strings.NewReader(poly))
	if err != nil {
		t.Fatal(err)
	}
	return ix
}

func TestPlace(t *testing.T) {
	ix := testIndex(t)
	g := ix.RoadGraph("A 1", "motorway")
	s := ParseRow("von AK Nord bis BG Deutschland/Dänemark")[0]
	r := ix.Place(g, "A 1", s)
	if r.Status == "unmatched" {
		t.Fatalf("unmatched: %s", r.Reason)
	}
	if r.Points[0].Node != 2 || r.Points[1].Node != 4 {
		t.Errorf("ends = %d, %d", r.Points[0].Node, r.Points[1].Node)
	}
	if r.OffRefKM < 1 || r.OffRefKM > 1.2 {
		t.Errorf("off-ref km = %v, want ~1.1 (the untagged gap)", r.OffRefKM)
	}
	// fuzzy name: OSM has "Köln-Ehrenfeld", text could say "AS Ehrenfeld" or the reverse
	if js := ix.junctionsOn(g, "Ehrenfeld", "AS"); len(js) != 1 || js[0] != 3 {
		t.Errorf("fuzzy junction = %v", js)
	}
	u := ix.Place(g, "A 1", ParseRow("von AS Nirgendwo bis AK Nord")[0])
	if u.Status != "unmatched" {
		t.Errorf("unknown junction should stay unmatched, got %s", u.Status)
	}
}

func TestOutline(t *testing.T) {
	o, err := ReadPoly(strings.NewReader(poly))
	if err != nil {
		t.Fatal(err)
	}
	if d := o.Distance(51.2, 7.0); d > 1 {
		t.Errorf("on edge: %v", d)
	}
	if d := o.Distance(51.1, 7.0); d < 11000 || d > 11200 {
		t.Errorf("0.1° inside: %v", d)
	}
}

func TestNorm(t *testing.T) {
	for a, b := range map[string]string{
		"AK Frankfurt am Main-Bergen-Enkheim": "Frankfurt-Bergen-Enkheim",
		"AD Hamburg-Süd-West":                 "Dreieck Hamburg-Südwest",
		"AS MG-Wanlo":                         "Mönchengladbach-Wanlo",
	} {
		if norm(a) != norm(b) {
			t.Errorf("norm(%q)=%q, norm(%q)=%q", a, norm(a), b, norm(b))
		}
	}
}

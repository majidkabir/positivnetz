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

// A 2 with a 3.5 t bridge (w2). In the second network a parallel
// carriageway (w4) avoids it, so the limit is not reported.
const bridge = `n1 x7.00 y51.00
n2 Thighway=motorway_junction,name=West x7.00 y51.05
n3 x7.00 y51.06
n4 Thighway=motorway_junction,name=Ost x7.00 y51.10
w1 Thighway=motorway,ref=A%20%2 Nn1,n2
w2 Thighway=motorway,ref=A%20%2,maxweight=3.5 Nn2,n3
w3 Thighway=motorway,ref=A%20%2 Nn3,n4
`

func place(t *testing.T, opl string) Result {
	t.Helper()
	d, err := osm.Read(strings.NewReader(opl))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	g := ix.RoadGraph("A 2", "motorway")
	return ix.Place(g, "A 2", ParseRow("von AS West bis AS Ost")[0])
}

func TestRestrictions(t *testing.T) {
	r := place(t, bridge)
	if len(r.Restrictions) != 1 || r.Restrictions[0].Kind != "maxweight" || r.Restrictions[0].Value != 3.5 {
		t.Fatalf("restrictions = %+v", r.Restrictions)
	}
	r = place(t, bridge+"n5 x7.001 y51.055\nw4 Thighway=motorway,ref=A%20%2 Nn2,n5,n3\n")
	if len(r.Restrictions) != 0 {
		t.Errorf("avoidable limit reported: %+v", r.Restrictions)
	}
}

func TestDetourNotDrawn(t *testing.T) {
	// the only link between West and Ost is a long way without the number
	opl := `n1 Thighway=motorway_junction,name=West x7.00 y51.00
n2 x7.00 y51.001
n3 x7.30 y51.05
n4 x7.00 y51.019
n5 Thighway=motorway_junction,name=Ost x7.00 y51.02
w1 Thighway=motorway,ref=A%20%2 Nn1,n2
w2 Thighway=motorway,ref=A%20%9 Nn2,n3,n4
w3 Thighway=motorway,ref=A%20%2 Nn4,n5
`
	r := place(t, opl)
	if r.Status != "unmatched" || r.Path != nil || !strings.Contains(r.Reason, "not drawn") {
		t.Errorf("status=%s reason=%q", r.Status, r.Reason)
	}
}

func TestInterchanges(t *testing.T) {
	opl := `n1 Thighway=motorway_junction,name=West x7.00 y51.00
n2 Thighway=motorway_junction,name=Kreuz%20%Mitte x7.00 y51.05
n3 Thighway=motorway_junction,name=Ost x7.00 y51.10
w1 Thighway=motorway,ref=A%20%3 Nn1,n2,n3
`
	d, _ := osm.Read(strings.NewReader(opl))
	ix := NewIndex(d)
	r := ix.Place(ix.RoadGraph("A 3", "motorway"), "A 3", ParseRow("von AS West bis AS Ost")[0])
	if len(r.Interchanges) != 1 || r.Interchanges[0].Key != NormName("AK Mitte") {
		t.Errorf("interchanges = %+v", r.Interchanges)
	}
}

// A new exit with no junction node yet: only its slip road is signed.
func TestSignedExit(t *testing.T) {
	const n = `n1 x7.00 y51.00
n2 Thighway=motorway_junction,name=Kreuz%20%Mitte x7.00 y51.05
n3 x7.00 y51.10
n4 x7.00 y51.15
n5 x7.01 y51.10
w1 Thighway=motorway,ref=A%20%1 Nn1,n2,n3,n4
w2 Thighway=motorway_link,destination=Neustadt-Nord;B%20%95 Nn3,n5
`
	d, err := osm.Read(strings.NewReader(n))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	g := ix.RoadGraph("A 1", "motorway")
	r := ix.Place(g, "A 1", ParseRow("von AK Mitte bis AS Neustadt-Nord")[0])
	if r.Status == "unmatched" || r.Points[1].Node != 3 || r.Points[1].Method != "exit-sign" {
		t.Fatalf("got %s %s, end %+v", r.Status, r.Reason, r.Points[1])
	}
	if u := ix.Place(g, "A 1", ParseRow("von AK Mitte bis AS Neustadt-Süd")[0]); u.Status != "unmatched" {
		t.Errorf("other name matched: %s", u.Status)
	}
}

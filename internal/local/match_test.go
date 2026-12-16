package local

import (
	"strings"
	"testing"

	"github.com/majidkabir/positivnetz/internal/osm"
)

// A 1 exit "Nordstadt" (n1) - link - Hafenstraße (n2-n3) - Kaistraße (n3-n4),
// a parallel unnamed service road n2-n5-n4, and Kaistraße 5 near n4.
const town = `n1 Thighway=motorway_junction,name=Nordstadt x8.000 y53.000
n2 x8.002 y53.000
n3 x8.004 y53.000
n4 x8.004 y53.002
n5 x8.003 y53.001
n6 Taddr:street=Kaistraße,addr:housenumber=5,addr:postcode=12345 x8.0041 y53.0021
n10 x7.99 y52.99
n11 x8.02 y52.99
n12 x8.02 y53.01
w1 Thighway=motorway_link Nn1,n2
w2 Thighway=secondary,name=Hafenstraße Nn2,n3
w3 Thighway=residential,name=Kaistraße Nn3,n4
w4 Thighway=service Nn2,n5,n4
w9 Tboundary=postal_code Nn10,n11,n12,n10
r1 Tboundary=postal_code,postal_code=12345 Mw9@outer
`

func TestPlaceRoute(t *testing.T) {
	d, err := osm.Read(strings.NewReader(town))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	rt := ParseRow("Gemeindestraße", "", "von A 1 (AS Nordstadt) über Hafenstraße bis Kaistraße 5, 12345 Hafenstadt")[0]
	res := ix.Place(rt, ix.Bounds())
	if res.Status != "matched" {
		t.Fatalf("status %s: %s %+v", res.Status, res.Reason, res.Elements)
	}
	// the route follows the named streets, not the shorter service road
	l := res.Lines[0]
	if len(l) != 4 || l[2] != [2]float64{8.004, 53.000} {
		t.Errorf("path = %v", l)
	}
	if res.Elements[len(res.Elements)-1].Found != "address" {
		t.Errorf("house number not used: %+v", res.Elements)
	}
	whole := ix.Place(ParseRow("Kaistraße", "", "12345 Hafenstadt")[0], ix.Bounds())
	if whole.Status != "matched" || len(whole.Lines) != 1 {
		t.Errorf("whole street: %+v", whole)
	}
	miss := ix.Place(ParseRow("", "", "von Gibtsnichtweg bis Auchnichtstraße, 12345 Hafenstadt")[0], ix.Bounds())
	if miss.Status != "unmatched" {
		t.Errorf("unknown streets placed: %+v", miss)
	}
}

func TestPlaceStop(t *testing.T) {
	opl := town + `n20 Thighway=rest_area,name=Rastplatz%20%Fuchsberg%20%Nord x8.01 y53.0
n21 Thighway=motorway_junction,name=Südstadt x8.02 y53.0
n22 Taddr:street=Am%20%Hof,addr:housenumber=3,addr:postcode=12345 x8.005 y53.003
`
	d, err := osm.Read(strings.NewReader(opl))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	if s := ix.PlaceStop("Autohof Hafen (Am Hof 3, 12345 Hafenstadt)", "AS Nordstadt", "A 1/L 5"); s.Method != "address" || s.Lat != 53.003 {
		t.Errorf("address stop: %+v", s)
	}
	if s := ix.PlaceStop("Tankstelle mit Raststätte Fuchsberg", "zwischen AS Nordstadt und AS Südstadt", "A 1"); s.Method != "osm-name" {
		t.Errorf("named rest area: %+v", s)
	}
	if s := ix.PlaceStop("Rastanlage Km 12,3", "zwischen AS Nordstadt und AS Südstadt", "A 1"); s.Method != "between-exits" || s.Status != "approx" {
		t.Errorf("between exits: %+v", s)
	}
	if s := ix.PlaceStop("Autohof X", "AS Gibtsnicht", "A 1"); s.Status != "unmatched" {
		t.Errorf("unknown stop placed: %+v", s)
	}
}

func TestPreferAlongRoad(t *testing.T) {
	// B 64 runs east; K 9 leaves it at n2 and meets K 3 at n4; B 64 also
	// reaches K 3 (n5-n4) on a shorter way. "K 9 von B 64 bis K 3" must
	// follow K 9.
	opl := `n1 x8.00 y51.00
n2 x8.01 y51.00
n3 x8.02 y51.01
n4 x8.03 y51.00
n5 x8.025 y51.00
n9 x8.03 y51.02
w1 Thighway=primary,ref=B%20%64 Nn1,n2,n5,n4
w2 Thighway=tertiary,ref=K%20%9,name=Am%20%Postdamm Nn2,n3,n4
w3 Thighway=tertiary,ref=K%20%3 Nn4,n9
`
	d, _ := osm.Read(strings.NewReader(opl))
	ix := NewIndex(d)
	res := ix.Place(ParseRow("K 9", "", "K 9 (Am Postdamm) von B 64 bis Abzweig K 3")[0], ix.Bounds())
	if res.Status != "matched" || len(res.Lines) != 1 || len(res.Lines[0]) != 3 || res.Lines[0][1] != [2]float64{8.02, 51.01} {
		t.Errorf("route = %+v %v", res.Lines, res.Reason)
	}
}

// A row whose named street is a short stub while the route needs a long
// unnamed road is not drawn: the line would be mostly a guess.
func TestMostlyUnnamedNotDrawn(t *testing.T) {
	const opl = `n1 Thighway=motorway_junction,name=Weststadt x8.000 y53.000
n2 x8.000 y53.030
n3 x8.001 y53.030
n4 Taddr:street=Ziegelweg,addr:housenumber=1,addr:postcode=12345 x8.0011 y53.0301
n10 x7.99 y52.99
n11 x8.02 y52.99
n12 x8.02 y53.04
w1 Thighway=unclassified Nn1,n2
w2 Thighway=residential,name=Ziegelweg Nn2,n3
w9 Tboundary=postal_code Nn10,n11,n12,n10
r1 Tboundary=postal_code,postal_code=12345 Mw9@outer
`
	d, err := osm.Read(strings.NewReader(opl))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	res := ix.Place(ParseRow("", "", "von A 1 (AS Weststadt) bis Ziegelweg 1, 12345 Ziegelhausen")[0], ix.Bounds())
	if res.Status != "unmatched" || res.Lines != nil || !strings.Contains(res.Reason, "not drawn") {
		t.Errorf("got %s %q", res.Status, res.Reason)
	}
}

// A new exit with no junction node: found from the slip road's sign. A
// street spelled one letter off is found, and the section is approx.
func TestSignedExitAndSpelling(t *testing.T) {
	const opl = `n1 x8.000 y53.000
n2 x8.002 y53.000
n3 x8.004 y53.000
n4 x8.004 y53.002
n10 x7.99 y52.99
n11 x8.02 y52.99
n12 x8.02 y53.01
w1 Thighway=trunk_link,destination=Neustadt-Nord Nn1,n2
w2 Thighway=residential,name=Otto-Lilienthal-Straße Nn2,n3,n4
w9 Tboundary=postal_code Nn10,n11,n12,n10
r1 Tboundary=postal_code,postal_code=12345 Mw9@outer
`
	d, err := osm.Read(strings.NewReader(opl))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	res := ix.Place(ParseRow("", "", "von A 1 (AS Neustadt-Nord) bis Otto-Lillienthal-Straße, 12345 Neustadt")[0], ix.Bounds())
	if res.Status != "approx" || res.Elements[0].Found != "junction" || !strings.Contains(res.Elements[1].Note, "Otto-Lilienthal-Straße") {
		t.Errorf("got %s %q %+v", res.Status, res.Reason, res.Elements)
	}
	if !within1([]rune("abcd"), []rune("abxd")) || within1([]rune("abcd"), []rune("axyd")) || !within1([]rune("abc"), []rune("abxc")) {
		t.Error("within1")
	}
}

// No postcode: the search stays near the exit the row starts at, so an
// address of the same name 100 km away is not used.
func TestNoPostcodeStaysNearExit(t *testing.T) {
	const opl = `n1 Thighway=motorway_junction,name=Kiel-Mitte x10.000 y54.000
n2 x10.010 y54.000
n3 x10.020 y54.000
n4 Taddr:street=Gutenbergstraße,addr:housenumber=43 x10.0201 y54.0001
n5 x10.000 y53.000
n6 x10.010 y53.000
n7 Taddr:street=Gutenbergstraße,addr:housenumber=43 x10.0101 y53.0001
w1 Thighway=primary Nn1,n2
w2 Thighway=residential,name=Gutenbergstraße Nn2,n3
w3 Thighway=residential,name=Gutenbergstraße Nn5,n6
w4 Thighway=primary Nn2,n5
`
	d, err := osm.Read(strings.NewReader(opl))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	res := ix.Place(ParseRow("", "", "von A 215 (AS Kiel-Mitte) bis Gutenbergstraße 43")[0], ix.Bounds())
	if res.Status == "unmatched" || res.KM > 5 {
		t.Errorf("got %s %v km %q", res.Status, res.KM, res.Reason)
	}
	same := ix.Place(ParseRow("", "", "von Gutenbergstraße bis Gutenbergstraße 43")[0], ix.Bounds())
	if same.Status != "unmatched" && same.KM == 0 {
		t.Errorf("zero-length section counted as placed: %+v", same)
	}
}

// "Krieger Straße bis Abzweig Waldstraße": only the end is given. A street
// that stops at the junction is drawn from its far end.
func TestOneEnded(t *testing.T) {
	const opl = `n1 x8.000 y53.000
n2 x8.005 y53.000
n3 x8.010 y53.000
n4 x8.010 y53.005
n5 x8.010 y52.995
n6 x8.015 y53.000
n10 x7.99 y52.99
n11 x8.02 y52.99
n12 x8.02 y53.01
w1 Thighway=residential,name=Krieger%20%Straße Nn1,n2,n3
w2 Thighway=residential,name=Waldstraße Nn4,n3,n5
w3 Thighway=residential,name=Ringstraße Nn2,n6
w9 Tboundary=postal_code Nn10,n11,n12,n10
r1 Tboundary=postal_code,postal_code=12345 Mw9@outer
`
	d, err := osm.Read(strings.NewReader(opl))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	res := ix.Place(ParseRow("Gemeindestraße", "", "Krieger Straße bis Abzweig Waldstraße, 12345 Köln")[0], ix.Bounds())
	if res.Status != "approx" || res.KM < 0.6 || res.KM > 0.7 || !strings.Contains(res.Reason, "far end") {
		t.Errorf("one-ended: %s %v %q", res.Status, res.KM, res.Reason)
	}
	// Krieger Straße goes on past Ringstraße: the start is not known
	res = ix.Place(ParseRow("Gemeindestraße", "", "Krieger Straße bis Abzweig Ringstraße, 12345 Köln")[0], ix.Bounds())
	if res.Status != "unmatched" {
		t.Errorf("ambiguous end drawn: %s %v %q", res.Status, res.KM, res.Reason)
	}
}

// An exit named with its motorway is found even 30 km from the postcode.
func TestFarExitWithMotorway(t *testing.T) {
	const opl = `n1 Thighway=motorway_junction,name=Zierenberg x8.000 y53.300
n2 x8.000 y53.010
n3 x8.004 y53.000
n10 x7.99 y52.99
n11 x8.02 y52.99
n12 x8.02 y53.01
w1 Thighway=primary,ref=B%20%251 Nn1,n2
w2 Thighway=residential,name=Raiffeisenstraße Nn2,n3
w9 Tboundary=postal_code Nn10,n11,n12,n10
r1 Tboundary=postal_code,postal_code=12345 Mw9@outer
`
	d, err := osm.Read(strings.NewReader(opl))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	res := ix.Place(ParseRow("B 251", "", "von AS Zierenberg (A 44) über B 251 bis Abzweig Raiffeisenstraße, 12345 Korbach")[0], ix.Bounds())
	if res.Status == "unmatched" || res.Elements[0].Found != "junction" || res.KM < 30 {
		t.Errorf("got %s %v %q %+v", res.Status, res.KM, res.Reason, res.Elements)
	}
}

// "Krieger Straße bis Abzweig Ringstraße" where Krieger Straße goes on both
// ways: the start is where it meets the placed network (here at n1).
func TestStartAtNetwork(t *testing.T) {
	const opl = `n1 x8.000 y53.000
n2 x8.005 y53.000
n3 x8.010 y53.000
n6 x8.005 y53.005
n10 x7.99 y52.99
n11 x8.02 y52.99
n12 x8.02 y53.01
w1 Thighway=residential,name=Krieger%20%Straße Nn1,n2,n3
w3 Thighway=residential,name=Ringstraße Nn2,n6
w9 Tboundary=postal_code Nn10,n11,n12,n10
r1 Tboundary=postal_code,postal_code=12345 Mw9@outer
`
	d, err := osm.Read(strings.NewReader(opl))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	rt := ParseRow("Gemeindestraße", "", "Krieger Straße bis Abzweig Ringstraße, 12345 Köln")[0]
	if res := ix.Place(rt, ix.Bounds()); res.Status != "unmatched" {
		t.Fatalf("without network: %s", res.Status)
	}
	ix.AddNet([][][2]float64{{{8.000, 53.000}, {7.990, 53.000}}})
	res := ix.Place(rt, ix.Bounds())
	if res.Status != "approx" || res.KM < 0.3 || res.KM > 0.4 || !strings.Contains(res.Reason, "next placed") {
		t.Errorf("with network: %s %v %q", res.Status, res.KM, res.Reason)
	}
	// both directions reach the network: still unknown
	ix.AddNet([][][2]float64{{{8.010, 53.000}, {8.020, 53.000}}})
	if res := ix.Place(rt, ix.Bounds()); res.Status != "unmatched" {
		t.Errorf("ambiguous: %s", res.Status)
	}
	// the row before in the table ended at n3: that decides it
	ix.Hint = map[[2]int64]bool{NetKey(8.010, 53.000): true}
	if res := ix.Place(rt, ix.Bounds()); res.Status != "approx" || res.KM < 0.3 || res.KM > 0.4 {
		t.Errorf("with hint: %s %v", res.Status, res.KM)
	}
}

// "Dieselstraße von Kreisverkehr L 74/Dieselstraße bis Dieselstraße 35": the
// start is where L 74 meets Dieselstraße.
func TestStartNotWholeStreet(t *testing.T) {
	const opl = `n1 x8.000 y53.000
n2 x8.005 y53.000
n3 x8.010 y53.000
n4 x8.005 y52.995
n6 Taddr:street=Dieselstraße,addr:housenumber=35,addr:postcode=12345 x8.0101 y53.0001
n10 x7.99 y52.99
n11 x8.02 y52.99
n12 x8.02 y53.01
w1 Thighway=residential,name=Dieselstraße Nn1,n2,n3
w2 Thighway=secondary,ref=L%20%74 Nn4,n2
w9 Tboundary=postal_code Nn10,n11,n12,n10
r1 Tboundary=postal_code,postal_code=12345 Mw9@outer
`
	d, err := osm.Read(strings.NewReader(opl))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	res := ix.Place(ParseRow("Dieselstraße", "", "Dieselstraße von Kreisverkehr L 74/Dieselstraße bis Dieselstraße 35, 12345 Wülfrath")[0], ix.Bounds())
	if res.Status == "unmatched" || res.KM < 0.3 || res.KM > 0.4 {
		t.Errorf("got %s %v %q", res.Status, res.KM, res.Reason)
	}
}

func TestFallbacks(t *testing.T) {
	const opl = `n1 Thighway=motorway_junction,name=Heinsberg x8.000 y53.000
n2 x8.000 y53.010
n3 x8.000 y53.300
n4 x8.004 y53.300
n5 Tplace=town,name=Lehrte x8.002 y53.300
n6 x8.100 y53.000
n10 x7.99 y52.99
n11 x8.02 y52.99
n12 x8.02 y53.01
w1 Thighway=primary,ref=B%20%56 Nn1,n2,n3
w2 Thighway=residential,name=Gewerbestraße Nn3,n4
w3 Thighway=secondary,name=Hauptstraße,bridge:name=Moorfleeter%20%Brücke Nn1,n6
w9 Tboundary=postal_code Nn10,n11,n12,n10
r1 Tboundary=postal_code,postal_code=12345 Mw9@outer
`
	d, err := osm.Read(strings.NewReader(opl))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	// wrong postcode: placed by the town, approx
	res := ix.Place(ParseRow("", "", "von B 56 bis Gewerbestraße, 12345 Lehrte")[0], ix.Bounds())
	if res.Status != "approx" || !strings.Contains(res.Reason, "postcode") {
		t.Errorf("postcode fallback: %s %q", res.Status, res.Reason)
	}
	// exit one letter off, approx with the OSM spelling
	res = ix.Place(ParseRow("", "", "von A 46 AS Heinberg bis Gewerbestraße, 12345 Lehrte")[0], ix.Bounds())
	if res.Elements[0].Found != "junction" || !strings.Contains(res.Elements[0].Note, "Heinsberg") {
		t.Errorf("fuzzy exit: %+v", res.Elements[0])
	}
	// bridge name
	if ws := ix.waysNamed("Moorfleeter Brücke", emptyBox()); len(ws) != 1 {
		t.Errorf("bridge name: %v", ws)
	}
}

// "von A 9 (AS Münchberg-Nord) über St 2194 bis August-Horch-Straße 2, 95213
// Münchberg": the St 2194 runs from the exit, outside the postcode area.
func TestRefOutsidePostcode(t *testing.T) {
	const opl = `n1 Thighway=motorway_junction,name=Münchberg-Nord x8.000 y53.100
n2 x8.000 y53.030
n3 x8.000 y53.000
n4 x8.004 y53.000
n5 x8.020 y53.100
n6 x8.020 y53.000
n7 Taddr:street=August-Horch-Straße,addr:housenumber=2,addr:postcode=12345 x8.0041 y53.0001
n10 x7.99 y52.99
n11 x8.02 y52.99
n12 x8.02 y53.01
w1 Thighway=secondary,ref=St%20%2194 Nn1,n2
w4 Thighway=secondary,ref=St%20%2194 Nn2,n3
w2 Thighway=residential,name=August-Horch-Straße Nn3,n4
w3 Thighway=unclassified Nn1,n5,n6,n4
w9 Tboundary=postal_code Nn10,n11,n12,n10
r1 Tboundary=postal_code,postal_code=12345 Mw9@outer
`
	d, err := osm.Read(strings.NewReader(opl))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	res := ix.Place(ParseRow("", "", "von A 9 (AS Münchberg-Nord) über St 2194 bis August-Horch-Straße 2, 12345 Münchberg")[0], ix.Bounds())
	if res.Status != "matched" || strings.Contains(res.Reason, "named roads") {
		t.Errorf("got %s %v %q", res.Status, res.KM, res.Reason)
	}
}

// Without a postcode, a town name that is two places is not used to set the
// search area; the exit decides it.
func TestAmbiguousTownNoPostcode(t *testing.T) {
	const opl = `n1 Thighway=motorway_junction,name=Hainichen x8.000 y53.000
n2 x8.010 y53.000
n3 x8.020 y53.000
n4 Tplace=town,name=Hainichen x8.015 y53.001
n5 Tplace=village,name=Hainichen x8.500 y52.800
n6 x8.500 y52.800
n7 x8.510 y52.800
w1 Thighway=primary,ref=B%20%169 Nn1,n2,n3
w2 Thighway=residential,name=Frankenberger%20%Straße Nn3,n2
w3 Thighway=residential,name=Frankenberger%20%Straße Nn6,n7
`
	d, err := osm.Read(strings.NewReader(opl))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	res := ix.Place(ParseRow("", "", "von A 4 (AS Hainichen) über B 169 bis Frankenberger Straße, Hainichen")[0], ix.Bounds())
	if res.Status == "unmatched" || res.KM > 3 {
		t.Errorf("got %s %v %q", res.Status, res.KM, res.Reason)
	}
}

func TestWholeIsPoint(t *testing.T) {
	const opl = `n1 Thighway=motorway_junction,name=Paderborn-Zentrum x8.000 y53.000
n2 x8.010 y53.000
w1 Thighway=motorway_link Nn1,n2
`
	d, err := osm.Read(strings.NewReader(opl))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	res := ix.Place(ParseRow("", "", "B 64 an Auffahrt A 33 AS Paderborn-Zentrum")[0], ix.Bounds())
	if res.Status == "matched" && len(res.Lines) == 0 {
		t.Errorf("placed with nothing to draw: %+v", res)
	}
}

func TestChainLines(t *testing.T) {
	a := [][2]float64{{0, 0}, {1, 0}}
	b := [][2]float64{{2, 0}, {1, 0}} // reversed
	c := [][2]float64{{2, 0}, {3, 0}}
	d := [][2]float64{{9, 9}, {9, 8}}
	got := chainLines([][][2]float64{a, c, b, d})
	if len(got) != 2 || len(got[0]) != 4 || got[0][0] != [2]float64{0, 0} || got[0][3] != [2]float64{3, 0} {
		t.Errorf("got %v", got)
	}
}

// A Land border 20 km outside the postcode area, reached along the road
// named before it; and the national border.
func TestBorderOutsideArea(t *testing.T) {
	const opl = `n1 Thighway=motorway_junction,name=Bad%20%Eilsen x8.000 y53.000
n2 x8.000 y53.010
n3 x8.000 y53.200
n4 x8.000 y53.210
n10 x7.99 y52.99
n11 x8.02 y52.99
n12 x8.02 y53.01
n20 x7.900 y53.200
n21 x8.100 y53.200
w1 Thighway=primary,ref=B%20%65 Nn1,n2
w2 Thighway=primary,ref=B%20%65 Nn2,n3,n4
w5 Tboundary=administrative Nn20,n3,n21
w9 Tboundary=postal_code Nn10,n11,n12,n10
r1 Tboundary=postal_code,postal_code=12345 Mw9@outer
r2 Tboundary=administrative,admin_level=4,name=Niedersachsen Mw5@outer
r3 Tboundary=administrative,admin_level=4,name=Nordrhein-Westfalen Mw5@outer
r4 Tboundary=administrative,admin_level=2,name=Deutschland Mw5@outer
`
	d, err := osm.Read(strings.NewReader(opl))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	ix.Land = "Niedersachsen"
	res := ix.Place(ParseRow("", "", "von A 2 (AS Bad Eilsen) über B 65 bis LG Niedersachsen/Nordrhein-Westfalen, 12345 Bückeburg")[0], ix.Bounds())
	if res.Status == "unmatched" || res.KM < 20 || res.Elements[2].Found != "border" {
		t.Errorf("land border: %s %v %q %+v", res.Status, res.KM, res.Reason, res.Elements)
	}
	res = ix.Place(ParseRow("", "", "von A 2 (AS Bad Eilsen) über B 65 bis BG Deutschland/Niederlande, 12345 Bückeburg")[0], ix.Bounds())
	if res.Status == "unmatched" || res.KM < 20 {
		t.Errorf("national border: %s %v %q %+v", res.Status, res.KM, res.Reason, res.Elements)
	}
}

func TestCityCodeExit(t *testing.T) {
	const opl = `n1 Thighway=motorway_junction,name=Düsseldorf-Flughafen x8.000 y53.000
n2 x8.010 y53.000
w1 Thighway=residential,name=Kieshecker%20%Weg Nn1,n2
`
	d, err := osm.Read(strings.NewReader(opl))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	if ns := ix.junction(Element{Junction: "D-Flughafen"}, emptyBox()); len(ns) != 1 {
		t.Errorf("got %v", ns)
	}
}

// "Merianstraße von Edsel-Ford-Straße bis Industriestraße": the line stays on
// Merianstraße even if another street is shorter.
func TestStayOnNamedStreet(t *testing.T) {
	const opl = `n1 x8.000 y53.000
n2 x8.005 y53.004
n3 x8.010 y53.000
n4 x7.995 y53.000
n5 x8.015 y53.000
n10 x7.99 y52.99
n11 x8.02 y52.99
n12 x8.02 y53.01
w1 Thighway=residential,name=Edsel-Ford-Straße Nn4,n1
w2 Thighway=residential,name=Merianstraße Nn1,n2,n3
w3 Thighway=residential,name=Robert-Bosch-Straße Nn1,n3
w4 Thighway=residential,name=Industriestraße Nn3,n5
w9 Tboundary=postal_code Nn10,n11,n12,n10
r1 Tboundary=postal_code,postal_code=12345 Mw9@outer
`
	d, err := osm.Read(strings.NewReader(opl))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	res := ix.Place(ParseRow("Gemeindestraße", "", "Merianstraße, von Edsel-Ford-Straße bis Industriestraße, 12345 Köln")[0], ix.Bounds())
	if res.Status != "matched" || res.KM < 0.9 {
		t.Errorf("got %s %v %q", res.Status, res.KM, res.Reason)
	}
}

// "Dieselstraße von Borsigstraße bis Ausbauende": Dieselstraße from
// Borsigstraße to its end, not Borsigstraße.
func TestToEndOfStreet(t *testing.T) {
	const opl = `n1 x8.000 y53.000
n2 x8.005 y53.000
n3 x8.010 y53.000
n4 x8.000 y52.995
n5 x8.000 y53.005
n10 x7.99 y52.99
n11 x8.02 y52.99
n12 x8.02 y53.01
w1 Thighway=residential,name=Borsigstraße Nn4,n1,n5
w2 Thighway=residential,name=Dieselstraße Nn1,n2,n3
w9 Tboundary=postal_code Nn10,n11,n12,n10
r1 Tboundary=postal_code,postal_code=12345 Mw9@outer
`
	d, err := osm.Read(strings.NewReader(opl))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	rt := ParseRow("Gemeindestraße", "", "Dieselstraße von Borsigstraße bis Ausbauende, 12345 Steinhagen")[0]
	res := ix.Place(rt, ix.Bounds())
	if res.Status == "unmatched" || res.KM < 0.6 || res.KM > 0.7 || len(res.Lines) == 0 || res.Lines[0][0][0] != 8.0 {
		t.Errorf("got %s %v %q %v", res.Status, res.KM, res.Reason, res.Lines)
	}
}

func TestPlaceOverride(t *testing.T) {
	const opl = `n1 x8.000 y53.000
n2 x8.010 y53.000
n3 x8.010 y53.010
n4 x8.000 y53.010
w1 Thighway=primary,ref=B%20%1 Nn1,n2,n3
w2 Thighway=residential,name=Werkstraße Nn1,n4,n3
`
	d, err := osm.Read(strings.NewReader(opl))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	o := Override{ID: "x", Points: []Waypoint{{53.0001, 8.0001, "start"}, {53.0101, 8.0101, "Tor 2"}}, Roads: []string{"Werkstraße"}, Sources: []string{"https://example.org"}}
	res := ix.PlaceOverride(o)
	if res.Status != "matched" || res.KM < 1.7 || res.KM > 1.9 || len(res.Sources) != 1 {
		t.Errorf("got %s %v %q", res.Status, res.KM, res.Reason)
	}
	// along B 1 when that is the named road
	o.Roads = []string{"B 1"}
	if res := ix.PlaceOverride(o); res.Status != "matched" {
		t.Errorf("B 1: %s %q", res.Status, res.Reason)
	}
	// two separate pieces stay two lines, with no link between them
	o = Override{ID: "y", Roads: []string{"B 1", "Werkstraße"}, Points: []Waypoint{
		{53.0001, 8.0001, "a"}, {53.0001, 8.0101, "b"}, {53.0101, 8.0001, "c"}, {53.0101, 8.0101, "d"}},
		Parts: [][2]int{{0, 1}, {2, 3}}}
	res = ix.PlaceOverride(o)
	if res.Status != "matched" || len(res.Lines) != 2 || res.KM < 1.3 || res.KM > 1.5 {
		t.Errorf("parts: %s %v %d lines %q", res.Status, res.KM, len(res.Lines), res.Reason)
	}
	o.Parts = [][2]int{{0, 5}}
	if res := ix.PlaceOverride(o); res.Status != "unmatched" {
		t.Errorf("bad piece placed: %s", res.Status)
	}
}

func TestPlaceOverrideSnap(t *testing.T) {
	// a point read off a map 300 m beside a named road still lands on it;
	// a point 300 m from any unnamed road does not
	const opl = `n1 x8.000 y53.000
n2 x8.000 y53.005
n3 x8.000 y53.010
n4 x8.020 y53.000
n5 x8.020 y53.010
w1 Thighway=secondary,ref=L%20%1 Nn1,n2,n3
w2 Thighway=service Nn4,n5
`
	d, err := osm.Read(strings.NewReader(opl))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	o := Override{ID: "x", Roads: []string{"L 1"}, Points: []Waypoint{{53.0, 8.0, "start"}, {53.005, 8.0044, "L 1, 300 m off"}, {53.01, 8.0, "end"}}}
	res := ix.PlaceOverride(o)
	if res.Status != "approx" || res.KM < 1.0 || res.KM > 1.2 {
		t.Errorf("named 300 m: %s %v %q", res.Status, res.KM, res.Reason)
	}
	o = Override{ID: "y", Points: []Waypoint{{53.0, 8.0244, "300 m off"}, {53.01, 8.02, "end"}}}
	if res := ix.PlaceOverride(o); res.Status != "unmatched" {
		t.Errorf("unnamed 300 m placed: %s", res.Status)
	}
	// a short arc through a roundabout is still drawn
	o = Override{ID: "z", Roads: []string{"L 1"}, Points: []Waypoint{{53.0, 8.0, "a"}, {53.005, 8.0, "b"}}}
	if res := ix.PlaceOverride(o); res.Status != "matched" {
		t.Errorf("short: %s %q", res.Status, res.Reason)
	}
}

func TestPlaceOverrideDualCarriageway(t *testing.T) {
	// two carriageways of A 9, 40 m apart, joined only by ramps at the ends;
	// the middle point lies on the other carriageway: the line must not
	// cross over through the ramps
	const opl = `n1 x8.000 y53.0000
n2 x8.010 y53.0000
n3 x8.020 y53.0000
n4 x8.000 y53.0004
n5 x8.010 y53.0004
n6 x8.020 y53.0004
n7 x7.995 y53.0002
n8 x8.025 y53.0002
w1 Thighway=motorway,ref=A%20%9,oneway=yes Nn1,n2,n3
w2 Thighway=motorway,ref=A%20%9,oneway=yes Nn6,n5,n4
w3 Thighway=motorway_link Nn7,n1
w4 Thighway=motorway_link Nn4,n7
w5 Thighway=motorway_link Nn3,n8
w6 Thighway=motorway_link Nn8,n6
`
	d, err := osm.Read(strings.NewReader(opl))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	o := Override{ID: "x", Roads: []string{"A 9"}, Points: []Waypoint{{53.0, 8.0, "start"}, {53.0004, 8.010, "other side"}, {53.0, 8.020, "end"}}}
	res := ix.PlaceOverride(o)
	if res.Status != "matched" || res.KM < 1.3 || res.KM > 1.4 {
		t.Errorf("got %s %v km %q", res.Status, res.KM, res.Reason)
	}
}

func TestPlaceOverrideGapInsteadOfDetour(t *testing.T) {
	// A 7 is cut between n2 and n3 (bridge closed in OSM: no way there);
	// the only link is a long unnamed loop: draw two pieces, not the loop
	const opl = `n1 x8.000 y53.000
n2 x8.010 y53.000
n3 x8.012 y53.000
n4 x8.022 y53.000
n5 x8.010 y53.020
n6 x8.012 y53.020
w1 Thighway=motorway,ref=A%20%7 Nn1,n2
w2 Thighway=motorway,ref=A%20%7 Nn3,n4
w3 Thighway=secondary Nn2,n5,n6,n3
`
	d, err := osm.Read(strings.NewReader(opl))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	o := Override{ID: "x", Roads: []string{"A 7"}, Points: []Waypoint{{53.0, 8.0, "start"}, {53.0, 8.010, "before"}, {53.0, 8.012, "after"}, {53.0, 8.022, "end"}}}
	res := ix.PlaceOverride(o)
	if res.Status != "approx" || len(res.Lines) != 2 || res.KM > 1.5 || !strings.Contains(res.Reason, "left a gap") {
		t.Errorf("got %s %v km, %d lines, %q", res.Status, res.KM, len(res.Lines), res.Reason)
	}
}

func TestPlaceOverrideKeepsNamedArms(t *testing.T) {
	// one chain of research points visits two named arms of an estate,
	// out and back each: both arms are part of the section and stay
	const opl = `n1 x10.000 y51.000
n2 x10.005 y51.000
n3 x10.010 y51.000
n4 x10.005 y51.004
n5 x10.010 y51.004
w1 Thighway=residential,name=Ringstraße Nn1,n2,n3
w2 Thighway=residential,name=Am%20%Burgsteig Nn2,n4
w3 Thighway=residential,name=Weg%20%B Nn3,n5
`
	d, err := osm.Read(strings.NewReader(opl))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	o := Override{ID: "x", Roads: []string{"Ringstraße", "Am Burgsteig", "Weg B"},
		Points: []Waypoint{{51.0, 10.0, "start"}, {51.004, 10.005, "Am Burgsteig end"}, {51.0, 10.010, "Ringstraße"}, {51.004, 10.010, "Weg B end"}}}
	res := ix.PlaceOverride(o)
	// Ringstraße 0.7 km, Am Burgsteig 0.45 km out and back, Weg B 0.45 km
	if res.KM < 1.9 || res.KM > 2.2 {
		t.Errorf("got %v km %q: the named arm was cut", res.KM, res.Reason)
	}
}

func TestPlaceOverridePastTheTurn(t *testing.T) {
	// Leipziger Straße runs south; the line turns east into Planstraße at n2.
	// A research point on Leipziger Straße 400 m past the turn must not
	// leave a stub along Leipziger Straße and back.
	const opl = `n1 x12.5000 y51.1400
n2 x12.5000 y51.1350
n3 x12.5000 y51.1314
n4 x12.5050 y51.1350
w1 Thighway=primary,name=Leipziger%20%Straße Nn1,n2,n3
w2 Thighway=residential,name=Planstraße Nn2,n4
`
	d, err := osm.Read(strings.NewReader(opl))
	if err != nil {
		t.Fatal(err)
	}
	ix := NewIndex(d)
	o := Override{ID: "x", Roads: []string{"Leipziger Straße", "Planstraße"},
		Points: []Waypoint{{51.14, 12.5, "start"}, {51.1314, 12.5, "past the turn"}, {51.135, 12.505, "end"}}}
	res := ix.PlaceOverride(o)
	if res.KM < 0.8 || res.KM > 0.95 {
		t.Errorf("got %v km %q, want about 0.9 (no stub)", res.KM, res.Reason)
	}
}

package local

import (
	"strings"
	"testing"
)

func flat(r Route) string {
	var out []string
	for _, e := range r.Elements {
		s := e.Role[:1] + ":"
		if e.Junction != "" {
			s += "AS " + e.Motorway + "/" + e.Junction
		} else {
			s += strings.Join(e.Names, "|")
		}
		if e.HouseNo != "" {
			s += "#" + e.HouseNo
		}
		out = append(out, s)
	}
	return strings.Join(out, " > ")
}

func TestParseRow(t *testing.T) {
	cases := []struct{ road, house, text, want, plz string }{
		{"B 51", "", "von A 8 (AS Dillingen-Süd) über B 51, Henry-Ford-Straße bis Carl-Zeiss-Straße 33, 66740 Saarlouis",
			"f:AS A 8/Dillingen-Süd > v:B 51 > v:Henry-Ford-Straße > t:Carl-Zeiss-Straße#33", "66740"},
		{"L 496", "", "L 496 von A 61 AS Türnich [21] bis Heisenbergstraße, 50169 Kerpen (Rhein-Erft-Kreis)",
			"f:AS A 61/Türnich > a:L 496 > t:Heisenbergstraße", "50169"},
		{"Gemeindestraße", "", "Südstraße, 66701 Beckingen, von Abzweig L 347 bis Südstraße 6, 66701 Beckingen",
			"f:L 347 > a:Südstraße > t:Südstraße#6", "66701"},
		{"", "", "A 7 AS Langenau, Oberes Feld (L 1070), L 1079, Magirusstraße 4 – 10, in 89129 Langenau",
			"f:AS A 7/Langenau > v:L 1070|Oberes Feld > v:L 1079 > t:Magirusstraße#4–10", "89129"},
		{"L 10", "", "von B 421 (54578 Walsdorf) bis L 70 (54579 Üxheim-Ahütte)", "f:B 421 > a:L 10 > t:L 70", "54578"},
		{"Am Galgenfeld", "", "63571 Gelnhausen", "a:Am Galgenfeld", "63571"},
		{"Rampenstraße", "", "gesamt", "a:Rampenstraße", ""},
		{"Pinkertweg", "bis 12", "von Moorfleeter Straße bis Pinkertweg 12", "f:Moorfleeter Straße > a:Pinkertweg > t:Pinkertweg#12", ""},
	}
	for _, c := range cases {
		rs := ParseRow(c.road, c.house, c.text)
		if len(rs) != 1 {
			t.Errorf("%q: %d sections", c.text, len(rs))
			continue
		}
		if got := flat(rs[0]); got != c.want {
			t.Errorf("%q\n got  %s\n want %s", c.text, got, c.want)
		}
		if c.plz != "" && (len(rs[0].PLZ) == 0 || rs[0].PLZ[0] != c.plz) {
			t.Errorf("%q: plz %v", c.text, rs[0].PLZ)
		}
	}
	two := ParseRow("Gemeindestraße", "", "Henry-Ford-Straße, 66740 Saarlouis, von A 8 (AS Saarlouis-Steinrausch) bis B 269, von B 51 bis Abzweig Carl-Zeiss-Straße")
	if len(two) != 2 || flat(two[1]) != "f:B 51 > a:Henry-Ford-Straße > t:Carl-Zeiss-Straße" {
		t.Errorf("two sections: %d %v", len(two), two)
	}
	semi := ParseRow("L 347", "", "von A 8 (AS Rehlingen) bis Abzweig L174; von Abzweig L 174 bis Abzweig Südstraße")
	if len(semi) != 2 {
		t.Errorf("semicolon sections: %d", len(semi))
	}
	if !ParseRow("", "", "von X bis Y (nur in beschriebener Fahrtrichtung)")[0].OneWay {
		t.Error("one-way not read")
	}
}

func TestStreetKey(t *testing.T) {
	if StreetKey("Hans-Böckler-Str.") != StreetKey("Hans Böckler Straße") || StreetKey("Bahnhofstrasse") != StreetKey("Bahnhofstraße") {
		t.Error("street keys differ")
	}
}

func TestHouseNumbers(t *testing.T) {
	cases := []struct{ road, text, want string }{
		{"Schleyerstraße", "bis Hausnummer 1, 36041 Fulda", "along:Schleyerstraße#1"},
		{"Gemeindestraße", "Daniel-Eckhardt-Straße von Abzweig Hausnummer 19 bis Hausnummer 7, 45356 Essen",
			"from:Daniel-Eckhardt-Straße#19 along:Daniel-Eckhardt-Straße# to:Daniel-Eckhardt-Straße#7"},
		{"", "von B 96 (AS Oranienburg-Süd) über Hans-Grade-Straße bis Hausnummer 1 (Fuhrbetrieb Fromm GmbH), 16515 Oranienburg",
			"from:# via:Hans-Grade-Straße# to:Hans-Grade-Straße#1"},
		{"Industriestraße", "Übergang von der Jossastraße bis jeweils zur Hausnummer 50, 54 und 56, 36272 Niederaula",
			"from:Jossastraße# along:Industriestraße# to:Industriestraße#50"},
		{"Gemeindestraße", "Gemeinde Göhlen: Picher Weg, von Abzweig L 07 (Hauptstraße) bis Hausnummer 11",
			"from:L 07# along:Picher Weg# to:Picher Weg#11"},
	}
	for _, c := range cases {
		r := ParseRow(c.road, "", c.text)[0]
		var got []string
		for _, e := range r.Elements {
			n := ""
			if len(e.Names) > 0 {
				n = e.Names[0]
			}
			got = append(got, e.Role+":"+n+"#"+e.HouseNo)
		}
		if g := strings.Join(got, " "); g != c.want {
			t.Errorf("%s\n got  %s\n want %s", c.text, g, c.want)
		}
	}
	if r := ParseRow("Gemeindestraße", "", "Gemeinde Göhlen: Picher Weg, von Abzweig L 07 (Hauptstraße) bis Hausnummer 11")[0]; len(r.Towns) != 1 || r.Towns[0] != "Göhlen" {
		t.Errorf("towns %v", r.Towns)
	}
	if e := ParseRow("", "", "von L 680 bis In der Mark, 33378 Rheda-Wiedenbrück")[0].Elements[1]; e.Names[0] != "In der Mark" {
		t.Errorf("names %v", e.Names)
	}
}

func TestZwischenAndJunk(t *testing.T) {
	r := ParseRow("", "", "Hamburger Straße zwischen Fringsstraße und Wesermünder Straße, 40221 Düsseldorf")[0]
	if len(r.Elements) != 3 || r.Elements[0].Names[0] != "Fringsstraße" || r.Elements[1].Names[0] != "Hamburger Straße" || r.Elements[2].Names[0] != "Wesermünder Straße" {
		t.Errorf("zwischen: %+v", r.Elements)
	}
	if e := ParseRow("", "", "Kompletter Heinrich-Nordhoff-Ring, 30826 Garbsen")[0].Elements[0]; e.Names[0] != "Heinrich-Nordhoff-Ring" {
		t.Errorf("kompletter: %v", e.Names)
	}
	if e := ParseRow("", "", "von B 101 bis Märkische Allee der Gemeinde 14979 Großbeeren")[0].Elements[1]; e.Names[0] != "Märkische Allee" {
		t.Errorf("der Gemeinde: %v", e.Names)
	}
}

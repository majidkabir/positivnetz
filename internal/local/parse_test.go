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

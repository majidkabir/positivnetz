package match

import "testing"

func TestParseRow(t *testing.T) {
	cases := []struct {
		text string
		want [][2]string // kind:name of from and to per segment
	}{
		{"von AK Oberhausen bis AD Werder (A 10)", [][2]string{{"AK:Oberhausen", "AD:Werder"}}},
		{"von A 7 (Hattenbacher Dreieck) bis BG Deutschland/Schweiz", [][2]string{{"junction:Hattenbacher Dreieck", "BG:Schweiz"}}},
		{"von BG Niederlande/Deutschland bis AS Krombach, von AD Kirchheim (A 7) bis BG Deutschland/Polen",
			[][2]string{{"BG:Niederlande", "AS:Krombach"}, {"AD:Kirchheim", "BG:Polen"}}},
		{"von Autobahnanfang Heiligenhafen-Ost bis AS Blankenheim und von AS Kelberg bis AK Saarbrücken",
			[][2]string{{"start:Heiligenhafen-Ost", "AS:Blankenheim"}, {"AS:Kelberg", "AK:Saarbrücken"}}},
		{"von B 105 (Hornstorf) bis AS Karstädt", [][2]string{{"road:", "AS:Karstädt"}}},
		{"von Anschluss L 124 (bei km 4,7 nahe AK Köln-Gremberg) bis AD Köln-Porz", [][2]string{{"road:", "AD:Köln-Porz"}}},
		{"von Autobahnanfang (nördlich der AS Fedderwardergroden) bis AD Ahlhorner Heide (A 1)", [][2]string{{"start:Fedderwardergroden", "AD:Ahlhorner Heide"}}},
		{"von A 65 AS Wörther Kreuz bis A 61 AS Speyer", [][2]string{{"AS:Wörther Kreuz", "AS:Speyer"}}},
		{"von B 247 bis Gleichestraße, 99867 Gotha", [][2]string{{"road:", "local:Gleichestraße, 99867 Gotha"}}},
		{"von AS Fernwald (A 5) bis Anschluss Hungener Straße, 35423 Lich", [][2]string{{"AS:Fernwald", "local:Hungener Straße, 35423 Lich"}}},
		{"von AS Jackerath bis zur Überleitung auf die A 6 (Autobahndreieck Hockenheim AS 65)", [][2]string{{"AS:Jackerath", "AD:Hockenheim"}}},
		{"von A 73 (AS Neustadt b. Coburg) über B 4 bis LG Bayern/Thüringen", [][2]string{{"road:", "LG:Bayern/Thüringen"}}},
	}
	for _, c := range cases {
		segs := ParseRow(c.text)
		if len(segs) != len(c.want) {
			t.Errorf("%q: %d segments, want %d", c.text, len(segs), len(c.want))
			continue
		}
		for i, s := range segs {
			got := [2]string{s.From.Kind + ":" + s.From.Name, s.To.Kind + ":" + s.To.Name}
			if s.From.Kind == "BG" {
				got[0] = "BG:" + s.From.Country
			}
			if s.To.Kind == "BG" {
				got[1] = "BG:" + s.To.Country
			}
			if got != c.want[i] {
				t.Errorf("%q seg %d = %v, want %v", c.text, i, got, c.want[i])
			}
		}
	}
	segs := ParseRow("von AS Kelberg bis AK X (bei km 3,0 vor AS Y), von L 124 (bei km 4,7 nahe AK Köln-Gremberg) bis AS Z")
	if len(segs) != 2 || segs[1].From.Hint != "AK Köln-Gremberg" || segs[1].From.Cross[0] != "L 124" {
		t.Errorf("hint parse: %+v", segs)
	}
	b2 := ParseRow("von A 8 (AS Augsburg-West) bis A 6 (AS Roth)")[0]
	if b2.From.Hint != "AS Augsburg-West" || b2.From.Cross[0] != "A 8" || b2.To.Hint != "AS Roth" {
		t.Errorf("B 2 = %+v", b2)
	}
	a10 := ParseRow("von AD Kreuz Oranienburg (B 96) über AD Havelland, AD Werder, AD Potsdam und AD Nuthetal über Schönefelder Kreuz (A 13), und AD Spreeau (A 12) und AD Barnim (A 11) bis AD Kreuz Oranienburg (B 96)")
	if len(a10) != 1 || len(a10[0].Via) != 7 || a10[0].Via[4].Name != "Schönefelder Kreuz" {
		t.Errorf("A 10 via = %+v", a10)
	}
}

package local

import "testing"

func TestJunk(t *testing.T) {
	for in, want := range map[string]string{"Anton-Schlecker-Straße nach": "Anton-Schlecker-Straße", "Hymerring 6 in": "Hymerring", "Hemelinger Hafendamm zu bleiben": "Hemelinger Hafendamm", "Kommunalstraße Birkenallee": "Birkenallee", "Werkszufahrt Berliner Straße 20": "Berliner Straße"} {
		e := elem(in, "via")
		if len(e.Names) == 0 || e.Names[0] != want {
			t.Errorf("%q -> %v", in, e.Names)
		}
	}
	if e := elem("(nur Fahrtrichtung Ost)", "via"); len(e.Names) != 0 {
		t.Errorf("remark kept: %v", e.Names)
	}
}

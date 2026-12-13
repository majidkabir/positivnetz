package annex

import (
	"os"
	"testing"
)

func load(t *testing.T, v string) *Annex {
	t.Helper()
	f, err := os.Open("../../sources/" + v + "/BJNR614410011.xml")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	a, err := Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func rows(a *Annex) int {
	n := 0
	for _, t := range a.Tables {
		n += len(t.Rows)
	}
	return n
}

func TestParseCurrent(t *testing.T) {
	a := load(t, "2026-I-345")
	if a.Fundstelle != "BGBl. 2026 I Nr. 345, S. 3 – 105" {
		t.Errorf("Fundstelle = %q", a.Fundstelle)
	}
	if a.Stand != "Zuletzt geändert durch Art. 1 V v. 18.11.2026 I Nr. 345" {
		t.Errorf("Stand = %q", a.Stand)
	}
	if len(a.Tables) != 32 || rows(a) != 2706 {
		t.Errorf("tables=%d rows=%d, want 32/2706", len(a.Tables), rows(a))
	}
	ab := a.Tables[0]
	if ab.Kind != "autobahn" || len(ab.Rows) != 106 {
		t.Fatalf("autobahn table: kind=%s rows=%d", ab.Kind, len(ab.Rows))
	}
	if got := ab.Rows[1].Cells; got[0] != "A 2" || got[1] != "von AK Oberhausen bis AD Werder (A 10)" {
		t.Errorf("A 2 row = %q", got)
	}
	if a.Tables[1].Kind != "bundesstrasse" || len(a.Tables[1].Rows) != 100 {
		t.Errorf("bundesstrasse table wrong")
	}
	lands := map[string]bool{}
	for _, tb := range a.Tables {
		if tb.Kind == "land" {
			lands[tb.Land] = true
		}
	}
	if len(lands) != 15 { // every Land except Berlin has a sub-network list
		t.Errorf("lands = %d: %v", len(lands), lands)
	}
	// row 1 of the A table references the AS and AK footnotes
	if fn := ab.Rows[0].Footnotes; len(fn) != 2 || fn[0] != 1 || fn[1] != 2 {
		t.Errorf("A 1 footnotes = %v", fn)
	}
}

func TestParsePrevious(t *testing.T) {
	a := load(t, "2025-I-25")
	if a.Fundstelle != "BGBl. 2025 I Nr. 25, S. 1 – 98" || rows(a) != 2590 {
		t.Errorf("Fundstelle=%q rows=%d", a.Fundstelle, rows(a))
	}
}

func TestDiff(t *testing.T) {
	ch := Diff(load(t, "2025-I-25"), load(t, "2026-I-345"))
	count := map[string]int{}
	var a4 *Change
	for i, c := range ch {
		count[c.Type]++
		if c.Kind == "autobahn" && c.New != nil && c.New.Cells[0] == "A 4" {
			a4 = &ch[i]
		}
	}
	if count["added"]-count["removed"] != 2706-2590 {
		t.Errorf("added-removed = %d, want %d", count["added"]-count["removed"], 2706-2590)
	}
	if a4 == nil || a4.Type != "changed" || a4.Old.Cells[1] != "von BG Niederlande/Deutschland bis AS Krombach, von AD Kirchheim (A 7) bis AS Görlitz" {
		t.Errorf("A 4 change = %+v", a4)
	}
}

func TestLoose(t *testing.T) {
	a := Row{Cells: []string{"A 1", "von AS X – Y bis AK Z"}}
	b := Row{Cells: []string{"A 1", "von AS X-Y bis AK Z,"}}
	if Loose(a) != Loose(b) {
		t.Errorf("%q != %q", Loose(a), Loose(b))
	}
	c := Row{Cells: []string{"A 1", "von AS X bis AK Q"}}
	if Loose(a) == Loose(c) {
		t.Error("different rows compare equal")
	}
}

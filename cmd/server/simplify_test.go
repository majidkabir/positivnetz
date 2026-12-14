package main

import "testing"

func TestDP(t *testing.T) {
	// a straight line with a 1 m wiggle collapses to its ends; a 100 m corner stays
	line := [][]float64{{7, 51}, {7.001, 51.00001}, {7.002, 51}}
	if got := dp(line, 10); len(got) != 2 {
		t.Errorf("wiggle kept: %v", got)
	}
	corner := [][]float64{{7, 51}, {7.001, 51.001}, {7.002, 51}}
	if got := dp(corner, 10); len(got) != 3 {
		t.Errorf("corner lost: %v", got)
	}
}

func TestForWeb(t *testing.T) {
	in := `{"type":"FeatureCollection","source":"S","osm_date":"D","features":[
	 {"type":"Feature","geometry":{"type":"LineString","coordinates":[[7,51],[7.001,51.00001],[7.002,51]]},"properties":{"status":"matched"}},
	 {"type":"Feature","geometry":{"type":"LineString","coordinates":[[8,52],[8.1,52]]},"properties":{"status":"approx"}}]}`
	out, counts, info, err := forWeb([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	if counts["matched"] != 1 || counts["approx"] != 1 || info["source"] != "S" {
		t.Errorf("counts=%v info=%v", counts, info)
	}
	if len(out) == 0 {
		t.Error("empty output")
	}
}

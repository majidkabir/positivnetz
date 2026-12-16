package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestApply(t *testing.T) {
	dir := t.TempDir()
	must(os.MkdirAll(filepath.Join(dir, "network", "laender"), 0o755))
	g := json.RawMessage(`{"type":"LineString","coordinates":[[8.0,53.0],[8.1,53.0]]}`)
	g2 := json.RawMessage(`{"type":"LineString","coordinates":[[9.0,53.0],[9.1,53.0]]}`)
	fc := `{"type":"FeatureCollection","features":[
	 {"type":"Feature","geometry":` + string(g) + `,"properties":{"id":"a","status":"matched"}},
	 {"type":"Feature","geometry":` + string(g2) + `,"properties":{"id":"b","status":"approx"}},
	 {"type":"Feature","geometry":` + string(g) + `,"properties":{"id":"c","status":"matched"}}]}`
	must(os.WriteFile(filepath.Join(dir, "network", "laender", "x.geojson"), []byte(fc), 0o644))
	must(os.WriteFile(filepath.Join(dir, "network", "laender", "x-sections.json"), []byte(`[{"id":"a","status":"matched"},{"id":"b","status":"approx","reason":"r"},{"id":"c","status":"matched"}]`), 0o644))
	vs := []verdict{{"a", GeomHash(g), "partly", "stops_early", ""}, {"b", GeomHash(g2), "wrong", "wrong_town", ""}, {"c", "0000", "wrong", "other", ""}}
	vb, _ := json.Marshal(vs)
	vf := filepath.Join(dir, "v.json")
	must(os.WriteFile(vf, vb, 0o644))
	for i := 0; i < 2; i++ { // twice: must not apply twice
		cmd := exec.Command("go", "run", ".", "-data", dir, "-verdicts", vf)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	b, _ := os.ReadFile(filepath.Join(dir, "network", "laender", "x-sections.json"))
	var items []map[string]any
	must(json.Unmarshal(b, &items))
	if items[0]["status"] != "approx" || items[1]["status"] != "unmatched" || items[2]["status"] != "matched" {
		t.Errorf("statuses %v", items)
	}
	if r, _ := items[1]["reason"].(string); strings.Count(r, "AI review") != 1 || !strings.HasPrefix(r, "r; ") {
		t.Errorf("reason %q", r)
	}
	gb, _ := os.ReadFile(filepath.Join(dir, "network", "laender", "x.geojson"))
	if strings.Contains(string(gb), `"id":"b"`) || !strings.Contains(string(gb), `"review"`) {
		t.Errorf("geojson %s", gb)
	}
}

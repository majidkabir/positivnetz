package local

import (
	"regexp"
	"strings"

	"github.com/majidkabir/positivnetz/internal/match"
)

// Stop is a truck stop (Autohof) or rest area (Rastplatz) of the annex.
type Stop struct {
	Name   string  `json:"name"`
	Exit   string  `json:"exit,omitempty"`
	Road   string  `json:"road,omitempty"` // "Knotenbezeichnung" or "Strecke"
	Status string  `json:"status"`         // matched, approx, unmatched
	Method string  `json:"method,omitempty"`
	Note   string  `json:"note,omitempty"`
	Lat    float64 `json:"lat,omitempty"`
	Lon    float64 `json:"lon,omitempty"`
}

var (
	reStopAddr = regexp.MustCompile(`\(([^()]*\d{5}[^()]*)\)`)
	reExitNo   = regexp.MustCompile(`\s*(?:\[\d+[a-z]?\]|\(\d+[a-z]?\))`)
	reBetween  = regexp.MustCompile(`zwischen\s+(.+?)\s+und\s+(.+)$`)
	reStopRef  = regexp.MustCompile(`\bA\s?\d+\b`)
)

// PlaceStop places one row of an Autohof or Rastplatz table: name (maybe
// with address), exit ("AS X" or "zwischen AS X und AS Y"), road/knot.
func (ix *Index) PlaceStop(name, exit, road string) Stop {
	st := Stop{Name: name, Exit: exit, Road: road, Status: "unmatched"}
	motorway := normRef(reStopRef.FindString(strings.ReplaceAll(road+" "+exit, "BAB", "A")))
	// 1. the address in the name, e.g. "Autohof X (Kufsteiner Straße 116, 83064 Raubling)"
	if m := reStopAddr.FindStringSubmatch(name); m != nil {
		if la, lo, ok := ix.address(m[1]); ok {
			st.Lat, st.Lon, st.Status, st.Method = la, lo, "matched", "address"
			return st
		}
	}
	clean := strings.TrimSpace(reStopAddr.ReplaceAllString(name, ""))
	// 2. a rest area, services or fuel station of that name in OSM
	if p, ok := ix.poi(clean); ok {
		st.Lat, st.Lon, st.Status, st.Method = p.Lat, p.Lon, "matched", "osm-name"
		return st
	}
	// 3. "zwischen AS X und AS Y": half-way between the two exits
	if m := reBetween.FindStringSubmatch(exit); m != nil {
		a := ix.exitNodes(m[1], motorway)
		b := ix.exitNodes(m[2], motorway)
		if len(a) > 0 && len(b) > 0 {
			al, ao, _ := ix.D.Coord(a[0])
			bl, bo, _ := ix.D.Coord(b[0])
			st.Lat, st.Lon, st.Status, st.Method = (al+bl)/2, (ao+bo)/2, "approx", "between-exits"
			st.Note = "half-way between the two exits; the rest area itself was not found in OSM"
			return st
		}
		st.Note = "exits not found in OSM"
		return st
	}
	// 4. the exit itself
	if ns := ix.exitNodes(exit, motorway); len(ns) > 0 {
		la, lo, _ := ix.D.Coord(ns[0])
		st.Lat, st.Lon, st.Status, st.Method = la, lo, "approx", "exit"
		st.Note = "placed at the exit; the truck stop itself was not found in OSM"
		return st
	}
	st.Note = "neither the stop nor its exit found in OSM"
	return st
}

// exitNodes finds a junction by an "AS ..." text (also "LG ..." returns none).
func (ix *Index) exitNodes(text, motorway string) []int64 {
	t := strings.TrimSpace(reExitNo.ReplaceAllString(text, ""))
	for _, p := range []string{"AS ", "AD ", "AK "} {
		t = strings.TrimPrefix(t, p)
	}
	// "AS 10 Wittenburg, Stadt" / "AS 56a Hermsdorf-Ost"
	if f := strings.Fields(t); len(f) > 1 && strings.IndexAny(f[0], "0123456789") == 0 {
		t = strings.Join(f[1:], " ")
	}
	t = strings.TrimSuffix(strings.TrimSuffix(t, ", Stadt"), ",")
	if strings.HasPrefix(text, "LG ") || t == "" {
		return nil
	}
	return ix.junction(Element{Junction: t, Motorway: motorway}, emptyBox())
}

// address resolves "Street 12, 12345 Town" to a point.
func (ix *Index) address(s string) (float64, float64, bool) {
	parts := strings.Split(s, ",")
	if len(parts) < 1 {
		return 0, 0, false
	}
	m := reHouse.FindStringSubmatch(strings.TrimSpace(parts[0]))
	if m == nil {
		return 0, 0, false
	}
	plz := rePLZ.FindString(s)
	for _, a := range ix.addrBy[StreetKey(m[1])] {
		if strings.EqualFold(strings.ReplaceAll(a.HouseNo, " ", ""), strings.ReplaceAll(m[2], " ", "")) && (plz == "" || a.Postcode == "" || a.Postcode == plz) {
			return a.Lat, a.Lon, true
		}
	}
	return 0, 0, false
}

// poi finds a rest area, services or fuel station whose name matches.
func (ix *Index) poi(name string) (struct{ Lat, Lon float64 }, bool) {
	want := match.NormName(stripStopWords(name))
	var hits []struct{ Lat, Lon float64 }
	for _, p := range ix.pois {
		got := match.NormName(stripStopWords(p.Name))
		if got == "" || want == "" {
			continue
		}
		if got == want || (len(got) >= 6 && strings.Contains(want, got)) || (len(want) >= 6 && strings.Contains(got, want)) {
			hits = append(hits, struct{ Lat, Lon float64 }{p.Lat, p.Lon})
		}
	}
	if len(hits) == 0 {
		return struct{ Lat, Lon float64 }{}, false
	}
	// all hits must be one place (both carriageways count as one)
	for _, h := range hits[1:] {
		if hav(h.Lat, h.Lon, hits[0].Lat, hits[0].Lon) > 1500 {
			return struct{ Lat, Lon float64 }{}, false
		}
	}
	var la, lo float64
	for _, h := range hits {
		la += h.Lat
		lo += h.Lon
	}
	n := float64(len(hits))
	return struct{ Lat, Lon float64 }{la / n, lo / n}, true
}

var reStopWords = regexp.MustCompile(`(?i)\b(?:tank-\s*und\s*rastanlage|tankstelle mit raststätte|rastanlage mit wc|rastanlage|raststätte|rastplatz|parkplatz mit wc|parkplatz|autohof|truck stop|euro rastpark|maxi-autohof|24-total|mit wc|nord|süd|ost|west)\b`)

func stripStopWords(s string) string {
	return strings.TrimSpace(reStopWords.ReplaceAllString(s, " "))
}

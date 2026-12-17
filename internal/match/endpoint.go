// Package match places rows of the annex on the OpenStreetMap road network.
package match

import (
	"regexp"
	"strings"
)

// Endpoint is one end of a section as written in the regulation.
type Endpoint struct {
	Text    string   `json:"text"`
	Kind    string   `json:"kind"` // AS, AK, AD, junction, BG, LG, start, road
	Name    string   `json:"name,omitempty"`
	Cross   []string `json:"cross,omitempty"`   // road refs named in the text
	Hint    string   `json:"hint,omitempty"`    // a nearby junction ("nahe AK X") or the junction on the crossing road
	Country string   `json:"country,omitempty"` // for BG: the neighbour country
}

// Segment is one "von X bis Y" part of a row.
type Segment struct {
	Text string     `json:"text"`
	From Endpoint   `json:"from"`
	Via  []Endpoint `json:"via,omitempty"`
	To   Endpoint   `json:"to"`
	All  bool       `json:"all,omitempty"` // "gesamt": the whole road
}

var (
	reSplit  = regexp.MustCompile(`(?:,|\s+und)\s+(?:von\s+|(?:einschließlich|inkl\.)\s)`)
	reRef    = regexp.MustCompile(`\b(?:BAB|A|B|L|K|St)\s?\d+[a-z]?\b`)
	reParen  = regexp.MustCompile(`\s*\(([^()]*(?:\([^()]*\)[^()]*)*)\)`)
	reHint   = regexp.MustCompile(`(?:nahe|vor)\s+((?:AK|AD|AS)\s+[^,()]+?)\s*$`)
	reKm     = regexp.MustCompile(`bei km\s*[–-]?\s*[\d,]+\s*`)
	reLeadIn = regexp.MustCompile(`^(?:zur Überleitung auf die|zum Anschluss an die|Übergang zur|Übergang|Anschluss|Ausfahrt|Abzweig auf|Abzweig|Einmündung|Kreuzung mit)\s+`)
	reRefJct = regexp.MustCompile(`^((?:A|B) \d+[a-z]?),? (AS|AK|AD) (.+)$`)
	rePLZ    = regexp.MustCompile(`\b\d{5}\b`)
	reAutoD  = regexp.MustCompile(`^Autobahndreieck\s+(.+?)(?:\s+AS\s+\d+)?$`)
	reLocal  = regexp.MustCompile(`(?i)straße|weg\b|kreisel|kreisverkehr|stadtgrenze|ortsgrenze|hausnummer|gewerbegebiet|industriegebiet|autohof|tunnel|wendemöglichkeit|fährhafen`)
)

// ParseRow splits the text of an Autobahn row into segments.
func ParseRow(text string) []Segment {
	text = strings.TrimSpace(text)
	if text == "gesamt" {
		return []Segment{{Text: text, All: true}}
	}
	// "inkl. notwendigem Kreuzen ..." describes a manoeuvre, not a section.
	if i := strings.Index(text, " inkl. notwendigem"); i > 0 {
		text = text[:i]
	}
	var segs []Segment
	for _, part := range splitTop(text) {
		part = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(part), "von "))
		segs = append(segs, parseSegment(part))
	}
	return segs
}

// splitTop splits on ", von" / " und von" outside parentheses.
func splitTop(s string) []string {
	var out []string
	depth, last := 0, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
		}
		if depth != 0 {
			continue
		}
		if m := reSplit.FindStringIndex(s[i:]); m != nil && m[0] == 0 {
			out = append(out, s[last:i])
			last = i + m[1]
			i = last - 1
		}
	}
	return append(out, s[last:])
}

func parseSegment(s string) Segment {
	seg := Segment{Text: s}
	if i := strings.Index(s, "Spange ("); i >= 0 && strings.HasSuffix(s, ")") {
		// "Eschenrieder Spange (AD X bis AD Y)"
		s = s[i+len("Spange (") : len(s)-1]
	}
	from, to, ok := cutTop(s, " bis ")
	if !ok {
		// "Dreieck Bad Dürrheim mit BAB 81 bis zum ..." has "bis" inside; else whole
		seg.From = ParseEndpoint(s)
		return seg
	}
	parts := splitVia(from)
	seg.From = ParseEndpoint(parts[0])
	for _, v := range parts[1:] {
		seg.Via = append(seg.Via, ParseEndpoint(v))
	}
	seg.To = ParseEndpoint(to)
	return seg
}

func cutTop(s, sep string) (string, string, bool) {
	depth := 0
	for i := 0; i+len(sep) <= len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
		}
		if depth == 0 && s[i:i+len(sep)] == sep {
			return s[:i], s[i+len(sep):], true
		}
	}
	return s, "", false
}

// splitVia splits "X über A, B und C über D, und E" into X, A, B, C, D, E.
func splitVia(s string) []string {
	head, rest, ok := cutTop(s, " über ")
	if !ok {
		return []string{s}
	}
	out := []string{head}
	rest = strings.ReplaceAll(rest, " über ", ", ")
	for _, p := range splitList(rest) {
		if p = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(p), "und ")); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func splitList(s string) []string {
	var out []string
	depth, last := 0, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, s[last:i])
				last = i + 1
			}
		case ' ':
			if depth == 0 && strings.HasPrefix(s[i:], " und ") {
				out = append(out, s[last:i])
				last = i + 5
				i += 4
			}
		}
	}
	return append(out, s[last:])
}

var countries = map[string]bool{
	"Niederlande": true, "Belgien": true, "Luxemburg": true, "Frankreich": true, "Schweiz": true,
	"Österreich": true, "Tschechien": true, "Tschechische Republik": true, "Polen": true, "Dänemark": true,
}

// ParseEndpoint classifies one endpoint text.
func ParseEndpoint(t string) Endpoint {
	t = strings.TrimSpace(t)
	e := Endpoint{Text: t}
	norm := strings.ReplaceAll(t, "BAB ", "A ")
	for _, r := range reRef.FindAllString(norm, -1) {
		e.Cross = append(e.Cross, canonRef(r))
	}
	switch {
	case strings.HasPrefix(t, "BG "):
		e.Kind = "BG"
		for _, c := range strings.Split(strings.TrimPrefix(t, "BG "), "/") {
			if c = strings.TrimSpace(c); c != "Deutschland" && countries[c] {
				e.Country = c
			}
		}
		e.Cross = nil
		return e
	case strings.Contains(t, "LG "):
		e.Kind, e.Name, e.Cross = "LG", t[strings.Index(t, "LG ")+3:], nil
		return e
	case strings.HasPrefix(t, "Autobahnanfang"):
		e.Kind = "start"
		rest := strings.TrimSpace(strings.TrimPrefix(t, "Autobahnanfang"))
		if m := reParen.FindStringSubmatch(rest); m != nil {
			rest = m[1]
		}
		rest = strings.TrimPrefix(rest, "nördlich der ")
		rest = strings.TrimPrefix(rest, "AS ")
		e.Name = strings.TrimSpace(rest)
		return e
	}
	// paren content: either a road ref ("AD Werder (A 10)") or a name ("A 7 (Hattenbacher Dreieck)")
	inner := ""
	if m := reParen.FindStringSubmatch(t); m != nil {
		inner = strings.TrimSpace(m[1])
	}
	bare := strings.TrimSpace(reParen.ReplaceAllString(t, ""))
	if m := reRefJct.FindStringSubmatch(strings.ReplaceAll(bare, "BAB ", "A ")); m != nil { // "A 65 AS Wörther Kreuz"
		e.Kind, e.Name, e.Cross = m[2], strings.TrimSpace(m[3]), []string{m[1]}
		return e
	}
	for _, p := range []string{"AS", "AK", "AD"} {
		if strings.HasPrefix(bare, p+" ") {
			e.Kind, e.Name = p, strings.TrimSpace(bare[len(p)+1:])
			if strings.Contains(inner, "Autobahndreieck") { // "(Autobahndreieck Hockenheim AS 65)"
				e.Name = inner
			}
			return e
		}
	}
	if lead := reLeadIn.FindString(bare); lead != "" || reRef.MatchString(bare) && reRef.FindString(bare) == bare {
		// "Anschluss B 1 (nahe Dortmund-Barop)", "A 7 (Hattenbacher Dreieck)", "B 105 (Hornstorf)"
		if inner != "" && !reRef.MatchString(inner) && (strings.Contains(inner, "Dreieck") || strings.Contains(inner, "Kreuz")) {
			e.Kind, e.Name = "junction", inner
			return e
		}
		if m := reAutoD.FindStringSubmatch(strings.TrimSpace(inner)); m != nil { // "(Autobahndreieck Hockenheim AS 65)": OSM names it "Dreieck Hockenheim"
			e.Kind, e.Name = "AD", strings.TrimSpace(m[1])
			return e
		}
		if strings.Contains(inner, "Autobahndreieck") {
			e.Kind, e.Name = "junction", inner
			return e
		}
		e.Kind = "road"
		x := reKm.ReplaceAllString(inner, "")
		if m := reHint.FindStringSubmatch(x); m != nil {
			e.Hint = strings.TrimSpace(m[1])
		}
		for _, p := range []string{"AS ", "AK ", "AD "} { // "A 8 (AS Augsburg-West)": junction on the crossing road
			if strings.HasPrefix(x, p) {
				e.Hint = strings.TrimSpace(x)
			}
		}
		rest := strings.TrimSpace(reLeadIn.ReplaceAllString(bare, ""))
		if !reRef.MatchString(rest) { // "Anschluss Aachen-Europaplatz"
			e.Kind, e.Name, e.Cross = "junction", rest, nil
			if rePLZ.MatchString(t) || reLocal.MatchString(t) {
				e.Kind = "local"
			}
		}
		return e
	}
	if len(e.Cross) > 0 && reRef.FindString(norm2(bare)) != "" {
		e.Kind = "road" // "B 256", "L 121/L 125 (56218 Mülheim-Kärlich)"
		return e
	}
	if rePLZ.MatchString(t) || reLocal.MatchString(t) {
		e.Kind, e.Name = "local", bare
		return e
	}
	e.Kind, e.Name = "junction", bare
	return e
}

func norm2(s string) string { return strings.ReplaceAll(s, "BAB ", "A ") }

func canonRef(r string) string {
	r = strings.ReplaceAll(r, "BAB", "A")
	for _, p := range []string{"St", "A", "B", "L", "K"} {
		if strings.HasPrefix(r, p) {
			return p + " " + strings.TrimSpace(r[len(p):])
		}
	}
	return r
}

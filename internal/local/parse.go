// Package local places the rows of the Länder lists ("Nachgeordnetes
// Streckennetz"): routes written as directions through named streets.
package local

import (
	"regexp"
	"strings"
)

// Route is one row read as an ordered list of elements.
type Route struct {
	Text     string    `json:"text"`
	Elements []Element `json:"elements"`
	PLZ      []string  `json:"plz,omitempty"`
	Towns    []string  `json:"towns,omitempty"`
	Whole    bool      `json:"whole,omitempty"`   // the whole street ("gesamt", or no from/to)
	OneWay   bool      `json:"one_way,omitempty"` // "nur in der angegebenen Fahrtrichtung"
}

// Element is one place the route passes, in order.
type Element struct {
	Text     string   `json:"text"`
	Names    []string `json:"names,omitempty"` // street names or road refs, any may match
	Junction string   `json:"junction,omitempty"`
	Border   string   `json:"border,omitempty"`   // "LG Nordrhein-Westfalen": the Land border
	Motorway string   `json:"motorway,omitempty"` // road of the junction, e.g. "A 7"
	HouseNo  string   `json:"house_no,omitempty"`
	Role     string   `json:"role"` // from, via, to, along
}

var (
	rePLZTown    = regexp.MustCompile(`\b(\d{5})\s+([A-ZÄÖÜ][^,;()]*?)(\s+(?:bis|über|von|in)\s|\s*\(|\s*\)|,|;|:|$)`)
	rePLZ        = regexp.MustCompile(`\b\d{5}\b`)
	reRefL       = regexp.MustCompile(`^(?:A|B|L|K|S|St|[A-ZÄÖÜ]{2,3}s?)\s?\d+[a-z]?$`)
	reRefFind    = regexp.MustCompile(`\b(?:BAB\s|A\s?|B\s?|L\s?|K\s?|St\s|S\s)\d+[a-z]?\b`)
	reAS         = regexp.MustCompile(`(?:(A\s?\d+)[,\s]*(?:an\s+)?\(?\s*)?\b(?:AS|Ausfahrt|Anschlussstelle)\s+(?:\d+[a-z]?\s*,?\s*)?([^()\[\],;]+?)\s*(?:\[\d+[a-z]?\]|\(\d+[a-z]?\))?\s*(?:\((?:A|BAB)\s?\d+\))?\s*(?:\)|,|;|$|\s+(?:bis|über|in|von|nach|zur?|weiter|Richtung|auf|A\s?\d+)\b)`)
	reDistrict   = regexp.MustCompile(`\s*\([^()]*(?:Kreis|Bezirk|Landkreis|Stadtteil|Ortsteil|Städteregion|Regionalverband|Region)[^()]*\)`)
	reRichtung   = regexp.MustCompile(`\s*\bRichtung\b.*$`)
	reHouse      = regexp.MustCompile(`^(.*?\S)\s+(\d+\s?[a-z]?(?:\s*[–-]\s*\d+\s?[a-z]?)?)$`)
	reNoise      = regexp.MustCompile(`(?i)^(?:(?:links|rechts|geradeaus)\s+(?:abbiegen\s+)?(?:auf|in)(?:\s+die)?|weiter(?:\s+(?:auf|in|bis|über))?|abbiegen\s+(?:auf|in)|abzweig(?:ung)?(?:\s+auf)?|einmündung|übergang(?:\s+(?:auf|zur?|in))?|anschluss(?:\s+an)?|auffahrt|ausfahrt|abfahrt(?:\s+auf)?|kreisverkehr|kreisel|kreuzung(?:\s+mit)?|zufahrt(?:\s+grundstück)?|grundstück|richtung|in|auf|nach|zur?|die|der|den|dem|ab|hausnummer|nr\.)\s+`)
	reAPlain     = regexp.MustCompile(`^(A\s?\d+)\s*\(([^()]+)\)$`)
	reTrailJunk  = regexp.MustCompile(`(?i)\s+(?:in|nach|zu\b.*|zum\b.*|zur\b.*|ab|bzw\..*|bei\b.*)$`)
	rePrefixJunk = regexp.MustCompile(`(?i)^(?:kommunalstraße|werkszufahrt|zufahrt|einfahrt|ausfahrt|dort|danach|anschließend|komplette[rs]?|gesamte[rs]?|gewerbegebiet)\s+`)
	reGemeinde   = regexp.MustCompile(`\s+der\s+(?:Gemeinde|Stadt)\b.*$`)
	// "Hamburger Straße zwischen Fringsstraße und Wesermünder Straße"
	reZwischen = regexp.MustCompile(`^([^,]+?)\s+zwischen\s+(.+?)\s+und\s+(.+)$`)
	reKVInstr  = regexp.MustCompile(`(?i)(?:\b(?:im|am|in den|über den)\s+)?(?:kreisverkehr|kreisel|kvp)\s*(?:\(?\s*(?:erste|zweite|dritte|vierte|1\.|2\.|3\.|4\.)\s+ausfahrt\)?)|(?:erste|zweite|dritte|vierte)\s+ausfahrt\b`)
	reAKAD     = regexp.MustCompile(`^(?:(?:A|BAB)\s?\d+\s*,?\s*)?\(?(?:AK|AD)\s+([^()\[\],;]+?)\s*(?:\((?:Ausfahrt|Einfahrt|AS)[^()]*\))?\)?$`)
	reASNoName = regexp.MustCompile(`^(?:A\s?\d+\s*)?AS\s+\d+[a-z]?\s*\(([^()]+)\)$`)
	reKreisel  = regexp.MustCompile(`(?i)^(?:kreisverkehrsplatz|kreisverkehr|kreisel|kreuzung)\b`)
	reDropAll  = regexp.MustCompile(`(?i)\b(?:nur\s+(?:in\s+)?(?:beschriebener|angegebener|der angegebenen)\s+fahrtrichtung|im falle einer sperrung.*|kreis\s+[\wäöüß-]+|nebenstrecke)\b`)
)

var reSections = regexp.MustCompile(`;\s*(?:[Vv]on\s)|\s+sowie\s+(?:von\s)?`)

// ParseRow reads one Länder row into one or more sections. road is the
// first cell ("L 445", "Gemeindestraße", a street name in Hamburg), houseNo
// the Hamburg house-number cell (may be empty), text the section column.
func ParseRow(road, houseNo, text string) []Route {
	parts := reSections.Split(text, -1)
	// "S, PLZ Ort, von A bis B, von C bis D": two sections of the same street
	if len(parts) == 1 && strings.Count(text, " bis ") >= 2 && strings.Contains(text, ", von ") {
		i := strings.Index(text, "von ")
		subject := text[:i]
		parts = nil
		for k, p := range strings.Split(text[i:], ", von ") {
			if k > 0 {
				p = "von " + p
			}
			parts = append(parts, subject+p)
		}
	}
	var out []Route
	for i, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if i > 0 && !strings.Contains(p, "von ") {
			p = "von " + p
		}
		r := parseOne(road, houseNo, p)
		if i == 0 && len(parts) > 1 {
			// postcodes usually come once, at the end: share them
			for _, q := range parts[1:] {
				for _, m := range rePLZTown.FindAllStringSubmatch(q, -1) {
					r.PLZ = appendUniq(r.PLZ, m[1])
				}
			}
		}
		out = append(out, r)
	}
	for i := 1; i < len(out); i++ {
		if len(out[i].PLZ) == 0 {
			out[i].PLZ = out[0].PLZ
		}
	}
	return out
}

// parseOne reads one section and then ties "bis Hausnummer 7" to its street.
func parseOne(road, houseNo, text string) Route {
	t := text
	if m := reZwischen.FindStringSubmatch(t); m != nil && !strings.Contains(t, " von ") && !strings.Contains(t, " bis ") {
		t = m[1] + " von " + m[2] + " bis " + m[3]
	}
	r := parseOneRaw(road, houseNo, reHausnr.ReplaceAllString(reVom.ReplaceAllString(t, "${1}von "), "§HN$1"))
	r.Text = text
	attachHouseNumbers(&r, subjectOf(road))
	return r
}

func parseOneRaw(road, houseNo, text string) Route {
	r := Route{Text: text}
	t := strings.TrimSpace(text)
	if strings.HasPrefix(t, "Von ") {
		t = "von " + t[4:]
	}
	if strings.Contains(strings.ToLower(t), "nur in") && strings.Contains(strings.ToLower(t), "fahrtrichtung") {
		r.OneWay = true
	}
	for _, m := range rePLZTown.FindAllStringSubmatch(t, -1) {
		r.Towns = appendUniq(r.Towns, strings.TrimSpace(m[2]))
	}
	for _, p := range rePLZ.FindAllString(t, -1) {
		r.PLZ = appendUniq(r.PLZ, p)
	}
	// remove PLZ+town, notes in parentheses about districts, and direction notes
	// keep what ended the town name (" bis ", ",", "(", ")")
	clean := rePLZTown.ReplaceAllStringFunc(t, func(s string) string {
		end := rePLZTown.FindStringSubmatch(s)[3]
		switch e := strings.TrimSpace(end); {
		case e == "," || e == ";":
			return ","
		case e == "(" || e == ")":
			return e
		case e == ":" || e == "":
			return " "
		default:
			return end
		}
	})
	clean = rePLZ.ReplaceAllString(clean, "")
	clean = strings.ReplaceAll(clean, "()", "")
	clean = reDropAll.ReplaceAllString(clean, "")
	clean = reDistrict.ReplaceAllString(clean, "")
	clean = strings.TrimSpace(strings.Trim(clean, " ,;"))
	// "Stadt Crivitz: Gewerbeallee von …", "Gemeinde Nossentiner Hütte, Dorfstraße: …"
	if m := reAdminPrefix.FindStringSubmatch(clean); m != nil {
		town := strings.TrimSpace(m[1])
		if town == "" || strings.ContainsAny(town, "0123456789") || reRouteWord.MatchString(" "+town+" ") {
			// the colon or comma belongs to the route, not to a town name
			m = reAdminWord.FindStringSubmatch(clean)
			town = ""
		}
		if town != "" {
			r.Towns = appendUniq(r.Towns, town)
		}
		clean = strings.TrimSpace(clean[len(m[0]):])
	}

	subject := subjectOf(road)
	if strings.EqualFold(clean, "gesamt") || clean == "" {
		r.Whole = true
		if subject != "" {
			r.Elements = []Element{elem(subject, "along")}
		}
		if houseNo != "" && len(r.Elements) > 0 {
			r.Elements[0].HouseNo = houseNo
		}
		return r
	}
	before, from, via, to, hasVon := splitVonUeberBis(clean)
	if !hasVon && !strings.Contains(clean, " bis ") {
		// a list of elements in order ("A 7 AS Langenau, Oberes Feld (L 1070), L 1079, Magirusstraße 4 – 10")
		parts := splitList(clean)
		if len(parts) == 1 {
			// a single street: the whole street in the PLZ area
			r.Whole = true
			r.Elements = []Element{elem(parts[0], "along")}
			return r
		}
		for i, p := range parts {
			role := "via"
			if i == 0 {
				role = "from"
			} else if i == len(parts)-1 {
				role = "to"
			}
			r.Elements = append(r.Elements, elem(p, role))
		}
		r.Elements = dropEmpty(r.Elements)
		return r
	}
	if from != "" {
		for i, p := range splitList(from) {
			role := "via"
			if i == 0 {
				role = "from"
			}
			r.Elements = append(r.Elements, elem(p, role))
		}
	}
	// the road the row is about runs along the section
	along := strings.TrimSpace(strings.Trim(before, " ,:"))
	if strings.TrimSpace(reNoise.ReplaceAllString(along+" ", "")) == "" {
		along = "" // "Übergang von der Jossastraße …": no street of its own
	}
	if along == "" && subject != "" && len(via) == 0 {
		along = subject
	}
	if along != "" {
		for _, p := range splitList(along) {
			r.Elements = append(r.Elements, elem(p, "along"))
		}
	}
	for _, v := range via {
		r.Elements = append(r.Elements, elem(v, "via"))
	}
	if to != "" {
		tl := splitList(to)
		for i, p := range tl {
			role := "via"
			if i == len(tl)-1 {
				role = "to"
			}
			r.Elements = append(r.Elements, elem(p, role))
		}
	}
	r.Elements = dropEmpty(r.Elements)
	if houseNo != "" && len(r.Elements) > 0 {
		last := &r.Elements[len(r.Elements)-1]
		if last.HouseNo == "" {
			last.HouseNo = strings.TrimPrefix(houseNo, "bis ")
		}
	}
	return r
}

var (
	// "bis Hausnummer 13 – 15", "jeweils zur Hausnummer 50, 54 und 56": keep the first number
	reHausnr     = regexp.MustCompile(`(?i)\b(?:jeweils\s+)?(?:zur?\s+)?Hausnummer(?:n)?\s+(\d{1,4}[a-z]?)(?:\s*[–-]\s*\d{1,4}[a-z]?|(?:\s*(?:,|und)\s*\d{1,3}[a-z]?\b)+)?`)
	reStreetLike = regexp.MustCompile(`^(?:In|Auf|An|Am|Zur|Zum|Zu|Im)\s+(?:der|dem|den|die)?\s*[A-ZÄÖÜ][\pL-]+$`)
	reTrailWord  = regexp.MustCompile(`(?i)(?:\s+(?:ab|bis|von|zur?|jeweils))+$`)
	reVom        = regexp.MustCompile(`(?i)(^|\s)vom\s+`)
	reHNName     = regexp.MustCompile(`^(?:(.*\S)\s+)?§HN(\w+)$`)
	// administrative unit before the route ("Stadt Crivitz:", "Gemeinde (Mark):")
	reAdminWord   = regexp.MustCompile(`^(?:Stadt|Gemeinde|Amt|Markt)\b\s*(?:\([^)]*\))?\s*:?\s*`)
	reRouteWord   = regexp.MustCompile(`\s(?:von|bis|über|in|ab|Abzweig)\s`)
	reAdminPrefix = regexp.MustCompile(`^(?:Stadt|Gemeinde|Amt|Markt)\b\s*(?:\([^)]*\))?\s*(?:([^:,()]*)[:,]\s*)?`)
)

// attachHouseNumbers turns the "§HN7" markers into house numbers on the
// right street: the street before ("Hans-Grade-Straße bis Hausnummer 1"),
// the street after for a start ("von Abzweig Hausnummer 19" of the street
// the row is about), or the street in the first cell.
func attachHouseNumbers(r *Route, subject string) {
	isStreet := func(e Element) bool {
		if e.Junction != "" || e.Border != "" || len(e.Names) == 0 {
			return false
		}
		for _, n := range e.Names {
			if strings.Contains(n, "§HN") {
				return false
			}
		}
		return true
	}
	var out []Element
	for i, e := range r.Elements {
		e.Text = strings.ReplaceAll(e.Text, "§HN", "Hausnummer ")
		no, street := "", ""
		for _, n := range e.Names {
			if m := reHNName.FindStringSubmatch(n); m != nil {
				no, street = m[2], m[1]
				street = strings.TrimSpace(reTrailWord.ReplaceAllString(street, ""))
				if strings.TrimSpace(reNoise.ReplaceAllString(street+" ", "")) == "" || strings.EqualFold(street, "bis") {
					street = "" // "bis Hausnummer 1"
				}
			}
		}
		if no == "" {
			out = append(out, e)
			continue
		}
		// other names here come from brackets ("Hausnummer 1 (Fuhrbetrieb
		// Fromm GmbH)"): a company, not the street
		e.Names = nil
		if street != "" {
			e.Names = []string{street}
		}
		if len(e.Names) == 0 {
			var src []string
			if e.Role == "from" || e.Role == "along" {
				for _, x := range r.Elements[i+1:] {
					if isStreet(x) {
						src = x.Names
						break
					}
				}
			} else {
				for k := len(out) - 1; k >= 0; k-- {
					if isStreet(out[k]) {
						src = out[k].Names
						break
					}
				}
			}
			if src == nil && subject != "" {
				src = []string{subject}
			}
			if src == nil {
				continue // nothing to tie it to
			}
			e.Names = src
		}
		e.HouseNo = no
		out = append(out, e)
	}
	r.Elements = out
	if len(out) == 1 && out[0].HouseNo != "" && !r.Whole {
		// "Schleyerstraße | bis Hausnummer 1": the street up to that number
		r.Whole = true
		r.Elements[0].Role = "along"
	}
}

// subjectOf turns the first cell into a street or ref ("" for generic words).
func subjectOf(road string) string {
	road = strings.TrimSpace(road)
	switch {
	case road == "", strings.HasPrefix(road, "Gemeindestraße"), strings.HasPrefix(road, "Kreisstraße "), road == "Haupthafenroute":
		if strings.HasPrefix(road, "Kreisstraße ") {
			return strings.TrimPrefix(road, "Kreisstraße ")
		}
		return ""
	}
	// "B 522 L 190" -> first ref; "L 169 Gemeindestraßen" -> "L 169"
	f := strings.Fields(road)
	if len(f) >= 2 && reRefL.MatchString(f[0]+" "+f[1]) {
		return f[0] + " " + f[1]
	}
	return road
}

// splitVonUeberBis splits "S von A über X, Y bis B" (outside parentheses).
func splitVonUeberBis(s string) (before, from string, via []string, to string, hasVon bool) {
	rest := s
	if i := indexTop(rest, "von "); i == 0 || i > 0 && (rest[i-1] == ' ' || rest[i-1] == ',') {
		before, rest, hasVon = rest[:i], rest[i+4:], true
	}
	body := rest
	if i := lastIndexTop(body, " bis "); i >= 0 {
		to = strings.TrimSpace(body[i+5:])
		body = body[:i]
	}
	if i := indexTop(body, " über "); i >= 0 {
		via = append(via, splitList(strings.ReplaceAll(body[i+6:], " über ", ", "))...)
		body = body[:i]
	}
	from = strings.TrimSpace(strings.Trim(body, " ,"))
	if !hasVon {
		// "S, von" missing: then everything before "bis" is from
		before = ""
	}
	return
}

func indexTop(s, sep string) int {
	depth := 0
	for i := 0; i+len(sep) <= len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
		}
		if depth == 0 && s[i:i+len(sep)] == sep {
			return i
		}
	}
	return -1
}

func lastIndexTop(s, sep string) int {
	last := -1
	depth := 0
	for i := 0; i+len(sep) <= len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
		}
		if depth == 0 && s[i:i+len(sep)] == sep {
			last = i
		}
	}
	return last
}

// splitList splits on commas, " und ", " in ", " – ", " nach " and "/"
// between names, outside parentheses.
func splitList(s string) []string {
	var out []string
	depth, last := 0, 0
	seps := []string{", ", " und ", " in ", " – ", " - ", " nach ", " weiter ", " auf ", " Ecke ", " bis "}
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
			continue
		case ')':
			depth--
			continue
		}
		if depth != 0 {
			continue
		}
		for _, sep := range seps {
			if strings.HasPrefix(s[i:], sep) {
				// keep "Magirusstraße 4 – 10" together
				if (sep == " – " || sep == " - ") && i > 0 && s[i-1] >= '0' && s[i-1] <= '9' {
					continue
				}
				out = append(out, s[last:i])
				last = i + len(sep)
				i = last - 1
				break
			}
		}
	}
	out = append(out, s[last:])
	var clean []string
	for _, p := range out {
		if p = strings.TrimSpace(strings.Trim(p, " ,;:")); p != "" {
			clean = append(clean, p)
		}
	}
	return clean
}

// elem reads one element: junction, refs, street names, house number.
func elem(s, role string) Element {
	e := Element{Text: s, Role: role}
	x := strings.TrimSpace(strings.ReplaceAll(s, "BAB ", "A "))
	if strings.HasPrefix(x, "(") && strings.HasSuffix(x, ")") {
		return e // a remark in brackets, not a place
	}
	x = strings.TrimSpace(reRichtung.ReplaceAllString(x, ""))
	x = strings.TrimSpace(reKVInstr.ReplaceAllString(x, ""))
	// "AK Böblingen-Hulb (Ausfahrt 24)", "AD Hockenheim": junctions too
	if m := reAKAD.FindStringSubmatch(x); m != nil {
		e.Junction = strings.TrimSpace(m[1])
		if r := reRefFind.FindString(x); r != "" && strings.HasPrefix(normRef(r), "A ") {
			e.Motorway = normRef(r)
		}
		return e
	}
	// "AS 49 (Rastatt-Nord)"
	if m := reASNoName.FindStringSubmatch(x); m != nil {
		e.Junction = strings.TrimSpace(m[1])
		return e
	}
	if strings.HasPrefix(x, "LG ") {
		e.Border = strings.TrimSpace(strings.TrimPrefix(x, "LG "))
		return e
	}
	if strings.HasPrefix(x, "BG ") || strings.HasPrefix(x, "Grenzübergang D/") {
		e.Border = "BG " + strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(x, "BG "), "Grenzübergang "))
		return e
	}
	if m := reAS.FindStringSubmatch(x + ","); m != nil && !reRefL.MatchString(strings.TrimSpace(m[2])) {
		e.Junction = strings.TrimSpace(strings.TrimRight(m[2], " ,"))
		if m[1] != "" {
			e.Motorway = normRef(m[1])
		} else if r := reRefFind.FindString(x); r != "" && strings.HasPrefix(normRef(r), "A ") {
			e.Motorway = normRef(r)
		}
		return e
	}
	// "A 8 (Merzig-Schwemlingen)": a junction written without "AS"
	if m := reAPlain.FindStringSubmatch(x); m != nil && !reRefFind.MatchString(m[2]) {
		e.Motorway, e.Junction = normRef(m[1]), strings.TrimSpace(m[2])
		return e
	}
	// names: text outside and inside parentheses; "/" separates alternatives
	var cands []string
	// road refs anywhere in the text are elements of their own
	for _, r := range reRefFind.FindAllString(x, -1) {
		cands = appendUniq(cands, normRef(r))
	}
	x = strings.TrimSpace(reRefFind.ReplaceAllString(x, ""))
	x = strings.TrimSpace(reKreisel.ReplaceAllString(x, ""))
	inner := ""
	if i := strings.Index(x, "("); i >= 0 {
		if j := strings.LastIndex(x, ")"); j > i {
			inner = x[i+1 : j]
			x = strings.TrimSpace(x[:i] + " " + x[j+1:])
		}
	}
	for _, part := range append([]string{x}, strings.Split(inner, ",")...) {
		for _, p := range strings.Split(part, "/") {
			p = strings.TrimSpace(reRefFind.ReplaceAllString(p, ""))
			p = strings.Trim(p, " ,/")
			// "In der Mark", "Auf dem Tigge": the words noise strips can be the
			// street name itself, so keep the capitalised original as well
			if reStreetLike.MatchString(p) && !reRefL.MatchString(p) {
				cands = appendUniq(cands, p)
			} else if m := reHouse.FindStringSubmatch(p); m != nil && reStreetLike.MatchString(m[1]) {
				cands = appendUniq(cands, m[1]) // "Auf Herdenen 33"
			}
			for {
				q := reNoise.ReplaceAllString(p, "")
				if q == p {
					break
				}
				p = strings.TrimSpace(q)
			}
			if p == "" {
				continue
			}
			p = strings.TrimSpace(reTrailJunk.ReplaceAllString(p, ""))
			p = strings.TrimSpace(rePrefixJunk.ReplaceAllString(p, ""))
			p = strings.TrimSpace(reGemeinde.ReplaceAllString(p, ""))
			if m := reHouse.FindStringSubmatch(p); m != nil && !reRefL.MatchString(p) {
				if e.HouseNo == "" && part == x {
					e.HouseNo = strings.ReplaceAll(m[2], " ", "")
				}
				p = m[1]
			}
			if reRefL.MatchString(p) {
				p = normRef(p)
			}
			cands = appendUniq(cands, p)
		}
	}
	e.Names = cands
	return e
}

// normRef writes refs as OSM does in Germany: "L 1361", "St 2443", "A 7".
func normRef(r string) string {
	r = strings.TrimSpace(strings.ReplaceAll(r, "BAB", "A"))
	i := strings.IndexAny(r, "0123456789")
	if i <= 0 {
		return r
	}
	return strings.TrimSpace(r[:i]) + " " + r[i:]
}

func appendUniq(s []string, v string) []string {
	for _, x := range s {
		if x == v {
			return s
		}
	}
	return append(s, v)
}

// dropEmpty removes elements that name nothing ("Abzweig" alone).
func dropEmpty(es []Element) []Element {
	var out []Element
	for _, e := range es {
		var names []string
		for _, n := range e.Names {
			if len([]rune(n)) >= 3 && !noiseWord[strings.ToLower(n)] {
				names = append(names, n)
			}
		}
		e.Names = names
		if e.Junction != "" || e.Border != "" || len(e.Names) > 0 {
			out = append(out, e)
		}
	}
	if len(out) > 0 && len(es) > 0 {
		out[len(out)-1].Role = es[len(es)-1].Role
		if out[len(out)-1].Role != "to" && len(out) > 1 {
			out[len(out)-1].Role = "to"
		}
	}
	return out
}

var noiseWord = map[string]bool{"rechts ab": true, "links ab": true, "rechts abbiegen": true, "links abbiegen": true,
	"dort links": true, "dort rechts": true, "kreuz": true, "rechts": true, "links": true, "weiter": true, "gerade": true, "geradeaus": true,
	"kvp": true, "wendehammer": true, "gemeindeverbindungsstraße": true, "gemeindestraße": true, "ortsdurchfahrt": true,
	"erste ausfahrt": true, "zweite ausfahrt": true, "dritte ausfahrt": true, "vierte ausfahrt": true,
	"abzweig": true, "anschluss": true, "einmündung": true, "übergang": true,
	"kreisverkehr": true, "kreisverkehrsplatz": true, "kreisel": true, "auffahrt": true, "ausfahrt": true,
	"abfahrt": true, "zufahrt": true, "kreuzung": true, "ausbauende": true, "zubringer": true, "nebenstrecke": true}

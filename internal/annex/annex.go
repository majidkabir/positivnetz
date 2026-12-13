// Package annex parses the annex (Anlage zu § 2 Abs. 1) of the
// LKWÜberlStVAusnV from the official gesetze-im-internet.de XML.
package annex

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
)

// Annex is one version of the annex.
type Annex struct {
	Stand      string     `json:"stand"`      // e.g. "Zuletzt geändert durch Art. 1 V v. 18.11.2026 I Nr. 345"
	Fundstelle string     `json:"fundstelle"` // e.g. "BGBl. 2026 I Nr. 345, S. 3 – 105"
	Tables     []Table    `json:"tables"`
	Footnotes  []Footnote `json:"footnotes"`
}

// Table is one table of the annex with the heading that precedes it.
type Table struct {
	N       int      `json:"n"`       // 1-based position in the annex
	Section string   `json:"section"` // heading, e.g. "Nachgeordnetes Streckennetz Bayern"
	Kind    string   `json:"kind"`    // autobahn, bundesstrasse, land, autohof, rastplatz
	Land    string   `json:"land,omitempty"`
	Header  []string `json:"header"`
	Rows    []Row    `json:"rows"`
}

// Row is one table row.
type Row struct {
	N         int      `json:"n"` // 1-based row number in its table (body rows only)
	Cells     []string `json:"cells"`
	Footnotes []int    `json:"footnotes,omitempty"` // FnZ numbers referenced in the row

	fnIDs []string
}

// Footnote is a footnote of the annex.
type Footnote struct {
	N    int    `json:"n"`
	Text string `json:"text"`
}

var ws = regexp.MustCompile(`[\s\x{00a0}\x{2007}\x{202f}]+`)

func clean(s string) string { return strings.TrimSpace(ws.ReplaceAllString(s, " ")) }

// Parse reads a full gesetze-im-internet.de XML document (all norms of the
// regulation) and returns the annex.
func Parse(r io.Reader) (*Annex, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	d := xml.NewDecoder(bytes.NewReader(data))
	d.Strict = false
	d.Entity = xml.HTMLEntity
	d.AutoClose = xml.HTMLAutoClose

	var (
		a         Annex
		stack     []string
		inAnnex   bool
		normDepth int
		text      strings.Builder // text outside tables (headings, Fundstelle)
		cell      *strings.Builder
		row       *Row
		table     *Table
		inHead    bool
		heading   string
		fnIDs     = map[string]int{} // footnote ID -> FnZ
		rowFnIDs  []string
		fnText    *strings.Builder
		fnZ       int
		fnID      string
		stand     strings.Builder
		meta      string
	)
	enbez := ""
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("xml: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			name := t.Name.Local
			stack = append(stack, name)
			switch name {
			case "norm":
				normDepth = len(stack)
				enbez = ""
			case "enbez", "standkommentar":
				meta = name
			case "table":
				if !inAnnex {
					continue
				}
				h := clean(text.String())
				if i := strings.Index(h, "Fundstelle:"); i >= 0 {
					f := strings.TrimSuffix(strings.TrimSpace(h[i+len("Fundstelle:"):]), ")")
					if j := strings.Index(f, ")"); j >= 0 {
						f = f[:j]
					}
					a.Fundstelle = clean(f)
					h = ""
				}
				if h != "" {
					heading = strings.TrimSuffix(h, ":")
				}
				text.Reset()
				a.Tables = append(a.Tables, Table{N: len(a.Tables) + 1, Section: heading})
				table = &a.Tables[len(a.Tables)-1]
			case "thead":
				inHead = true
			case "row":
				if table != nil {
					row = &Row{}
					rowFnIDs = nil
				}
			case "entry":
				if row != nil {
					cell = &strings.Builder{}
				}
			case "BR":
				if cell != nil {
					cell.WriteByte(' ')
				} else {
					text.WriteByte(' ')
				}
			case "FnR":
				for _, at := range t.Attr {
					if at.Name.Local == "ID" && row != nil {
						rowFnIDs = append(rowFnIDs, at.Value)
					}
				}
			case "Footnote":
				if inAnnex {
					fnText = &strings.Builder{}
					fnZ, fnID = 0, ""
					for _, at := range t.Attr {
						switch at.Name.Local {
						case "FnZ":
							fmt.Sscanf(at.Value, "%d", &fnZ)
						case "ID":
							fnID = at.Value
						}
					}
				}
			}
		case xml.EndElement:
			name := t.Name.Local
			switch name {
			case "enbez":
				meta = ""
			case "standkommentar":
				meta = ""
				if a.Stand == "" && strings.HasPrefix(clean(stand.String()), "Zuletzt geändert") {
					a.Stand = clean(stand.String())
				}
				stand.Reset()
			case "metadaten":
				if enbez == "Anlage" {
					inAnnex = true
				}
			case "entry":
				if cell != nil && row != nil {
					row.Cells = append(row.Cells, clean(cell.String()))
					cell = nil
				}
			case "row":
				if row != nil && table != nil {
					if inHead {
						table.Header = row.Cells
					} else {
						row.N = len(table.Rows) + 1
						row.fnIDs = rowFnIDs
						table.Rows = append(table.Rows, *row)
					}
					row = nil
				}
			case "thead":
				inHead = false
			case "table":
				table = nil
			case "Footnote":
				if fnText != nil {
					a.Footnotes = append(a.Footnotes, Footnote{N: fnZ, Text: clean(fnText.String())})
					fnIDs[fnID] = fnZ
					fnText = nil
				}
			case "norm":
				if inAnnex && len(stack) == normDepth {
					inAnnex = false
				}
			}
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		case xml.CharData:
			s := string(t)
			switch {
			case meta == "enbez":
				enbez += strings.TrimSpace(s)
			case meta == "standkommentar":
				stand.WriteString(s)
			case !inAnnex:
			case fnText != nil:
				fnText.WriteString(s)
			case cell != nil:
				cell.WriteString(s)
			case table == nil:
				text.WriteString(s)
			}
		}
	}
	if len(a.Tables) == 0 {
		return nil, errors.New("annex: no tables found")
	}
	for ti := range a.Tables {
		for ri := range a.Tables[ti].Rows {
			r := &a.Tables[ti].Rows[ri]
			for _, id := range r.fnIDs {
				if z, ok := fnIDs[id]; ok {
					r.Footnotes = append(r.Footnotes, z)
				}
			}
			r.fnIDs = nil
		}
	}
	classify(&a)
	return &a, nil
}

func classify(a *Annex) {
	for i := range a.Tables {
		t := &a.Tables[i]
		first := ""
		if len(t.Header) > 0 {
			first = t.Header[0]
		}
		switch {
		case i == 0 && first == "Autobahn":
			t.Kind, t.Section = "autobahn", "Bundesautobahnen"
		case i == 1 && strings.HasPrefix(first, "Bundesstraße"):
			t.Kind, t.Section = "bundesstrasse", "Bundesstraßen"
		case strings.HasPrefix(t.Section, "Nachgeordnetes Streckennetz"):
			t.Kind = "land"
			t.Land = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(t.Section, "Nachgeordnetes Streckennetz"), " im"))
			if strings.Contains(t.Land, "Hamburger") {
				t.Land = "Hamburg"
			}
		case strings.HasPrefix(t.Section, "Fahrtstrecken zu Autohöfen"):
			t.Kind = "autohof"
			t.Land = between(t.Section, "(", ")")
		case strings.HasPrefix(t.Section, "Geeignete Rastplätze"):
			t.Kind = "rastplatz"
			t.Land = strings.TrimSpace(t.Section[strings.LastIndex(t.Section, " in ")+4:])
		default:
			t.Kind = "other"
		}
	}
}

func between(s, a, b string) string {
	i := strings.Index(s, a)
	j := strings.LastIndex(s, b)
	if i < 0 || j <= i {
		return ""
	}
	return s[i+len(a) : j]
}

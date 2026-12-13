package annex

import (
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Change is one row-level difference between two versions of the annex.
type Change struct {
	Type    string `json:"type"` // added, removed, changed, editorial
	Kind    string `json:"kind"`
	Land    string `json:"land,omitempty"`
	Section string `json:"section"`
	Old     *Ref   `json:"old,omitempty"`
	New     *Ref   `json:"new,omitempty"`
}

// Ref points at one row of one version of the annex.
type Ref struct {
	Table int      `json:"table"`
	Row   int      `json:"row"`
	Cells []string `json:"cells"`
}

// RowText is the row as one comparable string.
func RowText(r Row) string { return strings.Join(r.Cells, " | ") }

// Loose is the row text without case, spaces and punctuation. Two rows with
// the same Loose text differ only editorially.
func Loose(r Row) string {
	return strings.Map(func(c rune) rune {
		switch {
		case unicode.IsSpace(c), unicode.IsPunct(c), c == '|', c == '–', c == '—':
			return -1
		}
		return unicode.ToLower(c)
	}, RowText(r))
}

func keyed(a *Annex) (keys []string, m map[string]*Table) {
	m = map[string]*Table{}
	seen := map[string]int{}
	for i := range a.Tables {
		t := &a.Tables[i]
		base := t.Kind + "\x00" + t.Section + "\x00" + strings.Join(t.Header, "\x00")
		k := base + "\x00" + strconv.Itoa(seen[base])
		seen[base]++
		keys = append(keys, k)
		m[k] = t
	}
	return keys, m
}

// Diff compares two versions of the annex row by row. Rows are matched by
// their exact text in order (longest common subsequence). A removed and an
// added row in the same place that name the same road, or share most words,
// are reported as one changed row.
func Diff(oldA, newA *Annex) []Change {
	oldKeys, oldM := keyed(oldA)
	newKeys, newM := keyed(newA)
	var out []Change
	done := map[string]bool{}
	for _, k := range newKeys {
		done[k] = true
		nt := newM[k]
		ot, ok := oldM[k]
		if !ok {
			ot = &Table{}
		}
		out = append(out, diffTable(ot, nt)...)
	}
	for _, k := range oldKeys {
		if !done[k] {
			out = append(out, diffTable(oldM[k], &Table{Kind: oldM[k].Kind, Land: oldM[k].Land, Section: oldM[k].Section})...)
		}
	}
	return out
}

func diffTable(ot, nt *Table) []Change {
	a, b := ot.Rows, nt.Rows
	n, m := len(a), len(b)
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if Loose(a[i]) == Loose(b[j]) {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else if lcs[i+1][j] >= lcs[i][j+1] {
				lcs[i][j] = lcs[i+1][j]
			} else {
				lcs[i][j] = lcs[i][j+1]
			}
		}
	}
	var out []Change
	var rem, add []Row
	flush := func() {
		out = append(out, pairUp(ot, nt, rem, add)...)
		rem, add = nil, nil
	}
	i, j := 0, 0
	for i < n || j < m {
		switch {
		case i < n && j < m && Loose(a[i]) == Loose(b[j]):
			flush()
			if RowText(a[i]) != RowText(b[j]) {
				out = append(out, Change{Type: "editorial", Kind: nt.Kind, Land: nt.Land, Section: nt.Section, Old: ref(ot, a[i]), New: ref(nt, b[j])})
			}
			i++
			j++
		case j < m && (i == n || lcs[i][j+1] >= lcs[i+1][j]):
			add = append(add, b[j])
			j++
		default:
			rem = append(rem, a[i])
			i++
		}
	}
	flush()
	return out
}

func ref(t *Table, r Row) *Ref { return &Ref{Table: t.N, Row: r.N, Cells: r.Cells} }

func pairUp(ot, nt *Table, rem, add []Row) []Change {
	meta := func(c Change) Change {
		c.Kind, c.Land, c.Section = nt.Kind, nt.Land, nt.Section
		if c.Kind == "" {
			c.Kind, c.Land, c.Section = ot.Kind, ot.Land, ot.Section
		}
		return c
	}
	type cand struct {
		i, j int
		s    float64
	}
	var cs []cand
	for i, r := range rem {
		for j, s := range add {
			sim := similarity(RowText(r), RowText(s))
			sameRoad := len(r.Cells) > 1 && r.Cells[0] != "" && r.Cells[0] == s.Cells[0]
			if sameRoad && sim >= 0.3 || sim >= 0.6 {
				if sameRoad {
					sim += 1
				}
				cs = append(cs, cand{i, j, sim})
			}
		}
	}
	sort.SliceStable(cs, func(x, y int) bool { return cs[x].s > cs[y].s })
	usedR, usedA := map[int]bool{}, map[int]bool{}
	var out []Change
	pairs := map[int]int{}
	for _, c := range cs {
		if usedR[c.i] || usedA[c.j] {
			continue
		}
		usedR[c.i], usedA[c.j] = true, true
		pairs[c.j] = c.i
	}
	for i, r := range rem {
		if !usedR[i] {
			out = append(out, meta(Change{Type: "removed", Old: ref(ot, r)}))
		}
	}
	for j, s := range add {
		if i, ok := pairs[j]; ok {
			out = append(out, meta(Change{Type: "changed", Old: ref(ot, rem[i]), New: ref(nt, s)}))
		} else {
			out = append(out, meta(Change{Type: "added", New: ref(nt, s)}))
		}
	}
	return out
}

// similarity is the Jaccard index of the word sets of a and b.
func similarity(a, b string) float64 {
	wa, wb := words(a), words(b)
	if len(wa) == 0 && len(wb) == 0 {
		return 1
	}
	inter := 0
	for w := range wa {
		if wb[w] {
			inter++
		}
	}
	return float64(inter) / float64(len(wa)+len(wb)-inter)
}

func words(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return r == ' ' || r == ',' || r == '(' || r == ')' || r == '|' || r == '/'
	}) {
		m[w] = true
	}
	return m
}

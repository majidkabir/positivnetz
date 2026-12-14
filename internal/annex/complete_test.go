package annex

import (
	"encoding/json"
	"html"
	"os"
	"regexp"
	"testing"
)

// TestCompleteAgainstXML checks the committed annex data against the
// official XML without using the parser: same number of table body rows, and
// exactly the same words (as a multiset), so no row or word is lost, added
// or changed.
func TestCompleteAgainstXML(t *testing.T) {
	for _, v := range []string{"2025-I-25", "2026-I-345"} {
		x, err := os.ReadFile("../../sources/" + v + "/BJNR614410011.xml")
		if err != nil {
			t.Fatal(err)
		}
		reTable := regexp.MustCompile(`(?s)<table\b.*?</table>`)
		reHead := regexp.MustCompile(`(?s)<thead.*?</thead>`)
		reRow := regexp.MustCompile(`<row\b`)
		reTag := regexp.MustCompile(`<[^>]+>`)
		reWord := regexp.MustCompile(`[\pL\pN_]+`)
		want := map[string]int{}
		rowsXML := 0
		for _, tb := range reTable.FindAll(x, -1) {
			body := reHead.ReplaceAll(tb, nil)
			rowsXML += len(reRow.FindAll(body, -1))
			for _, w := range reWord.FindAllString(html.UnescapeString(string(reTag.ReplaceAll(body, []byte(" ")))), -1) {
				want[w]++
			}
		}
		b, err := os.ReadFile("../../data/annex/" + v + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var a Annex
		if err := json.Unmarshal(b, &a); err != nil {
			t.Fatal(err)
		}
		got := map[string]int{}
		n := 0
		for _, tb := range a.Tables {
			for _, r := range tb.Rows {
				n++
				for _, c := range r.Cells {
					for _, w := range reWord.FindAllString(c, -1) {
						got[w]++
					}
				}
			}
		}
		if n != rowsXML {
			t.Errorf("%s: %d rows in the data, %d in the official XML", v, n, rowsXML)
		}
		for w, c := range want {
			if got[w] != c {
				t.Errorf("%s: word %q %d times in the XML, %d in the data", v, w, c, got[w])
			}
		}
		for w, c := range got {
			if want[w] == 0 {
				t.Errorf("%s: word %q (%d) in the data but not in the XML", v, w, c)
			}
		}
	}
}

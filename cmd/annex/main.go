// Command annex parses every version in sources/ into data/annex/*.json and
// writes the row-level changes between consecutive versions to data/changes/
// and a readable German summary to changes/.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/majidkabir/positivnetz/internal/annex"
)

func main() {
	src := flag.String("sources", "sources", "folder with one subfolder per version")
	out := flag.String("out", ".", "repository root to write data/ and changes/ into")
	flag.Parse()

	dirs, err := filepath.Glob(filepath.Join(*src, "*", "BJNR614410011.xml"))
	if err != nil || len(dirs) == 0 {
		log.Fatalf("no sources found in %s", *src)
	}
	sort.Strings(dirs) // folder names start with the year, so this is chronological
	var versions []string
	var annexes []*annex.Annex
	for _, f := range dirs {
		v := filepath.Base(filepath.Dir(f))
		fh, err := os.Open(f)
		if err != nil {
			log.Fatal(err)
		}
		a, err := annex.Parse(fh)
		fh.Close()
		if err != nil {
			log.Fatalf("%s: %v", f, err)
		}
		versions = append(versions, v)
		annexes = append(annexes, a)
		writeJSON(filepath.Join(*out, "data", "annex", v+".json"), a)
		log.Printf("%s: %d tables, %d rows", v, len(a.Tables), countRows(a))
	}
	for i := 1; i < len(annexes); i++ {
		ch := annex.Diff(annexes[i-1], annexes[i])
		name := versions[i-1] + "_" + versions[i]
		writeJSON(filepath.Join(*out, "data", "changes", name+".json"), ch)
		md := summary(versions[i-1], versions[i], annexes[i-1], annexes[i], ch)
		p := filepath.Join(*out, "changes", versions[i]+".md")
		must(os.MkdirAll(filepath.Dir(p), 0o755))
		must(os.WriteFile(p, []byte(md), 0o644))
		log.Printf("%s: %d changes", name, len(ch))
	}
}

func countRows(a *annex.Annex) int {
	n := 0
	for _, t := range a.Tables {
		n += len(t.Rows)
	}
	return n
}

func writeJSON(path string, v any) {
	must(os.MkdirAll(filepath.Dir(path), 0o755))
	b, err := json.MarshalIndent(v, "", " ")
	must(err)
	must(os.WriteFile(path, append(b, '\n'), 0o644))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

var kindTitle = map[string]string{
	"autobahn":      "Bundesautobahnen",
	"bundesstrasse": "Bundesstraßen",
	"land":          "Nachgeordnetes Streckennetz",
	"autohof":       "Fahrtstrecken zu Autohöfen",
	"rastplatz":     "Geeignete Rastplätze",
}

func group(c annex.Change) string {
	t := kindTitle[c.Kind]
	if c.Land != "" {
		t += " " + c.Land
	}
	return t
}

func cells(r *annex.Ref) string {
	var parts []string
	for _, c := range r.Cells {
		if c != "" {
			parts = append(parts, c)
		}
	}
	return strings.Join(parts, " — ")
}

func summary(oldV, newV string, oldA, newA *annex.Annex, ch []annex.Change) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Änderungen am Lang-Lkw-Positivnetz: %s\n\n", newA.Fundstelle)
	fmt.Fprintf(&b, "Vergleich der Anlage zu § 2 Abs. 1 LKWÜberlStVAusnV, Zeile für Zeile:\n\n")
	fmt.Fprintf(&b, "- **Vorher:** %s (`%s`), %d Zeilen\n", oldA.Fundstelle, oldV, countRows(oldA))
	fmt.Fprintf(&b, "- **Nachher:** %s (`%s`), %d Zeilen\n\n", newA.Fundstelle, newV, countRows(newA))
	fmt.Fprintf(&b, "Automatisch erzeugt. Verbindlich ist allein der Verordnungstext: ")
	fmt.Fprintf(&b, "<https://www.gesetze-im-internet.de/lkw_berlstvausnv/anlage.html>. ")
	fmt.Fprintf(&b, "„Geändert“ heißt: eine Zeile wurde entfernt und an derselben Stelle eine ähnliche Zeile eingefügt.\n\n")

	type cnt struct{ add, rem, chg, ed int }
	counts := map[string]*cnt{}
	var order []string
	for _, c := range ch {
		g := group(c)
		if counts[g] == nil {
			counts[g] = &cnt{}
			order = append(order, g)
		}
		switch c.Type {
		case "added":
			counts[g].add++
		case "removed":
			counts[g].rem++
		case "changed":
			counts[g].chg++
		case "editorial":
			counts[g].ed++
		}
	}
	b.WriteString("## Übersicht\n\n| Teil der Anlage | neu | geändert | entfallen | nur redaktionell |\n|---|---:|---:|---:|---:|\n")
	var ta, tc, tr, te int
	for _, g := range order {
		c := counts[g]
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %d |\n", g, c.add, c.chg, c.rem, c.ed)
		ta, tc, tr, te = ta+c.add, tc+c.chg, tr+c.rem, te+c.ed
	}
	fmt.Fprintf(&b, "| **Summe** | **%d** | **%d** | **%d** | **%d** |\n\n", ta, tc, tr, te)
	b.WriteString("„Nur redaktionell“: gleiche Wörter, nur Leerzeichen, Satzzeichen oder Groß-/Kleinschreibung anders. Diese Zeilen stehen je Abschnitt aufklappbar am Ende.\n\n")

	for _, g := range order {
		fmt.Fprintf(&b, "## %s\n\n", g)
		for _, c := range ch {
			if group(c) != g {
				continue
			}
			switch c.Type {
			case "added":
				fmt.Fprintf(&b, "- **neu** (Tab. %d, Z. %d): %s\n", c.New.Table, c.New.Row, cells(c.New))
			case "removed":
				fmt.Fprintf(&b, "- **entfallen** (vorher Tab. %d, Z. %d): %s\n", c.Old.Table, c.Old.Row, cells(c.Old))
			case "changed":
				fmt.Fprintf(&b, "- **geändert** (Tab. %d, Z. %d)\n  - vorher: %s\n  - jetzt: %s\n", c.New.Table, c.New.Row, cells(c.Old), cells(c.New))
			}
		}
		if n := counts[g].ed; n > 0 {
			fmt.Fprintf(&b, "\n<details><summary>%d nur redaktionell geänderte Zeilen</summary>\n\n", n)
			for _, c := range ch {
				if group(c) == g && c.Type == "editorial" {
					fmt.Fprintf(&b, "- Tab. %d, Z. %d: %s\n", c.New.Table, c.New.Row, cells(c.New))
				}
			}
			b.WriteString("\n</details>\n")
		}
		b.WriteString("\n")
	}
	return b.String()
}

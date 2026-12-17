# Check of every drawn section, 16.12.2026

**What was checked:** all 2,389 drawn sections: 115 Autobahn, 81 Bundesstraße on main roads, 2,155 Länder, and 38 Bundesstraße placed on a Land's streets. Data: OSM of 2026-12-13.

**Evidence:** for each drawn line, a small program (`internal/evidence`, which does not use the matcher) wrote down from the OpenStreetMap data:
- the road under the line every 250 m
- what lies at both ends (place, town, roads within 60 m)
- where each street or road number named in the regulation text really is, measured as distance from the line

**Reviewers:** 8 separate AI sessions, about 300 sections each, judged every section against the regulation's wording ([BRIEF.md](BRIEF.md)). They were not told how the map had rated each section, and they did not use a browser. No person has checked these verdicts. Every verdict and its reason is in [verdicts.json](verdicts.json).

## Result

| Map label before the check | Checked | correct | partly | wrong | unclear |
|---|---:|---:|---:|---:|---:|
| Autobahn, verortet | 102 | 94 | 7 | 1 | 0 |
| Autobahn, bitte prüfen | 13 | 13 | 0 | 0 | 0 |
| Bundesstraße (main roads), verortet | 78 | 68 | 8 | 1 | 1 |
| Bundesstraße (main roads), bitte prüfen | 3 | 2 | 0 | 1 | 0 |
| Länder, verortet | 1,354 | 1,114 | 190 | 38 | 12 |
| Länder, bitte prüfen | 801 | 447 | 241 | 93 | 20 |
| Bundesstraße placed on Land streets | 38 | 26 | 4 | 5 | 3 |
| **All** | **2,389** | **1,738** | **446** | **134** | **33** |

**Problems in the sections not rated correct:**
- runs partly on roads the text does not name: 240
- stops early, usually at the ramp or the first junction: 140
- an end in the wrong place: 99
- line in pieces, mostly whole-street ("gesamt") rows: 68
- other: 38
- a street of the same name in another place: 24
- names not in OSM: 12
- wrong town: 4

**Calibration:** on the 80 sections of the 15.12. sample (checked with Nominatim in a browser), this check agreed in 62 cases. Where it differed, it was mostly stricter (8 correct → partly, 1 correct → wrong); it was more lenient once (partly → correct).

## What the map does with it

`cmd/review` applies each verdict only to the exact line it was given for (geometry hash):
- **wrong:** the line is no longer drawn, and the section is listed as not placed with the reason.
- **partly:** the line is marked "bitte prüfen", with the problem.
- **correct / unclear:** the verdict is shown.

When a later OSM run draws a section differently, its old verdict is dropped and the section shows as not yet reviewed.

The check also turned up places where the regulation text itself looks wrong (postcodes, exit names, motorway numbers): see [../regulation-text-issues.md](../regulation-text-issues.md).

## Second round, same day

**Unclear sections:** the 33 sections the first round could not decide were looked up with Nominatim in a browser, one request per second, by a separate AI session. Result: 10 correct, 19 partly, 5 wrong, 2 still unclear.

**Matcher fixes:** after the fixes in #32, 197 lines were drawn differently or were new. Four fresh sessions reviewed them with the same brief, which now also counts separate pieces.

**What the map shows now:**

| | Sections |
|---|---:|
| drawn, correct | 1,836 |
| drawn, partly right | 408 |
| drawn, unclear | 4 |
| drawn, not yet reviewed | 4 |
| not drawn, judged wrong | 140 |
| not drawn, could not be placed | 227 |
| **all sections** | **2,619** |

## Third round: research of the open sections

After the review, 783 sections were still open: 416 drawn but judged partly right, wrong or unclear, and 367 the program could not place at all. Each was looked up the way a person would, by separate AI sessions: Nominatim (one request every 6.5 s or more per session), Google Maps, Bing Maps, Wikipedia junction lists, town and road-authority pages and company addresses. The sessions did not solve CAPTCHAs; where a site showed one, they used another source. Brief: [research/BRIEF.md](research/BRIEF.md).

For each section they wrote the points the road passes (start, roads in between, end) with sources. The map routes the line on OSM through those points (`data/overrides/overrides.json`). In the popup these sections say "einzeln zugeordnet" and list the sources.

- 766 sections placed this way (733 in the first pass, 33 more in a second pass on the hard ones).
- 17 could not be placed: gates, house numbers or names that no source has (for example "Tor 51" at Ford Köln, "Ebelingplatz" in Parchim).

Then fresh sessions, which had not seen the research, judged every new line with the same brief as above (evidence only, no browser): 851 lines, 647 correct, 167 partly, 25 unclear, 12 wrong (not drawn).

## Fixes after the research, 17.12.

Three problems with research placements showed up on the map (the A 33 near Paderborn was missing):
- Long motorways across Länder (A 33, A 20, A 5) could only be routed inside one Land extract and were not drawn. Federal sections are now also routed on the whole main-road network.
- Both carriageways of a dual road carry the same number; a point on the other carriageway made the line cross over at the next interchange and come back. The router may now use either carriageway.
- Where the named road is cut in OSM (the A 565 Rhine bridge in Bonn, a construction site, closed in OSM from June 2026 to April 2028), the router drew a detour through the city. Such stretches are now left as a gap, with the reason shown.

The 404 lines that changed were reviewed again by fresh sessions with the same brief: 302 correct, 73 partly, 24 unclear, 5 wrong.

**Lines that run back over themselves.** A research point placed a little past the turn a section takes (Borna: 400 m past the turn into Gewerbepark Borna-Ost) made the line run along a street and back. The review missed it, because the evidence listed the roads under a line, not that it turns back. Now:
- such stubs are cut from researched lines when they run along a road the rest of the line also uses, or along a road the text does not name; a stub along a named road the rest of the line does not use is an arm the text names and stays;
- the evidence has `km_doubled_back` for every line, and the brief says 0.3 km or more (a fifth of a short line) is at most partly unless the text names a spur or a way back. Less than that is junction geometry. All 344 lines that doubled back were reviewed again with this.

**Same input, same map.** A few short sections were drawn in one build and not in the next from the same OSM data: Go map order is random per run, and some lookups took the first of several equal candidates (house numbers found as a node and as a building, junctions of the same name, the far end of a street). Ties now break by id, and when a house number OSM has more than once gives no line, the other matches are tried. Repeated runs give byte-identical output.

The 113 lines that changed with this were reviewed again: 76 correct, 32 partly, 4 unclear, 1 wrong.

## What the map shows now

| | Sections |
|---|---:|
| drawn, correct | 2,283 |
| drawn, partly right | 266 |
| drawn, unclear | 46 |
| not drawn, judged wrong | 13 |
| not drawn, could not be placed | 11 |
| **all sections** | **2,619** |

More lines count as partly right than before because the review now sees lines that double back.

Some sections are judged only partly right because the regulation text itself is wrong or out of date (a misspelled street, a renamed road, a missing link road), so a correct line cannot follow the text to the letter. The research found 246 such hints; separate sessions checked each against a second source and confirmed 113 (93 errors, 7 gaps, 13 outdated entries): [../regulation-text-issues.md](../regulation-text-issues.md). Brief for that check: [research/VERIFY.md](research/VERIFY.md).

All of this is AI work. A person has not checked it.

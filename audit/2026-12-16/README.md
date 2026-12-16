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

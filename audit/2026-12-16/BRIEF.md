# Brief: check drawn road sections against the regulation text

You are an independent reviewer. The map at sootcase.org/positivnetz draws the roads that Germany's regulation (Anlage zur LKWÜberlStVAusnV) opens to longer trucks (Lang-Lkw). A program read each row of the regulation and drew it on OpenStreetMap roads. You did not build it. Judge each drawn section only on evidence. You are not told how the program rated its own result.

## Input
A JSON file with items. Each item:
- `text`: the regulation's wording for the section. Usually "von X über Y bis Z", plus postcode and town.
- `road_cell`: the row's first column (often the road the section is on).
- `km`: the drawn length.
- `line_parts`: how many pieces the line has. More than 1 means it has gaps.
- `runs`: the roads under the drawn line from start to end. Each run is `from_km`–`to_km` and the OSM road there (ref and/or name). `(Rampe)` and `(ohne Namen, motorway_link)` are ramps. `(ohne Namen, service)` and similar are unnamed roads. Bridge names like "A 1 Talbrücke X" are the same road.
- `km_not_on_any_road`: drawn length more than 40 m from any OSM road.
- `km_doubled_back`: how far the line runs back over itself (along a street and back the same way). The `runs` list does not show this. That stretch is drawn twice, so it is a stub, not part of a through route.
- `start` / `end`: the line's end points, with the nearest village or suburb (`place`), the nearest town (`town`) and all roads within 60 m.
- `names_in_osm`: streets and road numbers from the text, with how far the nearest OSM road of that name is from the drawn line (`nearest_m`) and near which place. 0–30 m means the line touches or follows it. Hundreds of metres or more means the line does not reach that street.
- `names_not_in_osm_nearby`: names from the text with no OSM road of that name within 30 km. They may be missing from OSM, spelled differently, or be a company or area name rather than a street.
- `note`: e.g. "main roads only" for Autobahn/Bundesstraße sections. Local streets at their ends are then missing from the evidence, so do not count that against them.

## Verdict for each item
- `correct`: the line runs on the roads the text names, in the order it names them, from where the text says it starts to where it says it ends (each end within about 300 m), with only short connecting pieces on other roads (ramps, roundabouts, junction links, a few hundred metres).
- `partly`: mostly right, but one end is clearly in the wrong place, or `km_doubled_back` is 0.3 or more (for a line under 1.5 km: more than a fifth of `km`) and the text does not name a dead-end spur or a way back there (tag `other`, say where); less than that is junction geometry, not a stub, or the text says the line should reach a named road or place and it doesn't (it stops early), or more than about a fifth of the length is on roads the text does not name.
- `wrong`: the line is mostly on other roads or in another place, or it misses most of the named roads.
- `unclear`: the evidence cannot decide. For example, the street names are not in OSM and nothing else in the text can be checked. Say exactly what would decide it (a place or street to look up).

Rules of thumb:
- A name in the text with `nearest_m` 0–40 is reached. If it is over 300 m away, the line does not use that street.
- For "X bis Hausnummer N", the end should be on X.
- Rows that name only one end ("Krieger Straße bis Abzweig Waldstraße"): if the line is on the street and ends at the named junction, that is `correct` even though the start is not stated.
- Postcodes: you cannot check them here. Use the `town` and `place` fields instead.
- Judge the text, not what would be sensible.

## Output
Write a JSON array to the output file named in your task:
`[{"id": "...", "verdict": "correct|partly|wrong|unclear", "why": "one short sentence of evidence", "problem": "short tag or empty"}]`

The `problem` tag, when not correct, is one of:
- `end_wrong_place`
- `stops_early`
- `off_named_roads`
- `wrong_street_same_name`
- `wrong_town`
- `gap`
- `names_not_in_osm`
- `other`

Write the file progressively, every 50 items, so nothing is lost. Do not change any other file. Do not use a browser or the internet; the evidence is all you need. Be honest about uncertainty.

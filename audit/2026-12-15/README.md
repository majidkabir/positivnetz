# Sample check of the Länder sections, 15.12.2026

**Question:** how often is a drawn Länder section really the road section the regulation describes?

**Sample:** 80 drawn sections, picked at random with a fixed seed (`sample.json`): 60 of the 799 marked "verortet, bitte prüfen" (approx) and 20 of the 1,355 marked "verortet" (matched). Data: OSM of 2026-12-13, build 2c8d196.

**Check:** a separate AI session that did not build the map and was not told each section's label. For six points evenly spaced along each line, it looked up the road under the point with Nominatim reverse geocoding (OpenStreetMap). Where needed, it measured the distance to the named street's geometry. It then compared the result with the regulation's wording and gave one verdict per section (`results.json`):
- correct
- partly: one end clearly off, or more than about a fifth on roads the text does not name
- wrong
- unclear

No person has checked these verdicts.

| Label on the map | Checked | correct | partly | wrong | unclear |
|---|---:|---:|---:|---:|---:|
| verortet (matched) | 20 | 19 | 1 | 0 | 0 |
| verortet, bitte prüfen (approx) | 60 | 39 | 17 | 3 | 1 |

**Reading:**
- About two thirds of "bitte prüfen" sections are fully right (95 % interval 52–76 %), and about 1 in 20 is wrong.
- "verortet" sections were right in 19 of 20 cases.
- The sample is small, so treat the numbers as rough.

**Typical faults:**
- a long row drawn only in part, with one end in the wrong place
- a stretch along a motorway or federal road the text does not name
- a street of the same name in a neighbouring town
- a named street bypassed

**Faults in the regulation text** (not the map): postcode 74129 where 74219 is meant; "A 7" for the Bad Neustadt exit, which is on the A 71.

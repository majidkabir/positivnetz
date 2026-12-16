# Check possible errors in the regulation text

You get a list of possible errors that research agents noticed in the
Lang-Lkw Positivnetz annex (LKWÜberlStVAusnV, BGBl. 2026 I Nr. 345). Each
entry has the section id, the regulation text, the agent's claim and its
sources. Your job: decide for each claim, independently, whether it is a
real error in the regulation text, using your own lookups.

## Rules
- Never invent. Look it up. A claim from memory alone is "not_confirmed".
- Use at least one source the research agent did not rely on, if you can:
  Nominatim (in your own Chrome tab, at least 6.5 s between requests),
  Google Maps, Wikipedia (junction lists), official pages (Land road
  authority, town website, Deutsche Post postcode search), WebSearch.
  Do not use WebFetch. Do not use api.openstreetmap.org. Overpass is down.
- Never touch other agents' Chrome tabs; close your own when done.
- OSM gaps are not text errors. "OSM tags it differently" is only a text
  error when an official or second independent source agrees.

## Verdicts
- "confirmed": the text is wrong and you found the right value in a
  source (typo in a name, wrong postcode, wrong road number, wrong
  junction name/number, a name that does not exist where the text puts it).
- "gap": the text is not wrong but leaves out a road needed to connect
  the named points. Only if clear from the map.
- "outdated": correct once, but the road was renamed/re-classified since.
- "not_confirmed": you could not confirm it, or it is only an OSM naming
  difference, or the claim is wrong.

## Output
Write a JSON list to your output file, one object per input entry, saving
after every 10:

  {"id": "...", "verdict": "confirmed|gap|outdated|not_confirmed",
   "im_text": "the words in the regulation, quoted exactly",
   "gemeint": "what is probably meant (German, short)",
   "beleg": "one German sentence: what the source shows",
   "source": "URL or exact source name"}

im_text, gemeint and beleg only for confirmed/gap/outdated. Keep German
short and plain. Reply at the end with counts per verdict.

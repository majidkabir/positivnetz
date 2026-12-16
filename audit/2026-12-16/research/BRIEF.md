# Brief: find where each section really runs (research like a person)

Germany's regulation on longer trucks (Anlage zur LKWÜberlStVAusnV) lists the roads they may use. The map at sootcase.org/positivnetz draws them on OpenStreetMap. The sections you are given are the ones the automatic placement got wrong, only partly right, or could not place at all. Find out where each one really runs, using the regulation text and real sources, and give waypoints so the program can draw it.

## Input
Your file holds items with:
- `text`: the regulation's wording. Usually "von A über B bis C", with postcode and town. "AS" = motorway exit, "AK"/"AD" = motorway junction, "LG" = Land border, "BG" = national border, "Abzweig" = junction, "Tor" = factory gate.
- `road_cell`: the row's road.
- `current`: whether it is drawn now.
- `problem`: why it was judged wrong.
- `current_line`: if drawn, its km, start, end and the roads under it.

## How to research (like a person with a browser)
1. Read the text and work out every place it names, in order.
2. Find each place. Use the person's Chrome through the Claude in Chrome tools: load them with ONE ToolSearch call, "select:mcp__claude-in-chrome__tabs_context_mcp,mcp__claude-in-chrome__tabs_create_mcp,mcp__claude-in-chrome__navigate,mcp__claude-in-chrome__javascript_tool,mcp__claude-in-chrome__get_page_text,mcp__claude-in-chrome__tabs_close_mcp". Call tabs_context_mcp first, work only in a NEW tab of your own, and close it at the end. You may also use WebSearch / WebFetch.
   - Nominatim, from a page on nominatim.openstreetmap.org, with fetch in javascript_tool: `https://nominatim.openstreetmap.org/search?format=jsonv2&q=Merianstraße 1, 50769 Köln&countrycodes=de&addressdetails=1` and `/reverse?format=jsonv2&lat=..&lon=..&zoom=17`. Several reviewers share this service: wait at least 6 seconds between your Nominatim requests.
   - Overpass, for the geometry of named roads near a point, from a page on overpass-api.de (e.g. https://overpass-api.de/api/status), with fetch POST to `https://overpass-api.de/api/interpreter` and body `data=[out:json][timeout:25];way["highway"]["name"="Merianstraße"](around:3000,51.02,6.95);out geom;` (or `["ref"="L 168"]`). Wait at least 15 seconds between your Overpass requests, keep the around-radius small (≤ 5000 m), and stop and wait a minute if you get 429/504.
   - Company or site pages, plant gates ("Tor 51"), logistics centres, industrial estates: web search, the company's own site (directions/Anfahrt pages often give the gate address), or the town's site.
   - openstreetmap.org pages in the tab are fine for looking. Do NOT use api.openstreetmap.org/api/0.6/... to read data: that editing API's usage policy discourages downloads. Use Overpass or Nominatim instead.
   - Never solve a CAPTCHA, never get around a block, never sign in anywhere, never enter personal data.
3. Decide the route: the roads the text names, in its order, from its start to its end, on real roads. A missing start ("Krieger Straße bis Abzweig Waldstraße") is often the end of the row before in the same table, or where the street meets a federal road. Only use that if a source or the street layout really decides it.
4. Write waypoints, each on the road (within about 30 m of it), ordered from start to end:
   - the start point
   - at least one point on every named road, in the middle of the stretch used
   - extra points about every 10 km on long routes, so the line cannot take a shortcut on other roads
   - the end point (for a house number: the point on the street in front of it)

## Never invent
If the sources do not decide where a section starts or ends, do not guess. Mark it `cannot_determine` and say exactly what is missing. A regulation that names only one end, with the street going on both ways and nothing else to decide it, is `cannot_determine`.

## Output
A JSON array written to the output file named in your task, saved after every 5 items:
```
[{"id": "...",
  "result": "placed" | "cannot_determine",
  "points": [{"lat": 51.0, "lon": 6.9, "label": "Start: A 1 AS Köln-Niehl"}, ...],
  "roads": ["L 168", "Merianstraße"],   (plain names or road numbers only, no remarks in brackets)
  "sources": ["https://...", "..."],
  "note": "one or two sentences: what you found and how sure you are",
  "regulation_issue": "if the text itself seems wrong (postcode, name, road number), say so with the source; else empty"}]
```
Use 6 decimals for coordinates. For "sources", give the pages that decided the start, end or route; Nominatim/Overpass results count, as their URL. Change no other files, touch no repository, and do not visit anything about any employer.

## Second try (retry-N.json)
Items in retry-N.json were marked cannot_determine by an earlier agent.
Each has `earlier_research` (what that agent found and what was missing)
and sometimes `issue_check` (a separate check of a possible text error,
which may show that a name the earlier agent could not find does exist).
Start from these, look again with other sources (Google Maps, Bing,
Wikipedia lists, town and road-authority pages, company imprints, Mapillary
or OSM map views), and place the section if you now can. If it still cannot
be decided, keep cannot_determine and say exactly what is missing.

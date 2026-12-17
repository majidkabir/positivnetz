# Comparison with the BMV's official map (17.12.2026)

The Federal Ministry for Transport publishes an overview map of the
Positivnetz: <https://www.bmv.de/SharedDocs/DE/Anlage/StV/positivnetz-lang-lkw.pdf>.
Its title says *Positivnetz LangLkw gem. 13. ÄVO auf BFStr*, its legend
box is dated 22.08.2025: it shows the network of the **13th** amending
ordinance, mainly on federal roads (other roads only "in Einzelfällen",
as thin dashed lines). Our map is built from the current text, BGBl.
2026 I Nr. 345 (14th amendment). So differences are expected; the point
was to find the ones that are our errors.

The PDF is not stored in this repository.

## Method

- The map is one raster image (3246 × 4725 px). The green network
  lines were cut out by colour at half size.
- The image was aligned with our federal lines (UTM 32, quadratic fit):
  98.5 % of our federal points lie within 5 px of the green lines,
  median 0.5 px; 1 px is about 0.42 km.
- Differences longer than about 5 km at a tolerance of 7 px (≈ 3 km):
  28 stretches drawn by the BMV but not by us (A), 27 of our lines on
  motorways or federal roads that the BMV map does not draw (B).
- Each difference was checked by an AI agent against the current text,
  the text of the 13th amendment (BGBl. 2025 I Nr. 25, in
  `sources/`), our sections, OSM and, where needed, the PDF itself at
  500 %. Its claims of our errors were then checked again before fixing.
  None of this was checked by a person.

## Results

A (BMV map, not ours): 6 our errors (three faults),
20 not decided, 2 drawing details.
B (ours, not BMV map): 11 changed since the 13th
amendment, 14 drawing details, 2 not
decided, and one of our errors (B09) found while checking.

**Fixed (#56):**
- A 61 ended at Kreuz Frankenthal, the first place it meets the A 6;
  the row ends at the *Autobahndreieck Hockenheim AS 65*. About 37 km
  were missing.
- B 327 (Morbach – *Übergang B 50, Hirschfeld*) ended at Hinzerath, and
  B 50 (Rheinböllen – *Übergang zur B 327, Hirschfeld*) near Kirchberg:
  both now end at Hirschfeld, closing a gap of about 21 km.
- The researched placement of Niedersachsen table 13 row 180 (B 72,
  B 69, B 214, B 239 to the border with Nordrhein-Westfalen) had its
  last points in Nordrhein-Westfalen, outside the Land's data, so it
  failed and the old, shorter line stayed. It now ends at the border.

**Not decided, worth a closer look:**
- 20 stretches the BMV map draws although **neither** text has a
  row covering them, e.g. about 104 km of B 5/B 199/B 200 between Husum,
  Niebüll and Flensburg. Most continue a row past its end point. They
  are not our errors by the text; why the BMV map draws them is not known.
- B 252 Brakel – Steinheim (t14/r597): the row says *Abschnitte 74 bis
  80 von B 64 bis L 616*. We draw the 19 km from the B 64; the BMV map
  only about 2 km near Steinheim. It depends on what the road sections
  74–80 are, which we could not check.
- B 51 into Münster (t14/r548): *von B 51* names no place; we start at
  Telgte, the BMV map only near Münster.
- A18: *über B8 bis km 30,350 der St 2315* (Marktheidenfeld) – where
  km 30.350 is could not be checked.

### A: drawn by the BMV, not by us

| # | km | Stretch | Verdict | |
|---|---:|---|---|---|
| A01 | 104.4 | B 5 Tönning–Husum–Niebüll, B 199 Niebüll–Leck–A 7 (Flensburg-Harrislee), B 200 Husum–Wanderup (Nordfriesland) | not decided |  |
| A02 | 14.4 | B 72 Friesoythe (Kreuzung B 72/B 401) – Garrel – Cloppenburg | our error | fixed (placement of t13/r180 repaired) |
| A03 | 13.9 | B 19 Aalen – Oberkochen – Königsbronn – Heidenheim (parallel to A 7) | not decided |  |
| A04 | 12.7 | A 61 Kreuz Frankenthal – Mutterstadt – Speyer (Rhine bridge) – Dreieck Hockenheim | our error | fixed (A 61 to Dreieck Hockenheim) |
| A05 | 10.6 | L 20 Dallgow/Seeburg – Falkensee – Schönwalde – A 10 (Havelland, Brandenburg) | not decided |  |
| A06 | 9.7 | B 1 Lippstadt (B 55) – Erwitte-Bökenförde – Geseke (L 549) | not decided |  |
| A07 | 9.3 | L 572 Stadtlohn – Ahaus (south of Barler Straße), Kreis Borken | not decided |  |
| A08 | 8.9 | B 1 Hildesheim – Groß Escherde – B 3 (Elze direction) | not decided |  |
| A09 | 8.9 | Dashed 'sonstige Straßen' line A 4 (Engelskirchen) – Gummersbach area (L 302/L 306/L 196), Oberbergischer Kreis | not decided |  |
| A10 | 8.4 | L 20 Nossentiner Hütte – Jabel (north of A 19 AS Malchow), Mecklenburgische Seenplatte | not decided |  |
| A11 | 8.4 | A 61 Kreuz Frankenthal – Ludwigshafen-Oggersheim (A 650) – Mutterstadt (A 65) | our error | fixed (A 61 to Dreieck Hockenheim) |
| A12 | 8.0 | B 239 Rehden (B 214) – Wagenfeld – LG Niedersachsen/Nordrhein-Westfalen | our error | fixed (placement of t13/r180 repaired) |
| A13 | 8.0 | Bad Salzuflen – Schötmar (L 805/L 712/B 239 'Am Zubringer'), Kreis Lippe | not decided |  |
| A14 | 7.6 | A 46 east of AS Bestwig (71) to Olsberg/Nuttlar (B 7/B 480n) | not decided |  |
| A15 | 7.6 | A 1 south of AK Saarbrücken to Saarbrücken-Von-der-Heydt/Burbach (Malstatt) | not decided |  |
| A16 | 6.8 | B 412 Burgbrohl – Brohl-Lützing (B 9), east of A 61 AS Niederzissen | not decided |  |
| A17 | 6.3 | A 60 Wittlich – Hupperath – AD Wittlich (A 1) | drawing detail of the BMV map |  |
| A18 | 5.9 | B 8 / St 2315 from A 3 AS Marktheidenfeld north through Marktheidenfeld to Hafenlohr | not decided |  |
| A19 | 5.5 | B 5 Heide (A 23 end) south to the B 431 junction near Epenwöhrden/Meldorf | not decided |  |
| A20 | 5.1 | A 26 east of AS Horneburg towards Buxtehude/Jork | not decided |  |
| A21 | 5.1 | L 44 Neuenhaus/Esche – north towards L 46 (Grafschaft Bentheim) | not decided |  |
| A22 | 4.2 | A 8 Rosenheim – Bernau (Chiemsee) | drawing detail of the BMV map |  |
| A23 | 3.8 | B 67 from A 3 AS Rees towards Rees town | not decided |  |
| A24 | 3.8 | B 50/B 327 (shared) Hirschfeld (Hunsrück) – Lautzenhausen (Hahn), part of B 327 Morbach – Hirschfeld | our error | fixed (B 327 and B 50 now meet at Hirschfeld) |
| A25 | 3.8 | L 613 (Moosbronner Straße) north-east of Gaggenau | not decided |  |
| A26 | 3.4 | B 56 Jülich (A 44) – Niederzier-Krauthausen | not decided |  |
| A27 | 3.4 | B 89 east of Sonneberg (towards Steinach) | not decided |  |
| A28 | 3.4 | A 61 Speyer (Rhine bridge) – Dreieck Hockenheim | our error | fixed (A 61 to Dreieck Hockenheim) |

### B: drawn by us, not by the BMV

| # | km off | Stretch | Row | Verdict | |
|---|---:|---|---|---|---|
| B01 | 76.9 | A 49 AS Gudensberg – Schwalmstadt – Ohmtal-Dreieck (A 5) | t1/r41/s1 | changed since the 13th amendment |  |
| B02 | 35.5 | Row via A 37/B 3/B 188/B 4 then K 7 Wesendorf/Wahrenholz – Hankensbüttel (An den Fischteichen 5); also short B 188 pieces at Burgdorf | t13/r155/s1 | drawing detail of the BMV map |  |
| B03 | 27.5 | B 50 KVP Platten (Hochmoselübergang) – Abzweig B 327 near Hinzerath/Hundheim (Morbach) | t2/r35/s1 | changed since the 13th amendment |  |
| B04 | 22.4 | Lastrup – Ortsumgehung Lindern – Zur Radde – Oldenburger Straße – Ortsumgehung Werlte – Sögeler Straße (Länder/Gemeinde roads), end of the Cloppenburg–Werlte row | t13/r29/s1 | drawing detail of the BMV map |  |
| B05 | 16.5 | B 252 (Ostwestfalenstraße) Brakel (B 64) – Nieheim – Steinheim (L 616 Hegge) | t14/r597/s1 | not decided |  |
| B06 | 14.8 | B 191 Malk Göhren – Dömitz (MV/Niedersachsen border at the Elbe) | t2/r56/s3 | drawing detail of the BMV map |  |
| B07 | 14.8 | B 56 Gangelt (Schierwaldenrath) – Selfkant (Millen) – border D/NL | t14/r738/s1 | changed since the 13th amendment |  |
| B08 | 13.1 | B 3 / B 188 Burgdorf – Dachtmissen (towards Uetze) | t13/r251/s1 | drawing detail of the BMV map |  |
| B09 | 12.3 | B 327 (Hunsrückhöhenstraße) Morbach – junction with B 50 at Hundheim | t2/r88/s2 | changed since the 13th amendment | fixed (B 327 now runs on to Hirschfeld) |
| B10 | 10.6 | A 66 Rothenbergen (Gründau) – Altenhaßlau (Linsengericht), near Gelnhausen | t1/r50/s2 | drawing detail of the BMV map |  |
| B11 | 9.3 | A 14 LG Mecklenburg-Vorpommern/Brandenburg – AS Karstädt | t1/r14/s1 | changed since the 13th amendment |  |
| B12 | 8.9 | B 1/B 5 from A 10 AS Berlin-Hellersdorf west to Gewerbestraße/Industriestraße 1 (UPS), Dahlwitz-Hoppegarten | t5/r24/s1 | changed since the 13th amendment |  |
| B13 | 8.9 | B 51 Telgte – Münster ring to Abzweig Albersloher Weg | t14/r548/s1 | not decided |  |
| B14 | 8.4 | B 47 from LG RP/HE – B 44 towards Bürstadt – local streets to the biogas plant | t11/r106/s1 | changed since the 13th amendment |  |
| B15 | 6.8 | B 54 Gronau (A 31 AS Gronau/Ochtrup) – border D/NL | t14/r343/s1 | drawing detail of the BMV map |  |
| B16 | 5.9 | B 54 (Nordlippering) Werne, L 518 – L 507 | t14/r752/s1 | changed since the 13th amendment |  |
| B17 | 5.1 | A 8 near Neunkirchen / A 6 junction (Saarland) | t1/r8/s1 | drawing detail of the BMV map |  |
| B18 | 4.6 | Süd-Ost-Umgehungsstraße Rain (municipal road) after B 16 AS Rain-Ost | t4/r11/s1 | drawing detail of the BMV map |  |
| B19 | 3.8 | L 53 Sögeler Straße Ostenwalde – Werlte (end of the A 31 Haren – Werlte row) | t13/r234/s1 | drawing detail of the BMV map |  |
| B20 | 3.0 | A 10 eastern Berliner Ring near Mehrow (Ahrensfelde) | t1/r10/s1 | drawing detail of the BMV map |  |
| B21 | 3.0 | B 51 (Bremer Straße) Haaren – Große Heide, Ostercappeln, between A 33 end and B 65 | t13/r247/s1 | drawing detail of the BMV map |  |
| B22 | 2.5 | A 1 near Bargteheide (53.67 N) and near Kamen (51.58 N) | t1/r1/s1 | drawing detail of the BMV map |  |
| B23 | 2.5 | A 864 Dreieck Bad Dürrheim (A 81) – Donaueschingen (B 27) | t1/r103/s1 | changed since the 13th amendment |  |
| B24 | 2.5 | B 6 Hannover-Herrenhausen – Bornumer Straße (city area) | t13/r70/s1 | drawing detail of the BMV map |  |
| B25 | 2.1 | B 14 near AS Nellmersbach (Rems-Murr) | t2/r11/s1 | drawing detail of the BMV map |  |
| B26 | 2.1 | B 65 / Kommunale Entlastungsstraße / Borsigring / Egestorffstraße, Sehnde | t13/r113/s1 | changed since the 13th amendment |  |
| B27 | 2.1 | B 65 / Schnedebruch, Sehnde | t13/r114/s1 | changed since the 13th amendment |  |

Corrections to the agents' notes: for A24 and B09 the B 327 row was
drawn (8.5 km, placed on the Land's street network), but it ended at
Hinzerath; the handover point named in the text is at Hirschfeld
(Hunsrück), about 49.915 N, 7.239 E, not near Kirchberg.

## Review of the fixed lines

The four changed lines were checked again by a fresh agent that saw
only their evidence: B 50, B 327 and Niedersachsen row 180 correct;
A 61 partly, because the OSM node *Dreieck Hockenheim* (ref 65), where
the line now ends, lies about 1.1 km before the ramps reach the A 6.
The totals stay at 2,283 correct, 266 partly, 46 not decided, 13 judged
wrong and not drawn, 11 not placeable (2,619 sections).

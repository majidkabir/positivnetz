# positivnetz

An open, source-linked map of Germany's **Lang-Lkw Positivnetz**: the roads on
which longer trucks of types 2 to 5 may run under the *LKWÜberlStVAusnV*.
(Since 21 Nov 2026, type 1, the extended semi-trailer, may use the whole road
network, § 2 (2).)

Every road section in the data points back to its line in the annex of the
regulation. The project also shows what changed between amendments and checks
whether a route stays on the network.

> **Not legal advice.** The binding source is the regulation itself:
> <https://www.gesetze-im-internet.de/lkw_berlstvausnv/anlage.html>.
> This data can be wrong or out of date.

Status: early work in progress.

## What is here

- `sources/`: the official XML of the regulation, one folder per amendment.
- `data/annex/*.json`: every table and row of the annex, as structured data
  (2,706 rows in the current version).
- `changes/2026-I-345.md`: what the 14th amendment (BGBl. 2026 I Nr. 345)
  changed, row by row, against the 13th (BGBl. 2025 I Nr. 25). The same as
  data in `data/changes/`.

- `data/network/autobahn.geojson` and `bundesstrasse.geojson`: the federal
  road rows placed on OpenStreetMap, one feature per "von … bis …" section, each linked to its
  table and row in the regulation. Rebuilt weekly by the `network` workflow.
- `data/network/*-report.md`: how every section end was placed, and
  every section that could not be placed (nothing is guessed silently).
- `data/network/laender/`: the 16 Länder lists ("Nachgeordnetes
  Streckennetz"), the Autohöfe and Rastplätze. Each row is read as an
  ordered list of places (an exit, streets, road numbers, a house number)
  and followed on the OSM street network of that Land; every place says
  whether it was found. Federal sections that end at a street address are
  placed the same way.

Rebuild with `go run ./cmd/annex` and `go run ./cmd/network -opl roads.opl
-poly germany.poly` (see `.github/workflows/network.yml` for the OSM steps).

## Map page

`web/` holds the map page (German), served by `cmd/server` together with the
data. The `image` workflow publishes `ghcr.io/majidkabir/positivnetz`; see
`DEPLOY.md` for running it under sootcase.org/positivnetz.

Local run: put `maplibre-gl.js` and `maplibre-gl.css` (5.24.1) into
`web/vendor/`, then `go run ./cmd/server` and open http://localhost:8080.

The map page also has a route check: pick a start and an end, and it says
whether the placed network connects them, or shows the smallest gap.

## Licences

- Code: MIT (see `LICENSE`).
- Data produced by this project: ODbL 1.0 (see `DATA_LICENSE.md`). It contains
  OpenStreetMap data, © OpenStreetMap contributors.

The code is AI-built (Claude) and has not been reviewed by the maintainer.

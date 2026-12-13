# positivnetz

An open, source-linked map of Germany's **Lang-Lkw Positivnetz**: the roads on
which longer trucks may run under the *LKWÜberlStVAusnV*.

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

Rebuild with `go run ./cmd/annex`.

Coming next: every section placed on the map, linked to its row, and a route
check.

## Licences

- Code: MIT (see `LICENSE`).
- Data produced by this project: ODbL 1.0 (see `DATA_LICENSE.md`). It contains
  OpenStreetMap data, © OpenStreetMap contributors.

The code is AI-built (Claude) and has not been reviewed by the maintainer.

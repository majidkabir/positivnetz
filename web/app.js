"use strict";
// Lang-Lkw-Positivnetz map. All text from data is inserted with textContent.

const KINDS = { autobahn: "Bundesautobahnen", bundesstrasse: "Bundesstraßen", laender: "Nachgeordnetes Netz der Länder" };
const TABLE = { autobahn: "Tabelle Bundesautobahnen", bundesstrasse: "Tabelle Bundesstraßen" };
const FOUND = { street: "Straße gefunden", junction: "Anschlussstelle gefunden", address: "Hausnummer gefunden",
  border: "Landesgrenze gefunden", place: "Ortsangabe", point: "recherchierter Punkt", skipped: "in OSM nicht gefunden, ausgelassen" };
const LAW = "https://www.gesetze-im-internet.de/lkw_berlstvausnv/anlage.html";
const METHOD = {
  junction: "Anschlussstelle/Knoten nach Name",
  crossing: "Kreuzung mit der genannten Straße",
  "state-border": "Landesgrenze",
  border: "Bundesgrenze (Straßenende an der Grenze)",
  "road-end": "Straßenende",
  "nearby-junction": "gleichnamiger Knoten an anderer Straße",
  hint: "laut Text „nahe …“",
  "whole-road": "gesamte Straße",
};

const el = (tag, text, attrs) => {
  const e = document.createElement(tag);
  if (text != null) e.textContent = text;
  for (const k in attrs || {}) e.setAttribute(k, attrs[k]);
  return e;
};

const BASEMAP = "https://tiles.openfreemap.org/styles/positron";
// Used when the base map cannot be loaded: the network must stay visible.
const FALLBACK = { version: 8, sources: {}, layers: [{ id: "bg", type: "background", paint: { "background-color": "#eef0ee" } }] };

async function baseStyle() {
  try {
    const ctl = new AbortController();
    const t = setTimeout(() => ctl.abort(), 6000);
    const r = await fetch(BASEMAP, { signal: ctl.signal });
    clearTimeout(t);
    if (r.ok) return germanLabels(await r.json());
  } catch (e) { /* fall through */ }
  document.getElementById("stand").append(" · Hintergrundkarte nicht erreichbar");
  return FALLBACK;
}

// Place names in German where OSM has them.
function germanLabels(style) {
  for (const l of style.layers) {
    const tf = l.layout && l.layout["text-field"];
    if (tf && JSON.stringify(tf).includes("name")) {
      l.layout["text-field"] = ["coalesce", ["get", "name:de"], ["get", "name"]];
    }
  }
  return style;
}

let map;
const mapReady = baseStyle().then((style) => new Promise((resolve) => {
  map = new maplibregl.Map({
    container: "map", style,
    center: [10.4, 51.1], zoom: 5.3, minZoom: 4.5, maxZoom: 16,
    attributionControl: { compact: true },
  });
  map.addControl(new maplibregl.NavigationControl({ showCompass: false }), "top-right");
  map.on("load", resolve);
}));

const data = {};

async function load() {
  const meta = await (await fetch("data/meta.json")).json();
  data.meta = meta;
  document.getElementById("stand").textContent =
    `Verordnung: ${meta.source || "?"} · OpenStreetMap-Stand: ${meta.osm_date || "?"}`;
  if (meta.imprint_url && /^https?:\/\//.test(meta.imprint_url)) {
    document.querySelector("footer").append(" · ", el("a", "Impressum", { href: meta.imprint_url }));
  }
  if (meta.legal_url && /^https?:\/\//.test(meta.legal_url)) {
    document.querySelector("footer").append(" · ", el("a", "Datenschutz", { href: meta.legal_url }));
  }
  let unplaced = (meta.autobahn?.unmatched || 0) + (meta.bundesstrasse?.unmatched || 0);
  for (const c of Object.values(meta.laender || {})) unplaced += c.unmatched || 0;
  const up = document.getElementById("unplaced");
  up.append(`${unplaced} Abschnitte sind noch nicht verortet, meist weil ein Ende eine Straßenadresse ist. `);
  up.append(el("a", "Liste aller Abschnitte", { href: "abschnitte.html" }));
  const roads = new Set();
  for (const kind of Object.keys(KINDS)) {
    const r = await fetch(`data/${kind}.geojson`);
    data[kind] = r.ok ? await r.json() : { type: "FeatureCollection", features: [] };
    data[kind].features.forEach((f) => {
      const road = f.properties.road;
      if (/^(A|B|L|K|S|St) \d/.test(road || "")) roads.add(road);
    });
  }
  const dl = document.getElementById("roads");
  [...roads].sort(roadOrder).forEach((r) => dl.append(el("option", null, { value: r })));
  return true;
}

function roadOrder(a, b) {
  const [pa, na] = a.split(" "), [pb, nb] = b.split(" ");
  return pa === pb ? parseInt(na) - parseInt(nb) || a.localeCompare(b) : pa.localeCompare(pb);
}

const ready = Promise.all([load(), mapReady]);

ready.then(async () => {
  for (const kind of Object.keys(KINDS)) {
    map.addSource(kind, { type: "geojson", data: data[kind] });
    map.addLayer({
      id: kind + "-casing", type: "line", source: kind,
      layout: { "line-cap": "round", "line-join": "round" },
      paint: { "line-color": "#ffffff", "line-width": ["interpolate", ["linear"], ["zoom"], 5, 3.5, 12, 9] },
    });
    map.addLayer({
      id: kind, type: "line", source: kind,
      layout: { "line-cap": "round", "line-join": "round" },
      paint: {
        "line-color": ["match", ["get", "status"], "matched", "#1f7a4a", "#d98a00"],
        "line-width": ["interpolate", ["linear"], ["zoom"], 5, kind === "autobahn" ? 2 : kind === "laender" ? 1.6 : 2.4, 12, 6],
      },
    });
    map.on("click", kind, (e) => { if (!picking) show(kind, e.features[0]); });
    map.on("mouseenter", kind, () => (map.getCanvas().style.cursor = "pointer"));
    map.on("mouseleave", kind, () => (map.getCanvas().style.cursor = ""));
    document.getElementById("l-" + kind).addEventListener("change", (ev) => {
      const v = ev.target.checked ? "visible" : "none";
      map.setLayoutProperty(kind, "visibility", v);
      map.setLayoutProperty(kind + "-casing", "visibility", v);
    });
  }
  // Autohöfe and Rastplätze
  const sr = await fetch("data/stops.geojson");
  data.stops = sr.ok ? await sr.json() : { type: "FeatureCollection", features: [] };
  map.addSource("stops", { type: "geojson", data: data.stops });
  map.addLayer({ id: "stops", type: "circle", source: "stops", minzoom: 6,
    paint: { "circle-radius": ["interpolate", ["linear"], ["zoom"], 6, 4, 12, 8], "circle-color": "#1d5fa8",
      "circle-opacity": ["match", ["get", "status"], "matched", 1, 0.55],
      "circle-stroke-color": "#fff", "circle-stroke-width": 1.5 } });
  map.on("click", "stops", (e) => showStop(e.features[0].properties));
  map.on("mouseenter", "stops", () => (map.getCanvas().style.cursor = "pointer"));
  map.on("mouseleave", "stops", () => (map.getCanvas().style.cursor = ""));
  document.getElementById("l-stops").addEventListener("change", (ev) =>
    map.setLayoutProperty("stops", "visibility", ev.target.checked ? "visible" : "none"));
  document.getElementById("stopcount").textContent = `(${data.stops.features.length})`;

  // closures and weight limits from OSM, as points
  const pts = [];
  for (const kind of Object.keys(KINDS)) for (const f of data[kind].features) {
    for (const r of f.properties.restrictions || []) {
      pts.push({ type: "Feature", geometry: { type: "Point", coordinates: [r.lon, r.lat] },
        properties: { kind, id: f.properties.id, label: `${f.properties.road}: ${restrText(r)}` } });
    }
  }
  map.addSource("restr", { type: "geojson", data: { type: "FeatureCollection", features: pts } });
  map.addLayer({ id: "restr", type: "circle", source: "restr",
    paint: { "circle-radius": ["interpolate", ["linear"], ["zoom"], 5, 6, 12, 10], "circle-color": "#c62828",
      "circle-stroke-color": "#fff", "circle-stroke-width": 2 } });
  map.on("click", "restr", (e) => {
    const p = e.features[0].properties;
    show(p.kind, { properties: { id: p.id } });
  });
  map.on("mouseenter", "restr", () => (map.getCanvas().style.cursor = "pointer"));
  map.on("mouseleave", "restr", () => (map.getCanvas().style.cursor = ""));
  document.getElementById("restrcount").textContent = pts.length ? `(${pts.length})` : "(keine)";
  // route check
  Route.build(["autobahn", "bundesstrasse", "laender"].map((k) => [k, data[k]]));
  map.addSource("check", { type: "geojson", data: { type: "FeatureCollection", features: [] } });
  map.addLayer({ id: "check-line", type: "line", source: "check", filter: ["==", ["get", "t"], "path"],
    paint: { "line-color": "#0b5cad", "line-width": 7, "line-opacity": 0.55 } });
  map.addLayer({ id: "check-gap", type: "line", source: "check", filter: ["==", ["get", "t"], "gap"],
    paint: { "line-color": "#c62828", "line-width": 4, "line-dasharray": [1.5, 1.2] } });
  map.addLayer({ id: "check-join", type: "circle", source: "check", filter: ["==", ["get", "t"], "join"],
    paint: { "circle-radius": 6, "circle-color": "#ef8a00", "circle-stroke-color": "#fff", "circle-stroke-width": 2 } });
  map.addLayer({ id: "check-pts", type: "circle", source: "check", filter: ["==", ["get", "t"], "pt"],
    paint: { "circle-radius": 7, "circle-color": "#0b5cad", "circle-stroke-color": "#fff", "circle-stroke-width": 2 } });
  setupCheck();
  map.addSource("sel", { type: "geojson", data: { type: "FeatureCollection", features: [] } });
  map.addLayer({ id: "sel", type: "line", source: "sel", paint: { "line-color": "#0b5cad", "line-width": 7, "line-opacity": 0.45 } }, "autobahn-casing");
  document.getElementById("road").addEventListener("change", (ev) => zoomRoad(ev.target.value.trim()));
});

function zoomRoad(road) {
  let feats = [];
  for (const kind of Object.keys(KINDS)) feats.push(...data[kind].features.filter((f) => f.properties.road === road));
  if (!feats.length && road.length >= 3) {
    // a street or place name: search the section texts
    const q = road.toLowerCase();
    for (const kind of Object.keys(KINDS)) feats.push(...data[kind].features.filter((f) => (f.properties.text || "").toLowerCase().includes(q)));
  }
  if (!feats.length) return;
  map.getSource("sel").setData({ type: "FeatureCollection", features: feats });
  const b = new maplibregl.LngLatBounds();
  feats.forEach((f) => coords(f.geometry).forEach((c) => b.extend(c)));
  map.fitBounds(b, { padding: 40, maxZoom: 11 });
}

function coords(g) {
  return g.type === "LineString" ? g.coordinates : g.coordinates.flat();
}

const STOPKIND = { autohof: "Autohof (Fahrtstrecke zum Autohof freigegeben)", rastplatz: "Geeigneter Rastplatz" };
const STOPMETHOD = { address: "nach Adresse gesetzt", "osm-name": "nach Namen in OSM gesetzt",
  "between-exits": "zwischen den beiden Anschlussstellen gesetzt (Rastplatz in OSM nicht gefunden)",
  exit: "an der Anschlussstelle gesetzt (Autohof in OSM nicht gefunden)" };

function showStop(p) {
  const d = document.getElementById("detail");
  d.replaceChildren();
  d.hidden = false;
  d.append(el("h3", p.name));
  d.append(el("div", `${STOPKIND[p.kind] || p.kind} · ${p.land}`, { class: "muted" }));
  const dl = el("dl");
  const row = (k, v) => { dl.append(el("dt", k)); const dd = el("dd"); dd.append(v); dl.append(dd); };
  if (p.exit) row("Anschluss", p.exit);
  if (p.road) row(p.kind === "autohof" ? "Knoten" : "Strecke", p.road);
  const src = el("span");
  src.append(`Anlage zu § 2 Abs. 1, Tabelle ${p.table}, Zeile ${p.row} – `, el("a", "Verordnungstext", { href: LAW, rel: "noopener" }));
  row("Quelle", src);
  row("Position", STOPMETHOD[p.method] || "–");
  d.append(dl);
  d.scrollIntoView({ behavior: "smooth", block: "nearest" });
}

function showLand(f) {
  const p = f.properties;
  const els = typeof p.elements === "string" ? JSON.parse(p.elements) : p.elements || [];
  const d = document.getElementById("detail");
  d.replaceChildren();
  d.hidden = false;
  d.append(el("h3", p.road && p.road !== "Gemeindestraße" ? p.road : (p.text || "").split(",")[0]));
  d.append(el("div", `Nachgeordnetes Streckennetz ${p.land}${p.one_way ? " · nur in angegebener Fahrtrichtung" : ""}`, { class: "muted" }));
  d.append(el("blockquote", p.text));
  const dl = el("dl");
  const row = (k, v) => { dl.append(el("dt", k)); const dd = el("dd"); dd.append(v); dl.append(dd); };
  const src = el("span");
  src.append(`Anlage zu § 2 Abs. 1, Tabelle ${p.table}, Zeile ${p.row} (${(data.meta || {}).source || ""}) – `, el("a", "Verordnungstext", { href: LAW, rel: "noopener" }));
  row("Quelle", src);
  row("Länge", p.km ? `${dec(p.km)} km (OSM)` : "–");
  const ul = el("ul", null, { class: "els" });
  for (const e of els) {
    const li = el("li", e.text);
    li.append(el("span", ` – ${FOUND[e.found] || e.found}${e.note && e.found !== "skipped" ? ` (${de(e.note)})` : ""}`, { class: e.found === "skipped" ? "note" : "muted" }));
    ul.append(li);
  }
  row("Orte", ul);
  d.append(dl);
  if (p.reason) d.append(el("p", "Hinweis: " + de(p.reason), { class: "note" }));
  const rv = reviewText(p.review);
  d.append(el("p", rv ? `${rv} (getrennte KI-Sitzung anhand von OpenStreetMap, nicht von Menschen geprüft)` : "Noch nicht unabhängig geprüft.", { class: "muted" }));
  const srcs = typeof p.sources === "string" ? JSON.parse(p.sources) : p.sources || [];
  if (srcs.length) {
    const q = el("p", "Quellen der Einzelzuordnung: ", { class: "muted" });
    srcs.forEach((u, i) => q.append(i ? ", " : "", el("a", new URL(u).hostname, { href: u, rel: "noopener" })));
    d.append(q);
  }

  if (p.status !== "matched") d.append(el("p", "Nicht alle Orte des Textes wurden gefunden. Bitte mit dem Verordnungstext abgleichen.", { class: "note" }));
  map.getSource("sel").setData({ type: "FeatureCollection", features: [f] });
  d.scrollIntoView({ behavior: "smooth", block: "nearest" });
}

function show(kind, hit) {
  // use the source feature: rendered features cannot be passed back to setData
  const f = data[kind].features.find((x) => x.properties.id === hit.properties.id) || hit;
  if (kind === "laender" || f.properties.placed_by) {
    if (kind === "laender") return showLand(f);
  }
  const p = f.properties;
  const points = typeof p.points === "string" ? JSON.parse(p.points) : p.points;
  if (typeof p.restrictions === "string") p.restrictions = JSON.parse(p.restrictions);
  const d = document.getElementById("detail");
  d.replaceChildren();
  d.hidden = false;
  d.append(el("h3", p.road));
  d.append(el("div", `${KINDS[kind]} · Abschnitt ${p.segment || 1}${p.placed_by ? " · über das Straßennetz gesetzt" : ""}`, { class: "muted" }));
  const q = el("blockquote", p.text);
  d.append(q);
  const dl = el("dl");
  const row = (k, v) => { dl.append(el("dt", k)); const dd = el("dd"); dd.append(v); dl.append(dd); };
  const src = el("span");
  src.append(`Anlage zu § 2 Abs. 1, ${TABLE[kind]}, Zeile ${p.row} (${p.source}) – `, el("a", "Verordnungstext", { href: LAW, rel: "noopener" }));
  row("Quelle", src);
  row("Länge", p.km ? `${dec(p.km)} km (OSM)` : "–");
  (points || []).forEach((pt, i) => {
    const label = i === 0 ? "Von" : i === points.length - 1 ? "Bis" : "Über";
    const s = el("span");
    s.append(`${pt.text} – ${METHOD[pt.method] || pt.method}`);
    if (pt.osm_node) s.append(" (", el("a", "OSM", { href: `https://www.openstreetmap.org/node/${pt.osm_node}`, rel: "noopener" }), ")");
    if (pt.note && pt.method !== "junction") s.append(el("div", de(pt.note), { class: "muted" }));
    row(label, s);
  });
  d.append(dl);
  for (const r of p.restrictions || []) {
    const w = el("p", null, { class: "restr" });
    w.append(el("strong", "Einschränkung: "), restrText(r), " – ");
    r.osm_ways.slice(0, 3).forEach((id, i) => w.append(i ? ", " : "", el("a", "OSM-Weg", { href: `https://www.openstreetmap.org/way/${id}`, rel: "noopener" })));
    w.append(". Das Positivnetz gilt rechtlich trotzdem; tatsächlich befahrbar ist die Strecke für schwere Lkw dort aber nicht.");
    d.append(w);
  }
  if (p.note) d.append(el("p", "Hinweis: " + de(p.note), { class: "note" }));
  const rv = reviewText(p.review);
  d.append(el("p", rv ? `${rv} (getrennte KI-Sitzung anhand von OpenStreetMap, nicht von Menschen geprüft)` : "Noch nicht unabhängig geprüft.", { class: "muted" }));
  const srcs = typeof p.sources === "string" ? JSON.parse(p.sources) : p.sources || [];
  if (srcs.length) {
    const q = el("p", "Quellen der Einzelzuordnung: ", { class: "muted" });
    srcs.forEach((u, i) => q.append(i ? ", " : "", el("a", new URL(u).hostname, { href: u, rel: "noopener" })));
    d.append(q);
  }

  if (p.status !== "matched") d.append(el("p", "Mindestens ein Ende wurde nach einer Regel gesetzt. Bitte mit dem Verordnungstext abgleichen.", { class: "note" }));
  map.getSource("sel").setData({ type: "FeatureCollection", features: [f] });
  d.scrollIntoView({ behavior: "smooth", block: "nearest" });
}

// ---- route check UI ----
let picking = 0, picks = [];
function setupCheck() {
  const btn = document.getElementById("check-start");
  btn.disabled = false;
  btn.addEventListener("click", () => {
    picking = 1; picks = [];
    document.getElementById("check-out").textContent = "Klicken Sie auf der Karte den Start.";
    map.getCanvas().style.cursor = "crosshair";
    drawCheck([]);
  });
  map.on("click", (e) => {
    if (!picking) return;
    e.preventDefault();
    picks.push([e.lngLat.lng, e.lngLat.lat]);
    drawCheck(picks.map((p) => ({ type: "Feature", properties: { t: "pt" }, geometry: { type: "Point", coordinates: p } })));
    if (picking === 1) {
      picking = 2;
      document.getElementById("check-out").textContent = "Jetzt das Ziel anklicken.";
      return;
    }
    picking = 0;
    map.getCanvas().style.cursor = "";
    runCheck();
  });
}

function drawCheck(features) {
  map.getSource("check").setData({ type: "FeatureCollection", features });
}

function runCheck() {
  const out = document.getElementById("check-out");
  out.replaceChildren();
  const r = Route.check(picks[0], picks[1]);
  const pts = picks.map((p) => ({ type: "Feature", properties: { t: "pt" }, geometry: { type: "Point", coordinates: p } }));
  if (r.error) {
    out.append(el("p", `${r.error === "start" ? "Der Start" : "Das Ziel"} liegt mehr als 3 km vom verorteten Netz entfernt. Bitte näher an eine Linie klicken.`, { class: "note" }));
    drawCheck(pts);
    return;
  }
  const offLines = [];
  const offText = [];
  for (const [k, at, click, label] of [["start", r.off.startAt, picks[0], "Start"], ["end", r.off.endAt, picks[1], "Ziel"]]) {
    if (r.off[k] > 100) {
      offLines.push({ type: "Feature", properties: { t: "gap" }, geometry: { type: "LineString", coordinates: [click, at] } });
      offText.push(`${label}: ${dec((r.off[k] / 1000).toFixed(1))} km bis zum nächsten verorteten Abschnitt`);
    }
  }
  if (r.ok) {
    // what the connection rests on: approximate sections and assumed links
    const doubts = [];
    if (r.approx.length) {
      doubts.push(`${r.approx.length} von ${r.sections.length} Abschnitten ${r.approx.length === 1 ? "ist" : "sind"} nur näherungsweise verortet` +
        (r.exactKm !== null ? ` (über nur genau verortete Abschnitte gibt es auch eine Verbindung, ${dec(r.exactKm.toFixed(1))} km)` : " (über nur genau verortete Abschnitte gibt es keine Verbindung)"));
    }
    if (r.joins.length) {
      const max = Math.max(...r.joins.map((j) => j.m));
      const xs = r.joins.filter((j) => j.kind === "xchg").length;
      doubts.push(`an ${r.joins.length} ${r.joins.length === 1 ? "Stelle" : "Stellen"} berühren sich zwei Abschnitte in den Daten nicht; dort wird die Verbindung angenommen (größter Abstand ${dec(Math.round(max))} m${xs ? `, ${xs === r.joins.length && xs === 1 ? "an einem Autobahnkreuz über die Rampen" : `${xs} davon an Autobahnkreuzen über die Rampen`}` : ""}; orange Punkte)`);
    }
    const parts = [...offText.map((t) => `${t} (rot gestrichelt; nicht freigegeben oder noch nicht verortet)`), ...doubts];
    if (parts.length) {
      out.append(el("p", `Verbindung gefunden (${dec(r.km.toFixed(1))} km, ${r.sections.length} ${r.sections.length === 1 ? "Abschnitt" : "Abschnitte"}), aber nicht gesichert:`, { class: "note" }));
      const ul = el("ul", null, { class: "note" });
      parts.forEach((t) => ul.append(el("li", t)));
      out.append(ul);
    } else {
      out.append(el("p", `Verbunden: ${dec(r.km.toFixed(1))} km auf dem verorteten Positivnetz, über ${r.sections.length} genau verortete Abschnitte.`, { class: "ok" }));
    }
    const joinPts = r.joins.map((j) => ({ type: "Feature", properties: { t: "join" }, geometry: { type: "Point", coordinates: j.at } }));
    drawCheck([...pts, ...offLines, { type: "Feature", properties: { t: "path" }, geometry: { type: "LineString", coordinates: r.path } }, ...joinPts]);
  } else if (r.gap) {
    const extra = offText.length ? ` Außerdem: ${offText.join("; ")}.` : "";
    out.append(el("p", `Keine durchgehende Verbindung. Die kleinste Lücke im verorteten Netz ist ${dec(r.gap.km.toFixed(1))} km lang (rot gestrichelt).${extra}`, { class: "note" }));
    drawCheck([...pts, ...offLines, { type: "Feature", properties: { t: "gap" }, geometry: { type: "LineString", coordinates: [r.gap.from, r.gap.to] } }]);
    const b = new maplibregl.LngLatBounds(r.gap.from, r.gap.from).extend(r.gap.to);
    map.fitBounds(b, { padding: 120, maxZoom: 13 });
  } else {
    out.append(el("p", "Keine Verbindung gefunden.", { class: "note" }));
    drawCheck(pts);
  }
  out.append(el("p", "Geprüft wird nur, ob die Strecke auf dem verorteten Positivnetz liegt: noch nicht verortete Abschnitte fehlen, eine Lücke kann daher auch dort liegen. Nicht geprüft werden Fahrtrichtungen, Höhen, Brücken, Achslasten, Kurvenradien, Baustellen und Sperrungen. Keine Rechtsauskunft und keine Freigabe für eine Fahrt.", { class: "muted" }));
}

"use strict";
// Lang-Lkw-Positivnetz map. All text from data is inserted with textContent.

const KINDS = { autobahn: "Bundesautobahnen", bundesstrasse: "Bundesstraßen" };
const TABLE = { autobahn: "Tabelle Bundesautobahnen", bundesstrasse: "Tabelle Bundesstraßen" };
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

// The data notes are English; show them in German.
const DE = [
  [/^open road end at the German border, on the (.+) side$/, "offenes Straßenende an der Bundesgrenze, Seite $1"],
  [/^open road end nearest to junction (.+)$/, "offenes Straßenende nahe Knoten $1"],
  [/^open road end nearest to (.+)$/, "offenes Straßenende, das $1 am nächsten liegt"],
  [/^road end farthest from the other endpoint$/, "Straßenende, das am weitesten vom anderen Ende entfernt ist"],
  [/^where (.+) meets (.+) at (.+)$/, "wo $1 bei $3 auf $2 trifft"],
  [/^where (.+) meets (\S+ \S+) \(several places; nearest used\)$/, "wo $1 auf $2 trifft (mehrere Stellen; die nächstgelegene genutzt)"],
  [/^where (.+) meets (.+)$/, "wo $1 auf $2 trifft"],
  [/^placed at (.+), the point the text says it is near$/, "bei $1 gesetzt (laut Text „nahe“)"],
  [/^junction of that name is on another road; nearest point used$/, "gleichnamiger Knoten liegt an einer anderen Straße; nächster Punkt genutzt"],
  [/^where the road crosses the (.+) border \((\d+) places; the one that gives the shortest section is used\)$/, "wo die Straße die Landesgrenze $1 quert ($2 Stellen; die mit dem kürzesten Abschnitt genutzt)"],
  [/^where the road crosses the (.+) border$/, "wo die Straße die Landesgrenze $1 quert"],
  [/^check: route is (.+) km but the ends are only (.+) km apart$/, "Prüfen: Strecke $1 km, die Enden liegen aber nur $2 km auseinander"],
  [/^check: (.+) km of the route are on OSM ways not tagged (.+)$/, "Prüfen: $1 km der Strecke liegen auf OSM-Wegen ohne die Nummer $2"],
];
const de = (s) => { for (const [re, t] of DE) if (re.test(s)) return s.replace(re, t); return s; };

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
    if (r.ok) return await r.json();
  } catch (e) { /* fall through */ }
  document.getElementById("stand").append(" · Hintergrundkarte nicht erreichbar");
  return FALLBACK;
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
  document.getElementById("stand").textContent =
    `Verordnung: ${meta.source || "?"} · OpenStreetMap-Stand: ${meta.osm_date || "?"}`;
  if (meta.legal_url && /^https?:\/\//.test(meta.legal_url)) {
    document.querySelector("footer").append(" · ", el("a", "Impressum & Datenschutz", { href: meta.legal_url }));
  }
  const unplaced = (meta.autobahn?.unmatched || 0) + (meta.bundesstrasse?.unmatched || 0);
  const up = document.getElementById("unplaced");
  up.append(`${unplaced} Abschnitte sind noch nicht verortet (meist Enden an Straßenadressen): `);
  up.append(el("a", "Autobahnen", { href: "data/autobahn-report.md" }), ", ",
    el("a", "Bundesstraßen", { href: "data/bundesstrasse-report.md" }));
  const roads = new Set();
  for (const kind of Object.keys(KINDS)) {
    data[kind] = await (await fetch(`data/${kind}.geojson`)).json();
    data[kind].features.forEach((f) => roads.add(f.properties.road));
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

ready.then(() => {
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
        "line-width": ["interpolate", ["linear"], ["zoom"], 5, kind === "autobahn" ? 2 : 2.4, 12, 6],
      },
    });
    map.on("click", kind, (e) => show(kind, e.features[0]));
    map.on("mouseenter", kind, () => (map.getCanvas().style.cursor = "pointer"));
    map.on("mouseleave", kind, () => (map.getCanvas().style.cursor = ""));
    document.getElementById("l-" + kind).addEventListener("change", (ev) => {
      const v = ev.target.checked ? "visible" : "none";
      map.setLayoutProperty(kind, "visibility", v);
      map.setLayoutProperty(kind + "-casing", "visibility", v);
    });
  }
  map.addSource("sel", { type: "geojson", data: { type: "FeatureCollection", features: [] } });
  map.addLayer({ id: "sel", type: "line", source: "sel", paint: { "line-color": "#0b5cad", "line-width": 7, "line-opacity": 0.45 } }, "autobahn-casing");
  document.getElementById("road").addEventListener("change", (ev) => zoomRoad(ev.target.value.trim()));
});

function zoomRoad(road) {
  const feats = [];
  for (const kind of Object.keys(KINDS)) feats.push(...data[kind].features.filter((f) => f.properties.road === road));
  if (!feats.length) return;
  map.getSource("sel").setData({ type: "FeatureCollection", features: feats });
  const b = new maplibregl.LngLatBounds();
  feats.forEach((f) => coords(f.geometry).forEach((c) => b.extend(c)));
  map.fitBounds(b, { padding: 40, maxZoom: 11 });
}

function coords(g) {
  return g.type === "LineString" ? g.coordinates : g.coordinates.flat();
}

function show(kind, hit) {
  // use the source feature: rendered features cannot be passed back to setData
  const f = data[kind].features.find((x) => x.properties.id === hit.properties.id) || hit;
  const p = f.properties;
  const points = typeof p.points === "string" ? JSON.parse(p.points) : p.points;
  const d = document.getElementById("detail");
  d.replaceChildren();
  d.hidden = false;
  d.append(el("h3", p.road));
  d.append(el("div", `${KINDS[kind]} · Abschnitt ${p.segment}`, { class: "muted" }));
  const q = el("blockquote", p.text);
  d.append(q);
  const dl = el("dl");
  const row = (k, v) => { dl.append(el("dt", k)); const dd = el("dd"); dd.append(v); dl.append(dd); };
  const src = el("span");
  src.append(`Anlage zu § 2 Abs. 1, ${TABLE[kind]}, Zeile ${p.row} (${p.source}) – `, el("a", "Verordnungstext", { href: LAW, rel: "noopener" }));
  row("Quelle", src);
  row("Länge", p.km ? `${String(p.km).replace(".", ",")} km (OSM)` : "–");
  (points || []).forEach((pt, i) => {
    const label = i === 0 ? "Von" : i === points.length - 1 ? "Bis" : "Über";
    const s = el("span");
    s.append(`${pt.text} – ${METHOD[pt.method] || pt.method}`);
    if (pt.osm_node) s.append(" (", el("a", "OSM", { href: `https://www.openstreetmap.org/node/${pt.osm_node}`, rel: "noopener" }), ")");
    if (pt.note && pt.method !== "junction") s.append(el("div", de(pt.note), { class: "muted" }));
    row(label, s);
  });
  d.append(dl);
  if (p.note) d.append(el("p", "Hinweis: " + de(p.note), { class: "note" }));
  if (p.status !== "matched") d.append(el("p", "Mindestens ein Ende wurde nach einer Regel gesetzt. Bitte mit dem Verordnungstext abgleichen.", { class: "note" }));
  map.getSource("sel").setData({ type: "FeatureCollection", features: [f] });
  d.scrollIntoView({ behavior: "smooth", block: "nearest" });
}

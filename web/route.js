"use strict";
// Route check: is there a connected path on the placed network between two
// points? If not, where is the gap? Runs in the browser on the map data.

const Route = (() => {
  const SNAP = 150; // metres: section ends this close count as connected
  let graph = null;

  const R = 6371000;
  const rad = (x) => (x * Math.PI) / 180;
  const dist = (a, b) => {
    const dLat = rad(b[1] - a[1]), dLon = rad(b[0] - a[0]);
    const h = Math.sin(dLat / 2) ** 2 + Math.cos(rad(a[1])) * Math.cos(rad(b[1])) * Math.sin(dLon / 2) ** 2;
    return 2 * R * Math.asin(Math.sqrt(h));
  };
  const cell = (p) => `${Math.floor(p[1] * 200)},${Math.floor(p[0] * 130)}`; // ~550 m cells

  // the map lines are simplified: long straight stretches have few points.
  // Add a point every 80 m so exits and interchanges find the line.
  function densify(l) {
    const out = [];
    for (let k = 0; k < l.length; k++) {
      if (k > 0) {
        const a = l[k - 1], b = l[k], d = dist(a, b), n = Math.floor(d / 80);
        for (let j = 1; j < n; j++) out.push([a[0] + ((b[0] - a[0]) * j) / n, a[1] + ((b[1] - a[1]) * j) / n]);
      }
      out.push(l[k]);
    }
    return out;
  }

  function build(collections) {
    const pts = [], adj = [], grid = new Map(), owner = [], status = new Map();
    const id = new Map();
    const node = (p, fid) => {
      const k = p[0].toFixed(5) + "," + p[1].toFixed(5);
      let i = id.get(k);
      if (i === undefined) {
        i = pts.length; id.set(k, i); pts.push(p); adj.push([]); owner.push(fid);
        const c = cell(p);
        if (!grid.has(c)) grid.set(c, []);
        grid.get(c).push(i);
      }
      return i;
    };
    const link = (a, b, w, fid) => { adj[a].push([b, w, fid]); adj[b].push([a, w, fid]); };
    const ends = [];
    const byKey = new Map(); // interchange key -> vertex indices
    for (const [kind, fc] of collections) {
      for (const f of fc.features) {
        const g = f.geometry;
        if (!g) continue;
        const lines = g.type === "LineString" ? [g.coordinates] : g.coordinates;
        const fid = kind + ":" + f.properties.id;
        status.set(fid, f.properties.status);
        let xs = f.properties.interchanges || [];
        if (typeof xs === "string") xs = JSON.parse(xs);
        for (const x of xs) {
          // the feature's own vertex nearest to the interchange
          let best = null, bd = 400;
          for (const l of lines) for (const p of l) {
            const d = dist(p, [x.lon, x.lat]);
            if (d < bd) { bd = d; best = p; }
          }
          if (best) {
            if (!byKey.has(x.key)) byKey.set(x.key, []);
            byKey.get(x.key).push({ p: best, fid });
          }
        }
        for (const l of lines) {
          let prev = -1;
          for (const p of densify(l)) {
            const i = node(p, fid);
            if (prev >= 0 && prev !== i) link(prev, i, dist(pts[prev], p), fid);
            prev = i;
          }
          if (l.length) ends.push(node(l[0], fid), node(l[l.length - 1], fid));
        }
      }
    }
    // join section ends to any other line within SNAP metres
    for (const e of ends) {
      const [cy, cx] = cell(pts[e]).split(",").map(Number);
      let best = -1, bd = SNAP;
      for (let dy = -1; dy <= 1; dy++) for (let dx = -1; dx <= 1; dx++) {
        for (const j of grid.get(`${cy + dy},${cx + dx}`) || []) {
          if (owner[j] === owner[e]) continue;
          const d = dist(pts[e], pts[j]);
          if (d < bd) { bd = d; best = j; }
        }
      }
      if (best >= 0) link(e, best, bd, "join");
    }
    // motorways connect at interchanges of the same name (both are on
    // the network, so the ramps between them are too)
    for (const list of byKey.values()) {
      for (let i = 0; i < list.length; i++) for (let j = i + 1; j < list.length; j++) {
        if (list[i].fid === list[j].fid) continue;
        const d = dist(list[i].p, list[j].p);
        if (d < 3000) link(node(list[i].p, list[i].fid), node(list[j].p, list[j].fid), d, "xchg");
      }
    }
    graph = { pts, adj, grid, status };
  }

  function nearest(p, maxM) {
    const [cy, cx] = cell(p).split(",").map(Number);
    let best = -1, bd = maxM;
    for (let r = 0; r <= 4; r++) {
      for (let dy = -r; dy <= r; dy++) for (let dx = -r; dx <= r; dx++) {
        if (Math.max(Math.abs(dy), Math.abs(dx)) !== r) continue;
        for (const j of graph.grid.get(`${cy + dy},${cx + dx}`) || []) {
          const d = dist(p, graph.pts[j]);
          if (d < bd) { bd = d; best = j; }
        }
      }
      if (best >= 0 && r >= 1) break;
    }
    return best;
  }

  // Dijkstra with a binary heap; returns {dist, prev} from src
  // skip(fid) leaves out the edges of some sections (only exact placements)
  function search(src, dst, skip) {
    const n = graph.pts.length;
    const d = new Float64Array(n).fill(Infinity), prev = new Int32Array(n).fill(-1), via = new Array(n);
    const heap = [[0, src]];
    d[src] = 0;
    const push = (x) => { heap.push(x); let i = heap.length - 1; while (i > 0) { const p = (i - 1) >> 1; if (heap[p][0] <= heap[i][0]) break; [heap[p], heap[i]] = [heap[i], heap[p]]; i = p; } };
    const pop = () => { const top = heap[0], last = heap.pop(); if (heap.length) { heap[0] = last; let i = 0; for (;;) { const l = 2 * i + 1, r = l + 1; let m = i; if (l < heap.length && heap[l][0] < heap[m][0]) m = l; if (r < heap.length && heap[r][0] < heap[m][0]) m = r; if (m === i) break; [heap[m], heap[i]] = [heap[i], heap[m]]; i = m; } } return top; };
    while (heap.length) {
      const [du, u] = pop();
      if (du > d[u]) continue;
      if (u === dst) break;
      for (const [v, w, fid] of graph.adj[u]) {
        if (skip && skip(fid)) continue;
        if (du + w < d[v]) { d[v] = du + w; prev[v] = u; via[v] = fid; push([d[v], v]); }
      }
    }
    return { d, prev, via };
  }

  // check(a, b): a and b are [lon, lat]
  function check(a, b) {
    const s = nearest(a, 3000), t = nearest(b, 3000);
    if (s < 0 || t < 0) return { error: s < 0 ? "start" : "end" };
    // how far the clicked points are from the network: the "last mile"
    const off = { start: dist(a, graph.pts[s]), end: dist(b, graph.pts[t]), startAt: graph.pts[s], endAt: graph.pts[t] };
    const fromS = search(s, t);
    if (isFinite(fromS.d[t])) {
      const path = [], used = new Set(), joins = [];
      for (let v = t; v >= 0; v = fromS.prev[v]) {
        path.push(graph.pts[v]);
        const via = fromS.via[v];
        if (via === "join" || via === "xchg") {
          // a link the data does not show: section ends close together, or
          // two motorways at an interchange of the same name
          const len = fromS.d[v] - fromS.d[fromS.prev[v]];
          if (len >= 10) joins.push({ kind: via, m: len, at: graph.pts[v] });
        } else if (via) used.add(via);
      }
      const approx = [...used].filter((f) => graph.status.get(f) === "approx");
      let exactKm = null;
      if (approx.length) {
        // is there also a path over exactly placed sections only?
        const ex = search(s, t, (f) => graph.status.get(f) === "approx");
        if (isFinite(ex.d[t])) exactKm = ex.d[t] / 1000;
      }
      return { ok: true, km: fromS.d[t] / 1000, path: path.reverse(), sections: [...used], approx, exactKm, joins, off };
    }
    // no path: the gap is the closest pair between what s and t can reach
    const fromT = search(t, -1);
    const A = [], B = [];
    for (let i = 0; i < graph.pts.length; i++) {
      if (isFinite(fromS.d[i])) A.push(i);
      else if (isFinite(fromT.d[i])) B.push(i);
    }
    let best = [-1, -1], bd = Infinity;
    // grid lookup around every reached node of the smaller side
    const [small, big] = A.length < B.length ? [A, new Set(B)] : [B, new Set(A)];
    for (let r = 0; r <= 60 && best[0] < 0; r += 6) {
      for (const i of small) {
        const [cy, cx] = cell(graph.pts[i]).split(",").map(Number);
        for (let dy = -r - 5; dy <= r + 5; dy++) for (let dx = -r - 5; dx <= r + 5; dx++) {
          if (Math.max(Math.abs(dy), Math.abs(dx)) < r) continue;
          for (const j of graph.grid.get(`${cy + dy},${cx + dx}`) || []) {
            if (!big.has(j)) continue;
            const d = dist(graph.pts[i], graph.pts[j]);
            if (d < bd) { bd = d; best = [i, j]; }
          }
        }
      }
    }
    if (best[0] < 0) return { ok: false, gap: null, off };
    return { ok: false, gap: { from: graph.pts[best[0]], to: graph.pts[best[1]], km: bd / 1000 }, off };
  }

  return { build, check, ready: () => graph !== null };
})();

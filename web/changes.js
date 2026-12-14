"use strict";
const LABEL = { added: "neu", removed: "entfallen", changed: "geändert", editorial: "redaktionell" };
const GROUP = { autobahn: "Bundesautobahnen", bundesstrasse: "Bundesstraßen", land: "Nachgeordnetes Streckennetz",
  autohof: "Fahrtstrecken zu Autohöfen", rastplatz: "Geeignete Rastplätze" };
const el = (tag, text, cls) => { const e = document.createElement(tag); if (text != null) e.textContent = text; if (cls) e.className = cls; return e; };
const cells = (r) => r.cells.filter(Boolean).join(" — ");
const group = (c) => GROUP[c.kind] + (c.land ? " " + c.land : "");

// word diff for changed rows
function wdiff(a, b) {
  const x = a.split(" "), y = b.split(" ");
  const m = x.map(() => new Array(y.length + 1).fill(0));
  m.push(new Array(y.length + 1).fill(0));
  for (let i = x.length - 1; i >= 0; i--) for (let j = y.length - 1; j >= 0; j--)
    m[i][j] = x[i] === y[j] ? m[i + 1][j + 1] + 1 : Math.max(m[i + 1][j], m[i][j + 1]);
  const out = document.createElement("span");
  let i = 0, j = 0;
  while (i < x.length || j < y.length) {
    if (i < x.length && j < y.length && x[i] === y[j]) { out.append(x[i] + " "); i++; j++; }
    else if (i < x.length && (j === y.length || m[i + 1][j] >= m[i][j + 1])) { out.append(el("del", x[i] + " ")); i++; }
    else { out.append(el("ins", y[j] + " ")); j++; }
  }
  return out;
}

function render(all, showEd) {
  const list = document.getElementById("list"), tb = document.querySelector("#sum tbody");
  list.replaceChildren(); tb.replaceChildren();
  const groups = new Map();
  for (const c of all) {
    if (c.type === "editorial" && !showEd) continue;
    const g = group(c);
    if (!groups.has(g)) groups.set(g, []);
    groups.get(g).push(c);
  }
  for (const [g, cs] of groups) {
    const n = (t) => String(cs.filter((c) => c.type === t).length);
    const tr = el("tr"); tr.append(el("td", g), el("td", n("added"), "n"), el("td", n("changed"), "n"), el("td", n("removed"), "n"));
    tb.append(tr);
    list.append(el("h2", g));
    for (const c of cs) {
      const d = el("div", null, "c " + c.type);
      d.append(el("b", LABEL[c.type]));
      if (c.type === "changed" || c.type === "editorial") {
        d.append(`Tab. ${c.new.table}, Z. ${c.new.row}: `, wdiff(cells(c.old), cells(c.new)));
      } else {
        const r = c.new || c.old;
        d.append(`${c.new ? "" : "vorher "}Tab. ${r.table}, Z. ${r.row}: ${cells(r)}`);
      }
      list.append(d);
    }
  }
}

fetch("data/changes.json").then((r) => r.json()).then((all) => {
  render(all, false);
  document.getElementById("ed").addEventListener("change", (e) => render(all, e.target.checked));
});

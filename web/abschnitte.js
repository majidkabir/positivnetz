"use strict";
const STATUS = { matched: "verortet", approx: "verortet, bitte prüfen", unmatched: "nicht verortet" };
const TAB = { autobahn: "BAB", bundesstrasse: "B", laender: "Land" };
const el = (tag, text, cls) => { const e = document.createElement(tag); if (text != null) e.textContent = text; if (cls) e.className = cls; return e; };

function why(s) {
  if (s.status === "matched") return "";
  if (s.reason) return de(s.reason);
  if (s.kind === "laender") {
    const sk = (s.elements || []).filter((e) => e.found === "skipped").map((e) => `„${e.text}“`);
    return sk.length ? `in OSM nicht gefunden: ${sk.join(", ")}` : "";
  }
  const p = (s.points || []).find((p) => !["junction", "crossing", "state-border", "border"].includes(p.method));
  return p ? `${p.text}: ${de(p.note)}` : "";
}

Promise.all(["autobahn", "bundesstrasse", "laender"].map((k) =>
  fetch(`data/${k}-sections.json`).then((r) => (r.ok ? r.json() : [])).then((l) => l.map((s) => ({ ...s, kind: k }))),
)).then((lists) => {
  const all = lists.flat();
  const tb = document.querySelector("#t tbody");
  const sel = document.getElementById("land");
  const groups = ["Bundesautobahnen", "Bundesstraßen", ...[...new Set(all.filter((s) => s.land).map((s) => s.land))].sort()];
  groups.forEach((g) => sel.append(new Option(g, g)));
  const groupOf = (s) => (s.kind === "autobahn" ? "Bundesautobahnen" : s.kind === "bundesstrasse" ? "Bundesstraßen" : s.land);
  let status = "unmatched";
  const render = (f) => {
    if (f !== undefined) status = f;
    f = status;
    tb.replaceChildren();
    for (const s of all) {
      if (sel.value && groupOf(s) !== sel.value) continue;
      if (f && s.status !== f) continue;
      const tr = el("tr");
      const where = s.kind === "laender" ? `${s.land}, Tab. ${s.table} Z. ${s.row}` : `${TAB[s.kind]} Z. ${s.row}`;
      const road = s.road && s.road !== "Gemeindestraße" ? s.road : "";
      tr.append(el("td", road), el("td", where), el("td", s.text),
        el("td", s.km ? dec(s.km) : "", "n"));
      const st = el("td");
      st.append(el("strong", STATUS[s.status]));
      const w = why(s);
      if (w) st.append(el("div", w, "muted"));
      tr.append(st);
      tb.append(tr);
    }
    const counts = {};
    all.filter((s) => !sel.value || groupOf(s) === sel.value).forEach((s) => (counts[s.status] = (counts[s.status] || 0) + 1));
    document.querySelectorAll("input[name=f]").forEach((i) => {
      const n = i.value ? counts[i.value] || 0 : Object.values(counts).reduce((a, b) => a + b, 0);
      i.parentElement.lastChild.textContent = ` ${i.value ? STATUS[i.value] : "alle"} (${n})`;
    });
  };
  document.querySelectorAll("input[name=f]").forEach((i) => i.addEventListener("change", () => render(i.value)));
  sel.addEventListener("change", () => render());
  render("unmatched");
});

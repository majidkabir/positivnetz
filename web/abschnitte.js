"use strict";
const STATUS = { matched: "verortet", approx: "verortet, bitte prüfen", unmatched: "nicht verortet" };
const TAB = { autobahn: "BAB", bundesstrasse: "B" };
const el = (tag, text, cls) => { const e = document.createElement(tag); if (text != null) e.textContent = text; if (cls) e.className = cls; return e; };

function why(s) {
  if (s.status === "matched") return "";
  if (s.reason) return de(s.reason);
  const p = (s.points || []).find((p) => !["junction", "crossing", "state-border", "border"].includes(p.method));
  return p ? `${p.text}: ${de(p.note)}` : "";
}

Promise.all(["autobahn", "bundesstrasse"].map((k) =>
  fetch(`data/${k}-sections.json`).then((r) => r.json()).then((l) => l.map((s) => ({ ...s, kind: k }))),
)).then((lists) => {
  const all = lists.flat();
  const tb = document.querySelector("#t tbody");
  const render = (f) => {
    tb.replaceChildren();
    for (const s of all) {
      if (f && s.status !== f) continue;
      const tr = el("tr");
      tr.append(el("td", s.road), el("td", `${TAB[s.kind]} Z. ${s.row}`), el("td", s.text),
        el("td", s.km ? dec(s.km) : "", "n"));
      const st = el("td");
      st.append(el("strong", STATUS[s.status]));
      const w = why(s);
      if (w) st.append(el("div", w, "muted"));
      tr.append(st);
      tb.append(tr);
    }
    const counts = {};
    all.forEach((s) => (counts[s.status] = (counts[s.status] || 0) + 1));
    document.querySelectorAll("input[name=f]").forEach((i) => {
      const n = i.value ? counts[i.value] || 0 : all.length;
      i.parentElement.lastChild.textContent = ` ${i.value ? STATUS[i.value] : "alle"} (${n})`;
    });
  };
  document.querySelectorAll("input[name=f]").forEach((i) => i.addEventListener("change", () => render(i.value)));
  render("unmatched");
});

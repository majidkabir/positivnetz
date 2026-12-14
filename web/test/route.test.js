// node web/test/route.test.js
const fs = require("fs");
const vm = require("vm");
const ctx = {};
vm.createContext(ctx);
vm.runInContext(fs.readFileSync(__dirname + "/../route.js", "utf8") + ";this.Route=Route;", ctx);
const R = ctx.Route;
const line = (id, coords, extra = {}) => ({ type: "Feature", properties: { id, ...extra }, geometry: { type: "LineString", coordinates: coords } });
let fail = 0;
const ok = (c, msg) => { if (!c) { fail++; console.error("FAIL", msg); } };

// A: west-east; B: north-south crossing A on a bridge (no shared vertex, no interchange)
const A = line("a", [[8.0, 50.0], [8.1, 50.0], [8.2, 50.0]], { interchanges: [{ key: "mitte", lat: 50.0, lon: 8.1 }] });
const B = line("b", [[8.1, 49.9], [8.1, 50.0005], [8.1, 50.1]]);
R.build([["autobahn", { features: [A, B] }]]);
let r = R.check([8.0, 50.0], [8.1, 50.1]);
ok(!r.ok && r.gap && r.gap.km < 0.2, "a bridge crossing without interchange must not connect: " + JSON.stringify(r));

// the same crossing as a named interchange on both roads: connected
const B2 = line("b", [[8.1, 49.9], [8.1, 50.0005], [8.1, 50.1]], { interchanges: [{ key: "mitte", lat: 50.0005, lon: 8.1 }] });
R.build([["autobahn", { features: [A, B2] }]]);
r = R.check([8.0, 50.0], [8.1, 50.1]);
ok(r.ok && r.km > 18 && r.km < 22, "interchange connects: " + JSON.stringify(r));

// a section that ends within 150 m of another line connects (an exit)
const C = line("c", [[8.2001, 50.0005], [8.3, 50.05]]);
R.build([["autobahn", { features: [A] }], ["laender", { features: [C] }]]);
r = R.check([8.0, 50.0], [8.3, 50.05]);
ok(r.ok, "end snapping: " + JSON.stringify(r));

// far from the network
r = R.check([9.5, 51.0], [8.0, 50.0]);
ok(r.error === "start", "start off network: " + JSON.stringify(r));

// last mile: a depot 500 m beside the line is reported, not hidden
R.build([["autobahn", { features: [A] }]]);
r = R.check([8.05, 50.0], [8.15, 50.0045]);
ok(r.ok && r.off.end > 450 && r.off.end < 550 && r.off.start < 50, "last mile: " + JSON.stringify(r.off));

// an exit in the middle of a long straight segment connects (densify)
const L = line("long", [[8.0, 51.0], [8.3, 51.0]]);
const X = line("x", [[8.15, 51.0004], [8.15, 51.05]]);
R.build([["autobahn", { features: [L] }], ["laender", { features: [X] }]]);
r = R.check([8.0, 51.0], [8.15, 51.05]);
ok(r.ok, "exit on a long segment: " + JSON.stringify(r).slice(0, 200));

// approximate sections and assumed links are reported
{
  const P = line("p", [[9.0, 50.0], [9.1, 50.0]], { status: "matched" });
  const Q = line("q", [[9.1005, 50.0], [9.2, 50.0]], { status: "approx" }); // 36 m gap to P
  R.build([["laender", { features: [P, Q] }]]);
  const r = R.check([9.0, 50.0], [9.2, 50.0]);
  ok(r.ok && r.approx.length === 1 && r.exactKm === null, "approx reported: " + JSON.stringify({ a: r.approx, e: r.exactKm }));
  ok(r.joins.length === 1 && r.joins[0].m > 30 && r.joins[0].m < 40 && r.joins[0].kind === "join", "join reported: " + JSON.stringify(r.joins));
  const E = line("e", [[9.1, 50.0], [9.15, 50.001], [9.2, 50.0]], { status: "matched" });
  R.build([["laender", { features: [P, Q, E] }]]);
  const r2 = R.check([9.0, 50.0], [9.2, 50.0]);
  ok(r2.ok && (r2.approx.length === 0 || r2.exactKm !== null), "exact alternative found: " + JSON.stringify({ a: r2.approx, e: r2.exactKm }));
}

console.log(fail ? `${fail} failed` : "route.js: all ok");
process.exit(fail ? 1 : 0);

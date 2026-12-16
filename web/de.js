"use strict";
// German wording for the notes in the data (which are English) and German
// number format. Shared by the map and the list page.

const dec = (x) => String(x).replace(/(\d)\.(\d)/g, "$1,$2");

const DE_NOTES = [
  [/^no road within (\d+) m of this point \((\d+) m for a named road\)$/, "keine Straße innerhalb von $1 m um diesen Punkt ($2 m bei einer genannten Straße)"],
  [/^no road within (\d+) m of this point$/, "keine Straße innerhalb von $1 m um diesen Punkt"],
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
  [/^OSM route leaves (.+) for (.+) of (.+) km; not drawn$/, "die OSM-Strecke verlässt die $1 auf $2 von $3 km; daher nicht gezeichnet"],
  [/^OSM route is (.+) km for ends (.+) km apart and uses (.+) km of other roads; not drawn$/, "die OSM-Strecke ist $1 km lang für Enden $2 km auseinander und nutzt $3 km anderer Straßen; daher nicht gezeichnet"],
  [/^no OSM motorway carries ref (.+)$/, "in OpenStreetMap trägt keine Autobahn die Nummer $1"],
  [/^could not read a start and an end$/, "Anfang und Ende sind im Text nicht eindeutig lesbar"],
  [/^no connected OSM route for (.+) from "(.+)" to "(.+)"$/, "keine durchgehende OSM-Strecke der $1 von „$2“ bis „$3“"],
  [/^street-level place; tried again on the street network of the Land$/, "Ort auf Straßenebene (Adresse, Einmündung); im Straßennetz des Landes erneut gesucht"],
  [/^street-level place; needs the full street network \(not done yet\)$/, "Ort auf Straßenebene (Adresse, Einmündung); dafür fehlt noch das vollständige Straßennetz"],
  [/^no OSM junction or crossing found$/, "kein passender OSM-Knoten und keine Kreuzung gefunden"],
  [/^could not read two state names$/, "zwei Ländernamen nicht lesbar"],
  [/^road does not reach the (.+) border in OSM$/, "die Straße erreicht in OSM die Landesgrenze $1 nicht"],
  [/^road has no open end at the border$/, "kein offenes Straßenende an der Grenze"],
  [/^decided later$/, "nicht bestimmbar"],
  [/^house number not found; section ends where the street is reached$/, "Hausnummer nicht gefunden; der Abschnitt endet, wo die Straße erreicht wird"],
  [/^house number not found; section starts where the street is left$/, "Hausnummer nicht gefunden; der Abschnitt beginnt, wo die Straße verlassen wird"],
  [/^nearest house number in OSM used$/, "nächstgelegene Hausnummer aus OSM verwendet"],
  [/^Land border not found on the named road$/, "Landesgrenze an der genannten Straße nicht gefunden"],
  [/^not found in OSM in this area$/, "in OSM in diesem Gebiet nicht gefunden"],
  [/^OSM route is (.+) km for ends (.+) km apart; not drawn$/, "die OSM-Strecke ist $1 km lang für Enden $2 km auseinander; daher nicht gezeichnet"],
  [/^(\d+) of (\d+) places not found in OSM and left out$/, "$1 von $2 Orten in OSM nicht gefunden und ausgelassen"],
  [/^only (\d+) of (\d+) places found in OSM$/, "nur $1 von $2 Orten in OSM gefunden"],
  [/^only (\d+)% of the route is on the named roads$/, "nur $1 % der Strecke liegen auf den genannten Straßen"],
  [/^start and end fall on the same point in OSM$/, "Anfang und Ende fallen in OSM auf denselben Punkt"],
  [/^street not found in OSM in this area$/, "Straße in OSM in diesem Gebiet nicht gefunden"],
  [/^whole street drawn; the house number limit is not applied$/, "ganze Straße gezeichnet; die Begrenzung auf die Hausnummer ist nicht umgesetzt"],
  [/^no connected OSM route from "(.+)" to "(.+)"$/, "keine durchgehende OSM-Strecke von „$1“ bis „$2“"],
  [/^only (\d+)% of the OSM route is on the named roads; not drawn$/, "nur $1 % der OSM-Strecke liegen auf den genannten Straßen; daher nicht gezeichnet"],
  [/^start and end fall on the same point in OSM; not drawn$/, "Anfang und Ende fallen in OSM auf denselben Punkt; daher nicht gezeichnet"],
  [/^the text gives only one end, and in OSM the street goes on past it \(or meets it more than once\); not drawn$/, "der Text nennt nur ein Ende, und die Straße geht in OSM dort weiter (oder trifft mehrfach darauf); daher nicht gezeichnet"],
  [/^the text gives only one end; drawn from the far end of the street$/, "der Text nennt nur ein Ende; vom anderen Ende der Straße an gezeichnet"],
  [/^the text gives only one end; start taken where the street meets the next placed Positivnetz section$/, "der Text nennt nur ein Ende; Anfang dort, wo die Straße auf den nächsten verorteten Abschnitt trifft"],
  [/^a road was found only far from the postcode, and the OSM route \((.+) km\) does not follow the named roads closely; not drawn$/, "eine Straße wurde nur weit entfernt von der Postleitzahl gefunden, und die OSM-Strecke ($1 km) folgt den genannten Straßen nicht genau; daher nicht gezeichnet"],
  [/^the text names a single point, not a stretch of road; nothing to draw$/, "der Text nennt einen einzelnen Punkt, keinen Straßenabschnitt; nichts zu zeichnen"],
  [/^AI review: the drawn line was judged wrong \((\w+)\); not drawn$/, "KI-Prüfung: die gezeichnete Linie ist falsch ($1); daher nicht gezeichnet"],
  [/^AI review: partly right \((\w+)\)$/, "KI-Prüfung: nur teilweise richtig ($1)"],
  [/^the text gives the start and the street; drawn to the end of the street$/, "der Text nennt den Anfang und die Straße; bis zum Ende der Straße gezeichnet"],
  [/^placed individually from points found by research \(AI, not checked by a person\)$/, "einzeln zugeordnet anhand recherchierter Punkte (KI, nicht von Menschen geprüft)"],
  [/^left a gap where OSM has no way along the named roads: ("(?:[^"\\]|\\.)*" – "(?:[^"\\]|\\.)*"(?:; "(?:[^"\\]|\\.)*" – "(?:[^"\\]|\\.)*")*)$/, "Lücke gelassen, wo OSM keinen Weg entlang der genannten Straßen hat: $1"],
  [/^only (\d+)% on the named roads$/, "nur $1 % auf den genannten Straßen"],
  [/^a point is (\d+) m from the nearest road$/, "ein Punkt liegt $1 m von der nächsten Straße entfernt"],
  [/^individual placement: no road near point "(.+)"$/, "Einzelzuordnung: keine Straße nahe am Punkt „$1“"],
  [/^individual placement: no OSM route from "(.+)" to "(.+)"$/, "Einzelzuordnung: keine OSM-Strecke von „$1“ nach „$2“"],
  [/^individual placement: the points are on the same spot; nothing to draw$/, "Einzelzuordnung: die Punkte liegen an derselben Stelle; nichts zu zeichnen"],
  [/^individual placement needs at least two points$/, "Einzelzuordnung braucht mindestens zwei Punkte"],
  [/^individual placement: bad piece (.+)$/, "Einzelzuordnung: ungültiges Teilstück $1"],
  [/^spelled "(.+)" in OSM$/, "in OSM „$1“ geschrieben"],
  [/^a street name is spelled differently in OSM$/, "ein Name ist in OSM anders geschrieben"],
  [/^drawn between the two places where the road meets the road named at both ends$/, "zwischen den beiden Stellen gezeichnet, an denen die Straße auf die an beiden Enden genannte Straße trifft"],
  [/^the postcode in the text does not fit; placed by the town name$/, "die Postleitzahl im Text passt nicht; nach dem Ortsnamen verortet"],
  [/^no junction of that name in OSM; placed where the slip road signed "(.+)" meets the road$/, "kein Knoten dieses Namens in OSM; dort gesetzt, wo die mit „$1“ beschilderte Rampe die Straße erreicht"],
];

// problems found by the independent review
const PROBLEM = {
  end_wrong_place: "ein Ende liegt an der falschen Stelle",
  stops_early: "endet zu früh",
  off_named_roads: "verläuft teils auf nicht genannten Straßen",
  wrong_street_same_name: "gleichnamige, aber andere Straße",
  wrong_town: "im falschen Ort",
  gap: "Lücke im Verlauf",
  names_not_in_osm: "Namen aus dem Text nicht in OSM",
  other: "sonstiger Fehler",
};
const VERDICT = { correct: "richtig", partly: "teilweise richtig", wrong: "falsch", unclear: "nicht entscheidbar" };

// one line about the independent review of a section, or ""
function reviewText(r) {
  if (typeof r === "string") r = JSON.parse(r);
  if (!r || !r.verdict) return "";
  return `KI-Prüfung: ${VERDICT[r.verdict] || r.verdict}${r.problem ? ` – ${PROBLEM[r.problem] || r.problem}` : ""}`;
}

function de(s) {
  if (!s) return s;
  const m = s.match(/^endpoint not found: "([^"]+)" \(((?:[^()]|\([^()]*\))*)\)$/);
  if (m) return `Ende nicht gefunden: „${m[1]}“ (${de(m[2])})`;
  const one = (x) => {
    const em = x.match(/^endpoint not found: "([^"]+)" \(((?:[^()]|\([^()]*\))*)\)$/);
    if (em) return `Ende nicht gefunden: „${em[1]}“ (${de(em[2])})`;
    for (const [re, t] of DE_NOTES) if (re.test(x)) return dec(x.replace(re, t)).replace(/\b[a-z]+(?:_[a-z]+)+\b|\bother\b|\bgap\b/g, (m) => PROBLEM[m] || m);
    return null;
  };
  const whole = one(s);
  if (whole !== null || !s.includes("; ")) return whole ?? s;
  // several notes joined with "; ", some of which contain "; " themselves:
  // take the longest run of parts that is one known note
  const parts = s.split("; ");
  const out = [];
  for (let i = 0; i < parts.length; ) {
    let j = parts.length;
    for (; j > i; j--) {
      const t = one(parts.slice(i, j).join("; "));
      if (t !== null) {
        out.push(t);
        break;
      }
    }
    if (j === i) {
      out.push(parts[i]);
      j = i + 1;
    }
    i = j;
  }
  return out.join("; ");
}

const RESTR = {
  closed: () => "laut OSM gesperrt",
  "hgv-no": () => "laut OSM für Lkw gesperrt",
  maxweight: (r) => `laut OSM Gewichtsgrenze ${dec(r.value)} t`,
};
const restrText = (r) => `${(RESTR[r.kind] || (() => r.kind))(r)} auf ${dec(r.km)} km`;

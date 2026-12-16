# Autobahn sections on OpenStreetMap

Regulation: BGBl. 2026 I Nr. 345, S. 3 – 105. OSM data: 2026-12-13.

| status | segments |
|---|---:|
| matched (each end at a named junction, a road crossing, a state border or the national border) | 104 |
| approx (an end was placed by a rule, see notes) | 13 |
| unmatched (not placed) | 12 |

Nothing here is guessed silently: every end says how it was placed. Check `approx` rows before relying on them.

This is the first step only, on the main road network. Rows whose end is a street-level place (an address or a junction with a local street) are tried again on the full street network of each Land; the map and the list page (abschnitte.html) show the combined result, so their counts are higher than here.

## unmatched

| row | segment | km | from | to | note |
|---|---|---:|---|---|---|
| A 20 (Z. 18) | AS Weede bis AD Kreuz Uckermark (A 11) | 0.0 | none: no OSM junction or crossing found | junction | endpoint not found: "AS Weede" (no OSM junction or crossing found) |
| A 21 (Z. 19) | AD Bargteheide bis AS Preetz | 0.0 | junction | none: no OSM junction or crossing found | endpoint not found: "AS Preetz" (no OSM junction or crossing found) |
| A 33 (Z. 29) | AS Osnabrück-Schinkel bis AK Wünneberg-Haaren | 0.0 | none: no OSM junction or crossing found | none: no OSM junction or crossing found | endpoint not found: "AS Osnabrück-Schinkel" (no OSM junction or crossing found) |
| A 43 (Z. 36) | AK Wuppertal-Nord bis Anschluss B 51a | 0.0 | junction | none: no OSM junction or crossing found | endpoint not found: "Anschluss B 51a" (no OSM junction or crossing found) |
| A 95 (Z. 60) | AS München-Kreuzhof bis Anschluss B 2 bei Eschenlohe | 3.9 | [junction](https://www.openstreetmap.org/node/564881) | [crossing](https://www.openstreetmap.org/node/325286): where A 95 meets B 2 (several places; nearest used) | OSM route leaves A 95 for 2.5 of 3.9 km; not drawn |
| A 99 (Z. 63) | Eschenrieder Spange (AD München/Eschenried bis AD München-Allach) | 11.7 | [junction](https://www.openstreetmap.org/node/375609) | [junction](https://www.openstreetmap.org/node/129001) | OSM route is 11.7 km for ends 4.5 km apart and uses 1.5 km of other roads; not drawn |
| A 540 (Z. 83) | Anschluss B 59/A 46 (bei km 0,1) bis AS Grevenbroich-Süd | 0.0 |  |  | no OSM motorway carries ref A 540 |
| A 544 (Z. 85) | Anschluss Aachen-Europaplatz bis AK Aachen | 7.4 | [junction](https://www.openstreetmap.org/node/131366227) | [junction](https://www.openstreetmap.org/node/2951070318) | OSM route leaves A 544 for 2.5 of 7.4 km; not drawn |
| A 562 (Z. 90) | Anschluss Bonn-Bad Godesberg bis Anschluss Oberkasseler Straße (bei km 17,4 nahe AK Bonn-Ost) | 0.0 | junction | none: street-level place; tried again on the street network of the Land | endpoint not found: "Anschluss Oberkasseler Straße (bei km 17,4 nahe AK Bonn-Ost)" (street-level place; tried again on the street network of the Land) |
| A 565 (Z. 91) | AD Bonn-Nordost bis AK Meckenheim | 66.0 | [junction](https://www.openstreetmap.org/node/26041866) | [junction](https://www.openstreetmap.org/node/26405838) | OSM route leaves A 565 for 46.7 of 66.0 km; not drawn |
| A 648 (Z. 98) | Eschborner Dreieck (A 66) bis Frankfurt Katharinenkreisel | 0.0 | junction | none: street-level place; tried again on the street network of the Land | endpoint not found: "Frankfurt Katharinenkreisel" (street-level place; tried again on the street network of the Land) |
| A 995 (Z. 106) | AS München-Giesing bis AK München-Süd | 2.8 | [exit-sign](https://www.openstreetmap.org/node/1564111637): no junction of that name in OSM; placed where the slip road signed "München-Giesing" meets the road | [junction](https://www.openstreetmap.org/node/146886) | OSM route leaves A 995 for 2.8 of 2.8 km; not drawn |

## approx

| row | segment | km | from | to | note |
|---|---|---:|---|---|---|
| A 1 (Z. 1) | Autobahnanfang Heiligenhafen-Ost bis AS Blankenheim | 605.7 | [road-end](https://www.openstreetmap.org/node/822291979): open road end nearest to junction Heiligenhafen-Ost | [junction](https://www.openstreetmap.org/node/34581018) |  |
| A 25 (Z. 22) | AD Hamburg-Südost bis AS Geesthacht | 18.1 | [junction](https://www.openstreetmap.org/node/31821279) | [nearby-junction](https://www.openstreetmap.org/node/31821147): junction of that name is on another road; nearest point used |  |
| A 27 (Z. 24) | Autobahnanfang (Cuxhaven) bis AD Walsrode (A 7) | 161.5 | [road-end](https://www.openstreetmap.org/node/25632315): open road end nearest to junction Cuxhaven | [junction](https://www.openstreetmap.org/node/26822665) |  |
| A 29 (Z. 26) | Autobahnanfang (nördlich der AS Fedderwardergroden) bis AD Ahlhorner Heide (A 1) | 94.5 | [road-end](https://www.openstreetmap.org/node/1361465109): open road end nearest to junction Fedderwardergroden | [junction](https://www.openstreetmap.org/node/21287078) |  |
| A 31 (Z. 28) | Autobahnanfang Emden-West bis AD Bottrop | 240.3 | [road-end](https://www.openstreetmap.org/node/1456549812): open road end nearest to junction Emden-West | [junction](https://www.openstreetmap.org/node/26892011) |  |
| A 36 (Z. 30) | AK Braunschweig-Süd bis AD Bernburg | 119.4 | [nearby-junction](https://www.openstreetmap.org/node/96622225): junction of that name is on another road; nearest point used | [junction](https://www.openstreetmap.org/node/1899065138) |  |
| A 59 (Z. 44) | AS Dinslaken-West bis Anschluss B 8n (bei km 25,1 nahe AK Duisburg-Süd) | 22.7 | [nearby-junction](https://www.openstreetmap.org/node/98009404): junction of that name is on another road; nearest point used | [hint](https://www.openstreetmap.org/node/2059801075): placed at AK Duisburg-Süd, the point the text says it is near |  |
| A 66 (Z. 50) | AS Frankfurt am Main-Bergen-Enkheim bis Fuldaer Dreieck (A 7) | 88.9 | [nearby-junction](https://www.openstreetmap.org/node/30416066): junction of that name is on another road; nearest point used | [crossing](https://www.openstreetmap.org/node/1600340866): where A 66 meets A 7 |  |
| A 72 (Z. 54) | AD Bayerisches Vogtland bis AS Espenhain-Nord | 160.4 | [junction](https://www.openstreetmap.org/node/20238525) | [exit-sign](https://www.openstreetmap.org/node/1364162214): no junction of that name in OSM; placed where the slip road signed "Espenhain-Nord" meets the road |  |
| A 215 (Z. 66) | AD Bordesholm bis AS Kiel-Zentrum | 20.6 | [junction](https://www.openstreetmap.org/node/21310386) | [exit-sign](https://www.openstreetmap.org/node/205200293): no junction of that name in OSM; placed where the slip road signed "Kiel-Zentrum" meets the road |  |
| A 226 (Z. 67) | AD Bad Schwartau bis AS Lübeck-Siems (B 75) | 3.3 | [nearby-junction](https://www.openstreetmap.org/node/5080727): junction of that name is on another road; nearest point used | [junction](https://www.openstreetmap.org/node/1690009655) |  |
| A 255 (Z. 68) | AS Hamburg-Veddel bis AD Norderelbe (vormals AK Hamburg-Süd) | 2.8 | [nearby-junction](https://www.openstreetmap.org/node/16510686): junction of that name is on another road; nearest point used | [junction](https://www.openstreetmap.org/node/3131098259) |  |
| A 352 (Z. 73) | AD Hannover-Nord (A 7) bis AD Hannover-West (A 2) | 21.9 | [junction](https://www.openstreetmap.org/node/1597597992) | [junction](https://www.openstreetmap.org/node/331415598) | check: 3.9 km of the route are on OSM ways not tagged A 352 |

## matched

| row | segment | km | from | to | note |
|---|---|---:|---|---|---|
| A 1 (Z. 1) | AS Kelberg bis AK Saarbrücken | 127.1 | [junction](https://www.openstreetmap.org/node/731653715) | [junction](https://www.openstreetmap.org/node/1519388287) |  |
| A 2 (Z. 2) | AK Oberhausen bis AD Werder (A 10) | 471.2 | [junction](https://www.openstreetmap.org/node/410162) | [junction](https://www.openstreetmap.org/node/2528455945) |  |
| A 3 (Z. 3) | BG Niederlande/Deutschland bis BG Deutschland/Österreich | 766.9 | [border](https://www.openstreetmap.org/node/9895178122): open road end at the German border, on the Niederlande side | [border](https://www.openstreetmap.org/node/323652949): open road end at the German border, on the Österreich side |  |
| A 4 (Z. 4) | BG Niederlande/Deutschland bis AS Krombach | 153.3 | [border](https://www.openstreetmap.org/node/41939025): open road end at the German border, on the Niederlande side | [junction](https://www.openstreetmap.org/node/387529111) |  |
| A 4 (Z. 4) | AD Kirchheim (A 7) bis BG Deutschland/Polen | 430.4 | [crossing](https://www.openstreetmap.org/node/1670313979): where A 4 meets A 7 at AD Kirchheim | [border](https://www.openstreetmap.org/node/849008782): open road end at the German border, on the Polen side |  |
| A 5 (Z. 5) | A 7 (Hattenbacher Dreieck) bis BG Deutschland/Schweiz | 437.6 | [junction](https://www.openstreetmap.org/node/1585064541) | [border](https://www.openstreetmap.org/node/13424209801): open road end at the German border, on the Schweiz side |  |
| A 6 (Z. 6) | BG Frankreich/Deutschland bis BG Deutschland/Tschechische Republik | 484.2 | [border](https://www.openstreetmap.org/node/279572982): open road end at the German border, on the Frankreich side | [border](https://www.openstreetmap.org/node/2096212701): open road end at the German border, on the Tschechische Republik side |  |
| A 7 (Z. 7) | BG Dänemark/Deutschland bis BG Deutschland/Österreich | 961.1 | [border](https://www.openstreetmap.org/node/13131368): open road end at the German border, on the Dänemark side | [border](https://www.openstreetmap.org/node/281466867): open road end at the German border, on the Österreich side |  |
| A 8 (Z. 8) | BG Luxemburg/Deutschland bis AS Pirmasens (Übergang A 62) | 111.1 | [border](https://www.openstreetmap.org/node/622570): open road end at the German border, on the Luxemburg side | [crossing](https://www.openstreetmap.org/node/1540690986): where A 8 meets A 62 at AS Pirmasens |  |
| A 8 (Z. 8) | AD Karlsruhe bis AS München-Obermenzing | 266.0 | [junction](https://www.openstreetmap.org/node/441023) | [junction](https://www.openstreetmap.org/node/273168) |  |
| A 8 (Z. 8) | AS München-Ramersdorf bis BG Deutschland/Österreich | 126.1 | [junction](https://www.openstreetmap.org/node/1596641897) | [border](https://www.openstreetmap.org/node/478256763): open road end at the German border, on the Österreich side |  |
| A 9 (Z. 9) | AD Potsdam bis AS München-Schwabing | 527.9 | [junction](https://www.openstreetmap.org/node/268124939) | [junction](https://www.openstreetmap.org/node/2382884) |  |
| A 10 (Z. 10) | AD Kreuz Oranienburg (B 96) über AD Havelland, AD Werder, AD Potsdam und AD Nuthetal über Schönefelder Kreuz (A 13), und AD Spreeau (A 12) und AD Barnim (A 11) bis AD Kreuz Oranienburg (B 96) | 194.8 | [junction](https://www.openstreetmap.org/node/1657863214) | [junction](https://www.openstreetmap.org/node/1657863214) |  |
| A 11 (Z. 11) | AD Barnim (A 10) bis BG Deutschland/Polen | 108.9 | [junction](https://www.openstreetmap.org/node/1313885463) | [border](https://www.openstreetmap.org/node/309372137): open road end at the German border, on the Polen side |  |
| A 12 (Z. 12) | AD Spreeau bis BG Deutschland/Polen | 57.4 | [junction](https://www.openstreetmap.org/node/21441776) | [border](https://www.openstreetmap.org/node/7744087751): open road end at the German border, on the Polen side |  |
| A 13 (Z. 13) | Schönefelder Kreuz (A 10) bis AD Dresden-Nord | 150.2 | [junction](https://www.openstreetmap.org/node/1643085345) | [junction](https://www.openstreetmap.org/node/30811433) |  |
| A 14 (Z. 14) | B 105 (Hornstorf) bis AS Karstädt | 95.7 | [crossing](https://www.openstreetmap.org/node/10173638817): where A 14 meets B 105 | [junction](https://www.openstreetmap.org/node/3152539258) |  |
| A 14 (Z. 14) | AK Magdeburg bis AD Nossen | 204.1 | [junction](https://www.openstreetmap.org/node/1052777015) | [junction](https://www.openstreetmap.org/node/800474424) |  |
| A 15 (Z. 15) | AD Spreewald bis BG Deutschland/Polen | 64.0 | [junction](https://www.openstreetmap.org/node/1629935995) | [border](https://www.openstreetmap.org/node/849038710): open road end at the German border, on the Polen side |  |
| A 17 (Z. 16) | AD Dresden-West bis BG Deutschland/Tschechien | 45.8 | [junction](https://www.openstreetmap.org/node/773684928) | [border](https://www.openstreetmap.org/node/332233836): open road end at the German border, on the Tschechien side |  |
| A 19 (Z. 17) | AS Rostock-Überseehafen bis AD Wittstock/Dosse (A 24) | 123.9 | [junction](https://www.openstreetmap.org/node/798006253) | [junction](https://www.openstreetmap.org/node/2711347152) |  |
| A 23 (Z. 20) | AD Hamburg-Nordwest bis AS Heide-West | 94.2 | [junction](https://www.openstreetmap.org/node/1412129883) | [junction](https://www.openstreetmap.org/node/189350309) |  |
| A 24 (Z. 21) | AD Hamburg-Ost bis AD Havelland (A 10) | 228.9 | [junction](https://www.openstreetmap.org/node/21377826) | [junction](https://www.openstreetmap.org/node/1779370637) |  |
| A 26 (Z. 23) | AS Stade-Ost bis AS Horneburg | 9.3 | [junction](https://www.openstreetmap.org/node/1659305567) | [junction](https://www.openstreetmap.org/node/286810147) |  |
| A 28 (Z. 25) | AD Leer (A 31) bis AD Stuhr (A 1) | 95.6 | [junction](https://www.openstreetmap.org/node/1782782948) | [junction](https://www.openstreetmap.org/node/25737669) |  |
| A 30 (Z. 27) | BG Niederlande/Deutschland bis AK Bad Oeynhausen | 135.7 | [border](https://www.openstreetmap.org/node/1553956581): open road end at the German border, on the Niederlande side | [junction](https://www.openstreetmap.org/node/32850470) |  |
| A 37 (Z. 31) | AS Beinhorn bis AS Hannover-Misburg | 9.1 | [junction](https://www.openstreetmap.org/node/309711194) | [junction](https://www.openstreetmap.org/node/26882064) |  |
| A 38 (Z. 32) | AD Drammetal bis AD Parthenaue | 219.5 | [junction](https://www.openstreetmap.org/node/494238) | [junction](https://www.openstreetmap.org/node/19814370) |  |
| A 39 (Z. 33) | AK Maschen (A 1) bis AS Lüneburg-Nord | 27.4 | [junction](https://www.openstreetmap.org/node/95966209) | [junction](https://www.openstreetmap.org/node/1659285507) |  |
| A 39 (Z. 33) | AS Weyhausen bis AD Salzgitter (A 7) | 68.2 | [junction](https://www.openstreetmap.org/node/34677156) | [junction](https://www.openstreetmap.org/node/1406172021) |  |
| A 40 (Z. 34) | BG Niederlande/Deutschland bis Anschluss B 1 (nahe Dortmund-Barop) | 55.2 | [border](https://www.openstreetmap.org/node/12529935104): open road end at the German border, on the Niederlande side | [crossing](https://www.openstreetmap.org/node/251740591): where A 40 meets B 1 (several places; nearest used) |  |
| A 42 (Z. 35) | AK Kamp-Lintfort bis AS Dortmund-Bodelschwingh | 57.9 | [junction](https://www.openstreetmap.org/node/30898221) | [junction](https://www.openstreetmap.org/node/775805855) |  |
| A 44 (Z. 37) | BG Belgien/Deutschland bis AS Mönchengladbach-Odenkirchen | 57.1 | [border](https://www.openstreetmap.org/node/1601747178): open road end at the German border, on the Belgien side | [junction](https://www.openstreetmap.org/node/233074964) |  |
| A 44 (Z. 37) | AS Mönchengladbach-Ost bis Kreuz Ratingen-Ost | 37.4 | [junction](https://www.openstreetmap.org/node/258081077) | [junction](https://www.openstreetmap.org/node/323153853) |  |
| A 44 (Z. 37) | AS Heiligenhaus-Hetterscheidt bis Essen-Heisingen | 11.6 | [junction](https://www.openstreetmap.org/node/746716495) | [junction](https://www.openstreetmap.org/node/69643296) |  |
| A 44 (Z. 37) | Anschluss B 1 (vor AK Dortmund/Unna) bis AD Kassel-Süd (A 7) | 147.3 | [crossing](https://www.openstreetmap.org/node/32188208): where A 44 meets B 1 at AK Dortmund/Unna | [junction](https://www.openstreetmap.org/node/18640451) |  |
| A 45 (Z. 38) | AK Dortmund-Nordwest bis Seligenstädter Dreieck (A 3) | 255.9 | [junction](https://www.openstreetmap.org/node/748401580) | [junction](https://www.openstreetmap.org/node/2441945794) |  |
| A 46 (Z. 39) | AS Heinsberg bis AK Neuss-West | 46.9 | [junction](https://www.openstreetmap.org/node/4417483952) | [junction](https://www.openstreetmap.org/node/5278985) |  |
| A 46 (Z. 39) | AD Neuss-Süd bis AK Wuppertal-Nord | 43.3 | [junction](https://www.openstreetmap.org/node/1080867137) | [junction](https://www.openstreetmap.org/node/234128) |  |
| A 46 (Z. 39) | Anschluss L 702 (bei km –0,7 vor AK Hagen) bis AS Hemer | 16.8 | [crossing](https://www.openstreetmap.org/node/1468108392): where A 46 meets L 702 | [junction](https://www.openstreetmap.org/node/9001418) |  |
| A 46 (Z. 39) | AS Neheim bis AS Bestwig | 35.0 | [junction](https://www.openstreetmap.org/node/260217170) | [junction](https://www.openstreetmap.org/node/1760041569) |  |
| A 48 (Z. 40) | AD Vulkaneifel bis AD Dernbach | 77.1 | [junction](https://www.openstreetmap.org/node/3199049525) | [junction](https://www.openstreetmap.org/node/20910850) |  |
| A 49 (Z. 41) | AK Kassel-Mitte (A 7) bis Ohmtal-Dreieck (A 5) | 85.9 | [junction](https://www.openstreetmap.org/node/279265085) | [junction](https://www.openstreetmap.org/node/6765422567) |  |
| A 52 (Z. 42) | BG Niederlande/Deutschland bis Anschluss B 7 (bei km 46,7 nahe AS Büderich) | 46.9 | [border](https://www.openstreetmap.org/node/1551035641): open road end at the German border, on the Niederlande side | [crossing](https://www.openstreetmap.org/node/844845701): where A 52 meets B 7 at AS Büderich |  |
| A 52 (Z. 42) | Anschluss B 1 (bei km 54,0 vor AS Düsseldorf-Rath) bis AD Essen-Ost | 28.9 | [crossing](https://www.openstreetmap.org/node/1301768960): where A 52 meets B 1 | [junction](https://www.openstreetmap.org/node/160725) |  |
| A 52 (Z. 42) | Anschluss B 224 (bei km 3,0 vor Gelsenkirchen-Buer-West) bis AK Marl-Nord | 16.3 | [crossing](https://www.openstreetmap.org/node/2887788297): where A 52 meets B 224 (several places; nearest used) | [junction](https://www.openstreetmap.org/node/30310198) |  |
| A 57 (Z. 43) | BG Niederlande/Deutschland bis AS Köln-Ehrenfeld (Innere Kanalstraße) | 116.1 | [border](https://www.openstreetmap.org/node/31151103): open road end at the German border, on the Niederlande side | [junction](https://www.openstreetmap.org/node/457921) |  |
| A 59 (Z. 44) | AK Düsseldorf-Süd bis Anschluss L 108 (bei km 20,5 nahe AK Leverkusen-West) | 19.2 | [junction](https://www.openstreetmap.org/node/1545944974) | [crossing](https://www.openstreetmap.org/node/7801224358): where A 59 meets L 108 |  |
| A 59 (Z. 44) | AD Köln-Heumar bis AK Bonn-Ost | 25.3 | [junction](https://www.openstreetmap.org/node/8245479643) | [junction](https://www.openstreetmap.org/node/11132640) |  |
| A 60 (Z. 45) | Rüsselsheimer Dreieck (A 67) bis AD Nahetal | 44.3 | [junction](https://www.openstreetmap.org/node/503737) | [junction](https://www.openstreetmap.org/node/162886) |  |
| A 60 (Z. 45) | B 50 (54516 Wittlich) bis BG Deutschland/Belgien | 57.8 | [crossing](https://www.openstreetmap.org/node/14213984146): where A 60 meets B 50 (several places; nearest used) | [border](https://www.openstreetmap.org/node/4795448833): open road end at the German border, on the Belgien side |  |
| A 61 (Z. 46) | BG Niederlande/Deutschland bis AS Mönchengladbach-Wanlo | 35.9 | [border](https://www.openstreetmap.org/node/1204144638): open road end at the German border, on the Niederlande side | [junction](https://www.openstreetmap.org/node/7031031429) |  |
| A 61 (Z. 46) | AS Jackerath bis zur Überleitung auf die A 6 (Autobahndreieck Hockenheim AS 65) | 241.6 | [junction](https://www.openstreetmap.org/node/1815637623) | [crossing](https://www.openstreetmap.org/node/66706404): where A 61 meets A 6 (several places; nearest used) |  |
| A 62 (Z. 47) | AD Nonnweiler bis Übergang A 8 (bei 66954 Pirmasens) | 80.1 | [junction](https://www.openstreetmap.org/node/50595216) | [crossing](https://www.openstreetmap.org/node/254773703): where A 62 meets A 8 |  |
| A 63 (Z. 48) | AK Mainz-Süd bis AD Kaiserslautern | 69.3 | [junction](https://www.openstreetmap.org/node/8023957) | [junction](https://www.openstreetmap.org/node/8024540) |  |
| A 65 (Z. 49) | Übergang B 9 (bei 67112 Mutterstadt) bis AS Wörther Kreuz (B 9/B 10) | 0.0 | [crossing](https://www.openstreetmap.org/node/412277): where A 65 meets B 9 (several places; nearest used) | [junction](https://www.openstreetmap.org/node/412277) |  |
| A 66 (Z. 50) | AS Wiesbaden-Frauenstein (B 42) bis Nordwestkreuz Frankfurt am Main | 33.7 | [junction](https://www.openstreetmap.org/node/1562395966) | [junction](https://www.openstreetmap.org/node/507123) |  |
| A 67 (Z. 51) | Mönchhof-Dreieck (A 3) bis Viernheimer Kreuz (A 6) | 57.6 | [junction](https://www.openstreetmap.org/node/1623455825) | [junction](https://www.openstreetmap.org/node/502952) |  |
| A 70 (Z. 52) | AK Schweinfurt/Werneck bis AD Bayreuth/Kulmbach | 119.9 | [junction](https://www.openstreetmap.org/node/12454218) | [junction](https://www.openstreetmap.org/node/21525763) |  |
| A 71 (Z. 53) | AD Südharz (A 38) bis AD Werntal (A 70) | 220.0 | [junction](https://www.openstreetmap.org/node/3047982871) | [junction](https://www.openstreetmap.org/node/32925507) |  |
| A 73 (Z. 55) | AD Suhl (A 71) bis AS Nürnberg/Fürth | 154.1 | [junction](https://www.openstreetmap.org/node/12996309190) | [junction](https://www.openstreetmap.org/node/31172474) |  |
| A 73 (Z. 55) | AS Nürnberg-Hafen-Ost bis AD Nürnberg-Feucht | 13.4 | [junction](https://www.openstreetmap.org/node/251829695) | [junction](https://www.openstreetmap.org/node/26609271) |  |
| A 81 (Z. 56) | AD Würzburg-West bis AS Gottmadingen | 283.5 | [junction](https://www.openstreetmap.org/node/20696941) | [junction](https://www.openstreetmap.org/node/2136750970) |  |
| A 92 (Z. 57) | AD München-Feldmoching bis AS Deggendorf-Mitte | 133.4 | [junction](https://www.openstreetmap.org/node/129082) | [junction](https://www.openstreetmap.org/node/292872709) |  |
| A 93 (Z. 58) | AD Hochfranken bis AD Holledau | 242.8 | [junction](https://www.openstreetmap.org/node/70917097) | [junction](https://www.openstreetmap.org/node/227903) |  |
| A 93 (Z. 58) | AD Inntal bis BG Deutschland/Österreich | 24.8 | [junction](https://www.openstreetmap.org/node/155537) | [border](https://www.openstreetmap.org/node/36750936): open road end at the German border, on the Österreich side |  |
| A 94 (Z. 59) | AS München-Steinhausen bis AS Burghausen | 97.2 | [junction](https://www.openstreetmap.org/node/1573155839) | [junction](https://www.openstreetmap.org/node/270912782) |  |
| A 96 (Z. 61) | BG Österreich/Deutschland bis AS München-Sendling | 171.2 | [border](https://www.openstreetmap.org/node/18157949): open road end at the German border, on the Österreich side | [junction](https://www.openstreetmap.org/node/147086) |  |
| A 98 (Z. 62) | AD Weil am Rhein bis AD Hochrhein | 15.6 | [junction](https://www.openstreetmap.org/node/9323948) | [junction](https://www.openstreetmap.org/node/1656231784) |  |
| A 99 (Z. 63) | AD München-Süd-West bis AK München-Süd | 53.7 | [junction](https://www.openstreetmap.org/node/281774) | [junction](https://www.openstreetmap.org/node/375839) |  |
| A 115 (Z. 64) | AD Nuthetal bis AS Kleinmachnow | 13.6 | [junction](https://www.openstreetmap.org/node/390039422) | [junction](https://www.openstreetmap.org/node/1940748551) |  |
| A 210 (Z. 65) | AK Kiel-West bis AS Schacht-Audorf | 22.6 | [junction](https://www.openstreetmap.org/node/319322573) | [junction](https://www.openstreetmap.org/node/272613355) |  |
| A 261 (Z. 69) | AD Hamburg-Süd-West bis AD Buchholz (A 1) | 10.0 | [junction](https://www.openstreetmap.org/node/491213) | [crossing](https://www.openstreetmap.org/node/1657421978): where A 261 meets A 1 |  |
| A 280 (Z. 70) | BG Niederlande/Deutschland bis AD Bunde (A 31) | 4.2 | [border](https://www.openstreetmap.org/node/48123661): open road end at the German border, on the Niederlande side | [junction](https://www.openstreetmap.org/node/27316775) |  |
| A 281 (Z. 71) | gesamt | 0.0 | whole-road | whole-road |  |
| A 293 (Z. 72) | AK Oldenburg-Nord bis AD Oldenburg-West | 7.2 | [junction](https://www.openstreetmap.org/node/83605104) | [junction](https://www.openstreetmap.org/node/199286708) |  |
| A 391 (Z. 74) | AS Braunschweig-Wenden bis AD Braunschweig-Südwest (A 39) | 12.7 | [junction](https://www.openstreetmap.org/node/27587349) | [junction](https://www.openstreetmap.org/node/761828186) |  |
| A 392 (Z. 75) | AS Watenbüttel-Ost bis AS Braunschweig-Hamburger Straße | 3.6 | [junction](https://www.openstreetmap.org/node/1537545749) | [junction](https://www.openstreetmap.org/node/354035405) |  |
| A 445 (Z. 76) | AS Werl-Nord bis AS Neheim | 13.6 | [junction](https://www.openstreetmap.org/node/9113635) | [junction](https://www.openstreetmap.org/node/260217170) |  |
| A 448 (Z. 77) | AD Bochum-West bis AK Dortmund/Witten | 18.4 | [junction](https://www.openstreetmap.org/node/799032995) | [junction](https://www.openstreetmap.org/node/732912205) |  |
| A 480 (Z. 78) | Reiskirchener Dreieck (A 5) bis AS Wettenberg/Anbindung an B 429 | 14.1 | [junction](https://www.openstreetmap.org/node/20911260) | [crossing](https://www.openstreetmap.org/node/28057290): where A 480 meets B 429 |  |
| A 485 (Z. 79) | Gießener Nordkreuz bis Anschluss B 3 südlich Langgöns | 0.5 | [junction](https://www.openstreetmap.org/node/1650688065) | [crossing](https://www.openstreetmap.org/node/321328124): where A 485 meets B 3 (several places; nearest used) |  |
| A 516 (Z. 80) | AK Oberhausen bis AS Oberhausen-Eisenheim | 4.2 | [junction](https://www.openstreetmap.org/node/1617640900) | [junction](https://www.openstreetmap.org/node/75661598) |  |
| A 524 (Z. 81) | Anschluss B 288 (bei km 7,7 nahe AK Duisburg-Süd) bis AD Breitscheid | 9.1 | [crossing](https://www.openstreetmap.org/node/1355417114): where A 524 meets B 288 | [junction](https://www.openstreetmap.org/node/321421137) |  |
| A 535 (Z. 82) | AD Velbert-Nord bis AD Sonnborner Kreuz | 14.1 | [junction](https://www.openstreetmap.org/node/68753204) | [junction](https://www.openstreetmap.org/node/267048400) |  |
| A 542 (Z. 84) | AD Monheim-Süd bis AD Langenfeld | 5.9 | [junction](https://www.openstreetmap.org/node/759906722) | [junction](https://www.openstreetmap.org/node/52896845) |  |
| A 553 (Z. 86) | AK Bliesheim bis Anschluss B 51 (bei km 13,2 nahe AS Brühl-Nord) | 12.7 | [junction](https://www.openstreetmap.org/node/343290492) | [crossing](https://www.openstreetmap.org/node/7893544757): where A 553 meets B 51 |  |
| A 555 (Z. 87) | Anschluss Köln-Bayenthal (Verteilerkreis/B 51) bis Anschluss Bonn-Zentrum (Verteilerkreis Bonn) | 20.5 | [junction](https://www.openstreetmap.org/node/359356) | [junction](https://www.openstreetmap.org/node/26381241) |  |
| A 559 (Z. 88) | Anschluss L 124 (bei km 4,7 nahe AK Köln-Gremberg) bis AD Köln-Porz | 4.7 | [crossing](https://www.openstreetmap.org/node/1457825555): where A 559 meets L 124 at AK Köln-Gremberg | [junction](https://www.openstreetmap.org/node/1458612984) |  |
| A 560 (Z. 89) | AD Sankt Augustin bis Anschluss B 8 (bei km 13,2 nahe AS Hennef (Sieg)-Ost) | 8.8 | [junction](https://www.openstreetmap.org/node/21256265) | [crossing](https://www.openstreetmap.org/node/1945942364): where A 560 meets B 8 |  |
| A 565 (Z. 91) | LG Nordrhein-Westfalen/Rheinland-Pfalz bis Übergang B 257 (53501 Grafschaft-Gelsdorf) | 0.3 | [state-border](https://www.openstreetmap.org/node/1122217928): where the road crosses the Nordrhein-Westfalen/Rheinland-Pfalz border | [crossing](https://www.openstreetmap.org/node/2415704212): where A 565 meets B 257 |  |
| A 571 (Z. 92) | AD Sinzig bis Übergang B 266 (53474 Bad Neuenahr-Ahrweiler) | 1.9 | [junction](https://www.openstreetmap.org/node/31303387) | [crossing](https://www.openstreetmap.org/node/346798505): where A 571 meets B 266 |  |
| A 573 (Z. 93) | AD Bad Neuenahr-Ahrweiler bis Übergang B 266 (53474 Bad Neuenahr-Ahrweiler) | 2.9 | [junction](https://www.openstreetmap.org/node/27024077) | [crossing](https://www.openstreetmap.org/node/1125090029): where A 573 meets B 266 |  |
| A 602 (Z. 94) | AD Moseltal bis Übergang B 49 (54292 Trier) | 8.9 | [junction](https://www.openstreetmap.org/node/20834238) | [crossing](https://www.openstreetmap.org/node/60369956): where A 602 meets B 49 |  |
| A 620 (Z. 95) | AS Ensdorf bis AD Saarlouis | 6.8 | [junction](https://www.openstreetmap.org/node/348027860) | [junction](https://www.openstreetmap.org/node/278238397) |  |
| A 623 (Z. 96) | AD Friedrichsthal (A 8) bis AS Saarbrücken-Ludwigsberg | 11.4 | [junction](https://www.openstreetmap.org/node/619814) | [junction](https://www.openstreetmap.org/node/1521815699) |  |
| A 643 (Z. 97) | Schiersteiner Kreuz (A 66) bis AD Mainz | 6.2 | [junction](https://www.openstreetmap.org/node/2413328) | [junction](https://www.openstreetmap.org/node/2412915) |  |
| A 659 (Z. 99) | LG Baden-Württemberg/Hessen bis LG Hessen/Baden-Württemberg | 0.0 | [state-border](https://www.openstreetmap.org/node/1410758226): where the road crosses the Baden-Württemberg/Hessen border (2 places; the one that gives the shortest section is used) | [state-border](https://www.openstreetmap.org/node/1410758226): where the road crosses the Baden-Württemberg/Hessen border (2 places; the one that gives the shortest section is used) |  |
| A 661 (Z. 100) | Bad Homburger Kreuz (A 5) bis AS Langen | 27.8 | [junction](https://www.openstreetmap.org/node/504300) | [junction](https://www.openstreetmap.org/node/504081) |  |
| A 671 (Z. 101) | Mainspitz-Dreieck (A 60) bis AS Wiesbaden-Mainzer Straße (A 66/B 263) | 10.9 | [junction](https://www.openstreetmap.org/node/488499) | [crossing](https://www.openstreetmap.org/node/1576996809): where A 671 meets A 66 at AS Wiesbaden-Mainzer Straße |  |
| A 672 (Z. 102) | Dreieck Darmstadt/Griesheim (A 67) bis Anschluss B 26 | 2.7 | [junction](https://www.openstreetmap.org/node/511007) | [crossing](https://www.openstreetmap.org/node/376430): where A 672 meets B 26 |  |
| A 864 (Z. 103) | Dreieck Bad Dürrheim mit BAB 81 bis zum Anschluss an die B 27 bei Donaueschingen | 5.1 | [crossing](https://www.openstreetmap.org/node/121782708): where A 864 meets A 81 | [crossing](https://www.openstreetmap.org/node/120339742): where A 864 meets B 27 |  |
| A 952 (Z. 104) | AD Starnberg bis AS Percha | 4.4 | [junction](https://www.openstreetmap.org/node/1572453703) | [junction](https://www.openstreetmap.org/node/8700462) |  |
| A 980 (Z. 105) | AD Allgäu bis AS Waltenhofen | 4.3 | [junction](https://www.openstreetmap.org/node/267411239) | [junction](https://www.openstreetmap.org/node/282393478) |  |


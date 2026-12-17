// Package osm reads the subset of OpenStreetMap data the project needs from
// an OPL file (osmium's text format, nodes before ways).
package osm

import (
	"bufio"
	"io"
	"sort"
	"strconv"
	"strings"
)

// Data holds nodes, ways and junction nodes.
type Data struct {
	nodeID   []int64
	lat, lon []float64
	Ways     []Way
	// Junctions maps node ID to the name/ref of a highway=motorway_junction.
	Junctions map[int64]Junction
	// Boundaries maps the name of a country/state boundary relation
	// (admin_level 2 or 4) to its member way IDs.
	Boundaries map[string][]int64
	// BoundaryWays holds the node lists of ways without a highway tag.
	BoundaryWays map[int64][]int64
	// Postcodes maps a postcode to the member ways of its boundary relation.
	Postcodes map[string][]int64
	// Addresses are nodes and buildings with addr:housenumber.
	Addresses []Address
	// Places are place=* nodes (cities, towns, villages, suburbs ...).
	Places []Place

	addrWays map[int64]Address // building addresses until their centroid is known
}

// Address is an address point.
type Address struct {
	Street, HouseNo, Postcode string
	Lat, Lon                  float64
}

// Place is a named place node.
type Place struct {
	Name, Kind string
	Lat, Lon   float64
}

// Way is an OSM way with the tags the project uses.
type Way struct {
	ID      int64
	Highway string
	Ref     []string // split on ";", e.g. ["A 2", "E 30"]
	Name    string
	Oneway  string
	// Access is "no" when the way is closed to traffic; MaxWeight is the
	// maxweight tag in tonnes (0 when absent or not a plain number).
	Access    string
	MaxWeight float64
	Nodes     []int64
	// Destination is the signed destination of a slip road, split on ";".
	Destination []string
}

// Junction is a highway=motorway_junction node.
type Junction struct {
	Name string
	Ref  string
}

// Coord returns the position of a node.
func (d *Data) Coord(id int64) (lat, lon float64, ok bool) {
	i := sort.Search(len(d.nodeID), func(i int) bool { return d.nodeID[i] >= id })
	if i == len(d.nodeID) || d.nodeID[i] != id {
		return 0, 0, false
	}
	return d.lat[i], d.lon[i], true
}

// Read parses one or more OPL files. Ways with a highway tag are kept as
// roads; other ways are kept as possible boundary members.
func Read(rs ...io.Reader) (*Data, error) {
	d := &Data{Junctions: map[int64]Junction{}, Boundaries: map[string][]int64{}, BoundaryWays: map[int64][]int64{},
		Postcodes: map[string][]int64{}, addrWays: map[int64]Address{}}
	seenWay := map[int64]bool{}
	sorted := true
	for _, r := range rs {
		if err := d.read(r, seenWay, &sorted); err != nil {
			return nil, err
		}
	}
	if !sorted {
		d.sortNodes()
	}
	// building addresses: centroid of their nodes
	// in way-id order: addrWays is a map, and an address found twice
	// (a node and a building) must resolve the same way on every run
	ids := make([]int64, 0, len(d.addrWays))
	for id := range d.addrWays {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		a := d.addrWays[id]
		nodes := d.BoundaryWays[id]
		var n int
		for _, nd := range nodes {
			if la, lo, ok := d.Coord(nd); ok {
				a.Lat += la
				a.Lon += lo
				n++
			}
		}
		if n > 0 {
			a.Lat /= float64(n)
			a.Lon /= float64(n)
			d.Addresses = append(d.Addresses, a)
		}
	}
	d.addrWays = nil
	// drop boundary ways no relation uses
	used := map[int64]bool{}
	for _, ws := range d.Boundaries {
		for _, w := range ws {
			used[w] = true
		}
	}
	for _, ws := range d.Postcodes {
		for _, w := range ws {
			used[w] = true
		}
	}
	for id := range d.BoundaryWays {
		if !used[id] {
			delete(d.BoundaryWays, id)
		}
	}
	return d, nil
}

func (d *Data) read(r io.Reader, seenWay map[int64]bool, sortedp *bool) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	sorted := *sortedp
	for sc.Scan() {
		line := sc.Text()
		if len(line) < 2 {
			continue
		}
		switch line[0] {
		case 'n':
			id, tags, x, y := parseNode(line)
			if n := len(d.nodeID); n > 0 && d.nodeID[n-1] >= id {
				sorted = false
			}
			d.nodeID = append(d.nodeID, id)
			d.lat = append(d.lat, y)
			d.lon = append(d.lon, x)
			if tags != "" {
				if strings.Contains(tags, "highway=motorway_junction") {
					t := parseTags(tags)
					d.Junctions[id] = Junction{Name: t["name"], Ref: t["ref"]}
				}
				if strings.Contains(tags, "addr:housenumber=") || strings.Contains(tags, "place=") {
					t := parseTags(tags)
					if t["addr:housenumber"] != "" && t["addr:street"] != "" {
						d.Addresses = append(d.Addresses, Address{t["addr:street"], t["addr:housenumber"], t["addr:postcode"], y, x})
					}
					if t["place"] != "" && t["name"] != "" {
						d.Places = append(d.Places, Place{t["name"], t["place"], y, x})
					}
				}
				if strings.Contains(tags, "highway=services") || strings.Contains(tags, "highway=rest_area") || strings.Contains(tags, "amenity=fuel") {
					t := parseTags(tags)
					if t["name"] != "" {
						k := t["highway"]
						if k == "" {
							k = "fuel"
						}
						d.Places = append(d.Places, Place{t["name"], k, y, x})
					}
				}
			}
		case 'w':
			w, ok := parseWay(line)
			if seenWay[w.ID] {
				continue
			}
			seenWay[w.ID] = true
			if ok {
				d.Ways = append(d.Ways, w)
			} else if len(w.Nodes) > 1 {
				d.BoundaryWays[w.ID] = w.Nodes
				if _, f := fields(line); strings.Contains(f['T'], "addr:housenumber=") {
					t := parseTags(f['T'])
					if t["addr:street"] != "" {
						d.addrWays[w.ID] = Address{Street: t["addr:street"], HouseNo: t["addr:housenumber"], Postcode: t["addr:postcode"]}
					}
				}
			}
		case 'r':
			id, f := fields(line)
			_ = id
			t := parseTags(f['T'])
			if t["boundary"] == "postal_code" && t["postal_code"] != "" {
				for _, m := range strings.Split(f['M'], ",") {
					if strings.HasPrefix(m, "w") {
						ref, _, _ := strings.Cut(m[1:], "@")
						if v, err := strconv.ParseInt(ref, 10, 64); err == nil {
							d.Postcodes[t["postal_code"]] = append(d.Postcodes[t["postal_code"]], v)
						}
					}
				}
				continue
			}
			if t["boundary"] != "administrative" || (t["admin_level"] != "2" && t["admin_level"] != "4") || t["name"] == "" {
				continue
			}
			for _, m := range strings.Split(f['M'], ",") {
				if strings.HasPrefix(m, "w") {
					ref, _, _ := strings.Cut(m[1:], "@")
					if v, err := strconv.ParseInt(ref, 10, 64); err == nil {
						d.Boundaries[t["name"]] = append(d.Boundaries[t["name"]], v)
					}
				}
			}
		}
	}
	*sortedp = sorted
	return sc.Err()
}

func (d *Data) sortNodes() {
	{
		idx := make([]int, len(d.nodeID))
		for i := range idx {
			idx[i] = i
		}
		sort.Slice(idx, func(a, b int) bool { return d.nodeID[idx[a]] < d.nodeID[idx[b]] })
		ids, la, lo := make([]int64, len(idx)), make([]float64, len(idx)), make([]float64, len(idx))
		for i, j := range idx {
			ids[i], la[i], lo[i] = d.nodeID[j], d.lat[j], d.lon[j]
		}
		// drop duplicates (a node can be in several files)
		k := 0
		for i := range ids {
			if i > 0 && ids[i] == ids[k-1] {
				continue
			}
			ids[k], la[k], lo[k] = ids[i], la[i], lo[i]
			k++
		}
		d.nodeID, d.lat, d.lon = ids[:k], la[:k], lo[:k]
	}
}

func fields(line string) (id int64, f map[byte]string) {
	parts := strings.Split(line, " ")
	id, _ = strconv.ParseInt(parts[0][1:], 10, 64)
	f = map[byte]string{}
	for _, p := range parts[1:] {
		if p != "" {
			f[p[0]] = p[1:]
		}
	}
	return id, f
}

func parseNode(line string) (id int64, tags string, x, y float64) {
	id, f := fields(line)
	x, _ = strconv.ParseFloat(f['x'], 64)
	y, _ = strconv.ParseFloat(f['y'], 64)
	return id, f['T'], x, y
}

func parseWay(line string) (Way, bool) {
	id, f := fields(line)
	t := parseTags(f['T'])
	w := Way{ID: id, Highway: t["highway"], Name: t["name"], Oneway: t["oneway"], Access: t["access"]}
	if bn := t["bridge:name"]; bn != "" && bn != w.Name {
		// "Moorfleeter Brücke": bridges are often named only here
		w.Name = strings.TrimPrefix(w.Name+";"+bn, ";")
	}
	if t["hgv"] == "no" && w.Access == "" {
		w.Access = "hgv=no"
	}
	if mw, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(t["maxweight"], " t")), 64); err == nil {
		w.MaxWeight = mw
	}
	for _, r := range strings.Split(t["ref"], ";") {
		if r = strings.TrimSpace(r); r != "" {
			w.Ref = append(w.Ref, r)
		}
	}
	if strings.HasSuffix(w.Highway, "_link") {
		for _, r := range strings.Split(t["destination"], ";") {
			if r = strings.TrimSpace(r); r != "" {
				w.Destination = append(w.Destination, r)
			}
		}
	}
	if nl := f['N']; nl != "" {
		for _, n := range strings.Split(nl, ",") {
			v, err := strconv.ParseInt(strings.TrimPrefix(n, "n"), 10, 64)
			if err == nil {
				w.Nodes = append(w.Nodes, v)
			}
		}
	}
	return w, w.Highway != ""
}

// parseTags decodes "k=v,k2=v2" with OPL %hex% escapes.
func parseTags(s string) map[string]string {
	m := map[string]string{}
	if s == "" {
		return m
	}
	for _, kv := range strings.Split(s, ",") {
		k, v, _ := strings.Cut(kv, "=")
		m[unescape(k)] = unescape(v)
	}
	return m
}

func unescape(s string) string {
	if !strings.Contains(s, "%") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '%' {
			if j := strings.IndexByte(s[i+1:], '%'); j >= 0 {
				if r, err := strconv.ParseUint(s[i+1:i+1+j], 16, 32); err == nil {
					b.WriteRune(rune(r))
					i += j + 1
					continue
				}
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

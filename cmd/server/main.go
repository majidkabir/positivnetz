// Command server serves the map page and the data. It is meant to run behind
// a reverse proxy that strips a path prefix (e.g. /positivnetz/).
package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type file struct {
	body, gz []byte
	ctype    string
}

// commit is set at build time (-X main.commit=…) and shown in meta.json.
var commit = "dev"

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	webDir := flag.String("web", "web", "static files")
	dataDir := flag.String("data", "data", "data folder of the repository")
	legal := flag.String("legal-url", os.Getenv("LEGAL_URL"), "link to the privacy page shown on the page (or env LEGAL_URL)")
	imprint := flag.String("imprint-url", os.Getenv("IMPRINT_URL"), "link to the Impressum shown on the page (or env IMPRINT_URL)")
	flag.Parse()

	files := map[string]*file{}
	add := func(name, ctype string, b []byte) {
		var z bytes.Buffer
		w, _ := gzip.NewWriterLevel(&z, gzip.BestCompression)
		w.Write(b)
		w.Close()
		files[name] = &file{body: b, gz: z.Bytes(), ctype: ctype}
	}
	meta := map[string]any{}
	fixes, fixSections := federalFixes(filepath.Join(*dataDir, "network", "laender"))
	for _, kind := range []string{"autobahn", "bundesstrasse"} {
		b, err := os.ReadFile(filepath.Join(*dataDir, "network", kind+".geojson"))
		must(err)
		b, err = mergeFeatures(b, fixes[kind])
		must(err)
		web, counts, info, err := forWeb(b)
		must(err)
		add("/data/"+kind+".geojson", "application/geo+json", web)
		for k, v := range info {
			meta[k] = v
		}
		r, err := os.ReadFile(filepath.Join(*dataDir, "network", kind+"-report.md"))
		must(err)
		add("/data/"+kind+"-report.md", "text/plain; charset=utf-8", r)
		if sj, err := os.ReadFile(filepath.Join(*dataDir, "network", kind+"-sections.json")); err == nil {
			sj, counts = mergeSections(sj, fixSections, counts)
			add("/data/"+kind+"-sections.json", "application/json", sj)
		}
		meta[kind] = counts
	}
	// Länder lists: one layer and one list for all
	if lb, ls, lc, err := laender(filepath.Join(*dataDir, "network", "laender")); err == nil && lb != nil {
		web, _, _, err := forWeb(lb)
		must(err)
		add("/data/laender.geojson", "application/geo+json", web)
		add("/data/laender-sections.json", "application/json", ls)
		meta["laender"] = lc
	}
	if sb, sc, err := stops(filepath.Join(*dataDir, "network", "laender")); err == nil && sb != nil {
		add("/data/stops.geojson", "application/geo+json", sb)
		meta["stops"] = sc
	}
	chs, err := filepath.Glob(filepath.Join(*dataDir, "changes", "*.json"))
	must(err)
	var latest string
	for _, c := range chs {
		if c > latest {
			latest = c
		}
	}
	if latest != "" {
		b, err := os.ReadFile(latest)
		must(err)
		add("/data/changes.json", "application/json", b)
		meta["changes"] = strings.TrimSuffix(filepath.Base(latest), ".json")
	}
	if *legal != "" {
		meta["legal_url"] = *legal
	}
	if *imprint != "" {
		meta["imprint_url"] = *imprint
	}
	meta["build"] = commit
	mb, _ := json.Marshal(meta)
	add("/data/meta.json", "application/json", mb)

	static := http.FileServer(http.Dir(*webDir))
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	mux.HandleFunc("/data/", func(w http.ResponseWriter, r *http.Request) {
		f, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", f.ctype)
		w.Header().Set("Cache-Control", "public, max-age=3600")
		if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			w.Header().Set("Content-Encoding", "gzip")
			w.Write(f.gz)
			return
		}
		w.Write(f.body)
	})
	mux.Handle("/", security(static))
	srv := &http.Server{Addr: *addr, Handler: logReq(mux), ReadHeaderTimeout: 10 * time.Second}
	log.Printf("listening on %s", *addr)
	log.Fatal(srv.ListenAndServe())
}

// security sets headers for the HTML page. Map tiles come from OpenFreeMap.
func security(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: blob: https://tiles.openfreemap.org; "+
			"connect-src 'self' https://tiles.openfreemap.org; worker-src blob:; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		h.ServeHTTP(w, r)
	})
}

// logReq logs method, path, status class and duration. No IPs, no query
// strings: the server does not record who looked at what.
func logReq(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t := time.Now()
		h.ServeHTTP(w, r)
		if r.URL.Path != "/healthz" {
			log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(t).Round(time.Millisecond))
		}
	})
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

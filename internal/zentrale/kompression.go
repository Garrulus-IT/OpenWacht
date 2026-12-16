// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

// Kompression großer Listen (1.0.22). Die Oberfläche lädt Geräte, Sensoren,
// Checks und Abfragen alle 15 bis 60 Sekunden; bei 250 Geräten mit 2400
// Sensoren sind das mehrere MB JSON je Runde. gzip schrumpft sie auf etwa ein
// Zehntel.
//
// Nur für ausgewählte lesende Listen ohne Geheimnisse (kein CSRF-Token, keine
// Zugangsdaten): Komprimierte Antworten mit Geheimnis und Eingaben eines
// Angreifers wären anfällig für BREACH.

import (
	"compress/gzip"
	"net/http"
	"strings"
	"sync"
)

var gzipPool = sync.Pool{New: func() any {
	w, _ := gzip.NewWriterLevel(nil, gzip.BestSpeed)
	return w
}}

type gzipResponse struct {
	http.ResponseWriter
	gz      *gzip.Writer
	written bool
}

func (g *gzipResponse) WriteHeader(code int) {
	if g.written {
		return
	}
	g.written = true
	h := g.Header()
	if code >= 200 && code != http.StatusNoContent && code != http.StatusNotModified && h.Get("Content-Encoding") == "" {
		h.Del("Content-Length")
		h.Set("Content-Encoding", "gzip")
		g.gz = gzipPool.Get().(*gzip.Writer)
		g.gz.Reset(g.ResponseWriter)
	}
	g.ResponseWriter.WriteHeader(code)
}

func (g *gzipResponse) Write(b []byte) (int, error) {
	if !g.written {
		g.WriteHeader(http.StatusOK)
	}
	if g.gz != nil {
		return g.gz.Write(b)
	}
	return g.ResponseWriter.Write(b)
}

func (g *gzipResponse) close() {
	if g.gz != nil {
		g.gz.Close()
		gzipPool.Put(g.gz)
		g.gz = nil
	}
}

// acceptsGzip: Der Browser nimmt gzip an (q=0 heißt nein).
func acceptsGzip(r *http.Request) bool {
	for _, part := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		name, q, _ := strings.Cut(strings.TrimSpace(part), ";")
		if strings.EqualFold(strings.TrimSpace(name), "gzip") {
			return strings.ReplaceAll(strings.TrimSpace(q), " ", "") != "q=0"
		}
	}
	return false
}

// compressed: gzip für eine lesende Liste.
func compressed(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Accept-Encoding")
		if r.Method != http.MethodGet || !acceptsGzip(r) {
			next.ServeHTTP(w, r)
			return
		}
		g := &gzipResponse{ResponseWriter: w}
		defer g.close()
		next.ServeHTTP(g, r)
	})
}

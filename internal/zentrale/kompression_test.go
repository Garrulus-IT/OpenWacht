// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Große Listen kommen gzip-komprimiert, wenn der Browser es annimmt; ohne
// Annahme und bei anderen Routen unverändert (1.0.22).
func TestKompressionListen(t *testing.T) {
	verwaltungSetup(t)
	c := as(t, "v_it")
	get := func(path, enc string) *http.Response {
		t.Helper()
		req, _ := http.NewRequest("GET", c.base+path, nil)
		if enc != "" {
			req.Header.Set("Accept-Encoding", enc)
		}
		for _, ck := range c.cookies {
			req.AddCookie(&http.Cookie{Name: ck.Name, Value: ck.Value})
		}
		tr := &http.Transport{DisableCompression: true}
		resp, err := (&http.Client{Transport: tr}).Do(req)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { resp.Body.Close() })
		return resp
	}
	resp := get("/api/v1/geraete", "gzip, deflate, br")
	if resp.StatusCode != 200 || resp.Header.Get("Content-Encoding") != "gzip" {
		t.Fatalf("Geräte: %d, Content-Encoding %q", resp.StatusCode, resp.Header.Get("Content-Encoding"))
	}
	zr, err := gzip.NewReader(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.NewDecoder(zr).Decode(&out); err != nil || out["geraete"] == nil {
		t.Errorf("entpackt: %v %v", out, err)
	}
	if resp := get("/api/v1/geraete", ""); resp.Header.Get("Content-Encoding") != "" {
		t.Error("ohne Accept-Encoding komprimiert")
	}
	if resp := get("/api/v1/geraete", "gzip;q=0"); resp.Header.Get("Content-Encoding") != "" {
		t.Error("gzip;q=0 komprimiert")
	}
	// Sitzung (enthält das CSRF-Token) nie komprimiert
	if resp := get("/api/v1/sitzung", "gzip"); resp.Header.Get("Content-Encoding") != "" {
		t.Error("Sitzung komprimiert")
	}
}

// 204 ohne Inhalt bleibt ohne gzip-Rumpf.
func TestKompressionOhneInhalt(t *testing.T) {
	h := compressed(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	body, _ := io.ReadAll(rec.Body)
	if rec.Code != 204 || len(body) != 0 || rec.Header().Get("Content-Encoding") != "" {
		t.Errorf("204: %d %q %q", rec.Code, body, rec.Header().Get("Content-Encoding"))
	}
}

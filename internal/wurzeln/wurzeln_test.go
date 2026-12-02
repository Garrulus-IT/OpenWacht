// SPDX-License-Identifier: AGPL-3.0-only

package wurzeln

import (
	"encoding/pem"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Der Testserver hat ein selbst ausgestelltes Zertifikat (CA) für 127.0.0.1
// und example.com: ohne eigene Wurzeln abgelehnt, mit angenommen, wieder
// geleert abgelehnt, ohne Neustart des Clients.
func TestDialTLSFolgtDenWurzeln(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) }))
	defer srv.Close()
	t.Cleanup(func() { Set("") })
	d := &net.Dialer{}
	// Ohne Keep-Alive: Jede Anfrage baut neu auf und prüft gegen die Wurzeln,
	// die in dem Moment gelten (eine wiederverwendete Verbindung wäre schon geprüft).
	cl := &http.Client{Transport: &http.Transport{DialTLSContext: DialTLS(d.DialContext), Proxy: nil, DisableKeepAlives: true},
		Timeout: 5 * time.Second}
	get := func() error {
		r, err := cl.Get(srv.URL)
		if err == nil {
			r.Body.Close()
		}
		return err
	}
	if Pool() != nil {
		t.Fatal("ohne Wurzeln nicht nil")
	}
	if err := get(); err == nil {
		t.Fatal("unbekannte Wurzel angenommen")
	}
	caPEM := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw}))
	clean, fps, err := Parse(caPEM, time.Now())
	if err != nil || len(fps) != 1 || !strings.Contains(fps[0], ":") {
		t.Fatalf("Parse: %v %v", fps, err)
	}
	if err := Set(clean); err != nil {
		t.Fatal(err)
	}
	if err := get(); err != nil {
		t.Fatalf("mit Wurzel: %v", err)
	}
	if d := Describe(clean); len(d) != 1 || d[0].Fingerabdruck != fps[0] {
		t.Fatalf("Describe: %v", d)
	}
	Set("")
	if err := get(); err == nil {
		t.Fatal("nach dem Leeren angenommen")
	}
}

func TestParseGrenzen(t *testing.T) {
	if _, _, err := Parse("-----BEGIN PRIVATE KEY-----\nAAAA\n-----END PRIVATE KEY-----\n", time.Now()); err == nil {
		t.Fatal("Schlüssel angenommen")
	}
	if _, _, err := Parse("kein PEM", time.Now()); err == nil {
		t.Fatal("Text angenommen")
	}
	if c, f, err := Parse("  ", time.Now()); err != nil || c != "" || len(f) != 0 {
		t.Fatal("leer nicht leer")
	}
	srv := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	srv.Close()
	one := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw}))
	if _, _, err := Parse(strings.Repeat(one, Max+1), time.Now()); err == nil {
		t.Fatal("zu viele angenommen")
	}
	if _, _, err := Parse(one, srv.Certificate().NotAfter.Add(time.Hour)); err == nil {
		t.Fatal("abgelaufen angenommen")
	}
}

// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Ist die Datenbank kurz nicht erreichbar (Neustart, Update von PostgreSQL),
// darf die Zentrale angemeldete Benutzer nicht abmelden: Antwort 503, das
// Sitzungs-Cookie bleibt. Abgemeldet wird nur bei unbekannter oder
// abgelaufener Sitzung.
func TestSitzungBleibtBeiDatenbankausfall(t *testing.T) {
	tot, err := pgxpool.New(context.Background(), "host=127.0.0.1 port=1 user=x dbname=x sslmode=disable connect_timeout=1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tot.Close)
	srv := httptest.NewServer(nil)
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	s, err := New(Config{BaseURL: u, PasswordParams: &testParams}, tot, testKey)
	if err != nil {
		t.Fatal(err)
	}
	srv.Config.Handler = s.Handler()

	c := newClient(t, srv)
	c.cookies[s.ck(sessionCookie)] = &http.Cookie{Name: s.ck(sessionCookie), Value: strings.Repeat("A", 43)}
	r := c.do("GET", "/api/v1/ich", nil)
	if r.status != http.StatusServiceUnavailable {
		t.Errorf("Status %d, erwartet 503 (%s)", r.status, strings.TrimSpace(r.raw))
	}
	for _, sc := range r.header.Values("Set-Cookie") {
		if strings.HasPrefix(sc, s.ck(sessionCookie)+"=") {
			t.Errorf("Sitzungs-Cookie bei Datenbankausfall gelöscht: %s", sc)
		}
	}

	// Gegenprobe mit erreichbarer Datenbank: unbekannte Sitzung meldet ab.
	_, srv2 := newTestServer(t, nil)
	c2 := newClient(t, srv2)
	c2.cookies[s.ck(sessionCookie)] = &http.Cookie{Name: s.ck(sessionCookie), Value: strings.Repeat("A", 43)}
	r2 := c2.do("GET", "/api/v1/ich", nil)
	if r2.status != http.StatusUnauthorized {
		t.Errorf("unbekannte Sitzung: Status %d, erwartet 401", r2.status)
	}
}

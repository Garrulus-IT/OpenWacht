// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strconv"
	"strings"
	"testing"
)

// Erscheinungsbild wie in den anderen Programmen der Familie (1.0.18):
// Installation (Betreiber, nur mit Code), Mandant (Admins), Erben, Sperren,
// Versionen, Export/Import, Mails.
func TestErscheinungsbild(t *testing.T) {
	s, srv := settingsServer(t, Config{})
	ctx := context.Background()
	resetSettings(t)
	t.Cleanup(func() { owner.Exec(context.Background(), `DELETE FROM openwacht.brand_versions`); resetSettings(t) })
	setOperator(t, "v_it", true)
	anon := newClient(t, srv)
	r := anon.do("GET", "/api/v1/marke", nil)
	expectStatus(t, "öffentlich", r, 200)
	if r.body["name"] != "" || r.body["siegel"] != true {
		t.Fatalf("Vorgabe der Familie: %v", r.body)
	}
	r = anon.do("GET", "/api/v1/marke/texte", nil)
	if tx, _ := r.body["texte"].(map[string]any); tx == nil || tx["marke.titel_installation"] != "Erscheinungsbild der Installation" {
		t.Fatalf("Texte: %v", r.body)
	}

	svg := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10" onload="alert(1)"><script>alert(1)</script><rect width="10" height="10" fill="#1f4e9c"/></svg>`
	inst := map[string]any{"name": "Beispiel GmbH", "markenfarbe": "#1f4e9c", "gesperrt": []string{"schrift"}, "hinweis_anmeldung": "Nur für Beschäftigte.",
		"logo": map[string]any{"typ": "image/svg+xml", "daten": base64.StdEncoding.EncodeToString([]byte(svg))}}
	fw := loginOn(t, srv, "v_fw")
	expectStatus(t, "Admin eines Mandanten ändert die Installation", fw.do("PUT", "/api/v1/erscheinungsbild/installation", inst), 404)
	it := loginOn(t, srv, "v_it")
	expectStatus(t, "ohne Code", it.do("PUT", "/api/v1/erscheinungsbild/installation", inst), 403)
	inst["code"] = freshCode(t, "v_it")
	r = it.do("PUT", "/api/v1/erscheinungsbild/installation", inst)
	expectStatus(t, "Installation speichern", r, 200)
	if v, _ := r.body["version"].(float64); v != 1 {
		t.Fatalf("%v", r.body)
	}
	var audit int
	owner.QueryRow(ctx, `SELECT count(*) FROM openwacht.audit_log WHERE action = 'erscheinungsbild.gespeichert' AND details->>'name' = 'Beispiel GmbH'`).Scan(&audit)
	if audit != 1 {
		t.Fatalf("Audit: %d", audit)
	}
	r = anon.do("GET", "/api/v1/marke/logo", nil)
	if r.header.Get("Content-Type") != "image/svg+xml" || !strings.Contains(r.header.Get("Content-Security-Policy"), "sandbox") ||
		strings.Contains(r.raw, "script") || strings.Contains(r.raw, "onload") {
		t.Fatalf("Logo: %v %s", r.header, r.raw)
	}
	r = anon.do("GET", "/api/v1/marke.css", nil)
	if !strings.Contains(r.raw, "--marke: #1f4e9c") {
		t.Fatalf("CSS: %s", r.raw)
	}
	r = anon.do("GET", "/api/v1/marke", nil)
	if r.body["hinweis_anmeldung"] != "Nur für Beschäftigte." || r.body["name"] != "Beispiel GmbH" {
		t.Fatalf("Anmeldeseite: %v", r.body)
	}

	// Mandant Fertigung: Admin v_fw, ohne Code; gesperrtes Feld, Kontrast.
	fert := ids["Fertigung"]
	expectStatus(t, "gesperrtes Feld", fw.do("PUT", "/api/v1/erscheinungsbild/"+fert, map[string]any{"schrift": "system"}), 409)
	// Die gewählte Farbe gilt (1.0.21): Kontrast der Markenfarbe und des
	// Feinschliffs sind nur Hinweise mit Messwert; eine unlesbare
	// Zustandsfarbe wird weiter abgelehnt.
	r = fw.do("POST", "/api/v1/erscheinungsbild/"+fert+"/vorschau",
		map[string]any{"markenfarbe": "#a61b1b", "werte": map[string]any{"hell": map[string]string{"tinte": "#dddddd"}}})
	expectStatus(t, "Vorschau mit Hinweisen", r, 200)
	var vor struct {
		OK     bool `json:"ok"`
		Tokens struct {
			Hell      map[string]string
			Dunkel    map[string]string
			Warnungen []struct{ Art, Paar, Zustand string }
		}
	}
	if err := json.Unmarshal([]byte(r.raw), &vor); err != nil {
		t.Fatal(err)
	}
	hinweise := map[string]bool{}
	for _, w := range vor.Tokens.Warnungen {
		hinweise[w.Art+" "+w.Paar+w.Zustand] = true
	}
	if !vor.OK || vor.Tokens.Hell["marke"] != "#a61b1b" || vor.Tokens.Dunkel["marke"] != "#a61b1b" ||
		!hinweise["kontrast tinte/flaeche"] || !hinweise["aehnlich krit"] {
		t.Fatalf("Vorschau: %s", r.raw)
	}
	expectStatus(t, "unlesbare Zustandsfarbe", fw.do("PUT", "/api/v1/erscheinungsbild/"+fert,
		map[string]any{"werte": map[string]any{"hell": map[string]string{"text-krit": "#f0c0c0"}}}), 422)
	expectStatus(t, "Mandant speichern", fw.do("PUT", "/api/v1/erscheinungsbild/"+fert,
		map[string]any{"name": "Fertigung Wacht", "markenfarbe": "#a61b1b", "leiste": "marke", "mail": map[string]any{"name": "Fertigung Alarme"}}), 200)
	if r = fw.do("GET", "/api/v1/marke.css?mandant="+fert, nil); !strings.Contains(r.raw, "--marke: #a61b1b;") {
		t.Fatalf("Rot nicht genau übernommen: %s", r.raw)
	}
	expectStatus(t, "fremder Mandant", fw.do("PUT", "/api/v1/erscheinungsbild/"+ids["Organisation"], map[string]any{"name": "x"}), 404)
	expectStatus(t, "Leser", loginOn(t, srv, "v_lz").do("GET", "/api/v1/erscheinungsbild/"+ids["Lager Nord"], nil), 404)
	if r = fw.do("GET", "/api/v1/marke?mandant="+fert, nil); r.body["name"] != "Fertigung Wacht" {
		t.Fatalf("Fertigung: %v", r.body)
	}
	// Untermandant erbt; ohne Sicht auf den Mandanten gilt die Installation.
	if r = loginOn(t, srv, "v_lz").do("GET", "/api/v1/marke?mandant="+ids["Lager Nord"], nil); r.body["name"] != "Fertigung Wacht" {
		t.Fatalf("Lager Nord erbt nicht: %v", r.body)
	}
	if r = loginOn(t, srv, "v_oa").do("GET", "/api/v1/marke?mandant="+fert, nil); r.body["name"] != "Beispiel GmbH" {
		t.Fatalf("fremder Mandant liest: %v", r.body)
	}
	if r = anon.do("GET", "/api/v1/marke?mandant="+fert, nil); r.body["name"] != "Beispiel GmbH" {
		t.Fatalf("ohne Anmeldung: %v", r.body)
	}
	if name, knopf := s.brandMailName(ctx, ids["Lager Nord"]); name != "Fertigung Alarme" || knopf == "" {
		t.Fatalf("Mail: %q %q", name, knopf)
	}

	// Versionen: höchstens zehn, ältere zurückholbar.
	for i := 0; i < 11; i++ {
		expectStatus(t, "Version "+strconv.Itoa(i), fw.do("PUT", "/api/v1/erscheinungsbild/"+fert, map[string]any{"name": "Stand " + strconv.Itoa(i)}), 200)
	}
	r = fw.do("GET", "/api/v1/erscheinungsbild/"+fert, nil)
	var view struct {
		Version   int
		Versionen []struct{ Version int }
	}
	json.Unmarshal([]byte(r.raw), &view)
	if view.Version != 12 || len(view.Versionen) != 10 || view.Versionen[9].Version != 3 {
		t.Fatalf("Versionen: %+v", view)
	}
	r = fw.do("POST", "/api/v1/erscheinungsbild/"+fert+"/zurueckholen/5", nil)
	expectStatus(t, "zurückholen", r, 200)
	if !strings.Contains(r.raw, `"name":"Stand 3"`) {
		t.Fatalf("zurückgeholt: %s", r.raw)
	}

	// Export und Import der Installation (Prüfsumme, Code).
	r = it.do("GET", "/api/v1/erscheinungsbild/installation/export", nil)
	if r.status != 200 || !strings.Contains(r.raw, `"sha256"`) {
		t.Fatalf("Export: %d %s", r.status, r.raw)
	}
	var d map[string]any
	json.Unmarshal([]byte(r.raw), &d)
	d["name"] = "Neu eingespielt"
	expectStatus(t, "Einspielen ohne Code", it.do("POST", "/api/v1/erscheinungsbild/installation/import", d), 403)
	r = it.do("POST", "/api/v1/erscheinungsbild/installation/import", map[string]any{"datei": d, "code": freshCode(t, "v_it")})
	expectStatus(t, "Import", r, 200)
	d["logo"].(map[string]any)["sha256"] = strings.Repeat("0", 64)
	expectStatus(t, "falsche Prüfsumme", it.do("POST", "/api/v1/erscheinungsbild/installation/import", map[string]any{"datei": d, "code": freshCode(t, "v_it")}), 400)
	expectStatus(t, "freies CSS", it.do("POST", "/api/v1/erscheinungsbild/installation/import",
		map[string]any{"datei": map[string]any{"schema": 1, "css": "*{}"}, "code": freshCode(t, "v_it")}), 400)

	// Zurücksetzen: Mandant ohne Code, Installation nur mit Code.
	expectStatus(t, "Mandant zurücksetzen", fw.do("DELETE", "/api/v1/erscheinungsbild/"+fert, nil), 200)
	if r = fw.do("GET", "/api/v1/marke?mandant="+fert, nil); r.body["name"] != "Neu eingespielt" {
		t.Fatalf("nach Zurücksetzen: %v", r.body)
	}
	expectStatus(t, "Installation ohne Code zurücksetzen", it.do("DELETE", "/api/v1/erscheinungsbild/installation", nil), 403)
	expectStatus(t, "Installation zurücksetzen", it.do("DELETE", "/api/v1/erscheinungsbild/installation", map[string]any{"code": freshCode(t, "v_it")}), 200)
	owner.QueryRow(ctx, `SELECT count(*) FROM openwacht.audit_log WHERE action = 'erscheinungsbild.zurueckgesetzt'`).Scan(&audit)
	if audit != 2 {
		t.Fatalf("Audit Zurücksetzen: %d", audit)
	}
	// Direkt in der Datenbank nur über die Funktionen.
	if _, err := pool.Exec(ctx, `INSERT INTO openwacht.brand_versions (version, data, derivation, action) VALUES (99, '{}', 1, 'gespeichert')`); !isCode(err, "42501") {
		t.Fatalf("App-Rolle schreibt direkt: %v", err)
	}
}

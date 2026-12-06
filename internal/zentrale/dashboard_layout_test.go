// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

// Dashboard-Layout je Benutzer (Etappe 17): jeder nur sein eigenes Layout,
// Verweise nur auf sichtbare Mandanten und Geräte (eigener Teilbaum, keine
// Geschwister oder Eltern), Prüfung von Typ und Größe in API und Datenbank.
//
//	IT ─┬─ Fertigung ── Lager Nord
//	    └─ Organisation

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func layoutDevice(t *testing.T, tenant, name string) string {
	t.Helper()
	var id string
	if err := owner.QueryRow(context.Background(), `INSERT INTO openwacht.devices (tenant_id, name) VALUES ($1, $2) RETURNING id::text`,
		ids[tenant], name).Scan(&id); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		owner.Exec(context.Background(), `DELETE FROM openwacht.devices WHERE id = $1`, id)
	})
	return id
}

func resetLayouts(t *testing.T) {
	t.Helper()
	if _, err := owner.Exec(context.Background(), `DELETE FROM openwacht.dashboard_layouts`); err != nil {
		t.Fatal(err)
	}
}

func w(id, typ, groesse string, extra ...string) map[string]any {
	m := map[string]any{"id": id, "typ": typ, "groesse": groesse}
	for i := 0; i+1 < len(extra); i += 2 {
		m[extra[i]] = extra[i+1]
	}
	return m
}

func layout(ws ...map[string]any) map[string]any {
	if ws == nil {
		ws = []map[string]any{}
	}
	return map[string]any{"widgets": ws}
}

func layoutWidgets(t *testing.T, c *client) []any {
	t.Helper()
	r := c.do("GET", "/api/v1/dashboard/layout", nil)
	expectStatus(t, "Layout lesen", r, 200)
	ws, _ := r.body["widgets"].([]any)
	return ws
}

func TestDashboardLayoutJeBenutzer(t *testing.T) {
	verwaltungSetup(t)
	resetLayouts(t)
	t.Cleanup(func() { resetLayouts(t) })
	fw, lz, lz2 := as(t, "v_fw"), as(t, "v_lz"), as(t, "v_lz2")

	r := fw.do("GET", "/api/v1/dashboard/layout", nil)
	expectStatus(t, "noch kein Layout", r, 200)
	if r.body["widgets"] != nil {
		t.Errorf("ohne Layout erwartet widgets=null, bekam %v", r.body["widgets"])
	}

	expectStatus(t, "speichern", fw.do("PUT", "/api/v1/dashboard/layout",
		layout(w("aaaa", "zustand", "breit"), w("bbbb", "alarme", "hoch"), w("cccc", "graph", "klein", "zeitraum", "7t", "wert", "speicher"))), 200)
	got := layoutWidgets(t, fw)
	if len(got) != 3 {
		t.Fatalf("eigenes Layout: %d Widgets, erwartet 3", len(got))
	}
	if g := got[2].(map[string]any); g["zeitraum"] != "7t" || g["wert"] != "speicher" || g["groesse"] != "klein" {
		t.Errorf("Graph falsch gespeichert: %v", g)
	}

	// Ein anderer Benutzer (auch im selben Mandanten) sieht es nicht und überschreibt es nicht.
	if ws := layoutWidgets(t, lz); ws != nil {
		t.Errorf("fremder Benutzer sieht ein Layout: %v", ws)
	}
	expectStatus(t, "anderer speichert", lz.do("PUT", "/api/v1/dashboard/layout", layout(w("dddd", "sensoren", "klein"))), 200)
	if ws := layoutWidgets(t, lz2); ws != nil {
		t.Errorf("Kollege im selben Mandanten sieht ein Layout: %v", ws)
	}
	if ws := layoutWidgets(t, fw); len(ws) != 3 {
		t.Errorf("Layout von v_fw wurde verändert: %v", ws)
	}
	if ws := layoutWidgets(t, lz); len(ws) != 1 {
		t.Errorf("Layout von v_lz: %v", ws)
	}

	// Leeres Dashboard ist erlaubt und etwas anderes als „Standard“.
	expectStatus(t, "leer speichern", lz.do("PUT", "/api/v1/dashboard/layout", layout()), 200)
	r = lz.do("GET", "/api/v1/dashboard/layout", nil)
	if ws, ok := r.body["widgets"].([]any); !ok || len(ws) != 0 {
		t.Errorf("leeres Layout erwartet [], bekam %v", r.body["widgets"])
	}

	// Standard wiederherstellen löscht nur das eigene.
	expectStatus(t, "zurücksetzen", fw.do("DELETE", "/api/v1/dashboard/layout", nil), 204)
	if r := fw.do("GET", "/api/v1/dashboard/layout", nil); r.body["widgets"] != nil {
		t.Errorf("nach dem Zurücksetzen noch ein Layout: %v", r.body["widgets"])
	}
	r = lz.do("GET", "/api/v1/dashboard/layout", nil)
	if _, ok := r.body["widgets"].([]any); !ok {
		t.Errorf("Zurücksetzen von v_fw hat das Layout von v_lz gelöscht")
	}

	// Ohne Anmeldung und ohne CSRF-Token nichts.
	anon := newClient(t, vSrv)
	expectStatus(t, "ohne Sitzung lesen", anon.do("GET", "/api/v1/dashboard/layout", nil), 401)
	expectStatus(t, "ohne Sitzung speichern", anon.do("PUT", "/api/v1/dashboard/layout", layout()), 401)
	csrf := fw.csrf
	fw.csrf = ""
	r = fw.do("PUT", "/api/v1/dashboard/layout", layout())
	fw.csrf = csrf
	if r.status != 403 {
		t.Errorf("ohne CSRF-Token: Status %d, erwartet 403", r.status)
	}
}

func TestDashboardLayoutMandantenbaum(t *testing.T) {
	verwaltungSetup(t)
	resetLayouts(t)
	t.Cleanup(func() { resetLayouts(t) })
	fw := as(t, "v_fw") // Admin der Fertigung: sieht Fertigung und Lager Nord
	devs := map[string]string{}
	for _, tn := range []string{"IT", "Fertigung", "Lager Nord", "Organisation"} {
		devs[tn] = layoutDevice(t, tn, "layout-"+tn)
	}
	cases := []struct {
		tenant string
		want   int
	}{
		{"Fertigung", 200},    // eigener Knoten
		{"Lager Nord", 200},   // Kind
		{"IT", 400},           // Eltern
		{"Organisation", 400}, // Geschwister des Elternknotens
	}
	for _, c := range cases {
		expectStatus(t, "Widget-Mandant "+c.tenant, fw.do("PUT", "/api/v1/dashboard/layout",
			layout(w("aaaa", "zustand", "breit", "mandant_id", ids[c.tenant]))), c.want)
		expectStatus(t, "Graph-Gerät "+c.tenant, fw.do("PUT", "/api/v1/dashboard/layout",
			layout(w("aaaa", "graph", "breit", "geraet_id", devs[c.tenant]))), c.want)
	}
	// Unbekannte IDs genauso wie fremde.
	expectStatus(t, "unbekannter Mandant", fw.do("PUT", "/api/v1/dashboard/layout",
		layout(w("aaaa", "zustand", "breit", "mandant_id", "00000000-0000-4000-8000-000000000001"))), 400)

	// Leser im Lager sieht nur das Lager.
	lz := as(t, "v_lz")
	expectStatus(t, "Leser: eigener Mandant", lz.do("PUT", "/api/v1/dashboard/layout",
		layout(w("aaaa", "zustand", "breit", "mandant_id", ids["Lager Nord"]))), 200)
	expectStatus(t, "Leser: Elternmandant", lz.do("PUT", "/api/v1/dashboard/layout",
		layout(w("aaaa", "zustand", "breit", "mandant_id", ids["Fertigung"]))), 400)
	expectStatus(t, "Leser: Gerät im Elternmandanten", lz.do("PUT", "/api/v1/dashboard/layout",
		layout(w("aaaa", "graph", "breit", "geraet_id", devs["Fertigung"]))), 400)

	// IT sieht alles darunter.
	it := as(t, "v_it")
	expectStatus(t, "IT: Gerät im Organisation", it.do("PUT", "/api/v1/dashboard/layout",
		layout(w("aaaa", "graph", "breit", "geraet_id", devs["Organisation"]), w("bbbb", "sonne", "klein", "mandant_id", ids["Lager Nord"]))), 200)
}

// Verschwindet ein Verweis (Gerät gelöscht, Rolle entzogen), liefert GET ihn
// leer, und das Layout bleibt speicherbar.
func TestDashboardLayoutVerweisVerschwindet(t *testing.T) {
	verwaltungSetup(t)
	resetLayouts(t)
	t.Cleanup(func() { resetLayouts(t) })
	ctx := context.Background()
	fw := as(t, "v_fw")
	dev := layoutDevice(t, "Lager Nord", "layout-weg")
	expectStatus(t, "speichern", fw.do("PUT", "/api/v1/dashboard/layout",
		layout(w("aaaa", "graph", "breit", "geraet_id", dev), w("bbbb", "zustand", "breit", "mandant_id", ids["Lager Nord"]))), 200)
	if _, err := owner.Exec(ctx, `DELETE FROM openwacht.devices WHERE id = $1`, dev); err != nil {
		t.Fatal(err)
	}
	ws := layoutWidgets(t, fw)
	if len(ws) != 2 || ws[0].(map[string]any)["geraet_id"] != nil || ws[1].(map[string]any)["mandant_id"] != ids["Lager Nord"] {
		t.Fatalf("nach dem Löschen des Geräts: %v", ws)
	}
	expectStatus(t, "wieder speichern", fw.do("PUT", "/api/v1/dashboard/layout", map[string]any{"widgets": ws}), 200)

	// Rolle entzogen: Der Mandant ist nicht mehr sichtbar und kommt leer zurück.
	lz2 := as(t, "v_lz2")
	expectStatus(t, "Leser speichert", lz2.do("PUT", "/api/v1/dashboard/layout",
		layout(w("aaaa", "zustand", "breit", "mandant_id", ids["Lager Nord"]))), 200)
	if _, err := owner.Exec(ctx, `DELETE FROM openwacht.role_assignments WHERE user_id = $1`, ids["v_lz2"]); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		owner.Exec(ctx, `INSERT INTO openwacht.role_assignments (user_id, tenant_id, role) VALUES ($1, $2, 'leser')`, ids["v_lz2"], ids["Lager Nord"])
	})
	ws = layoutWidgets(t, lz2)
	if len(ws) != 1 || ws[0].(map[string]any)["mandant_id"] != nil {
		t.Errorf("nach Entzug der Rolle: %v", ws)
	}
}

func TestDashboardLayoutPruefung(t *testing.T) {
	verwaltungSetup(t)
	resetLayouts(t)
	t.Cleanup(func() { resetLayouts(t) })
	fw := as(t, "v_fw")
	dev := layoutDevice(t, "Fertigung", "layout-pruefung")
	viele := []map[string]any{}
	for i := range 150 {
		viele = append(viele, w(fmt.Sprintf("g%03d", i), "graph", "klein"))
	}
	bad := map[string]any{
		"ohne widgets":           map[string]any{},
		"unbekannte Art":         layout(w("aaaa", "skript", "klein")),
		"unbekannte Größe":       layout(w("aaaa", "zustand", "riesig")),
		"Größe fehlt":            layout(map[string]any{"id": "aaaa", "typ": "zustand"}),
		"doppelte Kennung":       layout(w("aaaa", "zustand", "klein"), w("aaaa", "alarme", "breit")),
		"Kennung zu kurz":        layout(w("aa", "zustand", "klein")),
		"Kennung mit Zeichen":    layout(w("AA-<b>", "zustand", "klein")),
		"Gerät ohne Graph":       layout(w("aaaa", "zustand", "klein", "geraet_id", dev)),
		"Zeitraum ohne Graph":    layout(w("aaaa", "auslastung", "klein", "zeitraum", "24h")),
		"Wert ohne Graph":        layout(w("aaaa", "platten", "klein", "wert", "cpu")),
		"Zeitraum unbekannt":     layout(w("aaaa", "graph", "klein", "zeitraum", "1j")),
		"Wert unbekannt":         layout(w("aaaa", "graph", "klein", "wert", "temperatur")),
		"Gerät und Mandant":      layout(w("aaaa", "graph", "klein", "geraet_id", dev, "mandant_id", ids["Fertigung"])),
		"Mandant keine UUID":     layout(w("aaaa", "zustand", "klein", "mandant_id", "Fertigung")),
		"Gerät keine UUID":       layout(w("aaaa", "graph", "klein", "geraet_id", "1 OR 1=1")),
		"unbekanntes Feld":       layout(w("aaaa", "zustand", "klein", "skript", "x")),
		"unbekanntes Feld außen": map[string]any{"widgets": []any{}, "benutzer_id": ids["v_it"]},
		"Widget kein Objekt":     map[string]any{"widgets": []any{"zustand"}},
		// 1.0.7: freie Größe, Titel, Seiten, neue Arten
		"Breite ohne Höhe":     layout(map[string]any{"id": "aaaa", "typ": "zustand", "breite": 6}),
		"Breite zu klein":      layout(map[string]any{"id": "aaaa", "typ": "zustand", "breite": 1, "hoehe": 1}),
		"Breite zu groß":       layout(map[string]any{"id": "aaaa", "typ": "zustand", "breite": 13, "hoehe": 1}),
		"Höhe zu groß":         layout(map[string]any{"id": "aaaa", "typ": "zustand", "breite": 4, "hoehe": 7}),
		"Höhe null":            layout(map[string]any{"id": "aaaa", "typ": "zustand", "breite": 4, "hoehe": 0}),
		"Breite als Text":      layout(map[string]any{"id": "aaaa", "typ": "zustand", "breite": "4", "hoehe": 1}),
		"Titel zu lang":        layout(w("aaaa", "zustand", "klein", "titel", strings.Repeat("x", 61))),
		"Titel Steuerzeichen":  layout(w("aaaa", "zustand", "klein", "titel", "a\x1bb")),
		"Seite gibt es nicht":  layout(map[string]any{"id": "aaaa", "typ": "zustand", "groesse": "klein", "seite": 1}),
		"Seite negativ":        layout(map[string]any{"id": "aaaa", "typ": "zustand", "groesse": "klein", "seite": -1}),
		"Seite ohne Namen":     map[string]any{"widgets": []any{}, "seiten": []string{"Übersicht", ""}},
		"Seitenname zu lang":   map[string]any{"widgets": []any{}, "seiten": []string{strings.Repeat("x", 41)}},
		"Text ohne Notiz":      layout(w("aaaa", "zustand", "klein", "text", "hallo")),
		"Text zu lang":         layout(w("aaaa", "notiz", "klein", "text", strings.Repeat("x", 501))),
		"Text Steuerzeichen":   layout(w("aaaa", "notiz", "klein", "text", "a\x07b")),
		"Sensor ohne Art":      layout(w("aaaa", "zustand", "klein", "sensor", "c:abc")),
		"Sensor ohne Vorsilbe": layout(w("aaaa", "sensor", "klein", "sensor", "x:abc")),
	}
	for name, body := range bad {
		r := fw.do("PUT", "/api/v1/dashboard/layout", body)
		if r.status != 400 {
			t.Errorf("%s: Status %d, erwartet 400 (%s)", name, r.status, r.raw)
		}
	}
	if ws := layoutWidgets(t, fw); ws != nil {
		t.Errorf("abgelehnte Layouts wurden gespeichert: %v", ws)
	}
	// Die Anwendung prüft selbst (verständliche Meldung), nicht erst die Datenbank („Ungültige Eingabe.“).
	for name, want := range map[string]string{
		"Breite zu groß":      "Breite 2 bis 12",
		"Seite gibt es nicht": "Seite gibt es nicht",
		"Text ohne Notiz":     "nur an der Notiz",
		"Gerät und Mandant":   "entweder ein Gerät",
		"Gerät ohne Graph":    "nur beim Graphen",
		"unbekannte Größe":    "klein, breit oder hoch",
		"Zeitraum unbekannt":  "Zeitraum",
	} {
		r := fw.do("PUT", "/api/v1/dashboard/layout", bad[name])
		if !strings.Contains(r.raw, want) {
			t.Errorf("%s: Meldung %q enthält nicht %q", name, strings.TrimSpace(r.raw), want)
		}
	}
	// Grenzfälle, die gehen müssen: viele Widgets und Seiten (keine Obergrenze
	// mehr, früher 60 und 8), mehrere Graphen, leere Einstellungen.
	expectStatus(t, "150 Graphen", fw.do("PUT", "/api/v1/dashboard/layout", map[string]any{"widgets": viele}), 200)
	expectStatus(t, "12 Seiten", fw.do("PUT", "/api/v1/dashboard/layout", map[string]any{
		"widgets": []any{map[string]any{"id": "s011", "typ": "zustand", "groesse": "klein", "seite": 11}},
		"seiten":  []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12"}}), 200)
	expectStatus(t, "leere Einstellungen", fw.do("PUT", "/api/v1/dashboard/layout",
		layout(w("aaaa", "graph", "hoch", "geraet_id", "", "mandant_id", "", "zeitraum", "", "wert", ""))), 200)
	expectStatus(t, "alle Arten", fw.do("PUT", "/api/v1/dashboard/layout", layout(
		w("a001", "zustand", "breit"), w("a002", "alarme", "breit"), w("a003", "sensoren", "klein"), w("a004", "auslastung", "hoch"),
		w("a005", "platten", "klein"), w("a006", "prognose", "klein"), w("a007", "alarme_je_tag", "klein"),
		w("a008", "verfuegbarkeit", "klein"), w("a009", "graph", "breit", "geraet_id", dev, "zeitraum", "30t", "wert", "cpu"),
		w("a010", "sonne", "klein"), w("a011", "ereignisse", "hoch"))), 200)

	// 1.0.7: freie Größe, eigene Titel, dieselbe Art mehrfach, Seiten, neue Arten.
	frei := func(id, typ string, b, h int, extra ...any) map[string]any {
		m := map[string]any{"id": id, "typ": typ, "breite": b, "hoehe": h}
		for i := 0; i+1 < len(extra); i += 2 {
			m[extra[i].(string)] = extra[i+1]
		}
		return m
	}
	body := map[string]any{"seiten": []string{"Übersicht", "Netzwerk"}, "widgets": []map[string]any{
		frei("b001", "zustand", 12, 1, "titel", "Zustand Werk Nord"),
		frei("b002", "zustand", 2, 6, "seite", 1),
		frei("b003", "zertifikate", 4, 2), frei("b004", "wartung", 4, 1), frei("b005", "uhr", 2, 1),
		frei("b006", "notiz", 3, 1, "text", "Bereitschaft: 0221 …\nzweite Zeile"),
		frei("b007", "sensor", 3, 1, "sensor", "c:"+dev),
		frei("b008", "sensor", 3, 1, "sensor", "h:"+dev+"/Platte C:"),
		w("b009", "alarme", "breit"),
	}}
	expectStatus(t, "freies Layout", fw.do("PUT", "/api/v1/dashboard/layout", body), 200)
	r := fw.do("GET", "/api/v1/dashboard/layout", nil)
	ws, _ := r.body["widgets"].([]any)
	seiten, _ := r.body["seiten"].([]any)
	if len(ws) != 9 || len(seiten) != 2 || seiten[1] != "Netzwerk" {
		t.Fatalf("freies Layout gelesen: %d Widgets, Seiten %v", len(ws), seiten)
	}
	a, b := ws[0].(map[string]any), ws[1].(map[string]any)
	if a["breite"] != float64(12) || a["hoehe"] != float64(1) || a["titel"] != "Zustand Werk Nord" || b["seite"] != float64(1) {
		t.Errorf("freies Layout: %v %v", a, b)
	}
	if _, alt := a["groesse"]; alt {
		t.Errorf("neues Widget trägt die alte Größe: %v", a)
	}
	if ws[8].(map[string]any)["groesse"] != "breit" {
		t.Errorf("altes Widget verlor seine Größe: %v", ws[8])
	}
	// Eine Seite weniger: Widgets auf der gestrichenen Seite werden abgelehnt.
	body["seiten"] = []string{"Übersicht"}
	expectStatus(t, "Seite gestrichen", fw.do("PUT", "/api/v1/dashboard/layout", body), 400)
}

// TestDashboardLayoutDatenbank prüft RLS und CHECK direkt mit der App-Rolle,
// ohne die Anwendung davor.
func TestDashboardLayoutDatenbank(t *testing.T) {
	verwaltungSetup(t)
	resetLayouts(t)
	t.Cleanup(func() { resetLayouts(t) })
	ctx := context.Background()
	ok := `[{"id":"aaaa","typ":"zustand","groesse":"breit"}]`
	if _, err := owner.Exec(ctx, `INSERT INTO openwacht.dashboard_layouts (user_id, tenant_id, widgets) VALUES ($1, $2, $3)`,
		ids["v_fw"], ids["Fertigung"], ok); err != nil {
		t.Fatal(err)
	}
	inTx := func(user string, fn func(tx pgx.Tx) error) error {
		return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if user != "" {
				if _, err := tx.Exec(ctx, `SELECT set_config('app.user_id', $1, true)`, ids[user]); err != nil {
					return err
				}
			}
			return fn(tx)
		})
	}
	count := func(user string) int {
		var n int
		if err := inTx(user, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT count(*) FROM openwacht.dashboard_layouts`).Scan(&n)
		}); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := count("v_fw"); n != 1 {
		t.Errorf("Eigentümer sieht %d Zeilen, erwartet 1", n)
	}
	// Auch der Admin des Hauptmandanten sieht fremde Layouts nicht.
	for _, u := range []string{"v_it", "v_lz", "v_oa", ""} {
		if n := count(u); n != 0 {
			t.Errorf("%q sieht %d fremde Layouts", u, n)
		}
	}
	code := func(err error) string {
		var pe *pgconn.PgError
		if errors.As(err, &pe) {
			return pe.Code
		}
		if err == nil {
			return ""
		}
		return err.Error()
	}
	// Fremde Zeile anlegen: RLS (42501).
	err := inTx("v_it", func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO openwacht.dashboard_layouts (user_id, tenant_id, widgets) VALUES ($1, $2, '[]')`,
			ids["v_lz"], ids["Lager Nord"])
		return err
	})
	if code(err) != "42501" {
		t.Errorf("fremde Zeile anlegen: %v, erwartet 42501", err)
	}
	// Eigene Zeile mit falschem Mandanten: Fremdschlüssel (23503).
	err = inTx("v_lz", func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO openwacht.dashboard_layouts (user_id, tenant_id, widgets) VALUES ($1, $2, '[]')`,
			ids["v_lz"], ids["IT"])
		return err
	})
	if code(err) != "23503" {
		t.Errorf("falscher Mandant: %v, erwartet 23503", err)
	}
	// Fremde Zeile ändern oder löschen: trifft nichts.
	for _, q := range []string{
		`UPDATE openwacht.dashboard_layouts SET widgets = '[]' WHERE user_id = $1`,
		`DELETE FROM openwacht.dashboard_layouts WHERE user_id = $1`,
	} {
		var n int64
		err := inTx("v_it", func(tx pgx.Tx) error {
			ct, err := tx.Exec(ctx, q, ids["v_fw"])
			n = ct.RowsAffected()
			return err
		})
		if err != nil || n != 0 {
			t.Errorf("%s: %d Zeilen, %v", q, n, err)
		}
	}
	// Eigene Zeile umhängen auf einen anderen Benutzer: nicht erlaubt (Spalte gesperrt).
	err = inTx("v_fw", func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE openwacht.dashboard_layouts SET user_id = $1`, ids["v_lz"])
		return err
	})
	if code(err) != "42501" {
		t.Errorf("Zeile umhängen: %v, erwartet 42501", err)
	}
	var same bool
	if err := owner.QueryRow(ctx, `SELECT widgets = $2::jsonb FROM openwacht.dashboard_layouts WHERE user_id = $1`, ids["v_fw"], ok).Scan(&same); err != nil || !same {
		t.Errorf("Layout von v_fw verändert: %v", err)
	}

	// CHECK in der Datenbank: dieselben Regeln wie in der API.
	uuid := ids["Fertigung"]
	bad := []string{
		`{}`, `"x"`, `[1]`, `[{"id":"aaaa","typ":"skript","groesse":"klein"}]`,
		`[{"id":"aaaa","typ":"zustand","groesse":"riesig"}]`,
		`[{"id":"aaaa","typ":"zustand"}]`,
		`[{"typ":"zustand","groesse":"klein"}]`,
		`[{"id":"AAAA","typ":"zustand","groesse":"klein"}]`,
		`[{"id":"aaaa","typ":"zustand","groesse":"klein"},{"id":"aaaa","typ":"alarme","groesse":"klein"}]`,
		// 1.0.7
		`[{"id":"aaaa","typ":"zustand"}]`,
		`[{"id":"aaaa","typ":"zustand","breite":6}]`,
		`[{"id":"aaaa","typ":"zustand","breite":1,"hoehe":1}]`,
		`[{"id":"aaaa","typ":"zustand","breite":13,"hoehe":1}]`,
		`[{"id":"aaaa","typ":"zustand","breite":4,"hoehe":7}]`,
		`[{"id":"aaaa","typ":"zustand","breite":4.5,"hoehe":1}]`,
		`[{"id":"aaaa","typ":"zustand","breite":"4","hoehe":1}]`,
		`[{"id":"aaaa","typ":"zustand","groesse":"klein","titel":""}]`,
		`[{"id":"aaaa","typ":"zustand","groesse":"klein","titel":"a\u001bb"}]`,
		`[{"id":"aaaa","typ":"zustand","groesse":"klein","seite":10000}]`,
		`[{"id":"aaaa","typ":"zustand","groesse":"klein","seite":"1"}]`,
		`[{"id":"aaaa","typ":"zustand","groesse":"klein","text":"x"}]`,
		`[{"id":"aaaa","typ":"notiz","groesse":"klein","text":"a\u0007b"}]`,
		`[{"id":"aaaa","typ":"zustand","groesse":"klein","sensor":"c:abc"}]`,
		`[{"id":"aaaa","typ":"sensor","groesse":"klein","sensor":"x:abc"}]`,
		`[{"id":"aaaa","typ":"zustand","groesse":"klein","x":1}]`,
		`[{"id":"aaaa","typ":"zustand","groesse":"klein","geraet_id":"` + uuid + `"}]`,
		`[{"id":"aaaa","typ":"zustand","groesse":"klein","zeitraum":"24h"}]`,
		`[{"id":"aaaa","typ":"zustand","groesse":"klein","wert":"cpu"}]`,
		`[{"id":"aaaa","typ":"zustand","groesse":"klein","mandant_id":"kein-uuid"}]`,
		`[{"id":"aaaa","typ":"zustand","groesse":"klein","mandant_id":5}]`,
		`[{"id":"aaaa","typ":"graph","groesse":"klein","zeitraum":"1j"}]`,
		`[{"id":"aaaa","typ":"graph","groesse":"klein","wert":"temperatur"}]`,
		`[{"id":"aaaa","typ":"graph","groesse":"klein","geraet_id":"` + uuid + `","mandant_id":"` + uuid + `"}]`,
		`[{"id":"aaaa","typ":["zustand"],"groesse":"klein"}]`,
	}
	many := "[" // viele Widgets gehen (keine Obergrenze mehr)
	for i := range 150 {
		if i > 0 {
			many += ","
		}
		many += fmt.Sprintf(`{"id":"g%03d","typ":"graph","groesse":"klein"}`, i)
	}
	if err := inTx("v_lz", func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO openwacht.dashboard_layouts (user_id, tenant_id, widgets) VALUES ($1, $2, $3::jsonb)
			ON CONFLICT (user_id) DO UPDATE SET widgets = EXCLUDED.widgets`, ids["v_lz"], ids["Lager Nord"], many+"]")
		return err
	}); err != nil {
		t.Errorf("150 Widgets: %v", err)
	}
	if _, err := owner.Exec(ctx, `DELETE FROM openwacht.dashboard_layouts WHERE user_id = $1`, ids["v_lz"]); err != nil {
		t.Fatal(err)
	}
	for _, b := range bad {
		err := inTx("v_lz", func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `INSERT INTO openwacht.dashboard_layouts (user_id, tenant_id, widgets) VALUES ($1, $2, $3::jsonb)`,
				ids["v_lz"], ids["Lager Nord"], b)
			return err
		})
		if code(err) != "23514" {
			t.Errorf("CHECK ließ durch oder anderer Fehler: %s → %v", b, err)
		}
	}
	good := `[{"id":"g001","typ":"graph","groesse":"hoch","geraet_id":"` + uuid + `","zeitraum":"7t","wert":"speicher","mandant_id":null},` +
		`{"id":"g002","typ":"graph","groesse":"klein","mandant_id":"` + uuid + `","geraet_id":null},{"id":"z001","typ":"zustand","groesse":"breit"},` +
		`{"id":"z002","typ":"zustand","breite":12,"hoehe":6,"titel":"Zweiter","seite":7},{"id":"n001","typ":"notiz","breite":2,"hoehe":1,"text":"a\nb"},` +
		`{"id":"s001","typ":"sensor","breite":3,"hoehe":1,"sensor":"h:abc/Platte C:"},{"id":"u001","typ":"uhr","breite":2,"hoehe":1}]`
	if err := inTx("v_lz", func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO openwacht.dashboard_layouts (user_id, tenant_id, widgets) VALUES ($1, $2, $3::jsonb)`,
			ids["v_lz"], ids["Lager Nord"], good)
		return err
	}); err != nil {
		t.Errorf("gültiges Layout abgelehnt: %v", err)
	}
	// Seiten: nur Namen mit 1 bis 40 Zeichen; beliebig viele (1.0.16).
	for _, p := range []string{`{}`, `[""]`, `[5]`, `["a\u0001"]`, `["` + strings.Repeat("x", 41) + `"]`} {
		_, err := owner.Exec(ctx, `UPDATE openwacht.dashboard_layouts SET pages = $1::jsonb`, p)
		if code(err) != "23514" {
			t.Errorf("Seiten-CHECK ließ durch oder anderer Fehler: %s → %v", p, err)
		}
	}
	if _, err := owner.Exec(ctx, `UPDATE openwacht.dashboard_layouts SET pages = '["1","2","3","4","5","6","7","8","9","10"]'`); err != nil {
		t.Errorf("zehn Seiten: %v", err)
	}
	if _, err := owner.Exec(ctx, `UPDATE openwacht.dashboard_layouts SET pages = '["Übersicht","Netzwerk"]'`); err != nil {
		t.Errorf("gültige Seiten abgelehnt: %v", err)
	}
	// Mit dem Benutzer verschwindet das Layout.
	var n int
	if err := owner.QueryRow(ctx, `SELECT count(*) FROM openwacht.dashboard_layouts l JOIN openwacht.users u ON u.id = l.user_id AND u.tenant_id = l.tenant_id`).Scan(&n); err != nil || n != 2 {
		t.Errorf("Zeilen passend zum Benutzer: %d, %v", n, err)
	}
}

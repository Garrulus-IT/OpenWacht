// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

// Eigenes Profil und Layout der Alarm-Mails (1.0.23, Migration 0089).

import (
	"context"
	"strings"
	"testing"
)

func TestProfil(t *testing.T) {
	verwaltungSetup(t)
	ctx := context.Background()
	t.Cleanup(func() {
		owner.Exec(ctx, `UPDATE openwacht.users SET phone = NULL, job_title = NULL, department = NULL, time_zone = NULL,
			mail_layout = NULL, alert_mobile = NULL`)
		owner.Exec(ctx, `UPDATE openwacht.tenants SET mail_layout = NULL`)
		owner.Exec(ctx, `UPDATE openwacht.users SET display_name = 'v_lz' WHERE email = 'v_lz@test.invalid'`)
	})
	put := func(user string, body map[string]any) response {
		return as(t, user).do("PUT", "/api/v1/ich/profil", body)
	}

	r := as(t, "v_lz").do("GET", "/api/v1/ich/profil", nil)
	expectStatus(t, "Profil lesen", r, 200)
	if r.body["telefon"] != nil || r.body["mail_layout"] != nil || r.body["mail_layout_vorgabe"] != "standard" ||
		r.body["anzeigename_aenderbar"] != true {
		t.Errorf("leeres Profil: %+v", r.body)
	}

	// Ungültiges wird abgelehnt.
	for name, body := range map[string]map[string]any{
		"Telefon":   {"telefon": "abc"},
		"Mobil":     {"mobil": "123"},
		"Zeitzone":  {"zeitzone": "Mond/Krater"},
		"Local":     {"zeitzone": "Local"},
		"Layout":    {"mail_layout": "bunt"},
		"Funktion":  {"funktion": strings.Repeat("x", 101)},
		"Abteilung": {"abteilung": "a\nb"},
	} {
		expectStatus(t, "ungültig "+name, put("v_lz", body), 400)
	}

	r = put("v_lz", map[string]any{"anzeigename": "Lena Lager", "telefon": "+49 30 1234-567", "mobil": "0170 7654321",
		"funktion": "Lagerleitung", "abteilung": "Logistik", "zeitzone": "Europe/Vienna", "mail_layout": "kompakt"})
	expectStatus(t, "Profil speichern", r, 200)
	if r.body["anzeigename"] != "Lena Lager" || r.body["telefon"] != "+49 30 1234-567" || r.body["mobil"] != "+491707654321" ||
		r.body["funktion"] != "Lagerleitung" || r.body["abteilung"] != "Logistik" || r.body["zeitzone"] != "Europe/Vienna" ||
		r.body["mail_layout"] != "kompakt" {
		t.Errorf("gespeichertes Profil: %+v", r.body)
	}
	// Die Mobilnummer ist dieselbe wie für SMS.
	if m := as(t, "v_lz").do("GET", "/api/v1/ich/alarm-mobilnummer", nil); m.body["nummer"] != "+491707654321" {
		t.Errorf("Mobilnummer für SMS: %v", m.body)
	}
	// Audit nennt nur Felder, keine Werte.
	var audits string
	owner.QueryRow(ctx, `SELECT coalesce(string_agg(details::text, ' '), '') FROM openwacht.audit_log WHERE action = 'konto.profil'`).Scan(&audits)
	if !strings.Contains(audits, "telefon") || strings.Contains(audits, "1234") || strings.Contains(audits, "Logistik") {
		t.Errorf("Audit Profil: %q", audits)
	}

	// Telefonbuch: wer den Benutzer sieht, sieht Telefon, Funktion, Abteilung, aber nicht die Mobilnummer.
	list := as(t, "v_fw").do("GET", "/api/v1/benutzer", nil)
	found := false
	users, _ := list.body["benutzer"].([]any)
	for _, x := range users {
		u := x.(map[string]any)
		if u["email"] == "v_lz@test.invalid" {
			found = true
			if u["telefon"] != "+49 30 1234-567" || u["funktion"] != "Lagerleitung" || u["abteilung"] != "Logistik" {
				t.Errorf("Benutzerliste: %+v", u)
			}
			for k, v := range u {
				if s, ok := v.(string); ok && strings.Contains(s, "7654321") {
					t.Errorf("Mobilnummer in der Benutzerliste (%s)", k)
				}
			}
		}
	}
	if !found {
		t.Error("v_lz nicht in der Liste von v_fw")
	}
	// Andere Benutzer können das Profil nicht ändern: es gibt nur das eigene.
	if r := as(t, "v_lz2").do("GET", "/api/v1/ich/profil", nil); r.body["telefon"] != nil {
		t.Errorf("fremdes Profil sichtbar: %+v", r.body)
	}
	// Direkt in die Tabelle schreiben geht nicht (kein UPDATE-Recht auf die Spalten).
	func() {
		tx, err := owner.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		tx.Exec(ctx, `SET LOCAL ROLE openwacht_app`)
		tx.Exec(ctx, `SELECT set_config('app.user_id', $1, true)`, ids["v_fw"])
		if _, err := tx.Exec(ctx, `UPDATE openwacht.users SET phone = '+49 1' WHERE id = $1`, ids["v_lz2"]); err == nil {
			t.Error("Telefon eines anderen per UPDATE geändert")
		}
	}()

	// Leeren entfernt.
	expectStatus(t, "Profil leeren", put("v_lz", map[string]any{}), 200)
	if r := as(t, "v_lz").do("GET", "/api/v1/ich/profil", nil); r.body["telefon"] != nil || r.body["mobil"] != nil ||
		r.body["anzeigename"] != "Lena Lager" {
		t.Errorf("nach dem Leeren: %+v", r.body)
	}

	// Vorgabe des Mandanten: nur Admins, erbt nach unten.
	path := "/api/v1/mandanten/" + ids["Fertigung"] + "/mail-layout"
	expectStatus(t, "Vorgabe als Leser", as(t, "v_lz").do("PUT", "/api/v1/mandanten/"+ids["Lager Nord"]+"/mail-layout",
		map[string]any{"layout": "status"}), 403)
	expectStatus(t, "Vorgabe ungültig", as(t, "v_fw").do("PUT", path, map[string]any{"layout": "bunt"}), 400)
	r = as(t, "v_fw").do("PUT", path, map[string]any{"layout": "status"})
	if expectStatus(t, "Vorgabe setzen", r, 200); r.body["wirksam"] != "status" {
		t.Errorf("Vorgabe: %+v", r.body)
	}
	if r := as(t, "v_lz").do("GET", "/api/v1/ich/profil", nil); r.body["mail_layout_vorgabe"] != "status" {
		t.Errorf("geerbte Vorgabe: %+v", r.body)
	}
	expectStatus(t, "Vorgabe fremder Mandant", as(t, "v_oa").do("PUT", path, map[string]any{"layout": "text"}), 403)

	// Empfänger mit Layout: eigenes vor Vorgabe.
	var ch string
	if err := owner.QueryRow(ctx, `INSERT INTO openwacht.alert_channels (tenant_id, name, kind, all_users)
		VALUES ($1, 'Profiltest', 'mail', true) RETURNING id::text`, ids["Lager Nord"]).Scan(&ch); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { owner.Exec(ctx, `DELETE FROM openwacht.alert_channels WHERE id = $1`, ch) })
	expectStatus(t, "eigenes Layout", put("v_lz", map[string]any{"mail_layout": "text", "zeitzone": "Europe/Lisbon"}), 200)
	got := map[string]string{}
	rows, err := owner.Query(ctx, `SELECT email, layout || '/' || coalesce(time_zone, '-') FROM openwacht.alert_mail_recipients_layout(ARRAY[$1::uuid])`, ch)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var e, l string
		rows.Scan(&e, &l)
		got[e] = l
	}
	rows.Close()
	if got["v_lz@test.invalid"] != "text/Europe/Lisbon" || got["v_lz2@test.invalid"] != "status/-" {
		t.Errorf("Empfänger mit Layout: %v", got)
	}

	// Vorschau: jedes Layout, unbekanntes abgelehnt.
	for _, l := range []string{"standard", "kompakt", "status", "tabelle", "text"} {
		r := as(t, "v_lz").do("GET", "/api/v1/mail-vorschau?layout="+l, nil)
		expectStatus(t, "Vorschau "+l, r, 200)
		if r.body["text"] == "" || (l != "text") != (r.body["html"] != "") {
			t.Errorf("Vorschau %s: %+v", l, r.body)
		}
	}
	expectStatus(t, "Vorschau unbekannt", as(t, "v_lz").do("GET", "/api/v1/mail-vorschau?layout=x", nil), 400)
	seite := as(t, "v_lz").do("GET", "/api/v1/mail-vorschau/seite?layout=status", nil)
	if expectStatus(t, "Vorschau-Seite", seite, 200); !strings.Contains(seite.header.Get("Content-Security-Policy"), "sandbox") ||
		!strings.Contains(seite.header.Get("Content-Security-Policy"), "frame-ancestors 'self'") || !strings.Contains(seite.raw, "Kritisch") {
		t.Errorf("Vorschau-Seite: %v", seite.header)
	}
	expectStatus(t, "Vorschau-Seite Text", as(t, "v_lz").do("GET", "/api/v1/mail-vorschau/seite?layout=text", nil), 400)
}

// Leere Felder aus dem AD, Eingetragenes bleibt.
func TestProfilAusVerzeichnis(t *testing.T) {
	verwaltungSetup(t)
	ctx := context.Background()
	var dir string
	if err := owner.QueryRow(ctx, `INSERT INTO openwacht.directories (tenant_id, name, url, bind_dn, bind_pass_enc, base_dn)
		VALUES ($1, 'Profil-AD', 'ldaps://ad.test.invalid', 'cn=bind', $2, 'dc=test') RETURNING id::text`,
		ids["Fertigung"], make([]byte, 40)).Scan(&dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { owner.Exec(ctx, `DELETE FROM openwacht.directories WHERE id = $1`, dir) })
	var uid string
	if err := owner.QueryRow(ctx, `INSERT INTO openwacht.users (tenant_id, email, display_name, auth_source, directory_id, job_title)
		VALUES ($1, 'ad_profil@test.invalid', 'AD Profil', 'ldap', $2, 'Eigene Funktion') RETURNING id::text`, ids["Fertigung"], dir).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { owner.Exec(ctx, `DELETE FROM openwacht.users WHERE id = $1`, uid) })
	if _, err := owner.Exec(ctx, `SELECT openwacht.directory_profile_fill($1, $2, $3, $4, $5, $6)`,
		dir, uid, "+49 30 555-1", "0049 (170) 555 1234", "AD-Funktion", "IT-Betrieb"); err != nil {
		t.Fatal(err)
	}
	var phone, mobile, job, dep string
	owner.QueryRow(ctx, `SELECT phone, alert_mobile, job_title, department FROM openwacht.users WHERE id = $1`, uid).
		Scan(&phone, &mobile, &job, &dep)
	if phone != "+49 30 555-1" || mobile != "+491705551234" || job != "Eigene Funktion" || dep != "IT-Betrieb" {
		t.Errorf("aus dem AD: %q %q %q %q", phone, mobile, job, dep)
	}
	// Ungültige Werte bleiben weg, eine andere Anbindung darf nichts.
	if _, err := owner.Exec(ctx, `SELECT openwacht.directory_profile_fill(gen_random_uuid(), $1, 'x', 'x', 'x', 'x')`, uid); err != nil {
		t.Fatal(err)
	}
	owner.QueryRow(ctx, `SELECT job_title FROM openwacht.users WHERE id = $1`, uid).Scan(&job)
	if job != "Eigene Funktion" {
		t.Errorf("fremde Anbindung hat geschrieben: %q", job)
	}
}

func TestGroupRcpts(t *testing.T) {
	g := groupRcpts([]mailRcpt{{"a", "standard", ""}, {"b", "text", ""}, {"c", "standard", ""}, {"d", "standard", "Europe/Vienna"}})
	if len(g) != 3 || strings.Join(g[0].emails, ",") != "a,c" || g[1].layout != "text" || g[2].zone != "Europe/Vienna" {
		t.Errorf("Gruppen: %+v", g)
	}
}

// Erinnerung und Sammelmail je Kanal (1.0.23): nur Admins, Grenzen geprüft.
func TestKanalVersand(t *testing.T) {
	verwaltungSetup(t)
	ctx := context.Background()
	var ch string
	if err := owner.QueryRow(ctx, `INSERT INTO openwacht.alert_channels (tenant_id, name, kind, all_users)
		VALUES ($1, 'Versandtest', 'mail', true) RETURNING id::text`, ids["Fertigung"]).Scan(&ch); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { owner.Exec(ctx, `DELETE FROM openwacht.alert_channels WHERE id = $1`, ch) })
	path := "/api/v1/alarm-kanaele/" + ch + "/versand"
	for name, body := range map[string]map[string]any{
		"Erinnerung zu groß": {"erinnerung_h": 169}, "Erinnerung negativ": {"erinnerung_h": -1},
		"Sammeln 1": {"sammeln_ab": 1}, "Sammeln 101": {"sammeln_ab": 101},
	} {
		expectStatus(t, name, as(t, "v_fw").do("PUT", path, body), 400)
	}
	expectStatus(t, "Leser", as(t, "v_lz").do("PUT", path, map[string]any{"erinnerung_h": 2}), 404)
	expectStatus(t, "fremder Admin", as(t, "v_oa").do("PUT", path, map[string]any{"erinnerung_h": 2}), 404)
	expectStatus(t, "Admin", as(t, "v_fw").do("PUT", path, map[string]any{"erinnerung_h": 0, "sammeln_ab": 3}), 200)
	var rem, sum *int
	owner.QueryRow(ctx, `SELECT remind_hours, summary_from FROM openwacht.alert_channels WHERE id = $1`, ch).Scan(&rem, &sum)
	if rem == nil || *rem != 0 || sum == nil || *sum != 3 {
		t.Errorf("gespeichert: %v %v", rem, sum)
	}
	r := as(t, "v_fw").do("GET", "/api/v1/alarm-kanaele?mandant="+ids["Fertigung"], nil)
	found := false
	for _, x := range r.body["kanaele"].([]any) {
		k := x.(map[string]any)
		if k["id"] == ch {
			found = k["erinnerung_h"] == 0.0 && k["sammeln_ab"] == 3.0
		}
	}
	if !found {
		t.Error("Werte nicht in der Liste der Kanäle")
	}
	expectStatus(t, "Standard", as(t, "v_fw").do("PUT", path, map[string]any{}), 200)
	owner.QueryRow(ctx, `SELECT remind_hours, summary_from FROM openwacht.alert_channels WHERE id = $1`, ch).Scan(&rem, &sum)
	if rem != nil || sum != nil {
		t.Errorf("Standard: %v %v", rem, sum)
	}
}

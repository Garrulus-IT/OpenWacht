// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"context"
	"strings"
	"testing"
)

// 1.0.17: In der Spalte vorlage auch ein Vorlagensatz. Einträge für
// bestimmte Modelle warten auf die erste SNMP-Abfrage und werden dann nur bei
// passendem Modell angelegt; die übrigen sofort.
func TestGeraeteImportVorlagensatz(t *testing.T) {
	verwaltungSetup(t)
	resetLimits(t)
	ctx := context.Background()
	t.Cleanup(func() {
		owner.Exec(ctx, `DELETE FROM openwacht.sensor_template_sets WHERE name LIKE 'GIS %'`)
		owner.Exec(ctx, `DELETE FROM openwacht.audit_log WHERE action IN ('vorlage.angewandt', 'vorlagensatz.angelegt', 'geraete.importiert')
			AND tenant_id = ANY($1::uuid[])`, []string{ids["Fertigung"], ids["Lager Nord"]})
	})
	t.Cleanup(func() {
		owner.Exec(ctx, `DELETE FROM openwacht.checks WHERE device_id IN (SELECT id FROM openwacht.devices WHERE name LIKE 'GIS %')`)
		owner.Exec(ctx, `DELETE FROM openwacht.snmp_sources WHERE device_id IN (SELECT id FROM openwacht.devices WHERE name LIKE 'GIS %')`)
		owner.Exec(ctx, `DELETE FROM openwacht.devices WHERE name LIKE 'GIS %'`)
	})
	expectStatus(t, "Profil", newProfile(t, "v_fw", "Fertigung", "GIS Switches", nil), 201)

	// Eigener Satz: ein Sensor ohne Modell, einer nur für GS-3510XP
	eintrag := setItem("GIS Modell", "snmp_oid", `{"oid":"1.3.6.1.2.1.1.3.0","gleich":"1"}`, 300)
	eintrag["modelle"] = []string{"GS-3510XP"}
	expectStatus(t, "eigener Satz", as(t, "v_fw").do("POST", "/api/v1/mandanten/"+ids["Fertigung"]+"/sensor-vorlagensaetze",
		setBody("GIS Mein Satz", setItem("GIS Ping", "ping", `{"host":"{adresse}"}`, 60), eintrag)), 201)

	csv := "name;adresse;gruppe;profil;vorlage\n" +
		"GIS SW-1;sw-1.lan;;GIS Switches;LANCOM GS-3510XP\n" +
		"GIS SW-2;sw-2.lan;;GIS Switches;satz-lancom-gs3628xup\n" +
		"GIS SW-3;sw-3.lan;;GIS Switches;GIS Mein Satz\n" +
		"GIS SW-4;sw-4.lan;;;LANCOM GS-3510XP\n" + // ohne Profil
		"GIS SW-5;sw-5.lan;;GIS Switches;Gibt es nicht\n"
	// im Untermandanten: Profil und eigener Satz kommen vom Obermandanten
	r := importCSV(t, "v_fw", "Lager Nord", csv, true)
	expectStatus(t, "Vorschau", r, 200)
	errs := rowErrors(r)
	if len(errs) != 2 || !strings.Contains(errs[5], "braucht SNMP") || !strings.Contains(errs[6], "nicht gefunden") {
		t.Fatalf("Fehler je Zeile: %v (%s)", errs, r.raw)
	}
	if !strings.Contains(r.raw, "warten auf die erste SNMP-Abfrage") {
		t.Errorf("Hinweis fehlt: %s", r.raw[:min(len(r.raw), 600)])
	}
	r = importCSV(t, "v_fw", "Lager Nord", strings.Join(strings.Split(csv, "\n")[:4], "\n")+"\n", false)
	expectStatus(t, "Import", r, 201)

	type stand struct {
		src    string
		checks int
		wartet bool
	}
	lies := func(name string) stand {
		t.Helper()
		var s stand
		if err := owner.QueryRow(ctx, `SELECT s.id::text, (SELECT count(*) FROM openwacht.checks c WHERE c.device_id = d.id)::int,
				EXISTS (SELECT 1 FROM openwacht.pending_set_sensors p WHERE p.device_id = d.id)
			FROM openwacht.devices d JOIN openwacht.snmp_sources s ON s.device_id = d.id WHERE d.name = $1`, name).
			Scan(&s.src, &s.checks, &s.wartet); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return s
	}
	sw1, sw2, sw3 := lies("GIS SW-1"), lies("GIS SW-2"), lies("GIS SW-3")
	if sw1.checks != 0 || !sw1.wartet || sw2.checks != 0 || !sw2.wartet || sw3.checks != 1 || !sw3.wartet {
		t.Fatalf("nach dem Import: %+v %+v %+v", sw1, sw2, sw3)
	}

	abfrage := func(src, beschreibung string) int {
		t.Helper()
		// ohne Beschreibung: Abfrage ohne Systemdaten
		if _, err := owner.Exec(ctx, `UPDATE openwacht.snmp_sources SET snapshot = CASE WHEN $2::text = '' THEN '{}'::jsonb ELSE
				jsonb_build_object('system', jsonb_build_object('beschreibung', $2::text, 'objekt_id', '1.3.6.1.4.1.2356.14.1.10')) END,
				last_ok = now(), last_error = NULL WHERE id = $1`, src, beschreibung); err != nil {
			t.Fatal(err)
		}
		// wie der SNMP-Lauf der Zentrale: über die Rolle der Anwendung
		var n int
		if err := vServer.pool.QueryRow(ctx, `SELECT openwacht.pending_set_apply($1)`, src).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	// Ohne Systemdaten bleibt alles stehen.
	if n := abfrage(sw1.src, ""); n != 0 || !lies("GIS SW-1").wartet {
		t.Errorf("ohne Systemdaten: %d angelegt", n)
	}
	// Passendes Modell: alle Einträge des Satzes
	want := 0
	if b, ok := builtinSet("satz-lancom-gs3510xp"); ok {
		want = len(b.Sensoren)
	}
	if n := abfrage(sw1.src, "LANCOM GS-3510XP (LCOS SX 4.30)"); n != want || want == 0 {
		t.Errorf("GS-3510XP: %d angelegt, erwartet %d", n, want)
	}
	if s := lies("GIS SW-1"); s.checks != want || s.wartet {
		t.Errorf("GS-3510XP danach: %+v", s)
	}
	// Falsches Modell: nichts angelegt, der Eintrag ist trotzdem erledigt.
	if n := abfrage(sw2.src, "LANCOM GS-3510XP (LCOS SX 4.30)"); n != 0 {
		t.Errorf("falsches Modell: %d angelegt", n)
	}
	if s := lies("GIS SW-2"); s.checks != 0 || s.wartet {
		t.Errorf("falsches Modell danach: %+v", s)
	}
	// Eigener Satz: der Eintrag mit Modell kommt dazu
	if n := abfrage(sw3.src, "LANCOM GS-3510XP"); n != 1 {
		t.Errorf("eigener Satz: %d angelegt", n)
	}
	var audits int
	owner.QueryRow(ctx, `SELECT count(*) FROM openwacht.audit_log WHERE action = 'vorlage.angewandt' AND tenant_id = $1
		AND details->>'nach_import' = 'true'`, ids["Lager Nord"]).Scan(&audits)
	if audits != 3 {
		t.Errorf("Audit nach dem Import: %d, erwartet 3", audits)
	}
	// Leser dürfen nichts in die Warteliste schreiben.
	if n := tryAsUser("v_lz", `INSERT INTO openwacht.pending_set_sensors (device_id, tenant_id, origin, items)
		SELECT id, tenant_id, 'x', '[]' FROM openwacht.devices WHERE name = 'GIS SW-2'`); n > 0 {
		t.Errorf("Leser schreibt in die Warteliste")
	}
}

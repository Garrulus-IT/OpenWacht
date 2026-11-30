// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

// Fehlversuche in einem eigenen Satz: Die Datenbank hat den Eintrag bis
// 1.0.15 abgelehnt („Ungültige Eingabe“), obwohl die Anwendung ihn kennt.
func TestEigenerSatzMitFehlversuchen(t *testing.T) {
	verwaltungSetup(t)
	resetLimits(t)
	item := setItem("SM Ping", "ping", `{"host":"{adresse}"}`, 60)
	item["fehlversuche"] = 3
	r := as(t, "v_fw").do("POST", "/api/v1/mandanten/"+ids["Fertigung"]+"/sensor-vorlagensaetze", setBody("SM Fehlversuche", item))
	expectStatus(t, "Satz mit Fehlversuchen", r, 201)
}

// Modell-Filter (1.0.16): Ein Satz für den GS-3628XUP legt nur an diesem
// Modell an; andere Modelle und Geräte ohne Systemdaten werden übersprungen.
func TestSatzModellFilter(t *testing.T) {
	verwaltungSetup(t)
	resetLimits(t)
	allowLoopbackSNMP(t)
	ctx := context.Background()
	geraet := func(name, descr string) string {
		r := newDevice(t, "v_fw", "Fertigung", name, "")
		expectStatus(t, name, r, 201)
		id := r.body["id"].(string)
		expectStatus(t, name+" SNMP", as(t, "v_fw").do("PUT", "/api/v1/geraete/"+id+"/snmp", map[string]any{"version": "2c",
			"adresse": "127.0.0.1", "community": testCommunity}), 201)
		if descr != "" {
			if _, err := owner.Exec(ctx, `UPDATE openwacht.snmp_sources SET snapshot = jsonb_build_object('system',
				jsonb_build_object('beschreibung', $2::text, 'objekt_id', '1.3.6.1.4.1.2356.14')) WHERE device_id = $1`, id, descr); err != nil {
				t.Fatal(err)
			}
		}
		return id
	}
	mit := geraet("SM GS-3628", "LANCOM GS-3628XUP 4.30.0123")
	ohne := geraet("SM GS-3510", "LANCOM GS-3510XP 4.30.0123")
	neu := geraet("SM neu", "")
	r := as(t, "v_fw").do("POST", "/api/v1/sensor-vorlagen/anwenden", map[string]any{"satz_id": "satz-lancom-gs3628xup",
		"geraete": []string{mit, ohne, neu}})
	expectStatus(t, "anwenden", r, 200)
	gruende := map[string]string{}
	for _, x := range r.body["uebersprungen"].([]any) {
		e := x.(map[string]any)
		gruende[e["geraet"].(string)] = e["grund"].(string)
	}
	if !strings.Contains(gruende["SM GS-3510"], "Modell passt nicht") || !strings.Contains(gruende["SM neu"], "Modell unbekannt") ||
		gruende["SM GS-3628"] != "" {
		t.Errorf("übersprungen: %v", gruende)
	}
	var n int
	owner.QueryRow(ctx, `SELECT count(*) FROM openwacht.checks WHERE device_id = $1`, mit).Scan(&n)
	if n != len(lancomSX4()) || r.body["angelegt"] != float64(n) {
		t.Errorf("angelegt: %d, Antwort %v", n, r.body["angelegt"])
	}
	var ziel string
	owner.QueryRow(ctx, `SELECT target::text FROM openwacht.checks WHERE device_id = $1 AND name = 'LANCOM: Lüfter'`, mit).Scan(&ziel)
	if !strings.Contains(ziel, `"erst_nach_anlauf": true`) {
		t.Errorf("Lüfter: %s", ziel)
	}

	// eigener Satz mit Modellen: gespeichert und wieder geliefert
	item := setItem("SM Ping", "ping", `{"host":"{adresse}"}`, 60)
	item["modelle"] = []string{" GS-3510XP ", "GS-3510XP", ""}
	r = as(t, "v_fw").do("POST", "/api/v1/mandanten/"+ids["Fertigung"]+"/sensor-vorlagensaetze", setBody("SM Modelle", item))
	expectStatus(t, "Satz mit Modellen", r, 201)
	var items string
	owner.QueryRow(ctx, `SELECT items::text FROM openwacht.sensor_template_sets WHERE id = $1`, r.body["id"]).Scan(&items)
	if !strings.Contains(items, `"modelle": ["GS-3510XP"]`) {
		t.Errorf("Satz: %s", items)
	}
	item["modelle"] = []string{strings.Repeat("x", 61)}
	expectStatus(t, "Modell zu lang", as(t, "v_fw").do("POST", "/api/v1/mandanten/"+ids["Fertigung"]+"/sensor-vorlagensaetze",
		setBody("SM lang", item)), 400)
}

// „Sensor entfernen“ für mehrere Geräte (1.0.16): nach Namen, wahlweise nur
// die kritischen; erst zählen, dann löschen.
func TestSensorNachNamenLoeschen(t *testing.T) {
	verwaltungSetup(t)
	ctx := context.Background()
	var devs []string
	for i, status := range []string{"crit", "ok", "crit"} {
		r := newDevice(t, "v_fw", "Fertigung", fmt.Sprintf("SN Switch %d", i), "")
		expectStatus(t, "Gerät", r, 201)
		id := r.body["id"].(string)
		devs = append(devs, id)
		if _, err := owner.Exec(ctx, `INSERT INTO openwacht.checks (device_id, name, kind, target, interval_s)
			VALUES ($1, 'LANCOM: Lüfter', 'ping', '{"host":"sn.lan"}', 60), ($1, 'SN Ping', 'ping', '{"host":"sn.lan"}', 60)`, id); err != nil {
			t.Fatal(err)
		}
		if _, err := owner.Exec(ctx, `UPDATE openwacht.checks SET status = CASE WHEN name = 'SN Ping' THEN 'crit' ELSE $2 END
			WHERE device_id = $1`, id, status); err != nil {
			t.Fatal(err)
		}
	}
	pfad := "/api/v1/checks/nach-name-loeschen"
	body := map[string]any{"geraete": devs[:2], "name": "lancom: lüfter", "nur_kritisch": true, "nur_zaehlen": true}
	r := as(t, "v_fw").do("POST", pfad, body)
	expectStatus(t, "zählen", r, 200)
	if r.body["anzahl"] != 1.0 {
		t.Errorf("gezählt: %s", r.raw)
	}
	expectStatus(t, "Leser", as(t, "v_lz").do("POST", pfad, map[string]any{"geraete": devs, "name": "LANCOM: Lüfter"}), 200)
	delete(body, "nur_zaehlen")
	body["geraete"] = devs
	r = as(t, "v_fw").do("POST", pfad, body)
	expectStatus(t, "löschen", r, 200)
	var lufter, ping int
	owner.QueryRow(ctx, `SELECT count(*) FILTER (WHERE name = 'LANCOM: Lüfter'), count(*) FILTER (WHERE name = 'SN Ping')
		FROM openwacht.checks WHERE device_id = ANY($1::uuid[])`, devs).Scan(&lufter, &ping)
	if r.body["geloescht"] != 2.0 || lufter != 1 || ping != 3 {
		t.Errorf("gelöscht %v, Lüfter übrig %d, Ping %d", r.body["geloescht"], lufter, ping)
	}
	expectStatus(t, "ohne Name", as(t, "v_fw").do("POST", pfad, map[string]any{"geraete": devs, "name": " "}), 400)
}

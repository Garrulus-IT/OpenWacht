// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/garrulus-it/openwacht/internal/snmp"
)

// Anleitung: am Sensor und an der Vorlage, beim Anwenden übernommen, am Alarm
// sichtbar; keine Adresse, die ein Browser ausführen könnte.
func TestAnleitung(t *testing.T) {
	verwaltungSetup(t)
	resetLimits(t)
	ctx := context.Background()
	const wiki = "https://wiki.firma.example/s/router?x=1#neustart"
	r := newDevice(t, "v_fw", "Fertigung", "ANL Router", "anl.fw.test")
	expectStatus(t, "Gerät", r, 201)
	dev, _ := r.body["id"].(string)
	cleanupChecks(t, dev)
	t.Cleanup(func() {
		owner.Exec(ctx, `DELETE FROM openwacht.sensor_templates WHERE name LIKE 'ANL %'`)
		owner.Exec(ctx, `DELETE FROM openwacht.sensor_template_sets WHERE name LIKE 'ANL %'`)
	})
	body := func(name string, a any) map[string]any {
		m := map[string]any{"name": name, "typ": "ping", "ziel": json.RawMessage(`{"host":"{adresse}"}`), "intervall_sekunden": 60}
		if a != nil {
			m["anleitung"] = a
		}
		return m
	}
	am := func(name string, a any) map[string]any {
		m := body(name, a)
		m["ziel"] = json.RawMessage(`{"host":"anl.fw.test"}`)
		return m
	}
	path := "/api/v1/geraete/" + dev + "/checks"
	for _, bad := range []string{"javascript:alert(1)", "ftp://x.example/", "wiki.firma.example", "https://", "https://nutzer:geheim@wiki.firma.example/",
		"https://wiki.firma.example/a b", "https://wiki.firma.example/\"><script>", "https://wiki.firma.example/\u0085x", "https://wiki.firma.example/" + strings.Repeat("a", 500)} {
		expectStatus(t, "abgelehnt: "+bad, as(t, "v_fw").do("POST", path, am("ANL schlecht", bad)), 400)
		// Auch die Datenbank lehnt ab, was am Programm vorbei käme.
		if _, err := owner.Exec(ctx, `INSERT INTO openwacht.checks (device_id, name, kind, target, interval_s, anleitung)
			VALUES ($1, 'ANL direkt', 'ping', '{"host":"x.lan"}', 60, $2)`, dev, bad); err == nil {
			t.Errorf("Datenbank nahm an: %s", bad)
			owner.Exec(ctx, `DELETE FROM openwacht.checks WHERE name = 'ANL direkt'`)
		}
	}
	gilt := func(name string) string {
		t.Helper()
		var a *string
		if err := owner.QueryRow(ctx, `SELECT anleitung FROM openwacht.checks WHERE device_id = $1 AND name = $2`, dev, name).Scan(&a); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if a == nil {
			return ""
		}
		return *a
	}
	r = as(t, "v_fw").do("POST", path, am("ANL Ping", "  "+wiki+" "))
	expectStatus(t, "anlegen", r, 201)
	id, _ := r.body["id"].(string)
	if e, ok := listEntry(t, "v_fw", "/api/v1/checks", "checks", id); !ok || e["anleitung"] != wiki {
		t.Errorf("Liste: %v", e["anleitung"])
	}
	// Ohne das Feld bleibt sie, leer entfernt sie.
	expectStatus(t, "Leser", as(t, "v_lz").do("PUT", "/api/v1/checks/"+id, am("ANL Ping", "")), 404)
	expectStatus(t, "ohne Feld", as(t, "v_fw").do("PUT", "/api/v1/checks/"+id, am("ANL Ping", nil)), 204)
	if gilt("ANL Ping") != wiki {
		t.Error("ohne Feld verloren")
	}
	// Am Alarm, auch in der Antwort des Bestätigens; Fremde sehen ihn nicht.
	var al string
	if err := owner.QueryRow(ctx, `INSERT INTO openwacht.alarms (tenant_id, check_id, subject, name, status, worst, message, started_at, changed_at)
		VALUES ($1, $2, 'check', 'ANL Router · ANL Ping', 'crit', 'crit', 'weg', now(), now()) RETURNING id::text`, ids["Fertigung"], id).Scan(&al); err != nil {
		t.Fatal(err)
	}
	if e, ok := listEntry(t, "v_fw", "/api/v1/alarme", "alarme", al); !ok || e["anleitung"] != wiki {
		t.Errorf("Alarm: %v", e["anleitung"])
	}
	if _, ok := listEntry(t, "v_oa", "/api/v1/alarme", "alarme", al); ok {
		t.Error("anderer Mandant sieht den Alarm")
	}
	if q := as(t, "v_fw").do("POST", "/api/v1/alarme/"+al+"/bestaetigen", map[string]any{"kommentar": ""}); q.body["anleitung"] != wiki {
		t.Errorf("Bestätigen: %s", q.raw)
	}
	expectStatus(t, "entfernen", as(t, "v_fw").do("PUT", "/api/v1/checks/"+id, am("ANL Ping", "")), 204)
	if gilt("ANL Ping") != "" {
		t.Error("nicht entfernt")
	}

	// Vorlage und Satz geben sie beim Anwenden weiter.
	vorl := "/api/v1/mandanten/" + ids["Fertigung"] + "/sensor-vorlagen"
	expectStatus(t, "Vorlage schlecht", as(t, "v_fw").do("POST", vorl, body("ANL Vorlage", "javascript:1")), 400)
	r = as(t, "v_fw").do("POST", vorl, body("ANL Vorlage", wiki))
	expectStatus(t, "Vorlage", r, 201)
	vid, _ := r.body["id"].(string)
	expectStatus(t, "Vorlage ohne Feld", as(t, "v_fw").do("PUT", "/api/v1/sensor-vorlagen/"+vid, body("ANL Vorlage", nil)), 204)
	expectStatus(t, "Vorlage anwenden", as(t, "v_fw").do("POST", "/api/v1/sensor-vorlagen/anwenden", map[string]any{"vorlage_id": vid, "geraete": []string{dev}}), 200)
	if gilt("ANL Vorlage") != wiki {
		t.Error("Vorlage gibt die Anleitung nicht weiter")
	}
	r = as(t, "v_fw").do("POST", "/api/v1/mandanten/"+ids["Fertigung"]+"/sensor-vorlagensaetze",
		map[string]any{"name": "ANL Satz", "sensoren": []any{body("ANL Satz eins", wiki), body("ANL Satz zwei", nil)}})
	expectStatus(t, "Satz", r, 201)
	sid, _ := r.body["id"].(string)
	expectStatus(t, "Satz anwenden", as(t, "v_fw").do("POST", "/api/v1/sensor-vorlagen/anwenden", map[string]any{"satz_id": sid, "geraete": []string{dev}}), 200)
	if gilt("ANL Satz eins") != wiki || gilt("ANL Satz zwei") != "" {
		t.Error("Satz gibt die Anleitung nicht richtig weiter")
	}

	for _, a := range []string{`"javascript:alert(1)"`, `7`} {
		var ok bool
		owner.QueryRow(ctx, `SELECT openwacht.valid_template_set_items(jsonb_build_array(jsonb_build_object('name', 'x', 'typ', 'ping', 'ziel', '{}'::jsonb,
			'intervall_sekunden', 60, 'notiz', '', 'anleitung', $1::jsonb)))`, a).Scan(&ok)
		if ok {
			t.Errorf("Satz nimmt an: %s", a)
		}
	}

	// Die Funktion für den Alarmdurchlauf antwortet keiner angemeldeten Person.
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	var cid string
	owner.QueryRow(ctx, `SELECT id::text FROM openwacht.checks WHERE device_id = $1 AND name = 'ANL Vorlage'`, dev).Scan(&cid)
	n := func() (n int) {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM openwacht.alert_anleitungen(ARRAY[$1::uuid])`, cid).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return
	}
	if n() != 1 {
		t.Error("Alarmdurchlauf bekommt keine Anleitung")
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.user_id', $1, true)`, ids["v_oa"]); err != nil {
		t.Fatal(err)
	}
	var wer *string
	tx.QueryRow(ctx, `SELECT openwacht.current_user_id()::text`).Scan(&wer)
	if wer == nil || n() != 0 {
		t.Errorf("als Person %v lesbar", wer)
	}
}

// Seriennummer und MAC-Adressen stehen in der Geräteliste, aus Agent und SNMP
// zusammen, nur für die, die das Gerät sehen.
func TestGeraeteKennung(t *testing.T) {
	verwaltungSetup(t)
	resetLimits(t)
	ctx := context.Background()
	r := newDevice(t, "v_fw", "Fertigung", "KEN Switch", "ken.fw.test")
	expectStatus(t, "Gerät", r, 201)
	dev, _ := r.body["id"].(string)
	e, _ := deviceEntry(t, "v_fw", dev)
	if m, ok := e["macs"].([]any); !ok || len(m) != 0 || e["seriennummer"] != "" {
		t.Fatalf("ohne Quelle: %v %v", e["seriennummer"], e["macs"])
	}
	snap, _ := json.Marshal(snmp.Snapshot{CollectedAt: time.Now(), Serial: "SW-4711", MACs: []string{"00:1b:21:3c:4d:5e", "00:1b:21:3c:4d:5f"}})
	src, _ := newUUID()
	if _, err := owner.Exec(ctx, `INSERT INTO openwacht.snmp_sources (id, tenant_id, device_id, version, host)
		VALUES ($1, $2, $3, '2c', 'ken.fw.test')`, src, ids["Fertigung"], dev); err != nil {
		t.Fatal(err)
	}
	if _, err := owner.Exec(ctx, `UPDATE openwacht.snmp_sources SET snapshot = $2 WHERE id = $1`, src, snap); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		owner.Exec(ctx, `DELETE FROM openwacht.snmp_sources WHERE id = $1`, src)
		owner.Exec(ctx, `DELETE FROM openwacht.agents WHERE device_id = $1`, dev)
	})
	e, _ = deviceEntry(t, "v_fw", dev)
	if b, _ := json.Marshal(e["macs"]); e["seriennummer"] != "SW-4711" || string(b) != `["00:1b:21:3c:4d:5e","00:1b:21:3c:4d:5f"]` {
		t.Errorf("aus SNMP: %v %s", e["seriennummer"], b)
	}
	ag, _ := newUUID()
	if _, err := owner.Exec(ctx, `INSERT INTO openwacht.agents (id, tenant_id, hostname, cert_serial, cert_not_after, device_id, snapshot)
		VALUES ($1, $2, 'ken', 'ken-serial', now() + interval '1 day', $3, '{"seriennummer":"BIOS-1","macs":["00:1b:21:3c:4d:5f","00:50:56:01:02:03"]}')`,
		ag, ids["Fertigung"], dev); err != nil {
		t.Fatal(err)
	}
	e, _ = deviceEntry(t, "v_fw", dev)
	if b, _ := json.Marshal(e["macs"]); e["seriennummer"] != "BIOS-1" || string(b) != `["00:1b:21:3c:4d:5e","00:1b:21:3c:4d:5f","00:50:56:01:02:03"]` {
		t.Errorf("mit Agent: %v %s", e["seriennummer"], b)
	}
	if _, ok := deviceEntry(t, "v_oa", dev); ok {
		t.Error("anderer Mandant sieht das Gerät")
	}
}

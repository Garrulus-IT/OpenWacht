// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// 1.0.17: Eingebaute Vorlagen und Sätze je Mandant anpassen. Die Fassung gilt
// beim Anwenden für Geräte genau dieses Mandanten; Löschen stellt den
// Auslieferungszustand wieder her.
func TestEingebauteVorlagenAnpassen(t *testing.T) {
	verwaltungSetup(t)
	resetLimits(t)
	ctx := context.Background()
	t.Cleanup(func() {
		owner.Exec(ctx, `DELETE FROM openwacht.sensor_templates WHERE builtin_id IS NOT NULL`)
		owner.Exec(ctx, `DELETE FROM openwacht.sensor_template_sets WHERE builtin_id IS NOT NULL`)
		owner.Exec(ctx, `DELETE FROM openwacht.audit_log WHERE action IN ('vorlage.angewandt', 'vorlage.angelegt', 'vorlage.geloescht',
			'vorlagensatz.angelegt', 'vorlagensatz.geloescht') AND tenant_id = ANY($1::uuid[])`, []string{ids["Fertigung"], ids["Organisation"]})
	})

	fw := "/api/v1/mandanten/" + ids["Fertigung"] + "/sensor-vorlagen"
	ping := map[string]any{"name": "Ping mit Verlust", "typ": "ping", "intervall_sekunden": 120, "werk_id": "std-ping",
		"ziel": json.RawMessage(`{"host":"{adresse}","anzahl":3,"verlust_warnung":10,"verlust_kritisch":50}`)}

	// Rechte und Eingaben
	expectStatus(t, "unbekannte Kennung", as(t, "v_fw").do("POST", fw, map[string]any{"name": "X", "typ": "ping", "werk_id": "std-gibt-es-nicht",
		"ziel": json.RawMessage(`{"host":"{adresse}"}`)}), 400)
	expectStatus(t, "Leser", as(t, "v_lz").do("POST", "/api/v1/mandanten/"+ids["Lager Nord"]+"/sensor-vorlagen", ping), 403)
	expectStatus(t, "fremder Zweig", as(t, "v_oa").do("POST", fw, ping), 403)
	r := as(t, "v_fw").do("POST", fw, ping)
	expectStatus(t, "anpassen", r, 201)
	id, _ := r.body["id"].(string)
	expectStatus(t, "zweite Fassung im selben Mandanten", as(t, "v_fw").do("POST", fw, map[string]any{"name": "Ping zwei", "typ": "ping",
		"werk_id": "std-ping", "ziel": json.RawMessage(`{"host":"{adresse}"}`)}), 409)

	// Liste: die Fassung trägt die Kennung; der andere Zweig sieht sie nicht
	l := as(t, "v_fw").do("GET", "/api/v1/sensor-vorlagen", nil)
	if !strings.Contains(l.raw, `"werk_id":"std-ping"`) {
		t.Errorf("Liste ohne werk_id: %s", l.raw[:min(len(l.raw), 300)])
	}
	if o := as(t, "v_oa").do("GET", "/api/v1/sensor-vorlagen", nil); strings.Contains(o.raw, `"werk_id"`) {
		t.Errorf("anderer Zweig sieht die Fassung")
	}

	// Anwenden mit der eingebauten Kennung: Fertigung bekommt die eigene
	// Fassung, Organisation den Auslieferungszustand.
	r = newDevice(t, "v_fw", "Fertigung", "VA Fertigung", "va.fw.test")
	expectStatus(t, "Gerät FW", r, 201)
	dFW, _ := r.body["id"].(string)
	r = newDevice(t, "v_fw", "Lager Nord", "VA Lager", "va.lz.test")
	expectStatus(t, "Gerät Lager", r, 201)
	dLZ, _ := r.body["id"].(string)
	r = newDevice(t, "v_oa", "Organisation", "VA Organisation", "va.oa.test")
	expectStatus(t, "Gerät OA", r, 201)
	dOA, _ := r.body["id"].(string)
	cleanupChecks(t, dFW, dLZ, dOA)
	t.Cleanup(func() {
		owner.Exec(ctx, `DELETE FROM openwacht.devices WHERE id = ANY($1::uuid[])`, []string{dFW, dLZ, dOA})
	})
	takt := func(dev, name string) int {
		t.Helper()
		var n int
		if err := owner.QueryRow(ctx, `SELECT interval_s FROM openwacht.checks WHERE device_id = $1 AND name = $2`, dev, name).Scan(&n); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return n
	}
	apply := func(user string, in map[string]any) response {
		t.Helper()
		r := as(t, user).do("POST", "/api/v1/sensor-vorlagen/anwenden", in)
		expectStatus(t, "anwenden", r, 200)
		return r
	}
	apply("v_fw", map[string]any{"vorlage_id": "std-ping", "geraete": []string{dFW, dLZ}})
	apply("v_oa", map[string]any{"vorlage_id": "std-ping", "geraete": []string{dOA}})
	if a, b, c := takt(dFW, "Ping mit Verlust"), takt(dLZ, "Ping mit Verlust"), takt(dOA, "Ping mit Verlust"); a != 120 || b != 60 || c != 60 {
		t.Errorf("Takt Fertigung %d (erwartet 120), Lager Nord %d (60), Organisation %d (60)", a, b, c)
	}

	// Ändern wie eine eigene Vorlage; die Kennung bleibt
	ping["intervall_sekunden"], ping["werk_id"] = 180, "std-https"
	expectStatus(t, "ändern", as(t, "v_fw").do("PUT", "/api/v1/sensor-vorlagen/"+id, ping), 204)
	var werk string
	if err := owner.QueryRow(ctx, `SELECT builtin_id FROM openwacht.sensor_templates WHERE id = $1`, id).Scan(&werk); err != nil || werk != "std-ping" {
		t.Errorf("Kennung nach dem Ändern: %q %v", werk, err)
	}

	// Satz: angepasste Fassung mit einem Sensor statt vieler
	sets := "/api/v1/mandanten/" + ids["Fertigung"] + "/sensor-vorlagensaetze"
	body := setBody("Swyx", setItem("VA Dienst", "tcp", `{"host":"{adresse}","port":5060}`, 300))
	body["werk_id"] = "satz-gibt-es-nicht"
	expectStatus(t, "Satz unbekannt", as(t, "v_fw").do("POST", sets, body), 400)
	body["werk_id"] = "satz-swyx"
	r = as(t, "v_fw").do("POST", sets, body)
	expectStatus(t, "Satz anpassen", r, 201)
	setID, _ := r.body["id"].(string)
	body["name"] = "Swyx zwei"
	expectStatus(t, "zweite Satzfassung", as(t, "v_fw").do("POST", sets, body), 409)
	res := apply("v_fw", map[string]any{"satz_id": "satz-swyx", "geraete": []string{dFW}})
	if n, _ := res.body["angelegt"].(float64); n != 1 {
		t.Errorf("Satz angewandt: %v, erwartet 1 Sensor (%s)", res.body["angelegt"], res.raw[:min(len(res.raw), 300)])
	}
	if takt(dFW, "VA Dienst") != 300 {
		t.Errorf("Sensor der Satzfassung fehlt")
	}

	// Zurücksetzen = löschen: danach gilt wieder der Auslieferungszustand
	expectStatus(t, "Geschwister löscht", as(t, "v_oa").do("DELETE", "/api/v1/sensor-vorlagen/"+id, nil), 404)
	expectStatus(t, "zurücksetzen", as(t, "v_fw").do("DELETE", "/api/v1/sensor-vorlagen/"+id, nil), 204)
	expectStatus(t, "Satz zurücksetzen", as(t, "v_fw").do("DELETE", "/api/v1/sensor-vorlagensaetze/"+setID, nil), 204)
	owner.Exec(ctx, `DELETE FROM openwacht.checks WHERE device_id = $1`, dFW)
	apply("v_fw", map[string]any{"vorlage_id": "std-ping", "geraete": []string{dFW}})
	if n := takt(dFW, "Ping mit Verlust"); n != 60 {
		t.Errorf("nach dem Zurücksetzen: Takt %d, erwartet 60", n)
	}
}

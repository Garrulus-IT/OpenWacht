// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"context"
	"testing"
)

// TestGeraetAdresseZiehtMit (1.0.22): Die Adresse gehört zum Gerät. Eine
// Abfrage schreibt ihre Adresse ins Gerät; ändert ein Admin die Adresse am
// Gerät, ziehen Abfrage (mit lesbaren Zugangsdaten) und Sensoren mit gleicher
// Adresse mit. Ein Operator darf die Adresse eines Geräts mit Abfrage nicht
// ändern.
func TestGeraetAdresseZiehtMit(t *testing.T) {
	verwaltungSetup(t)
	ctx := context.Background()
	kontoMitRollen(t, "adr_op", "Fertigung", map[string]string{"Fertigung": "operator"}, false, false)
	r := newDevice(t, "v_fw", "Fertigung", "Adresse Switch", "alt.lan")
	expectStatus(t, "Gerät", r, 201)
	dev := r.body["id"].(string)
	address := func() string {
		var a *string
		owner.QueryRow(ctx, `SELECT address FROM openwacht.devices WHERE id = $1`, dev).Scan(&a)
		if a == nil {
			return ""
		}
		return *a
	}

	// Abfrage unter anderer Adresse: Das Gerät übernimmt sie.
	r = as(t, "v_fw").do("PUT", "/api/v1/geraete/"+dev+"/snmp", snmpBody("switch.lan", nil))
	expectStatus(t, "SNMP", r, 201)
	src := r.body["id"].(string)
	t.Cleanup(func() {
		owner.Exec(ctx, `DELETE FROM openwacht.checks WHERE device_id = $1`, dev)
		owner.Exec(ctx, `DELETE FROM openwacht.snmp_sources WHERE id = $1`, src)
	})
	if a := address(); a != "switch.lan" {
		t.Fatalf("Adresse nach Anlegen der Abfrage: %q", a)
	}
	// Sensoren: einer mit der Adresse, einer mit anderem Ziel
	for name, host := range map[string]string{"Ping": "switch.lan", "Ping Uplink": "uplink.lan"} {
		if _, err := owner.Exec(ctx, `INSERT INTO openwacht.checks (device_id, name, kind, target, interval_s)
			VALUES ($1, $2, 'ping', jsonb_build_object('host', $3::text), 60)`, dev, name, host); err != nil {
			t.Fatal(err)
		}
	}

	upd := map[string]any{"name": "Adresse Switch", "adresse": "switch-neu.lan"}
	expectStatus(t, "Operator ändert Adresse", as(t, "adr_op").do("PUT", "/api/v1/geraete/"+dev, upd), 403)
	expectStatus(t, "Operator ändert nur den Namen", as(t, "adr_op").do("PUT", "/api/v1/geraete/"+dev,
		map[string]any{"name": "Adresse Switch 2", "adresse": "switch.lan"}), 204)
	expectStatus(t, "Leeren", as(t, "v_fw").do("PUT", "/api/v1/geraete/"+dev, map[string]any{"name": "Adresse Switch"}), 400)
	expectStatus(t, "Admin ändert Adresse", as(t, "v_fw").do("PUT", "/api/v1/geraete/"+dev, upd), 204)

	var host, tenant, version string
	var port int
	var enc []byte
	if err := owner.QueryRow(ctx, `SELECT host, tenant_id::text, port, version, secret_enc FROM openwacht.snmp_sources WHERE id = $1`, src).
		Scan(&host, &tenant, &port, &version, &enc); err != nil {
		t.Fatal(err)
	}
	if host != "switch-neu.lan" || address() != "switch-neu.lan" {
		t.Errorf("Abfrage %q, Gerät %q, erwartet switch-neu.lan", host, address())
	}
	if enc == nil {
		t.Fatal("Zugangsdaten verloren")
	}
	if sec, err := vServer.openSNMP(src, tenant, host, port, version, enc); err != nil || sec.Community != testCommunity {
		t.Errorf("Zugangsdaten nach dem Umzug: %+v %v", sec, err)
	}
	rows, _ := owner.Query(ctx, `SELECT name, target->>'host' FROM openwacht.checks WHERE device_id = $1`, dev)
	got := map[string]string{}
	for rows.Next() {
		var n, h string
		rows.Scan(&n, &h)
		got[n] = h
	}
	rows.Close()
	if got["Ping"] != "switch-neu.lan" || got["Ping Uplink"] != "uplink.lan" {
		t.Errorf("Sensoren: %v", got)
	}
	var n int
	owner.QueryRow(ctx, `SELECT count(*) FROM openwacht.audit_log WHERE action = 'geraet.geaendert'
		AND details->>'id' = $1 AND details->'mitgezogen'->>'abfragen' = '1' AND details->'mitgezogen'->>'sensoren' = '1'`, dev).Scan(&n)
	if n != 1 {
		t.Errorf("Audit mit „mitgezogen“: %d", n)
	}
}

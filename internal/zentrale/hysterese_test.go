// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"context"
	"strings"
	"testing"
)

// 1.0.16: Hysterese und Flatter-Schutz entscheidet check_record.
func TestHystereseUndFlattern(t *testing.T) {
	verwaltungSetup(t)
	ctx := context.Background()
	r := newDevice(t, "v_fw", "Fertigung", "HY Switch", "")
	expectStatus(t, "Gerät", r, 201)
	allowLoopbackSNMP(t)
	expectStatus(t, "SNMP", as(t, "v_fw").do("PUT", "/api/v1/geraete/"+r.body["id"].(string)+"/snmp", map[string]any{"version": "2c",
		"adresse": "127.0.0.1", "community": testCommunity}), 201)
	neu := func(name, target string) (string, int) {
		var id string
		var rev int
		if err := owner.QueryRow(ctx, `INSERT INTO openwacht.checks (device_id, name, kind, target, interval_s)
			VALUES ($1, $2, 'snmp_oid', $3::jsonb, 60) RETURNING id::text, revision`, r.body["id"], name, target).Scan(&id, &rev); err != nil {
			t.Fatal(err)
		}
		return id, rev
	}
	melde := func(id string, rev int, status, metric string) (string, string) {
		t.Helper()
		var ok bool
		if err := pool.QueryRow(ctx, `SELECT openwacht.check_record($1, $2, $3, 'roh', $4, NULL)`, id, rev, status, metric).Scan(&ok); err != nil || !ok {
			t.Fatal(ok, err)
		}
		var st, msg string
		owner.QueryRow(ctx, `SELECT status, message FROM openwacht.checks WHERE id = $1`, id).Scan(&st, &msg)
		return st, msg
	}

	// Hysterese 3: kritisch über 70, Warnung über 60
	id, rev := neu("HY Temperatur", `{"oid":"1.3.6.1.4.1.9.1.0","warnung_ueber":60,"kritisch_ueber":70,"hysterese":3}`)
	for i, tc := range []struct{ roh, metric, will string }{
		{"ok", "50 °C", "ok"},
		{"crit", "72 °C", "crit"},
		{"warn", "68 °C", "crit"}, // noch innerhalb 70 - 3
		{"warn", "66 °C", "warn"},
		{"ok", "58 °C", "warn"}, // innerhalb 60 - 3
		{"ok", "56 °C", "ok"},
	} {
		if st, msg := melde(id, rev, tc.roh, tc.metric); st != tc.will {
			t.Errorf("%d (%s %s): %s %q, erwartet %s", i, tc.roh, tc.metric, st, msg, tc.will)
		}
	}

	// Flattern: nach vier Wechseln in 30 Minuten erst nach drei OK in Folge wieder OK
	id, rev = neu("HY Port", `{"oid":"1.3.6.1.4.1.9.2.0"}`)
	for _, s := range []string{"ok", "crit", "ok", "crit", "ok", "crit"} {
		melde(id, rev, s, "")
	}
	st, msg := melde(id, rev, "ok", "")
	if st != "crit" || !strings.Contains(msg, "Flattert") {
		t.Errorf("flatternd, 1. OK: %s %q", st, msg)
	}
	melde(id, rev, "ok", "")
	if st, msg = melde(id, rev, "ok", ""); st != "ok" {
		t.Errorf("3. OK: %s %q", st, msg)
	}
	// Der Verlauf speichert die Ergebnisse, wie sie kamen.
	var roh int
	owner.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status = 'ok') FROM openwacht.metrics_check_raw WHERE check_id = $1`, id).Scan(&roh)
	if roh != 6 {
		t.Errorf("Verlauf: %d OK", roh)
	}
}

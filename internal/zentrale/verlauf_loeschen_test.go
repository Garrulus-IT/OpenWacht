// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"context"
	"testing"
	"time"
)

// TestGeraetLoeschenVerlaufImHintergrund (1.0.22): Ein Gerät mit großem
// Verlauf ist sofort weg; der Verlauf fällt danach in Portionen, die
// Warteschlange leert sich erst nach der Nachfrist.
func TestGeraetLoeschenVerlaufImHintergrund(t *testing.T) {
	verwaltungSetup(t)
	ctx := context.Background()
	dev, _, src := fullDevice(t, "Fertigung", "GL Verlauf")
	var check string
	if err := owner.QueryRow(ctx, `SELECT id::text FROM openwacht.checks WHERE device_id = $1`, dev).Scan(&check); err != nil {
		t.Fatal(err)
	}
	// 300 000 Zeilen Verlauf (ein Jahr 5-Minuten-Werte sind gut 100 000)
	const rows = 100000
	if _, err := owner.Exec(ctx, `INSERT INTO openwacht.metrics_check_5m (tenant_id, check_id, bucket, n, n_ok, worst, ms_n)
		SELECT $1, $2, date_trunc('hour', now()) - i * interval '5 minutes', 1, 1, 'ok', 0 FROM generate_series(1, $3) i`,
		ids["Fertigung"], check, rows); err != nil {
		t.Fatal(err)
	}
	if _, err := owner.Exec(ctx, `INSERT INTO openwacht.check_transitions (tenant_id, check_id, ts, new_status)
		SELECT $1, $2, now() - i * interval '1 minute', 'ok' FROM generate_series(1, $3) i`, ids["Fertigung"], check, rows); err != nil {
		t.Fatal(err)
	}
	if _, err := owner.Exec(ctx, `INSERT INTO openwacht.metrics_snmp_5m (tenant_id, snmp_id, bucket, series, n, avg, min, max)
		SELECT $1, $2, date_trunc('hour', now()) - i * interval '5 minutes', 'cpu', 1, 1, 1, 1 FROM generate_series(1, $3) i`,
		ids["Fertigung"], src, rows); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		owner.Exec(ctx, `DELETE FROM openwacht.metrics_check_5m WHERE check_id = $1`, check)
		owner.Exec(ctx, `DELETE FROM openwacht.check_transitions WHERE check_id = $1`, check)
		owner.Exec(ctx, `DELETE FROM openwacht.metrics_snmp_5m WHERE snmp_id = $1`, src)
		owner.Exec(ctx, `DELETE FROM openwacht.history_purge WHERE id IN ($1, $2)`, check, src)
	})
	left := func() int {
		var n int
		owner.QueryRow(ctx, `SELECT (SELECT count(*) FROM openwacht.metrics_check_5m WHERE check_id = $1)
			+ (SELECT count(*) FROM openwacht.check_transitions WHERE check_id = $1)
			+ (SELECT count(*) FROM openwacht.metrics_snmp_5m WHERE snmp_id = $2)`, check, src).Scan(&n)
		return n
	}

	start := time.Now()
	expectStatus(t, "Löschen", as(t, "v_fw").do("DELETE", "/api/v1/geraete/"+dev, map[string]any{"bestaetigung": "GL Verlauf"}), 204)
	took := time.Since(start)
	if took > 3*time.Second {
		t.Errorf("Löschen dauerte %v, erwartet sofort", took)
	}
	var gone bool
	owner.QueryRow(ctx, `SELECT NOT EXISTS (SELECT 1 FROM openwacht.devices WHERE id = $1)
		AND NOT EXISTS (SELECT 1 FROM openwacht.checks WHERE id = $2)`, dev, check).Scan(&gone)
	if !gone {
		t.Fatal("Gerät oder Sensor nach dem Löschen noch da")
	}
	if n := left(); n != 3*rows {
		t.Errorf("Verlauf direkt nach dem Löschen: %d Zeilen, erwartet %d (fällt im Hintergrund)", n, 3*rows)
	}
	var queued int
	owner.QueryRow(ctx, `SELECT count(*) FROM openwacht.history_purge WHERE id IN ($1, $2)`, check, src).Scan(&queued)
	if queued != 2 {
		t.Fatalf("Warteschlange: %d, erwartet Sensor und Abfrage", queued)
	}

	// Viele ältere, leere Einträge in der Nachfrist dürfen den neuen nicht
	// verdrängen (je Schritt nur 50 Einträge).
	if _, err := owner.Exec(ctx, `INSERT INTO openwacht.history_purge (kind, id, queued_at)
		SELECT 'check', gen_random_uuid(), now() - interval '1 hour' FROM generate_series(1, 120)`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		owner.Exec(ctx, `DELETE FROM openwacht.history_purge WHERE queued_at = (SELECT min(queued_at) FROM openwacht.history_purge)
			OR queued_at < now() - interval '50 minutes'`)
	})
	n, err := vServer.PurgeHistory(ctx, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if n < 3*rows || left() != 0 {
		t.Errorf("Hintergrund: %d gelöscht, %d übrig", n, left())
	}
	// Nachfrist: Einträge bleiben, bis sie alt genug sind.
	owner.QueryRow(ctx, `SELECT count(*) FROM openwacht.history_purge WHERE id IN ($1, $2)`, check, src).Scan(&queued)
	if queued != 2 {
		t.Errorf("Warteschlange nach dem Löschen: %d, erwartet 2 (Nachfrist)", queued)
	}
	owner.Exec(ctx, `UPDATE openwacht.history_purge SET queued_at = now() - interval '4 hours', checked_at = NULL WHERE id IN ($1, $2)`, check, src)
	if _, err := vServer.PurgeHistory(ctx, time.Minute); err != nil {
		t.Fatal(err)
	}
	owner.QueryRow(ctx, `SELECT count(*) FROM openwacht.history_purge WHERE id IN ($1, $2)`, check, src).Scan(&queued)
	if queued != 0 {
		t.Errorf("Warteschlange nach der Nachfrist: %d", queued)
	}
}

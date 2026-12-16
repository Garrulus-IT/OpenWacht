// SPDX-License-Identifier: AGPL-3.0-only

//go:build leistung

package zentrale

// Leistungsprobe (1.0.22): 250 Geräte mit 2400 Sensoren (Meldung des
// Betreibers: „wird langsam“). Läuft nur mit dem Build-Tag „leistung“ gegen
// die Test-Datenbank und misst die Listen der Oberfläche und einen
// Alarmdurchlauf:
//
//	OPENWACHT_TEST_DSN=… go test -tags leistung -run TestLeistung -v ./internal/zentrale

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"runtime/pprof"
	"sort"
	"testing"
	"time"

	"github.com/garrulus-it/openwacht/internal/snmp"
)

func TestLeistung(t *testing.T) {
	verwaltungSetup(t)
	ctx := context.Background()
	// 250 Switches mit SNMP (52 Ports, 6 überwacht, CPU, Speicher) und je 3
	// Sensoren der Zentrale: so kommt die Oberfläche auf gut 2400 Sensoren.
	const devices, checksPerDevice, snmpDevices = 250, 3, 250
	var tenant string
	if err := owner.QueryRow(ctx, `INSERT INTO openwacht.tenants (parent_id, name) VALUES ($1, 'Leistung') RETURNING id::text`,
		ids["IT"]).Scan(&tenant); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if os.Getenv("LT_BEHALTEN") != "" {
			return
		}
		for _, q := range []string{
			`DELETE FROM openwacht.alarms WHERE tenant_id = $1`,
			`DELETE FROM openwacht.metrics_check_raw WHERE tenant_id = $1`,
			`DELETE FROM openwacht.metrics_check_5m WHERE tenant_id = $1`,
			`DELETE FROM openwacht.metrics_snmp_raw WHERE tenant_id = $1`,
			`DELETE FROM openwacht.check_transitions WHERE tenant_id = $1`,
			`DELETE FROM openwacht.checks WHERE tenant_id = $1`,
			`DELETE FROM openwacht.snmp_sources WHERE tenant_id = $1`,
			`DELETE FROM openwacht.devices WHERE tenant_id = $1`,
			`DELETE FROM openwacht.device_groups WHERE tenant_id = $1 AND parent_id IS NOT NULL`,
			`DELETE FROM openwacht.device_groups WHERE tenant_id = $1`,
			`DELETE FROM openwacht.tenants WHERE id = $1`,
		} {
			owner.Exec(ctx, q, tenant)
		}
	})
	if err := vServer.MaintainMetrics(ctx); err != nil {
		t.Fatal(err)
	}
	seed := []string{
		`INSERT INTO openwacht.device_groups (tenant_id, name) SELECT $1, 'Standort ' || i FROM generate_series(1, 10) i`,
		`INSERT INTO openwacht.devices (tenant_id, name, address, group_id)
		 SELECT $1, 'gerät-' || lpad(i::text, 3, '0'), '10.0.' || (i / 250) || '.' || (i % 250 + 1),
		        (SELECT g.id FROM openwacht.device_groups g WHERE g.tenant_id = $1 ORDER BY g.name OFFSET (i % 10) LIMIT 1)
		   FROM generate_series(1, ` + fmt.Sprint(devices) + `) i`,
		`INSERT INTO openwacht.checks (device_id, name, kind, target, interval_s, status, message, fails, last_run)
		 SELECT d.id, 'Sensor ' || k, CASE WHEN k % 3 = 0 THEN 'tcp' ELSE 'ping' END,
		        CASE WHEN k % 3 = 0 THEN jsonb_build_object('host', d.address, 'port', 443 + k) ELSE jsonb_build_object('host', d.address) END,
		        300, CASE WHEN random() < 0.03 THEN 'crit' WHEN random() < 0.05 THEN 'warn' ELSE 'ok' END, 'Test', 0, now()
		   FROM openwacht.devices d CROSS JOIN generate_series(1, ` + fmt.Sprint(checksPerDevice) + `) k WHERE d.tenant_id = $1`,
		`INSERT INTO openwacht.snmp_sources (id, tenant_id, device_id, version, host)
		 SELECT gen_random_uuid(), $1, d.id, '2c', d.address FROM openwacht.devices d WHERE d.tenant_id = $1
		  ORDER BY d.name LIMIT ` + fmt.Sprint(snmpDevices),
		// 24 Std. Rohdaten im 5-Minuten-Takt
		`INSERT INTO openwacht.metrics_check_raw (tenant_id, check_id, ts, status, ms)
		 SELECT $1, c.id, now() - i * interval '5 minutes', 'ok', 1 + random() * 20
		   FROM openwacht.checks c CROSS JOIN generate_series(0, 287) i WHERE c.tenant_id = $1`,
		`INSERT INTO openwacht.alarms (tenant_id, check_id, subject, name, status, worst, message, started_at, changed_at, ended_at)
		 SELECT $1, c.id, 'check', 'x', 'crit', 'crit', 'Test', now() - i * interval '1 hour', now() - i * interval '1 hour',
		        now() - i * interval '1 hour' + interval '5 minutes'
		   FROM openwacht.checks c CROSS JOIN generate_series(1, 3) i WHERE c.tenant_id = $1`,
	}
	start := time.Now()
	for _, q := range seed {
		if _, err := owner.Exec(ctx, q, tenant); err != nil {
			t.Fatalf("%v\n%s", err, q)
		}
	}
	// Schnappschuss wie von einem 48-Port-Switch
	snap := snmp.Snapshot{CollectedAt: time.Now(), System: snmp.System{Name: "switch", Descr: "Test-Switch", UptimeS: 864000},
		CPU: &snmp.CPU{Percent: 12}, Memory: &snmp.Memory{TotalBytes: 1 << 30, AvailableBytes: 1 << 29}}
	for i := 1; i <= 52; i++ {
		in, out := float64(i*1000), float64(i*2000)
		snap.Interfaces = append(snap.Interfaces, snmp.Interface{Index: i, Name: fmt.Sprintf("Port %d", i), Type: 6,
			SpeedBps: 1e9, AdminUp: true, Oper: "up", InOctets: uint64(i) << 20, OutOctets: uint64(i) << 21, HC: true,
			InBps: &in, OutBps: &out})
	}
	raw, _ := json.Marshal(snap)
	t.Logf("Schnappschuss: %d KB je Gerät", len(raw)/1024)
	if _, err := owner.Exec(ctx, `UPDATE openwacht.snmp_sources SET snapshot = $2, last_ok = now(), last_try = now(),
		watched = ARRAY['Port 1', 'Port 2', 'Port 3', 'Port 4', 'Port 49', 'Port 50'] WHERE tenant_id = $1`, tenant, raw); err != nil {
		t.Fatal(err)
	}
	if _, err := owner.Exec(ctx, `INSERT INTO openwacht.metrics_snmp_raw (tenant_id, snmp_id, ts, series, value)
		SELECT $1, s.id, now() - i * interval '5 minutes', x, random() * 100
		  FROM openwacht.snmp_sources s CROSS JOIN generate_series(0, 287) i
		  CROSS JOIN unnest(ARRAY['cpu', 'speicher', 'if_ein:Port 1', 'if_aus:Port 1', 'if_ein:Port 49', 'if_aus:Port 49']) x
		 WHERE s.tenant_id = $1`, tenant); err != nil {
		t.Fatal(err)
	}
	owner.Exec(ctx, `ANALYZE`)
	var nChecks int
	owner.QueryRow(ctx, `SELECT count(*) FROM openwacht.checks WHERE tenant_id = $1`, tenant).Scan(&nChecks)
	t.Logf("Daten: %d Geräte, %d Sensoren, %d SNMP-Abfragen in %v", devices, nChecks, snmpDevices, time.Since(start).Round(time.Second))

	paths := []string{
		"/api/v1/geraete", "/api/v1/checks", "/api/v1/sensoren", "/api/v1/agents", "/api/v1/snmp",
		"/api/v1/alarme", "/api/v1/gruppen", "/api/v1/hinweise", "/api/v1/dashboard/kennzahlen",
		"/api/v1/prognose/platten", "/api/v1/alarm-kanaele",
	}
	c := as(t, "v_it")
	for _, p := range paths {
		var times []time.Duration
		var size int
		var raw string
		for range 5 {
			s := time.Now()
			r := c.do("GET", p, nil)
			times = append(times, time.Since(s))
			if r.status != 200 {
				t.Errorf("%s: %d", p, r.status)
			}
			size, raw = len(r.raw), r.raw
		}
		sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
		var zb bytes.Buffer
		zw, _ := gzip.NewWriterLevel(&zb, gzip.BestSpeed)
		zw.Write([]byte(raw))
		zw.Close()
		t.Logf("%-32s median %7.1f ms  max %7.1f ms  %6d KB  gzip %5d KB", p, ms(times[2]), ms(times[4]), size/1024, zb.Len()/1024)
	}
	if f := os.Getenv("LT_PROFIL"); f != "" {
		out, _ := os.Create(f)
		pprof.StartCPUProfile(out)
		for range 20 {
			c.do("GET", "/api/v1/sensoren", nil)
			c.do("GET", "/api/v1/snmp", nil)
			c.do("GET", "/api/v1/checks", nil)
		}
		pprof.StopCPUProfile()
		out.Close()
	}
	// Sparklines: die Geräteliste fragt sie je sichtbarem Gerät
	var devIDs []string
	rows, _ := owner.Query(ctx, `SELECT id::text FROM openwacht.devices WHERE tenant_id = $1 ORDER BY name LIMIT 50`, tenant)
	for rows.Next() {
		var id string
		rows.Scan(&id)
		devIDs = append(devIDs, id)
	}
	rows.Close()
	s0 := time.Now()
	for _, id := range devIDs {
		if r := c.do("GET", "/api/v1/geraete/"+id+"/sparklines", nil); r.status != 200 {
			t.Errorf("Sparklines: %d", r.status)
		}
	}
	t.Logf("Sparklines für 50 Geräte nacheinander: %7.1f ms", ms(time.Since(s0)))
	for range 3 {
		s := time.Now()
		if _, err := vServer.alertRoundN(ctx); err != nil {
			t.Fatal(err)
		}
		t.Logf("Alarmdurchlauf %7.1f ms", ms(time.Since(s)))
	}
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

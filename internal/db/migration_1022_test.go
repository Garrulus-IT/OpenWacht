// SPDX-License-Identifier: AGPL-3.0-only

package db

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/garrulus-it/openwacht/internal/dbtest"
)

// TestMigration1022: 0084 stellt unveränderte Standardregeln für
// coldStart/warmStart auf „ignore“ und lässt angepasste Regeln in Ruhe; 0085
// gleicht die Adresse des Geräts an die seiner Abfrage an.
func TestMigration1022(t *testing.T) {
	ctx := context.Background()
	tdb, err := dbtest.New(ctx)
	if errors.Is(err, dbtest.ErrSkip) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer tdb.Close()
	owner, err := pgx.ConnectConfig(ctx, tdb.OwnerCfg)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close(ctx)

	migs, err := Migrations()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := owner.Exec(ctx, `CREATE SCHEMA openwacht; CREATE TABLE openwacht.schema_migrations (version integer PRIMARY KEY, name text NOT NULL,
		checksum bytea NOT NULL, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		t.Fatal(err)
	}
	apply := func(from, to int) {
		t.Helper()
		for _, m := range migs {
			if m.Version < from || m.Version > to {
				continue
			}
			if _, err := owner.Exec(ctx, m.SQL); err != nil {
				t.Fatalf("%s: %v", m.Name, err)
			}
		}
	}
	apply(1, 83)

	var tenant string
	if err := owner.QueryRow(ctx, `INSERT INTO openwacht.tenants (name) VALUES ('Neustart') RETURNING id::text`).Scan(&tenant); err != nil {
		t.Fatal(err)
	}
	rule := func(name, oid, action string, pos int) {
		t.Helper()
		if _, err := owner.Exec(ctx, `INSERT INTO openwacht.snmp_trap_rules (id, tenant_id, position, name, trap_oid, action, duration_min)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, 60)`, tenant, pos, name, oid, action); err != nil {
			t.Fatal(err)
		}
	}
	rule("Neustart (coldStart)", "1.3.6.1.6.3.1.1.5.1", "warn", 10)
	rule("Neustart (warmStart)", "1.3.6.1.6.3.1.1.5.2", "warn", 20)
	rule("Neustart Core", "1.3.6.1.6.3.1.1.5.1", "crit", 30) // eigene Regel
	// für 0085: Gerät mit Vorschlag „alt.lan“, abgefragt unter 10.1.1.1
	var dev, bare string
	if err := owner.QueryRow(ctx, `INSERT INTO openwacht.devices (tenant_id, name, address) VALUES ($1, 'mit Abfrage', 'alt.lan')
		RETURNING id::text`, tenant).Scan(&dev); err != nil {
		t.Fatal(err)
	}
	owner.QueryRow(ctx, `INSERT INTO openwacht.devices (tenant_id, name, address) VALUES ($1, 'ohne', 'bleibt.lan') RETURNING id::text`, tenant).Scan(&bare)
	if _, err := owner.Exec(ctx, `INSERT INTO openwacht.snmp_sources (id, tenant_id, device_id, version, host) VALUES (gen_random_uuid(), $1, $2, '2c', '10.1.1.1')`,
		tenant, dev); err != nil {
		t.Fatal(err)
	}
	apply(84, 85)
	addr := func(id string) string {
		var a string
		owner.QueryRow(ctx, `SELECT coalesce(address, '') FROM openwacht.devices WHERE id = $1`, id).Scan(&a)
		return a
	}
	if addr(dev) != "10.1.1.1" || addr(bare) != "bleibt.lan" {
		t.Errorf("0085: Adressen %q / %q", addr(dev), addr(bare))
	}
	// Trigger: neue Adresse der Abfrage → Gerät
	owner.Exec(ctx, `UPDATE openwacht.snmp_sources SET host = '10.1.1.2' WHERE device_id = $1`, dev)
	if addr(dev) != "10.1.1.2" {
		t.Errorf("Trigger: %q", addr(dev))
	}

	rows, err := owner.Query(ctx, `SELECT name || '=' || action FROM openwacht.snmp_trap_rules WHERE tenant_id = $1 ORDER BY position`, tenant)
	if err != nil {
		t.Fatal(err)
	}
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Neustart (coldStart)=ignore", "Neustart (warmStart)=ignore", "Neustart Core=crit"}
	for i := range want {
		if i >= len(got) || got[i] != want[i] {
			t.Fatalf("Regeln nach 0084: %v, erwartet %v", got, want)
		}
	}
}

// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"context"
	"strings"
	"testing"
)

// Agent-Liste als CSV (1.0.17): Spalten, Semikolon, BOM, keine Formeln und
// nur die Agents, die der Benutzer sehen darf.
func TestAgentListeCSV(t *testing.T) {
	verwaltungSetup(t)
	ctx := context.Background()
	agent := func(tenant, host, snap string) string {
		id, _ := newUUID()
		if _, err := owner.Exec(ctx, `INSERT INTO openwacht.agents (id, tenant_id, hostname, cert_serial, cert_not_after, last_seen, last_addr, snapshot)
			VALUES ($1, $2, $3, 'csv', now() + interval '30 days', now(), '10.20.0.7', $4::jsonb)`, id, ids[tenant], host, snap); err != nil {
			t.Fatal(err)
		}
		return id
	}
	a1 := agent("Fertigung", "csv-srv01", `{"os":"Windows Server 2022","agent":"1.0.16"}`)
	a2 := agent("Fertigung", "=csv-formel", `{"os":"Debian GNU/Linux 13 (trixie)","agent":"1.0.15"}`)
	a3 := agent("Lager Nord", "csv-lager", `{"os":"Windows 11","agent":"1.0.16"}`)
	t.Cleanup(func() { owner.Exec(ctx, `DELETE FROM openwacht.agents WHERE id = ANY($1)`, []string{a1, a2, a3}) })

	r := as(t, "v_fw").do("GET", "/api/v1/agents/csv?mandant="+ids["Fertigung"], nil)
	expectStatus(t, "CSV", r, 200)
	if ct := r.header.Get("Content-Type"); !strings.HasPrefix(ct, "text/csv") {
		t.Errorf("Content-Type %q", ct)
	}
	if !strings.Contains(r.header.Get("Content-Disposition"), `filename="OpenWacht-Agents-`) {
		t.Errorf("Content-Disposition %q", r.header.Get("Content-Disposition"))
	}
	if !strings.HasPrefix(r.raw, "\uFEFFRechner;Mandant;Betriebssystem;Version;Adresse;Zuletzt gemeldet;Gesperrt") {
		t.Errorf("Kopf: %q", strings.SplitN(r.raw, "\n", 2)[0])
	}
	if !strings.Contains(r.raw, "csv-srv01;Fertigung;Windows Server 2022;1.0.16;10.20.0.7;") {
		t.Errorf("Zeile fehlt:\n%s", r.raw)
	}
	if !strings.Contains(r.raw, "'=csv-formel;") || strings.Contains(r.raw, "\n=csv-formel") {
		t.Errorf("Formel nicht entschärft:\n%s", r.raw)
	}
	if strings.Contains(r.raw, "csv-lager") {
		t.Error("Filter auf den Mandanten greift nicht")
	}
	// Leser im Untermandanten sieht nur seine Agents
	r = as(t, "v_lz").do("GET", "/api/v1/agents/csv", nil)
	expectStatus(t, "CSV Leser", r, 200)
	if !strings.Contains(r.raw, "csv-lager") || strings.Contains(r.raw, "csv-srv01") {
		t.Errorf("Sichtbarkeit:\n%s", r.raw)
	}
	expectStatus(t, "ungültiger Filter", as(t, "v_fw").do("GET", "/api/v1/agents/csv?mandant=x", nil), 400)
}

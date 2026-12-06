// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/garrulus-it/openwacht/internal/agent"
	"github.com/garrulus-it/openwacht/internal/agentproto"
	"github.com/garrulus-it/openwacht/internal/snmp/snmptest"
)

// warteAuslesen fragt nach, bis der Auftrag fertig ist, und liefert die Datei.
func warteAuslesen(t *testing.T, dev, auftrag string, bis time.Duration) (map[string]any, string) {
	t.Helper()
	ende := time.Now().Add(bis)
	for time.Now().Before(ende) {
		r := as(t, "v_fw").do("GET", "/api/v1/geraete/"+dev+"/snmp/auslesen/"+auftrag, nil)
		expectStatus(t, "Stand", r, 200)
		if r.body["fertig"] == true {
			if r.body["fehler"] != nil {
				return r.body, ""
			}
			d := as(t, "v_fw").do("GET", "/api/v1/geraete/"+dev+"/snmp/auslesen/"+auftrag+"/datei", nil)
			expectStatus(t, "Datei", d, 200)
			return r.body, d.raw
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("Auslesen nicht fertig")
	return nil, ""
}

func lancomFake(t *testing.T) *snmptest.Agent {
	return snmptest.New(t, testCommunity,
		snmptest.Str("1.3.6.1.4.1.2356.14.1.1.1.17.0", "0RPM"),
		snmptest.Str("1.3.6.1.4.1.2356.14.1.1.1.22.0", "54 C"),
		snmptest.Num("1.3.6.1.4.1.2356.100.1.1.3.1.6.1.1", 4800))
}

func TestSNMPAuslesenDirekt(t *testing.T) {
	verwaltungSetup(t)
	allowLoopbackSNMP(t)
	device := lancomFake(t)
	r := newDevice(t, "v_fw", "Fertigung", "AL Switch", "")
	expectStatus(t, "Gerät", r, 201)
	dev := r.body["id"].(string)
	expectStatus(t, "ohne SNMP", as(t, "v_fw").do("POST", "/api/v1/geraete/"+dev+"/snmp/auslesen", map[string]any{}), 404)
	expectStatus(t, "SNMP", as(t, "v_fw").do("PUT", "/api/v1/geraete/"+dev+"/snmp", map[string]any{"version": "2c",
		"adresse": "127.0.0.1", "port": int(device.Port()), "community": testCommunity}), 201)
	expectStatus(t, "Teilbaum", as(t, "v_fw").do("POST", "/api/v1/geraete/"+dev+"/snmp/auslesen", map[string]any{"basis": "1.3"}), 400)
	// Operatoren und Leser dürfen nicht; ein fremdes Ergebnis sieht niemand.
	expectStatus(t, "Operator", as(t, "v_lz").do("POST", "/api/v1/geraete/"+dev+"/snmp/auslesen", map[string]any{}), 404)

	r = as(t, "v_fw").do("POST", "/api/v1/geraete/"+dev+"/snmp/auslesen", map[string]any{"basis": ".1.3.6.1.4.1.2356"})
	expectStatus(t, "Auftrag", r, 202)
	auftrag := r.body["id"].(string)
	stand, datei := warteAuslesen(t, dev, auftrag, 10*time.Second)
	if stand["zeilen"] != 3.0 || !strings.Contains(datei, ".1.3.6.1.4.1.2356.14.1.1.1.17.0 = STRING: \"0RPM\"") ||
		!strings.Contains(datei, "# Gerät: AL Switch") || strings.Contains(datei, testCommunity) {
		t.Errorf("Stand %v, Datei:\n%s", stand, datei)
	}
	expectStatus(t, "andere Person", as(t, "v_it").do("GET", "/api/v1/geraete/"+dev+"/snmp/auslesen/"+auftrag, nil), 404)
	var n int
	owner.QueryRow(context.Background(), `SELECT count(*) FROM openwacht.audit_log WHERE action = 'snmp.ausgelesen'`).Scan(&n)
	if n == 0 {
		t.Error("kein Audit-Eintrag")
	}
}

func TestSNMPAuslesenSammler(t *testing.T) {
	verwaltungSetup(t)
	resetLimits(t)
	srv := agentServer(t)
	ctx := context.Background()
	device := lancomFake(t)
	dir := t.TempDir()
	tok, r := newAgentToken(t, "v_fw", "Fertigung", 1)
	expectStatus(t, "Token", r, 201)
	vServer.agent.limiter = newIPLimiter(vServer.cfg.AgentRegistrationsPerMinutePerIP, time.Minute)
	agentID, err := agent.Register(ctx, dir, srv.URL, tok, "al-sammler", false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		owner.Exec(ctx, `UPDATE openwacht.snmp_sources SET collector_id = NULL WHERE collector_id = $1`, agentID)
	})
	if _, err := agent.WriteCollectorConfig(dir, []string{"127.0.0.1/32"}); err != nil {
		t.Fatal(err)
	}
	runner, err := agent.NewRunner(dir, func() (agentproto.Snapshot, error) { return validSnapshot("al-sammler"), nil })
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := runner.Report(ctx); err != nil {
		t.Fatal(err)
	}
	r = newDevice(t, "v_fw", "Fertigung", "AL Sammler-Switch", "")
	dev := r.body["id"].(string)
	expectStatus(t, "SNMP", as(t, "v_fw").do("PUT", "/api/v1/geraete/"+dev+"/snmp", map[string]any{"version": "2c",
		"adresse": "127.0.0.1", "port": int(device.Port()), "community": testCommunity, "sammler": agentID}), 201)
	r = as(t, "v_fw").do("POST", "/api/v1/geraete/"+dev+"/snmp/auslesen", map[string]any{"basis": "1.3.6.1.4.1.2356.100"})
	expectStatus(t, "Auftrag", r, 202)
	if r.body["sammler"] != true {
		t.Fatalf("Antwort: %s", r.raw)
	}
	auftrag := r.body["id"].(string)

	vServer.collectorListLimit = perKeyLimit{every: time.Nanosecond}
	vServer.collectorResultLimit = perKeyLimit{every: time.Nanosecond}
	runCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	done := make(chan struct{})
	go func() { runner.Run(runCtx); close(done) }()
	stand, datei := warteAuslesen(t, dev, auftrag, 25*time.Second)
	cancel()
	<-done
	if stand["zeilen"] != 1.0 || !strings.Contains(datei, ".1.3.6.1.4.1.2356.100.1.1.3.1.6.1.1 = INTEGER: 4800") ||
		!strings.Contains(datei, "Gelesen vom Sammler") {
		t.Errorf("Stand %v, Datei:\n%s", stand, datei)
	}
}

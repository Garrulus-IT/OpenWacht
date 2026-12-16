// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"context"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/garrulus-it/openwacht/internal/auth"
	"github.com/garrulus-it/openwacht/internal/checks"
	"github.com/garrulus-it/openwacht/internal/snmp/snmptest"
)

func TestSucheBereich(t *testing.T) {
	g := checks.NewGuard([]netip.Prefix{netip.MustParsePrefix("10.64.0.0/16"), netip.MustParsePrefix("192.168.1.0/24")})
	for in, want := range map[string]string{
		"10.64.13.0/24": "10.64.13.0/24", "10.64.13.252": "10.64.13.252/32", " 10.64.13.7/24 ": "10.64.13.0/24",
		"10.64.0.0/16": "10.64.0.0/16", "192.168.1.0/24": "192.168.1.0/24",
	} {
		p, err := sucheBereich(in, g)
		if err != nil || p.String() != want {
			t.Errorf("%q: %v %v, erwartet %s", in, p, err, want)
		}
	}
	for _, in := range []string{"10.0.0.0/8", "10.65.0.0/24", "192.168.0.0/16", "fe80::/64", "x", "", "192.168.1.0/23"} {
		if _, err := sucheBereich(in, g); err == nil {
			t.Errorf("%q angenommen", in)
		}
	}
	if n := len(sucheAdressen(netip.MustParsePrefix("10.0.0.0/24"))); n != 254 {
		t.Errorf("/24: %d Adressen", n)
	}
	if n := len(sucheAdressen(netip.MustParsePrefix("10.0.0.0/31"))); n != 2 {
		t.Errorf("/31: %d Adressen", n)
	}
}

// Ende zu Ende: Suche über die API, SNMP-Gegenstelle auf 127.0.0.2, Rechte,
// bekannte Geräte fallen heraus, Audit.
func TestNetzsuche(t *testing.T) {
	if b, _ := os.ReadFile("/proc/sys/net/ipv4/ping_group_range"); strings.HasPrefix(string(b), "1\t0") {
		t.Log("Ping ohne Root gesperrt: Ping antwortet nicht, SNMP schon")
	}
	ctx := context.Background()
	// 127.0.0.2: Andere Tests legen Geräte mit 127.0.0.1 an.
	s, srv := settingsServer(t, Config{CheckNetworks: []netip.Prefix{netip.MustParsePrefix("127.0.0.2/32")}})
	agent := snmptest.NewOn(t, "127.0.0.2:0", testCommunity)
	old := sucheSNMPPort
	sucheSNMPPort = int(agent.Port())
	t.Cleanup(func() { sucheSNMPPort = old })

	// Profil mit der Community der Gegenstelle im Mandanten Fertigung
	profile, _ := newUUID()
	enc, err := auth.Seal(s.boxKey, []byte(`{"community":"`+testCommunity+`"}`), snmpProfileAAD(profile, ids["Fertigung"], "2c"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := owner.Exec(ctx, `INSERT INTO openwacht.snmp_profiles (id, tenant_id, name, version, secret_enc) VALUES ($1, $2, 'Suche', '2c', $3)`,
		profile, ids["Fertigung"], enc); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { owner.Exec(ctx, `DELETE FROM openwacht.snmp_profiles WHERE id = $1`, profile) })

	fw := loginOn(t, srv, "v_fw")
	lz := loginOn(t, srv, "v_lz")
	path := "/api/v1/mandanten/" + ids["Fertigung"] + "/netzsuche"
	expectStatus(t, "Leser", lz.do("POST", "/api/v1/mandanten/"+ids["Lager Nord"]+"/netzsuche", map[string]any{"bereich": "127.0.0.2"}), 403)
	expectStatus(t, "fremder Mandant", fw.do("POST", "/api/v1/mandanten/"+ids["Organisation"]+"/netzsuche", map[string]any{"bereich": "127.0.0.2"}), 403)
	expectStatus(t, "nicht freigegeben", fw.do("POST", path, map[string]any{"bereich": "10.0.0.0/24"}), 400)
	r := fw.do("POST", path, map[string]any{"bereich": "127.0.0.2", "profil": profile})
	expectStatus(t, "Suche", r, 202)
	job := r.body["auftrag"].(string)
	var st response
	for range 100 {
		st = fw.do("GET", "/api/v1/netzsuche/"+job, nil)
		if st.body["fertig"] == true {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if st.body["fertig"] != true {
		t.Fatalf("Suche nicht fertig: %s", st.raw)
	}
	funde := st.body["funde"].([]any)
	if len(funde) != 1 {
		t.Fatalf("Funde: %s", st.raw)
	}
	f := funde[0].(map[string]any)
	if f["adresse"] != "127.0.0.2" || f["snmp"] != true || f["snmp_name"] == "" || f["objekt_id"] == "" {
		t.Errorf("Fund: %v", f)
	}
	if b, _ := os.ReadFile("/proc/sys/net/ipv4/ping_group_range"); !strings.HasPrefix(string(b), "1\t0") && f["ping"] != true {
		t.Errorf("Ping erlaubt, aber keine Antwort: %v", f)
	}
	expectStatus(t, "fremde Person sieht die Suche nicht", lz.do("GET", "/api/v1/netzsuche/"+job, nil), 404)

	// Bekanntes Gerät fällt heraus.
	var dev string
	owner.QueryRow(ctx, `INSERT INTO openwacht.devices (tenant_id, name, address) VALUES ($1, 'schon da', '127.0.0.2') RETURNING id::text`,
		ids["Organisation"]).Scan(&dev)
	t.Cleanup(func() { owner.Exec(ctx, `DELETE FROM openwacht.devices WHERE id = $1`, dev) })
	// Organisation sieht v_fw nicht: bleibt in der Liste (keine fremden Geräte verraten)
	if st = fw.do("GET", "/api/v1/netzsuche/"+job, nil); len(st.body["funde"].([]any)) != 1 {
		t.Errorf("Gerät eines fremden Mandanten blendet aus: %s", st.raw)
	}
	owner.Exec(ctx, `UPDATE openwacht.devices SET address = NULL WHERE id = $1`, dev)
	var own string
	owner.QueryRow(ctx, `INSERT INTO openwacht.devices (tenant_id, name, address) VALUES ($1, 'eigenes', '127.0.0.2') RETURNING id::text`,
		ids["Fertigung"]).Scan(&own)
	t.Cleanup(func() { owner.Exec(ctx, `DELETE FROM openwacht.devices WHERE id = $1`, own) })
	st = fw.do("GET", "/api/v1/netzsuche/"+job, nil)
	if len(st.body["funde"].([]any)) != 0 || st.body["bekannt"] != 1.0 {
		t.Errorf("bekanntes Gerät: %s", st.raw)
	}
	var n int
	owner.QueryRow(ctx, `SELECT count(*) FROM openwacht.audit_log WHERE action = 'netz.durchsucht' AND tenant_id = $1
		AND details->>'bereich' = '127.0.0.2/32'`, ids["Fertigung"]).Scan(&n)
	if n != 1 {
		t.Errorf("Audit: %d", n)
	}
}

// Eine laufende Suche je Person.
func TestSucheEineJePerson(t *testing.T) {
	var sp sucheSpeicher
	now := time.Now()
	if err := sp.neu(&sucheAuftrag{id: "a", user: "u", start: now}, now); err != nil {
		t.Fatal(err)
	}
	if err := sp.neu(&sucheAuftrag{id: "b", user: "u", start: now}, now); err == nil {
		t.Error("zweite laufende Suche angenommen")
	}
	if err := sp.neu(&sucheAuftrag{id: "c", user: "v", start: now}, now); err != nil {
		t.Errorf("andere Person: %v", err)
	}
	sp.list["a"].fertig = true
	if err := sp.neu(&sucheAuftrag{id: "d", user: "u", start: now}, now); err != nil {
		t.Errorf("nach fertiger Suche: %v", err)
	}
	if sp.holen("d", "v") != nil {
		t.Error("fremde Suche sichtbar")
	}
}

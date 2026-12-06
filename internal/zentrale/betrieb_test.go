// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"context"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"strings"
	"testing"
	"time"

	"github.com/garrulus-it/openwacht/internal/pki"
	"github.com/garrulus-it/openwacht/internal/wurzeln"
)

func resetBetrieb(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		owner.Exec(context.Background(), `UPDATE openwacht.settings SET proxy_url = NULL, proxy_adresse = NULL, vertraute_proxies = '{}', trust_roots = NULL`)
		wurzeln.Set("")
	})
}

func TestBetriebsartImBrowser(t *testing.T) {
	s, c := httpsServer(t)
	resetBetrieb(t)
	ctx := context.Background()
	restarted := make(chan struct{}, 4)
	s.cfg.Restart = func() { restarted <- struct{}{} }

	r := c.do("GET", "/api/v1/einstellungen/betriebsart", nil)
	expectStatus(t, "lesen", r, 200)
	if r.body["art"] != "eigenes-https" || r.body["aus_startoptionen"] != false {
		t.Fatalf("%v", r.body)
	}
	proxy := map[string]any{"proxy_url": "https://wacht.firma.example/", "vertraute_proxies": []string{"10.0.0.5"}}
	expectStatus(t, "ohne Code", c.do("PUT", "/api/v1/einstellungen/betriebsart", proxy), 403)
	for name, body := range map[string]map[string]any{
		"http fremd":      {"proxy_url": "http://wacht.firma.example"},
		"mit Parametern":  {"proxy_url": "https://wacht.firma.example/?x=1"},
		"Port zu klein":   {"proxy_url": "https://wacht.firma.example", "proxy_adresse": "127.0.0.1:80"},
		"Agent-Port":      {"proxy_url": "https://wacht.firma.example", "proxy_adresse": "127.0.0.1:8444"},
		"Name statt IP":   {"proxy_url": "https://wacht.firma.example", "proxy_adresse": "proxy.example:8080"},
		"Netz zu weit":    {"proxy_url": "https://wacht.firma.example", "vertraute_proxies": []string{"0.0.0.0/0"}},
		"Netz kein Netz":  {"proxy_url": "https://wacht.firma.example", "vertraute_proxies": []string{"irgendwo"}},
		"http nach außen": {"proxy_url": "http://localhost", "proxy_adresse": "0.0.0.0:8080"},
	} {
		body["code"] = freshCode(t, "v_it")
		expectStatus(t, name, c.do("PUT", "/api/v1/einstellungen/betriebsart", body), 400)
	}
	proxy["code"] = freshCode(t, "v_it")
	r = c.do("PUT", "/api/v1/einstellungen/betriebsart", proxy)
	expectStatus(t, "Proxy", r, 200)
	if r.body["neustart"] != true {
		t.Fatalf("%v", r.body)
	}
	select {
	case <-restarted:
	case <-time.After(3 * time.Second):
		t.Fatal("kein Neustart angefordert")
	}
	b, err := ReadBetrieb(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	if b.ProxyURL != "https://wacht.firma.example" || b.ProxyAdresse != "127.0.0.1:8080" || strings.Join(b.VertrauteProxies, ",") != "10.0.0.5/32" {
		t.Fatalf("gespeichert: %+v", b)
	}
	if n := b.ProxyNetze(); len(n) != 1 || n[0].String() != "10.0.0.5/32" {
		t.Fatalf("Netze: %v", n)
	}
	var audit int
	owner.QueryRow(ctx, `SELECT count(*) FROM openwacht.audit_log WHERE action = 'installation.betriebsart' AND details->>'art' = 'proxy'`).Scan(&audit)
	if audit == 0 {
		t.Fatal("kein Audit-Eintrag")
	}
	// Zurück zu HTTPS der Zentrale: Adresse zum Lauschen fällt weg.
	r = c.do("PUT", "/api/v1/einstellungen/betriebsart", map[string]any{"proxy_url": "", "proxy_adresse": "127.0.0.1:9000", "code": freshCode(t, "v_it")})
	expectStatus(t, "zurück", r, 200)
	if b, _ = ReadBetrieb(ctx, pool); b.ProxyURL != "" || b.ProxyAdresse != "" {
		t.Fatalf("nicht zurückgesetzt: %+v", b)
	}
	// Betriebsart aus Startoptionen: speichern geht, aber kein Neustart.
	s.cfg.ModeFromStartOptions = true
	proxy["code"] = freshCode(t, "v_it")
	r = c.do("PUT", "/api/v1/einstellungen/betriebsart", proxy)
	expectStatus(t, "aus Startoptionen", r, 200)
	if r.body["neustart"] != false {
		t.Fatalf("%v", r.body)
	}
	// Nur Betreiber, auch in der Datenbank.
	setOperator(t, "v_it", false)
	expectStatus(t, "ohne Betreiber lesen", c.do("GET", "/api/v1/einstellungen/betriebsart", nil), 403)
	expectStatus(t, "ohne Betreiber", c.do("PUT", "/api/v1/einstellungen/betriebsart", proxy), 403)
	if _, err := pool.Exec(ctx, `SELECT openwacht.install_set_betrieb('https://x.example', '127.0.0.1:8080', '{}')`); !isCode(err, "42501") {
		t.Fatalf("DB ohne Betreiber: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE openwacht.settings SET proxy_url = NULL`); !isCode(err, "42501") {
		t.Fatalf("App-Rolle schreibt direkt: %v", err)
	}
}

func TestCheckProxyListenContainer(t *testing.T) {
	if err := CheckProxyListen("https://a.example", ":8080", true); err != nil {
		t.Fatal(err)
	}
	if err := CheckProxyListen("https://a.example", "127.0.0.1:9000", true); err == nil {
		t.Fatal("im Container nur :8080")
	}
	if err := CheckProxyListen("https://a.example", ":8080", false); err == nil {
		t.Fatal("ohne Container ohne Adresse angenommen")
	}
	if err := CheckProxyListen("http://localhost", "127.0.0.1:8080", false); err != nil {
		t.Fatal(err)
	}
}

func TestEigeneWurzeln(t *testing.T) {
	_, c := httpsServer(t)
	resetBetrieb(t)
	ctx := context.Background()
	ca, err := pki.NewHTTPSCA([]string{"intern.example"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	caPEM := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: ca.Cert.Raw}))
	leaf, _ := ca.HTTPSLeaf([]string{"blatt.example"}, time.Now())

	r := c.do("GET", "/api/v1/einstellungen/wurzeln", nil)
	expectStatus(t, "lesen", r, 200)
	if l := r.body["wurzeln"].([]any); len(l) != 0 {
		t.Fatalf("%v", l)
	}
	expectStatus(t, "ohne Code", c.do("PUT", "/api/v1/einstellungen/wurzeln", map[string]any{"pem": caPEM}), 403)
	expectStatus(t, "Schlüssel", c.do("PUT", "/api/v1/einstellungen/wurzeln",
		map[string]any{"pem": "-----BEGIN PRIVATE KEY-----\nAAAA\n-----END PRIVATE KEY-----\n", "code": freshCode(t, "v_it")}), 400)
	expectStatus(t, "Text", c.do("PUT", "/api/v1/einstellungen/wurzeln", map[string]any{"pem": "hallo", "code": freshCode(t, "v_it")}), 400)
	expectStatus(t, "keine CA", c.do("PUT", "/api/v1/einstellungen/wurzeln",
		map[string]any{"pem": string(leaf.CertPEM), "code": freshCode(t, "v_it")}), 400)
	r = c.do("PUT", "/api/v1/einstellungen/wurzeln", map[string]any{"pem": caPEM, "code": freshCode(t, "v_it")})
	expectStatus(t, "speichern", r, 200)
	if wurzeln.Pool() == nil {
		t.Fatal("Wurzeln nicht übernommen")
	}
	r = c.do("GET", "/api/v1/einstellungen/wurzeln", nil)
	l := r.body["wurzeln"].([]any)
	if len(l) != 1 || l[0].(map[string]any)["fingerabdruck"] != pki.SHA256Hex(ca.Cert) {
		t.Fatalf("%v", r.body)
	}
	// Beim Start aus der Datenbank
	wurzeln.Set("")
	if err := LoadTrustRoots(ctx, pool); err != nil || wurzeln.Pool() == nil {
		t.Fatalf("laden: %v", err)
	}
	var audit int
	owner.QueryRow(ctx, `SELECT count(*) FROM openwacht.audit_log WHERE action = 'installation.wurzeln'`).Scan(&audit)
	if audit == 0 {
		t.Fatal("kein Audit-Eintrag")
	}
	expectStatus(t, "leeren", c.do("PUT", "/api/v1/einstellungen/wurzeln", map[string]any{"pem": "", "code": freshCode(t, "v_it")}), 200)
	if wurzeln.Pool() != nil {
		t.Fatal("nicht geleert")
	}
	setOperator(t, "v_it", false)
	expectStatus(t, "ohne Betreiber", c.do("GET", "/api/v1/einstellungen/wurzeln", nil), 403)
	if _, err := pool.Exec(ctx, `SELECT openwacht.install_set_roots('x', '{}')`); !isCode(err, "42501") {
		t.Fatalf("DB ohne Betreiber: %v", err)
	}
}

func TestContainerSicherung(t *testing.T) {
	ctx := context.Background()
	verwaltungSetup(t)
	resetSettings(t)
	t.Cleanup(func() {
		owner.Exec(ctx, `DELETE FROM openwacht.container_sicherung_lauf`)
		owner.Exec(ctx, `UPDATE openwacht.container_sicherung SET aktiv = true, uhrzeit = '02:30', aufbewahrung = 14, schluessel_mitsichern = true, lebenszeichen = NULL`)
		resetSettings(t)
	})
	// Ohne Docker: nur der Hinweis, kein Plan.
	_, srv := settingsServer(t, Config{})
	setOperator(t, "v_it", true)
	c := loginOn(t, srv, "v_it")
	r := c.do("GET", "/api/v1/einstellungen/container-sicherung", nil)
	expectStatus(t, "ohne Docker", r, 200)
	if r.body["container"] != false {
		t.Fatalf("%v", r.body)
	}
	expectStatus(t, "jetzt ohne Docker", c.do("POST", "/api/v1/einstellungen/container-sicherung/jetzt", nil), 400)

	_, srv = settingsServer(t, Config{Container: true})
	c = loginOn(t, srv, "v_it")
	owner.Exec(ctx, `UPDATE openwacht.container_sicherung SET lebenszeichen = now(), ziel = '/sicherung', frei_bytes = 1000`)
	r = c.do("GET", "/api/v1/einstellungen/container-sicherung", nil)
	expectStatus(t, "lesen", r, 200)
	if r.body["schleife_aktiv"] != true || r.body["plan"].(map[string]any)["uhrzeit"] != "02:30" {
		t.Fatalf("%v", r.body)
	}
	plan := map[string]any{"aktiv": true, "uhrzeit": "03:15", "aufbewahrung": 7, "schluessel_mitsichern": false}
	expectStatus(t, "ohne Code", c.do("PUT", "/api/v1/einstellungen/container-sicherung", plan), 403)
	plan["uhrzeit"], plan["code"] = "25:00", freshCode(t, "v_it")
	expectStatus(t, "Uhrzeit", c.do("PUT", "/api/v1/einstellungen/container-sicherung", plan), 400)
	plan["uhrzeit"], plan["code"] = "03:15", freshCode(t, "v_it")
	expectStatus(t, "speichern", c.do("PUT", "/api/v1/einstellungen/container-sicherung", plan), 200)
	r = c.do("POST", "/api/v1/einstellungen/container-sicherung/jetzt", nil)
	expectStatus(t, "jetzt", r, 202)
	r2 := c.do("POST", "/api/v1/einstellungen/container-sicherung/jetzt", nil)
	if r2.body["lauf"] != r.body["lauf"] {
		t.Fatalf("zweiter Auftrag statt des wartenden: %v %v", r.body, r2.body)
	}
	r = c.do("GET", "/api/v1/einstellungen/container-sicherung", nil)
	if l := r.body["laeufe"].([]any); len(l) != 1 || l[0].(map[string]any)["status"] != "offen" {
		t.Fatalf("%v", r.body)
	}
	var audit int
	owner.QueryRow(ctx, `SELECT count(*) FROM openwacht.audit_log WHERE action IN ('installation.sicherung', 'installation.sicherung_angefordert')`).Scan(&audit)
	if audit < 2 {
		t.Fatalf("Audit: %d", audit)
	}
	setOperator(t, "v_it", false)
	expectStatus(t, "ohne Betreiber", c.do("GET", "/api/v1/einstellungen/container-sicherung", nil), 403)
	for _, q := range []string{`SELECT * FROM openwacht.container_sicherung`, `SELECT * FROM openwacht.container_sicherung_lauf`,
		`SELECT openwacht.container_sicherung_anfordern()`} {
		if _, err := pool.Exec(ctx, q); !isCode(err, "42501") {
			t.Fatalf("%s: %v", q, err)
		}
	}
}

func TestCNVeraltet(t *testing.T) {
	for _, c := range []struct {
		cn   string
		dns  []string
		soll bool
	}{{"127.0.0.1", nil, true}, {"", nil, false}, {"wacht.example", []string{"wacht.example"}, false}, {"10.0.0.5", []string{"wacht.example"}, true}} {
		leaf := &x509.Certificate{Subject: pkix.Name{CommonName: c.cn}, DNSNames: c.dns}
		if cnVeraltet(leaf) != c.soll {
			t.Errorf("%+v", c)
		}
	}
}

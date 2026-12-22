// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"strings"
	"testing"

	"github.com/garrulus-it/openwacht/internal/verbund"
)

const verbundMFA = true // Konten aus dem Verzeichnis brauchen hier den zweiten Faktor

// verbundNetzTest gibt 127.0.0.1 frei oder nimmt es zurück.
func verbundNetzTest(t *testing.T, _ *fixture, an bool) {
	t.Helper()
	alt := vServer.guard.Networks()
	netze := []netip.Prefix{netip.MustParsePrefix("10.255.255.255/32")}
	if an {
		netze = append(netze, netip.MustParsePrefix("127.0.0.1/32"))
	}
	vServer.guard.SetNetworks(netze)
	t.Cleanup(func() { vServer.guard.SetNetworks(alt) })
}

func b64Text(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

// Vorschlag „verzeichnis“ gegen einen echten Domänencontroller (Samba):
// OPENWACHT_TEST_AD (host:port), _CA (PEM-Datei), _DN, _PW, _BASIS.
func TestVerbundVerzeichnisLDAP(t *testing.T) {
	ziel := os.Getenv("OPENWACHT_TEST_AD")
	if ziel == "" {
		t.Skip("OPENWACHT_TEST_AD fehlt")
	}
	b, err := os.ReadFile(os.Getenv("OPENWACHT_TEST_AD_CA"))
	if err != nil {
		t.Fatal(err)
	}
	p, _ := pem.Decode(b)
	basis := os.Getenv("OPENWACHT_TEST_AD_BASIS")
	verbundVerzeichnisWeg(t, verbund.Secret{Value: b64Text(os.Getenv("OPENWACHT_TEST_AD_PW")), Data: map[string]string{
		"anbindung": "ldap", "name": "Verbund-AD", "server": "ldaps://" + ziel, "wurzel": base64.StdEncoding.EncodeToString(p.Bytes), "basis": basis,
		"konto": os.Getenv("OPENWACHT_TEST_AD_DN"), "domaenen": "verbund-ad.test", "netbios": "VERBUNDAD", "verschachtelt": "ja",
		"admin_gruppe": "CN=T-Admins,CN=Users," + basis}},
		map[string]map[string]string{"falsche Basis": {"basis": "DC=anders,DC=test"}, "ohne Wurzel": {"wurzel": ""},
			"kein LDAPS": {"server": "ldap://" + ziel}, "Admin-Gruppe": {"admin_gruppe": "Admins"}})
}

func TestVerbundVerzeichnisOIDC(t *testing.T) {
	var iss string
	idp := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/keys" {
			json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{"kty": "RSA", "kid": "1", "use": "sig", "alg": "RS256", "e": "AQAB",
				"n": base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{0xc5}, 256))}}})
			return
		}
		if r.URL.Path != "/.well-known/openid-configuration" {
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"issuer": iss, "authorization_endpoint": iss + "/auth", "token_endpoint": iss + "/token",
			"jwks_uri": iss + "/keys", "response_types_supported": []string{"code"}, "id_token_signing_alg_values_supported": []string{"RS256"}})
	}))
	t.Cleanup(idp.Close)
	iss = idp.URL
	verbundVerzeichnisWeg(t, verbund.Secret{Value: b64Text("client-geheim"), Data: map[string]string{
		"anbindung": "oidc", "name": "Verbund-IdP", "server": iss, "wurzel": base64.StdEncoding.EncodeToString(idp.Certificate().Raw),
		"konto": "openwacht", "domaenen": "verbund-idp.test", "gruppen_claim": "gruppen", "admin_gruppe": "admins"}},
		map[string]map[string]string{"falscher Aussteller": {"server": iss + "/anders"}, "ohne Domäne": {"domaenen": ""}, "ohne Wurzel": {"wurzel": ""}})
}

// verbundVerzeichnisWeg: Vorschlag, Fehlversuche, Bestätigung, Prüfen, Trennen.
func verbundVerzeichnisWeg(t *testing.T, gut verbund.Secret, schlecht map[string]map[string]string) {
	f := verbundVorbereiten(t)
	ctx := context.Background()
	p := verbundProbe(f)
	unter := f.tenants[p.unter]
	f.exec(ctx, `DELETE FROM openwacht.directories WHERE name LIKE 'Verbund-%'`)
	t.Cleanup(func() { f.exec(ctx, `DELETE FROM openwacht.directories WHERE name LIKE 'Verbund-%'`) })
	h, sub := f.login("H"), f.login(p.unterAdmin)
	codeH := f.totp(t, "H")
	zahl := func() (n int) {
		owner.QueryRow(ctx, `SELECT count(*) FROM openwacht.directories WHERE name LIKE 'Verbund-%'`).Scan(&n)
		return
	}
	verbundNetzTest(t, f, false)
	id := f.verbundAngebot(t, "verzeichnis", gut)
	if _, b := h.do(http.MethodGet, vWeg, nil); !strings.Contains(b, `"ziel":"`+gut.Data["server"]) || !strings.Contains(b, `"netz_fehlt":true`) || strings.Contains(b, gut.Value) {
		t.Errorf("Vorschlag: %s", b)
	}
	if c, e := verbundBestaetigt(t, h, codeH(), id, unter); c != http.StatusOK || e == "" || f.verbundZustand(t, id) != "vorschlag" {
		t.Errorf("ohne Netzfreigabe: %d %q %s", c, e, f.verbundZustand(t, id))
	}
	verbundNetzTest(t, f, true)
	faelle := map[string]verbund.Secret{}
	for name, x := range schlecht {
		d := maps.Clone(gut.Data)
		maps.Copy(d, x)
		faelle[name] = verbund.Secret{Value: gut.Value, Data: d}
	}
	if gut.Data["anbindung"] == "ldap" {
		faelle["falsches Kennwort"] = verbund.Secret{Value: b64Text("falsch"), Data: gut.Data}
	}
	for name, g := range faelle {
		x := f.verbundAngebot(t, "verzeichnis", g)
		if c, e := verbundBestaetigt(t, h, codeH(), x, unter); c != http.StatusOK || e == "" || f.verbundZustand(t, x) != "vorschlag" {
			t.Errorf("%s: %d %q %s", name, c, e, f.verbundZustand(t, x))
		}
	}
	if zahl() != 0 {
		t.Fatal("Anbindung trotz Fehler angelegt")
	}
	if c, e := verbundBestaetigt(t, h, codeH(), id, unter); c != http.StatusOK || e != "" || f.verbundZustand(t, id) != "verbunden" {
		t.Fatalf("bestätigen: %d %q %s", c, e, f.verbundZustand(t, id))
	}
	var url, art, rolle string
	var mfa, rest bool
	if err := owner.QueryRow(ctx, `SELECT d.url, d.kind, d.mfa_required, g.role, v.answer IS NOT NULL OR v.private_enc IS NOT NULL
		FROM openwacht.verbund v JOIN openwacht.directories d ON d.id = v.ref AND d.tenant_id = $2
		JOIN openwacht.directory_groups g ON g.directory_id = d.id AND g.target_tenant = $2 WHERE v.id = $1`, id, unter).
		Scan(&url, &art, &mfa, &rolle, &rest); err != nil || url != gut.Data["server"] || art != gut.Data["anbindung"] || rolle != "admin" {
		t.Errorf("Anbindung: %s %s %s %v", url, art, rolle, err)
	}
	if mfa != verbundMFA {
		t.Errorf("zweiter Faktor = %v, erwartet %v", mfa, verbundMFA)
	}
	if rest {
		t.Error("Kennwort bleibt im Eintrag liegen")
	}
	if out, err := f.verbundCLI(t, nil, "pruefen", "-id", id); err != nil || !strings.Contains(string(out), `"ok": true`) {
		t.Errorf("prüfen: %s %v", out, err)
	}
	verbundNetzTest(t, f, false)
	if out, _ := f.verbundCLI(t, nil, "pruefen", "-id", id); !strings.Contains(string(out), `"ok": false`) {
		t.Errorf("prüfen ohne Netzfreigabe: %s", out)
	}
	// Von Hand umgestellt: Trennen lässt die Anbindung stehen.
	f.exec(ctx, `UPDATE openwacht.directories SET url = 'https://anders.firma.example' WHERE name LIKE 'Verbund-%' AND kind = 'oidc'`)
	if c, b := sub.do(http.MethodPost, vWeg+"/"+id+"/trennen", nil); c != http.StatusNoContent {
		t.Errorf("trennen: %d %s", c, b)
	}
	if n := zahl(); (n == 1) != (art == "oidc") {
		t.Errorf("nach dem Trennen: %d Anbindungen (%s)", n, art)
	}
}

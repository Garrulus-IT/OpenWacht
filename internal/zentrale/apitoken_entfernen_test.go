// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"context"
	"strings"
	"testing"
)

// Widerrufene und abgelaufene API-Tokens lassen sich endgültig entfernen;
// gültige erst nach dem Widerrufen. Das Token-Konto geht mit, das Audit-Log
// behält den Eintrag.
func TestAPITokenEntfernen(t *testing.T) {
	_, srv := settingsServer(t, Config{})
	resetSettings(t)
	ctx := context.Background()
	t.Cleanup(func() {
		owner.Exec(ctx, `DELETE FROM openwacht.users WHERE id IN (SELECT user_id FROM openwacht.api_tokens WHERE name LIKE 'Entfernen %')`)
		resetSettings(t)
	})
	fw := loginOn(t, srv, "v_fw")
	anlegen := func(name string) string {
		t.Helper()
		r := fw.do("POST", "/api/v1/api-tokens", map[string]any{"mandant": ids["Fertigung"], "name": name, "rolle": "leser",
			"tage": 30, "code": freshCode(t, "v_fw")})
		expectStatus(t, "anlegen "+name, r, 201)
		return r.body["id"].(string)
	}
	entfernen := func(c *client, id string) response {
		return c.do("POST", "/api/v1/api-tokens/"+id+"/entfernen", nil)
	}
	nutzer := func(id string) (user string) {
		owner.QueryRow(ctx, `SELECT user_id::text FROM openwacht.api_tokens WHERE id = $1`, id).Scan(&user)
		return user
	}

	gueltig := anlegen("Entfernen gültig")
	if r := entfernen(fw, gueltig); r.status != 409 || !strings.Contains(r.raw, "widerrufen") {
		t.Errorf("gültiges Token entfernt: %d %s", r.status, r.raw)
	}
	expectStatus(t, "Geschwister entfernt", entfernen(loginOn(t, srv, "v_oa"), gueltig), 404)

	expectStatus(t, "widerrufen", fw.do("DELETE", "/api/v1/api-tokens/"+gueltig, nil), 200)
	konto := nutzer(gueltig)
	expectStatus(t, "widerrufenes entfernen", entfernen(fw, gueltig), 200)
	if l := fw.do("GET", "/api/v1/api-tokens", nil); strings.Contains(l.raw, gueltig) {
		t.Error("entferntes Token steht noch in der Liste")
	}
	var n int
	owner.QueryRow(ctx, `SELECT count(*) FROM openwacht.users WHERE id = $1`, konto).Scan(&n)
	if n != 0 {
		t.Error("Token-Konto blieb übrig")
	}
	owner.QueryRow(ctx, `SELECT count(*) FROM openwacht.audit_log WHERE action = 'api_token.entfernt'
		AND details->>'name' = 'Entfernen gültig' AND tenant_id = $1`, ids["Fertigung"]).Scan(&n)
	if n != 1 {
		t.Errorf("Audit api_token.entfernt: %d", n)
	}
	expectStatus(t, "zweimal entfernen", entfernen(fw, gueltig), 404)

	abgelaufen := anlegen("Entfernen abgelaufen")
	if _, err := owner.Exec(ctx, `UPDATE openwacht.api_tokens SET expires_at = now() - interval '1 minute' WHERE id = $1`, abgelaufen); err != nil {
		t.Fatal(err)
	}
	expectStatus(t, "abgelaufenes entfernen", entfernen(fw, abgelaufen), 200)
}

// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"context"
	"testing"
)

// Ebene im Schichtenplan (1.0.17): nur die fünf Werte oder leer für
// automatisch; fehlt das Feld beim Ändern, bleibt sie; die Liste liefert sie.
func TestGeraetEbene(t *testing.T) {
	verwaltungSetup(t)
	ctx := context.Background()
	var id string
	if err := owner.QueryRow(ctx, `INSERT INTO openwacht.devices (tenant_id, name) VALUES ($1, 'EB Switch') RETURNING id::text`, ids["Fertigung"]).Scan(&id); err != nil {
		t.Fatal(err)
	}
	var neu string
	t.Cleanup(func() {
		owner.Exec(ctx, `DELETE FROM openwacht.devices WHERE id = ANY($1)`, []string{id, neu})
	})
	ebene := func() string {
		var l *string
		owner.QueryRow(ctx, `SELECT layer FROM openwacht.devices WHERE id = $1`, id).Scan(&l)
		if l == nil {
			return "auto"
		}
		return *l
	}
	put := func(user string, body map[string]any) response {
		body["name"] = "EB Switch"
		return as(t, user).do("PUT", "/api/v1/geraete/"+id, body)
	}
	expectStatus(t, "unbekannte Ebene", put("v_fw", map[string]any{"ebene": "dach"}), 400)
	expectStatus(t, "Ebene setzen", put("v_fw", map[string]any{"ebene": "access"}), 204)
	if e := ebene(); e != "access" {
		t.Errorf("nach Setzen: %s", e)
	}
	expectStatus(t, "ohne Feld", put("v_fw", map[string]any{}), 204)
	if e := ebene(); e != "access" {
		t.Errorf("ohne Feld verändert: %s", e)
	}
	// Leser: Die Zeile ist sichtbar, das Ändern trifft nichts.
	if r := put("v_lz", map[string]any{"ebene": "kern"}); r.status/100 != 4 {
		t.Errorf("Leser ändert: %d", r.status)
	}
	if e := ebene(); e != "access" {
		t.Errorf("Leser hat geändert: %s", e)
	}
	r := as(t, "v_fw").do("GET", "/api/v1/geraete?mandant="+ids["Fertigung"], nil)
	expectStatus(t, "Liste", r, 200)
	gefunden := false
	for _, x := range r.body["geraete"].([]any) {
		g := x.(map[string]any)
		if g["id"] == id {
			gefunden = true
			if g["ebene"] != "access" {
				t.Errorf("Liste: ebene = %v", g["ebene"])
			}
		}
	}
	if !gefunden {
		t.Error("Gerät fehlt in der Liste")
	}
	expectStatus(t, "leer = automatisch", put("v_fw", map[string]any{"ebene": ""}), 204)
	if e := ebene(); e != "auto" {
		t.Errorf("nach leer: %s", e)
	}
	c := as(t, "v_fw").do("POST", "/api/v1/mandanten/"+ids["Fertigung"]+"/geraete", map[string]any{"name": "EB Firewall", "ebene": "internet"})
	expectStatus(t, "anlegen mit Ebene", c, 201)
	neu, _ = c.body["id"].(string)
	var l string
	owner.QueryRow(ctx, `SELECT coalesce(layer, '') FROM openwacht.devices WHERE id = $1`, neu).Scan(&l)
	if l != "internet" {
		t.Errorf("anlegen: layer = %q", l)
	}
}

// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

// 1.0.19: Geräte von Untermandanten beim Obermandanten (Migration 0081).
//
// Mandantenbaum der Tests: IT > Fertigung > Lager Nord, IT > Organisation.
// v_it ist Admin von IT (sieht alles), v_fw Admin von Fertigung (sieht nur
// Fertigung und Lager Nord), v_oa Admin von Organisation (seitwärts), v_lz
// Leser von Lager Nord.

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type obenFixture struct {
	up, fw, fw2, lager, org   string // Geräte
	cUp, cFw, cLager          string // Ping-Checks
	gIT, gIT2, gFW, gOrg      string // Gruppen
	upName, gITName, gIT2Name string
}

func obenSetup(t *testing.T) obenFixture {
	t.Helper()
	verwaltungSetup(t)
	ctx := context.Background()
	var f obenFixture
	f.upName, f.gITName, f.gIT2Name = "UO Kernswitch", "UO Netzwerk", "UO Sonstiges"
	dev := func(tenant, name string, ping bool) (dev, check string) {
		t.Helper()
		if err := owner.QueryRow(ctx, `INSERT INTO openwacht.devices (tenant_id, name) VALUES ($1, $2) RETURNING id::text`,
			ids[tenant], name).Scan(&dev); err != nil {
			t.Fatal(err)
		}
		if ping {
			if err := owner.QueryRow(ctx, `INSERT INTO openwacht.checks (device_id, name, kind, target, interval_s)
				VALUES ($1, 'Ping', 'ping', '{"host":"x.lan"}', 60) RETURNING id::text`, dev).Scan(&check); err != nil {
				t.Fatal(err)
			}
		}
		return
	}
	group := func(tenant, name string, parent *string) string {
		t.Helper()
		var id string
		if err := owner.QueryRow(ctx, `INSERT INTO openwacht.device_groups (tenant_id, name, parent_id) VALUES ($1, $2, $3) RETURNING id::text`,
			ids[tenant], name, parent).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	f.up, f.cUp = dev("IT", f.upName, true)
	f.fw, f.cFw = dev("Fertigung", "UO FW-Switch", true)
	f.fw2, _ = dev("Fertigung", "UO FW-Drucker", false)
	f.lager, f.cLager = dev("Lager Nord", "UO Lager-AP", true)
	f.org, _ = dev("Organisation", "UO Org-Server", false)
	f.gIT = group("IT", f.gITName, nil)
	f.gIT2 = group("IT", f.gIT2Name, nil)
	f.gFW = group("Fertigung", "UO FW-Gruppe", nil)
	f.gOrg = group("Organisation", "UO Org-Gruppe", nil)
	t.Cleanup(func() {
		for _, c := range []string{f.cUp, f.cFw, f.cLager} {
			owner.Exec(ctx, `DELETE FROM openwacht.alarms WHERE check_id = $1`, c)
		}
		for _, d := range []string{f.lager, f.fw, f.fw2, f.org, f.up} {
			owner.Exec(ctx, `DELETE FROM openwacht.checks WHERE device_id = $1`, d)
			owner.Exec(ctx, `DELETE FROM openwacht.devices WHERE id = $1`, d)
		}
		owner.Exec(ctx, `DELETE FROM openwacht.device_groups WHERE name LIKE 'UO %'`)
	})
	return f
}

func setParentAs(t *testing.T, user, dev, name, parent string) response {
	t.Helper()
	return as(t, user).do("PUT", "/api/v1/geraete/"+dev, map[string]any{"name": name, "adresse": "", "abhaengig_von": parent})
}

func parentOf(t *testing.T, dev string) string {
	t.Helper()
	var p *string
	if err := owner.QueryRow(context.Background(), `SELECT parent_id::text FROM openwacht.devices WHERE id = $1`, dev).Scan(&p); err != nil {
		t.Fatal(err)
	}
	if p == nil {
		return ""
	}
	return *p
}

// deviceFrom sucht ein Gerät in der Liste aus GET /api/v1/geraete.
func deviceFrom(t *testing.T, r response, id string) map[string]any {
	t.Helper()
	list, _ := r.body["geraete"].([]any)
	for _, x := range list {
		if m := x.(map[string]any); m["id"] == id {
			return m
		}
	}
	t.Fatalf("Gerät %s fehlt in der Liste", id)
	return nil
}

// „hängt ab von“ nur nach oben; wer nur den Untermandanten sieht, erfährt
// nichts über das Gerät oben und kann die Abhängigkeit nicht ändern.
func TestAbhaengigUeberMandantengrenze(t *testing.T) {
	f := obenSetup(t)
	ctx := context.Background()

	expectStatus(t, "nach oben (v_it)", setParentAs(t, "v_it", f.fw, "UO FW-Switch", f.up), 204)
	if parentOf(t, f.fw) != f.up {
		t.Fatal("Abhängigkeit nach oben nicht gesetzt")
	}
	expectStatus(t, "zwei Ebenen nach oben", setParentAs(t, "v_it", f.lager, "UO Lager-AP", f.up), 204)
	expectStatus(t, "umgekehrt (oben hängt von unten ab)", setParentAs(t, "v_it", f.up, f.upName, f.fw), 400)
	expectStatus(t, "seitwärts (Organisation von Fertigung)", setParentAs(t, "v_it", f.org, "UO Org-Server", f.fw), 400)
	expectStatus(t, "seitwärts (Fertigung von Organisation)", setParentAs(t, "v_it", f.fw2, "UO FW-Drucker", f.org), 400)

	// Der Untermandant sieht weder Namen noch ID des Geräts oben.
	l := as(t, "v_fw").do("GET", "/api/v1/geraete", nil)
	expectStatus(t, "Liste v_fw", l, 200)
	if strings.Contains(l.raw, f.upName) || strings.Contains(l.raw, f.up) {
		t.Fatalf("Untermandant sieht das Gerät oben: %s", l.raw)
	}
	d := deviceFrom(t, l, f.fw)
	if d["abhaengig_von"] != nil || d["abhaengig_von_oben"] != true {
		t.Errorf("v_fw: abhaengig_von=%v oben=%v", d["abhaengig_von"], d["abhaengig_von_oben"])
	}
	d = deviceFrom(t, as(t, "v_it").do("GET", "/api/v1/geraete", nil), f.fw)
	if d["abhaengig_von"] != f.up || d["abhaengig_von_oben"] != false {
		t.Errorf("v_it: abhaengig_von=%v oben=%v", d["abhaengig_von"], d["abhaengig_von_oben"])
	}

	// v_fw kann die Abhängigkeit weder lösen noch ersetzen; ohne das Feld
	// bleibt sie beim Ändern stehen.
	expectStatus(t, "v_fw löst", setParentAs(t, "v_fw", f.fw, "UO FW-Switch", ""), 403)
	expectStatus(t, "v_fw ersetzt", setParentAs(t, "v_fw", f.fw, "UO FW-Switch", f.fw2), 403)
	expectStatus(t, "v_fw ändert ohne Feld", as(t, "v_fw").do("PUT", "/api/v1/geraete/"+f.fw,
		map[string]any{"name": "UO FW-Switch", "adresse": "10.20.0.2"}), 204)
	if parentOf(t, f.fw) != f.up {
		t.Fatal("Abhängigkeit nach Ändern ohne Feld weg")
	}
	// v_fw kann ein Gerät oben nicht als Elterngerät setzen (nicht sichtbar).
	expectStatus(t, "v_fw setzt Gerät oben", setParentAs(t, "v_fw", f.fw2, "UO FW-Drucker", f.up), 400)
	// Innerhalb seines Bereichs geht es: Lager hängt am Switch der Fertigung.
	expectStatus(t, "v_it löst Lager", setParentAs(t, "v_it", f.lager, "UO Lager-AP", ""), 204)
	expectStatus(t, "v_fw: Lager an Fertigung", setParentAs(t, "v_fw", f.lager, "UO Lager-AP", f.fw), 204)
	// Seitwärts sieht v_oa nichts davon.
	expectStatus(t, "v_oa ändert Gerät der Fertigung", setParentAs(t, "v_oa", f.fw, "x", ""), 404)

	// Datenbank: dieselben Regeln ohne Anwendung.
	for name, q := range map[string][2]string{
		"umgekehrt": {f.up, f.fw}, "seitwärts": {f.org, f.fw}, "seitwärts zurück": {f.fw2, f.org},
	} {
		if _, err := owner.Exec(ctx, `UPDATE openwacht.devices SET parent_id = $2 WHERE id = $1`, q[0], q[1]); err == nil {
			t.Errorf("DB %s: angenommen", name)
		}
	}
	// App-Rolle mit Kontext v_fw: lösen und Gerät oben setzen verweigert.
	err := asDB(t, "v_fw", func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE openwacht.devices SET parent_id = NULL WHERE id = $1`, f.fw)
		return err
	})
	if !isDenied(err) {
		t.Errorf("DB v_fw löst Abhängigkeit oben: %v", err)
	}
	err = asDB(t, "v_fw", func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE openwacht.devices SET parent_id = $2 WHERE id = $1`, f.fw2, f.up)
		return err
	})
	var pe *pgconn.PgError
	if !errors.As(err, &pe) || pe.ConstraintName != "devices_parent_tenant" {
		t.Errorf("DB v_fw setzt unsichtbares Gerät oben: %v", err)
	}
	// v_it darf lösen.
	expectStatus(t, "v_it löst", setParentAs(t, "v_it", f.fw, "UO FW-Switch", ""), 204)
	// Löschen des Geräts oben löst die Abhängigkeit unten (ON DELETE SET NULL).
	expectStatus(t, "v_it wieder nach oben", setParentAs(t, "v_it", f.fw, "UO FW-Switch", f.up), 204)
	tmp := ""
	if err := owner.QueryRow(ctx, `INSERT INTO openwacht.devices (tenant_id, name) VALUES ($1, 'UO Tmp') RETURNING id::text`, ids["IT"]).Scan(&tmp); err != nil {
		t.Fatal(err)
	}
	expectStatus(t, "an Tmp", setParentAs(t, "v_it", f.fw2, "UO FW-Drucker", tmp), 204)
	expectStatus(t, "Tmp löschen", as(t, "v_it").do("DELETE", "/api/v1/geraete/"+tmp, nil), 204)
	if parentOf(t, f.fw2) != "" {
		t.Error("Abhängigkeit nach Löschen des Geräts oben nicht gelöst")
	}
	expectStatus(t, "Kreis über die Grenze", setParentAs(t, "v_it", f.up, f.upName, f.fw), 400)
}

// Fällt das Gerät oben aus, ruhen die Alarme darunter; der Untermandant
// liest nur „wegen eines Geräts des übergeordneten Mandanten“.
func TestUnterdrueckungUeberMandantengrenze(t *testing.T) {
	f := obenSetup(t)
	ctx := context.Background()
	expectStatus(t, "FW-Switch hängt am Kernswitch", setParentAs(t, "v_it", f.fw, "UO FW-Switch", f.up), 204)
	expectStatus(t, "Lager hängt am FW-Switch", setParentAs(t, "v_fw", f.lager, "UO Lager-AP", f.fw), 204)
	// Kernswitch nicht erreichbar: offener kritischer Alarm am Ping-Check.
	if _, err := owner.Exec(ctx, `INSERT INTO openwacht.alarms (tenant_id, check_id, subject, name, status, worst, started_at, changed_at)
		VALUES ($1, $2, 'check', $3, 'crit', 'crit', now(), now())`, ids["IT"], f.cUp, f.upName); err != nil {
		t.Fatal(err)
	}
	rows, err := pool.Query(ctx, `SELECT check_id::text FROM openwacht.dependency_suppressed() WHERE check_id IS NOT NULL`)
	if err != nil {
		t.Fatal(err)
	}
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{f.cFw: false, f.cLager: false}
	for _, c := range got {
		if _, ok := want[c]; ok {
			want[c] = true
		}
		if c == f.cUp {
			t.Error("Gerät oben unterdrückt sich selbst")
		}
	}
	for c, ok := range want {
		if !ok {
			t.Errorf("Check %s ruht nicht", c)
		}
	}

	l := as(t, "v_fw").do("GET", "/api/v1/geraete", nil)
	if strings.Contains(l.raw, f.upName) || strings.Contains(l.raw, f.up) {
		t.Fatalf("Untermandant sieht das ausgefallene Gerät: %s", l.raw)
	}
	for _, id := range []string{f.fw, f.lager} {
		d := deviceFrom(t, l, id)
		if d["nicht_erreichbar_wegen"] != wegenOben || d["nicht_erreichbar_wegen_oben"] != true {
			t.Errorf("v_fw %s: wegen=%v oben=%v", id, d["nicht_erreichbar_wegen"], d["nicht_erreichbar_wegen_oben"])
		}
	}
	d := deviceFrom(t, as(t, "v_it").do("GET", "/api/v1/geraete", nil), f.lager)
	if d["nicht_erreichbar_wegen"] != f.upName || d["nicht_erreichbar_wegen_oben"] != false {
		t.Errorf("v_it: wegen=%v", d["nicht_erreichbar_wegen"])
	}

	// Hinweise (N2): ohne Namen für den Untermandanten, mit für v_it.
	h := as(t, "v_fw").do("GET", "/api/v1/hinweise", nil)
	expectStatus(t, "Hinweise v_fw", h, 200)
	if strings.Contains(h.raw, f.upName) || !strings.Contains(h.raw, `"oben":true`) {
		t.Errorf("Hinweise v_fw: %s", h.raw)
	}
	if h := as(t, "v_it").do("GET", "/api/v1/hinweise", nil); !strings.Contains(h.raw, `"geraet":"`+f.upName+`"`) {
		t.Errorf("Hinweise v_it ohne Namen: %s", h.raw)
	}
	// Hintergrundlauf (Hinweis an die Alarmkanäle des Untermandanten): neutral.
	list, err := vServer.suppressions(ctx, pool, false)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, u := range list {
		if u.BlockerID == f.up {
			n++
			if !u.Oben || u.BlockerName == f.upName {
				t.Errorf("Hintergrund: %+v", u)
			}
		}
	}
	if n != 2 { // Fertigung und Lager Nord
		t.Errorf("Hintergrund: %d Einträge für das Gerät oben", n)
	}
}

func gruppeOben(t *testing.T, user, dev, tenant, group string) response {
	t.Helper()
	return as(t, user).do("PUT", "/api/v1/geraete/"+dev+"/gruppe-oben", map[string]any{"mandant_id": tenant, "gruppe_id": group})
}

func linksOf(t *testing.T, dev string) map[string]string {
	t.Helper()
	rows, err := owner.Query(context.Background(), `SELECT tenant_id::text, group_id::text FROM openwacht.device_group_links WHERE device_id = $1`, dev)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for rows.Next() {
		var a, b string
		if err := rows.Scan(&a, &b); err != nil {
			t.Fatal(err)
		}
		out[a] = b
	}
	return out
}

// Zusätzliche Gruppe beim übergeordneten Mandanten: Rechte, Richtung, RLS,
// Audit, Löschen der Gruppe und Umzug des Geräts.
func TestGruppeBeimObermandanten(t *testing.T) {
	f := obenSetup(t)
	ctx := context.Background()

	// Wer darf was?
	if r := gruppeOben(t, "v_fw", f.fw, ids["IT"], f.gIT); r.status/100 == 2 {
		t.Errorf("Untermandant stellt in Gruppe oben: %d", r.status)
	}
	expectStatus(t, "Seitwärts: Gerät nicht sichtbar", gruppeOben(t, "v_oa", f.fw, ids["Organisation"], f.gOrg), 404)
	expectStatus(t, "Leser", gruppeOben(t, "v_lz", f.lager, ids["Fertigung"], f.gFW), 400)
	expectStatus(t, "eigener Mandant", gruppeOben(t, "v_it", f.fw, ids["Fertigung"], f.gFW), 400)
	expectStatus(t, "Gerät des Obermandanten selbst", gruppeOben(t, "v_it", f.up, ids["IT"], f.gIT), 400)
	expectStatus(t, "seitwärts", gruppeOben(t, "v_it", f.fw, ids["Organisation"], f.gOrg), 400)
	expectStatus(t, "Gruppe anderes Mandanten", gruppeOben(t, "v_it", f.fw, ids["IT"], f.gOrg), 400)
	expectStatus(t, "ungültige Gruppe", gruppeOben(t, "v_it", f.fw, ids["IT"], "kein-uuid"), 400)
	if len(linksOf(t, f.fw)) != 0 {
		t.Fatal("Verknüpfung trotz Ablehnung")
	}

	expectStatus(t, "v_it stellt FW-Switch in Netzwerk", gruppeOben(t, "v_it", f.fw, ids["IT"], f.gIT), 204)
	expectStatus(t, "noch einmal", gruppeOben(t, "v_it", f.fw, ids["IT"], f.gIT), 204)
	expectStatus(t, "andere Gruppe desselben Mandanten", gruppeOben(t, "v_it", f.fw, ids["IT"], f.gIT2), 204)
	if l := linksOf(t, f.fw); len(l) != 1 || l[ids["IT"]] != f.gIT2 {
		t.Fatalf("höchstens eine je Mandant: %v", l)
	}
	// Zwei übergeordnete Mandanten: je eine Gruppe.
	expectStatus(t, "Lager in IT", gruppeOben(t, "v_it", f.lager, ids["IT"], f.gIT), 204)
	expectStatus(t, "Lager in Fertigung (v_fw)", gruppeOben(t, "v_fw", f.lager, ids["Fertigung"], f.gFW), 204)
	if l := linksOf(t, f.lager); len(l) != 2 {
		t.Fatalf("Lager: %v", l)
	}
	// Rechte und eigene Gruppe bleiben beim Untermandanten.
	var own *string
	owner.QueryRow(ctx, `SELECT group_id::text FROM openwacht.devices WHERE id = $1`, f.fw).Scan(&own)
	if own != nil {
		t.Errorf("eigene Gruppe verändert: %v", *own)
	}

	// Sichtbarkeit: v_fw erfährt nichts über die Gruppen oben.
	l := as(t, "v_fw").do("GET", "/api/v1/geraete", nil)
	if strings.Contains(l.raw, f.gIT) || strings.Contains(l.raw, f.gIT2) || strings.Contains(l.raw, ids["IT"]) {
		t.Fatalf("v_fw sieht Gruppen oben: %s", l.raw)
	}
	if d := deviceFrom(t, l, f.lager); len(d["gruppen_oben"].([]any)) != 1 {
		t.Errorf("v_fw: Lager %v", d["gruppen_oben"])
	}
	d := deviceFrom(t, as(t, "v_it").do("GET", "/api/v1/geraete", nil), f.fw)
	if g := d["gruppen_oben"].([]any); len(g) != 1 || g[0].(map[string]any)["gruppe_id"] != f.gIT2 {
		t.Errorf("v_it: %v", d["gruppen_oben"])
	}
	if strings.Contains(as(t, "v_fw").do("GET", "/api/v1/gruppen", nil).raw, f.gIT2Name) {
		t.Error("v_fw sieht Gruppen von IT")
	}

	// Datenbank: Richtung und RLS.
	for name, q := range map[string][3]string{
		"seitwärts": {f.org, ids["Fertigung"], f.gFW}, "eigener Mandant": {f.fw, ids["Fertigung"], f.gFW},
		"nach unten": {f.up, ids["Fertigung"], f.gFW},
	} {
		if _, err := owner.Exec(ctx, `INSERT INTO openwacht.device_group_links (device_id, tenant_id, group_id) VALUES ($1, $2, $3)`,
			q[0], q[1], q[2]); err == nil {
			t.Errorf("DB %s: angenommen", name)
		}
	}
	if _, err := owner.Exec(ctx, `UPDATE openwacht.device_group_links SET tenant_id = $2 WHERE device_id = $1`, f.lager, ids["Fertigung"]); err == nil {
		t.Error("DB: Mandant einer Verknüpfung geändert")
	}
	err := asDB(t, "v_fw", func(tx pgx.Tx) error {
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM openwacht.device_group_links WHERE tenant_id = $1`, ids["IT"]).Scan(&n); err != nil {
			return err
		}
		if n != 0 {
			t.Errorf("RLS: v_fw liest %d Verknüpfungen von IT", n)
		}
		_, err := tx.Exec(ctx, `INSERT INTO openwacht.device_group_links (device_id, tenant_id, group_id) VALUES ($1, $2, $3)`,
			f.fw2, ids["IT"], f.gIT)
		return err
	})
	if !isDenied(err) {
		t.Errorf("RLS: v_fw verknüpft mit Gruppe von IT: %v", err)
	}
	err = asDB(t, "v_lz", func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `DELETE FROM openwacht.device_group_links WHERE device_id = $1`, f.lager)
		if err == nil && tag.RowsAffected() != 0 {
			t.Error("RLS: Leser löscht Verknüpfung")
		}
		_, err = tx.Exec(ctx, `INSERT INTO openwacht.device_group_links (device_id, tenant_id, group_id) VALUES ($1, $2, $3)`,
			f.lager, ids["Fertigung"], f.gFW)
		return err
	})
	if err == nil {
		t.Error("RLS: Leser verknüpft")
	}

	// Audit im Log des Mandanten oben.
	var nAudit int
	owner.QueryRow(ctx, `SELECT count(*) FROM openwacht.audit_log WHERE tenant_id = $1 AND action = 'geraet.gruppe_oben'
		AND details->>'geraet_id' = $2`, ids["IT"], f.fw).Scan(&nAudit)
	if nAudit != 2 {
		t.Errorf("Audit: %d Einträge, erwartet 2 (das unveränderte zweite Setzen zählt nicht)", nAudit)
	}

	// Herausnehmen.
	expectStatus(t, "herausnehmen", gruppeOben(t, "v_it", f.fw, ids["IT"], ""), 204)
	expectStatus(t, "herausnehmen ohne Eintrag", gruppeOben(t, "v_it", f.fw, ids["IT"], ""), 204)
	if len(linksOf(t, f.fw)) != 0 {
		t.Error("nach Herausnehmen noch verknüpft")
	}

	// Gruppe löschen: Untergruppe → Gerät wandert eine Ebene höher; oberste
	// Ebene → Verknüpfung endet.
	sub := as(t, "v_it").do("POST", "/api/v1/mandanten/"+ids["IT"]+"/gruppen", map[string]any{"name": "UO Unter", "eltern_id": f.gIT})
	expectStatus(t, "Untergruppe", sub, 201)
	subID := sub.body["id"].(string)
	expectStatus(t, "in Untergruppe", gruppeOben(t, "v_it", f.fw, ids["IT"], subID), 204)
	del := as(t, "v_it").do("DELETE", "/api/v1/gruppen/"+subID, nil)
	expectStatus(t, "Untergruppe löschen", del, 200)
	if l := linksOf(t, f.fw); l[ids["IT"]] != f.gIT || del.body["geraete"] != float64(1) {
		t.Errorf("nach Löschen der Untergruppe: %v %v", l, del.body)
	}
	expectStatus(t, "in Sonstiges", gruppeOben(t, "v_it", f.fw2, ids["IT"], f.gIT2), 204)
	expectStatus(t, "Sonstiges löschen", as(t, "v_it").do("DELETE", "/api/v1/gruppen/"+f.gIT2, nil), 200)
	if len(linksOf(t, f.fw2)) != 0 {
		t.Error("Verknüpfung zu gelöschter Gruppe der obersten Ebene")
	}

	// Umzug: Lager nach Organisation. Die Verknüpfung zu Fertigung entfällt,
	// die zu IT bleibt (IT liegt auch über Organisation).
	expectStatus(t, "Lager umziehen", as(t, "v_it").do("POST", "/api/v1/geraete/"+f.lager+"/verschieben",
		map[string]any{"mandant_id": ids["Organisation"]}), 200)
	if l := linksOf(t, f.lager); len(l) != 1 || l[ids["IT"]] != f.gIT {
		t.Errorf("nach Umzug: %v", l)
	}
	// Löschen des Geräts nimmt die Verknüpfungen mit.
	owner.Exec(ctx, `DELETE FROM openwacht.checks WHERE device_id = $1`, f.fw)
	if _, err := owner.Exec(ctx, `DELETE FROM openwacht.devices WHERE id = $1`, f.fw); err != nil {
		t.Fatal(err)
	}
	if len(linksOf(t, f.fw)) != 0 {
		t.Error("Verknüpfung nach Löschen des Geräts")
	}
}

// count zählt Knoten mit dem Namen im Baum.
func (k *knoten) count(name string) int {
	n := 0
	if k.Name == name {
		n++
	}
	for _, c := range k.Kinder {
		n += c.count(name)
	}
	return n
}

// Wandanzeige: ab dem Obermandanten in dessen Gruppe, beim Untermandanten in
// seiner eigenen; jeweils genau einmal.
func TestWandanzeigeGruppeOben(t *testing.T) {
	f := obenSetup(t)
	ctx := context.Background()
	if _, err := owner.Exec(ctx, `UPDATE openwacht.devices SET group_id = $2 WHERE id = $1`, f.fw, f.gFW); err != nil {
		t.Fatal(err)
	}
	expectStatus(t, "FW-Switch in Netzwerk", gruppeOben(t, "v_it", f.fw, ids["IT"], f.gIT), 204)
	expectStatus(t, "Lager in FW-Gruppe", gruppeOben(t, "v_fw", f.lager, ids["Fertigung"], f.gFW), 204)
	expectStatus(t, "Lager in Netzwerk", gruppeOben(t, "v_it", f.lager, ids["IT"], f.gIT), 204)

	baum := func(user, tenant, name string, unter bool) (*knoten, string) {
		t.Helper()
		r := newDisplay(t, user, tenant, map[string]any{"name": name, "mit_untermandanten": unter})
		expectStatus(t, "anlegen "+name, r, 201)
		id := r.body["id"].(string)
		t.Cleanup(func() { owner.Exec(ctx, `DELETE FROM openwacht.displays WHERE id = $1`, id) })
		p := as(t, user).do("GET", "/api/v1/anzeigen/"+id+"/vorschau", nil)
		expectStatus(t, "Vorschau "+name, p, 200)
		var out struct {
			Baum *knoten `json:"baum"`
		}
		if err := json.Unmarshal([]byte(p.raw), &out); err != nil {
			t.Fatal(err)
		}
		return out.Baum, p.raw
	}
	it, _ := baum("v_it", "IT", "UO Wand IT", true)
	for _, n := range []string{"UO FW-Switch", "UO Lager-AP"} {
		if c := it.count(n); c != 1 {
			t.Errorf("IT: %s %d-mal", n, c)
		}
		if it.find(f.gITName, n) == nil {
			t.Errorf("IT: %s nicht in %s", n, f.gITName)
		}
	}
	fw, raw := baum("v_fw", "Fertigung", "UO Wand FW", true)
	if fw.find("UO FW-Gruppe", "UO FW-Switch") == nil || fw.find("UO FW-Gruppe", "UO Lager-AP") == nil {
		t.Errorf("Fertigung: eigene bzw. FW-Gruppe erwartet: %s", raw)
	}
	if fw.count("UO FW-Switch") != 1 || fw.count("UO Lager-AP") != 1 || strings.Contains(raw, f.gITName) {
		t.Errorf("Fertigung: doppelt oder Gruppe von IT: %s", raw)
	}
	// Anzeige von IT ohne Untermandanten zeigt die Geräte darunter nicht.
	only, _ := baum("v_it", "IT", "UO Wand IT allein", false)
	if only.count("UO FW-Switch") != 0 {
		t.Error("IT ohne Untermandanten zeigt das Gerät der Fertigung")
	}
}

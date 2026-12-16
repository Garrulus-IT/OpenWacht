// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/garrulus-it/openwacht/internal/alarm"
)

// Auswahl je Kanal (1.0.22): Ein Kanal „nur kritisch, nur Gruppe G und Gerät
// im Untermandanten“ bekommt nur das; ein Kanal ohne Auswahl alles wie bisher.
func TestKanalAuswahlVersand(t *testing.T) {
	verwaltungSetup(t)
	ctx := context.Background()
	f := newFakeNtfy()
	defer f.Close()
	cfg := vServer.cfg
	cfg.AlertTargets = alarm.NewTargets(f.URL)
	s, err := New(cfg, pool, testKey)
	if err != nil {
		t.Fatal(err)
	}
	server, _ := alarm.NormalizeServer(f.URL)

	tenant := func(name, parent string) string {
		var id string
		if err := owner.QueryRow(ctx, `INSERT INTO openwacht.tenants (parent_id, name) VALUES ($1, $2) RETURNING id::text`,
			parent, name).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	ta := tenant("Auswahl A", ids["IT"])
	tb := tenant("Auswahl B", ta)
	group := func(tid, name, parent string) string {
		var id string
		if err := owner.QueryRow(ctx, `INSERT INTO openwacht.device_groups (tenant_id, name, parent_id) VALUES ($1, $2, nullif($3, '')::uuid)
			RETURNING id::text`, tid, name, parent).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	gWichtig := group(ta, "Wichtig", "")
	gUnter := group(ta, "Kern", gWichtig)
	devices := map[string]string{}
	check := func(tid, device, grp string) string {
		var dev, id string
		if err := owner.QueryRow(ctx, `INSERT INTO openwacht.devices (tenant_id, name, group_id) VALUES ($1, $2, nullif($3, '')::uuid)
			RETURNING id::text`, tid, device, grp).Scan(&dev); err != nil {
			t.Fatal(err)
		}
		devices[device] = dev
		if err := owner.QueryRow(ctx, `INSERT INTO openwacht.checks (device_id, name, kind, target, interval_s)
			VALUES ($1, 'Ping', 'ping', '{"host":"x.lan"}', 60) RETURNING id::text`, dev).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	cCore := check(ta, "Core-Switch", gWichtig)
	cSub := check(ta, "Firewall", gUnter)
	cDrucker := check(ta, "Drucker", "")
	cNAS := check(tb, "NAS", "")
	cKopierer := check(tb, "Kopierer", "")
	channel := func(name, topic string) string {
		id, _ := newUUID()
		if _, err := owner.Exec(ctx, `INSERT INTO openwacht.alert_channels (id, tenant_id, name, server, topic, include_children)
			VALUES ($1, $2, $3, $4, $5, true)`, id, ta, name, server, topic); err != nil {
			t.Fatal(err)
		}
		return id
	}
	channel("Alles", "alles")
	chW := channel("Wichtig", "wichtig")
	t.Cleanup(func() {
		owner.Exec(ctx, `DELETE FROM openwacht.alert_channels WHERE tenant_id = $1`, ta)
		owner.Exec(ctx, `DELETE FROM openwacht.checks WHERE tenant_id IN ($1, $2)`, ta, tb)
		owner.Exec(ctx, `DELETE FROM openwacht.devices WHERE tenant_id IN ($1, $2)`, ta, tb)
		owner.Exec(ctx, `DELETE FROM openwacht.device_groups WHERE tenant_id = $1 AND parent_id IS NOT NULL`, ta)
		owner.Exec(ctx, `DELETE FROM openwacht.device_groups WHERE tenant_id = $1`, ta)
		owner.Exec(ctx, `DELETE FROM openwacht.tenants WHERE id = $1`, tb)
		owner.Exec(ctx, `DELETE FROM openwacht.tenants WHERE id = $1`, ta)
	})
	// Auswahl wie über die API: nur kritisch, Gruppe „Wichtig“ (mit
	// Untergruppe) und das NAS im Untermandanten.
	if _, err := owner.Exec(ctx, `UPDATE openwacht.alert_channels SET min_status = 'crit', scope_limited = true WHERE id = $1`, chW); err != nil {
		t.Fatal(err)
	}
	if _, err := owner.Exec(ctx, `INSERT INTO openwacht.alert_channel_scope (channel_id, group_id) VALUES ($1, $2)`, chW, gWichtig); err != nil {
		t.Fatal(err)
	}
	if _, err := owner.Exec(ctx, `INSERT INTO openwacht.alert_channel_scope (channel_id, device_id) VALUES ($1, $2)`, chW, devices["NAS"]); err != nil {
		t.Fatal(err)
	}

	record := func(id, status string) {
		t.Helper()
		for range 2 { // zwei Fehlschläge bis zum Alarm
			var ok bool
			if err := pool.QueryRow(ctx, `SELECT openwacht.check_record($1, 1, $2, 'Test', '', NULL)`, id, status).Scan(&ok); err != nil || !ok {
				t.Fatalf("check_record: %v %v", ok, err)
			}
		}
	}
	// round: welche Topics etwas bekommen und welche Geräte darin stehen.
	round := func(what string, want map[string][]string) {
		t.Helper()
		if _, err := s.alertRoundN(ctx); err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		got := f.take()
		for _, topic := range []string{"alles", "wichtig"} {
			var text string
			for _, m := range got[topic] {
				text += m.Message + "\n"
			}
			for _, dev := range want[topic] {
				if !strings.Contains(text, dev) {
					t.Errorf("%s: %s fehlt an %s (bekam %q)", what, dev, topic, text)
				}
			}
			for name := range devices {
				if strings.Contains(text, name) && !slices.Contains(want[topic], name) {
					t.Errorf("%s: %s unerwartet an %s", what, name, topic)
				}
			}
		}
	}

	record(cDrucker, "crit")
	round("Drucker außerhalb der Auswahl", map[string][]string{"alles": {"Drucker"}})
	record(cCore, "crit")
	round("Gerät in der Gruppe", map[string][]string{"alles": {"Core-Switch"}, "wichtig": {"Core-Switch"}})
	record(cSub, "crit")
	round("Gerät in der Untergruppe", map[string][]string{"alles": {"Firewall"}, "wichtig": {"Firewall"}})
	record(cNAS, "crit")
	record(cKopierer, "crit")
	round("Untermandant: gewähltes Gerät", map[string][]string{"alles": {"NAS", "Kopierer"}, "wichtig": {"NAS"}})

	// Warnung: nur an „Alles“. Wird das kritische Problem zur Warnung, geht
	// an „Wichtig“ nichts; die Entwarnung kommt, wenn es wieder OK ist.
	record(cCore, "warn")
	round("kritisch wird Warnung", map[string][]string{"alles": {"Core-Switch"}})
	record(cCore, "ok")
	round("Entwarnung", map[string][]string{"alles": {"Core-Switch"}, "wichtig": {"Core-Switch"}})
	record(cCore, "warn")
	round("neue Warnung", map[string][]string{"alles": {"Core-Switch"}})
	record(cCore, "unknown")
	round("unbekannt", map[string][]string{"alles": {"Core-Switch"}})

	// Gerät gelöscht: Die Auswahl wird nicht leer-gleich-alles, der Kanal
	// bleibt eingeschränkt.
	if _, err := owner.Exec(ctx, `DELETE FROM openwacht.alert_channel_scope WHERE channel_id = $1`, chW); err != nil {
		t.Fatal(err)
	}
	record(cKopierer, "ok")
	record(cDrucker, "ok")
	round("Auswahl leer", map[string][]string{"alles": {"Kopierer", "Drucker"}})
}

// Eskalation an einen eingeschränkten Kanal: nur, was er selbst melden würde.
func TestKanalAuswahlEskalation(t *testing.T) {
	verwaltungSetup(t)
	ctx := context.Background()
	var ta string
	if err := owner.QueryRow(ctx, `INSERT INTO openwacht.tenants (parent_id, name) VALUES ($1, 'Eskalation Auswahl') RETURNING id::text`,
		ids["IT"]).Scan(&ta); err != nil {
		t.Fatal(err)
	}
	var devIn, devOut, chFrom, chTo string
	owner.QueryRow(ctx, `INSERT INTO openwacht.devices (tenant_id, name) VALUES ($1, 'drin') RETURNING id::text`, ta).Scan(&devIn)
	owner.QueryRow(ctx, `INSERT INTO openwacht.devices (tenant_id, name) VALUES ($1, 'draußen') RETURNING id::text`, ta).Scan(&devOut)
	owner.QueryRow(ctx, `INSERT INTO openwacht.alert_channels (tenant_id, name, server, topic) VALUES ($1, 'Ziel', 'https://ntfy.example', 'z')
		RETURNING id::text`, ta).Scan(&chTo)
	owner.QueryRow(ctx, `INSERT INTO openwacht.alert_channels (tenant_id, name, server, topic, escalate_after_min, escalate_channel_id)
		VALUES ($1, 'Quelle', 'https://ntfy.example', 'q', 5, $2) RETURNING id::text`, ta, chTo).Scan(&chFrom)
	t.Cleanup(func() {
		owner.Exec(ctx, `DELETE FROM openwacht.alarms WHERE tenant_id = $1`, ta)
		owner.Exec(ctx, `DELETE FROM openwacht.alert_channels WHERE tenant_id = $1 AND escalate_channel_id IS NOT NULL`, ta)
		owner.Exec(ctx, `DELETE FROM openwacht.alert_channels WHERE tenant_id = $1`, ta)
		owner.Exec(ctx, `DELETE FROM openwacht.checks WHERE tenant_id = $1`, ta)
		owner.Exec(ctx, `DELETE FROM openwacht.devices WHERE tenant_id = $1`, ta)
		owner.Exec(ctx, `DELETE FROM openwacht.tenants WHERE id = $1`, ta)
	})
	mk := func(dev, status string) {
		var cid string
		if err := owner.QueryRow(ctx, `INSERT INTO openwacht.checks (device_id, name, kind, target, interval_s)
			VALUES ($1, 'Ping ' || $2, 'ping', '{"host":"x.lan"}', 60) RETURNING id::text`, dev, status).Scan(&cid); err != nil {
			t.Fatal(err)
		}
		if _, err := owner.Exec(ctx, `INSERT INTO openwacht.alert_state (check_id, channel_id, tenant_id, alerted, alerted_at)
			VALUES ($1, $2, $3, $4, now())`, cid, chFrom, ta, status); err != nil {
			t.Fatal(err)
		}
		if _, err := owner.Exec(ctx, `INSERT INTO openwacht.alarms (tenant_id, check_id, subject, name, status, worst, message, started_at, changed_at)
			VALUES ($1, $2, 'check', 'Ping', $3, $3, 'Test', now() - interval '1 hour', now())`, ta, cid, status); err != nil {
			t.Fatal(err)
		}
	}
	mk(devIn, "crit")
	mk(devOut, "crit")
	mk(devIn, "warn")
	count := func(what string, want int) {
		t.Helper()
		var n int
		if err := owner.QueryRow(ctx, `SELECT count(*) FROM openwacht.escalation_candidates() WHERE channel_id = $1`, chTo).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != want {
			t.Errorf("%s: %d Eskalationen, erwartet %d", what, n, want)
		}
	}
	count("ohne Auswahl", 3)
	owner.Exec(ctx, `UPDATE openwacht.alert_channels SET min_status = 'crit' WHERE id = $1`, chTo)
	count("nur kritisch", 2)
	owner.Exec(ctx, `UPDATE openwacht.alert_channels SET scope_limited = true WHERE id = $1`, chTo)
	count("eingeschränkt, leer", 0)
	owner.Exec(ctx, `INSERT INTO openwacht.alert_channel_scope (channel_id, device_id) VALUES ($1, $2)`, chTo, devIn)
	count("eingeschränkt auf drin", 1)
}

// API: Rechte, Prüfungen und Anzeige der Auswahl.
func TestKanalAuswahlAPI(t *testing.T) {
	verwaltungSetup(t)
	ctx := context.Background()
	r := newChannel(t, "v_fw", "Fertigung", map[string]any{"name": "FW Auswahl", "auch_untermandanten": true})
	expectStatus(t, "anlegen", r, 201)
	id := r.body["id"].(string)
	var gFW, gIT, dLager, dOA string
	if err := owner.QueryRow(ctx, `INSERT INTO openwacht.device_groups (tenant_id, name) VALUES ($1, 'Auswahl FW') RETURNING id::text`,
		ids["Fertigung"]).Scan(&gFW); err != nil {
		t.Fatal(err)
	}
	owner.QueryRow(ctx, `INSERT INTO openwacht.device_groups (tenant_id, name) VALUES ($1, 'Auswahl IT') RETURNING id::text`, ids["IT"]).Scan(&gIT)
	owner.QueryRow(ctx, `INSERT INTO openwacht.devices (tenant_id, name) VALUES ($1, 'Auswahl Lager') RETURNING id::text`, ids["Lager Nord"]).Scan(&dLager)
	owner.QueryRow(ctx, `INSERT INTO openwacht.devices (tenant_id, name) VALUES ($1, 'Auswahl OA') RETURNING id::text`, ids["Organisation"]).Scan(&dOA)
	t.Cleanup(func() {
		owner.Exec(ctx, `DELETE FROM openwacht.alert_channel_scope WHERE channel_id = $1`, id)
		owner.Exec(ctx, `DELETE FROM openwacht.devices WHERE id IN ($1, $2)`, dLager, dOA)
		owner.Exec(ctx, `DELETE FROM openwacht.device_groups WHERE id IN ($1, $2)`, gFW, gIT)
	})
	url := "/api/v1/alarm-kanaele/" + id + "/auswahl"
	ok := map[string]any{"stufe": "kritisch", "eingeschraenkt": true, "gruppen": []string{gFW}, "geraete": []string{dLager}}

	expectStatus(t, "Leser", as(t, "v_lz").do("PUT", url, ok), 404)
	expectStatus(t, "fremder Admin", as(t, "v_oa").do("PUT", url, ok), 404)
	expectStatus(t, "falsche Stufe", as(t, "v_fw").do("PUT", url, map[string]any{"stufe": "egal"}), 400)
	expectStatus(t, "eingeschränkt ohne Auswahl", as(t, "v_fw").do("PUT", url, map[string]any{"eingeschraenkt": true}), 400)
	expectStatus(t, "Gruppe des Elternmandanten", as(t, "v_fw").do("PUT", url,
		map[string]any{"eingeschraenkt": true, "gruppen": []string{gIT}}), 400)
	expectStatus(t, "Gerät eines fremden Mandanten", as(t, "v_fw").do("PUT", url,
		map[string]any{"eingeschraenkt": true, "geraete": []string{dOA}}), 400)
	expectStatus(t, "ungültige ID", as(t, "v_fw").do("PUT", url,
		map[string]any{"eingeschraenkt": true, "geraete": []string{"x"}}), 400)
	expectStatus(t, "speichern", as(t, "v_fw").do("PUT", url, ok), 200)

	c := channels(t, "v_fw")["FW Auswahl"]
	if c["stufe"] != "kritisch" || c["eingeschraenkt"] != true {
		t.Fatalf("Kanal: %v", c)
	}
	auswahl := c["auswahl"].([]any)
	if len(auswahl) != 2 {
		t.Fatalf("Auswahl: %v", auswahl)
	}
	// Untermandant nicht mehr eingeschlossen: Lager-Gerät bleibt gespeichert,
	// meldet aber nichts; neu hinzufügen geht nicht mehr.
	expectStatus(t, "ohne Untermandanten", as(t, "v_fw").do("PUT", "/api/v1/alarm-kanaele/"+id,
		map[string]any{"name": "FW Auswahl", "server": vNtfy.URL, "topic": "betrieb", "auch_untermandanten": false}), 200)
	expectStatus(t, "Lager ohne Untermandanten", as(t, "v_fw").do("PUT", url, ok), 400)

	// Ausschalten löscht die Auswahl.
	expectStatus(t, "ausschalten", as(t, "v_fw").do("PUT", url, map[string]any{"stufe": "alle", "eingeschraenkt": false}), 200)
	c = channels(t, "v_fw")["FW Auswahl"]
	if c["stufe"] != "alle" || c["eingeschraenkt"] != false || len(c["auswahl"].([]any)) != 0 {
		t.Errorf("nach Ausschalten: %v", c)
	}
	var n int
	owner.QueryRow(ctx, `SELECT count(*) FROM openwacht.audit_log WHERE action = 'alarmkanal.auswahl' AND details->>'kanal' = $1`, id).Scan(&n)
	if n != 2 {
		t.Errorf("Audit: %d Einträge, erwartet 2", n)
	}
}

// Ein Gerät, das in einen anderen Mandanten wandert, fällt aus jeder Auswahl.
func TestKanalAuswahlGeraetVerschoben(t *testing.T) {
	verwaltungSetup(t)
	ctx := context.Background()
	var dev, ch string
	owner.QueryRow(ctx, `INSERT INTO openwacht.devices (tenant_id, name) VALUES ($1, 'Wanderer') RETURNING id::text`, ids["Fertigung"]).Scan(&dev)
	owner.QueryRow(ctx, `INSERT INTO openwacht.alert_channels (tenant_id, name, server, topic, scope_limited)
		VALUES ($1, 'Wanderkanal', 'https://ntfy.example', 'w', true) RETURNING id::text`, ids["Fertigung"]).Scan(&ch)
	t.Cleanup(func() {
		owner.Exec(ctx, `DELETE FROM openwacht.alert_channels WHERE id = $1`, ch)
		owner.Exec(ctx, `DELETE FROM openwacht.devices WHERE id = $1`, dev)
	})
	if _, err := owner.Exec(ctx, `INSERT INTO openwacht.alert_channel_scope (channel_id, device_id) VALUES ($1, $2)`, ch, dev); err != nil {
		t.Fatal(err)
	}
	expectStatus(t, "verschieben", as(t, "v_it").do("POST", "/api/v1/geraete/"+dev+"/verschieben",
		map[string]string{"mandant_id": ids["IT"]}), 200)
	var n int
	owner.QueryRow(ctx, `SELECT count(*) FROM openwacht.alert_channel_scope WHERE channel_id = $1`, ch).Scan(&n)
	if n != 0 {
		t.Errorf("Gerät nach dem Verschieben noch in der Auswahl")
	}
}

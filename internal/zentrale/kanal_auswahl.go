// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

// Auswahl je Alarmkanal (1.0.22): Mindeststufe und Einschränkung auf Gruppen
// und Geräte. Die Auswahl wirkt in den Kandidaten der Datenbank (Migration
// 0083); die Mindeststufe für Host- und SNMP-Befunde prüft der Durchlauf
// selbst, weil die Zentrale diese Befunde erst bewertet.

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/garrulus-it/openwacht/internal/alarm"
)

// Stufen eines Kanals in der API.
const (
	stufeAlle     = "alle"     // Warnungen und Fehler (wie bisher)
	stufeKritisch = "kritisch" // nur kritische Probleme und deren Entwarnung
)

// scopeItem: eine Gruppe oder ein Gerät in der Auswahl eines Kanals.
type scopeItem struct {
	Art     string `json:"art"` // gruppe, geraet
	ID      string `json:"id"`
	Name    string `json:"name"`
	Mandant string `json:"mandant_id"`
}

// maxScopeItems: wie der Trigger in 0083.
const maxScopeItems = 500

// critOnly: Lässt ein Kanal nur kritische Probleme durch, gehen Warnungen und
// „unbekannt“ nicht an ihn. Entwarnungen gehen weiter, damit ein gemeldetes
// kritisches Problem auch wieder aufgehoben wird.
func critOnlyBlocks(status string) bool {
	return status != alarm.Crit && status != alarm.OK
}

// loadCritOnly: Kanäle, die nur kritische Probleme melden (ohne Benutzerkontext).
func loadCritOnly(ctx context.Context, tx pgx.Tx) (map[string]bool, error) {
	rows, err := tx.Query(ctx, `SELECT x::text FROM openwacht.alert_channels_crit_only() x`)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

// loadScopes liest die Auswahl der Kanäle in list (Namen nur, soweit der
// Aufrufer Gruppe bzw. Gerät sieht).
func loadScopes(ctx context.Context, tx pgx.Tx, list []channelOut) error {
	idx := map[string]int{}
	ids := make([]string, 0, len(list))
	for i := range list {
		idx[list[i].ID] = i
		ids = append(ids, list[i].ID)
		list[i].Auswahl = []scopeItem{}
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := tx.Query(ctx, `SELECT s.channel_id::text,
			CASE WHEN s.group_id IS NULL THEN 'geraet' ELSE 'gruppe' END,
			coalesce(s.group_id, s.device_id)::text, coalesce(g.name, d.name, '(nicht sichtbar)'), s.item_tenant::text
		FROM openwacht.alert_channel_scope s
		LEFT JOIN openwacht.device_groups g ON g.id = s.group_id
		LEFT JOIN openwacht.devices d ON d.id = s.device_id
		WHERE s.channel_id = ANY ($1::uuid[])
		ORDER BY 2 DESC, lower(coalesce(g.name, d.name, ''))`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var ch string
		var it scopeItem
		if err := rows.Scan(&ch, &it.Art, &it.ID, &it.Name, &it.Mandant); err != nil {
			return err
		}
		if i, ok := idx[ch]; ok {
			list[i].Auswahl = append(list[i].Auswahl, it)
		}
	}
	return rows.Err()
}

// handleChannelScope: Mindeststufe und Auswahl eines Kanals setzen (Admins des
// Mandanten des Kanals, RLS).
func (s *Server) handleChannelScope(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var in struct {
		Stufe          string   `json:"stufe"`
		Eingeschraenkt bool     `json:"eingeschraenkt"`
		Gruppen        []string `json:"gruppen"`
		Geraete        []string `json:"geraete"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	fail := func(err error) { writeDBError(w, "alarmkanal auswahl", err) }
	minStatus := ""
	switch in.Stufe {
	case stufeAlle, "":
		minStatus = alarm.Warn
	case stufeKritisch:
		minStatus = alarm.Crit
	default:
		fail(badRequest("Stufe: alle oder kritisch."))
		return
	}
	groups, devices := uniq(in.Gruppen), uniq(in.Geraete)
	if !in.Eingeschraenkt {
		groups, devices = nil, nil
	}
	for _, x := range append(append([]string{}, groups...), devices...) {
		if !uuidPattern.MatchString(x) {
			fail(badRequest("Ungültige ID."))
			return
		}
	}
	if len(groups)+len(devices) > maxScopeItems {
		fail(badRequest("Höchstens 500 Gruppen und Geräte je Kanal."))
		return
	}
	if in.Eingeschraenkt && len(groups)+len(devices) == 0 {
		fail(badRequest("Mindestens eine Gruppe oder ein Gerät wählen (oder die Einschränkung ausschalten)."))
		return
	}
	s.handle(w, r, "alarmkanal auswahl", func(ctx context.Context, tx pgx.Tx) (int, any, error) {
		var tenant string
		if err := tx.QueryRow(ctx, `SELECT tenant_id::text FROM openwacht.alert_channels
			WHERE id = $1 AND tenant_id IN (SELECT openwacht.admin_tenants()) FOR UPDATE`, id).Scan(&tenant); err != nil {
			return 0, nil, err
		}
		// Unsichtbare oder fremde Gruppen und Geräte: dieselbe Meldung wie
		// unbekannte, damit sich nichts über fremde Mandanten erfahren lässt.
		if len(groups) > 0 {
			var n int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM openwacht.device_groups WHERE id = ANY ($1::uuid[])`, groups).Scan(&n); err != nil {
				return 0, nil, err
			}
			if n != len(groups) {
				return 0, nil, badRequest("Eine gewählte Gruppe gibt es nicht (mehr).")
			}
		}
		if len(devices) > 0 {
			var n int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM openwacht.devices WHERE id = ANY ($1::uuid[])`, devices).Scan(&n); err != nil {
				return 0, nil, err
			}
			if n != len(devices) {
				return 0, nil, badRequest("Ein gewähltes Gerät gibt es nicht (mehr).")
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE openwacht.alert_channels SET min_status = $2, scope_limited = $3 WHERE id = $1`,
			id, minStatus, in.Eingeschraenkt); err != nil {
			return 0, nil, err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM openwacht.alert_channel_scope WHERE channel_id = $1`, id); err != nil {
			return 0, nil, err
		}
		if len(groups) > 0 {
			if _, err := tx.Exec(ctx, `INSERT INTO openwacht.alert_channel_scope (channel_id, group_id)
				SELECT $1, x FROM unnest($2::uuid[]) AS x`, id, groups); err != nil {
				return 0, nil, err
			}
		}
		if len(devices) > 0 {
			if _, err := tx.Exec(ctx, `INSERT INTO openwacht.alert_channel_scope (channel_id, device_id)
				SELECT $1, x FROM unnest($2::uuid[]) AS x`, id, devices); err != nil {
				return 0, nil, err
			}
		}
		stufe := stufeAlle
		if minStatus == alarm.Crit {
			stufe = stufeKritisch
		}
		details := map[string]any{"kanal": id, "stufe": stufe, "eingeschraenkt": in.Eingeschraenkt,
			"gruppen": len(groups), "geraete": len(devices)}
		if err := audit(ctx, tx, &tenant, "alarmkanal.auswahl", details); err != nil {
			return 0, nil, err
		}
		return http.StatusOK, map[string]any{"stufe": stufe, "eingeschraenkt": in.Eingeschraenkt}, nil
	})
}

// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

// Die Adresse gehört zum Gerät (1.0.22, Migration 0085): Ändert jemand sie am
// Gerät, ziehen Abfragen (SNMP, Proxmox, …) und Sensoren mit, die bisher
// dieselbe Adresse hatten. Abfragen anlegen oder ändern schreibt ihre Adresse
// umgekehrt ins Gerät (Trigger).

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// moveAddress setzt die neue Adresse in die folgenden Abfragen und Sensoren.
// Liefert, was mitgezogen ist (für das Audit-Log).
func (s *Server) moveAddress(ctx context.Context, tx pgx.Tx, device, tenant, old string, addr *string) (map[string]int, error) {
	rows, err := tx.Query(ctx, `SELECT id::text, tenant_id::text, version, host, port, coalesce(ca_pem, ''),
		secret_enc, trap_secret_enc, collector_id::text FROM openwacht.device_address_sources($1)`, device)
	if err != nil {
		return nil, moveError(err)
	}
	type src struct {
		moveSource
		collector *string
	}
	var list []src
	for rows.Next() {
		var m src
		if err := rows.Scan(&m.id, &m.tenant, &m.version, &m.host, &m.port, &m.ca, &m.secret, &m.trap, &m.collector); err != nil {
			rows.Close()
			return nil, moveError(err)
		}
		list = append(list, m)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, moveError(err)
	}
	out := map[string]int{}
	if len(list) > 0 {
		if addr == nil {
			return nil, badRequest("Die Adresse wird von den Abfragen dieses Geräts genutzt und lässt sich nicht leeren. Neue Adresse eintragen.")
		}
		ids := make([]string, len(list))
		secrets := make([][]byte, len(list))
		trapSecrets := make([][]byte, len(list))
		for i, m := range list {
			if m.collector != nil {
				guard, host, err := collectorFor(ctx, tx, *m.collector, tenant)
				if err != nil {
					return nil, err
				}
				if a, err := parseLiteral(*addr); err == nil && !guard.Allowed(a) {
					return nil, badRequest(fmt.Sprintf("Die Adresse %s liegt nicht in den Netzen, die der Sammler %s freigegeben hat (%s).",
						a, host, collectorNetsText(guard)))
				}
			} else if err := s.checkZentraleAddr(*addr); err != nil {
				return nil, err
			}
			ids[i] = m.id
			if secrets[i], trapSecrets[i], err = s.resealSourceTo(m.moveSource, m.tenant, *addr); err != nil {
				return nil, &apiError{http.StatusConflict, err.Error()}
			}
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT openwacht.device_set_address($1, $2, $3, $4::uuid[], $5::bytea[], $6::bytea[])`,
			device, old, *addr, ids, secrets, trapSecrets).Scan(&n); err != nil {
			if isPermission(err) {
				return nil, &apiError{http.StatusForbidden,
					"Die Adresse gilt auch für die Abfragen des Geräts (SNMP und andere); ändern kann sie nur ein Admin."}
			}
			return nil, moveError(err)
		}
		out["abfragen"] = n
	}
	if addr != nil {
		// Sensoren der Zentrale mit genau dieser Adresse als Ziel
		tag, err := tx.Exec(ctx, `UPDATE openwacht.checks SET target = jsonb_set(target, '{host}', to_jsonb($3::text))
			WHERE device_id = $1 AND target ->> 'host' = $2`, device, old, *addr)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() > 0 {
			if a, err := parseLiteral(*addr); err == nil && !s.guard.Allowed(a) {
				return nil, badRequest(fmt.Sprintf("Die Adresse %s ist für Sensoren der Zentrale nicht freigegeben. Freigegebene Netze: %s.",
					a, s.networksText()))
			}
			out["sensoren"] = int(tag.RowsAffected())
		}
	}
	return out, nil
}

// isPermission: Die Datenbank hat das Recht verweigert (42501).
func isPermission(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "42501"
}

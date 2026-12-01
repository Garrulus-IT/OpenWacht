// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

// Agent-Liste als CSV (1.0.17): je Agent Rechner, Mandant, Betriebssystem,
// Version, Adresse der letzten Meldung, zuletzt gemeldet und ob er gesperrt
// ist. Sichtbar ist, was der Benutzer auch in der Liste sieht (RLS). Für
// Tabellenprogramme: Semikolon, UTF-8 mit BOM, keine Formeln.

import (
	"bytes"
	"encoding/csv"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

type agentZeile struct {
	Hostname, Mandant, OS, Version, Adresse string
	ZuletztDa, Gesperrt                     *time.Time
}

func (s *Server) handleAgentCSV(w http.ResponseWriter, r *http.Request) {
	filter := r.URL.Query().Get("mandant")
	if filter != "" && !uuidPattern.MatchString(filter) {
		writeError(w, http.StatusBadRequest, "Ungültige ID.")
		return
	}
	var rows []agentZeile
	ctx := r.Context()
	err := s.withUser(ctx, sessionFrom(ctx).UserID, func(tx pgx.Tx) error {
		q, err := tx.Query(ctx, `SELECT a.hostname, t.name, coalesce(host(a.last_addr), ''), a.last_seen, a.revoked_at,
				a.snapshot->>'os', a.snapshot->>'agent'
			FROM openwacht.agents a JOIN openwacht.tenants t ON t.id = a.tenant_id
			WHERE ($1 = '' OR a.tenant_id = $1::uuid) ORDER BY lower(t.name), lower(a.hostname), a.id`, filter)
		if err != nil {
			return err
		}
		rows, err = pgx.CollectRows(q, func(row pgx.CollectableRow) (agentZeile, error) {
			var x agentZeile
			var os, ver *string
			err := row.Scan(&x.Hostname, &x.Mandant, &x.Adresse, &x.ZuletztDa, &x.Gesperrt, &os, &ver)
			if os != nil {
				x.OS = *os
			}
			if ver != nil {
				x.Version = *ver
			}
			return x, err
		})
		return err
	})
	if err != nil {
		writeDBError(w, "agents csv", err)
		return
	}
	loc := s.mailZone()
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="OpenWacht-Agents-`+s.now().In(loc).Format("2006-01-02")+`.csv"`)
	w.Write(agentCSV(rows, loc))
}

func agentCSV(rows []agentZeile, loc *time.Location) []byte {
	var buf bytes.Buffer
	buf.WriteString("\uFEFF") // Excel erkennt sonst kein UTF-8
	cw := csv.NewWriter(&buf)
	cw.Comma = ';'
	cw.Write([]string{"Rechner", "Mandant", "Betriebssystem", "Version", "Adresse", "Zuletzt gemeldet", "Gesperrt"})
	for _, x := range rows {
		cw.Write([]string{csvCell(x.Hostname), csvCell(x.Mandant), csvCell(x.OS), csvCell(x.Version), csvCell(x.Adresse),
			ts(x.ZuletztDa, loc, "02.01.2006 15:04"), ts(x.Gesperrt, loc, "02.01.2006 15:04")})
	}
	cw.Flush()
	return buf.Bytes()
}

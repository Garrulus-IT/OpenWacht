// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

// Erinnerung und Sammelmail je Alarmkanal (1.0.23, Migration 0090). Bisher
// fest: Erinnerung nach 12 Stunden, Sammelmail ab 10 Ereignissen.

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/garrulus-it/openwacht/internal/alarm"
)

type channelDelivery struct {
	remindHours *int
	summaryFrom *int
}

// loadChannelDelivery: eigene Werte der Kanäle (ohne Benutzerkontext).
func loadChannelDelivery(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}) (map[string]channelDelivery, error) {
	rows, err := q.Query(ctx, `SELECT id::text, remind_hours, summary_from FROM openwacht.alert_channels_delivery()`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]channelDelivery{}
	for rows.Next() {
		var id string
		var d channelDelivery
		if err := rows.Scan(&id, &d.remindHours, &d.summaryFrom); err != nil {
			return nil, err
		}
		out[id] = d
	}
	return out, rows.Err()
}

// summaryLimit: ab so vielen Ereignissen eine Sammelmail.
func (d *delivery) summaryLimit(channel string) int {
	if n, ok := d.summaryFrom[channel]; ok {
		return n
	}
	return alarm.SummaryLimit
}

// handleChannelSendOptions: Erinnerung und Sammelmail eines Kanals setzen
// (Admins des Mandanten des Kanals, RLS). null = Standard.
func (s *Server) handleChannelSendOptions(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var in struct {
		ErinnerungH *int `json:"erinnerung_h"`
		SammelnAb   *int `json:"sammeln_ab"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if in.ErinnerungH != nil && (*in.ErinnerungH < 0 || *in.ErinnerungH > 168) {
		writeError(w, http.StatusBadRequest, "Erinnerung: 0 (keine) bis 168 Stunden.")
		return
	}
	if in.SammelnAb != nil && (*in.SammelnAb < 2 || *in.SammelnAb > 100) {
		writeError(w, http.StatusBadRequest, "Sammelmail: ab 2 bis 100 Ereignissen.")
		return
	}
	s.handle(w, r, "alarmkanal versand", func(ctx context.Context, tx pgx.Tx) (int, any, error) {
		var tenant string
		if err := tx.QueryRow(ctx, `UPDATE openwacht.alert_channels SET remind_hours = $2, summary_from = $3
			WHERE id = $1 AND tenant_id IN (SELECT openwacht.admin_tenants()) RETURNING tenant_id::text`,
			id, in.ErinnerungH, in.SammelnAb).Scan(&tenant); err != nil {
			if err == pgx.ErrNoRows {
				return 0, nil, &apiError{http.StatusNotFound, "Kanal nicht gefunden (oder keine Admin-Rechte)."}
			}
			return 0, nil, err
		}
		if err := audit(ctx, tx, &tenant, "alarmkanal.versand", map[string]any{"kanal": id,
			"erinnerung_h": in.ErinnerungH, "sammeln_ab": in.SammelnAb}); err != nil {
			return 0, nil, err
		}
		return http.StatusOK, map[string]any{"erinnerung_h": in.ErinnerungH, "sammeln_ab": in.SammelnAb}, nil
	})
}

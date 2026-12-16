// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

// Verlauf gelöschter Sensoren, Agents und Abfragen im Hintergrund löschen
// (1.0.22, Migration 0086). Das Löschen selbst geht sofort; die Zeilen des
// Verlaufs fallen hier in Portionen, damit keine Anfrage und keine
// Transaktion lange läuft.

import (
	"context"
	"log/slog"
	"time"
)

const (
	purgeBatch = 5000             // Zeilen je Tabelle und Eintrag und Schritt
	purgeGrace = 3 * time.Hour    // so lange bleibt ein Eintrag (Nachzügler der Verdichtung)
	purgeEvery = time.Minute      // ohne Anstoß
	purgeSlice = 20 * time.Second // höchstens so lange am Stück, dann Pause
	purgeCheck = time.Minute      // leere Einträge erst danach wieder prüfen
)

// kickPurge stößt das Löschen an (nach dem Löschen eines Geräts).
func (s *Server) kickPurge() {
	select {
	case s.purgeKick <- struct{}{}:
	default:
	}
}

// PurgeHistory arbeitet die Warteschlange ab, bis jeder Eintrag ohne Verlauf
// ist (oder kürzlich so geprüft wurde) oder max verstrichen ist. Liefert die
// Zahl gelöschter Zeilen.
func (s *Server) PurgeHistory(ctx context.Context, max time.Duration) (int64, error) {
	start := time.Now()
	var total int64
	for {
		var n int64
		var processed int
		if err := s.pool.QueryRow(ctx, `SELECT deleted, processed FROM openwacht.history_purge_step($1,
			make_interval(secs => $2), make_interval(secs => $3))`,
			purgeBatch, purgeGrace.Seconds(), purgeCheck.Seconds()).Scan(&n, &processed); err != nil {
			return total, err
		}
		total += n
		if processed == 0 || time.Since(start) >= max {
			return total, nil
		}
		if n > 0 {
			select { // anderen Anfragen Luft lassen
			case <-ctx.Done():
				return total, ctx.Err()
			case <-time.After(50 * time.Millisecond):
			}
		}
	}
}

// RunHistoryPurge: Hintergrund-Schleife der Zentrale.
func (s *Server) RunHistoryPurge(ctx context.Context) {
	tick := time.NewTicker(purgeEvery)
	defer tick.Stop()
	for {
		n, err := s.PurgeHistory(ctx, purgeSlice)
		if err != nil && ctx.Err() == nil {
			slog.Warn("Verlauf gelöschter Sensoren: Löschen fehlgeschlagen", "fehler", err)
		} else if n > 0 {
			slog.Info("Verlauf gelöschter Sensoren entfernt", "zeilen", n)
		}
		if n > 0 && err == nil {
			// noch mehr da: gleich weiter, nach kurzer Pause
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Second):
			}
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-s.purgeKick:
		}
	}
}

// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"context"
	"log"
	"log/slog"
	"strings"
	"time"
)

// ServerFehlerLog: Fehlerprotokoll für http.Server. Schließt eine Gegenstelle
// die Verbindung vor dem TLS-Handshake (EOF, zurückgesetzt), ist das meist
// eine Prüfung des Ports (TCP-Sensor, Scanner); das kommt nur ins
// Debug-Protokoll. Alles andere bleibt eine Warnung.
func ServerFehlerLog(h slog.Handler) *log.Logger {
	return log.New(serverLogSchreiber{h}, "", 0)
}

type serverLogSchreiber struct{ h slog.Handler }

func (s serverLogSchreiber) Write(p []byte) (int, error) {
	msg := strings.TrimSpace(string(p))
	level := slog.LevelWarn
	if strings.Contains(msg, "TLS handshake error") &&
		(strings.HasSuffix(msg, ": EOF") || strings.HasSuffix(msg, "connection reset by peer")) {
		level = slog.LevelDebug
	}
	if s.h.Enabled(context.Background(), level) {
		r := slog.NewRecord(time.Now(), level, msg, 0)
		_ = s.h.Handle(context.Background(), r)
	}
	return len(p), nil
}

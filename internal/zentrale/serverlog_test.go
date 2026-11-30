// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

// Ein TCP-Sensor auf den Port der Zentrale öffnet die Verbindung und schließt
// sie ohne TLS. Das schrieb bei jedem Lauf „TLS handshake error … EOF“ als
// Warnung. Solche Port-Prüfungen gehören ins Debug-Protokoll; echte Fehler
// beim Handshake bleiben Warnungen.
func TestServerLogOhnePortPruefungen(t *testing.T) {
	var buf bytes.Buffer
	l := ServerFehlerLog(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo}))
	l.Print("http: TLS handshake error from 10.20.0.7:51234: EOF")
	l.Print("http: TLS handshake error from 10.20.0.7:51235: read tcp 10.20.0.1:443->10.20.0.7:51235: read: connection reset by peer")
	if buf.Len() != 0 {
		t.Errorf("Port-Prüfung als Warnung protokolliert:\n%s", buf.String())
	}
	l.Print("http: TLS handshake error from 10.20.0.8:40000: remote error: tls: bad certificate")
	if !strings.Contains(buf.String(), "bad certificate") || !strings.Contains(buf.String(), "level=WARN") {
		t.Errorf("echter Fehler fehlt:\n%s", buf.String())
	}
}

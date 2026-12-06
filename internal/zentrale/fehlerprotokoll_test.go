// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
)

// Bricht der Browser eine Anfrage ab (Seitenwechsel, Neuladen), endet die
// Datenbankabfrage mit context.Canceled. Das ist kein interner Fehler und
// gehört nicht als ERROR ins Protokoll, wo es echte Fehler verdeckt.
func TestAbgebrocheneAnfrageKeinFehlerImProtokoll(t *testing.T) {
	var buf bytes.Buffer
	alt := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(alt) })

	internalError(httptest.NewRecorder(), "sensoren", fmt.Errorf("abfrage: %w", context.Canceled))
	if strings.Contains(buf.String(), "level=ERROR") {
		t.Errorf("abgebrochene Anfrage als Fehler protokolliert: %s", buf.String())
	}
	buf.Reset()
	internalError(httptest.NewRecorder(), "sensoren", errors.New("kaputt"))
	if !strings.Contains(buf.String(), "level=ERROR") {
		t.Errorf("echter Fehler nicht als ERROR protokolliert: %s", buf.String())
	}
}

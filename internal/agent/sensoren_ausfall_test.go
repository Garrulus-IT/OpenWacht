// SPDX-License-Identifier: AGPL-3.0-only

package agent

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/garrulus-it/openwacht/internal/agentproto"
)

// Ist die Zentrale weg, versuchte der Agent alle 5 s, die Ergebnisse der
// Sensoren zu senden, und schrieb jedes Mal eine Warnung. Jetzt wächst der
// Abstand bis 5 Minuten, und gewarnt wird einmal (danach höchstens stündlich).
func TestSensorErgebnisseBeiAusfallGedrosselt(t *testing.T) {
	var anfragen atomic.Int32
	var weg atomic.Bool
	weg.Store(true)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		anfragen.Add(1)
		if weg.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	jetzt := time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)
	r := &Runner{dir: t.TempDir(), zentrale: u, client: srv.Client(), now: func() time.Time { return jetzt }}
	c := newSensorRunner(r)

	var log bytes.Buffer
	alt := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	defer slog.SetDefault(alt)

	c.pending = []agentproto.SensorResult{{ID: "00000000-0000-0000-0000-000000000001", Revision: 1, Status: "ok"}}
	// 10 Minuten im Takt von 5 s
	for i := 0; i < 120; i++ {
		c.flush(context.Background())
		jetzt = jetzt.Add(5 * time.Second)
	}
	if n := anfragen.Load(); n > 10 {
		t.Errorf("%d Sendeversuche in 10 Minuten (erwartet höchstens 10)", n)
	}
	if n := strings.Count(log.String(), "nicht gesendet"); n != 1 {
		t.Errorf("%d Warnungen in 10 Minuten (erwartet 1):\n%s", n, log.String())
	}

	// Zentrale wieder da: spätestens nach 5 Minuten gesendet, mit Hinweis.
	weg.Store(false)
	for i := 0; i < 61 && len(c.pending) > 0; i++ {
		c.flush(context.Background())
		jetzt = jetzt.Add(5 * time.Second)
	}
	if len(c.pending) != 0 {
		t.Fatal("nach dem Ausfall nicht gesendet")
	}
	if !strings.Contains(log.String(), "wieder gesendet") {
		t.Errorf("kein Hinweis nach dem Ausfall:\n%s", log.String())
	}
}

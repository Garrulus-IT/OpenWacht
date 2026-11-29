// SPDX-License-Identifier: AGPL-3.0-only

package agent

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/garrulus-it/openwacht/internal/agentproto"
)

// TestVerbindungstestVerbrauchtTokenNicht: Der Test prüft TLS und CA, ohne
// das Token einzulösen; ein Token mit einer Nutzung registriert danach noch.
func TestVerbindungstestVerbrauchtTokenNicht(t *testing.T) {
	z := startZentrale(t, 30*24*time.Hour)
	ctx := context.Background()
	tok := z.token(t, 1)
	for i := 0; i < 3; i++ {
		if err := Verbindungstest(ctx, z.url, tok); err != nil {
			t.Fatalf("Verbindungstest: %v", err)
		}
	}
	if _, err := Register(ctx, filepath.Join(t.TempDir(), "a"), z.url, tok, "testhost", false); err != nil {
		t.Fatalf("Token nach dem Test verbraucht: %v", err)
	}
	// Token einer anderen CA: Fehler „passt nicht“
	fremd, _, _ := agentproto.NewToken(strings.Repeat("A", 43))
	if err := Verbindungstest(ctx, z.url, fremd); !FremdeZentrale(err) {
		t.Errorf("fremde CA: %v", err)
	}
	// nicht erreichbar
	if err := Verbindungstest(ctx, "https://127.0.0.1:1", tok); err == nil || FremdeZentrale(err) {
		t.Errorf("Port zu: %v", err)
	}
	if err := Verbindungstest(ctx, "http://127.0.0.1:1", tok); err == nil {
		t.Error("http angenommen")
	}
}

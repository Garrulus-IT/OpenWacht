// SPDX-License-Identifier: AGPL-3.0-only

package setup

import (
	"strings"
	"testing"
)

// Nach dem Entfernen gibt es openwacht-desktop nicht mehr: Der Hinweis auf
// der Seite „Entfernt“ darf den Befehl nicht mehr empfehlen.
func TestHinweisNachDemEntfernenOhneBefehl(t *testing.T) {
	for _, s := range []Sprache{Deutsch, Englisch} {
		h := s.T("d_je_benutzer_danach")
		if strings.Contains(h, "»") || strings.Contains(h, "openwacht-desktop entfernen") {
			t.Errorf("Hinweis nach dem Entfernen: %q", h)
		}
	}
}

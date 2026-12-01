// SPDX-License-Identifier: AGPL-3.0-only

package agent

import (
	"strings"
	"testing"
)

// Die Aufnahme in die Gruppe bricht die Einrichtung nie ab; auf einem
// Domänencontroller („Falscher Parameter“) gibt es einen Hinweis.
func TestPerfGruppeHinweis(t *testing.T) {
	for _, code := range []uint32{0, 1378} {
		if h := perfGruppeHinweis("Systemmonitorbenutzer", code, ""); h != "" {
			t.Errorf("Code %d: %q, erwartet kein Hinweis", code, h)
		}
	}
	h := perfGruppeHinweis("Systemmonitorbenutzer", 87, "Falscher Parameter.")
	if !strings.HasPrefix(h, "Hinweis: ") || !strings.Contains(h, "Domänencontroller") || !strings.Contains(h, "Systemmonitorbenutzer") {
		t.Errorf("Code 87: %q", h)
	}
	if h := perfGruppeHinweis("Gruppe", 5, "Zugriff verweigert"); !strings.Contains(h, "Zugriff verweigert") || strings.Contains(h, "Domänencontroller") {
		t.Errorf("Code 5: %q", h)
	}
}

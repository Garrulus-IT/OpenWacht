// SPDX-License-Identifier: AGPL-3.0-only

package snmp

import (
	"strings"
	"testing"
)

// Ein bereinigter Text muss bereinigt bleiben: Die Zentrale prüft Werte eines
// Sammlers mit derselben Funktion (ValidateCollected). Schnitt die Kürzung
// mitten nach einem Leerzeichen ab, blieb es am Ende stehen, und derselbe
// Text fiel bei der Prüfung durch.
func TestCleanBleibtBereinigt(t *testing.T) {
	for _, in := range []string{
		strings.Repeat("a", MaxText-1) + " b",
		strings.Repeat("a", MaxText-1) + "\tb",
		strings.Repeat("ä", MaxText-1) + "  " + strings.Repeat("b", 20),
		" x ",
		"",
	} {
		einmal := clean(in, MaxText)
		if zweimal := clean(einmal, MaxText); zweimal != einmal {
			t.Errorf("clean ist nicht stabil: %q wird zu %q", einmal, zweimal)
		}
		if strings.HasSuffix(einmal, " ") {
			t.Errorf("bereinigter Text endet mit Leerzeichen: %q", einmal)
		}
	}
}

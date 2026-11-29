// SPDX-License-Identifier: AGPL-3.0-only

package setup

import "testing"

func TestMSIFortschritt(t *testing.T) {
	var zuletzt float64
	l := &msiLauf{r: MSIRueckmeldung{Fortschritt: func(a float64) { zuletzt = a }}, vorwaerts: true}
	l.fortschritt("1: 0 2: 1000 3: 0 4: 1")
	l.fortschritt("1: 2 2: 250 3: 0")
	if zuletzt != 0.25 {
		t.Errorf("%v", zuletzt)
	}
	l.fortschritt("1: 3 2: 1000")
	l.fortschritt("1: 2 2: 750")
	if zuletzt != 0.5 {
		t.Errorf("%v", zuletzt)
	}
	l.fortschritt("1: 2 2: 99999")
	if zuletzt != 1 {
		t.Errorf("über 1: %v", zuletzt)
	}
	l.fortschritt("kaputt")
	l.fortschritt("1: 0 2: 100 3: 1") // rückwärts (Zurücknehmen)
	l.fortschritt("1: 2 2: 30")
	if zuletzt != 0.7 {
		t.Errorf("rückwärts: %v", zuletzt)
	}
}

// SPDX-License-Identifier: AGPL-3.0-only

package setup

import (
	"strconv"
	"strings"
)

// MSIRueckmeldung: Fortschritt (0..1), Aktion und Meldungen des Installers;
// Abbruch fragt das Setup bei jeder Meldung.
type MSIRueckmeldung struct {
	Fortschritt func(anteil float64)
	Aktion      func(text string)
	Meldung     func(text string)
	Abbruch     func() bool
}

type msiLauf struct {
	r              MSIRueckmeldung
	gesamt, fertig int
	vorwaerts      bool
	schritt        int
	proTick        bool
}

// fortschritt wertet „1: a 2: b 3: c 4: d“ aus (Windows-Installer-SDK,
// INSTALLMESSAGE_PROGRESS).
func (l *msiLauf) fortschritt(s string) {
	f := map[int]int{}
	teile := strings.Fields(s)
	for i := 0; i+1 < len(teile); i += 2 {
		k, e1 := strconv.Atoi(strings.TrimSuffix(teile[i], ":"))
		v, e2 := strconv.Atoi(teile[i+1])
		if e1 == nil && e2 == nil {
			f[k] = v
		}
	}
	switch f[1] {
	case 0: // zurücksetzen: Gesamtzahl der Ticks
		l.gesamt, l.vorwaerts, l.fertig = f[2], f[3] == 0, 0
		if !l.vorwaerts {
			l.fertig = l.gesamt
		}
	case 1: // Aktion: Ticks je ActionData
		l.schritt, l.proTick = f[2], f[3] == 1
		return
	case 2: // Fortschritt
		if l.vorwaerts {
			l.fertig += f[2]
		} else {
			l.fertig -= f[2]
		}
	case 3:
		l.gesamt += f[2]
	}
	if l.gesamt > 0 && l.r.Fortschritt != nil {
		l.r.Fortschritt(min(max(float64(l.fertig)/float64(l.gesamt), 0), 1))
	}
}

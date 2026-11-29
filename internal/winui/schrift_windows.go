// SPDX-License-Identifier: AGPL-3.0-only

package winui

import (
	"unsafe"

	"github.com/garrulus-it/openwacht/internal/desktop"
)

var schriftDaten [][]byte // bleiben für die Laufzeit geladen

// SchriftenLaden macht D-DIN und JetBrains Mono für diesen Prozess verfügbar.
func SchriftenLaden() {
	for _, b := range desktop.Schriften() {
		var n uint32
		pAddFontMemResourceEx.Call(uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), 0, uintptr(unsafe.Pointer(&n)))
		schriftDaten = append(schriftDaten, b)
	}
}

// Schriften: alle Größen der Skala (Pixel bei 96 dpi: 13, 16, 20, 25; nur
// 400 und 700), dazu JetBrains Mono 13 und 12 für Nebentext der Setups.
type Schriften struct {
	T12, T13, T13b, T16, T16b, T20, T20b, T25b, M13 uintptr
	Dpi                                             int32
}

// NeueSchrift legt D-DIN (bzw. JetBrains Mono) in px bei dpi an.
func NeueSchrift(dpi, px, gewicht int32, mono bool) uintptr {
	name := "D-DIN"
	if mono {
		name = "JetBrains Mono"
	}
	h, _, _ := pCreateFontW.Call(uintptr(-px*dpi/96), 0, 0, 0, uintptr(gewicht), 0, 0, 0, 1, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(UTF16(name))))
	return h
}

// Setzen legt alle Schriften für dpi neu an.
func (s *Schriften) Setzen(dpi int32) {
	s.Frei()
	s.Dpi = dpi
	s.T12 = NeueSchrift(dpi, 12, fwNormal, false)
	s.T13, s.T13b = NeueSchrift(dpi, 13, fwNormal, false), NeueSchrift(dpi, 13, fwBold, false)
	s.T16, s.T16b = NeueSchrift(dpi, 16, fwNormal, false), NeueSchrift(dpi, 16, fwBold, false)
	s.T20, s.T20b = NeueSchrift(dpi, 20, fwNormal, false), NeueSchrift(dpi, 20, fwBold, false)
	s.T25b = NeueSchrift(dpi, 25, fwBold, false)
	s.M13 = NeueSchrift(dpi, 13, fwNormal, true)
}

// Frei gibt die Schriften zurück.
func (s *Schriften) Frei() {
	for _, h := range []uintptr{s.T12, s.T13, s.T13b, s.T16, s.T16b, s.T20, s.T20b, s.T25b, s.M13} {
		if h != 0 {
			pDeleteObject.Call(h)
		}
	}
}

// SPDX-License-Identifier: AGPL-3.0-only

package snmp

import (
	"slices"

	"github.com/garrulus-it/openwacht/internal/kennung"
)

const (
	oidIfPhysAddress        = "1.3.6.1.2.1.2.2.1.6"
	oidEntPhysicalClass     = "1.3.6.1.2.1.47.1.1.1.1.5"
	oidEntPhysicalSerialNum = "1.3.6.1.2.1.47.1.1.1.1.11"
	oidPrtSerialNumber      = "1.3.6.1.2.1.43.5.1.1.17.1"
	oidSynoSerialNumber     = "1.3.6.1.4.1.6574.1.5.2.0"

	entClassChassis = 3
	// Gehäuse stehen in der Tabelle vorn; mehr Zeilen liest die Suche nicht.
	maxEntRows = 64
)

// serial liest die Seriennummer des Gehäuses aus der ENTITY-MIB, bei Druckern
// und Synology aus deren eigener. Freiwillig: Fehlt sie, bleibt das Feld leer.
// Bei einem Stapel zählt das erste Gehäuse.
func (s *session) serial(snap *Snapshot) {
	oids := []string{oidPrtSerialNumber, oidSynoSerialNumber}
	klasse, order, _ := s.column(oidEntPhysicalClass, maxEntRows)
	for _, idx := range order {
		if n, ok := klasse[idx].int(); ok && n == entClassChassis && len(oids) < 10 {
			oids = slices.Insert(oids, len(oids)-2, oidEntPhysicalSerialNum+"."+idx)
		}
	}
	v, err := s.get(oids...)
	if err != nil {
		return
	}
	for _, o := range oids {
		if t, ok := v[o].text(); ok {
			if snap.Serial = kennung.Seriennummer(t); snap.Serial != "" {
				return
			}
		}
	}
}

// KeepSerial: Fehlt die Seriennummer in dieser Abfrage (Zeitgrenze, Paket
// verloren), gilt die vorige weiter, solange es dasselbe Gerät ist.
func KeepSerial(cur, prev *Snapshot) {
	if prev != nil && cur.Serial == "" && cur.System.ObjectID == prev.System.ObjectID && cur.System.Name == prev.System.Name {
		cur.Serial = prev.Serial
	}
}

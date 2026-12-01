// SPDX-License-Identifier: AGPL-3.0-only

package agent

import "fmt"

// Rückgaben von NetLocalGroupAddMembers, die hier eine Rolle spielen.
const (
	errMemberInAlias    = 1378 // ERROR_MEMBER_IN_ALIAS: schon Mitglied
	errInvalidParameter = 87   // ERROR_INVALID_PARAMETER
)

// perfGruppeHinweis macht aus der Rückgabe der Aufnahme in die Gruppe der
// Leistungsüberwachungsbenutzer einen Hinweis für die Ausgabe; leer heißt
// aufgenommen oder schon Mitglied.
//
// Die Aufnahme darf die Einrichtung nicht abbrechen (1.0.17): Ohne sie
// fehlen nur Leistungsindikatoren. Auf einem Domänencontroller gibt es die
// Gruppe nur im Verzeichnis, und dort nimmt Windows das virtuelle Dienstkonto
// nicht auf („Falscher Parameter“); der Agent ließ sich deshalb auf
// Domänencontrollern gar nicht einrichten.
func perfGruppeHinweis(gruppe string, code uint32, text string) string {
	switch code {
	case 0, errMemberInAlias:
		return ""
	case errInvalidParameter:
		return fmt.Sprintf("Hinweis: Das Dienstkonto ließ sich nicht in die Gruppe %s aufnehmen (%s). Das ist auf "+
			"Domänencontrollern so: Die Gruppe liegt dort im Verzeichnis und nimmt Dienstkonten nicht auf. Der Agent läuft; "+
			"Sensoren der Art Leistungsindikator können dort „kein Zugriff“ melden.", gruppe, text)
	}
	return fmt.Sprintf("Hinweis: Das Dienstkonto ließ sich nicht in die Gruppe %s aufnehmen (%s). Der Agent läuft; "+
		"Sensoren der Art Leistungsindikator können „kein Zugriff“ melden.", gruppe, text)
}

// SPDX-License-Identifier: AGPL-3.0-only

// Package setup enthält, was die beiden Setup-Programme (Agent und
// Desktop-App) gemeinsam haben: Texte auf Deutsch und Englisch, Versionen
// und die Beurteilung einer vorhandenen Installation, die Bilder und auf
// Windows das Fenster des Assistenten und die Systemaufrufe.
//
// Die Setup-Programme laufen mit Administratorrechten (Manifest
// requireAdministrator). Deshalb öffnet das Fenster nichts für den Benutzer
// (keine Links, keine Dateiauswahl, keine Hilfe im Browser) und führt nie
// einen Pfad aus, der aus der Registry kommt.
package setup

import (
	"fmt"
	"strings"
)

// Sprache der Oberfläche: Deutsch bei einer deutschen Windows-Oberfläche,
// sonst Englisch.
type Sprache int

const (
	Englisch Sprache = iota
	Deutsch
)

// SpracheAus wählt die Sprache nach der LANGID von GetUserDefaultUILanguage
// (Hauptsprache Deutsch = 0x07, gleich welches Land).
func SpracheAus(langid uint16) Sprache {
	if langid&0x3ff == 0x07 {
		return Deutsch
	}
	return Englisch
}

// T liefert den Text zum Schlüssel in der Sprache s, mit Platzhaltern wie
// fmt.Sprintf. Ein fehlender Schlüssel ist ein Programmfehler (Test
// TestTexteVollstaendig) und erscheint sichtbar als »schlüssel«.
func (s Sprache) T(schluessel string, args ...any) string {
	t, ok := texte[schluessel]
	if !ok {
		return "»" + schluessel + "«"
	}
	v := t.en
	if s == Deutsch {
		v = t.de
	}
	if len(args) > 0 {
		return fmt.Sprintf(v, args...)
	}
	return v
}

// Kuerzel liefert den Buchstaben nach „&“ (Alt-Kürzel) in Kleinschrift, sonst 0.
func Kuerzel(text string) rune {
	i := strings.IndexByte(text, '&')
	if i < 0 || i+1 >= len(text) || text[i+1] == '&' {
		return 0
	}
	r := []rune(strings.ToLower(text[i+1:]))
	return r[0]
}

// OhneKuerzel entfernt das „&“ (für Text ohne Unterstreichung).
func OhneKuerzel(text string) string {
	return strings.Replace(text, "&", "", 1)
}

// BisNullText kürzt s vor einem Nullzeichen (für Windows-Zeichenketten).
func BisNullText(s string) string {
	if i := strings.IndexByte(s, 0); i >= 0 {
		return s[:i]
	}
	return s
}

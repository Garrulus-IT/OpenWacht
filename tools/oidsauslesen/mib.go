// SPDX-License-Identifier: AGPL-3.0-only

package main

// MIB-Dateien lesen (SMIv1/SMIv2), so weit es für Namen reicht: Wertzuweisungen
// „name OBJECT-TYPE … ::= { eltern 5 }“ und „name OBJECT IDENTIFIER ::= …“,
// dazu UNITS, DESCRIPTION und Aufzählungen (SYNTAX INTEGER { up(1), … }, auch
// über TEXTUAL-CONVENTION). Kein vollständiger SMI-Parser: Was er nicht
// versteht, überspringt er. Mehrere Dateien werden gemeinsam aufgelöst, weil
// Module voneinander importieren.

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// MaxMIBDatei: größte MIB-Datei (die größten Hersteller-MIBs haben wenige MB).
const MaxMIBDatei = 16 << 20

type token struct {
	s     string
	text  bool // Zeichenkette in Anführungszeichen
	zeile int
}

func zerlegen(src string) []token {
	var t []token
	zeile := 1
	r := []rune(src)
	for i := 0; i < len(r); {
		c := r[i]
		switch {
		case c == '\n':
			zeile++
			i++
		case unicode.IsSpace(c):
			i++
		case c == '-' && i+1 < len(r) && r[i+1] == '-':
			// Kommentar bis Zeilenende oder bis zum nächsten „--“
			i += 2
			for i < len(r) && r[i] != '\n' {
				if r[i] == '-' && i+1 < len(r) && r[i+1] == '-' {
					i += 2
					break
				}
				i++
			}
		case c == '"':
			j := i + 1
			for j < len(r) && r[j] != '"' {
				if r[j] == '\n' {
					zeile++
				}
				j++
			}
			t = append(t, token{s: string(r[i+1 : min(j, len(r))]), text: true, zeile: zeile})
			i = j + 1
		case c == ':' && i+2 < len(r) && r[i+1] == ':' && r[i+2] == '=':
			t = append(t, token{s: "::=", zeile: zeile})
			i += 3
		case c == '{' || c == '}' || c == '(' || c == ')' || c == ',' || c == ';' || c == '|' || c == '[' || c == ']':
			t = append(t, token{s: string(c), zeile: zeile})
			i++
		default:
			j := i
			for j < len(r) && (unicode.IsLetter(r[j]) || unicode.IsDigit(r[j]) || r[j] == '-' || r[j] == '_' || r[j] == '.') {
				if r[j] == '-' && j+1 < len(r) && r[j+1] == '-' {
					break
				}
				j++
			}
			if j == i {
				j++ // unbekanntes Zeichen überspringen
			} else {
				t = append(t, token{s: string(r[i:j]), zeile: zeile})
			}
			i = j
		}
	}
	return t
}

// Makros, deren Werte eine OID zuweisen.
var oidMakros = map[string]bool{
	"OBJECT-TYPE": true, "MODULE-IDENTITY": true, "OBJECT-IDENTITY": true, "NOTIFICATION-TYPE": true,
	"OBJECT-GROUP": true, "NOTIFICATION-GROUP": true, "MODULE-COMPLIANCE": true, "AGENT-CAPABILITIES": true,
}

// MIBDef ist eine Definition vor dem Auflösen.
type mibDef struct {
	name, modul   string
	eltern        string
	nummern       []int
	text, einheit string
	werte         map[int]string
	typ           string // SYNTAX-Typname (für Aufzählungen aus TCs)
}

// MIBInhalt: Ergebnis einer Datei.
type MIBInhalt struct {
	Modul string
	defs  []mibDef
	typen map[string]map[int]string
}

var modulName = regexp.MustCompile(`^[A-Z][A-Za-z0-9-]*$`)

func istWertname(s string) bool {
	return s != "" && unicode.IsLower([]rune(s)[0])
}

// MIBLesen zerlegt eine MIB-Datei.
func MIBLesen(src string) (*MIBInhalt, error) {
	if len(src) > MaxMIBDatei {
		return nil, errors.New("Datei zu groß")
	}
	t := zerlegen(src)
	m := &MIBInhalt{typen: map[string]map[int]string{}}
	for i := 0; i+1 < len(t); i++ {
		if m.Modul == "" && i+2 < len(t) && t[i+1].s == "DEFINITIONS" && modulName.MatchString(t[i].s) {
			m.Modul = t[i].s
		}
		switch {
		case t[i].s == "IMPORTS" && !t[i].text:
			for i < len(t) && t[i].s != ";" {
				i++
			}
		case t[i].s == "MACRO" && !t[i].text:
			for i < len(t) && t[i].s != "END" {
				i++
			}
		case !t[i].text && istWertname(t[i].s) && oidMakros[t[i+1].s]:
			d, weiter := makroLesen(t, i)
			if d != nil {
				d.modul = m.Modul
				m.defs = append(m.defs, *d)
			}
			i = weiter
		case !t[i].text && istWertname(t[i].s) && t[i+1].s == "OBJECT" && i+4 < len(t) && t[i+2].s == "IDENTIFIER" && t[i+3].s == "::=":
			if eltern, nr, weiter, ok := oidWert(t, i+4); ok {
				m.defs = append(m.defs, mibDef{name: t[i].s, modul: m.Modul, eltern: eltern, nummern: nr})
				i = weiter
			}
		case !t[i].text && unicode.IsUpper([]rune(t[i].s)[0]) && t[i+1].s == "::=" && i+2 < len(t):
			// Typ: TEXTUAL-CONVENTION oder direkte Zuweisung mit Aufzählung
			j := i + 2
			ende := min(len(t), j+400)
			if t[j].s == "TEXTUAL-CONVENTION" {
				for j < ende && t[j].s != "SYNTAX" {
					j++
				}
				j++
			}
			if w, _ := aufzaehlung(t, j); w != nil {
				m.typen[t[i].s] = w
			}
		}
	}
	if m.Modul == "" {
		return nil, errors.New("keine MIB-Datei (DEFINITIONS ::= BEGIN fehlt)")
	}
	return m, nil
}

// aufzaehlung liest „INTEGER { up(1), down(2) }“ ab Position j.
func aufzaehlung(t []token, j int) (map[int]string, int) {
	if j+1 >= len(t) || (t[j].s != "INTEGER" && t[j].s != "Integer32" && t[j].s != "BITS") || t[j+1].s != "{" {
		return nil, j
	}
	w := map[int]string{}
	k := j + 2
	for ; k+3 < len(t) && t[k].s != "}"; k++ {
		if t[k+1].s == "(" && t[k+3].s == ")" {
			if n, err := strconv.Atoi(t[k+2].s); err == nil {
				w[n] = t[k].s
			}
			k += 3
		}
	}
	if t[j].s == "BITS" {
		return nil, k
	}
	return w, k
}

// oidWert liest „{ eltern 1 2 }“ oder „{ iso(1) org(3) 6 }“ ab Position j.
func oidWert(t []token, j int) (string, []int, int, bool) {
	if j >= len(t) || t[j].s != "{" {
		return "", nil, j, false
	}
	eltern := ""
	var nr []int
	k := j + 1
	for ; k < len(t) && t[k].s != "}"; k++ {
		s := t[k].s
		if n, err := strconv.Atoi(s); err == nil {
			if eltern == "" && len(nr) == 0 {
				eltern = "."
			}
			nr = append(nr, n)
			continue
		}
		if k+3 < len(t) && t[k+1].s == "(" && t[k+3].s == ")" {
			n, err := strconv.Atoi(t[k+2].s)
			if err != nil {
				return "", nil, k, false
			}
			if eltern == "" && len(nr) == 0 {
				// „iso(1)“ am Anfang: absolute Nummer
				eltern = "."
			}
			nr = append(nr, n)
			k += 3
			continue
		}
		if eltern != "" || len(nr) > 0 {
			return "", nil, k, false
		}
		eltern = s
	}
	if eltern == "" || len(nr) == 0 || k >= len(t) {
		return "", nil, k, false
	}
	return eltern, nr, k, true
}

// makroLesen liest eine Makro-Definition ab dem Namen bis zum OID-Wert.
func makroLesen(t []token, i int) (*mibDef, int) {
	d := &mibDef{name: t[i].s}
	makro := t[i+1].s
	j := i + 2
	for ; j < len(t); j++ {
		s := t[j]
		if s.text {
			continue
		}
		switch s.s {
		case "::=":
			eltern, nr, weiter, ok := oidWert(t, j+1)
			if !ok {
				return nil, j
			}
			d.eltern, d.nummern = eltern, nr
			return d, weiter
		case "SYNTAX":
			if makro != "OBJECT-TYPE" || j+1 >= len(t) {
				continue
			}
			if w, weiter := aufzaehlung(t, j+1); w != nil {
				d.werte = w
				j = weiter
			} else {
				d.typ = t[j+1].s
			}
		case "UNITS":
			if j+1 < len(t) && t[j+1].text {
				d.einheit = strings.TrimSpace(t[j+1].s)
			}
		case "DESCRIPTION":
			if j+1 < len(t) && t[j+1].text && d.text == "" {
				d.text = kurztext(t[j+1].s)
			}
		}
		// Sicherheitsnetz: nächste Definition erreicht, ohne ::= (kaputte Datei)
		if j+1 < len(t) && oidMakros[t[j+1].s] && j > i+2 && istWertname(s.s) {
			return nil, j - 1
		}
	}
	return nil, j
}

// kurztext: Beschreibung in einer Zeile, höchstens 400 Zeichen.
func kurztext(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 400 {
		s = string(r[:400]) + " …"
	}
	return s
}

// Wurzeln, auf die sich MIB-Dateien beziehen, ohne sie zu definieren.
var wurzeln = map[string]string{
	"iso": "1", "ccitt": "0", "joint-iso-ccitt": "2", "org": "1.3", "dod": "1.3.6", "internet": "1.3.6.1",
	"directory": "1.3.6.1.1", "mgmt": "1.3.6.1.2", "mib-2": "1.3.6.1.2.1", "transmission": "1.3.6.1.2.1.10",
	"experimental": "1.3.6.1.3", "private": "1.3.6.1.4", "enterprises": "1.3.6.1.4.1", "security": "1.3.6.1.5",
	"snmpV2": "1.3.6.1.6", "snmpDomains": "1.3.6.1.6.1", "snmpProxys": "1.3.6.1.6.2", "snmpModules": "1.3.6.1.6.3",
	"zeroDotZero": "0.0", "ieee802dot1mibs": "1.0.8802.1.1",
}

// Laden fügt die Definitionen mehrerer Dateien hinzu und liefert, wie viele
// Namen aufgelöst wurden und welche Eltern unbekannt blieben (fehlende Dateien).
func (n *Namen) Laden(inhalte []*MIBInhalt) (int, []string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.oidVon == nil {
		n.oidVon = map[string]string{}
		for k, v := range wurzeln {
			n.oidVon[k] = v
		}
		for oid, e := range n.nachOID {
			if _, schon := n.oidVon[e.Name]; !schon {
				n.oidVon[e.Name] = oid
			}
		}
		n.typen = map[string]map[int]string{}
	}
	offen := append([]mibDef(nil), n.offen...)
	for _, m := range inhalte {
		for k, v := range m.typen {
			n.typen[k] = v
		}
		offen = append(offen, m.defs...)
	}
	neu := 0
	for len(offen) > 0 {
		var rest []mibDef
		for _, d := range offen {
			basis := ""
			if d.eltern != "." {
				b, ok := n.oidVon[d.eltern]
				if !ok {
					rest = append(rest, d)
					continue
				}
				basis = b
			}
			oid := basis
			for _, x := range d.nummern {
				if oid != "" {
					oid += "."
				}
				oid += strconv.Itoa(x)
			}
			n.oidVon[d.name] = oid
			e := &Eintrag{Name: d.name, Modul: d.modul, Text: d.text, Einheit: d.einheit, Werte: d.werte}
			if e.Werte == nil && d.typ != "" {
				e.Werte = n.typen[d.typ]
			}
			if alt, ok := n.nachOID[oid]; ok && alt.Name == e.Name {
				// eingebauten Eintrag ergänzen, nicht ersetzen
				if e.Text == "" {
					e.Text = alt.Text
				}
				if e.Werte == nil {
					e.Werte = alt.Werte
				}
				if e.Einheit == "" {
					e.Einheit = alt.Einheit
				}
			}
			if alt, ok := n.nachOID[oid]; !ok || alt.Modul != d.modul {
				n.module[d.modul]++
			}
			n.nachOID[oid] = e
			neu++
		}
		if len(rest) == len(offen) {
			break
		}
		offen = rest
	}
	fehlend := map[string]bool{}
	for _, d := range offen {
		fehlend[d.eltern] = true
	}
	var f []string
	for k := range fehlend {
		f = append(f, k)
	}
	n.offen = offen
	return neu, f
}

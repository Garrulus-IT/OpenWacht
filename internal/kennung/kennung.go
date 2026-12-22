// SPDX-License-Identifier: AGPL-3.0-only

// Package kennung bereinigt Seriennummern und MAC-Adressen eines Geräts.
// Damit erkennt ein Inventar dasselbe Gerät wieder, ohne über Namen zu raten.
// Agent, SNMP-Abfrage und Zentrale nutzen dieselben Regeln.
package kennung

import (
	"errors"
	"net"
	"regexp"
	"slices"
	"strings"
)

// MaxMACs: so viele MAC-Adressen trägt ein Gerät höchstens.
const MaxMACs = 128

var serialRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 ._:/#+-]{1,62}[A-Za-z0-9]$`)

// Platzhalter, die Hersteller statt einer Seriennummer eintragen.
var platzhalter = []string{"to be filled by o.e.m.", "default string", "system serial number", "not specified", "not applicable",
	"not available", "none", "n/a", "unknown", "oem", "o.e.m.", "serial number", "chassis serial number", "123456789",
	"0123456789", "1234567890", "not settable", "invalid", "empty", "no asset information"}

// Seriennummer liefert die bereinigte Seriennummer oder "", wenn der Text
// keine ist (Platzhalter, lauter gleiche Zeichen, Steuerzeichen).
func Seriennummer(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if !serialRE.MatchString(s) || slices.Contains(platzhalter, strings.ToLower(s)) {
		return ""
	}
	if strings.Trim(s, s[:1]+" .:-/") == "" {
		return ""
	}
	return s
}

// MAC liefert die Adresse als „aa:bb:cc:dd:ee:ff“ oder "": keine 6 Byte, leer,
// Gruppenadresse oder lokal vergeben (Container, Zufallsadressen im WLAN).
func MAC(b []byte) string {
	if len(b) != 6 || b[0]&3 != 0 || b[0]|b[1]|b[2]|b[3]|b[4]|b[5] == 0 || b[0]|b[1]|b[2] == 0 {
		return ""
	}
	return net.HardwareAddr(b).String()
}

// Sortiert: ohne leere und doppelte, sortiert, höchstens MaxMACs.
func Sortiert(macs []string) []string {
	macs = slices.DeleteFunc(slices.Clone(macs), func(m string) bool { return m == "" })
	slices.Sort(macs)
	macs = slices.Compact(macs)
	return macs[:min(len(macs), MaxMACs)]
}

// Pruefe lehnt ab, was nicht schon bereinigt ist (Daten eines Agents).
func Pruefe(serial string, macs []string) error {
	if serial != "" && Seriennummer(serial) != serial {
		return errors.New("seriennummer: ungültig")
	}
	if !slices.Equal(Sortiert(macs), macs) {
		return errors.New("macs: unsortiert, doppelt oder zu viele")
	}
	for _, m := range macs {
		if b, err := net.ParseMAC(m); err != nil || MAC(b) != m {
			return errors.New("macs: ungültig")
		}
	}
	return nil
}

// SMBIOSSerial liest die Seriennummer aus einer SMBIOS-Tabelle: „System“
// (Typ 1), sonst „Gehäuse“ (Typ 3).
func SMBIOSSerial(t []byte) string {
	system, gehaeuse := "", ""
	for len(t) >= 4 {
		typ, n := t[0], int(t[1])
		if n < 4 || n > len(t) {
			break
		}
		kopf, rest := t[:n], t[n:]
		// Texte hinter dem Kopf: durch 0 getrennt, zwei 0 am Ende.
		var texte []string
		for {
			i := slices.Index(rest, 0)
			if i < 0 {
				rest = nil
				break
			}
			if i == 0 {
				if len(texte) == 0 && len(rest) > 1 && rest[1] == 0 {
					rest = rest[1:]
				}
				rest = rest[1:]
				break
			}
			texte = append(texte, string(rest[:i]))
			rest = rest[i+1:]
		}
		// Beide Typen führen die Nummer des Textes im Byte 7.
		if n > 7 && int(kopf[7]) >= 1 && int(kopf[7]) <= len(texte) {
			if s := Seriennummer(texte[kopf[7]-1]); typ == 1 && system == "" {
				system = s
			} else if typ == 3 && gehaeuse == "" {
				gehaeuse = s
			}
		}
		if typ == 127 {
			break
		}
		t = rest
	}
	if system != "" {
		return system
	}
	return gehaeuse
}

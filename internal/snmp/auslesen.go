// SPDX-License-Identifier: AGPL-3.0-only

package snmp

// OIDs auslesen (1.0.16): einen Teilbaum eines Geräts lesen und als Text
// liefern, damit man sieht, welche OIDs ein Modell wirklich kennt (etwa
// Lüfter, Temperaturen), und daraus Sensoren oder Vorlagensätze baut. Nur
// lesend (GETNEXT/GETBULK), nur Admins. Die Datei kann vertrauliche Werte des
// Geräts enthalten; sie wird nicht gespeichert, nur ausgeliefert.

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/gosnmp/gosnmp"

	"github.com/garrulus-it/openwacht/internal/safe"
)

// MaxAuslesenZeilen: so viele Zeilen liest ein Auslesen höchstens (Schutz
// vor Endlosschleifen kaputter Geräte); bei mehr ist das Ergebnis gekürzt.
const MaxAuslesenZeilen = 20000

// AuslesenStandard: Teilbaum, wenn keiner angegeben ist (private OIDs aller
// Hersteller).
const AuslesenStandard = "1.3.6.1.4.1"

// AuslesenZeile ist eine gelesene OID mit Typ und Wert als Text.
type AuslesenZeile struct {
	OID  string `json:"oid"`
	Typ  string `json:"typ"`
	Wert string `json:"wert"`
}

// GueltigeBasis prüft den Teilbaum fürs Auslesen.
func GueltigeBasis(root string) error {
	root = strings.TrimPrefix(root, ".")
	if root == "" || len(root) > 200 || !validOID(root) || strings.Count(root, ".") < 2 {
		return errors.New("Teilbaum: eine OID wie 1.3.6.1.4.1.2356")
	}
	return nil
}

// Auslesen liest den Teilbaum root. gekuerzt meldet, dass das Gerät mehr
// liefert als MaxAuslesenZeilen.
func (c *Client) Auslesen(ctx context.Context, cfg Config, root string) (zeilen []AuslesenZeile, gekuerzt bool, err error) {
	defer safe.Recover("snmp", &err)
	root = strings.TrimPrefix(root, ".")
	if err := GueltigeBasis(root); err != nil {
		return nil, false, err
	}
	ctx, cancel := context.WithTimeout(ctx, c.budget(3*time.Minute))
	defer cancel()
	s, err := c.open(ctx, cfg)
	if err != nil {
		return nil, false, err
	}
	defer s.close()
	s.maxRequests = MaxAuslesenZeilen // jede Anfrage liefert mindestens eine Zeile
	rows, err := s.walk(root, MaxAuslesenZeilen)
	if errors.Is(err, ErrTooMuch) {
		gekuerzt, err = true, nil
	}
	if err != nil && len(rows) == 0 {
		return nil, false, err
	}
	for _, r := range rows {
		typ, wert := WertText(r.v.pdu)
		zeilen = append(zeilen, AuslesenZeile{OID: root + "." + r.index, Typ: typ, Wert: wert})
	}
	return zeilen, gekuerzt || err != nil, nil
}

// WertText beschreibt einen Wert für die Datei: Typ wie bei snmpwalk und den
// Wert als Text (Texte in Anführungszeichen, Binäres als Hex).
func WertText(p gosnmp.SnmpPDU) (string, string) {
	switch p.Type {
	case gosnmp.OctetString:
		b, _ := p.Value.([]byte)
		if len(b) > 1024 {
			b = b[:1024]
		}
		if druckbar(b) {
			return "STRING", strconv.Quote(string(b))
		}
		return "Hex-STRING", strings.ToUpper(hex.EncodeToString(b))
	case gosnmp.Integer:
		return "INTEGER", fmt.Sprint(p.Value)
	case gosnmp.Counter32:
		return "Counter32", fmt.Sprint(p.Value)
	case gosnmp.Counter64:
		return "Counter64", fmt.Sprint(p.Value)
	case gosnmp.Gauge32:
		return "Gauge32", fmt.Sprint(p.Value)
	case gosnmp.Uinteger32:
		return "UInteger32", fmt.Sprint(p.Value)
	case gosnmp.TimeTicks:
		return "Timeticks", fmt.Sprint(p.Value)
	case gosnmp.ObjectIdentifier:
		o, _ := p.Value.(string)
		return "OID", strings.TrimPrefix(o, ".")
	case gosnmp.IPAddress:
		return "IpAddress", fmt.Sprint(p.Value)
	case gosnmp.OpaqueFloat, gosnmp.OpaqueDouble:
		return "Opaque", fmt.Sprint(p.Value)
	case gosnmp.Null:
		return "NULL", ""
	case gosnmp.NoSuchObject, gosnmp.NoSuchInstance:
		return "fehlt", ""
	}
	return p.Type.String(), ""
}

func druckbar(b []byte) bool {
	if !utf8.Valid(b) {
		return false
	}
	for _, r := range string(b) {
		if r != '\t' && r != '\n' && r != '\r' && !unicode.IsPrint(r) {
			return false
		}
	}
	return true
}

// AuslesenText baut die Textdatei: Kopf mit Gerät und Zeit, dann eine Zeile
// je OID im Format von snmpwalk -On („.1.3… = TYP: Wert“).
func AuslesenText(kopf []string, zeilen []AuslesenZeile, gekuerzt bool) []byte {
	var b strings.Builder
	for _, k := range kopf {
		b.WriteString("# " + strings.Map(func(r rune) rune {
			if unicode.IsControl(r) {
				return ' '
			}
			return r
		}, k) + "\n")
	}
	if gekuerzt {
		fmt.Fprintf(&b, "# Gekürzt: mehr als %d Zeilen oder Abbruch durch das Gerät.\n", MaxAuslesenZeilen)
	}
	for _, z := range zeilen {
		if z.Typ == "NULL" || z.Typ == "fehlt" {
			fmt.Fprintf(&b, ".%s = %s\n", z.OID, z.Typ)
			continue
		}
		fmt.Fprintf(&b, ".%s = %s: %s\n", z.OID, z.Typ, z.Wert)
	}
	return []byte(b.String())
}

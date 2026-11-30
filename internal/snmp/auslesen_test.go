// SPDX-License-Identifier: AGPL-3.0-only

package snmp

import (
	"context"
	"strings"
	"testing"

	"github.com/gosnmp/gosnmp"
)

func TestAuslesenGegenSnmpd(t *testing.T) {
	host, port, community := testTarget(t)
	c := loopbackClient()
	for _, v := range []string{V1, V2c} {
		zeilen, gekuerzt, err := c.Auslesen(context.Background(), Config{Version: v, Host: host, Port: port, Community: community}, ".1.3.6.1.2.1.1")
		if err != nil || gekuerzt || len(zeilen) < 5 {
			t.Fatalf("v%s: %d Zeilen, gekürzt %v, %v", v, len(zeilen), gekuerzt, err)
		}
		if zeilen[0].OID != "1.3.6.1.2.1.1.1.0" || zeilen[0].Typ != "STRING" || !strings.HasPrefix(zeilen[0].Wert, `"`) {
			t.Errorf("v%s: erste Zeile %+v", v, zeilen[0])
		}
		text := string(AuslesenText([]string{"Gerät: test"}, zeilen, false))
		if !strings.HasPrefix(text, "# Gerät: test\n.1.3.6.1.2.1.1.1.0 = STRING: \"") {
			t.Errorf("Text: %q", text[:min(len(text), 120)])
		}
	}
	if _, _, err := c.Auslesen(context.Background(), Config{Version: V2c, Host: host, Port: port, Community: community}, "1"); err == nil {
		t.Error("zu kurzer Teilbaum angenommen")
	}
}

func TestWertText(t *testing.T) {
	for _, tc := range []struct {
		p        gosnmp.SnmpPDU
		typ, val string
	}{
		{gosnmp.SnmpPDU{Type: gosnmp.OctetString, Value: []byte("1500RPM")}, "STRING", `"1500RPM"`},
		{gosnmp.SnmpPDU{Type: gosnmp.OctetString, Value: []byte{0, 0x1a, 0xff}}, "Hex-STRING", "001AFF"},
		{gosnmp.SnmpPDU{Type: gosnmp.Integer, Value: -3}, "INTEGER", "-3"},
		{gosnmp.SnmpPDU{Type: gosnmp.Gauge32, Value: uint(4800)}, "Gauge32", "4800"},
		{gosnmp.SnmpPDU{Type: gosnmp.ObjectIdentifier, Value: ".1.3.6.1.4.1.2356"}, "OID", "1.3.6.1.4.1.2356"},
	} {
		if typ, val := WertText(tc.p); typ != tc.typ || val != tc.val {
			t.Errorf("%v: %s %s", tc.p, typ, val)
		}
	}
	if GueltigeBasis("1.3.6.1.4.1.2356") != nil || GueltigeBasis("1.3") == nil || GueltigeBasis("1.3.x.1") == nil {
		t.Error("GueltigeBasis")
	}
}

// SPDX-License-Identifier: AGPL-3.0-only

package snmp

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/gosnmp/gosnmp"

	"github.com/garrulus-it/openwacht/internal/snmp/snmptest"
)

func TestSeriennummerUndMACs(t *testing.T) {
	mac := func(idx string, b ...byte) gosnmp.SnmpPDU {
		return gosnmp.SnmpPDU{Name: oidIfPhysAddress + "." + idx, Type: gosnmp.OctetString, Value: b}
	}
	c := loopbackClient()
	poll := func(v string, prev *Snapshot, pdus ...gosnmp.SnmpPDU) *Snapshot {
		t.Helper()
		f := snmptest.New(t, "c", pdus...)
		s, err := c.Poll(context.Background(), Config{Version: v, Host: "127.0.0.1", Port: f.Port(), Community: "c"}, prev)
		if err != nil {
			t.Fatal(err)
		}
		if err := roundtrip(t, s).ValidateCollected(time.Now()); err != nil {
			t.Errorf("ValidateCollected: %v", err)
		}
		return s
	}
	for _, v := range []string{V1, V2c} {
		s := poll(v, nil, snmptest.Str("1.3.6.1.2.1.2.2.1.2.1", "Port 1"), snmptest.Str("1.3.6.1.2.1.2.2.1.2.2", "Port 2"), snmptest.Str("1.3.6.1.2.1.2.2.1.2.3", "docker0"),
			mac("1", 0, 0x1b, 0x21, 0x3c, 0x4d, 0x5f), mac("2", 0, 0x1b, 0x21, 0x3c, 0x4d, 0x5e), mac("3", 2, 0x42, 1, 2, 3, 4),
			snmptest.Num(oidEntPhysicalClass+".1", 11), snmptest.Num(oidEntPhysicalClass+".2", 3), snmptest.Num(oidEntPhysicalClass+".3", 3), snmptest.Num(oidEntPhysicalClass+".9", 9),
			snmptest.Str(oidEntPhysicalSerialNum+".1", "STAPEL"), snmptest.Str(oidEntPhysicalSerialNum+".2", "SW-4711"),
			snmptest.Str(oidEntPhysicalSerialNum+".3", "SW-4712"), snmptest.Str(oidEntPhysicalSerialNum+".9", "MODUL"))
		if s.Serial != "SW-4711" || !slices.Equal(s.MACs, []string{"00:1b:21:3c:4d:5e", "00:1b:21:3c:4d:5f"}) || len(s.Partial) != 0 {
			t.Errorf("v%s: %q %v %v", v, s.Serial, s.MACs, s.Partial)
		}
		if d := poll(v, nil, snmptest.Str(oidPrtSerialNumber, "DR-1")); d.Serial != "DR-1" {
			t.Errorf("v%s Drucker: %q", v, d.Serial)
		}
		if d := poll(v, nil, snmptest.Str(oidSynoSerialNumber, "SYNO1")); d.Serial != "SYNO1" {
			t.Errorf("v%s Synology: %q", v, d.Serial)
		}
		if d := poll(v, nil, snmptest.Num(oidEntPhysicalClass+".1", 3), snmptest.Str(oidEntPhysicalSerialNum+".1", "N/A")); d.Serial != "" || len(d.Partial) != 0 {
			t.Errorf("v%s Platzhalter: %q %v", v, d.Serial, d.Partial)
		}
	}
	alt, neu := &Snapshot{Serial: "A1", System: System{Name: "sw"}}, &Snapshot{System: System{Name: "sw"}}
	if KeepSerial(neu, alt); neu.Serial != "A1" {
		t.Error("Seriennummer nicht behalten")
	}
	anders := &Snapshot{System: System{Name: "anderes"}}
	if KeepSerial(anders, alt); anders.Serial != "" {
		t.Error("Seriennummer eines anderen Geräts übernommen")
	}
	// Ein Sammler darf nichts Unbereinigtes schicken.
	s := poll(V2c, nil)
	s.MACs = []string{"00-1B-21-3C-4D-5E"}
	if s.ValidateCollected(time.Now()) == nil {
		t.Error("MAC in anderer Schreibweise angenommen")
	}
}

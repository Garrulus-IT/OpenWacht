// SPDX-License-Identifier: AGPL-3.0-only

package snmp

import (
	"testing"
	"time"
)

// Ein 32-Bit-Zähler an einem schnellen Port kann zwischen zwei Abfragen
// mehrfach überlaufen (1 Gbit/s: alle 34 s). Wie oft, verraten die Zähler
// nicht. Die Rate ist dann nur eine Untergrenze und muss so markiert sein;
// an einem langsamen Port oder mit 64-Bit-Zählern bleibt sie genau.
func TestRate32BitUntergrenze(t *testing.T) {
	t0 := time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)
	schnapp := func(at time.Time, ticks uint32, octets uint64, speed uint64, hc bool) *Snapshot {
		return &Snapshot{
			Counters:   &CounterInfo{At: at, UptimeTicks: ticks},
			Interfaces: []Interface{{Index: 1, Name: "port1", SpeedBps: speed, HC: hc, InOctets: octets, OutOctets: octets}},
		}
	}
	for _, f := range []struct {
		name        string
		speed       uint64
		hc          bool
		untergrenze bool
	}{
		{"1 Gbit/s, 32 Bit, 60 s", 1_000_000_000, false, true},
		{"100 Mbit/s, 32 Bit, 60 s", 100_000_000, false, false},
		{"1 Gbit/s, 64 Bit, 60 s", 1_000_000_000, true, false},
		{"Geschwindigkeit unbekannt, 32 Bit", 0, false, true},
	} {
		vor := schnapp(t0, 100000, 4_000_000_000, f.speed, f.hc)
		nach := schnapp(t0.Add(60*time.Second), 106000, 4_000_100_000, f.speed, f.hc)
		rates(nach, vor)
		it := nach.Interfaces[0]
		if it.InBps == nil {
			t.Errorf("%s: keine Rate", f.name)
			continue
		}
		if it.Untergrenze != f.untergrenze {
			t.Errorf("%s: Untergrenze = %v, erwartet %v", f.name, it.Untergrenze, f.untergrenze)
		}
	}
}

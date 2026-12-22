// SPDX-License-Identifier: AGPL-3.0-only

package kennung

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestSeriennummer(t *testing.T) {
	for in, want := range map[string]string{
		"  5CG1234ABC ": "5CG1234ABC", "VMware-56 4d 12": "VMware-56 4d 12", "To Be Filled By O.E.M.": "", "0000000": "",
		"Default string": "", "": "", "x": "", "AB\x00C": "", "<script>": "", strings.Repeat("A1", 40): "", "........": "", "0 0 0": "",
	} {
		if got := Seriennummer(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}

func TestMAC(t *testing.T) {
	for want, b := range map[string][]byte{"00:1b:21:3c:4d:5e": {0, 0x1b, 0x21, 0x3c, 0x4d, 0x5e}} {
		if got := MAC(b); got != want {
			t.Errorf("%x: %q", b, got)
		}
	}
	for _, b := range [][]byte{nil, {0, 0, 0, 0, 0, 0}, {0, 0, 0, 0, 0, 1}, {2, 0x42, 1, 2, 3, 4}, {1, 0, 0x5e, 1, 2, 3}, {0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, {0, 1, 2, 3, 4, 5, 6, 7}} {
		if got := MAC(b); got != "" {
			t.Errorf("%x: %q", b, got)
		}
	}
	viele := make([]string, 0, 300)
	for i := range 300 {
		viele = append(viele, fmt.Sprintf("%04d", i))
	}
	if n := len(Sortiert(viele)); n != MaxMACs {
		t.Errorf("%d Adressen behalten", n)
	}
	if got := Sortiert([]string{"b", "", "a", "b"}); !slices.Equal(got, []string{"a", "b"}) {
		t.Error(got)
	}
}

func TestPruefe(t *testing.T) {
	gut := []string{"00:1b:21:3c:4d:5e", "00:1b:21:3c:4d:5f"}
	if err := Pruefe("5CG1234ABC", gut); err != nil {
		t.Error(err)
	}
	if err := Pruefe("", nil); err != nil {
		t.Error(err)
	}
	for _, c := range []struct {
		s string
		m []string
	}{{"none", nil}, {"a\nb", nil}, {"", []string{gut[1], gut[0]}}, {"", []string{gut[0], gut[0]}}, {"", []string{"00-1B-21-3C-4D-5E"}},
		{"", []string{"02:42:01:02:03:04"}}, {"", []string{"x"}}, {"", slices.Repeat(gut[:1], MaxMACs+1)}} {
		if Pruefe(c.s, c.m) == nil {
			t.Errorf("angenommen: %+v", c)
		}
	}
}

func eintrag(typ byte, nr byte, texte ...string) []byte {
	b := []byte{typ, 8, 0, 0, 0, 0, 0, nr}
	if len(texte) == 0 {
		return append(b, 0, 0)
	}
	return append(b, strings.Join(texte, "\x00")+"\x00\x00"...)
}

func TestSMBIOSSerial(t *testing.T) {
	ende := []byte{127, 4, 0, 0, 0, 0}
	for name, c := range map[string]struct {
		t    []byte
		want string
	}{
		"System":           {slices.Concat(eintrag(0, 0), eintrag(1, 3, "ACME", "Modell", "SN-4711"), eintrag(3, 1, "GEH-1"), ende), "SN-4711"},
		"Platzhalter":      {slices.Concat(eintrag(1, 1, "Default string"), eintrag(3, 1, "GEH-1"), ende), "GEH-1"},
		"Nummer ohne Text": {slices.Concat(eintrag(1, 5, "ACME"), ende), ""},
		"nach dem Ende":    {slices.Concat(ende, eintrag(1, 1, "SN-4711")), ""},
		"abgeschnitten":    {eintrag(1, 1, "SN-4711")[:10], ""},
		"Länge 0":          {[]byte{1, 0, 0, 0, 0, 0}, ""},
		"Länge zu groß":    {[]byte{1, 200, 0, 0}, ""},
		"leer":             {nil, ""},
	} {
		if got := SMBIOSSerial(c.t); got != c.want {
			t.Errorf("%s: %q", name, got)
		}
	}
}

func FuzzSMBIOS(f *testing.F) {
	f.Add(slices.Concat(eintrag(0, 0), eintrag(1, 1, "SN-4711")))
	f.Fuzz(func(t *testing.T, b []byte) {
		if s := SMBIOSSerial(b); s != Seriennummer(s) {
			t.Errorf("%q", s)
		}
	})
}

// SPDX-License-Identifier: AGPL-3.0-only

package setup

import "testing"

func v(s string) Version {
	x, ok := ParseVersion(s)
	if !ok {
		panic(s)
	}
	return x
}

func TestParseVersion(t *testing.T) {
	for _, c := range []struct {
		in string
		ok bool
	}{{"1.0.15", true}, {"1.0.15.0", true}, {"v1.0.15", true}, {"1.0", false}, {"", false}, {"1.0.x", false},
		{"1.0.15.0.1", false}, {"1.-1.0", false}, {"1.0.70000", false}} {
		_, ok := ParseVersion(c.in)
		if ok != c.ok {
			t.Errorf("ParseVersion(%q): ok=%v", c.in, ok)
		}
	}
	if v("1.0.15.7").String() != "1.0.15" {
		t.Error("vierte Stelle zählt nicht")
	}
}

// 1.0.17: Nur der Dienst ohne Paket und Programmdatei sind Reste, die das
// Setup selbst entfernt.
func TestNurReste(t *testing.T) {
	v, _ := ParseVersion("1.0.16")
	for _, c := range []struct {
		name    string
		b       Befund
		produkt string
		want    bool
	}{
		{"nur Dienst", Befund{Dienst: true}, "", true},
		{"Dienst und Datei", Befund{Dienst: true, Datei: v}, "", false},
		{"Dienst und Paket", Befund{Dienst: true, MSI: v}, "{X}", false},
		{"nichts", Befund{}, "", false},
	} {
		if got := c.b.NurReste(c.produkt); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}

func TestBeurteilen(t *testing.T) {
	setup := v("1.0.15")
	for _, c := range []struct {
		name    string
		windows string
		b       Befund
		want    Lage
	}{
		{"nicht installiert", "amd64", Befund{}, NichtInstalliert},
		{"älter per MSI", "amd64", Befund{MSI: v("1.0.14"), Datei: v("1.0.14"), Arch: "amd64"}, Aelter},
		{"gleich", "amd64", Befund{MSI: v("1.0.15"), Datei: v("1.0.15"), Arch: "amd64"}, Gleich},
		{"neuer per MSI", "amd64", Befund{MSI: v("1.0.16"), Datei: v("1.0.16"), Arch: "amd64"}, Neuer},
		{"neuer per Selbst-Update", "amd64", Befund{MSI: v("1.0.14"), Datei: v("1.0.16"), Arch: "amd64"}, Neuer},
		{"Selbst-Update auf gleich", "amd64", Befund{MSI: v("1.0.12"), Datei: v("1.0.15"), Arch: "amd64"}, Gleich},
		{"nur Datei (Desktop)", "amd64", Befund{Datei: v("1.0.14"), Arch: "amd64"}, Aelter},
		{"andere Architektur installiert", "amd64", Befund{MSI: v("1.0.14"), Arch: "arm64"}, ArchFremd},
		{"Setup passt nicht zu Windows", "arm64", Befund{}, ArchWindows},
		{"Setup passt nicht zu Windows, installiert", "arm64", Befund{MSI: v("1.0.14"), Arch: "arm64"}, ArchWindows},
		{"nur Dienst", "amd64", Befund{Dienst: true}, Unklar},
		{"Windows unbekannt", "", Befund{Datei: v("1.0.15"), Arch: "amd64"}, Gleich},
	} {
		if got := Beurteilen(setup, "amd64", c.windows, c.b); got != c.want {
			t.Errorf("%s: %v, erwartet %v", c.name, got, c.want)
		}
	}
}

func TestSprache(t *testing.T) {
	for _, c := range []struct {
		id   uint16
		want Sprache
	}{{0x0407, Deutsch}, {0x0807, Deutsch}, {0x0c07, Deutsch}, {0x0409, Englisch}, {0x040c, Englisch}, {0, Englisch}} {
		if got := SpracheAus(c.id); got != c.want {
			t.Errorf("SpracheAus(%#x) = %v", c.id, got)
		}
	}
}

func TestKuerzel(t *testing.T) {
	if Kuerzel("&Weiter") != 'w' || Kuerzel("Neu &einrichten") != 'e' || Kuerzel("ohne") != 0 || Kuerzel("A && B") != 0 {
		t.Error("Kuerzel")
	}
	if OhneKuerzel("&Weiter") != "Weiter" {
		t.Error("OhneKuerzel")
	}
}

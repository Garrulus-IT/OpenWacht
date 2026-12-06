// SPDX-License-Identifier: AGPL-3.0-only

package setup

import (
	"strconv"
	"strings"
)

// Version: Hauptversion, Nebenversion, Stand (wie ProductVersion im MSI,
// das nur drei Stellen vergleicht).
type Version [3]int

// ParseVersion liest „1.0.15“ oder „1.0.15.0“ (VERSIONINFO hat vier Stellen,
// die vierte zählt nicht). Leer oder ungültig: ok=false.
func ParseVersion(s string) (Version, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "v")
	teile := strings.Split(s, ".")
	if len(teile) < 3 || len(teile) > 4 {
		return Version{}, false
	}
	var v Version
	for i := 0; i < 3; i++ {
		n, err := strconv.Atoi(teile[i])
		if err != nil || n < 0 || n > 65535 {
			return Version{}, false
		}
		v[i] = n
	}
	return v, true
}

func (v Version) String() string {
	return strconv.Itoa(v[0]) + "." + strconv.Itoa(v[1]) + "." + strconv.Itoa(v[2])
}

// Null: keine Version bekannt.
func (v Version) Null() bool { return v == Version{} }

// Vergleich: -1, 0 oder 1.
func (v Version) Vergleich(w Version) int {
	for i := range v {
		switch {
		case v[i] < w[i]:
			return -1
		case v[i] > w[i]:
			return 1
		}
	}
	return 0
}

// Hoehere liefert die höhere der beiden Versionen.
func Hoehere(a, b Version) Version {
	if a.Vergleich(b) >= 0 {
		return a
	}
	return b
}

// Befund: was auf dem Rechner gefunden wurde.
type Befund struct {
	// MSI: ProductVersion des installierten MSI (nur Agent), Datei: Version
	// aus der VERSIONINFO der installierten exe (Selbst-Updates des Agents
	// ersetzen nur die exe). Null = nicht gefunden.
	MSI, Datei Version
	// Arch: Architektur des installierten Programms ("amd64", "arm64"),
	// leer, wenn unbekannt.
	Arch string
	// Dienst: Der Dienst des Agents ist eingerichtet (auch ohne MSI und exe,
	// etwa nach einer Einrichtung von Hand).
	Dienst bool
}

// NurReste (1.0.17): Der Dienst ist eingetragen, aber es gibt weder ein
// installiertes Paket noch die Programmdatei, etwa nach einer abgebrochenen
// Installation. Dann kann das Setup die Reste selbst entfernen; der Befehl
// „openwacht-agent paket-entfernen“ geht ohne Programmdatei nicht.
func (b Befund) NurReste(produkt string) bool {
	return b.Dienst && produkt == "" && b.MSI.Null() && b.Datei.Null()
}

// Installiert: Es gibt Spuren einer Installation.
func (b Befund) Installiert() bool { return !b.MSI.Null() || !b.Datei.Null() || b.Dienst }

// Version: die höhere aus MSI und Datei.
func (b Befund) Version() Version { return Hoehere(b.MSI, b.Datei) }

// Lage: was das Setup anbieten darf.
type Lage int

const (
	NichtInstalliert Lage = iota // Neu installieren
	Aelter                       // Aktualisieren (oder Entfernen)
	Gleich                       // Reparieren (oder Entfernen)
	Neuer                        // nur Entfernen: kein Herabstufen
	ArchWindows                  // Setup passt nicht zu Windows: nichts installieren
	ArchFremd                    // installiertes Programm hat eine andere Architektur: nur Entfernen
	Unklar                       // Spuren ohne lesbare Version (z. B. nur der Dienst): nur Entfernen
)

// Beurteilen entscheidet aus der Version und Architektur des Setups, der
// Architektur von Windows und dem Befund.
func Beurteilen(setup Version, setupArch, windowsArch string, b Befund) Lage {
	if windowsArch != "" && setupArch != windowsArch {
		return ArchWindows
	}
	if !b.Installiert() {
		return NichtInstalliert
	}
	if b.Arch != "" && b.Arch != setupArch {
		return ArchFremd
	}
	v := b.Version()
	if v.Null() {
		return Unklar
	}
	switch v.Vergleich(setup) {
	case -1:
		return Aelter
	case 0:
		return Gleich
	}
	return Neuer
}

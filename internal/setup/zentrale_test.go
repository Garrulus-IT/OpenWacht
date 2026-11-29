// SPDX-License-Identifier: AGPL-3.0-only

package setup

import "testing"

// Wer die Adresse der Weboberfläche einträgt, landet auf Port 443 und sieht
// „Zertifikat passt nicht zum Token“. Fehlt der Port, ergänzt das Setup den
// Agent-Port 8444; alles andere bleibt, wie es ist.
func TestZentraleMitPort(t *testing.T) {
	for ein, aus := range map[string]string{
		"https://openwacht.beispiel.example/": "https://openwacht.beispiel.example:8444",
		"https://openwacht.beispiel.example":  "https://openwacht.beispiel.example:8444",
		"  https://openwacht.firma.de/  ":     "https://openwacht.firma.de:8444",
		"openwacht.firma.de":                  "https://openwacht.firma.de:8444",
		"https://[fd00::1]/":                  "https://[fd00::1]:8444",
		"https://10.20.0.5":                   "https://10.20.0.5:8444",
		"https://openwacht.firma.de:8444":     "https://openwacht.firma.de:8444",
		"https://openwacht.firma.de:9444/":    "https://openwacht.firma.de:9444/",
		"https://openwacht.firma.de/pfad":     "https://openwacht.firma.de/pfad",
		"http://openwacht.firma.de":           "http://openwacht.firma.de",
		"https://nutzer@openwacht.firma.de/":  "https://nutzer@openwacht.firma.de/",
		"https://openwacht.firma.de/?x=1":     "https://openwacht.firma.de/?x=1",
		"":                                    "",
		"zwei worte":                          "zwei worte",
	} {
		if got := ZentraleMitPort(ein); got != aus {
			t.Errorf("ZentraleMitPort(%q) = %q, erwartet %q", ein, got, aus)
		}
	}
}

func TestOrdnerAnhaengen(t *testing.T) {
	for _, f := range []struct{ liste, pfad, aus string }{
		{"", `C:\Daten\Export`, `C:\Daten\Export`},
		{`C:\Daten\Export`, `D:\Sicherung`, `C:\Daten\Export, D:\Sicherung`},
		{`C:\Daten\Export,D:\Sicherung`, `c:\daten\export`, `C:\Daten\Export, D:\Sicherung`},
		{` C:\A , `, `\\nas\sicherung`, `C:\A, \\nas\sicherung`},
		{`C:\A`, "", `C:\A`},
	} {
		if got := OrdnerAnhaengen(f.liste, f.pfad); got != f.aus {
			t.Errorf("OrdnerAnhaengen(%q, %q) = %q, erwartet %q", f.liste, f.pfad, got, f.aus)
		}
	}
}

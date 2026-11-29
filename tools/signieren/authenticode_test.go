// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"bytes"
	"os"
	"regexp"
	"strings"
	"testing"
)

// Unter Smart App Control (Windows 11) startet kein unsigniertes Programm aus
// dem Temp-Ordner. authenticode.ps1 darf deshalb kein Werkzeug mit „go run“
// starten, sondern baut Bau- und Signierwerkzeug einmal und signiert sie.
// Windows PowerShell 5.1 liest das Skript nur mit BOM als UTF-8.
func TestAuthenticodeSkriptOhneGoRun(t *testing.T) {
	b, err := os.ReadFile("authenticode.ps1")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b, []byte{0xEF, 0xBB, 0xBF}) {
		t.Error("ohne BOM: PowerShell 5.1 liest die Umlaute falsch")
	}
	aufruf := regexp.MustCompile(`(?m)^\s*&\s*go\s+run\b`)
	if m := aufruf.FindString(string(b)); m != "" {
		t.Errorf("startet ein Werkzeug mit go run: %q", strings.TrimSpace(m))
	}
	for _, muss := range []string{"& go build -o $bau ./tools/build", "& go build -o $sig ./tools/signieren", "Signieren @($bau, $sig)"} {
		if !strings.Contains(string(b), muss) {
			t.Errorf("fehlt: %s", muss)
		}
	}
}

// SPDX-License-Identifier: AGPL-3.0-only

package webui

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestErscheinungsbildGleichstand: Die Seite des Erscheinungsbilds in
// web/src ist eine unveränderte Kopie aus dem Modul (web/) in der Version aus
// go.mod. Ändern im Modul, dann kopieren.
func TestErscheinungsbildGleichstand(t *testing.T) {
	// Ohne Modul-Cache liefert go list kein Verzeichnis; erst laden.
	if b, err := exec.Command("go", "mod", "download", "github.com/garrulus-it/erscheinungsbild").CombinedOutput(); err != nil {
		t.Fatalf("go mod download: %v\n%s", err, b)
	}
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/garrulus-it/erscheinungsbild").Output()
	if err != nil {
		t.Fatalf("go list -m: %v", err)
	}
	modul := strings.TrimSpace(string(out))
	if modul == "" {
		t.Fatal("Modul erscheinungsbild nicht im Modul-Cache (go mod download)")
	}
	for _, f := range []string{"Erscheinungsbild.tsx", "markeLaufzeit.ts", "erscheinungsbild.css"} {
		soll, err := os.ReadFile(filepath.Join(modul, "web", f))
		if err != nil {
			t.Fatal(err)
		}
		ist, err := os.ReadFile(filepath.Join("..", "..", "web", "src", f))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(soll, ist) {
			t.Errorf("web/src/%s weicht vom Modul ab; kopieren mit: cp %s web/src/", f, filepath.Join(modul, "web", f))
		}
	}
}

// TestErscheinungsbildTexte: Texte, die die Seite aus dem Modul nicht vom
// Server bekommt (alles außer marke.*), stehen in erscheinungsbildUmgebung.tsx.
// Sonst zeigt ein Knopf den Schlüssel statt „Speichern“.
func TestErscheinungsbildTexte(t *testing.T) {
	seite, err := os.ReadFile(filepath.Join("..", "..", "web", "src", "Erscheinungsbild.tsx"))
	if err != nil {
		t.Fatal(err)
	}
	umgebung, err := os.ReadFile(filepath.Join("..", "..", "web", "src", "erscheinungsbildUmgebung.tsx"))
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`\bt[f]?\("([a-z_]+\.[a-z_.]+)"`).FindAllStringSubmatch(string(seite), -1) {
		if strings.HasPrefix(m[1], "marke.") {
			continue
		}
		if !strings.Contains(string(umgebung), `"`+m[1]+`":`) {
			t.Errorf("Text %s fehlt in erscheinungsbildUmgebung.tsx", m[1])
		}
	}
}

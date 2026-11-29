// SPDX-License-Identifier: AGPL-3.0-only

package winui

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/garrulus-it/openwacht/internal/desktop"
)

func TestS(t *testing.T) {
	for _, c := range []struct{ px, dpi, want int32 }{{16, 96, 16}, {16, 120, 20}, {16, 144, 24}, {16, 192, 32}, {3, 144, 4}} {
		if got := S(c.px, c.dpi); got != c.want {
			t.Errorf("S(%d, %d) = %d, erwartet %d", c.px, c.dpi, got, c.want)
		}
	}
}

func TestMischen(t *testing.T) {
	if got := Mischen(0xffffff, 0x000000, 100); got != 0xffffff {
		t.Errorf("100 %%: %06x", got)
	}
	if got := Mischen(0xffffff, 0x000000, 0); got != 0 {
		t.Errorf("0 %%: %06x", got)
	}
	if got := Mischen(0x0b6a8a, 0xffffff, 55); got != desktop.RGB(0x78acbd) {
		t.Errorf("55 %%: %06x", got)
	}
}

func TestCref(t *testing.T) {
	if got := Cref(0x112233); got != 0x332211 {
		t.Errorf("Cref = %06x", got)
	}
}

// TestDLLNurAusSystemordner: In den Paketen der Oberfläche lädt niemand eine
// DLL über den Suchpfad (syscall.NewLazyDLL, LoadLibrary); einzige Ausnahme
// ist comctl32, das Windows über das Manifest auflöst.
func TestDLLNurAusSystemordner(t *testing.T) {
	verboten := regexp.MustCompile(`syscall\.NewLazyDLL\(\s*"([^"]*)"|windows\.NewLazyDLL\(|LoadLibrary(Ex)?W?\b|syscall\.LoadDLL\(|windows\.LoadDLL\(`)
	ordner := []string{".", "../setup", "../../cmd/desktop", "../../cmd/desktop-setup", "../../cmd/agent-setup"}
	for _, d := range ordner {
		dateien, err := filepath.Glob(filepath.Join(d, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		if len(dateien) == 0 {
			t.Fatalf("keine Dateien in %s", d)
		}
		for _, f := range dateien {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range verboten.FindAllStringSubmatch(string(b), -1) {
				if strings.HasPrefix(m[0], "syscall.NewLazyDLL") && m[1] == "comctl32.dll" {
					continue
				}
				t.Errorf("%s: %s (DLLs nur über windows.NewLazySystemDLL laden)", f, m[0])
			}
		}
	}
}

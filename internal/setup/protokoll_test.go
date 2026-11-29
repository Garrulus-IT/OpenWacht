// SPDX-License-Identifier: AGPL-3.0-only

package setup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProtokollOhneToken(t *testing.T) {
	var gemeldet []string
	p := NeuesProtokoll("test-setup", func(z string) { gemeldet = append(gemeldet, z) })
	tok := "owa1.c2VocmdlaGVpbQ.3f2a9c"
	p.Zeile("Registrieren mit -token %s fertig", tok)
	p.Zeile(`Eigenschaft TOKEN="%s"`, tok)
	p.Zeile("API owt1.abc,def")
	b, _ := os.ReadFile(filepath.Join(p.Ordner(), "protokoll.txt"))
	for _, s := range append(gemeldet, p.Text(), string(b)) {
		if strings.Contains(s, "c2VocmdlaGVpbQ") || strings.Contains(s, "owt1.abc") {
			t.Errorf("Token im Protokoll: %q", s)
		}
	}
	if !strings.Contains(p.Text(), "OWA-TOKEN fertig") {
		t.Errorf("Ersatz fehlt: %q", p.Text())
	}
	d := p.Ordner()
	p.Ende(true)
	if _, err := os.Stat(d); !os.IsNotExist(err) {
		t.Error("Ordner nach Erfolg nicht gelöscht")
	}
}

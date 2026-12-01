// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/garrulus-it/openwacht/internal/traps"
)

// TestTrapSchluesselSkript: deploy/docker/db/trapschluessel.sh leitet im
// Datenbank-Container denselben Trap-Schlüssel ab wie Go (traps.DeriveKey),
// auch für Bytes, die nach dem XOR mit ipad/opad null werden.
func TestTrapSchluesselSkript(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("kein sh")
	}
	dir := t.TempDir()
	keys := [][]byte{bytes.Repeat([]byte{0x36}, 32), bytes.Repeat([]byte{0x5c}, 32), bytes.Repeat([]byte{0xff}, 32)}
	for i := 0; i < 8; i++ {
		k := make([]byte, 32)
		rand.Read(k)
		keys = append(keys, k)
	}
	for i, k := range keys {
		p := filepath.Join(dir, "schluessel")
		os.WriteFile(p, []byte(base64.StdEncoding.EncodeToString(k)+"\n"), 0o400)
		out, err := exec.Command(sh, "../../deploy/docker/db/trapschluessel.sh", p).CombinedOutput()
		if err != nil {
			t.Fatalf("%d: %v\n%s", i, err, out)
		}
		want := base64.StdEncoding.EncodeToString(traps.DeriveKey(k))
		if got := strings.TrimSpace(string(out)); got != want {
			t.Fatalf("%d: sh %q, Go %q", i, got, want)
		}
		os.Remove(p)
	}
	// Falsche Länge: Abbruch statt eines falschen Schlüssels.
	p := filepath.Join(dir, "kurz")
	os.WriteFile(p, []byte(base64.StdEncoding.EncodeToString(make([]byte, 16))), 0o400)
	if out, err := exec.Command(sh, "../../deploy/docker/db/trapschluessel.sh", p).CombinedOutput(); err == nil {
		t.Fatalf("kurzer Schlüssel angenommen: %s", out)
	}
}

func TestDSNFuer(t *testing.T) {
	d := dsnFuer("db", "openwacht_owner", `a'b\c`)
	if !strings.Contains(d, `password='a\'b\\c'`) || !strings.Contains(d, "dbname=openwacht") {
		t.Fatal(d)
	}
}

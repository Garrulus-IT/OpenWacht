// SPDX-License-Identifier: AGPL-3.0-only

package desktop

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/garrulus-it/openwacht/internal/update"
)

// Selbst-Update: nur ein neueres Setup, nur mit signierten Prüfsummen und
// passender Datei.
func TestSelbstUpdate(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	keys := update.SingleKey(pub)
	setup := []byte("neues Setup")
	h := sha256.Sum256(setup)
	name := "openwacht-desktop-setup_1.0.17_amd64.exe"
	summen := []byte(fmt.Sprintf("%s  %s\n", hex.EncodeToString(h[:]), name))
	sig, err := update.SignSums(priv, summen)
	if err != nil {
		t.Fatal(err)
	}
	dateien := map[string][]byte{"SHA256SUMS": summen, "SHA256SUMS.sig": sig, name: setup}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/downloads" {
			json.NewEncoder(w).Encode(map[string]any{"systeme": []any{map[string]any{"os": "windows", "dateien": []any{
				map[string]any{"name": "openwacht-desktop-setup_1.0.15_amd64.exe", "sha256": "x"},
				map[string]any{"name": name, "sha256": hex.EncodeToString(h[:]), "groesse": len(setup)},
				map[string]any{"name": "openwacht-desktop-setup_1.0.18_arm64.exe", "sha256": "x"},
			}}}})
			return
		}
		b, ok := dateien[strings.TrimPrefix(r.URL.Path, "/api/v1/downloads/windows/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Write(b)
	}))
	defer srv.Close()
	c := Client{Zentrale: srv.URL, Token: "t"}
	ctx := context.Background()

	if u, err := SucheUpdate(ctx, c, "amd64", "1.0.17"); err != nil || u != nil {
		t.Fatalf("gleiche Version: %+v %v", u, err)
	}
	u, err := SucheUpdate(ctx, c, "amd64", "1.0.16")
	if err != nil || u == nil || u.Version != "1.0.17" || u.Datei != name {
		t.Fatalf("Update: %+v %v", u, err)
	}
	dir := t.TempDir()
	pfad, err := LadeUpdate(ctx, c, *u, dir, keys)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(pfad); string(b) != string(setup) {
		t.Error("Inhalt")
	}
	// fremder Schlüssel, veränderte Datei, fehlende Signatur: nichts geladen
	anderer, _, _ := ed25519.GenerateKey(rand.Reader)
	if _, err := LadeUpdate(ctx, c, *u, t.TempDir(), update.SingleKey(anderer)); err == nil {
		t.Error("fremder Schlüssel angenommen")
	}
	dateien[name] = []byte("manipuliert")
	if _, err := LadeUpdate(ctx, c, *u, t.TempDir(), keys); err == nil || !strings.Contains(err.Error(), "Prüfsumme") {
		t.Errorf("manipuliert: %v", err)
	}
	delete(dateien, "SHA256SUMS.sig")
	if _, err := LadeUpdate(ctx, c, *u, t.TempDir(), keys); err == nil || !strings.Contains(err.Error(), "nicht signiert") {
		t.Errorf("ohne Signatur: %v", err)
	}
}

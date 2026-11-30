// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"strings"
	"testing"
	"time"

	"github.com/garrulus-it/openwacht/internal/agentproto"
)

// Lehnt die Zentrale die Meldung eines Agents ab (etwa weil seine Uhr falsch
// geht), sah man bisher nur „meldet sich nicht“. Jetzt steht der Grund beim
// Agent, bis wieder eine Meldung angenommen wird.
func TestAgentAbgelehntMitGrund(t *testing.T) {
	agentServer(t)
	tok, r := newAgentToken(t, "v_fw", "Fertigung", 1)
	expectStatus(t, "Token anlegen", r, 201)
	a, status, body := register(t, tok, "srv-uhr")
	if status != 200 {
		t.Fatalf("Registrierung: %d %s", status, body)
	}
	abgelehnt := func() map[string]any {
		t.Helper()
		r := as(t, "v_fw").do("GET", "/api/v1/agents?mandant="+ids["Fertigung"], nil)
		for _, x := range r.body["agents"].([]any) {
			if m := x.(map[string]any); m["id"] == a.id {
				g, _ := m["abgelehnt"].(map[string]any)
				return g
			}
		}
		t.Fatal("Agent nicht in der Liste")
		return nil
	}

	snap := validSnapshot("srv-uhr")
	snap.CollectedAt = time.Now().Add(20 * time.Minute)
	if s, b, _ := postJSON(a.client(), agentSrv.URL+agentproto.PathReport, snap); s != 400 {
		t.Fatalf("Meldung mit vorgehender Uhr angenommen: %d %s", s, b)
	}
	g := abgelehnt()
	if g == nil || !strings.Contains(g["grund"].(string), "Uhr") || !strings.Contains(g["grund"].(string), "20 Min") {
		t.Fatalf("Grund der Ablehnung fehlt oder unklar: %v", g)
	}

	if s, b := a.report("srv-uhr"); s != 200 {
		t.Fatalf("richtige Meldung: %d %s", s, b)
	}
	if g := abgelehnt(); g != nil {
		t.Errorf("nach angenommener Meldung steht noch: %v", g)
	}
}

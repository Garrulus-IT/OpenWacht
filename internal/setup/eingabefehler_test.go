// SPDX-License-Identifier: AGPL-3.0-only

package setup

import (
	"errors"
	"strings"
	"testing"

	"github.com/garrulus-it/openwacht/internal/agentproto"
)

// Das englische Setup zeigt die Meldungen der Eingabeprüfung auf Englisch,
// das deutsche wie bisher auf Deutsch.
func TestEingabefehlerInBeidenSprachen(t *testing.T) {
	tok := "owa1." + strings.Repeat("A", agentproto.TokenLen-5)
	deutsch := []string{"ä", "ö", "ü", "ß", " fehlt", "Länge", "Pfad", "mindestens", "Schreibweise", "Anführungszeichen", "beginnen", "unbekannt", "ungültig"}
	for _, e := range []error{
		AgentEingaben{Zentrale: "", Token: tok, Hostname: "a"}.PruefenRegistrierung(),
		AgentEingaben{Zentrale: "http://z.example:8444", Token: tok, Hostname: "a"}.PruefenRegistrierung(),
		AgentEingaben{Zentrale: "-x", Token: tok, Hostname: "a"}.PruefenRegistrierung(),
		AgentEingaben{Zentrale: "https://z.example", Token: "abc", Hostname: "a"}.PruefenRegistrierung(),
		AgentEingaben{Zentrale: "https://z.example", Token: tok, Hostname: "a b"}.PruefenRegistrierung(),
		AgentEingaben{Zentrale: "https://z.example", Token: tok + `"`, Hostname: "a"}.PruefenRegistrierung(),
		AgentEingaben{Arten: []string{"datei"}}.PruefenFreigaben(),
		AgentEingaben{Arten: []string{"datei"}, Ordner: "relativ"}.PruefenFreigaben(),
		AgentEingaben{Arten: []string{"leistungsindikator"}}.PruefenFreigaben(),
		AgentEingaben{Netze: "10.0.0.0/33"}.PruefenFreigaben(),
		AgentEingaben{Arten: []string{"alles"}}.PruefenFreigaben(),
	} {
		var ef *Eingabefehler
		if !errors.As(e, &ef) {
			t.Fatalf("kein Eingabefehler: %v", e)
		}
		en, de := ef.Text(Englisch), ef.Text(Deutsch)
		if en == "" || strings.Contains(en, "»") {
			t.Errorf("%s: englischer Text fehlt: %q", ef.Feld, en)
		}
		for _, w := range deutsch {
			if strings.Contains(en, w) {
				t.Errorf("%s: englische Meldung enthält Deutsch (%q): %q", ef.Feld, w, en)
			}
		}
		if de != ef.Error() {
			t.Errorf("%s: deutsche Meldung geändert: %q statt %q", ef.Feld, de, ef.Error())
		}
	}
}

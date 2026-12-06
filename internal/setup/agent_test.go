// SPDX-License-Identifier: AGPL-3.0-only

package setup

import (
	"errors"
	"strings"
	"testing"

	"github.com/garrulus-it/openwacht/internal/agentproto"
)

func gutesToken(t *testing.T) string {
	tok, _, err := agentproto.NewToken(strings.Repeat("A", 43))
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func TestAgentEingabenBoeswillig(t *testing.T) {
	tok := gutesToken(t)
	gut := AgentEingaben{Zentrale: "https://zentrale.example:8444", Token: tok, Hostname: "srv-file01"}
	if err := gut.PruefenRegistrierung(); err != nil {
		t.Fatalf("gute Eingabe abgelehnt: %v", err)
	}
	for _, c := range []struct {
		feld string
		e    AgentEingaben
	}{
		{"zentrale", AgentEingaben{Zentrale: `x" TOKEN=` + tok, Token: tok, Hostname: "a"}},
		{"zentrale", AgentEingaben{Zentrale: "https://z.example:8444\" -verzeichnis C:\\x", Token: tok, Hostname: "a"}},
		{"zentrale", AgentEingaben{Zentrale: "http://z.example:8444", Token: tok, Hostname: "a"}},
		{"zentrale", AgentEingaben{Zentrale: "-verzeichnis", Token: tok, Hostname: "a"}},
		{"token", AgentEingaben{Zentrale: "https://z.example", Token: tok + `" OW_REG_LOESCHEN=1`, Hostname: "a"}},
		{"token", AgentEingaben{Zentrale: "https://z.example", Token: tok[:len(tok)-1], Hostname: "a"}},
		{"token", AgentEingaben{Zentrale: "https://z.example", Token: "owa1." + strings.Repeat("x", agentproto.TokenLen-5), Hostname: "a"}},
		{"hostname", AgentEingaben{Zentrale: "https://z.example", Token: tok, Hostname: "srv\r\nzweite"}},
		{"hostname", AgentEingaben{Zentrale: "https://z.example", Token: tok, Hostname: "a b"}},
		{"hostname", AgentEingaben{Zentrale: "https://z.example", Token: tok, Hostname: ""}},
	} {
		err := c.e.PruefenRegistrierung()
		var ef *Eingabefehler
		if !errors.As(err, &ef) || ef.Feld != c.feld {
			t.Errorf("%+v: %v, erwartet Fehler in %s", c.e, err, c.feld)
		}
	}
	for _, c := range []struct {
		feld string
		e    AgentEingaben
	}{
		{"ordner", AgentEingaben{Arten: []string{"datei"}, Ordner: ""}},
		{"ordner", AgentEingaben{Arten: []string{"datei"}, Ordner: `C:\x" -verzeichnis "C:\y`}},
		{"ordner", AgentEingaben{Arten: []string{"datei"}, Ordner: "relativ\\pfad"}},
		{"indikatoren", AgentEingaben{Arten: []string{"leistungsindikator"}}},
		{"netze", AgentEingaben{Netze: "10.0.0.0/33"}},
		{"netze", AgentEingaben{Netze: "10.0.0.0/8\n-arten x"}},
		{"arten", AgentEingaben{Arten: []string{"dienst", "alles"}}},
	} {
		err := c.e.PruefenFreigaben()
		var ef *Eingabefehler
		if !errors.As(err, &ef) || ef.Feld != c.feld {
			t.Errorf("%+v: %v, erwartet Fehler in %s", c.e, err, c.feld)
		}
	}
	ok := AgentEingaben{Arten: []string{"datei", "leistungsindikator"}, Ordner: `C:\Daten\Export, \\nas\sicherung`, Indikatoren: "SwyxServer", Netze: "10.20.0.0/24, fd00::/64"}
	if err := ok.PruefenFreigaben(); err != nil {
		t.Errorf("gute Freigaben abgelehnt: %v", err)
	}
}

// TestPaketArgumenteOhneToken: Das Token steht nie in den Argumenten.
func TestPaketArgumenteOhneToken(t *testing.T) {
	tok := gutesToken(t)
	e := AgentEingaben{Zentrale: " https://z.example:8444 ", Token: tok, Hostname: "srv", Arten: []string{"dienst", "datei"},
		Ordner: `C:\a, C:\b`, Netze: "10.0.0.0/24"}
	args := e.PaketArgumente(true)
	alles := strings.Join(args, " ")
	if strings.Contains(alles, tok) || strings.Contains(alles, tok[5:20]) {
		t.Fatal("Token in den Argumenten")
	}
	want := []string{"paket-einrichten", "-zentrale", "https://z.example:8444", "-hostname", "srv", "-token", "-",
		"-arten", "dienst,datei", "-ordner", `C:\a,C:\b`, "-indikatoren", "", "-netze", "10.0.0.0/24", "-wahl", "neu"}
	if strings.Join(args, "|") != strings.Join(want, "|") {
		t.Errorf("%q", args)
	}
	for _, m := range []Modus{ModusNeu, ModusAktualisieren, ModusReparieren, ModusNeuEinrichten, ModusEntfernen} {
		for _, r := range []bool{false, true} {
			p := MSIEigenschaften(m, r)
			if strings.Contains(p, "TOKEN") || strings.Contains(p, "ZENTRALE") || strings.Contains(p, `"`) {
				t.Errorf("Modus %d: %q", m, p)
			}
		}
	}
	if MSIEigenschaften(ModusReparieren, false) != "REBOOT=ReallySuppress REINSTALL=ALL REINSTALLMODE=vamus" {
		t.Error("Reparieren")
	}
	if !strings.Contains(MSIEigenschaften(ModusEntfernen, true), "OW_REG_LOESCHEN=1") || strings.Contains(MSIEigenschaften(ModusEntfernen, false), "OW_REG") {
		t.Error("Entfernen")
	}
}

// 1.0.17: Nur was vom Token handelt, heißt „Token abgelehnt“.
func TestRegFehlerArt(t *testing.T) {
	for ausgabe, want := range map[string]string{
		"Fehler: Dienstkonto in die Gruppe Systemmonitorbenutzer aufnehmen: Falscher Parameter.": "sonst",
		"Fehler: Das Token ist ungültig, abgelaufen oder schon verbraucht.":                      "token",
		"Fehler: das Zertifikat der Zentrale passt nicht zum Token":                              "zert",
		"Fehler: keine Verbindung zur Zentrale":                                                  "netz",
		"":                                                                                       "sonst",
	} {
		if got := RegFehlerArt(ausgabe); got != want {
			t.Errorf("%q: %s, erwartet %s", ausgabe, got, want)
		}
	}
}

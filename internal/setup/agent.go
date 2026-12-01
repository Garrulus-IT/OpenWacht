// SPDX-License-Identifier: AGPL-3.0-only

package setup

import (
	"errors"
	"net/netip"
	"strings"
	"unicode"

	"github.com/garrulus-it/openwacht/internal/agent"
	"github.com/garrulus-it/openwacht/internal/agentproto"
)

// Modus: was das Agent-Setup tut.
type Modus int

const (
	ModusNeu           Modus = iota // erste Installation
	ModusAktualisieren              // neuere Version über eine ältere (Major Upgrade)
	ModusReparieren                 // gleiche Version neu
	ModusNeuEinrichten              // wie Reparieren bzw. Aktualisieren, dazu neue Registrierung
	ModusEntfernen
)

// Sensorarten wie „openwacht-agent sensoren -arten“, in der Reihenfolge des
// MSI-Assistenten.
var Sensorarten = []string{"dienst", "autodienste", "prozess", "datei", "leistungsindikator", "hyperv"}

// AgentEingaben: was im Agent-Setup eingegeben wird.
type AgentEingaben struct {
	Zentrale, Token, Hostname string
	Arten                     []string
	Ordner, Indikatoren       string // durch Komma getrennt
	Netze                     string // CIDR, durch Komma getrennt
}

// Grenzen wie im MSI-Assistenten (tools/build/msi_ui.go).
const maxFeld = 250

// Eingabefehler nennt das Feld, das nicht passt.
type Eingabefehler struct {
	Feld       string // "zentrale", "token", "hostname", "ordner", "indikatoren", "netze"
	Err        error
	Schluessel string // Text in texte_agent.go für die Anzeige
}

func (e *Eingabefehler) Error() string { return e.Err.Error() }

// Text: Meldung in der Sprache des Setups. Deutsch bleibt die genaue Meldung
// der Prüfung, Englisch der Text aus der Tabelle.
func (e *Eingabefehler) Text(s Sprache) string {
	if s == Deutsch || e.Schluessel == "" {
		return e.Err.Error()
	}
	return s.T(e.Schluessel)
}

func feldFehler(feld, schluessel string) error {
	return &Eingabefehler{feld, errors.New(Deutsch.T(schluessel)), schluessel}
}

// sauber: keine Anführungszeichen, keine Steuerzeichen, nicht zu lang, und
// kein führendes „-“ (würde als Option gelesen).
func sauber(feld, s string) error {
	if len(s) > maxFeld {
		return feldFehler(feld, "e_zu_lang")
	}
	if strings.HasPrefix(strings.TrimSpace(s), "-") {
		return feldFehler(feld, "e_minus")
	}
	for _, r := range s {
		if r == '"' || r == '\'' || r == '`' || unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return feldFehler(feld, "e_zeichen")
		}
	}
	return nil
}

// Liste: durch Komma getrennte Werte ohne Leerstellen am Rand.
func Liste(s string) []string {
	var out []string
	for _, t := range strings.Split(s, ",") {
		if t = strings.TrimSpace(t); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// PruefenRegistrierung prüft Zentrale, Token und Namen.
func (e AgentEingaben) PruefenRegistrierung() error {
	for _, f := range []struct{ feld, wert string }{{"zentrale", e.Zentrale}, {"token", e.Token}, {"hostname", e.Hostname}} {
		if strings.TrimSpace(f.wert) == "" {
			return feldFehler(f.feld, "e_fehlt")
		}
		if err := sauber(f.feld, f.wert); err != nil {
			return err
		}
	}
	if err := agent.PruefeZentrale(strings.TrimSpace(e.Zentrale)); err != nil {
		return &Eingabefehler{"zentrale", err, "e_zentrale"}
	}
	if len(strings.TrimSpace(e.Token)) != agentproto.TokenLen {
		return feldFehler("token", "e_token_laenge")
	}
	if _, _, err := agentproto.ParseToken(e.Token); err != nil {
		return &Eingabefehler{"token", err, "e_token"}
	}
	if err := agentproto.ValidHostname(strings.TrimSpace(e.Hostname)); err != nil {
		return &Eingabefehler{"hostname", err, "e_hostname"}
	}
	return nil
}

// PruefenFreigaben prüft Sensoren und Sammler.
func (e AgentEingaben) PruefenFreigaben() error {
	for _, a := range e.Arten {
		ok := false
		for _, s := range Sensorarten {
			ok = ok || a == s
		}
		if !ok {
			return feldFehler("arten", "e_sensorart")
		}
	}
	hat := func(a string) bool {
		for _, x := range e.Arten {
			if x == a {
				return true
			}
		}
		return false
	}
	for _, f := range []struct{ feld, wert string }{{"ordner", e.Ordner}, {"indikatoren", e.Indikatoren}, {"netze", e.Netze}} {
		if err := sauber(f.feld, f.wert); err != nil {
			return err
		}
	}
	if hat("datei") {
		l := Liste(e.Ordner)
		if len(l) == 0 {
			return feldFehler("ordner", "e_ordner_fehlt")
		}
		for _, o := range l {
			if !absolutWindows(o) {
				return feldFehler("ordner", "e_ordner_pfad")
			}
		}
	}
	if hat("leistungsindikator") && len(Liste(e.Indikatoren)) == 0 {
		return feldFehler("indikatoren", "e_indikator_fehlt")
	}
	for _, n := range Liste(e.Netze) {
		if _, err := netip.ParsePrefix(n); err != nil {
			return feldFehler("netze", "e_netz")
		}
	}
	return nil
}

func absolutWindows(p string) bool {
	if len(p) >= 3 && unicode.IsLetter(rune(p[0])) && p[1] == ':' && (p[2] == '\\' || p[2] == '/') {
		return true
	}
	return strings.HasPrefix(p, `\\`) && len(p) > 4
}

// PaketArgumente: Argumente für „openwacht-agent paket-einrichten“. Jedes
// Argument ist ein eigenes Element (kein Zusammensetzen einer Befehlszeile
// aus Eingaben); das Token kommt über die Standardeingabe („-token -“) und
// steht damit in keiner Befehlszeile. neu: bestehende Registrierung ersetzen.
func (e AgentEingaben) PaketArgumente(neu bool) []string {
	args := []string{"paket-einrichten",
		"-zentrale", strings.TrimSpace(e.Zentrale),
		"-hostname", strings.TrimSpace(e.Hostname),
		"-token", "-",
		"-arten", strings.Join(e.Arten, ","),
		"-ordner", strings.Join(Liste(e.Ordner), ","),
		"-indikatoren", strings.Join(Liste(e.Indikatoren), ","),
		"-netze", strings.Join(Liste(e.Netze), ","),
	}
	if neu {
		args = append(args, "-wahl", "neu")
	}
	return args
}

// MSIEigenschaften: Eigenschaftenzeile für den Windows Installer. Sie
// enthält keine Eingaben (Zentrale und Token gehen nicht über das MSI),
// nur feste Werte je Modus. Reparieren schreibt alle Dateien neu („a“),
// damit ein gleich alter, aber anders gebauter Agent (signiert gegen
// unsigniert) sicher ersetzt wird.
func MSIEigenschaften(m Modus, registrierungLoeschen bool) string {
	p := "REBOOT=ReallySuppress"
	switch m {
	case ModusReparieren:
		p += " REINSTALL=ALL REINSTALLMODE=vamus"
	case ModusEntfernen:
		if registrierungLoeschen {
			p += " OW_REG_LOESCHEN=1"
		}
	}
	return p
}

// RegFehlerArt ordnet die Ausgabe einer gescheiterten Einrichtung ein:
// „zert“ (Zertifikat der Zentrale), „netz“ (nicht erreichbar), „token“ (von
// der Zentrale abgelehnt) oder „sonst“. Bis 1.0.16 galt alles Übrige als
// abgelehntes Token, auch Fehler beim Einrichten des Dienstes.
func RegFehlerArt(ausgabe string) string {
	lo := strings.ToLower(ausgabe)
	switch {
	case strings.Contains(lo, "zertifikat") || strings.Contains(lo, "ca geliefert"):
		return "zert"
	case strings.Contains(lo, "keine verbindung") || strings.Contains(lo, "nicht gefunden") || strings.Contains(lo, "antwortet nicht") ||
		strings.Contains(lo, "nicht rechtzeitig") || strings.Contains(lo, "timeout"):
		return "netz"
	case strings.Contains(lo, "token"):
		return "token"
	}
	return "sonst"
}

// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"

	"github.com/garrulus-it/openwacht/internal/agent"
	"github.com/garrulus-it/openwacht/internal/msiid"
	"github.com/garrulus-it/openwacht/internal/setup"
	"github.com/garrulus-it/openwacht/internal/version"
)

const (
	fensterTit = "OpenWacht Agent Setup"
	quelle     = "openwacht-agent"
	mutexName  = "OpenWachtAgentSetup"
	dienstName = "openwacht-agent"
	resMSI     = 1 // RCDATA: Agent-MSI
	resSumme   = 2 // RCDATA: SHA-256 des MSI
	resExe     = 3 // RCDATA: SHA-256 der openwacht-agent.exe im MSI
	// Ab dieser Version kennt das MSI OW_REG_LOESCHEN (Entfernen samt Registrierung).
	regLoeschenAb = "1.0.6"
)

type lauf struct {
	a      *setup.Assistent
	sp     setup.Sprache
	ver    setup.Version
	exe    string // C:\Program Files\OpenWacht\openwacht-agent.exe
	befund setup.Befund
	lage   setup.Lage
	// installiertes Produkt (Produktcode, Version, Architektur)
	produkt     string
	produktVer  setup.Version
	registriert string // Zentrale aus agent.json
	modus       setup.Modus
	ein         setup.AgentEingaben
	protokoll   *setup.Protokoll
	erfolg      bool
	nurReg      bool // nur Registrierung wiederholen (Agent ist schon installiert)
}

func main() {
	setup.NurSystemDLLs()
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	l := &lauf{sp: setup.UISprache()}
	if !setup.EinmalStarten(mutexName) {
		setup.Meldung(fensterTit, l.sp.T("laeuft_schon"))
		return 1
	}
	var ok bool
	if l.ver, ok = setup.ParseVersion(version.Version); !ok {
		l.ver = setup.Version{0, 0, 1}
	}
	pf, err := setup.ProgrammOrdner()
	if err != nil {
		setup.Meldung(fensterTit, err.Error())
		return 1
	}
	l.exe = filepath.Join(pf, "OpenWacht", "openwacht-agent.exe")
	l.erkennen()
	if l.ein.Hostname, err = os.Hostname(); err == nil {
		l.ein.Hostname = strings.ToLower(l.ein.Hostname)
	}
	l.ein.Arten = []string{"dienst", "autodienste"}
	a, err := setup.Neu(fensterTit, "agent", l.sp)
	if err != nil {
		setup.Meldung(fensterTit, err.Error())
		return 1
	}
	l.a = a
	switch {
	case setup.WindowsZuAlt():
		l.fehler(l.T("nicht_moeglich"), l.T("win_alt_titel"), l.T("win_alt_text"))
	case l.lage == setup.ArchWindows:
		w := setup.WindowsArch()
		l.fehler(l.T("nicht_moeglich"), l.T("arch_win_titel"), l.T("arch_win_text", runtime.GOARCH, w, w))
	case l.lage == setup.NichtInstalliert:
		l.modus = setup.ModusNeu
		l.willkommen()
	default:
		l.istInstalliert()
	}
	a.Lauf()
	if l.protokoll != nil {
		l.protokoll.Ende(l.erfolg)
	}
	return 0
}

func (l *lauf) T(k string, args ...any) string { return l.sp.T(k, args...) }
func (l *lauf) beenden()                       { l.a.Beenden() }

// erkennen: installiertes MSI über beide UpgradeCodes, die Programmdatei
// und den Dienst. Ausgeführt wird dabei nichts.
func (l *lauf) erkennen() {
	l.befund, l.produkt, l.produktVer = setup.Befund{}, "", setup.Version{}
	for _, arch := range msiid.Architekturen {
		for _, p := range setup.MSIProdukte(msiid.UpgradeCode(arch)) {
			v := setup.MSIVersion(p)
			if l.produkt == "" || v.Vergleich(l.produktVer) > 0 {
				l.produkt, l.produktVer, l.befund.Arch = p, v, arch
			}
		}
	}
	l.befund.MSI = l.produktVer
	l.befund.Datei = setup.Dateiversion(l.exe)
	if a := setup.PEArch(l.exe); a != "" && l.befund.Arch == "" {
		l.befund.Arch = a
	}
	l.befund.Dienst = dienstZustand() != ""
	l.registriert = agent.RegistrierteZentrale(agent.DefaultDir)
	l.lage = setup.Beurteilen(l.ver, runtime.GOARCH, setup.WindowsArch(), l.befund)
}

// dienstZustand: "läuft", "angehalten" oder "" (kein Dienst).
func dienstZustand() string {
	m, err := mgr.Connect()
	if err != nil {
		return ""
	}
	defer m.Disconnect()
	s, err := m.OpenService(dienstName)
	if err != nil {
		return ""
	}
	defer s.Close()
	st, err := s.Query()
	if err != nil {
		return "?"
	}
	if st.State == svc.Running {
		return "laeuft"
	}
	return "steht"
}

func (l *lauf) dienstText() string {
	switch dienstZustand() {
	case "laeuft":
		return l.T("a_dienst_laeuft")
	case "":
		return l.T("a_dienst_fehlt")
	}
	return l.T("a_dienst_steht")
}

// --- Seiten -------------------------------------------------------------------

func (l *lauf) willkommen() {
	l.a.Zeige(&setup.Seite{Seitenbild: true,
		Elemente: []*setup.Element{
			{Art: setup.ArtTitel, Text: l.T("a_willkommen")},
			{Art: setup.ArtText, Text: l.T("a_willkommen_text")},
			{Art: setup.ArtText, Text: l.T("a_du_brauchst")},
			{Art: setup.ArtText, Text: " "},
			{Art: setup.ArtText, Text: l.T("version_zeile", l.ver, runtime.GOARCH), Klein: true, Leise: true},
		},
		Weiter: l.T("weiter"), Abbrechen: l.T("abbrechen"), BeiWeiter: l.registrierung, BeiAbbrechen: l.beenden,
	})
}

func (l *lauf) istInstalliert() {
	reg := l.T("a_nicht_reg", l.dienstText())
	if l.registriert != "" {
		reg = l.T("a_registriert", l.registriert, l.dienstText())
	}
	inst := l.befund.Version()
	var els []*setup.Element
	opt := func(text, unter string, an, aus bool) *setup.Element {
		return &setup.Element{Art: setup.ArtOption, Gruppe: 1, Text: text, Unter: unter, An: an, Aus: aus}
	}
	var akt, rep, neu *setup.Element
	switch l.lage {
	case setup.Aelter, setup.Gleich:
		akt = opt(l.T("aktualisieren", l.ver), l.T("a_aktualisieren_u"), l.lage == setup.Aelter, l.lage != setup.Aelter)
		rep = opt(l.T("reparieren"), l.T("a_reparieren_u"), l.lage == setup.Gleich, l.lage != setup.Gleich)
		neu = opt(l.T("a_neu"), l.T("a_neu_u"), false, false)
		els = append(els, akt, rep, neu)
	case setup.Neuer:
		els = append(els, &setup.Element{Art: setup.ArtFehler, Fett: l.T("neuer_titel"), Text: l.T("neuer_text", inst, l.ver)})
	case setup.ArchFremd:
		els = append(els, &setup.Element{Art: setup.ArtFehler, Fett: l.T("arch_fremd_titel"),
			Text: l.T("arch_fremd_text", l.befund.Arch, runtime.GOARCH, l.befund.Arch)})
	case setup.Unklar:
		if l.befund.NurReste(l.produkt) {
			l.resteFragen()
			return
		}
		if l.produkt == "" {
			l.fehler(l.T("nicht_moeglich"), l.T("unklar_titel"), l.T("a_unklar_hand"))
			return
		}
		els = append(els, &setup.Element{Art: setup.ArtFehler, Fett: l.T("unklar_titel"), Text: l.T("unklar_text")})
	}
	if l.produkt == "" && l.lage != setup.Unklar {
		// Programmdatei ohne MSI (Einrichtung von Hand): Entfernen geht nur von Hand.
		els = append(els, &setup.Element{Art: setup.ArtHinweis, Text: l.T("a_unklar_hand")})
	}
	var ent *setup.Element
	if l.produkt != "" {
		ent = opt(l.T("entfernen"), l.T("a_entfernen_u"), akt == nil, false)
		els = append(els, ent)
	}
	var fokus *setup.Element
	for _, e := range els {
		if e.Art == setup.ArtOption && e.An {
			fokus = e
		}
	}
	titel := l.T("ist_installiert", l.T("a_name"), inst)
	l.a.Zeige(&setup.Seite{Titel: titel, Untertitel: reg, Elemente: els, Fokus: fokus,
		Weiter: l.T("weiter"), Abbrechen: l.T("abbrechen"), BeiAbbrechen: l.beenden,
		BeiWeiter: func() {
			switch {
			case ent != nil && ent.An:
				l.entfernenFragen()
			case akt != nil && akt.An:
				l.modus = setup.ModusAktualisieren
				l.zusammenfassung()
			case rep != nil && rep.An:
				l.modus = setup.ModusReparieren
				l.zusammenfassung()
			case neu != nil && neu.An:
				l.modus = setup.ModusNeuEinrichten
				if l.registriert != "" && l.ein.Zentrale == "" {
					l.ein.Zentrale = l.registriert
				}
				l.registrierung()
			}
		},
	})
}

func (l *lauf) braucht() bool {
	return l.modus == setup.ModusNeu || l.modus == setup.ModusNeuEinrichten
}

func (l *lauf) schritt(n int) string {
	if !l.braucht() {
		return ""
	}
	return l.T("schritt", n, 4)
}

func (l *lauf) registrierung() {
	zen := &setup.Element{Art: setup.ArtFeld, Text: l.T("a_zentrale"), Wert: l.ein.Zentrale, Mono: true,
		Platzhalter: "https://zentrale.example:8444", MaxLaenge: 250}
	tok := &setup.Element{Art: setup.ArtFeld, Text: l.T("a_token"), Wert: l.ein.Token, Mono: true, Geheim: true, MaxLaenge: 200}
	host := &setup.Element{Art: setup.ArtFeld, Text: l.T("a_hostname"), Wert: l.ein.Hostname, Mono: true, Breite: 260, MaxLaenge: 253}
	pruef := &setup.Element{Art: setup.ArtKnopf, Text: l.T("a_pruefen")}
	hin := &setup.Element{Art: setup.ArtText, Text: l.T("a_pruefen_hinweis"), Klein: true, Leise: true}
	fehl := &setup.Element{Art: setup.ArtFehler, Versteckt: true}
	lesen := func() {
		l.ein.Zentrale, l.ein.Token, l.ein.Hostname = strings.TrimSpace(l.a.Wert(zen)), strings.TrimSpace(l.a.Wert(tok)), strings.TrimSpace(l.a.Wert(host))
		// Ohne Port spräche der Agent die Weboberfläche auf 443 an: 8444 ergänzen
		// und im Feld zeigen.
		if z := setup.ZentraleMitPort(l.ein.Zentrale); z != l.ein.Zentrale {
			l.ein.Zentrale = z
			l.a.SetzeWert(zen, z)
		}
	}
	felder := map[string]*setup.Element{"zentrale": zen, "token": tok, "hostname": host}
	// Ändert sich Zentrale oder Token, gilt das Ergebnis des Verbindungstests nicht mehr.
	vergessen := func() {
		if pruef.Ergebnis != setup.Offen {
			pruef.Unter, pruef.Ergebnis = "", setup.Offen
			l.a.Neuzeichnen()
		}
	}
	zen.BeiAenderung, tok.BeiAenderung = vergessen, vergessen
	zeigeFehler := func(err error) {
		fehl.Text, fehl.Versteckt = err.Error(), false
		var ef *setup.Eingabefehler
		if errors.As(err, &ef) {
			fehl.Text = ef.Text(l.sp)
			if f := felder[ef.Feld]; f != nil {
				fehl.Text = setup.OhneKuerzel(f.Text) + ": " + ef.Text(l.sp)
				l.a.Fokus(f)
			}
		}
		l.a.Neuzeichnen()
	}
	pruef.BeiKlick = func() {
		lesen()
		if err := l.ein.PruefenRegistrierung(); err != nil {
			zeigeFehler(err)
			return
		}
		fehl.Versteckt = true
		pruef.Unter, pruef.Ergebnis = l.T("a_pruefen_laeuft"), setup.Laeuft
		l.a.Neuzeichnen()
		z, t := l.ein.Zentrale, l.ein.Token
		go func() {
			err := agent.Verbindungstest(context.Background(), z, t)
			l.a.ImFenster(func() {
				if strings.TrimSpace(l.a.Wert(zen)) != z || strings.TrimSpace(l.a.Wert(tok)) != t {
					return // Eingaben inzwischen geändert: Ergebnis gilt nicht mehr
				}
				switch {
				case err == nil:
					pruef.Unter, pruef.Ergebnis = l.T("a_pruefen_ok"), setup.Erledigt
				case agent.FremdeZentrale(err):
					pruef.Unter, pruef.Ergebnis = l.T("a_pruefen_fremd"), setup.Fehlgeschlagen
				default:
					pruef.Unter, pruef.Ergebnis = l.T("a_pruefen_fehler", kurz(err)), setup.Fehlgeschlagen
				}
				l.a.Neuzeichnen()
			})
		}()
	}
	zurueck := l.willkommen
	if l.befund.Installiert() {
		zurueck = l.istInstalliert
	}
	fokus := zen
	if l.ein.Zentrale != "" {
		fokus = tok
	}
	l.a.Zeige(&setup.Seite{Titel: l.T("a_reg_titel"), Untertitel: l.T("a_reg_unter"), Schritt: l.schritt(1),
		Elemente: []*setup.Element{zen, tok, host, pruef, hin, fehl}, Fokus: fokus,
		Zurueck: l.T("zurueck"), Weiter: l.T("weiter"), Abbrechen: l.T("abbrechen"),
		BeiZurueck: func() { lesen(); zurueck() }, BeiAbbrechen: l.beenden,
		BeiWeiter: func() {
			lesen()
			if err := l.ein.PruefenRegistrierung(); err != nil {
				zeigeFehler(err)
				return
			}
			if l.nurReg {
				l.zusammenfassung()
				return
			}
			l.sensoren()
		},
	})
}

func kurz(err error) string {
	s := err.Error()
	if i := strings.LastIndex(s, ": "); i > 0 && len(s) > 90 {
		s = s[i+2:]
	}
	return setup.OhneGeheimnis(s)
}

func (l *lauf) sensoren() {
	hat := map[string]bool{}
	for _, a := range l.ein.Arten {
		hat[a] = true
	}
	ordner := &setup.Element{Art: setup.ArtFeld, Wert: l.ein.Ordner, Mono: true, Einzug: true, Platzhalter: `C:\Daten\Export`, MaxLaenge: 250, Aus: !hat["datei"]}
	ind := &setup.Element{Art: setup.ArtFeld, Wert: l.ein.Indikatoren, Einzug: true, Platzhalter: "SwyxServer", MaxLaenge: 250, Aus: !hat["leistungsindikator"]}
	fehl := &setup.Element{Art: setup.ArtFehler, Versteckt: true}
	// Ordner per Windows-Dialog wählen; der Pfad kommt mit Komma an die Liste.
	waehlen := &setup.Element{Art: setup.ArtKnopf, Text: l.T("a_ordner_waehlen"), Einzug: true, Aus: !hat["datei"]}
	waehlen.BeiKlick = func() {
		pfad, err := l.a.OrdnerWaehlen(l.T("a_ordner_dialog"))
		if err != nil {
			fehl.Text, fehl.Versteckt = err.Error(), false
			l.a.Neuzeichnen()
			return
		}
		if pfad == "" {
			return
		}
		l.a.SetzeWert(ordner, setup.OrdnerAnhaengen(l.a.Wert(ordner), pfad))
		l.a.Fokus(ordner)
	}
	var els []*setup.Element
	kaesten := map[string]*setup.Element{}
	for _, art := range setup.Sensorarten {
		k := &setup.Element{Art: setup.ArtKasten, Text: l.T("a_s_" + art), An: hat[art]}
		kaesten[art] = k
		els = append(els, k)
		switch art {
		case "datei":
			k.BeiAenderung = func() { ordner.Aus, waehlen.Aus = !k.An, !k.An; l.a.Neuzeichnen() }
			els = append(els, ordner, waehlen)
		case "leistungsindikator":
			k.BeiAenderung = func() { ind.Aus = !k.An; l.a.Neuzeichnen() }
			els = append(els, ind)
		}
	}
	komma := &setup.Element{Art: setup.ArtText, Text: l.T("a_komma"), Klein: true, Leise: true}
	els = append(els, komma, fehl)
	lesen := func() {
		l.ein.Arten = nil
		for _, art := range setup.Sensorarten {
			if kaesten[art].An {
				l.ein.Arten = append(l.ein.Arten, art)
			}
		}
		l.ein.Ordner, l.ein.Indikatoren = l.a.Wert(ordner), l.a.Wert(ind)
		if !kaesten["datei"].An {
			l.ein.Ordner = ""
		}
		if !kaesten["leistungsindikator"].An {
			l.ein.Indikatoren = ""
		}
	}
	l.a.Zeige(&setup.Seite{Titel: l.T("a_sens_titel"), Untertitel: l.T("a_sens_unter"), Schritt: l.schritt(2),
		Elemente: els, Fokus: kaesten["dienst"],
		Zurueck: l.T("zurueck"), Weiter: l.T("weiter"), Abbrechen: l.T("abbrechen"),
		BeiZurueck: func() { lesen(); l.registrierung() }, BeiAbbrechen: l.beenden,
		BeiWeiter: func() {
			lesen()
			n := l.ein.Netze
			l.ein.Netze = ""
			err := l.ein.PruefenFreigaben()
			l.ein.Netze = n
			if err != nil {
				fehl.Text, fehl.Versteckt, komma.Versteckt = err.Error(), false, true
				var ef *setup.Eingabefehler
				if errors.As(err, &ef) {
					fehl.Text = ef.Text(l.sp)
					switch ef.Feld {
					case "ordner":
						fehl.Text = setup.OhneKuerzel(l.T("a_s_datei")) + " " + ef.Text(l.sp)
						l.a.Fokus(ordner)
					case "indikatoren":
						fehl.Text = setup.OhneKuerzel(l.T("a_s_leistungsindikator")) + " " + ef.Text(l.sp)
						l.a.Fokus(ind)
					}
				}
				l.a.Neuzeichnen()
				return
			}
			l.sammler()
		},
	})
}

func (l *lauf) sammler() {
	netze := &setup.Element{Art: setup.ArtFeld, Text: l.T("a_netze"), Wert: l.ein.Netze, Mono: true, Platzhalter: "10.20.0.0/24", MaxLaenge: 250}
	fehl := &setup.Element{Art: setup.ArtFehler, Versteckt: true}
	l.a.Zeige(&setup.Seite{Titel: l.T("a_sammler_titel"), Untertitel: l.T("a_sammler_unter"), Schritt: l.schritt(3),
		Elemente: []*setup.Element{
			{Art: setup.ArtText, Text: l.T("a_sammler_text")}, netze,
			{Art: setup.ArtText, Text: l.T("a_netze_hinweis"), Klein: true, Leise: true}, fehl,
		},
		Fokus: netze, Zurueck: l.T("zurueck"), Weiter: l.T("weiter"), Abbrechen: l.T("abbrechen"),
		BeiZurueck: func() { l.ein.Netze = l.a.Wert(netze); l.sensoren() }, BeiAbbrechen: l.beenden,
		BeiWeiter: func() {
			l.ein.Netze = l.a.Wert(netze)
			if err := l.ein.PruefenFreigaben(); err != nil {
				fehl.Text, fehl.Versteckt = err.Error(), false
				var ef *setup.Eingabefehler
				if errors.As(err, &ef) {
					fehl.Text = ef.Text(l.sp)
				}
				l.a.Fokus(netze)
				l.a.Neuzeichnen()
				return
			}
			l.zusammenfassung()
		},
	})
}

func (l *lauf) zusammenfassung() {
	var zeilen [][2]string
	aktion := map[setup.Modus]string{
		setup.ModusNeu: setup.OhneKuerzel(l.T("installieren")), setup.ModusAktualisieren: setup.OhneKuerzel(l.T("aktualisieren", l.ver)),
		setup.ModusReparieren: setup.OhneKuerzel(l.T("reparieren")), setup.ModusNeuEinrichten: setup.OhneKuerzel(l.T("a_neu")),
	}[l.modus]
	if l.nurReg {
		aktion = setup.OhneKuerzel(l.T("a_neu"))
	}
	zeilen = append(zeilen, [2]string{l.T("a_z_aktion"), aktion})
	if l.braucht() {
		keine := func(s string) string {
			if s == "" {
				return l.T("a_keine")
			}
			return s
		}
		zeilen = append(zeilen,
			[2]string{l.T("a_z_zentrale"), l.ein.Zentrale},
			[2]string{l.T("a_z_token"), l.T("a_z_token_wert")},
			[2]string{l.T("a_z_name"), l.ein.Hostname},
			[2]string{l.T("a_z_sensoren"), keine(strings.Join(l.ein.Arten, ", "))},
			[2]string{l.T("a_z_sammler"), keine(strings.Join(setup.Liste(l.ein.Netze), ", "))})
	}
	zeilen = append(zeilen, [2]string{l.T("a_z_ziel"), filepath.Dir(l.exe) + `\`}, [2]string{l.T("a_z_dienst"), dienstName})
	zurueck := l.sammler
	switch {
	case l.nurReg:
		zurueck = l.registrierung
	case !l.braucht():
		zurueck = l.istInstalliert
	}
	l.a.Zeige(&setup.Seite{Titel: l.T("a_zus_titel"), Untertitel: l.T("a_zus_unter"), Schritt: l.schritt(4),
		Elemente: []*setup.Element{{Art: setup.ArtTabelle, Zeilen: zeilen}},
		Zurueck:  l.T("zurueck"), Weiter: l.T("installieren"), Abbrechen: l.T("abbrechen"),
		BeiZurueck: zurueck, BeiAbbrechen: l.beenden, BeiWeiter: l.installieren,
	})
}

func (l *lauf) fehler(titel, fett, text string) {
	els := []*setup.Element{{Art: setup.ArtFehler, Fett: fett, Text: text}}
	if l.protokoll != nil {
		els = append(els, &setup.Element{Art: setup.ArtText, Text: l.T("ereignis", quelle), Klein: true, Leise: true},
			&setup.Element{Art: setup.ArtProtokoll, Text: l.T("details"), Wert: l.protokoll.Text(), Hoehe: 96})
	}
	l.a.Zeige(&setup.Seite{Titel: titel, Elemente: els, Weiter: l.T("schliessen"), BeiWeiter: l.beenden})
}

// --- Installieren ---------------------------------------------------------------

// regFehler: Registrierung gescheitert (Agent installiert, nicht registriert).
type regFehler struct {
	ausgabe string
	art     string // "token", "netz", "zert"
}

func (e *regFehler) Error() string { return e.ausgabe }

func (l *lauf) installieren() {
	var st []setup.Schritt
	idx := map[string]int{}
	add := func(k, t string) { idx[k] = len(st); st = append(st, setup.Schritt{Text: t}) }
	if !l.nurReg {
		add("pruefen", l.T("a_st_pruefen"))
		add("msi", l.T("a_st_msi"))
	}
	if l.braucht() || l.nurReg {
		add("reg", l.T("a_st_registrieren"))
	}
	add("dienst", l.T("a_st_dienst"))
	schritte := &setup.Element{Art: setup.ArtSchritte, Schritte: st}
	balken := &setup.Element{Art: setup.ArtFortschritt}
	prot := &setup.Element{Art: setup.ArtProtokoll, Text: l.T("protokoll"), Hoehe: 84}
	abbruch := false
	l.a.Zeige(&setup.Seite{Titel: l.T("a_inst_titel"), Untertitel: l.T("a_inst_unter"),
		Elemente: []*setup.Element{schritte, balken, prot}, Abbrechen: l.T("abbrechen"),
		BeiAbbrechen: func() { abbruch = true }})
	l.a.Sperren(true)
	if l.protokoll == nil {
		l.protokoll = setup.NeuesProtokoll("OpenWacht-Agent-Setup", nil)
	}
	l.protokoll.Melden(func(z string) { l.a.ImFenster(func() { l.a.Anhaengen(prot, z) }) })
	stand := func(k string, z setup.Zustand) {
		i, ok := idx[k]
		if !ok {
			return
		}
		l.a.ImFenster(func() {
			schritte.Schritte[i].Zustand = z
			l.a.Neuzeichnen()
		})
	}
	anteil := func(a float64) { l.a.ImFenster(func() { balken.Anteil = a; l.a.Neuzeichnen() }) }
	go func() {
		runtime.LockOSThread()
		neustart, err := l.installation(stand, anteil, func() bool { return abbruch })
		l.a.ImFenster(func() {
			l.a.Sperren(false)
			l.erkennen()
			var rf *regFehler
			switch {
			case errors.As(err, &rf):
				l.protokoll.Zeile("Registrierung: %s", rf.ausgabe)
				setup.Ereignis(quelle, "OpenWacht Agent Setup: "+rf.ausgabe)
				l.regFehlgeschlagen(rf)
			case err != nil:
				l.protokoll.Zeile("Fehler: %v", err)
				setup.Ereignis(quelle, "OpenWacht Agent Setup: "+err.Error())
				l.fehler(l.T("fehler_titel"), l.T("fehler_allgemein"), err.Error())
			default:
				l.erfolg = true
				l.fertig(neustart)
			}
		})
	}()
}

func (l *lauf) installation(stand func(string, setup.Zustand), anteil func(float64), abbruch func() bool) (neustart bool, err error) {
	p := l.protokoll
	if !l.nurReg {
		stand("pruefen", setup.Laeuft)
		daten, err := setup.Nutzlast(resMSI)
		if err != nil {
			return false, err
		}
		var sum [32]byte
		sb, err := setup.Nutzlast(resSumme)
		if err != nil || len(sb) != 32 {
			return false, errors.New("Prüfsumme des Pakets fehlt")
		}
		copy(sum[:], sb)
		dir, err := setup.GeschuetzterOrdner("OpenWacht-Agent-Paket")
		if err != nil {
			return false, err
		}
		defer os.RemoveAll(dir)
		gd, err := setup.SchreibenUndPruefen(filepath.Join(dir, fmt.Sprintf("openwacht-agent_%s_%s.msi", l.ver, runtime.GOARCH)), daten, sum)
		if err != nil {
			return false, err
		}
		defer gd.Schliessen(true)
		p.Zeile("Paket %s geprüft (SHA-256 %x)", filepath.Base(gd.Pfad), sum[:8])
		stand("pruefen", setup.Erledigt)
		if abbruch() {
			return false, &setup.MSIFehler{Code: setup.MSIAbgebrochen}
		}

		stand("msi", setup.Laeuft)
		m := l.modus
		if m == setup.ModusNeuEinrichten {
			m = setup.ModusAktualisieren
			if l.lage == setup.Gleich {
				m = setup.ModusReparieren
			}
		}
		eig := setup.MSIEigenschaften(m, false)
		p.Zeile("Windows Installer: %s", eig)
		log := ""
		if d := p.Ordner(); d != "" {
			log = filepath.Join(d, "windows-installer.log")
		}
		neustart, err = setup.MSIInstallieren(gd.Pfad, eig, log, setup.MSIRueckmeldung{
			Fortschritt: anteil, Abbruch: abbruch,
			Meldung: func(s string) { p.Zeile("Windows Installer: %s", s) },
		})
		if err != nil {
			return false, err
		}
		p.Zeile("Windows Installer fertig")
		stand("msi", setup.Erledigt)
	}
	if l.braucht() || l.nurReg {
		stand("reg", setup.Laeuft)
		if err := l.registrieren(); err != nil {
			stand("reg", setup.Fehlgeschlagen)
			return neustart, err
		}
		stand("reg", setup.Erledigt)
	}
	stand("dienst", setup.Laeuft)
	for i := 0; i < 20 && dienstZustand() != "laeuft"; i++ {
		time.Sleep(500 * time.Millisecond)
	}
	if dienstZustand() == "laeuft" {
		stand("dienst", setup.Erledigt)
		p.Zeile("Dienst %s läuft", dienstName)
	} else {
		stand("dienst", setup.Fehlgeschlagen)
		p.Zeile("Dienst %s läuft nicht", dienstName)
	}
	anteil(1)
	return neustart, nil
}

// registrieren: das installierte openwacht-agent.exe mit „paket-einrichten“
// aufrufen, das Token über die Standardeingabe. Die Datei liegt am festen
// Ort unter Program Files (nicht aus der Registry), wird ohne Schreib- und
// Löschfreigabe geöffnet und gegen die Prüfsumme aus dem Paket geprüft;
// solange das Handle offen ist, kann sie niemand tauschen.
func (l *lauf) registrieren() error {
	p := l.protokoll
	soll, err := setup.Nutzlast(resExe)
	if err != nil || len(soll) != 32 {
		return errors.New("Prüfsumme der Programmdatei fehlt")
	}
	u, _ := windows.UTF16PtrFromString(l.exe)
	h, err := windows.CreateFile(u, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return fmt.Errorf("%s öffnen: %w", l.exe, err)
	}
	f := os.NewFile(uintptr(h), l.exe)
	defer f.Close()
	hs := sha256.New()
	if _, err := io.Copy(hs, f); err != nil {
		return err
	}
	if subtle.ConstantTimeCompare(hs.Sum(nil), soll) != 1 {
		return errors.New(l.T("a_datei_abweichend"))
	}
	args := l.ein.PaketArgumente(l.modus == setup.ModusNeuEinrichten || l.nurReg)
	p.Zeile("openwacht-agent %s", strings.Join(args, " "))
	cmd := exec.Command(l.exe, args...)
	cmd.Dir = filepath.Dir(l.exe)
	cmd.Stdin = strings.NewReader(l.ein.Token + "\n")
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	err = cmd.Run()
	ausgabe := setup.OhneGeheimnis(strings.TrimSpace(out.String()))
	for _, z := range strings.Split(ausgabe, "\n") {
		if z = strings.TrimSpace(z); z != "" {
			p.Zeile("  %s", z)
		}
	}
	if err == nil {
		return nil
	}
	rf := &regFehler{ausgabe: ausgabe, art: setup.RegFehlerArt(ausgabe)}
	if rf.ausgabe == "" {
		rf.ausgabe = err.Error()
	}
	return rf
}

func (l *lauf) regFehlgeschlagen(rf *regFehler) {
	fett := map[string]string{"token": l.T("a_reg_fehl_token"), "netz": l.T("a_reg_fehl_netz"), "zert": l.T("a_reg_fehl_zert"),
		"sonst": l.T("a_reg_fehl_sonst")}[rf.art]
	text := l.T("a_reg_fehl_text")
	if rf.art == "sonst" {
		text = l.T("a_reg_fehl_sonst_text")
	}
	seite := &setup.Seite{Titel: l.T("a_reg_fehl_titel"),
		Elemente: []*setup.Element{
			{Art: setup.ArtFehler, Fett: fett, Text: text},
			{Art: setup.ArtText, Text: l.T("ereignis", quelle), Klein: true, Leise: true},
			{Art: setup.ArtProtokoll, Wert: l.protokoll.Text(), Hoehe: 90},
		},
		Weiter: l.T("a_neues_token"), Abbrechen: l.T("schliessen"), BeiAbbrechen: l.beenden,
		BeiWeiter: func() {
			l.nurReg, l.ein.Token = true, ""
			l.registrierung()
		},
	}
	l.a.Zeige(seite)
}

func (l *lauf) fertig(neustart bool) {
	els := []*setup.Element{{Art: setup.ArtTitel, Text: setup.OhneKuerzel(l.T("fertig"))}}
	if dienstZustand() == "laeuft" {
		els = append(els, &setup.Element{Art: setup.ArtOK, Text: l.T("a_fertig_laeuft")})
	} else {
		els = append(els, &setup.Element{Art: setup.ArtFehler, Text: l.T("a_fertig_steht", l.dienstText())})
	}
	if l.braucht() || l.nurReg {
		els = append(els, &setup.Element{Art: setup.ArtText, Text: l.T("a_fertig_hosts", l.ein.Hostname)})
	} else {
		els = append(els, &setup.Element{Art: setup.ArtText, Text: l.T("a_fertig_update")})
	}
	if neustart {
		els = append(els, &setup.Element{Art: setup.ArtHinweis, Text: l.T("a_neustart")})
	}
	els = append(els, &setup.Element{Art: setup.ArtText, Text: l.T("a_fertig_aendern"), Klein: true, Leise: true})
	l.a.Zeige(&setup.Seite{Seitenbild: true, Elemente: els, Weiter: l.T("fertig"), BeiWeiter: l.beenden})
}

// --- Entfernen ------------------------------------------------------------------

// resteFragen (1.0.17): Dienst ohne Paket und Programmdatei. Das Setup
// entfernt Dienst, geplante Aufgabe und Ereignisquelle und richtet danach neu
// ein; die Registrierung bleibt.
func (l *lauf) resteFragen() {
	l.a.Zeige(&setup.Seite{Titel: l.T("a_reste_titel"),
		Elemente: []*setup.Element{{Art: setup.ArtText, Text: l.T("a_reste_text")}},
		Weiter:   l.T("a_reste_knopf"), Abbrechen: l.T("abbrechen"), BeiAbbrechen: l.beenden,
		BeiWeiter: l.resteEntfernen,
	})
}

func (l *lauf) resteEntfernen() {
	schritte := &setup.Element{Art: setup.ArtSchritte, Schritte: []setup.Schritt{{Text: l.T("a_reste_st")}}}
	prot := &setup.Element{Art: setup.ArtProtokoll, Text: l.T("protokoll"), Hoehe: 96}
	l.a.Zeige(&setup.Seite{Titel: l.T("a_reste_titel"), Elemente: []*setup.Element{schritte, prot}})
	l.a.Sperren(true)
	l.protokoll = setup.NeuesProtokoll("OpenWacht-Agent-Setup", func(z string) { l.a.ImFenster(func() { l.a.Anhaengen(prot, z) }) })
	go func() {
		runtime.LockOSThread()
		p := l.protokoll
		l.a.ImFenster(func() { schritte.Schritte[0].Zustand = setup.Laeuft; l.a.Neuzeichnen() })
		p.Zeile("Reste ohne Paket und Programmdatei: Dienst %s und geplante Aufgabe entfernen", dienstName)
		err := agent.RemoveService()
		l.a.ImFenster(func() {
			l.a.Sperren(false)
			if err != nil {
				p.Zeile("Fehler: %v", err)
				setup.Ereignis(quelle, "OpenWacht Agent Setup: "+err.Error())
				l.fehler(l.T("fehler_titel"), l.T("fehler_allgemein"), err.Error())
				return
			}
			p.Zeile("Reste entfernt")
			l.erkennen()
			if l.lage != setup.NichtInstalliert {
				l.fehler(l.T("nicht_moeglich"), l.T("unklar_titel"), l.T("a_reste_noch"))
				return
			}
			l.modus = setup.ModusNeu
			l.willkommen()
		})
	}()
}

func (l *lauf) entfernenFragen() {
	reg := &setup.Element{Art: setup.ArtKasten, Text: l.T("a_ent_reg")}
	l.a.Zeige(&setup.Seite{Titel: l.T("a_ent_titel"), Fokus: reg,
		Elemente: []*setup.Element{
			{Art: setup.ArtText, Text: l.T("a_ent_text")}, reg,
			{Art: setup.ArtText, Text: l.T("a_ent_reg_u"), Klein: true, Leise: true, Einzug: true},
		},
		Zurueck: l.T("zurueck"), Weiter: l.T("entfernen"), WeiterGefahr: true, Abbrechen: l.T("abbrechen"),
		BeiZurueck: l.istInstalliert, BeiAbbrechen: l.beenden,
		BeiWeiter: func() { l.entfernen(reg.An) },
	})
}

func (l *lauf) entfernen(regLoeschen bool) {
	st := []setup.Schritt{{Text: l.T("a_st_entfernen")}}
	if regLoeschen {
		st = append(st, setup.Schritt{Text: l.T("a_st_daten")})
	}
	schritte := &setup.Element{Art: setup.ArtSchritte, Schritte: st}
	balken := &setup.Element{Art: setup.ArtFortschritt}
	prot := &setup.Element{Art: setup.ArtProtokoll, Text: l.T("protokoll"), Hoehe: 96}
	l.a.Zeige(&setup.Seite{Titel: l.T("a_ent_titel"), Elemente: []*setup.Element{schritte, balken, prot}})
	l.a.Sperren(true)
	l.protokoll = setup.NeuesProtokoll("OpenWacht-Agent-Setup", func(z string) { l.a.ImFenster(func() { l.a.Anhaengen(prot, z) }) })
	stand := func(i int, z setup.Zustand) {
		l.a.ImFenster(func() { schritte.Schritte[i].Zustand = z; l.a.Neuzeichnen() })
	}
	go func() {
		runtime.LockOSThread()
		p := l.protokoll
		stand(0, setup.Laeuft)
		alt, _ := setup.ParseVersion(regLoeschenAb)
		kennt := l.produktVer.Vergleich(alt) >= 0
		eig := setup.MSIEigenschaften(setup.ModusEntfernen, regLoeschen && kennt)
		p.Zeile("Windows Installer: Produkt %s (%s), %s", l.produkt, l.produktVer, eig)
		log := ""
		if d := p.Ordner(); d != "" {
			log = filepath.Join(d, "windows-installer.log")
		}
		neustart, err := setup.MSIEntfernen(l.produkt, eig, log, setup.MSIRueckmeldung{
			Fortschritt: func(a float64) { l.a.ImFenster(func() { balken.Anteil = a; l.a.Neuzeichnen() }) },
			Meldung:     func(s string) { p.Zeile("Windows Installer: %s", s) },
		})
		if err == nil {
			stand(0, setup.Erledigt)
			if regLoeschen {
				stand(1, setup.Laeuft)
				if !kennt {
					err = registrierungLoeschen(p)
				}
				if err == nil {
					stand(1, setup.Erledigt)
				}
			}
		}
		l.a.ImFenster(func() {
			l.a.Sperren(false)
			if err != nil {
				p.Zeile("Fehler: %v", err)
				setup.Ereignis(quelle, "OpenWacht Agent Setup: "+err.Error())
				l.fehler(l.T("fehler_titel"), l.T("fehler_allgemein"), err.Error())
				return
			}
			l.erfolg = true
			els := []*setup.Element{{Art: setup.ArtOK, Text: l.T("a_entfernt")}}
			if neustart {
				els = append(els, &setup.Element{Art: setup.ArtHinweis, Text: l.T("a_neustart")})
			}
			l.a.Zeige(&setup.Seite{Titel: l.T("entfernt_titel"), Elemente: els, Weiter: l.T("fertig"), BeiWeiter: l.beenden})
		})
	}()
}

// registrierungLoeschen: für MSI vor 1.0.6, die OW_REG_LOESCHEN nicht
// kennen. Löscht nur Dateien direkt im Agent-Verzeichnis (keine Ordner,
// keine Verknüpfungen) und dann das Verzeichnis selbst.
func registrierungLoeschen(p *setup.Protokoll) error {
	dir := agent.DefaultDir
	if setup.Verknuepfung(dir) {
		return fmt.Errorf("%s ist eine Verknüpfung; bitte von Hand prüfen", dir)
	}
	ents, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, e := range ents {
		f := filepath.Join(dir, e.Name())
		if e.IsDir() || setup.Verknuepfung(f) {
			return fmt.Errorf("unerwarteter Eintrag %s; bitte von Hand prüfen", f)
		}
		if err := os.Remove(f); err != nil {
			return err
		}
	}
	if err := os.Remove(dir); err != nil {
		return err
	}
	p.Zeile("Registrierung gelöscht: %s", dir)
	return nil
}

// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/garrulus-it/openwacht/internal/setup"
	"github.com/garrulus-it/openwacht/internal/version"
)

const (
	exeName    = "openwacht-desktop.exe"
	setupName  = "openwacht-desktop-setup.exe"
	lnkName    = "OpenWacht Desktop.lnk"
	uninstKey  = `Software\Microsoft\Windows\CurrentVersion\Uninstall\OpenWachtDesktop`
	quelle     = "openwacht-desktop"
	resNutz    = 1 // RCDATA: openwacht-desktop.exe
	resSumme   = 2 // RCDATA: SHA-256 der Nutzlast (32 Byte)
	mutexName  = "OpenWachtDesktopSetup"
	fensterTit = "OpenWacht Desktop Setup"
)

type lauf struct {
	a           *setup.Assistent
	sp          setup.Sprache
	ver         setup.Version
	ziel        string // C:\Program Files\OpenWacht\Desktop
	exe         string
	befund      setup.Befund
	lage        setup.Lage
	eigen       *os.File // die laufende Setup-Datei, ab Start gegen Schreiben und Umbenennen gesperrt
	startmen    bool
	desktop     bool
	protokoll   *setup.Protokoll
	installiert bool
}

func main() {
	setup.NurSystemDLLs()
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	l := &lauf{sp: setup.UISprache(), startmen: true}
	// Eigene Datei sofort ohne Schreib- und Löschfreigabe öffnen: Ab hier
	// kann niemand sie ersetzen, bevor die Kopie für „Apps“ entsteht.
	l.eigen = eigeneDatei()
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
	l.ziel = filepath.Join(pf, "OpenWacht", "Desktop")
	l.exe = filepath.Join(l.ziel, exeName)
	l.erkennen()
	a, err := setup.Neu(fensterTit, "desktop", l.sp)
	if err != nil {
		setup.Meldung(fensterTit, err.Error())
		return 1
	}
	l.a = a
	switch {
	case setup.WindowsZuAlt():
		l.fehler(l.sp.T("win_alt_titel"), l.sp.T("win_alt_text"), "")
	case len(args) > 0 && args[0] == "entfernen" && l.befund.Installiert():
		l.entfernenFragen(false)
	case l.lage == setup.NichtInstalliert:
		l.willkommen()
	default:
		l.istInstalliert()
	}
	a.Lauf()
	if l.protokoll != nil {
		l.protokoll.Ende(l.installiert)
	}
	return 0
}

func eigeneDatei() *os.File {
	p, err := os.Executable()
	if err != nil {
		return nil
	}
	u, _ := windows.UTF16PtrFromString(p)
	h, err := windows.CreateFile(u, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil
	}
	return os.NewFile(uintptr(h), p)
}

func (l *lauf) erkennen() {
	l.befund = setup.Befund{Datei: setup.Dateiversion(l.exe), Arch: setup.PEArch(l.exe)}
	if l.befund.Datei.Null() {
		if _, err := os.Stat(l.exe); err == nil {
			l.befund.Arch = setup.PEArch(l.exe)
			l.befund.Dienst = true // Datei ohne lesbare Version
		}
	}
	l.lage = setup.Beurteilen(l.ver, runtime.GOARCH, setup.WindowsArch(), l.befund)
}

func (l *lauf) T(k string, args ...any) string { return l.sp.T(k, args...) }

func (l *lauf) beenden() { l.a.Beenden() }

// --- Seiten -------------------------------------------------------------------

func (l *lauf) willkommen() {
	l.a.Zeige(&setup.Seite{Seitenbild: true,
		Elemente: []*setup.Element{
			{Art: setup.ArtTitel, Text: l.T("d_willkommen")},
			{Art: setup.ArtText, Text: l.T("d_willkommen_text")},
			{Art: setup.ArtText, Text: l.T("d_alle_benutzer")},
			{Art: setup.ArtText, Text: l.ziel, Mono: true},
			{Art: setup.ArtText, Text: " "},
			{Art: setup.ArtText, Text: l.T("version_zeile", l.ver, runtime.GOARCH), Klein: true, Leise: true},
		},
		Weiter: l.T("weiter"), Abbrechen: l.T("abbrechen"),
		BeiWeiter: l.optionen, BeiAbbrechen: l.beenden,
	})
}

func (l *lauf) optionen() {
	sm := &setup.Element{Art: setup.ArtKasten, Text: l.T("d_startmenue"), An: l.startmen}
	ds := &setup.Element{Art: setup.ArtKasten, Text: l.T("d_desktopsymbol"), An: l.desktop}
	mb := (len(nutzlastOderNil()) + 1<<20 - 1) >> 20
	zurueck := l.willkommen
	if l.befund.Installiert() {
		zurueck = l.istInstalliert
	}
	l.a.Zeige(&setup.Seite{Titel: l.T("d_optionen"), Untertitel: l.T("d_optionen_unter"), Schritt: l.T("schritt", 1, 2),
		Elemente: []*setup.Element{sm, ds,
			{Art: setup.ArtHinweis, Text: l.T("d_ziel_fest", l.ziel, mb)},
			{Art: setup.ArtText, Text: l.T("d_profil"), Klein: true, Leise: true},
		},
		Zurueck: l.T("zurueck"), Weiter: l.T("installieren"), Abbrechen: l.T("abbrechen"),
		BeiZurueck: zurueck, BeiAbbrechen: l.beenden, Fokus: sm,
		BeiWeiter: func() {
			l.startmen, l.desktop = sm.An, ds.An
			l.laufendeApp(l.installieren)
		},
	})
}

func (l *lauf) istInstalliert() {
	inst := l.befund.Version()
	var opts []*setup.Element
	var akt, rep *setup.Element
	switch l.lage {
	case setup.Aelter, setup.Gleich:
		akt = &setup.Element{Art: setup.ArtOption, Gruppe: 1, Text: l.T("aktualisieren", l.ver), Unter: l.T("d_aktualisieren_u"),
			An: l.lage == setup.Aelter, Aus: l.lage != setup.Aelter}
		rep = &setup.Element{Art: setup.ArtOption, Gruppe: 1, Text: l.T("reparieren"), Unter: l.T("d_reparieren_u"),
			An: l.lage == setup.Gleich, Aus: l.lage != setup.Gleich}
		opts = append(opts, akt, rep)
	case setup.ArchWindows:
		l.fehler(l.T("nicht_moeglich"), l.T("arch_win_titel"), l.T("arch_win_text", runtime.GOARCH, setup.WindowsArch(), setup.WindowsArch()))
		return
	}
	ent := &setup.Element{Art: setup.ArtOption, Gruppe: 1, Text: l.T("entfernen"), Unter: l.T("d_entfernen_u"), An: len(opts) == 0}
	opts = append(opts, ent)
	els := opts
	titel := l.T("ist_installiert", l.T("d_name"), inst)
	if inst.Null() {
		titel = l.T("ist_installiert", l.T("d_name"), "")
	}
	switch l.lage {
	case setup.Neuer:
		els = append([]*setup.Element{{Art: setup.ArtFehler, Fett: l.T("neuer_titel"), Text: l.T("neuer_text", inst, l.ver)}}, els...)
	case setup.ArchFremd:
		els = append([]*setup.Element{{Art: setup.ArtFehler, Fett: l.T("arch_fremd_titel"),
			Text: l.T("arch_fremd_text", l.befund.Arch, runtime.GOARCH, l.befund.Arch)}}, els...)
	case setup.Unklar:
		els = append([]*setup.Element{{Art: setup.ArtFehler, Fett: l.T("unklar_titel"), Text: l.T("unklar_text")}}, els...)
	}
	fokus := ent
	for _, o := range opts {
		if o.An {
			fokus = o
		}
	}
	l.a.Zeige(&setup.Seite{Titel: titel, Untertitel: l.T("was_tun"), Elemente: els, Fokus: fokus,
		Weiter: l.T("weiter"), Abbrechen: l.T("abbrechen"), BeiAbbrechen: l.beenden,
		BeiWeiter: func() {
			switch {
			case ent.An:
				l.entfernenFragen(true)
			case akt != nil && (akt.An || rep.An):
				l.startmen = vorhanden(l.lnkStartmenue())
				l.desktop = vorhanden(l.lnkDesktop())
				l.optionen()
			}
		},
	})
}

func vorhanden(p string) bool {
	_, err := os.Stat(p)
	return p != "" && err == nil
}

// laufendeApp prüft, ob OpenWacht Desktop noch läuft (in allen Sitzungen),
// und fragt dann, bevor weiter ausgeführt wird.
func (l *lauf) laufendeApp(weiter func()) {
	ps := setup.Prozesse(l.exe)
	if len(ps) == 0 {
		weiter()
		return
	}
	var zeilen [][2]string
	for _, p := range ps {
		b := p.Benutzer
		if b == "" {
			b = l.T("d_unbekannt")
		}
		zeilen = append(zeilen, [2]string{l.T("d_sitzung", p.Sitzung), b})
	}
	sitzungen := map[uint32]bool{}
	for _, p := range ps {
		sitzungen[p.Sitzung] = true
	}
	trotzdem := &setup.Element{Art: setup.ArtKnopf, Text: l.T("d_trotzdem"), BeiKlick: weiter}
	l.a.Zeige(&setup.Seite{Titel: l.T("d_laeuft_titel"), Untertitel: l.T("d_laeuft_unter"),
		Elemente: []*setup.Element{
			{Art: setup.ArtHinweis, Fett: l.T("d_laeuft_fett", len(sitzungen)), Text: l.T("d_laeuft_text")},
			{Art: setup.ArtTabelle, Zeilen: zeilen},
			trotzdem,
		},
		Weiter: l.T("d_erneut"), Abbrechen: l.T("abbrechen"), BeiAbbrechen: l.beenden,
		BeiWeiter: func() { l.laufendeApp(weiter) },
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

func (l *lauf) lnkStartmenue() string {
	d, err := setup.Ordner(windows.FOLDERID_CommonPrograms)
	if err != nil {
		return ""
	}
	return filepath.Join(d, lnkName)
}

func (l *lauf) lnkDesktop() string {
	d, err := setup.Ordner(windows.FOLDERID_PublicDesktop)
	if err != nil {
		return ""
	}
	return filepath.Join(d, lnkName)
}

func nutzlastOderNil() []byte {
	b, _ := setup.Nutzlast(resNutz)
	return b
}

func (l *lauf) installieren() {
	schritte := &setup.Element{Art: setup.ArtSchritte, Schritte: []setup.Schritt{
		{Text: l.T("d_s_pruefen")}, {Text: l.T("d_s_dateien")}, {Text: l.T("d_s_verknuepfung")}, {Text: l.T("d_s_eintrag")}}}
	balken := &setup.Element{Art: setup.ArtFortschritt}
	prot := &setup.Element{Art: setup.ArtProtokoll, Text: l.T("protokoll"), Hoehe: 84}
	abbruch := false
	l.a.Zeige(&setup.Seite{Titel: l.T("d_inst_titel"), Untertitel: l.T("d_inst_unter", l.ver), Schritt: l.T("schritt", 2, 2),
		Elemente: []*setup.Element{schritte, balken, prot}, Abbrechen: l.T("abbrechen"),
		BeiAbbrechen: func() { abbruch = true }})
	l.a.Sperren(true)
	l.protokoll = setup.NeuesProtokoll("OpenWacht-Desktop-Setup", func(z string) { l.a.ImFenster(func() { l.a.Anhaengen(prot, z) }) })
	stand := func(i int, z setup.Zustand) {
		l.a.ImFenster(func() {
			schritte.Schritte[i].Zustand = z
			balken.Anteil = float64(i+map[bool]int{true: 1}[z == setup.Erledigt]) / float64(len(schritte.Schritte))
			l.a.Neuzeichnen()
		})
	}
	go func() {
		runtime.LockOSThread()
		err := l.installation(stand, func() bool { return abbruch })
		l.a.ImFenster(func() {
			l.a.Sperren(false)
			if err != nil {
				l.protokoll.Zeile("Fehler: %v", err)
				setup.Ereignis(quelle, "OpenWacht Desktop Setup: "+err.Error())
				l.fehler(l.T("fehler_titel"), l.T("fehler_allgemein"), err.Error())
				return
			}
			l.installiert = true
			l.erkennen()
			l.fertig()
		})
	}()
}

var errAbbruch = errors.New("abgebrochen")

// installation: Schritte im eigenen Thread. Scheitert ein Schritt, nimmt
// sie zurück, was sie selbst angelegt hat (nicht, was schon vorher da war).
func (l *lauf) installation(stand func(int, setup.Zustand), abbruch func() bool) (err error) {
	p := l.protokoll
	var rueck []func()
	defer func() {
		if err != nil {
			for i := len(rueck) - 1; i >= 0; i-- {
				rueck[i]()
			}
			p.Zeile("Zurückgenommen.")
		}
	}()
	// 1. Paket prüfen
	stand(0, setup.Laeuft)
	daten, err := setup.Nutzlast(resNutz)
	if err != nil {
		return err
	}
	sb, err := setup.Nutzlast(resSumme)
	if err != nil || len(sb) != 32 {
		return fmt.Errorf("Prüfsumme der Nutzlast fehlt")
	}
	var sum [32]byte
	copy(sum[:], sb)
	p.Zeile("Nutzlast %d Byte, SHA-256 %x", len(daten), sum)
	stand(0, setup.Erledigt)
	if abbruch() {
		return errAbbruch
	}

	// 2. Programm kopieren
	stand(1, setup.Laeuft)
	basis := filepath.Dir(l.ziel)
	for _, d := range []string{basis, l.ziel} {
		if setup.Verknuepfung(d) {
			return fmt.Errorf("%s ist eine Verknüpfung (Junction), kein Ordner; bitte prüfen und entfernen", d)
		}
		if _, e := os.Stat(d); errors.Is(e, os.ErrNotExist) {
			if e := os.Mkdir(d, 0o755); e != nil {
				return e
			}
			dd := d
			rueck = append(rueck, func() { os.Remove(dd) })
			p.Zeile("Ordner %s angelegt", d)
		}
	}
	neu := l.exe + ".neu"
	os.Remove(neu)
	gd, err := setup.SchreibenUndPruefen(neu, daten, sum)
	if err != nil {
		return err
	}
	gd.Schliessen(false)
	if err := ersetzen(neu, l.exe, p); err != nil {
		os.Remove(neu)
		return err
	}
	p.Zeile("%s geschrieben, Prüfsumme stimmt", l.exe)
	if l.eigen != nil {
		kopie := filepath.Join(l.ziel, setupName)
		eigenPfad, _ := os.Executable()
		if !strings.EqualFold(eigenPfad, kopie) {
			if err := kopieren(l.eigen, kopie+".neu"); err != nil {
				return err
			}
			if err := ersetzen(kopie+".neu", kopie, p); err != nil {
				return err
			}
			p.Zeile("Setup für „Apps“ abgelegt: %s", kopie)
		}
	}
	stand(1, setup.Erledigt)
	if abbruch() {
		return errAbbruch
	}

	// 3. Verknüpfungen
	stand(2, setup.Laeuft)
	if err := setup.COMStart(); err != nil {
		return err
	}
	defer setup.COMEnde()
	for _, v := range []struct {
		an  bool
		lnk string
	}{{l.startmen, l.lnkStartmenue()}, {l.desktop, l.lnkDesktop()}} {
		if v.lnk == "" {
			continue
		}
		if !v.an {
			if os.Remove(v.lnk) == nil {
				p.Zeile("Verknüpfung %s entfernt", v.lnk)
			}
			continue
		}
		if err := setup.VerknuepfungAnlegen(v.lnk, l.exe, "OpenWacht Desktop"); err != nil {
			return err
		}
		p.Zeile("Verknüpfung %s", v.lnk)
	}
	stand(2, setup.Erledigt)

	// 4. Eintrag in „Apps und Features“
	stand(3, setup.Laeuft)
	if err := l.eintragen(len(daten)); err != nil {
		return err
	}
	p.Zeile("Eintrag in „Apps“: %s", uninstKey)
	stand(3, setup.Erledigt)
	return nil
}

// ersetzen: neu an die Stelle von ziel. Läuft ziel gerade, wird es vorher
// beiseitegelegt (beim Neustart gelöscht).
func ersetzen(neu, ziel string, p *setup.Protokoll) error {
	err := windows.MoveFileEx(windows.StringToUTF16Ptr(neu), windows.StringToUTF16Ptr(ziel), windows.MOVEFILE_REPLACE_EXISTING)
	if err == nil {
		return nil
	}
	if e := setup.Beiseite(ziel); e != nil {
		return fmt.Errorf("%s ersetzen: %w", ziel, err)
	}
	p.Zeile("%s war in Gebrauch, alte Datei wird beim Neustart gelöscht", ziel)
	return os.Rename(neu, ziel)
}

func kopieren(von *os.File, nach string) error {
	if _, err := von.Seek(0, io.SeekStart); err != nil {
		return err
	}
	os.Remove(nach)
	f, err := os.OpenFile(nach, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, von); err != nil {
		f.Close()
		os.Remove(nach)
		return err
	}
	return f.Close()
}

func (l *lauf) eintragen(groesse int) error {
	k, _, err := registry.CreateKey(registry.LOCAL_MACHINE, uninstKey, registry.ALL_ACCESS)
	if err != nil {
		return err
	}
	defer k.Close()
	kopie := filepath.Join(l.ziel, setupName)
	for n, v := range map[string]string{
		"DisplayName":     "OpenWacht Desktop",
		"DisplayVersion":  l.ver.String(),
		"Publisher":       "OpenWacht",
		"DisplayIcon":     l.exe + ",0",
		"InstallLocation": l.ziel,
		"UninstallString": `"` + kopie + `" entfernen`,
		"ModifyPath":      `"` + kopie + `"`,
		"InstallDate":     time.Now().Format("20060102"),
	} {
		if err := k.SetStringValue(n, v); err != nil {
			return err
		}
	}
	for n, v := range map[string]uint32{
		"EstimatedSize": uint32((groesse*2 + 1023) / 1024), // Programm und Setup-Kopie, in KB
		"NoRepair":      1,                                 // Reparieren über „Ändern“
		"VersionMajor":  uint32(l.ver[0]),
		"VersionMinor":  uint32(l.ver[1]),
	} {
		if err := k.SetDWordValue(n, v); err != nil {
			return err
		}
	}
	return nil
}

func (l *lauf) fertig() {
	starten := &setup.Element{Art: setup.ArtKasten, Text: l.T("d_jetzt_starten"), An: true}
	hinweis := &setup.Element{Art: setup.ArtText, Text: l.T("d_ohne_admin"), Klein: true, Leise: true, Einzug: true}
	seite := &setup.Seite{Seitenbild: true, Fokus: starten,
		Elemente: []*setup.Element{
			{Art: setup.ArtTitel, Text: setup.OhneKuerzel(l.T("fertig"))},
			{Art: setup.ArtOK, Text: l.T("d_fertig_text", l.ver)},
			starten, hinweis,
			{Art: setup.ArtText, Text: l.T("d_erster_start")},
		},
		Weiter: l.T("fertig"),
	}
	seite.BeiWeiter = func() {
		if starten.An {
			if err := setup.AlsBenutzerStarten(l.exe); err != nil {
				l.protokoll.Zeile("Start als Benutzer: %v", err)
				starten.An, starten.Aus = false, true
				seite.Elemente = append(seite.Elemente[:2], &setup.Element{Art: setup.ArtFehler, Text: l.T("d_start_fehler", err)})
				seite.Weiter = l.T("schliessen")
				seite.BeiWeiter = l.beenden
				l.a.Zeige(seite)
				return
			}
		}
		l.beenden()
	}
	l.a.Zeige(seite)
}

// --- Entfernen ------------------------------------------------------------------

func (l *lauf) entfernenFragen(mitZurueck bool) {
	s := &setup.Seite{Titel: l.T("d_entfernen_titel"),
		Elemente: []*setup.Element{
			{Art: setup.ArtText, Text: l.T("d_entfernen_text")},
			{Art: setup.ArtHinweis, Text: l.T("d_je_benutzer")},
		},
		Weiter: l.T("entfernen"), WeiterGefahr: true, Abbrechen: l.T("abbrechen"), BeiAbbrechen: l.beenden,
		BeiWeiter: func() { l.laufendeApp(l.entfernen) },
	}
	if mitZurueck {
		s.Zurueck, s.BeiZurueck = l.T("zurueck"), l.istInstalliert
	}
	l.a.Zeige(s)
}

func (l *lauf) entfernen() {
	schritte := &setup.Element{Art: setup.ArtSchritte, Schritte: []setup.Schritt{{Text: l.T("d_s_entfernen")}}}
	prot := &setup.Element{Art: setup.ArtProtokoll, Text: l.T("protokoll"), Hoehe: 120}
	l.a.Zeige(&setup.Seite{Titel: l.T("d_entfernen_titel"), Elemente: []*setup.Element{schritte, prot}})
	l.a.Sperren(true)
	l.protokoll = setup.NeuesProtokoll("OpenWacht-Desktop-Setup", func(z string) { l.a.ImFenster(func() { l.a.Anhaengen(prot, z) }) })
	go func() {
		runtime.LockOSThread()
		neustart, err := l.entfernung()
		l.a.ImFenster(func() {
			l.a.Sperren(false)
			if err != nil {
				l.protokoll.Zeile("Fehler: %v", err)
				setup.Ereignis(quelle, "OpenWacht Desktop Setup: "+err.Error())
				l.fehler(l.T("fehler_titel"), l.T("fehler_allgemein"), err.Error())
				return
			}
			l.installiert = true // Protokoll löschen: Erfolg
			els := []*setup.Element{{Art: setup.ArtOK, Text: l.T("d_entfernt_text")}, {Art: setup.ArtHinweis, Text: l.T("d_je_benutzer_danach")}}
			if neustart {
				els = append(els, &setup.Element{Art: setup.ArtText, Text: l.T("rest_neustart"), Klein: true, Leise: true})
			}
			l.a.Zeige(&setup.Seite{Titel: l.T("entfernt_titel"), Elemente: els, Weiter: l.T("fertig"), BeiWeiter: l.beenden})
		})
	}()
}

// entfernung: maschinenweite Teile. Liefert, ob ein Rest beim Neustart
// gelöscht wird.
func (l *lauf) entfernung() (neustart bool, err error) {
	p := l.protokoll
	// Läuft das Setup aus dem Programmordner („Apps und Features“), hält das
	// Handle auf die eigene Datei sie gegen Umbenennen fest; zum Entfernen
	// freigeben, Beiseite legt die Datei dann zum Löschen beim Neustart ab.
	if l.eigen != nil {
		l.eigen.Close()
		l.eigen = nil
	}
	for _, lnk := range []string{l.lnkStartmenue(), l.lnkDesktop()} {
		if lnk != "" && os.Remove(lnk) == nil {
			p.Zeile("Verknüpfung %s entfernt", lnk)
		}
	}
	if err := registry.DeleteKey(registry.LOCAL_MACHINE, uninstKey); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return false, err
	}
	p.Zeile("Eintrag in „Apps“ entfernt")
	if setup.Verknuepfung(l.ziel) {
		return false, fmt.Errorf("%s ist eine Verknüpfung (Junction); bitte von Hand prüfen", l.ziel)
	}
	for _, n := range []string{exeName, setupName} {
		f := filepath.Join(l.ziel, n)
		if _, e := os.Stat(f); e != nil {
			continue
		}
		if os.Remove(f) == nil {
			p.Zeile("%s gelöscht", f)
			continue
		}
		if e := setup.Beiseite(f); e != nil {
			return neustart, fmt.Errorf("%s löschen: %w", f, e)
		}
		neustart = true
		p.Zeile("%s in Gebrauch, wird beim Neustart gelöscht", f)
	}
	// Reste früherer Ersetzungen (*.alt) bleiben bis zum Neustart; der
	// Ordner geht mit, sobald er leer ist.
	if os.Remove(l.ziel) != nil {
		setup.LoeschenBeimNeustart(l.ziel)
		neustart = true
	} else {
		p.Zeile("%s gelöscht", l.ziel)
		os.Remove(filepath.Dir(l.ziel)) // OpenWacht, nur wenn leer (Agent liegt daneben)
	}
	return neustart, nil
}

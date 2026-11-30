// SPDX-License-Identifier: AGPL-3.0-only

// oidsauslesen: OIDs eines beliebigen SNMP-Geräts lesen und benennen, ohne
// Zentrale, z. B. um die Sensoren eines neuen Modells zu finden.
//
// Ohne Argumente öffnet sich eine Oberfläche im Browser (nur auf diesem PC
// erreichbar): alle Eingaben auf einer Seite, Passwörter auf Wunsch sichtbar,
// „Verbindung testen“ sagt, ob es am Netz oder an den Zugangsdaten liegt.
// Jede OID bekommt ihren Namen aus den eingebauten Standard-MIBs und aus
// MIB-Dateien (Ordner „mibs“ neben dem Programm oder in der Oberfläche laden).
//
// Mit Argumenten läuft es in der Konsole (Passwörter werden abgefragt):
//
//	oidsauslesen -adresse 10.0.0.2 -version 3 -benutzer leser -auth sha -priv aes -teilbaum 1.3.6.1.4.1.2356
//
// Es liest nur (GET, GETNEXT, GETBULK). Die Dateien können vertrauliche Werte
// des Geräts enthalten.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Standard: alles, was das Gerät kennt. So funktioniert es bei jedem Gerät,
// ohne vorher zu wissen, wo dessen Werte liegen. LLDP und andere IEEE-MIBs
// liegen unter 1.0.8802, nicht unter 1.3.6.1.
const standardTeilbaeume = "1.0.8802,1.3.6.1"

func main() {
	n := NeueNamen()
	if exe, err := os.Executable(); err == nil {
		mibOrdnerLaden(n, filepath.Join(filepath.Dir(exe), "mibs"))
	}
	var err error
	if len(os.Args) == 1 {
		err = oberflaecheStarten(n, true)
	} else {
		err = konsole(os.Args[1:], n)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Fehler:", err)
		if len(os.Args) == 1 {
			fmt.Print("\nEingabetaste zum Schließen … ")
			_, _ = ein.ReadString('\n')
		}
		os.Exit(1)
	}
}

var ein = bufio.NewReader(os.Stdin)

func geheim(text string) string {
	fmt.Printf("%s (wird nicht angezeigt): ", text)
	s := verdecktLesen(ein)
	fmt.Println()
	return strings.TrimRight(s, "\r\n")
}

func konsole(args []string, n *Namen) error {
	fs := flag.NewFlagSet("oidsauslesen", flag.ContinueOnError)
	var z Zugang
	fs.StringVar(&z.Adresse, "adresse", "", "Hostname oder IP-Adresse des Geräts")
	fs.IntVar(&z.Port, "port", 161, "UDP-Port")
	fs.StringVar(&z.Version, "version", "3", "SNMP-Version: 1, 2c oder 3")
	fs.StringVar(&z.Benutzer, "benutzer", "", "SNMPv3-Benutzer")
	fs.StringVar(&z.Stufe, "stufe", "authPriv", "SNMPv3: authPriv, authNoPriv oder noAuthNoPriv")
	fs.StringVar(&z.Auth, "auth", "sha256", "SNMPv3-Authentifizierung: md5, sha, sha224, sha256, sha384, sha512")
	fs.StringVar(&z.Priv, "priv", "aes", "SNMPv3-Verschlüsselung: des, aes, aes192, aes256, aes192c, aes256c")
	fs.StringVar(&z.Kontext, "kontext", "", "SNMPv3-Kontext (selten nötig)")
	fs.IntVar(&z.Wartezeit, "wartezeit", 3, "Sekunden je Anfrage")
	teil := fs.String("teilbaum", standardTeilbaeume, "Teilbäume, mit Komma getrennt")
	aus := fs.String("datei", "", "Ausgabedatei (Standard: oids_<adresse>_<datum>.txt, .csv für Tabelle)")
	mibs := fs.String("mibs", "", "Ordner mit weiteren MIB-Dateien")
	nurTest := fs.Bool("test", false, "nur die Verbindung testen")
	ohneBrowser := fs.Bool("oberflaeche", false, "Oberfläche starten, ohne den Browser zu öffnen")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *mibs != "" {
		neu, probleme := mibOrdnerLaden(n, *mibs)
		fmt.Printf("MIB-Dateien: %d Namen geladen\n", neu)
		for _, p := range probleme {
			fmt.Println("  übersprungen:", p)
		}
	}
	if *ohneBrowser {
		return oberflaecheStarten(n, false)
	}
	if z.Adresse == "" {
		return errors.New("-adresse fehlt (ohne Argumente startet die Oberfläche)")
	}
	switch z.Version {
	case "1", "2c":
		z.Community = geheim("Community")
	case "3":
		if z.Stufe != "noAuthNoPriv" {
			z.AuthPass = geheim("Passwort Authentifizierung")
		}
		if z.Stufe == "authPriv" {
			z.PrivPass = geheim("Passwort Verschlüsselung")
		}
	}
	ctx := context.Background()
	schritte, g := Pruefen(ctx, z, n)
	for _, s := range schritte {
		fmt.Printf("[%s] %s: %s\n", s.Zustand, s.Titel, s.Text)
	}
	if g == nil {
		return errors.New("Verbindung gescheitert")
	}
	fmt.Printf("Gerät: %s – %s (%s)\n", g.Name, g.Descr, g.ObjName)
	if *nurTest {
		return nil
	}
	var zeilen []Zeile
	g, fehler, err := Lesen(ctx, z, strings.Split(*teil, ","), n, func(zl Zeile) { zeilen = append(zeilen, zl) },
		func(t string, anzahl int) {
			if t != "" {
				fmt.Printf("Lese %s (%s) … %d Zeilen bisher\n", t, n.Name(t).Name, anzahl)
			}
		})
	if err != nil {
		return err
	}
	for _, f := range fehler {
		fmt.Println("Hinweis:", f)
	}
	name := *aus
	if name == "" {
		name = "oids_" + dateiZeichen.ReplaceAllString(z.Adresse, "-") + "_" + time.Now().Format("2006-01-02_1504") + ".txt"
	}
	b := textDatei(dateiKopf(z.Adresse, g, fehler), zeilen)
	if strings.HasSuffix(strings.ToLower(name), ".csv") {
		b = csvDatei(zeilen)
	}
	if err := os.WriteFile(name, b, 0o600); err != nil {
		return err
	}
	fmt.Printf("\n%d Zeilen in %s gespeichert.\n", len(zeilen), name)
	return nil
}

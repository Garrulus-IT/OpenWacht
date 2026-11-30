// SPDX-License-Identifier: AGPL-3.0-only

// oidsauslesen: OID-Teilbäume eines SNMP-Geräts in eine Textdatei lesen,
// ohne Zentrale, z. B. um die Sensoren eines neuen Switch-Modells zu finden.
// Derselbe Code wie „OIDs auslesen“ in der Oberfläche (internal/snmp), nur
// lesend (GETNEXT/GETBULK). Fragt Adresse und Zugangsdaten ab; Passwörter
// werden nicht angezeigt und nicht gespeichert.
//
//	oidsauslesen                      fragt alles ab
//	oidsauslesen -adresse 10.0.0.2 -version 3 -benutzer leser -teilbaum 1.3.6.1.4.1.2356
//
// Die Datei kann vertrauliche Werte des Geräts enthalten.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"net/netip"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/garrulus-it/openwacht/internal/checks"
	"github.com/garrulus-it/openwacht/internal/snmp"
)

// Standard: Systemdaten, Sensoren nach ENTITY-SENSOR-MIB, PoE und alle
// privaten OIDs der Hersteller.
const standardTeilbaeume = "1.3.6.1.2.1.1,1.3.6.1.2.1.47.1.1.1,1.3.6.1.2.1.99,1.3.6.1.2.1.105,1.3.6.1.4.1"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "Fehler:", err)
		warten()
		os.Exit(1)
	}
	warten()
}

var ein = bufio.NewReader(os.Stdin)

// warten: Beim Start per Doppelklick bleibt das Fenster offen.
func warten() {
	if len(os.Args) == 1 {
		fmt.Print("\nEingabetaste zum Schließen … ")
		_, _ = ein.ReadString('\n')
	}
}

func frage(text, standard string) string {
	if standard != "" {
		fmt.Printf("%s [%s]: ", text, standard)
	} else {
		fmt.Printf("%s: ", text)
	}
	s, _ := ein.ReadString('\n')
	s = strings.TrimSpace(s)
	if s == "" {
		return standard
	}
	return s
}

func geheim(text string) string {
	fmt.Printf("%s (wird nicht angezeigt): ", text)
	s := verdecktLesen(ein)
	fmt.Println()
	return strings.TrimSpace(s)
}

var dateiZeichen = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

func run(args []string) error {
	fs := flag.NewFlagSet("oidsauslesen", flag.ContinueOnError)
	adresse := fs.String("adresse", "", "Hostname oder IP-Adresse des Geräts")
	port := fs.Uint("port", 161, "UDP-Port")
	version := fs.String("version", "", "SNMP-Version: 2c oder 3")
	benutzer := fs.String("benutzer", "", "SNMPv3-Benutzer")
	auth := fs.String("auth", "sha256", "SNMPv3-Verfahren Authentifizierung (sha, sha256, sha512 …)")
	priv := fs.String("priv", "aes", "SNMPv3-Verfahren Verschlüsselung (aes, aes256 …)")
	teil := fs.String("teilbaum", standardTeilbaeume, "Teilbäume, mit Komma getrennt")
	aus := fs.String("datei", "", "Ausgabedatei (Standard: oids_<adresse>_<datum>.txt)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *adresse == "" {
		*adresse = frage("Adresse des Geräts (Name oder IP)", "")
	}
	if *version == "" {
		*version = frage("SNMP-Version (2c oder 3)", "3")
	}
	cfg := snmp.Config{Version: *version, Host: *adresse, Port: uint16(*port)}
	switch *version {
	case "1", "2c":
		cfg.Community = geheim("Community")
	case "3":
		if *benutzer == "" {
			*benutzer = frage("SNMPv3-Benutzer", "")
		}
		if len(args) == 0 {
			*auth = frage("Authentifizierung (sha, sha256, sha512)", *auth)
			*priv = frage("Verschlüsselung (aes, aes256)", *priv)
		}
		cfg.V3 = &snmp.V3Auth{User: *benutzer, Auth: snmp.NormalizeAuth(*auth), AuthPass: geheim("Passwort Authentifizierung"),
			Priv: snmp.NormalizePriv(*priv)}
		cfg.V3.PrivPass = geheim("Passwort Verschlüsselung")
	default:
		return errors.New("Version 2c oder 3 angeben")
	}
	alle := checks.NewGuard([]netip.Prefix{netip.MustParsePrefix("0.0.0.0/0"), netip.MustParsePrefix("::/0"),
		netip.MustParsePrefix("127.0.0.0/8"), netip.MustParsePrefix("::1/128")})
	c := &snmp.Client{Guard: alle, Timeout: 3 * time.Second, Retries: 1, Budget: 5 * time.Minute}
	ctx := context.Background()
	fmt.Println("Verbinde …")
	sys, err := c.Probe(ctx, cfg)
	if err != nil {
		return err
	}
	fmt.Printf("Gerät: %s (%s)\n", sys.Descr, sys.ObjectID)
	kopf := []string{"OpenWacht: OIDs ausgelesen (oidsauslesen)", "Adresse: " + *adresse, "Zeit: " + time.Now().UTC().Format(time.RFC3339),
		"sysName: " + sys.Name, "sysDescr: " + sys.Descr, "sysObjectID: " + sys.ObjectID,
		"Achtung: Die Datei kann vertrauliche Werte des Geräts enthalten."}
	var text strings.Builder
	text.Write(snmp.AuslesenText(kopf, nil, false))
	gesamt := 0
	for _, t := range strings.Split(*teil, ",") {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		fmt.Printf("Lese %s … ", t)
		zeilen, gekuerzt, err := c.Auslesen(ctx, cfg, t)
		if err != nil {
			fmt.Println("Fehler:", err)
			fmt.Fprintf(&text, "# %s: Fehler: %v\n", t, err)
			continue
		}
		fmt.Printf("%d Zeilen\n", len(zeilen))
		gesamt += len(zeilen)
		fmt.Fprintf(&text, "# --- Teilbaum %s ---\n", t)
		text.Write(snmp.AuslesenText(nil, zeilen, gekuerzt))
	}
	name := *aus
	if name == "" {
		name = "oids_" + dateiZeichen.ReplaceAllString(*adresse, "-") + "_" + time.Now().Format("2006-01-02_1504") + ".txt"
	}
	if err := os.WriteFile(name, []byte(text.String()), 0o600); err != nil {
		return err
	}
	fmt.Printf("\n%d Zeilen in %s gespeichert.\n", gesamt, name)
	return nil
}

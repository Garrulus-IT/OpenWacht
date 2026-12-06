// SPDX-License-Identifier: AGPL-3.0-only

package main

// Verbindung und Lesen. Bewusst eigenständig (gosnmp direkt) statt über
// internal/snmp: Das Werkzeug soll auch Geräte lesen, die die Zentrale
// ablehnt (authNoPriv, noAuthNoPriv), damit man genau das herausfindet.
// MD5 und DES nimmt die Zentrale seit 1.0.20 an (als schwach gekennzeichnet).
// Es liest nur (GET, GETNEXT, GETBULK) und schreibt nie etwas ans Gerät.

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/gosnmp/gosnmp"

	"github.com/garrulus-it/openwacht/internal/snmp"
)

// MaxZeilen: so viele Zeilen liest ein Lauf höchstens (Schutz vor Geräten,
// die endlos dieselben OIDs liefern). Das reicht für ganze Hersteller-Bäume.
const MaxZeilen = 500000

// Zugang sind Adresse und Zugangsdaten eines Geräts. Passwörter stehen in
// keinem Fehler und keiner Datei.
type Zugang struct {
	Adresse   string `json:"adresse"`
	Port      int    `json:"port"`
	Version   string `json:"version"` // 1, 2c, 3
	Community string `json:"community"`
	Benutzer  string `json:"benutzer"`
	Stufe     string `json:"stufe"` // authPriv, authNoPriv, noAuthNoPriv
	Auth      string `json:"auth"`  // md5, sha, sha224, sha256, sha384, sha512
	AuthPass  string `json:"auth_passwort"`
	Priv      string `json:"priv"` // des, aes, aes192, aes256, aes192c, aes256c
	PrivPass  string `json:"priv_passwort"`
	Kontext   string `json:"kontext"`
	Wartezeit int    `json:"wartezeit"` // Sekunden je Anfrage
}

var authVerfahren = map[string]gosnmp.SnmpV3AuthProtocol{
	"md5": gosnmp.MD5, "sha": gosnmp.SHA, "sha224": gosnmp.SHA224, "sha256": gosnmp.SHA256,
	"sha384": gosnmp.SHA384, "sha512": gosnmp.SHA512,
}

var privVerfahren = map[string]gosnmp.SnmpV3PrivProtocol{
	"des": gosnmp.DES, "aes": gosnmp.AES, "aes192": gosnmp.AES192, "aes256": gosnmp.AES256,
	"aes192c": gosnmp.AES192C, "aes256c": gosnmp.AES256C,
}

// Reihenfolge beim Durchprobieren: häufige Verfahren zuerst.
var (
	authReihe = []string{"sha", "sha256", "md5", "sha512", "sha224", "sha384"}
	privReihe = []string{"aes", "des", "aes256", "aes192", "aes256c", "aes192c"}
)

func normAuth(s string) string {
	s = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(s), "-", ""))
	if s == "sha1" {
		return "sha"
	}
	return s
}

func normPriv(s string) string {
	s = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(s), "-", ""))
	if s == "aes128" {
		return "aes"
	}
	return s
}

func (z *Zugang) pruefen() error {
	z.Adresse = strings.TrimSpace(z.Adresse)
	if z.Adresse == "" || len(z.Adresse) > 253 || strings.ContainsAny(z.Adresse, " /\\") {
		return errors.New("Adresse fehlt (Name oder IP-Adresse des Geräts)")
	}
	if z.Port == 0 {
		z.Port = 161
	}
	if z.Port < 1 || z.Port > 65535 {
		return errors.New("Port zwischen 1 und 65535")
	}
	if z.Wartezeit <= 0 {
		z.Wartezeit = 3
	}
	if z.Wartezeit > 60 {
		z.Wartezeit = 60
	}
	switch z.Version {
	case "1", "2c":
		if z.Community == "" {
			return errors.New("Community fehlt")
		}
	case "3":
		z.Auth, z.Priv = normAuth(z.Auth), normPriv(z.Priv)
		if z.Benutzer == "" {
			return errors.New("SNMPv3-Benutzer fehlt")
		}
		if z.Stufe == "" {
			z.Stufe = "authPriv"
		}
		switch z.Stufe {
		case "authPriv":
			if _, ok := privVerfahren[z.Priv]; !ok {
				return errors.New("Verschlüsselung wählen")
			}
			if len(z.PrivPass) < 8 {
				return errors.New("Passwort Verschlüsselung: mindestens 8 Zeichen (RFC 3414)")
			}
			fallthrough
		case "authNoPriv":
			if _, ok := authVerfahren[z.Auth]; !ok {
				return errors.New("Authentifizierung wählen")
			}
			if len(z.AuthPass) < 8 {
				return errors.New("Passwort Authentifizierung: mindestens 8 Zeichen (RFC 3414)")
			}
		case "noAuthNoPriv":
		default:
			return errors.New("Sicherheitsstufe authPriv, authNoPriv oder noAuthNoPriv")
		}
	default:
		return errors.New("SNMP-Version 1, 2c oder 3")
	}
	return nil
}

// aufloesen: IP-Adressen des Namens, IPv4 zuerst (wie die Zentrale).
func aufloesen(ctx context.Context, adresse string) ([]netip.Addr, error) {
	if ip, err := netip.ParseAddr(adresse); err == nil {
		return []netip.Addr{ip}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", adresse)
	if err != nil || len(ips) == 0 {
		return nil, fmt.Errorf("Name %q lässt sich nicht auflösen (DNS). Vollständigen Namen (mit Domäne) oder die IP-Adresse eingeben", adresse)
	}
	var v4, v6 []netip.Addr
	for _, ip := range ips {
		if ip.Unmap().Is4() {
			v4 = append(v4, ip.Unmap())
		} else {
			v6 = append(v6, ip)
		}
	}
	return append(v4, v6...), nil
}

// verbindung baut die Sitzung zu ip auf. usm ist bei v3 gesetzt; daran
// erkennt man nach einem Versuch, ob das Gerät überhaupt geantwortet hat
// (Engine-ID aus der Erkennung).
func verbindung(ctx context.Context, z Zugang, ip netip.Addr) (*gosnmp.GoSNMP, *gosnmp.UsmSecurityParameters, error) {
	g := &gosnmp.GoSNMP{
		Target: ip.String(), Port: uint16(z.Port), Transport: "udp", Context: ctx,
		Timeout: time.Duration(z.Wartezeit) * time.Second, Retries: 1,
		MaxOids: 16, MaxRepetitions: 20, Community: z.Community,
	}
	var usm *gosnmp.UsmSecurityParameters
	switch z.Version {
	case "1":
		g.Version = gosnmp.Version1
	case "2c":
		g.Version = gosnmp.Version2c
	default:
		g.Version, g.Community = gosnmp.Version3, ""
		g.SecurityModel = gosnmp.UserSecurityModel
		g.ContextName = z.Kontext
		usm = &gosnmp.UsmSecurityParameters{UserName: z.Benutzer, AuthenticationProtocol: gosnmp.NoAuth, PrivacyProtocol: gosnmp.NoPriv}
		switch z.Stufe {
		case "authPriv":
			g.MsgFlags = gosnmp.AuthPriv
			usm.AuthenticationProtocol, usm.AuthenticationPassphrase = authVerfahren[z.Auth], z.AuthPass
			usm.PrivacyProtocol, usm.PrivacyPassphrase = privVerfahren[z.Priv], z.PrivPass
		case "authNoPriv":
			g.MsgFlags = gosnmp.AuthNoPriv
			usm.AuthenticationProtocol, usm.AuthenticationPassphrase = authVerfahren[z.Auth], z.AuthPass
		default:
			g.MsgFlags = gosnmp.NoAuthNoPriv
		}
		g.SecurityParameters = usm
	}
	if err := g.Connect(); err != nil {
		return nil, nil, erklaere(err)
	}
	return g, usm, nil
}

// errKeineAntwort: Das Gerät hat gar nicht geantwortet.
var errKeineAntwort = errors.New("keine Antwort vom Gerät")

func istZeitueberschreitung(err error) bool {
	var ne net.Error
	return errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout()) ||
		strings.Contains(err.Error(), "request timeout")
}

// erklaere macht aus Fehlern von gosnmp verständliche Meldungen.
func erklaere(err error) error {
	switch {
	case err == nil:
		return nil
	case istZeitueberschreitung(err):
		return errKeineAntwort
	case errors.Is(err, context.Canceled):
		return errors.New("abgebrochen")
	case strings.Contains(err.Error(), "connection refused"):
		return errors.New("Port nicht erreichbar: Das Gerät meldet, dass auf dem Port kein SNMP läuft (ICMP Port unerreichbar)")
	case errors.Is(err, gosnmp.ErrUnknownUsername):
		return errors.New("Benutzer am Gerät unbekannt (Schreibweise prüfen, Groß-/Kleinschreibung zählt)")
	case errors.Is(err, gosnmp.ErrWrongDigest):
		return errors.New("Authentifizierung abgelehnt: Passwort oder Verfahren der Authentifizierung falsch")
	case strings.Contains(err.Error(), "not authentic"):
		// Die Ablehnung des Geräts ist selbst nicht signiert; welcher Grund
		// darin steht, lässt sich nicht sicher sagen.
		return errors.New("Anmeldung abgelehnt: Benutzer unbekannt, oder Passwort bzw. Verfahren der Authentifizierung falsch")
	case errors.Is(err, gosnmp.ErrDecryption):
		return errors.New("Entschlüsselung gescheitert: Passwort oder Verfahren der Verschlüsselung falsch")
	case errors.Is(err, gosnmp.ErrUnknownSecurityLevel):
		return errors.New("Sicherheitsstufe passt nicht zum Benutzer (z. B. authPriv statt authNoPriv wählen)")
	case errors.Is(err, gosnmp.ErrNotInTimeWindow):
		return errors.New("Zeitfenster des Geräts nicht synchron (noch einmal versuchen)")
	case errors.Is(err, gosnmp.ErrUnknownEngineID):
		return errors.New("Engine-ID des Geräts nicht ermittelbar")
	}
	s := err.Error()
	if len(s) > 200 {
		s = s[:200]
	}
	return errors.New(s)
}

// Schritt ist ein Ergebnis der Verbindungsprüfung.
type Schritt struct {
	Titel   string `json:"titel"`
	Zustand string `json:"zustand"` // ok, fehler, hinweis
	Text    string `json:"text"`
}

// Geraet: Systemdaten aus der SNMPv2-MIB.
type Geraet struct {
	Name     string `json:"name"`
	Descr    string `json:"descr"`
	ObjectID string `json:"object_id"`
	ObjName  string `json:"object_name"`
	Uptime   string `json:"uptime"`
	Ort      string `json:"ort"`
	EngineID string `json:"engine_id"`
	IP       string `json:"ip"`
}

const (
	oidSysDescr    = "1.3.6.1.2.1.1.1.0"
	oidSysObjectID = "1.3.6.1.2.1.1.2.0"
	oidSysUpTime   = "1.3.6.1.2.1.1.3.0"
	oidSysName     = "1.3.6.1.2.1.1.5.0"
	oidSysLocation = "1.3.6.1.2.1.1.6.0"
)

func pduText(p gosnmp.SnmpPDU) string {
	switch v := p.Value.(type) {
	case []byte:
		return strings.TrimSpace(string(v))
	case string:
		return strings.TrimPrefix(v, ".")
	}
	if p.Type == gosnmp.NoSuchObject || p.Type == gosnmp.NoSuchInstance || p.Type == gosnmp.Null {
		return ""
	}
	return fmt.Sprint(p.Value)
}

func laufzeit(ticks uint64) string {
	s := ticks / 100
	return fmt.Sprintf("%d Tage %02d:%02d:%02d", s/86400, s%86400/3600, s%3600/60, s%60)
}

// systemLesen fragt die Systemdaten ab (ein GET).
func systemLesen(g *gosnmp.GoSNMP, n *Namen) (Geraet, error) {
	alle := []string{oidSysDescr, oidSysObjectID, oidSysUpTime, oidSysName, oidSysLocation}
	r, err := g.Get(alle)
	if err != nil {
		return Geraet{}, erklaere(err)
	}
	vars := r.Variables
	if r.Error == gosnmp.NoSuchName {
		// v1: ein fehlender Wert verwirft die ganze Antwort, also einzeln
		vars = nil
		for _, o := range alle {
			if e, err := g.Get([]string{o}); err == nil && e.Error == gosnmp.NoError {
				vars = append(vars, e.Variables...)
			}
		}
	} else if r.Error != gosnmp.NoError {
		return Geraet{}, fmt.Errorf("Gerät meldet Fehler %s", r.Error)
	}
	var d Geraet
	for _, v := range vars {
		switch strings.TrimPrefix(v.Name, ".") {
		case oidSysDescr:
			d.Descr = pduText(v)
		case oidSysObjectID:
			d.ObjectID = pduText(v)
		case oidSysUpTime:
			d.Uptime = laufzeit(gosnmp.ToBigInt(v.Value).Uint64())
		case oidSysName:
			d.Name = pduText(v)
		case oidSysLocation:
			d.Ort = pduText(v)
		}
	}
	if d.ObjectID != "" && n != nil {
		d.ObjName = n.Name(d.ObjectID).Name
	}
	if d.Descr == "" && d.Name == "" && d.ObjectID == "" {
		return d, errors.New("Gerät antwortet, liefert aber keine Systemdaten (der Benutzer darf die SNMPv2-MIB offenbar nicht lesen: View am Gerät prüfen)")
	}
	return d, nil
}

// Pruefen testet die Verbindung Schritt für Schritt und sagt, woran es liegt.
func Pruefen(ctx context.Context, z Zugang, n *Namen) ([]Schritt, *Geraet) {
	var s []Schritt
	if err := z.pruefen(); err != nil {
		return append(s, Schritt{"Eingaben", "fehler", err.Error()}), nil
	}
	ips, err := aufloesen(ctx, z.Adresse)
	if err != nil {
		return append(s, Schritt{"Name auflösen", "fehler", err.Error()}), nil
	}
	ip := ips[0]
	if ip.String() != z.Adresse {
		var alle []string
		for _, a := range ips {
			alle = append(alle, a.String())
		}
		s = append(s, Schritt{"Name auflösen", "ok", z.Adresse + " → " + strings.Join(alle, ", ")})
	}
	g, usm, err := verbindung(ctx, z, ip)
	if err != nil {
		return append(s, Schritt{"Verbindung", "fehler", err.Error()}), nil
	}
	defer g.Conn.Close()
	d, err := systemLesen(g, n)
	engine := ""
	if usm != nil && usm.AuthoritativeEngineID != "" {
		engine = strings.ToUpper(hex.EncodeToString([]byte(usm.AuthoritativeEngineID)))
	}
	ziel := fmt.Sprintf("%s, UDP-Port %d", ip, z.Port)
	if err == nil {
		d.EngineID, d.IP = engine, ip.String()
		s = append(s, Schritt{"Gerät erreichbar", "ok", ziel})
		s = append(s, Schritt{"Anmeldung", "ok", anmeldungText(z)})
		if z.Version == "3" && (z.Auth == "md5" || z.Priv == "des" || z.Stufe != "authPriv") {
			s = append(s, Schritt{"Hinweis", "hinweis",
				"Funktioniert, aber die OpenWacht-Zentrale nimmt nur authPriv mit SHA und AES an. Am Gerät auf SHA/AES umstellen, wenn es überwacht werden soll."})
		}
		return s, &d
	}
	switch {
	case errors.Is(err, errKeineAntwort) && z.Version == "3" && engine == "":
		s = append(s, Schritt{"Gerät erreichbar", "fehler", ziel + ": keine Antwort, nicht einmal auf die SNMPv3-Erkennung (die braucht keine Zugangsdaten)."})
		s = append(s, Schritt{"Woran es liegt", "hinweis", "Das ist ein Netz- oder Freigabe-Problem, nicht das Passwort: " +
			"SNMP am Gerät aus, Zugriff nur von bestimmten Adressen erlaubt (Zugriffsliste, z. B. nur der Überwachungs-Server), " +
			"Firewall dazwischen, oder falsche Adresse/Port. Die Adresse dieses PCs muss am Gerät für SNMP freigegeben sein."})
	case errors.Is(err, errKeineAntwort) && z.Version == "3":
		s = append(s, Schritt{"Gerät erreichbar", "ok", ziel + " (Engine-ID " + engine + ")"})
		s = append(s, Schritt{"Anmeldung", "fehler", "Das Gerät antwortet auf die Erkennung, aber nicht mehr nach der Anmeldung."})
		s = append(s, Schritt{"Woran es liegt", "hinweis", "Fast immer Zugangsdaten: Viele Geräte verwerfen Anfragen mit falschem Passwort " +
			"oder falschem Verfahren stillschweigend. Verfahren (SHA/MD5, AES/DES) und beide Passwörter prüfen, oder „Verfahren durchprobieren“."})
	case errors.Is(err, errKeineAntwort):
		s = append(s, Schritt{"Gerät erreichbar", "fehler", ziel + ": keine Antwort."})
		s = append(s, Schritt{"Woran es liegt", "hinweis", "Bei v1/v2c antworten Geräte auf eine falsche Community gar nicht. " +
			"Möglich sind also: Community falsch, Adresse dieses PCs am Gerät nicht freigegeben, Firewall, SNMP aus oder falscher Port."})
	default:
		if engine != "" {
			s = append(s, Schritt{"Gerät erreichbar", "ok", ziel + " (Engine-ID " + engine + ")"})
		} else {
			s = append(s, Schritt{"Gerät erreichbar", "ok", ziel})
		}
		s = append(s, Schritt{"Anmeldung", "fehler", err.Error()})
	}
	return s, nil
}

func anmeldungText(z Zugang) string {
	if z.Version != "3" {
		return "SNMP v" + z.Version + " mit Community"
	}
	t := "SNMPv3, Benutzer " + z.Benutzer + ", " + z.Stufe
	if z.Stufe != "noAuthNoPriv" {
		t += ", " + strings.ToUpper(z.Auth)
	}
	if z.Stufe == "authPriv" {
		t += "/" + strings.ToUpper(z.Priv)
	}
	return t
}

// Durchprobieren testet bei v3 alle Verfahren mit den eingegebenen Passwörtern.
// Jeder Versuch kann am Gerät als Fehlanmeldung zählen.
func Durchprobieren(ctx context.Context, z Zugang, fort func(string)) ([]Schritt, *Zugang) {
	if err := z.pruefen(); err != nil {
		return []Schritt{{"Eingaben", "fehler", err.Error()}}, nil
	}
	if z.Version != "3" {
		return []Schritt{{"Durchprobieren", "fehler", "Nur bei SNMPv3"}}, nil
	}
	ips, err := aufloesen(ctx, z.Adresse)
	if err != nil {
		return []Schritt{{"Name auflösen", "fehler", err.Error()}}, nil
	}
	if z.Wartezeit > 2 {
		z.Wartezeit = 2
	}
	var s []Schritt
	stufen := []string{"authPriv", "authNoPriv"}
	if z.Stufe == "authNoPriv" {
		stufen = []string{"authNoPriv"}
	}
	for _, st := range stufen {
		privs := privReihe
		if st == "authNoPriv" {
			privs = []string{""}
		}
		for _, a := range authReihe {
			for _, p := range privs {
				if ctx.Err() != nil {
					return append(s, Schritt{"Durchprobieren", "hinweis", "abgebrochen"}), nil
				}
				v := z
				v.Stufe, v.Auth, v.Priv = st, a, p
				if st == "authPriv" && len(v.PrivPass) < 8 {
					continue
				}
				fort(anmeldungText(v))
				g, usm, err := verbindung(ctx, v, ips[0])
				if err != nil {
					return append(s, Schritt{"Verbindung", "fehler", err.Error()}), nil
				}
				_, err = systemLesen(g, nil)
				_ = g.Conn.Close()
				if err == nil {
					return append(s, Schritt{"Gefunden", "ok", anmeldungText(v)}), &v
				}
				if errors.Is(err, errKeineAntwort) && usm.AuthoritativeEngineID == "" {
					return append(s, Schritt{"Gerät erreichbar", "fehler",
						"Keine Antwort, nicht einmal auf die SNMPv3-Erkennung: Netz oder Freigabe, nicht die Verfahren."}), nil
				}
				if strings.Contains(err.Error(), "Benutzer am Gerät unbekannt") {
					return append(s, Schritt{"Anmeldung", "fehler", err.Error()}), nil
				}
			}
		}
	}
	return append(s, Schritt{"Durchprobieren", "fehler",
		"Keine Kombination passt. Dann stimmt ein Passwort nicht, oder der Benutzer heißt anders."}), nil
}

// Zeile ist eine gelesene OID mit Namen und Bedeutung.
type Zeile struct {
	OID       string `json:"oid"`
	Name      string `json:"name"`
	Modul     string `json:"modul,omitempty"`
	Typ       string `json:"typ"`
	Wert      string `json:"wert"`
	Bedeutung string `json:"bedeutung,omitempty"`
	Einheit   string `json:"einheit,omitempty"`
	Text      string `json:"text,omitempty"`
}

// Lesen liest die Teilbäume. fort meldet Fortschritt (Teilbaum, Zeilen bisher).
func Lesen(ctx context.Context, z Zugang, teile []string, n *Namen, zeile func(Zeile), fort func(string, int)) (*Geraet, []string, error) {
	if err := z.pruefen(); err != nil {
		return nil, nil, err
	}
	ips, err := aufloesen(ctx, z.Adresse)
	if err != nil {
		return nil, nil, err
	}
	g, usm, err := verbindung(ctx, z, ips[0])
	if err != nil {
		return nil, nil, err
	}
	defer g.Conn.Close()
	d, err := systemLesen(g, n)
	if err != nil {
		return nil, nil, fmt.Errorf("%w – erst „Verbindung testen“", err)
	}
	d.IP = ips[0].String()
	if usm != nil {
		d.EngineID = strings.ToUpper(hex.EncodeToString([]byte(usm.AuthoritativeEngineID)))
	}
	var fehler []string
	anzahl := 0
	for _, t := range teile {
		t = strings.Trim(strings.TrimSpace(t), ".")
		if t == "" {
			continue
		}
		if err := snmp.GueltigeBasis(t); err != nil {
			fehler = append(fehler, t+": "+err.Error())
			continue
		}
		fort(t, anzahl)
		hinweise, err := gehen(ctx, g, t, z.Version == "1", func(p gosnmp.SnmpPDU) error {
			if anzahl >= MaxZeilen {
				return errZuViel
			}
			anzahl++
			if anzahl%500 == 0 {
				fort(t, anzahl)
			}
			zeile(n.Zeile(p))
			return nil
		})
		fehler = append(fehler, hinweise...)
		switch {
		case errors.Is(err, errZuViel):
			fehler = append(fehler, fmt.Sprintf("%s: nach %d Zeilen gestoppt (Obergrenze je Lauf)", t, MaxZeilen))
			return &d, fehler, nil
		case ctx.Err() != nil:
			return &d, append(fehler, "abgebrochen"), nil
		case err != nil:
			fehler = append(fehler, t+": "+erklaere(err).Error())
		}
	}
	fort("", anzahl)
	return &d, fehler, nil
}

var errZuViel = errors.New("zu viele Zeilen")

// MaxSpruenge: so oft überspringt ein Teilbaum eine Stelle ohne Antwort.
const MaxSpruenge = 50

// gehen liest den Teilbaum root mit GETBULK (v1: GETNEXT). Anders als der
// Walk von gosnmp bricht es bei einer Stelle, an der das Gerät nicht
// antwortet, nicht ab: erst ein zweiter Versuch einzeln mit längerer
// Wartezeit, dann wird die Stelle übersprungen (erst der Rest der Spalte,
// dann der Tabelle usw.) und als Hinweis gemeldet. Manche Switche brauchen
// für einzelne Werte länger, als ein Abfrage-Paket warten mag.
//
// Liefert das Gerät eine Tabelle nicht in OID-Ordnung (TP-Link Omada bei LLDP
// und ARP), folgt gehen der Reihenfolge des Geräts wie „snmpwalk -Cc“ und
// meldet das einmal als Hinweis. Erst eine OID, die schon kam, ist eine
// Schleife und beendet den Teilbaum.
func gehen(ctx context.Context, g *gosnmp.GoSNMP, root string, v1 bool, f func(gosnmp.SnmpPDU) error) ([]string, error) {
	var hinweise []string
	cur := root
	gesehen := map[string]bool{}
	unsortiert := false
	ebene := 0 // >0: so viele Stellen von cur werden beim nächsten Sprung behalten
	spruenge := 0
	wartezeit := g.Timeout
	defer func() { g.Timeout = wartezeit }()
	for {
		if err := ctx.Err(); err != nil {
			return hinweise, err
		}
		var r *gosnmp.SnmpPacket
		var err error
		if v1 {
			r, err = g.GetNext([]string{cur})
		} else {
			r, err = g.GetBulk([]string{cur}, 0, g.MaxRepetitions)
		}
		if err != nil && istZeitueberschreitung(err) && ctx.Err() == nil {
			// zweiter Versuch: nur ein Wert, dreifache Wartezeit
			g.Timeout = 3 * wartezeit
			r, err = g.GetNext([]string{cur})
			g.Timeout = wartezeit
		}
		if err != nil && istZeitueberschreitung(err) && ctx.Err() == nil {
			teile := strings.Split(cur, ".")
			if ebene == 0 {
				ebene = len(teile) - 1
			} else {
				ebene--
			}
			if ebene <= len(strings.Split(root, ".")) || spruenge >= MaxSpruenge {
				return append(hinweise, root+": keine Antwort mehr nach "+cur+", Rest des Teilbaums fehlt"), nil
			}
			spruenge++
			weiter := strings.Join(teile[:ebene], ".")
			hinweise = append(hinweise, "keine Antwort nach "+cur+": Rest von "+weiter+" übersprungen")
			cur = weiter + ".4294967295"
			continue
		}
		if err != nil {
			return hinweise, err
		}
		if r.Error != gosnmp.NoError {
			if r.Error == gosnmp.NoSuchName { // v1: Ende der MIB
				return hinweise, nil
			}
			return hinweise, fmt.Errorf("Gerät meldet Fehler %s", r.Error)
		}
		if len(r.Variables) == 0 {
			return hinweise, nil
		}
		ebene = 0
		for _, p := range r.Variables {
			oid := strings.TrimPrefix(p.Name, ".")
			if p.Type == gosnmp.EndOfMibView || !unter(oid, root) {
				return hinweise, nil
			}
			if gesehen[oid] || oid == cur {
				return hinweise, fmt.Errorf("Gerät liefert %s doppelt (Schleife), Rest des Teilbaums fehlt", oid)
			}
			if !oidGroesser(oid, cur) && !unsortiert {
				unsortiert = true
				hinweise = append(hinweise, fmt.Sprintf("Gerät liefert die OIDs nicht aufsteigend (nach %s kam %s); gelesen in der Reihenfolge des Geräts", cur, oid))
			}
			gesehen[oid] = true
			cur = oid
			if p.Type == gosnmp.NoSuchObject || p.Type == gosnmp.NoSuchInstance {
				continue
			}
			if err := f(p); err != nil {
				return hinweise, err
			}
		}
	}
}

func unter(oid, root string) bool {
	return strings.HasPrefix(oid, root+".")
}

// oidGroesser vergleicht zwei OIDs Stelle für Stelle (nicht als Text).
func oidGroesser(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(x) && i < len(y); i++ {
		p, _ := strconv.ParseUint(x[i], 10, 64)
		q, _ := strconv.ParseUint(y[i], 10, 64)
		if p != q {
			return p > q
		}
	}
	return len(x) > len(y)
}

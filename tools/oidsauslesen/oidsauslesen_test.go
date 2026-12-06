// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"context"
	"encoding/json"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/gosnmp/gosnmp"

	"github.com/garrulus-it/openwacht/internal/snmp/snmptest"
)

func TestNamenEingebaut(t *testing.T) {
	n := NeueNamen()
	for oid, name := range map[string]string{
		"1.3.6.1.2.1.2.2.1.2.5":          "ifDescr.5",
		".1.3.6.1.2.1.1.5.0":             "sysName.0",
		"1.3.6.1.2.1.99.1.1.1.4.1001":    "entPhySensorValue.1001",
		"1.3.6.1.4.1.2356.14.1.1.1.22.0": "lancom.14.1.1.1.22.0",
		"1.3.6.1.4.1.99999.1":            "enterprises.99999.1",
		"1.0.8802.1.1.2.1.4.1.1.9.0.3.1": "lldpRemSysName.0.3.1",
		"2.999":                          "2.999",
	} {
		if got := n.Name(oid).Name; got != name {
			t.Errorf("%s: %q, erwartet %q", oid, got, name)
		}
	}
}

func TestZeileBedeutung(t *testing.T) {
	n := NeueNamen()
	z := n.Zeile(gosnmp.SnmpPDU{Name: ".1.3.6.1.2.1.2.2.1.8.3", Type: gosnmp.Integer, Value: 2})
	if z.Name != "ifOperStatus.3" || z.Bedeutung != "down" || z.Modul != "IF-MIB" {
		t.Errorf("%+v", z)
	}
	z = n.Zeile(gosnmp.SnmpPDU{Name: ".1.3.6.1.2.1.1.2.0", Type: gosnmp.ObjectIdentifier, Value: ".1.3.6.1.4.1.2356.800.3"})
	if z.Wert != "1.3.6.1.4.1.2356.800.3" || z.Bedeutung != "lancom.800.3" {
		t.Errorf("%+v", z)
	}
	z = n.Zeile(gosnmp.SnmpPDU{Name: ".1.3.6.1.2.1.31.1.1.1.15.1", Type: gosnmp.Gauge32, Value: uint(1000)})
	if z.Einheit != "Mbit/s" {
		t.Errorf("%+v", z)
	}
}

const mibA = `
TEST-A-MIB DEFINITIONS ::= BEGIN
IMPORTS
    MODULE-IDENTITY, OBJECT-TYPE, Integer32, enterprises FROM SNMPv2-SMI
    TEXTUAL-CONVENTION FROM SNMPv2-TC;

testA MODULE-IDENTITY
    LAST-UPDATED "202601010000Z"
    ORGANIZATION "Test"
    CONTACT-INFO "niemand"
    DESCRIPTION "Testmodul"
    REVISION "202601010000Z"
    DESCRIPTION "erste Fassung"
    ::= { enterprises 99999 }

TestZustand ::= TEXTUAL-CONVENTION
    STATUS current
    DESCRIPTION "Zustand"
    SYNTAX INTEGER { ok(1), kaputt(2), fehlt(3) }

testObjekte OBJECT IDENTIFIER ::= { testA 1 }  -- Kommentar { mit Klammern }

testTemp OBJECT-TYPE
    SYNTAX      Integer32 (-50..150)
    UNITS       "Grad Celsius"
    MAX-ACCESS  read-only
    STATUS      current
    DESCRIPTION
        "Temperatur im Gehäuse -- kein Kommentar,
         sondern Text ::= { nichts 1 }."
    ::= { testObjekte 1 }

testZustand OBJECT-TYPE
    SYNTAX      TestZustand
    MAX-ACCESS  read-only
    STATUS      current
    DESCRIPTION "Zustand des Lüfters"
    ::= { testObjekte 2 }

testLuefterTabelle OBJECT-TYPE
    SYNTAX SEQUENCE OF TestLuefterEintrag
    MAX-ACCESS not-accessible
    STATUS current
    DESCRIPTION "Lüfter"
    ::= { testObjekte 3 }

testLuefterEintrag OBJECT-TYPE
    SYNTAX TestLuefterEintrag
    MAX-ACCESS not-accessible
    STATUS current
    DESCRIPTION "Eintrag"
    INDEX { testLuefterIndex }
    ::= { testLuefterTabelle 1 }

TestLuefterEintrag ::= SEQUENCE { testLuefterIndex Integer32, testLuefterDrehzahl Integer32 }

testLuefterDrehzahl OBJECT-TYPE
    SYNTAX INTEGER { aus(0), langsam(1) }
    UNITS "RPM"
    MAX-ACCESS read-only
    STATUS current
    DESCRIPTION "Drehzahl"
    DEFVAL { 0 }
    ::= { testLuefterEintrag 2 }

testAbsolut OBJECT IDENTIFIER ::= { iso(1) org(3) dod(6) internet(1) private(4) enterprises(1) 99999 9 }
END
`

const mibB = `
TEST-B-MIB DEFINITIONS ::= BEGIN
IMPORTS OBJECT-TYPE FROM SNMPv2-SMI testObjekte FROM TEST-A-MIB;
testB OBJECT-TYPE
    SYNTAX OCTET STRING
    MAX-ACCESS read-only
    STATUS current
    DESCRIPTION "Aus Modul B"
    ::= { testObjekte 7 }
END
`

func TestMIBDateien(t *testing.T) {
	n := NeueNamen()
	b, err := MIBLesen(mibB)
	if err != nil {
		t.Fatal(err)
	}
	neu, fehlend := n.Laden([]*MIBInhalt{b})
	if neu != 0 || len(fehlend) != 1 || fehlend[0] != "testObjekte" {
		t.Fatalf("B allein: %d %v", neu, fehlend)
	}
	a, err := MIBLesen(mibA)
	if err != nil {
		t.Fatal(err)
	}
	if a.Modul != "TEST-A-MIB" {
		t.Fatal(a.Modul)
	}
	neu, fehlend = n.Laden([]*MIBInhalt{a})
	if len(fehlend) != 0 || neu != 9 {
		t.Fatalf("nach A: %d %v", neu, fehlend)
	}
	pruefe := func(oid, name, text, einheit string) *Eintrag {
		t.Helper()
		tr := n.Name(oid)
		if tr.Name != name || tr.Eintrag == nil || tr.Eintrag.Text != text || tr.Eintrag.Einheit != einheit {
			t.Fatalf("%s: %q %+v", oid, tr.Name, tr.Eintrag)
		}
		return tr.Eintrag
	}
	pruefe("1.3.6.1.4.1.99999.1.1.0", "testTemp.0", "Temperatur im Gehäuse -- kein Kommentar, sondern Text ::= { nichts 1 }.", "Grad Celsius")
	if e := pruefe("1.3.6.1.4.1.99999.1.2.0", "testZustand.0", "Zustand des Lüfters", ""); e.Werte[2] != "kaputt" {
		t.Errorf("Aufzählung aus TC: %v", e.Werte)
	}
	if e := pruefe("1.3.6.1.4.1.99999.1.3.1.2.4", "testLuefterDrehzahl.4", "Drehzahl", "RPM"); e.Werte[1] != "langsam" {
		t.Errorf("Aufzählung: %v", e.Werte)
	}
	pruefe("1.3.6.1.4.1.99999.1.7.0", "testB.0", "Aus Modul B", "")
	pruefe("1.3.6.1.4.1.99999.9", "testAbsolut", "", "")
	pruefe("1.3.6.1.4.1.99999", "testA", "Testmodul", "")
	if m := n.Module(); m["TEST-A-MIB"] != 8 || m["TEST-B-MIB"] != 1 {
		t.Errorf("Module: %v", m)
	}
	// noch einmal laden: keine doppelte Zählung
	n.Laden([]*MIBInhalt{a})
	if m := n.Module(); m["TEST-A-MIB"] != 8 {
		t.Errorf("Module nach erneutem Laden: %v", m)
	}
	if _, err := MIBLesen("kein MIB"); err == nil {
		t.Error("Unsinn angenommen")
	}
}

func TestOberflaecheSchutz(t *testing.T) {
	o := neueOberflaeche(NeueNamen())
	o.host = "127.0.0.1:47161"
	h := o.handler()
	anfrage := func(method, pfad, host, token string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, pfad, strings.NewReader("{}"))
		r.Host = host
		if token != "" {
			r.Header.Set("X-Token", token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := anfrage("GET", "/api/mib", "127.0.0.1:47161", o.token); w.Code != 200 {
		t.Fatalf("mit Token: %d", w.Code)
	}
	if w := anfrage("GET", "/api/mib", "127.0.0.1:47161", "falsch"); w.Code != http.StatusForbidden {
		t.Errorf("falsches Token: %d", w.Code)
	}
	if w := anfrage("GET", "/api/mib", "boese.example:47161", o.token); w.Code != http.StatusForbidden {
		t.Errorf("fremder Host (DNS-Rebinding): %d", w.Code)
	}
	if w := anfrage("POST", "/api/beenden", "127.0.0.1:47161", ""); w.Code != http.StatusForbidden {
		t.Errorf("ohne Token beenden: %d", w.Code)
	}
	if w := anfrage("GET", "/", "127.0.0.1:47161", ""); w.Code != http.StatusForbidden {
		t.Errorf("Startseite ohne Schlüssel: %d", w.Code)
	}
	w := anfrage("GET", "/?t="+o.token, "localhost:47161", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `const TOKEN = "`+o.token+`"`) {
		t.Errorf("Startseite: %d", w.Code)
	}
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Error("CSP fehlt")
	}
	if w := anfrage("GET", "/schrift/D-DIN.woff2", "127.0.0.1:47161", ""); w.Code != 200 {
		t.Errorf("Schrift: %d", w.Code)
	}
}

func TestDateien(t *testing.T) {
	z := []Zeile{{OID: "1.3.6.1.2.1.1.5.0", Name: "sysName.0", Typ: "STRING", Wert: `"=HYPERLINK(""x"")"`},
		{OID: "1.3.6.1.2.1.2.2.1.8.1", Name: "ifOperStatus.1", Typ: "INTEGER", Wert: "1", Bedeutung: "up"},
		{OID: "1.3.6.1.4.1.1", Name: "enterprises.1", Typ: "STRING", Wert: "-1+2"}}
	c := string(csvDatei(z))
	if !strings.HasPrefix(c, "\uFEFFOID;Name;") || !strings.Contains(c, "'-1+2") || strings.Contains(c, ";=") {
		t.Errorf("CSV:\n%s", c)
	}
	txt := string(textDatei([]string{"Kopf\nmit Umbruch"}, z))
	if !strings.Contains(txt, "# Kopf mit Umbruch\n") || !strings.Contains(txt, ".1.3.6.1.2.1.2.2.1.8.1 = INTEGER: 1   # ifOperStatus.1 = up\n") {
		t.Errorf("Text:\n%s", txt)
	}
}

func TestZugangPruefen(t *testing.T) {
	for _, z := range []Zugang{
		{Version: "3", Adresse: "x", Benutzer: "u", Auth: "sha", AuthPass: "kurz", Priv: "aes", PrivPass: "lang-genug"},
		{Version: "3", Adresse: "x", Benutzer: "", Stufe: "noAuthNoPriv"},
		{Version: "2c", Adresse: "x"},
		{Version: "4", Adresse: "x", Community: "c"},
		{Version: "2c", Adresse: "a b", Community: "c"},
	} {
		if err := z.pruefen(); err == nil {
			t.Errorf("angenommen: %+v", z)
		}
	}
	z := Zugang{Version: "3", Adresse: "x", Benutzer: "u", Auth: "SHA-1", AuthPass: "12345678", Priv: "AES-128", PrivPass: "12345678"}
	if err := z.pruefen(); err != nil || z.Auth != "sha" || z.Priv != "aes" || z.Stufe != "authPriv" || z.Port != 161 {
		t.Errorf("%v %+v", err, z)
	}
}

// Gegen den snmpd der CI (wie internal/snmp).
func snmpd(t *testing.T) (string, int, string) {
	t.Helper()
	addr := os.Getenv("OPENWACHT_TEST_SNMPD")
	if addr == "" {
		if os.Getenv("OPENWACHT_REQUIRE_SNMPD") == "1" {
			t.Fatal("OPENWACHT_TEST_SNMPD fehlt")
		}
		t.Skip("kein snmpd (OPENWACHT_TEST_SNMPD)")
	}
	h, p, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatal(err)
	}
	port, _ := strconv.Atoi(p)
	c := os.Getenv("OPENWACHT_TEST_SNMP_COMMUNITY")
	if c == "" {
		c = "geheim-test"
	}
	return h, port, c
}

func zustaende(s []Schritt) string {
	var b []string
	for _, x := range s {
		b = append(b, x.Titel+"="+x.Zustand)
	}
	return strings.Join(b, ", ")
}

func TestGegenSnmpd(t *testing.T) {
	h, port, community := snmpd(t)
	n := NeueNamen()
	ctx := context.Background()
	v3 := Zugang{Adresse: h, Port: port, Version: "3", Benutzer: "wtest", Auth: "sha256", AuthPass: "auth-pass-123", Priv: "aes", PrivPass: "priv-pass-123", Wartezeit: 1}

	s, g := Pruefen(ctx, Zugang{Adresse: h, Port: port, Version: "2c", Community: community, Wartezeit: 1}, n)
	if g == nil || g.Name != "ci-snmpd" {
		t.Fatalf("v2c: %s", zustaende(s))
	}
	s, g = Pruefen(ctx, v3, n)
	if g == nil || g.Name != "ci-snmpd" || g.EngineID == "" || g.ObjName == "" {
		t.Fatalf("v3: %s %+v", zustaende(s), g)
	}

	// falsches Passwort: Gerät erreichbar, Anmeldung scheitert
	falsch := v3
	falsch.AuthPass = "falsch-falsch"
	s, g = Pruefen(ctx, falsch, n)
	if g != nil || zustaende(s) != "Gerät erreichbar=ok, Anmeldung=fehler" || !strings.Contains(s[1].Text, "abgelehnt") {
		t.Errorf("falsches Passwort: %s %v", zustaende(s), s)
	}
	falsch = v3
	falsch.Benutzer = "gibtsnicht"
	s, _ = Pruefen(ctx, falsch, n)
	if !strings.Contains(zustaende(s), "Anmeldung=fehler") || !strings.Contains(s[len(s)-1].Text, "Benutzer unbekannt") {
		t.Errorf("unbekannter Benutzer: %v", s)
	}

	// falsches Verfahren: Durchprobieren findet SHA-256/AES
	falsch = v3
	falsch.Auth, falsch.Priv = "md5", "des"
	s, gef := Durchprobieren(ctx, falsch, func(string) {})
	if gef == nil || gef.Auth != "sha256" || gef.Priv != "aes" || gef.Stufe != "authPriv" {
		t.Errorf("Durchprobieren: %v %+v", s, gef)
	}

	// Lesen mit Namen
	var zeilen []Zeile
	g, fehler, err := Lesen(ctx, v3, []string{"1.3.6.1.2.1.1", "1.3.6.1.2.1.2.2.1.8"}, n, func(z Zeile) { zeilen = append(zeilen, z) }, func(string, int) {})
	if err != nil || len(fehler) != 0 || g == nil {
		t.Fatal(err, fehler)
	}
	var name, status bool
	for _, z := range zeilen {
		if z.Name == "sysName.0" && z.Wert == `"ci-snmpd"` {
			name = true
		}
		if strings.HasPrefix(z.Name, "ifOperStatus.") && (z.Bedeutung == "up" || z.Bedeutung == "down") {
			status = true
		}
	}
	if !name || !status {
		t.Errorf("Namen fehlen: %+v", zeilen)
	}
}

func TestPortZu(t *testing.T) {
	// UDP-Port ohne Dienst: Linux meldet ICMP „Port unerreichbar“ sofort.
	l, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.LocalAddr().(*net.UDPAddr).Port
	_ = l.Close()
	s, g := Pruefen(context.Background(), Zugang{Adresse: "127.0.0.1", Port: port, Version: "3", Benutzer: "u",
		Auth: "sha", AuthPass: "12345678", Priv: "aes", PrivPass: "12345678", Wartezeit: 1}, NeueNamen())
	if g != nil || !strings.Contains(zustaende(s), "=fehler") {
		t.Errorf("%v", s)
	}
}

func TestStummesGeraet(t *testing.T) {
	// Gerät, das nichts beantwortet (wie bei einer Zugriffsliste am Switch)
	l, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go func() {
		b := make([]byte, 2048)
		for {
			if _, _, err := l.ReadFrom(b); err != nil {
				return
			}
		}
	}()
	port := l.LocalAddr().(*net.UDPAddr).Port
	s, g := Pruefen(context.Background(), Zugang{Adresse: "127.0.0.1", Port: port, Version: "3", Benutzer: "u",
		Auth: "sha", AuthPass: "12345678", Priv: "aes", PrivPass: "12345678", Wartezeit: 1}, NeueNamen())
	if g != nil || zustaende(s) != "Gerät erreichbar=fehler, Woran es liegt=hinweis" || !strings.Contains(s[1].Text, "freigegeben") {
		t.Errorf("%v", s)
	}
}

func TestFalschesPrivPasswort(t *testing.T) {
	h, port, _ := snmpd(t)
	z := Zugang{Adresse: h, Port: port, Version: "3", Benutzer: "wtest", Auth: "sha256", AuthPass: "auth-pass-123", Priv: "aes", PrivPass: "falsch-falsch", Wartezeit: 1}
	s, g := Pruefen(context.Background(), z, NeueNamen())
	if g != nil || !strings.HasPrefix(zustaende(s), "Gerät erreichbar=ok, Anmeldung=fehler") {
		t.Errorf("%v", s)
	}
}

func TestMIBHochladen(t *testing.T) {
	o := neueOberflaeche(NeueNamen())
	o.host = "127.0.0.1:1"
	var body strings.Builder
	mw := multipart.NewWriter(&body)
	for name, inhalt := range map[string]string{"TEST-A-MIB.txt": mibA, "TEST-B-MIB.my": mibB, "LIESMICH.txt": "Hallo"} {
		f, _ := mw.CreateFormFile("dateien", name)
		_, _ = f.Write([]byte(inhalt))
	}
	_ = mw.Close()
	r := httptest.NewRequest("POST", "/api/mib", strings.NewReader(body.String()))
	r.Host = o.host
	r.Header.Set("Content-Type", mw.FormDataContentType())
	r.Header.Set("X-Token", o.token)
	w := httptest.NewRecorder()
	o.handler().ServeHTTP(w, r)
	var a struct {
		Neu      int      `json:"neu"`
		Probleme []string `json:"probleme"`
	}
	if err := json.NewDecoder(w.Body).Decode(&a); err != nil || w.Code != 200 || a.Neu != 9 || len(a.Probleme) != 1 {
		t.Fatalf("%d %+v %v", w.Code, a, err)
	}
	if o.namen.Name("1.3.6.1.4.1.99999.1.7.0").Name != "testB.0" {
		t.Error("Name fehlt nach dem Hochladen")
	}
}

// Ein Gerät hängt an einem Wert: Der Rest wird trotzdem gelesen, die Stelle
// als Hinweis gemeldet (GS-4530XP: Lesen brach nach 2356.16.1.1.1.1.18 ab).
func TestHaengenderWert(t *testing.T) {
	var pdus []gosnmp.SnmpPDU
	for _, o := range []string{"1.3.6.1.4.1.2356.16.1.1.1.1.18.0", "1.3.6.1.4.1.2356.16.1.1.1.1.19.0",
		"1.3.6.1.4.1.2356.16.1.1.1.1.20.0", "1.3.6.1.4.1.2356.16.1.2.1.1.0", "1.3.6.1.4.1.2356.100.1.1.0"} {
		pdus = append(pdus, gosnmp.SnmpPDU{Name: o, Type: gosnmp.Integer, Value: 1})
	}
	a := snmptest.New(t, "c", pdus...)
	a.Stumm("1.3.6.1.4.1.2356.16.1.1.1.1.19.0")
	for _, v := range []string{"2c", "1"} {
		t.Run(v, func(t *testing.T) {
			t.Parallel()
			haengenPruefen(t, a, v)
		})
	}
}

func haengenPruefen(t *testing.T, a *snmptest.Agent, v string) {
	{
		var gelesen []string
		z := Zugang{Adresse: "127.0.0.1", Port: int(a.Port()), Version: v, Community: "c", Wartezeit: 1}
		_, hinweise, err := Lesen(context.Background(), z, []string{"1.3.6.1.4.1"}, NeueNamen(),
			func(z Zeile) { gelesen = append(gelesen, z.OID) }, func(string, int) {})
		if err != nil {
			t.Fatal(err)
		}
		want := "1.3.6.1.4.1.2356.16.1.1.1.1.18.0 1.3.6.1.4.1.2356.16.1.2.1.1.0 1.3.6.1.4.1.2356.100.1.1.0 1.3.6.1.4.1.99999"
		if !strings.HasPrefix(strings.Join(gelesen, " "), want[:len(want)-len(" 1.3.6.1.4.1.99999")]) || len(hinweise) == 0 ||
			!strings.Contains(strings.Join(hinweise, " "), "übersprungen") {
			t.Errorf("v%s: %v %v", v, gelesen, hinweise)
		}
	}
}

func TestOIDGroesser(t *testing.T) {
	for _, c := range [][2]string{{"1.3.6.1.10", "1.3.6.1.9"}, {"1.3.6.1.2.1", "1.3.6.1.2"}, {"1.3.6.2", "1.3.6.1.99"}} {
		if !oidGroesser(c[0], c[1]) || oidGroesser(c[1], c[0]) {
			t.Errorf("%v", c)
		}
	}
}

// TP-Link Omada liefert die ARP-Tabelle unsortiert (04.12.2026: Lesen brach
// bei 1.3.6.1.2.1.4.22 ab, alles dahinter fehlte). Jetzt folgt das Werkzeug
// der Reihenfolge des Geräts und liest weiter bis zum Ende.
func TestUnsortierteTabelle(t *testing.T) {
	var pdus []gosnmp.SnmpPDU
	for _, o := range []string{"1.3.6.1.2.1.4.22.1.1.1.192.168.178.133", "1.3.6.1.2.1.4.22.1.1.1.192.168.178.2",
		"1.3.6.1.2.1.31.1.1.1.6.49153", "1.3.6.1.4.1.11863.6.4.1.1.1.1.4.1"} {
		pdus = append(pdus, gosnmp.SnmpPDU{Name: o, Type: gosnmp.Integer, Value: 1})
	}
	a := snmptest.NewUnsortiert(t, "c", pdus...)
	var gelesen []string
	z := Zugang{Adresse: "127.0.0.1", Port: int(a.Port()), Version: "2c", Community: "c", Wartezeit: 1}
	_, hinweise, err := Lesen(context.Background(), z, []string{"1.3.6.1.2.1.4", "1.3.6.1.2.1.31", "1.3.6.1.4.1"}, NeueNamen(),
		func(z Zeile) { gelesen = append(gelesen, z.OID) }, func(string, int) {})
	if err != nil {
		t.Fatal(err)
	}
	alle := strings.Join(gelesen, " ")
	for _, o := range []string{"192.168.178.133", "192.168.178.2", "1.3.6.1.2.1.31.1.1.1.6.49153", "1.3.6.1.4.1.11863.6.4.1.1.1.1.4.1"} {
		if !strings.Contains(alle, o) {
			t.Errorf("%s fehlt: %v", o, gelesen)
		}
	}
	if !strings.Contains(strings.Join(hinweise, " "), "Reihenfolge des Geräts") {
		t.Errorf("Hinweis fehlt: %v", hinweise)
	}
}

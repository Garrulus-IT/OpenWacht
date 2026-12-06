package desktop

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestVorlagen(t *testing.T) {
	l := []Vorlage{
		{Name: "Zertifikat", Typ: "tls"},
		{Name: "Dienst W32Time", Typ: "dienst", AmAgent: true},
		{Name: "Ping", Typ: "ping", Notiz: "Erreichbarkeit"},
		{Name: "OID", Typ: "snmp_oid"},
	}
	g := VorlagenGruppen(l, "")
	if len(g) != 3 || g[0][0].Wo() != "Zentrale" || len(g[0]) != 2 || g[1][0].Wo() != "Agent" || g[2][0].Wo() != "SNMP" {
		t.Fatalf("Gruppen: %+v", g)
	}
	if g := VorlagenGruppen(l, "erreich"); len(g) != 1 || g[0][0].Name != "Ping" {
		t.Errorf("Suche Notiz: %+v", g)
	}
	if IntervallKurz(300) != "5 Min." || IntervallKurz(3600) != "1 Std." || IntervallKurz(45) != "45 s" {
		t.Error("IntervallKurz")
	}
	s := VorlagenSatz{Sensoren: []Vorlage{{Name: "Windows: Ping"}, {Name: "Dienst DNS"}}}
	if SatzSensorenText(s) != "2 Sensoren: Ping · Dienst DNS" {
		t.Error(SatzSensorenText(s))
	}
	b := SatzEingabe(" S ", "", []Vorlage{{Name: "a", Typ: "ping", Intervall: 60, KennfarbeID: "k"}})
	if b["name"] != "S" || b["sensoren"].([]map[string]any)[0]["kennfarbe_id"] != "k" {
		t.Errorf("SatzEingabe: %v", b)
	}
	for _, v := range KennVorschlaege {
		if _, _, f := KennfarbePruefen(v); f != "" {
			t.Errorf("Vorschlag %s: %s", v, f)
		}
	}
	if _, _, f := KennfarbePruefen("#ffff00"); f == "" {
		t.Error("Gelb auf Weiß angenommen")
	}
	if _, _, f := KennfarbePruefen("#101010"); f == "" {
		t.Error("Fast-Schwarz auf Dunkel angenommen")
	}
}

// Die Vorschläge der App und des Webs sind dieselben (und bestehen beide Prüfungen).
func TestKennVorschlaegeWieImWeb(t *testing.T) {
	b, err := os.ReadFile("../../web/src/Kennfarben.tsx")
	if err != nil {
		t.Skip(err)
	}
	m := regexp.MustCompile(`const VORSCHLAEGE = \[([^\]]*)\]`).FindSubmatch(b)
	if m == nil {
		t.Fatal("VORSCHLAEGE im Web nicht gefunden")
	}
	web := regexp.MustCompile(`#[0-9a-fA-F]{6}`).FindAllString(string(m[1]), -1)
	if strings.Join(web, ",") != strings.Join(KennVorschlaege, ",") {
		t.Errorf("Web %v, App %v", web, KennVorschlaege)
	}
}

// 1.0.17: Die angepasste Fassung steht für ihren Mandanten an der Stelle des
// eingebauten Stücks und nie bei den eigenen.
func TestSichtFuer(t *testing.T) {
	a, b := "mandant-a", "mandant-b"
	l := VorlagenListe{
		Eingebaut: []Vorlage{{ID: "std-ping", Name: "Ping"}, {ID: "std-ssh", Name: "SSH"}},
		Eigene: []Vorlage{{ID: "1", MandantID: &a, Name: "Ping A", WerkID: "std-ping"}, {ID: "2", MandantID: &b, Name: "Ping B", WerkID: "std-ping"},
			{ID: "3", MandantID: &a, Name: "Eigene"}},
		Saetze:       []VorlagenSatz{{ID: "satz-swyx", Name: "Swyx"}},
		EigeneSaetze: []VorlagenSatz{{ID: "4", MandantID: &b, Name: "Swyx B", WerkID: "satz-swyx"}, {ID: "5", MandantID: &a, Name: "Mein Satz"}},
	}
	s := l.SichtFuer(a)
	if len(s.Eingebaut) != 2 || s.Eingebaut[0].Name != "Ping A" || s.Eingebaut[1].Name != "SSH" {
		t.Errorf("Eingebaut für A: %+v", s.Eingebaut)
	}
	if len(s.Eigene) != 1 || s.Eigene[0].Name != "Eigene" {
		t.Errorf("Eigene für A: %+v", s.Eigene)
	}
	if len(s.Saetze) != 1 || s.Saetze[0].Name != "Swyx" || len(s.EigeneSaetze) != 1 || s.EigeneSaetze[0].Name != "Mein Satz" {
		t.Errorf("Sätze für A: %+v %+v", s.Saetze, s.EigeneSaetze)
	}
	if s = l.SichtFuer(b); s.Eingebaut[0].Name != "Ping B" || s.Saetze[0].Name != "Swyx B" {
		t.Errorf("für B: %+v %+v", s.Eingebaut, s.Saetze)
	}
}

// 1.0.17: Gruppen nach Hersteller, alphabetisch; eigene Sätze für sich,
// angepasste Fassungen beim Hersteller des eingebauten Satzes.
func TestNachHersteller(t *testing.T) {
	m := "m"
	g := NachHersteller([]VorlagenSatz{
		{ID: "a", Name: "Zeta", Hersteller: "Cisco"}, {ID: "b", Name: "Alpha", Hersteller: "Cisco"},
		{ID: "c", Name: "USV", Hersteller: "APC"}, {ID: "d", Name: "Mein Satz", MandantID: &m},
		{ID: "e", Name: "FortiGate", Hersteller: "Fortinet", MandantID: &m, WerkID: "satz-fortinet-fortigate"},
	})
	var got []string
	for _, x := range g {
		got = append(got, x.Hersteller)
	}
	if strings.Join(got, "|") != "APC|Cisco|Eigene Vorlagensätze|Fortinet" || g[1].Saetze[0].Name != "Alpha" {
		t.Errorf("Gruppen: %v %+v", got, g[1].Saetze)
	}
}

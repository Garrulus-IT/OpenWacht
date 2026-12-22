// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

// Sensor-Vorlagen (Etappe 18): eine Sensorart mit Vorbelegung, anwendbar auf
// Geräte oder eine Gruppe. Entscheidung (Entscheidung, 21.11.2026): Ein Sensor aus
// einer Vorlage ist eine Kopie, gemerkt wird nur der Name der Vorlage
// (checks.origin). Auf eine Gruppe angewandt, gilt das einmalig für die
// Geräte, die jetzt darin sind.
//
// Eingebaute Vorlagen stehen hier im Code; eigene Vorlagen gehören einem
// Mandanten (openwacht.sensor_templates, RLS wie Checks).

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/garrulus-it/openwacht/internal/checks"
)

type vorlageOut struct {
	ID        string          `json:"id"`
	MandantID *string         `json:"mandant_id"` // nil = eingebaut
	Name      string          `json:"name"`
	Typ       string          `json:"typ"`
	Ziel      json.RawMessage `json:"ziel"`
	Intervall int             `json:"intervall_sekunden"`
	Notiz     string          `json:"notiz"`
	AmAgent   bool            `json:"am_agent"`
	// Ziel braucht die Adresse des Geräts ({adresse})
	BrauchtAdresse bool       `json:"braucht_adresse"`
	Geaendert      *time.Time `json:"geaendert,omitempty"`
	// 1.0.1: Kennfarbe eines Eintrags im eigenen Vorlagensatz (beim Anwenden übernommen)
	Kennfarbe *string `json:"kennfarbe_id,omitempty"`
	// 1.0.6: Fehlversuche bis zum Alarm (nil = Standard), beim Anwenden übernommen
	Fehlversuche *int `json:"fehlversuche"`
	// Anleitung: beim Anwenden an den Sensor übernommen
	Anleitung *string `json:"anleitung,omitempty"`
	// 1.0.16: nur für diese Modelle (Teiltext der Systembeschreibung oder
	// sysObjectID, ohne Groß/klein); leer = alle Geräte
	Modelle []string `json:"modelle,omitempty"`
	// 1.0.17: Kennung der eingebauten Vorlage, deren angepasste Fassung für
	// den Mandanten dies ist; leer bei gewöhnlichen eigenen Vorlagen
	WerkID string `json:"werk_id,omitempty"`
}

// builtinTemplates: die gängigsten Sensoren. IDs mit Präfix „std-“.
var builtinTemplates = func() []vorlageOut {
	list := []struct {
		id, name, kind, target, note string
		interval                     int
	}{
		{"std-ping", "Ping mit Verlust", "ping", `{"host":"{adresse}","anzahl":5,"verlust_warnung":20,"verlust_kritisch":60}`,
			"5 Pakete; Warnung ab 20 %, kritisch ab 60 % Verlust", 60},
		{"std-https", "HTTPS-Seite", "http", `{"url":"https://{adresse}/"}`, "Statuscode 200–399, Antwortzeit", 300},
		{"std-tls", "TLS-Zertifikat", "tls", `{"host":"{adresse}","port":443}`, "Warnung 21 Tage, kritisch 7 Tage vor Ablauf", 3600},
		{"std-ssh", "SSH-Port", "tcp", `{"host":"{adresse}","port":22}`, "Port 22 offen", 300},
		{"std-smb", "SMB-Freigabe (Port 445)", "tcp", `{"host":"{adresse}","port":445}`, "Port 445 offen", 300},
		{"std-rdp", "Remotedesktop (Port 3389)", "tcp", `{"host":"{adresse}","port":3389}`, "Port 3389 offen", 300},
		{"std-dns", "DNS-Name löst auf", "dns", `{"name":"{adresse}"}`, "nur für Geräte mit Namen als Adresse", 300},
		{"std-smtp", "Mailserver (SMTP-Banner)", "tcp_banner", `{"host":"{adresse}","port":25,"enthaelt":"220"}`, "Port 25 meldet sich mit 220", 300},
		{"std-imaps", "IMAPS-Banner (Port 993)", "tcp_banner", `{"host":"{adresse}","port":993,"tls":true,"enthaelt":"OK"}`,
			"direktes TLS, Begrüßung mit OK", 300},
		{"std-ssh-banner", "SSH-Banner", "tcp_banner", `{"host":"{adresse}","port":22,"enthaelt":"SSH-2.0"}`, "Port 22 meldet sich als SSH-2.0", 300},
		{"std-ntp", "Zeitserver (NTP)", "ntp", `{"host":"{adresse}"}`, "Warnung ab 100 ms, Fehler ab 1000 ms Abweichung, Stratum 16", 300},
		{"std-syno-status", "Synology Systemzustand", "snmp_oid", `{"oid":"1.3.6.1.4.1.6574.1.1.0","gleich":"1"}`,
			"systemStatus 1 = Normal; braucht SNMP am Gerät", 60},
		{"std-syno-temp", "Synology Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.6574.1.2.0","warnung_ueber":60,"kritisch_ueber":70}`,
			"Systemtemperatur in °C; braucht SNMP am Gerät", 60},
		{"std-dienst-ssh", "Dienst SSH (Linux)", "dienst", `{"name":"ssh"}`, "systemd-Unit ssh.service läuft (Debian/Ubuntu)", 60},
		{"std-dienst-docker", "Dienst Docker (Linux)", "dienst", `{"name":"docker"}`, "systemd-Unit docker.service läuft", 60},
		{"std-dienst-spooler", "Dienst Druckwarteschlange (Windows)", "dienst", `{"name":"Spooler"}`, "Windows-Dienst Spooler läuft", 60},
		{"std-autodienste", "Automatische Dienste (Windows)", "autodienste",
			`{"ausnahmen":["gupdate","edgeupdate","sppsvc","MapsBroker","RemoteRegistry"]}`,
			"alle Dienste mit Starttyp „Automatisch“ laufen; Ausnahmen anpassen; am Windows-Agent freigeben", 300},
		{"std-docker", "Docker-Container läuft", "docker", `{"name":"container"}`,
			"Name anpassen; am Agent Docker über einen nur-lesenden Socket-Proxy freigeben", 60},
		{"std-hyperv", "Hyper-V-VM läuft", "hyperv", `{"name":"vm"}`,
			"Name anpassen; am Windows-Agent Hyper-V freigeben", 60},
		{"std-vzdump", "Proxmox-Backups (Ordner)", "datei",
			`{"pfad":"/var/lib/vz/dump","ordner":true,"warnung_stunden":26,"kritisch_stunden":50}`,
			"jüngstes Backup: Warnung ab 26 Std., kritisch ab 50 Std.; Ordner am Agent freigeben", 300},
		{"std-backup-datei", "Backup-Datei aktuell", "datei",
			`{"pfad":"/var/backups/backup.tar","warnung_stunden":26,"kritisch_stunden":50,"mindestgroesse":1024}`,
			"Pfad anpassen; Ordner am Agent freigeben", 300},
	}
	out := make([]vorlageOut, len(list))
	for i, t := range list {
		out[i] = vorlageOut{ID: t.id, Name: t.name, Typ: t.kind, Ziel: json.RawMessage(t.target), Intervall: t.interval,
			Notiz: t.note, AmAgent: checks.IsAgentKind(t.kind), BrauchtAdresse: checks.UsesPlaceholder([]byte(t.target))}
	}
	return out
}()

// --- Vorlagensätze (0.44.0) -------------------------------------------------------

// vorlagenSatz: mehrere Sensoren für eine Anwendung auf einmal (Swyx,
// Ferrari OfficeMaster, IQ4docs). Wie bei Vorlagen ist jeder angelegte
// Sensor eine Kopie; gemerkt wird der Name des Satzes (checks.origin).
// Sätze stehen nur im Code, eigene Sätze gibt es (noch) nicht.
type vorlagenSatz struct {
	ID       string       `json:"id"`
	Name     string       `json:"name"`
	Notiz    string       `json:"notiz"`
	Sensoren []vorlageOut `json:"sensoren"`
	// 1.0.16: Modelle, für die der ganze Satz gilt (auch an jedem Eintrag)
	Modelle []string `json:"modelle,omitempty"`
	// 1.0.17: Hersteller, nach dem Oberfläche und Desktop-App die Sätze ordnen
	Hersteller string `json:"hersteller,omitempty"`
}

// mitHersteller (1.0.17): setzt den Hersteller eines eingebauten Satzes.
func mitHersteller(h string, s vorlagenSatz) vorlagenSatz {
	s.Hersteller = h
	return s
}

// herstellerVon (1.0.17): Hersteller der Sätze, die es vor 1.0.17 gab.
var herstellerVon = map[string]string{
	"satz-swyx": "Enreach (Swyx)", "satz-ferrari": "Ferrari electronic", "satz-iq4docs": "IQ4docs",
	"satz-exchange": "Microsoft", "satz-dc": "Microsoft", "satz-sql": "Microsoft", "satz-druck": "Microsoft", "satz-hyperv": "Microsoft",
	"satz-citrix-vda": "Citrix", "satz-citrix-vda-snmp": "Citrix", "satz-citrix-sf": "Citrix", "satz-citrix-ddc": "Citrix",
	"satz-citrix-cc": "Citrix", "satz-citrix-pvs": "Citrix", "satz-netscaler": "Citrix",
	"satz-lancom-3000": "LANCOM", "satz-lancom-gs3510xp": "LANCOM", "satz-lancom-gs3628xup": "LANCOM", "satz-lancom-gs3652xp": "LANCOM",
	"satz-lancom-gs4530xp": "LANCOM", "satz-lancom-xs6128qf": "LANCOM",
	"satz-aruba-2530": "HPE Aruba Networking", "satz-aruba-2930": "HPE Aruba Networking", "satz-aruba-5400r": "HPE Aruba Networking",
	"satz-hp-5400zl": "HPE Aruba Networking",
}

func init() {
	for i := range builtinSets {
		builtinSets[i].Hersteller = herstellerVon[builtinSets[i].ID]
	}
	builtinSets = append(builtinSets, herstellerSaetze...)
	slices.SortStableFunc(builtinSets, func(a, b vorlagenSatz) int {
		return cmp.Or(cmp.Compare(strings.ToLower(a.Hersteller), strings.ToLower(b.Hersteller)),
			cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)))
	})
}

type satzEintrag struct {
	name, kind, target, note string
	interval                 int
}

func newSet(id, name, note string, list []satzEintrag) vorlagenSatz {
	out := vorlagenSatz{ID: id, Name: name, Notiz: note}
	for i, t := range list {
		out.Sensoren = append(out.Sensoren, vorlageOut{ID: fmt.Sprintf("%s-%d", id, i+1), Name: t.name, Typ: t.kind,
			Ziel: json.RawMessage(t.target), Intervall: t.interval, Notiz: t.note,
			AmAgent: checks.IsAgentKind(t.kind), BrauchtAdresse: checks.UsesPlaceholder([]byte(t.target))})
	}
	return out
}

// newSetModelle (1.0.16): ein Satz nur für bestimmte Modelle.
func newSetModelle(id, name, note string, modelle []string, list []satzEintrag) vorlagenSatz {
	out := newSet(id, name, note, list)
	out.Modelle = modelle
	for i := range out.Sensoren {
		out.Sensoren[i].Modelle = modelle
	}
	return out
}

// modellPasst (1.0.16): Ein Eintrag mit Modellen gilt nur, wenn einer der
// Texte in der Systembeschreibung oder sysObjectID des Geräts steht.
func modellPasst(modelle []string, system string) bool {
	if len(modelle) == 0 {
		return true
	}
	system = strings.ToLower(system)
	for _, m := range modelle {
		if m = strings.ToLower(strings.TrimSpace(m)); m != "" && strings.Contains(system, m) {
			return true
		}
	}
	return false
}

// parseModelle prüft die Liste „nur für Modelle“.
func parseModelle(in []string) ([]string, error) {
	var out []string
	for _, m := range in {
		m = strings.TrimSpace(m)
		if m == "" {
			continue
		}
		if utf8.RuneCountInString(m) > 60 || strings.ContainsFunc(m, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
			return nil, badRequest("Modell: höchstens 60 Zeichen, keine Steuerzeichen.")
		}
		if !slices.Contains(out, m) {
			out = append(out, m)
		}
	}
	return out, nil
}

// builtinSets: Namen der Dienste, Objekte und Indikatoren aus der Doku der
// Hersteller (Stand 23.11.2026); was dort nicht steht, ist in der Notiz als
// „prüfen“ markiert (Prüfliste Echtbetrieb).
var builtinSets = []vorlagenSatz{
	newSet("satz-swyx", "Swyx", "SwyxWare auf Windows: Dienste und Leistungsindikatoren. Am Agent freigeben: "+
		`openwacht-agent sensoren -arten "dienst,leistungsindikator" -indikatoren "SwyxServer,SwyxWare Trunk"`, []satzEintrag{
		// Dienstnamen statt Anzeigenamen (an SwyxWare abgelesen, 24.11.2026);
		// die Anzeigenamen SwyxServer usw. fände der Agent auch.
		{"Swyx: Dienst SwyxServer", "dienst", `{"name":"IpPbxSrv"}`, "SwyxServer läuft", 60},
		{"Swyx: Dienst ConfigDataStore", "dienst", `{"name":"IpPbxCDS"}`, "Datenbankzugriff des SwyxServer", 60},
		{"Swyx: Dienst LinkManager", "dienst", `{"name":"LinkMgr"}`, "SIP- und IP-Verbindungen", 60},
		{"Swyx: Server aktiv", "leistungsindikator", `{"objekt":"SwyxServer","indikator":"Server Active","kritisch_unter":1}`,
			"größer 0, wenn der Server aktiv ist", 60},
		{"Swyx: Leitungen angemeldet", "leistungsindikator", `{"objekt":"SwyxServer","indikator":"Trunks","kritisch_unter":1}`,
			"Zahl angemeldeter Leitungen (SwyxGate und SIP/IP); kritisch bei 0", 60},
		{"Swyx: Leitung abgemeldet", "leistungsindikator",
			`{"objekt":"SwyxWare Trunk","indikator":"Trunk registered at server","instanz":"*","zusammenfassung":"minimum","kritisch_unter":1}`,
			"kritisch, sobald eine Leitung nicht angemeldet ist (ohne Namen der Leitungen)", 60},
		{"Swyx: Kanalauslastung", "leistungsindikator",
			`{"objekt":"SwyxServer","indikator":"Active external calls","bezug":"Licensed channels","warnung_ueber":80,"kritisch_ueber":95}`,
			"externe Gespräche in Prozent der lizenzierten Kanäle", 60},
		{"Swyx: Gespräche", "leistungsindikator", `{"objekt":"SwyxServer","indikator":"Active Calls"}`,
			"gleichzeitige Gespräche (nur Anzeige)", 60},
		{"Swyx: Lizenzen Benutzer", "leistungsindikator",
			`{"objekt":"SwyxServer","indikator":"Logged in users","bezug":"Licensed users","warnung_ueber":90,"kritisch_ueber":98}`,
			"angemeldete Benutzer in Prozent der Benutzerlizenzen", 300},
		{"Swyx: SIP-Geräte", "leistungsindikator", `{"objekt":"SwyxServer","indikator":"SIP devices"}`,
			"angemeldete SIP-Geräte (nur Anzeige)", 60},
	}),
	newSet("satz-ferrari", "Ferrari OfficeMaster", "OfficeMaster Suite: Dienste am Agent, Fax-Zähler über SNMP nur auf dem Server selbst "+
		"(Windows-SNMP-Dienst nimmt nur localhost an, der Agent fragt als Sammler 127.0.0.1 ab). Dienst des Messaging Servers "+
		"und weitere OIDs aus der MIB ergänzen. Am Agent freigeben: openwacht-agent sensoren -arten dienst", []satzEintrag{
		{"Ferrari: Windows-SNMP-Dienst", "dienst", `{"name":"SNMP"}`, "liefert die Zähler der Suite", 60},
		{"Ferrari: Webdienst (IIS)", "dienst", `{"name":"W3SVC"}`, "Weboberfläche und Webservice der Suite", 60},
		{"Ferrari: Faxe eingehend aktiv", "snmp_oid", `{"oid":"1.3.6.1.4.1.17524.1.1.1.2.2.15.2.1.20"}`,
			"fmsrvSendRecFaxInActiveJobs (Handbuch 9.3.1); Index mit der MIB am Server prüfen; braucht SNMP am Gerät", 60},
	}),
	newSet("satz-iq4docs", "IQ4docs", "IQ4docs 5 auf Windows: Dienste, IIS-Anwendungspools, Weboberfläche. Am Agent freigeben: "+
		`openwacht-agent sensoren -arten "dienst,leistungsindikator" -indikatoren APP_POOL_WAS`, []satzEintrag{
		// Dienstnamen (nicht Anzeigenamen) an einer Installation abgelesen
		// (24.11.2026): Der RabbitMQ-Dienst heißt auch im Anzeigenamen ohne
		// Leerzeichen, „IQ4docs RabbitMQ“ fand der Agent nicht.
		{"IQ4docs: Dienst MongoDB", "dienst", `{"name":"IQ4docsMongoDB"}`, "Datenbank der Microservices", 60},
		{"IQ4docs: Dienst RabbitMQ", "dienst", `{"name":"IQ4docsRabbitMQ"}`, "Nachrichtenwarteschlange der Microservices", 60},
		{"IQ4docs: Dienst Fleet Agent", "dienst", `{"name":"iq4dService"}`, "IQ4docsFleet Agent", 60},
		{"IQ4docs: Dienst Fleet Watchdog", "dienst", `{"name":"iq4dWatchdog"}`, "IQ4docsFleet Watchdog", 60},
		{"IQ4docs: Webserver (IIS)", "dienst", `{"name":"W3SVC"}`, "Webadmin, WebClient und Services", 60},
		{"IQ4docs: Anwendungspool gestoppt", "leistungsindikator",
			`{"objekt":"APP_POOL_WAS","indikator":"Current Application Pool State","instanz":"*","zusammenfassung":"maximum","kritisch_ueber":3}`,
			"3 = läuft; größer 3 heißt, mindestens ein Pool wird gestoppt oder ist aus (ohne Namen)", 60},
		{"IQ4docs: Weboberfläche", "http", `{"url":"https://{adresse}/"}`, "Webadmin bzw. WebClient antwortet", 300},
		{"IQ4docs: Zertifikat", "tls", `{"host":"{adresse}","port":443}`, "Warnung 21 Tage, kritisch 7 Tage vor Ablauf", 3600},
	}),
	// 0.45.0: Exchange Server 2016, 2019 und SE mit DAG (Entscheidung
	// 23.11.2026: DAG gehört in den Satz). Dienste und Indikatoren laut
	// Microsoft-Doku; healthcheck.htm liefert 200, solange Managed
	// Availability den Dienst für gesund hält, sonst 404. Keine Postfach-,
	// Datenbank- oder Warteschlangennamen (Leitprinzip 5).
	newSet("satz-exchange", "Exchange", "Exchange Server mit DAG: Dienste, Mailwarteschlangen, Replikation, Zustand der Webdienste. "+
		"Gerät mit dem DNS-Namen des Zertifikats anlegen. Am Agent freigeben: "+
		`openwacht-agent sensoren -arten "dienst,leistungsindikator" -indikatoren "MSExchangeTransport Queues,MSExchange Replication"`, []satzEintrag{
		{"Exchange: Dienst Informationsspeicher", "dienst", `{"name":"MSExchangeIS"}`, "Postfachdatenbanken", 60},
		{"Exchange: Dienst Transport", "dienst", `{"name":"MSExchangeTransport"}`, "SMTP und Transport", 60},
		{"Exchange: Dienst Frontend-Transport", "dienst", `{"name":"MSExchangeFrontEndTransport"}`, "SMTP von außen", 60},
		{"Exchange: Dienst Zustellung", "dienst", `{"name":"MSExchangeDelivery"}`, "Postfach-Transport, Zustellung", 60},
		{"Exchange: Dienst Übermittlung", "dienst", `{"name":"MSExchangeSubmission"}`, "Postfach-Transport, Übermittlung", 60},
		{"Exchange: Dienst AD-Topologie", "dienst", `{"name":"MSExchangeADTopology"}`, "Verbindung zum Active Directory", 60},
		{"Exchange: Dienst Replikation", "dienst", `{"name":"MSExchangeRepl"}`, "DAG-Replikation", 60},
		{"Exchange: Webserver (IIS)", "dienst", `{"name":"W3SVC"}`, "OWA, EWS, ActiveSync, MAPI", 60},
		// Exchange 2013 und neuer teilt die Summen in intern und extern; „(All
		// Queues)“ und „Retry Remote Delivery Queue Length“ gibt es dort nicht
		// Namen aus Perflib\009 eines Exchange-Servers ausgelesen (24.11.2026).
		{"Exchange: Warteschlangen intern", "leistungsindikator",
			`{"objekt":"MSExchangeTransport Queues","indikator":"Internal Aggregate Delivery Queue Length (All Internal Queues)","instanz":"_Total","warnung_ueber":500,"kritisch_ueber":3000}`,
			"Mails in allen internen Zustell-Warteschlangen", 60},
		{"Exchange: Warteschlangen extern", "leistungsindikator",
			`{"objekt":"MSExchangeTransport Queues","indikator":"External Aggregate Delivery Queue Length (All External Queues)","instanz":"_Total","warnung_ueber":500,"kritisch_ueber":3000}`,
			"Mails in allen Zustell-Warteschlangen nach außen", 60},
		{"Exchange: Wiederholung intern", "leistungsindikator",
			`{"objekt":"MSExchangeTransport Queues","indikator":"Internal Retry Remote Delivery Queue Length","instanz":"_Total","warnung_ueber":50,"kritisch_ueber":100}`,
			"Mails an andere Exchange-Server, die erneut versucht werden", 60},
		{"Exchange: Wiederholung extern", "leistungsindikator",
			`{"objekt":"MSExchangeTransport Queues","indikator":"External Retry Remote Delivery Queue Length","instanz":"_Total","warnung_ueber":50,"kritisch_ueber":100}`,
			"Mails nach außen, die erneut versucht werden", 60},
		{"Exchange: Warteschlange unerreichbar", "leistungsindikator",
			`{"objekt":"MSExchangeTransport Queues","indikator":"Unreachable Queue Length","instanz":"_Total","warnung_ueber":50,"kritisch_ueber":100}`,
			"Mails ohne erreichbares Ziel", 60},
		{"Exchange: Warteschlange Poison", "leistungsindikator",
			`{"objekt":"MSExchangeTransport Queues","indikator":"Poison Queue Length","instanz":"_Total","warnung_ueber":0,"kritisch_ueber":4}`,
			"soll immer 0 sein; ab 5 kritisch", 60},
		{"Exchange: DAG Kopier-Warteschlange", "leistungsindikator",
			`{"objekt":"MSExchange Replication","indikator":"CopyQueueLength","instanz":"*","zusammenfassung":"maximum","warnung_ueber":10,"kritisch_ueber":50}`,
			"höchste Zahl noch nicht kopierter Logdateien einer passiven Kopie (ohne Datenbanknamen)", 60},
		{"Exchange: DAG Wiedergabe-Warteschlange", "leistungsindikator",
			`{"objekt":"MSExchange Replication","indikator":"ReplayQueueLength","instanz":"*","zusammenfassung":"maximum","warnung_ueber":100,"kritisch_ueber":500}`,
			"höchste Zahl noch nicht eingespielter Logdateien; bei verzögerten Kopien Schwellen anheben", 60},
		{"Exchange: OWA", "http", `{"url":"https://{adresse}/owa/healthcheck.htm","erwarte_status":[200]}`, "Outlook im Web laut Managed Availability gesund", 300},
		{"Exchange: ECP", "http", `{"url":"https://{adresse}/ecp/healthcheck.htm","erwarte_status":[200]}`, "Exchange Admin Center", 300},
		{"Exchange: EWS", "http", `{"url":"https://{adresse}/EWS/healthcheck.htm","erwarte_status":[200]}`, "Exchange-Webdienste", 300},
		{"Exchange: ActiveSync", "http", `{"url":"https://{adresse}/Microsoft-Server-ActiveSync/healthcheck.htm","erwarte_status":[200]}`, "Mobilgeräte", 300},
		{"Exchange: MAPI über HTTP", "http", `{"url":"https://{adresse}/mapi/healthcheck.htm","erwarte_status":[200]}`, "Outlook", 300},
		{"Exchange: Autodiscover", "http", `{"url":"https://{adresse}/Autodiscover/healthcheck.htm","erwarte_status":[200]}`, "automatische Einrichtung", 300},
		{"Exchange: SMTP", "tcp_banner", `{"host":"{adresse}","port":25,"enthaelt":"220"}`, "Port 25 meldet sich mit 220", 300},
		{"Exchange: Zertifikat", "tls", `{"host":"{adresse}","port":443}`, "Warnung 21 Tage, kritisch 7 Tage vor Ablauf", 3600},
	}),
	// 0.46.0: Domänencontroller. Dienste laut Microsoft (AD DS), Replikation
	// und LDAP über das Objekt DirectoryServices (Instanz NTDS, ab 2012 R2).
	newSet("satz-dc", "Domänencontroller", "Active Directory: Dienste, Replikation, LDAP, DNS, Kerberos, Zeit, LDAPS-Zertifikat. "+
		"Am Agent freigeben: "+`openwacht-agent sensoren -arten "dienst,leistungsindikator" -indikatoren DirectoryServices`, []satzEintrag{
		{"DC: Dienst Active Directory", "dienst", `{"name":"NTDS"}`, "Active Directory Domain Services", 60},
		{"DC: Dienst Netlogon", "dienst", `{"name":"Netlogon"}`, "Anmeldung, DC-Locator", 60},
		{"DC: Dienst Kerberos (KDC)", "dienst", `{"name":"kdc"}`, "Kerberos-Schlüsselverteilung", 60},
		{"DC: Dienst DNS-Server", "dienst", `{"name":"DNS"}`, "nur, wenn der DC auch DNS-Server ist", 60},
		{"DC: Dienst DFS-Replikation", "dienst", `{"name":"DFSR"}`, "SYSVOL-Replikation", 60},
		{"DC: Dienst Zeit", "dienst", `{"name":"W32Time"}`, "Windows-Zeitdienst", 60},
		{"DC: Dienst Standortübergreifend", "dienst", `{"name":"IsmServ"}`, "Intersite Messaging", 60},
		{"DC: Dienst AD-Webdienste", "dienst", `{"name":"ADWS"}`, "für PowerShell und Verwaltungskonsolen", 60},
		{"DC: Replikation ausstehend", "leistungsindikator",
			`{"objekt":"DirectoryServices","indikator":"DRA Pending Replication Synchronizations","instanz":"NTDS","warnung_ueber":10,"kritisch_ueber":50}`,
			"wartende Replikationen; dauerhaft hoch heißt Rückstau", 60},
		{"DC: LDAP-Sitzungen", "leistungsindikator",
			`{"objekt":"DirectoryServices","indikator":"LDAP Client Sessions","instanz":"NTDS"}`, "verbundene LDAP-Clients (nur Anzeige)", 60},
		{"DC: LDAP", "tcp", `{"host":"{adresse}","port":389}`, "Port 389 offen", 300},
		{"DC: LDAPS-Zertifikat", "tls", `{"host":"{adresse}","port":636}`, "LDAPS: Warnung 21 Tage, kritisch 7 Tage vor Ablauf", 3600},
		{"DC: Kerberos", "tcp", `{"host":"{adresse}","port":88}`, "Port 88 offen", 300},
		{"DC: DNS", "tcp", `{"host":"{adresse}","port":53}`, "Port 53 offen (nur DCs mit DNS)", 300},
		{"DC: Zeit (NTP)", "ntp", `{"host":"{adresse}"}`, "Zeitabweichung des DC", 300},
	}),
	// 0.46.0: SQL Server, Standardinstanz (MSSQLSERVER). Für benannte
	// Instanzen heißen Dienste und Objekte anders (MSSQL$NAME,
	// MSSQL$NAME:General Statistics): als eigenen Satz kopieren und anpassen.
	newSet("satz-sql", "SQL Server", "Microsoft SQL Server, Standardinstanz: Dienste, blockierte Prozesse, Deadlocks, Transaktionsprotokoll, "+
		"Speicher. Benannte Instanz: als eigenen Satz kopieren, MSSQL$NAME bzw. SQLAgent$NAME und Objekte MSSQL$NAME:… eintragen. Am Agent freigeben: "+
		`openwacht-agent sensoren -arten "dienst,leistungsindikator" -indikatoren "SQLServer:General Statistics,SQLServer:Locks,SQLServer:Databases,SQLServer:Memory Manager,SQLServer:Buffer Manager"`,
		[]satzEintrag{
			{"SQL: Dienst Datenbankmodul", "dienst", `{"name":"MSSQLSERVER"}`, "SQL Server (Standardinstanz)", 60},
			{"SQL: Dienst Agent", "dienst", `{"name":"SQLSERVERAGENT"}`, "Aufträge, Sicherungen (nicht in Express)", 60},
			{"SQL: Blockierte Prozesse", "leistungsindikator",
				`{"objekt":"SQLServer:General Statistics","indikator":"Processes blocked","warnung_ueber":5,"kritisch_ueber":20}`,
				"derzeit blockierte Prozesse", 60},
			{"SQL: Verbindungen", "leistungsindikator", `{"objekt":"SQLServer:General Statistics","indikator":"User Connections"}`,
				"verbundene Benutzer (nur Anzeige)", 60},
			{"SQL: Deadlocks", "leistungsindikator",
				`{"objekt":"SQLServer:Locks","indikator":"Number of Deadlocks/sec","instanz":"_Total","warnung_ueber":0.1,"kritisch_ueber":1}`,
				"Deadlocks je Sekunde", 60},
			{"SQL: Transaktionsprotokoll", "leistungsindikator",
				`{"objekt":"SQLServer:Databases","indikator":"Percent Log Used","instanz":"*","zusammenfassung":"maximum","warnung_ueber":80,"kritisch_ueber":95}`,
				"vollstes Protokoll aller Datenbanken in Prozent (ohne Datenbanknamen)", 60},
			{"SQL: Speicher wartet", "leistungsindikator",
				`{"objekt":"SQLServer:Memory Manager","indikator":"Memory Grants Pending","warnung_ueber":0,"kritisch_ueber":5}`,
				"Abfragen, die auf Arbeitsspeicher warten", 60},
			{"SQL: Seitenlebensdauer", "leistungsindikator",
				`{"objekt":"SQLServer:Buffer Manager","indikator":"Page life expectancy","warnung_unter":300}`,
				"Sekunden, die eine Seite im Puffer bleibt; dauerhaft niedrig heißt zu wenig RAM", 60},
			{"SQL: Port 1433", "tcp", `{"host":"{adresse}","port":1433}`, "Standardport der Standardinstanz", 300},
		}),
	newSet("satz-druck", "Druckserver", "Windows-Druckserver: Druckwarteschlange, Aufträge und Fehler aller Warteschlangen zusammengefasst, "+
		"ohne Drucker-, Benutzer- oder Dokumentnamen. Am Agent freigeben: "+
		`openwacht-agent sensoren -arten "dienst,leistungsindikator" -indikatoren "Print Queue"`,
		[]satzEintrag{
			{"Druck: Dienst Druckwarteschlange", "dienst", `{"name":"Spooler"}`, "Windows-Dienst Spooler läuft", 60},
			{"Druck: Aufträge (vollste Warteschlange)", "leistungsindikator",
				`{"objekt":"Print Queue","indikator":"Jobs","instanz":"*","zusammenfassung":"maximum","warnung_ueber":25,"kritisch_ueber":100}`,
				"Aufträge in der vollsten Warteschlange; viele heißt meist ein hängender Drucker", 60},
			{"Druck: Aufträge gesamt", "leistungsindikator", `{"objekt":"Print Queue","indikator":"Jobs","instanz":"*","zusammenfassung":"summe"}`,
				"Aufträge in allen Warteschlangen (nur Anzeige)", 60},
			{"Druck: Warteschlangen", "leistungsindikator", `{"objekt":"Print Queue","indikator":"Jobs","instanz":"*","zusammenfassung":"anzahl","kritisch_unter":1}`,
				"Zahl der Warteschlangen; kritisch bei 0", 300},
			{"Druck: Auftragsfehler", "leistungsindikator", `{"objekt":"Print Queue","indikator":"Job Errors","instanz":"*","zusammenfassung":"summe"}`,
				"Fehler seit Start des Dienstes, alle Warteschlangen (nur Anzeige)", 300},
			{"Druck: Drucker nicht bereit", "leistungsindikator",
				`{"objekt":"Print Queue","indikator":"Not Ready Errors","instanz":"*","zusammenfassung":"summe"}`,
				"Meldungen „nicht bereit“ seit Start des Dienstes (nur Anzeige)", 300},
			{"Druck: SMB (Port 445)", "tcp", `{"host":"{adresse}","port":445}`, "Freigaben der Drucker erreichbar", 300},
		}),
	newSet("satz-hyperv", "Hyper-V-Host", "Hyper-V-Host: Verwaltungsdienste, VMs in kritischem Zustand, Last des Hypervisors, freier Speicher. "+
		"Einzelne VMs: Vorlage „Hyper-V-VM läuft“. Am Agent freigeben: "+
		`openwacht-agent sensoren -arten "dienst,leistungsindikator" -indikatoren "Hyper-V Virtual Machine Health Summary,Hyper-V Hypervisor Logical Processor,Memory"`,
		[]satzEintrag{
			{"Hyper-V: Dienst VM-Verwaltung", "dienst", `{"name":"vmms"}`, "Hyper-V-Verwaltung für virtuelle Computer", 60},
			{"Hyper-V: Dienst Host Compute", "dienst", `{"name":"vmcompute"}`, "Hyper-V Host Compute Service (ab Server 2016)", 60},
			{"Hyper-V: VMs kritisch", "leistungsindikator",
				`{"objekt":"Hyper-V Virtual Machine Health Summary","indikator":"Health Critical","kritisch_ueber":0}`,
				"VMs in kritischem Zustand (z. B. Platte voll); kritisch ab 1", 60},
			{"Hyper-V: VMs in Ordnung", "leistungsindikator",
				`{"objekt":"Hyper-V Virtual Machine Health Summary","indikator":"Health Ok"}`, "VMs ohne Probleme (nur Anzeige)", 300},
			{"Hyper-V: Hypervisor-CPU", "leistungsindikator",
				`{"objekt":"Hyper-V Hypervisor Logical Processor","indikator":"% Total Run Time","instanz":"_Total","warnung_ueber":80,"kritisch_ueber":95}`,
				"Auslastung aller logischen Prozessoren in Prozent (auch durch VMs)", 60},
			{"Hyper-V: Freier Speicher", "leistungsindikator",
				`{"objekt":"Memory","indikator":"Available MBytes","warnung_unter":4096,"kritisch_unter":1024}`,
				"freier Arbeitsspeicher des Hosts in MB; Schwellen an die Größe anpassen", 60},
		}),
	newSet("satz-citrix-vda", "Citrix Worker (VDA, Agent)", "Citrix Virtual Apps and Desktops, VDA 2402 LTSR und 2507 LTSR: Dienste, ICA, Sitzungen, "+
		"Latenz ohne Benutzernamen, Neustart verpasst (Laufzeit über 26 Stunden). Ob der VDA am Controller registriert ist, "+
		"zeigt nur indirekt der Desktop Service. Am Agent freigeben: "+
		`openwacht-agent sensoren -arten "dienst,leistungsindikator" -indikatoren "Terminal Services,ICA Session,System"`,
		[]satzEintrag{
			{"Citrix VDA: Desktop Service", "dienst", `{"name":"BrokerAgent"}`, "Citrix Desktop Service, meldet den VDA am Controller an", 60},
			// Dienstnamen statt Anzeigenamen: Diese sind übersetzt („Citrix Desktopdienst“),
			// und einen „Citrix ICA Service“ gibt es auf VDA 2402/2507 nicht (an einem VDA abgelesen).
			{"Citrix VDA: Group Policy Engine", "dienst", `{"name":"CitrixCseEngine"}`, "Citrix-Richtlinien", 60},
			{"Citrix VDA: Remotedesktopdienste", "dienst", `{"name":"TermService"}`, "Remotedesktopdienste (Multi-Session-VDA)", 60},
			{"Citrix VDA: Sitzungen aktiv", "leistungsindikator", `{"objekt":"Terminal Services","indikator":"Active Sessions"}`,
				"aktive Sitzungen (nur Anzeige, ohne Namen)", 60},
			{"Citrix VDA: Latenz (höchste)", "leistungsindikator",
				`{"objekt":"ICA Session","indikator":"Latency - Session Average","instanz":"*","zusammenfassung":"maximum","warnung_ueber":200,"kritisch_ueber":500}`,
				"höchste mittlere Latenz einer Sitzung in ms; Sitzungsnamen werden nicht gemeldet", 60},
			// Worker starten meist nächtlich neu; hängt der Neustart, merkt man es
			// sonst erst an den Benutzern (24.11.2026).
			{"Citrix VDA: Neustart verpasst", "leistungsindikator",
				`{"objekt":"System","indikator":"System Up Time","kritisch_ueber":93600}`,
				"Laufzeit in Sekunden; Fehler über 26 Stunden (93 600 s), an den Neustartplan anpassen", 300},
			{"Citrix VDA: Ping", "ping", `{"host":"{adresse}","anzahl":5,"verlust_warnung":20,"verlust_kritisch":60}`,
				"erreichbar, Paketverlust", 60},
			{"Citrix VDA: ICA (Port 1494)", "tcp", `{"host":"{adresse}","port":1494}`, "ICA ohne Sitzungszuverlässigkeit", 300},
			{"Citrix VDA: CGP (Port 2598)", "tcp", `{"host":"{adresse}","port":2598}`, "Sitzungszuverlässigkeit (Standard)", 300},
		}),
	// Worker ohne Agent (1.0.1, Wunsch eines Citrix-Teams): nur SNMP und
	// Sensoren der Zentrale. Passt zu Workern aus PVS/MCS, weil die
	// SNMP-Einstellung einmal im Master-Image liegt und keine Identität braucht.
	newSet("satz-citrix-vda-snmp", "Citrix Worker (VDA, SNMP)", "Citrix Virtual Apps and Desktops, VDA 2402 LTSR und 2507 LTSR, ohne Agent: "+
		"CPU, Arbeitsspeicher, Platten und erkannte Neustarts liest die SNMP-Abfrage des Geräts selbst (am Gerät „SNMP einrichten“); "+
		"dazu Neustart verpasst über die Laufzeit des Systems, Ping, ICA und Sitzungszuverlässigkeit. Am Worker bzw. im "+
		"Master-Image: Windows-Feature „SNMP-Dienst“, Community nur lesen, nur die Zentrale als Host zulassen (Windows kann nur v1/v2c).",
		[]satzEintrag{
			// hrSystemUptime statt sysUpTime: sysUpTime springt schon beim Neustart des SNMP-Dienstes zurück.
			{"Citrix VDA: Neustart verpasst (SNMP)", "snmp_oid", `{"oid":"1.3.6.1.2.1.25.1.1.0","kritisch_ueber":9360000}`,
				"Laufzeit des Systems, angezeigt in Stunden, Minuten und Sekunden; die Schwelle steht in Hundertstelsekunden: " +
					"Fehler über 26 Stunden (9 360 000), an den Neustartplan anpassen", 300},
			{"Citrix VDA: Ping", "ping", `{"host":"{adresse}","anzahl":5,"verlust_warnung":20,"verlust_kritisch":60}`,
				"erreichbar, Paketverlust", 60},
			{"Citrix VDA: ICA (Port 1494)", "tcp", `{"host":"{adresse}","port":1494}`, "ICA ohne Sitzungszuverlässigkeit", 300},
			{"Citrix VDA: CGP (Port 2598)", "tcp", `{"host":"{adresse}","port":2598}`, "Sitzungszuverlässigkeit (Standard)", 300},
		}),
	newSet("satz-citrix-sf", "Citrix StoreFront", "StoreFront 2402 LTSR und 2507 LTSR: Dienste, IIS, Store-Erkennung über HTTPS, Zertifikat. "+
		"Store heißt hier „Store“; sonst Pfad anpassen. Am Agent freigeben: openwacht-agent sensoren -arten dienst",
		[]satzEintrag{
			{"StoreFront: Credential Wallet", "dienst", `{"name":"CitrixCredentialWallet"}`, "Citrix Credential Wallet", 60},
			{"StoreFront: Default Domain Services", "dienst", `{"name":"CitrixDefaultDomainService"}`, "Anmeldung und Kennwortänderung", 60},
			{"StoreFront: Peer Resolution", "dienst", `{"name":"Citrix Peer Resolution Service"}`, "Anzeigename; Abhängigkeit vieler Dienste", 60},
			{"StoreFront: Subscriptions Store", "dienst", `{"name":"CitrixSubscriptionsStore"}`, "Favoriten der Benutzer", 60},
			{"StoreFront: Configuration Replication", "dienst", `{"name":"CitrixConfigurationReplication"}`, "Abgleich in der Servergruppe", 60},
			{"StoreFront: IIS", "dienst", `{"name":"W3SVC"}`, "WWW-Publishingdienst", 60},
			{"StoreFront: Net.Tcp Port Sharing", "dienst", `{"name":"NetTcpPortSharing"}`, "Voraussetzung für Credential Wallet und Peer Resolution", 60},
			{"StoreFront: Store erreichbar", "http", `{"url":"https://{adresse}/Citrix/Store/discovery"}`,
				"Erkennungsdienst des Stores; Adresse des Geräts muss zum Zertifikat passen", 300},
			{"StoreFront: Zertifikat", "tls", `{"host":"{adresse}","port":443,"warnung_tage":30,"kritisch_tage":14}`,
				"Warnung 30 Tage, kritisch 14 Tage vor Ablauf", 3600},
		}),
	newSet("satz-citrix-ddc", "Citrix Delivery Controller", "Delivery Controller und Lizenzserver, 2402 LTSR und 2507 LTSR: "+
		"Dienste, Ports der Anmeldung der VDAs und der Lizenzen. Lizenzserver auf eigenem Server: Lizenz-Sensoren dort anwenden. "+
		"Am Agent freigeben: openwacht-agent sensoren -arten dienst",
		[]satzEintrag{
			{"Citrix DDC: Broker Service", "dienst", `{"name":"CitrixBrokerService"}`, "vermittelt Sitzungen, nimmt die Anmeldung der VDAs an", 60},
			{"Citrix DDC: Configuration Service", "dienst", `{"name":"Citrix Configuration Service"}`, "Anzeigename", 60},
			{"Citrix DDC: Host Service", "dienst", `{"name":"Citrix Host Service"}`, "Anzeigename; Verbindung zum Hypervisor", 60},
			{"Citrix DDC: Machine Creation Service", "dienst", `{"name":"Citrix Machine Creation Service"}`, "Anzeigename; MCS", 60},
			{"Citrix DDC: Monitor Service", "dienst", `{"name":"Citrix Monitor Service"}`, "Anzeigename; Daten für Director und OData", 60},
			{"Citrix DDC: Delegated Administration", "dienst", `{"name":"Citrix Delegated Administration Service"}`, "Anzeigename; Rechte in Studio", 60},
			{"Citrix DDC: AD Identity Service", "dienst", `{"name":"Citrix AD Identity Service"}`, "Anzeigename; Computerkonten", 60},
			{"Citrix DDC: Broker (Port 80)", "tcp", `{"host":"{adresse}","port":80}`, "Anmeldung der VDAs und XML-Dienst", 300},
			{"Citrix Lizenz: Dienst", "dienst", `{"name":"Citrix Licensing"}`, "Anzeigename; Lizenzserver", 60},
			{"Citrix Lizenz: Port 27000", "tcp", `{"host":"{adresse}","port":27000}`, "License Server Manager", 300},
			{"Citrix Lizenz: Port 7279", "tcp", `{"host":"{adresse}","port":7279}`, "Citrix-Vendor-Daemon (Vergabe der Lizenzen)", 300},
			{"Citrix Lizenz: Web Services (Port 8083)", "tcp", `{"host":"{adresse}","port":8083}`, "Licensing Manager, Studio und Director", 300},
		}),
	// 0.99.2: Citrix Cloud Connector (Citrix DaaS) und Provisioning Services.
	// Dienstnamen an einer Farm abgelesen (24.11.2026), nicht aus der Doku.
	// Dienste, die dort gestoppt waren (Secure Private Access, BOOTP) oder nur
	// mit einer Zusatzfunktion laufen (WEM, ITSM, Metrics), fehlen absichtlich.
	newSet("satz-citrix-cc", "Citrix Cloud Connector", "Cloud Connector für Citrix DaaS: Dienste der Verbindung zu Citrix Cloud, "+
		"Broker-Proxy, Local Host Cache (High Availability), Anmeldung der VDAs auf Port 80. Am Agent freigeben: openwacht-agent sensoren -arten dienst",
		[]satzEintrag{
			{"Cloud Connector: Agent System", "dienst", `{"name":"CitrixWorkspaceCloudAgentSystem"}`, "Grunddienst des Connectors", 60},
			{"Cloud Connector: WatchDog", "dienst", `{"name":"CitrixWorkspaceCloudAgentWatchDog"}`, "überwacht und aktualisiert den Connector", 60},
			{"Cloud Connector: Agent Discovery", "dienst", `{"name":"CitrixWorkspaceCloudAgentDiscovery"}`, "Registrierung bei Citrix Cloud", 60},
			{"Cloud Connector: AD Provider", "dienst", `{"name":"CitrixWorkspaceCloudADProvider"}`, "Zugriff von Citrix Cloud auf das AD", 60},
			{"Cloud Connector: Credential Provider", "dienst", `{"name":"CitrixWorkspaceCloudCredentialProvider"}`, "Anmeldedaten", 60},
			{"Cloud Connector: WebRelay", "dienst", `{"name":"CitrixWorkspaceCloudWebRelayProvider"}`, "Weiterleitung von HTTP-Anfragen aus der Cloud", 60},
			{"Cloud Connector: Message Broker", "dienst", `{"name":"CitrixCloudServicesMessageBroker"}`, "Nachrichten zwischen Cloud und Connector", 60},
			{"Cloud Connector: Remote Broker Provider", "dienst", `{"name":"XaXdCloudProxy"}`, "nimmt die Anmeldung der VDAs an und leitet an den Cloud-Broker weiter", 60},
			{"Cloud Connector: Brokerdienst (STA)", "dienst", `{"name":"CitrixStaService"}`, "Secure Ticket Authority", 60},
			{"Cloud Connector: Config Synchronizer", "dienst", `{"name":"CitrixConfigSyncService"}`, "Abgleich für den Local Host Cache", 60},
			{"Cloud Connector: High Availability", "dienst", `{"name":"CitrixHighAvailabilityService"}`, "Local Host Cache bei Ausfall der Cloud", 60},
			{"Cloud Connector: Remote HCL", "dienst", `{"name":"RemoteHCLServer"}`, "Verbindung zu den Hypervisoren", 60},
			{"Cloud Connector: Cloud Gateway", "dienst", `{"name":"Citrix NetScaler Cloud Gateway"}`, "Gateway-Dienst", 60},
			{"Cloud Connector: Monitor", "dienst", `{"name":"CitrixMonitorService"}`, "Daten für Monitor/Director", 60},
			{"Cloud Connector: VDA-Anmeldung (Port 80)", "tcp", `{"host":"{adresse}","port":80}`, "VDAs melden sich hier an", 300},
		}),
	newSet("satz-citrix-pvs", "Citrix Provisioning", "Citrix Provisioning (PVS): Streaming, SOAP, API, TFTP und PXE. BOOTP ist absichtlich nicht dabei "+
		"(meist aus, wenn DHCP bootet). Am Agent freigeben: openwacht-agent sensoren -arten dienst",
		[]satzEintrag{
			{"PVS: Stream Service", "dienst", `{"name":"StreamService"}`, "liefert die vDisks an die Ziele", 60},
			{"PVS: SOAP Server", "dienst", `{"name":"soapserver"}`, "Verwaltung, Konsole und Abgleich", 60},
			{"PVS: API Service", "dienst", `{"name":"PvsApi"}`, "Programmierschnittstelle", 60},
			{"PVS: TFTP", "dienst", `{"name":"BNTFTP"}`, "Bootdatei für die Ziele", 60},
			{"PVS: PXE", "dienst", `{"name":"BNPXE"}`, "Netzwerkstart der Ziele", 60},
			{"PVS: Two-Stage Boot", "dienst", `{"name":"PVSTSB"}`, "Start über Boot Device Manager", 60},
			{"PVS: SOAP (Port 54321)", "tcp", `{"host":"{adresse}","port":54321}`, "SOAP-Schnittstelle der Konsole", 300},
		}),
	newSet("satz-netscaler", "NetScaler", "NetScaler (ADC) 14.1 und 13.1 über SNMPv3: CPU, Speicher, HA, virtuelle Server, Dienste, "+
		"kürzeste Restlaufzeit aller Zertifikate. Werte über Tabellenspalten, ohne Namen. Braucht eine SNMP-Abfrage am Gerät.",
		[]satzEintrag{
			{"NetScaler: CPU", "snmp_oid", `{"oid":"1.3.6.1.4.1.5951.4.1.1.41.1.0","warnung_ueber":80,"kritisch_ueber":95}`,
				"resCpuUsage in Prozent", 60},
			{"NetScaler: Speicher", "snmp_oid", `{"oid":"1.3.6.1.4.1.5951.4.1.1.41.2.0","warnung_ueber":80,"kritisch_ueber":90}`,
				"resMemUsage in Prozent", 60},
			{"NetScaler: HA-Zustand", "snmp_oid", `{"oid":"1.3.6.1.4.1.5951.4.1.1.23.24.0","gleich":"3"}`,
				"haCurState 3 = UP; nur bei HA-Paar, sonst löschen", 60},
			{"NetScaler: Virtuelle Server down", "snmp_oid",
				`{"oid":"1.3.6.1.4.1.5951.4.1.3.1.1.5","zusammenfassung":"anzahl_gleich","vergleichswert":1,"kritisch_ueber":0}`,
				"vsvrState 1 = DOWN; abgeschaltete (OUT OF SERVICE) zählen nicht", 60},
			{"NetScaler: Dienste down", "snmp_oid",
				`{"oid":"1.3.6.1.4.1.5951.4.1.3.1.1.37","zusammenfassung":"summe","warnung_ueber":0}`,
				"vsvrCurServicesDown, Summe über alle virtuellen Server", 60},
			{"NetScaler: Zertifikate", "snmp_oid",
				`{"oid":"1.3.6.1.4.1.5951.4.1.1.56.1.1.5","zusammenfassung":"minimum","warnung_unter":30,"kritisch_unter":14}`,
				"sslDaysToExpire: Tage bis zum Ablauf des nächsten Zertifikats; Warnung 30, kritisch 14", 3600},
			{"NetScaler: Zahl der Zertifikate", "snmp_oid",
				`{"oid":"1.3.6.1.4.1.5951.4.1.1.56.1.1.5","zusammenfassung":"anzahl"}`, "installierte Zertifikate (nur Anzeige)", 3600},
			{"NetScaler: Verwaltung (HTTPS)", "tls", `{"host":"{adresse}","port":443,"warnung_tage":30,"kritisch_tage":14}`,
				"Zertifikat der Verwaltungsadresse", 3600},
		}),
	// 1.0.8: LANCOM-Switche der Serie GS-3000 (gemessen an einem GS-3628XUP mit LCOS SX 4.30). Temperatur, Lüfter und CPU
	// liefert diese Firmware als Text, deshalb „Zahl aus Text“. 1.0.16: Lüfter erst nach dem ersten Anlauf.
	newSet("satz-lancom-3000", "LANCOM 3000", "LANCOM-Switche der Serie GS-3000 mit LCOS SX 4.x über SNMPv3: Temperaturen, Lüfter, CPU, PoE, LLDP-Nachbarn und Firmware. "+
		"Die Schwellen der Temperaturen sind eine Vorbelegung; an die eigenen Geräte anpassen. Braucht eine SNMP-Abfrage am Gerät.",
		lancomSX4()),
	// 1.0.16: dieselben Sensoren je Modell, mit Modell-Filter: Auf eine Gruppe mit gemischten
	// Modellen angewandt, legt jeder Satz nur an seinen Geräten an.
	// 1.0.16: an je einem Gerät ausgelesen (30.11.2026, LCOS SX 4.30 bzw. 5.20).
	// Geräte desselben Modells unterscheiden sich: Der GS-3510XP hat mal einen
	// Lüfter, mal keinen, mal einen Temperaturfühler weniger. Deshalb überall
	// dieselben Sensoren, tolerant: Lüfter erst nach dem ersten Anlauf,
	// Temperatur 3 „fehlt: OK“.
	newSetModelle("satz-lancom-gs3510xp", "LANCOM GS-3510XP", lancomModellNotiz("GS-3510XP", "LCOS SX 4.x; an diesem Modell gemessen")+
		" Geräte ohne Lüfter oder ohne dritten Temperaturfühler bleiben ohne Alarm.", []string{"GS-3510XP"}, lancomSX4()),
	newSetModelle("satz-lancom-gs3628xup", "LANCOM GS-3628XUP", lancomModellNotiz("GS-3628XUP", "LCOS SX 4.x; an diesem Modell gemessen"),
		[]string{"GS-3628XUP"}, lancomSX4()),
	newSetModelle("satz-lancom-gs3652xp", "LANCOM GS-3652XP", lancomModellNotiz("GS-3652XP", "LCOS SX 4.x; an diesem Modell gemessen"),
		[]string{"GS-3652XP"}, lancomSX4()),
	newSetModelle("satz-lancom-gs4530xp", "LANCOM GS-4530XP", lancomModellNotiz("GS-4530XP", "LCOS SX 5.x; an diesem Modell gemessen")+
		" Mit PoE (zwei Versorgungseinheiten); Temperaturen, Lüfter und Netzteile je Einheit eines Stacks.", []string{"GS-4530XP"},
		append(lancomSX5(), lancomPoESX5()...)),
	newSetModelle("satz-lancom-xs6128qf", "LANCOM XS-6128QF", lancomModellNotiz("XS-6128QF", "LCOS SX 5.x, LCOS-SX-GENERAL-MIB wie am GS-4530XP; am XS-6128QF noch nicht ausgelesen"),
		[]string{"XS-6128QF"}, lancomSX5()),
	// 1.0.13: Aruba-Switche mit ArubaOS-Switch (früher ProCurve): 2530, 2930 und das
	// Chassis 5400R. OIDs aus HP-ICF-CHASSIS, NETSWITCH-, STATISTICS- und POWERSUPPLY-MIB
	// (Stand 28.11.2026). 1.0.16: an einer 2530-48G-PoEP (YA.16.06) und einem 5406zl
	// (K.15.12) gemessen; 2930 und 5400R noch nicht.
	newSet("satz-aruba-2530", "Aruba 2530", "Aruba-Switche der Serie 2530 mit ArubaOS-Switch über SNMP: CPU, Speicher, "+
		"Zustand von Lüfter und Netzteil, PoE, LLDP-Nachbarn und Firmware. Die 2530 hat keinen Temperaturfühler. "+
		"Braucht eine SNMP-Abfrage am Gerät. An einer 2530-48G-PoEP (YA.16.06) gemessen.",
		arubaGemeinsam()),
	newSet("satz-aruba-2930", "Aruba 2930", "Aruba-Switche der Serie 2930F/2930M mit ArubaOS-Switch über SNMP: CPU, Speicher, "+
		"Temperatur, Zustand von Lüftern und Netzteilen, PoE, LLDP-Nachbarn und Firmware; auch als Stack. "+
		"Braucht eine SNMP-Abfrage am Gerät. OIDs nach Doku, am Gerät prüfen.",
		append(arubaGemeinsam(), arubaTemperatur())),
	newSet("satz-aruba-5400r", "Aruba 5400R", "Aruba-Chassis 5406R/5412R zl2 mit ArubaOS-Switch über SNMP: CPU, Speicher, "+
		"Temperatur, Netzteile, Lüfter, PoE aller Karten, LLDP-Nachbarn und Firmware. Das Portbild zeigt jede Karte (Slot A bis F) als eigene Zeile. "+
		"Braucht eine SNMP-Abfrage am Gerät. Alle OIDs an einem HP 5406zl (K.15) gemessen; am 5400R noch nicht.",
		aruba5400()),
	// 1.0.16: HP ProCurve 5406zl/5412zl (Vorgänger des 5400R), an einem 5406zl mit
	// K.15.12 ausgelesen (30.11.2026): dieselben OIDs wie der 5400R.
	newSetModelle("satz-hp-5400zl", "HP 5400zl", "Nur für HP-Chassis 5406zl und 5412zl (ProCurve, Firmware K.15): legt Sensoren nur an Geräten an, "+
		"deren Systembeschreibung „5406zl“ oder „5412zl“ enthält. CPU, Speicher, Temperatur, Netzteile, Lüfter, PoE aller Karten, "+
		"LLDP-Nachbarn und Firmware. An einem 5406zl mit K.15.12 gemessen. Braucht eine SNMP-Abfrage am Gerät.",
		[]string{"5406zl", "5412zl"}, aruba5400()),
}

// aruba5400: Chassis 5400R und 5400zl (gemessen am 5406zl, K.15.12).
func aruba5400() []satzEintrag {
	return append(arubaGemeinsam(), arubaTemperatur(),
		satzEintrag{"Aruba: Netzteile mit Strom", "snmp_oid",
			`{"oid":"1.3.6.1.4.1.11.2.14.11.5.1.55.1.1.1.2","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_unter":2}`,
			"hpicfPsState 3 = psPowered; kritisch, wenn weniger als zwei Netzteile Strom liefern. " +
				"Die Schwelle auf die Zahl der eingebauten Netzteile setzen", 300},
		satzEintrag{"Aruba: Netzteil ausgefallen", "snmp_oid",
			`{"oid":"1.3.6.1.4.1.11.2.14.11.5.1.55.1.1.1.2","zusammenfassung":"anzahl_gleich","vergleichswert":4,"kritisch_ueber":0}`,
			"hpicfPsState 4 = psFailed, gezählt über alle Schächte", 300},
	)
}

// arubaGemeinsam: Sensoren, die alle Aruba-Switche mit ArubaOS-Switch liefern (1.0.13).
func arubaGemeinsam() []satzEintrag {
	return []satzEintrag{
		{"Aruba: CPU", "snmp_oid",
			`{"oid":"1.3.6.1.4.1.11.2.14.11.5.1.9.6.1.0","einheit":"%","warnung_ueber":85,"kritisch_ueber":95}`,
			"hpSwitchCpuStat: Auslastung der CPU in Prozent", 60},
		{"Aruba: Speicher frei", "snmp_oid",
			`{"oid":"1.3.6.1.4.1.11.2.14.11.5.1.1.2.1.1.1.6.1","faktor":0.000001,"einheit":"MB"}`,
			"hpLocalMemFreeBytes: freier Arbeitsspeicher (nur Anzeige); eine Schwelle nach dem üblichen Wert des Geräts setzen", 300},
		{"Aruba: Hardware gestört", "snmp_oid",
			`{"oid":"1.3.6.1.4.1.11.2.14.11.1.2.6.1.4","zusammenfassung":"anzahl_gleich","vergleichswert":2,"kritisch_ueber":0}`,
			"hpicfSensorStatus 2 = bad: Lüfter, Netzteil oder Übertemperatur, gezählt über alle Fühler", 300},
		{"Aruba: Hardware mit Warnung", "snmp_oid",
			`{"oid":"1.3.6.1.4.1.11.2.14.11.1.2.6.1.4","zusammenfassung":"anzahl_gleich","vergleichswert":3,"warnung_ueber":0}`,
			"hpicfSensorStatus 3 = warning", 300},
		{"Aruba: PoE-Leistung", "snmp_oid",
			`{"oid":"1.3.6.1.2.1.105.1.3.1.1.4","zusammenfassung":"summe","einheit":"W"}`,
			"pethMainPseConsumptionPower: abgegebene PoE-Leistung aller Gruppen (Karten, Stack-Mitglieder); nur Anzeige. " +
				"Bei Modellen ohne PoE löschen", 300},
		{"Aruba: PoE-Budget", "snmp_oid",
			`{"oid":"1.3.6.1.2.1.105.1.3.1.1.2","zusammenfassung":"summe","einheit":"W"}`,
			"pethMainPsePower: verfügbare PoE-Leistung aller Gruppen (nur Anzeige)", 3600},
		{"Aruba: PoE-Versorgung gestört", "snmp_oid",
			`{"oid":"1.3.6.1.2.1.105.1.3.1.1.3","zusammenfassung":"anzahl_ungleich","vergleichswert":1,"warnung_ueber":0}`,
			"pethMainPseOperStatus: Gruppen, die nicht „an“ (1) sind", 300},
		{"Aruba: PoE-Ports im Fehler", "snmp_oid",
			`{"oid":"1.3.6.1.2.1.105.1.1.1.6","zusammenfassung":"anzahl_gleich","vergleichswert":4,"warnung_ueber":0}`,
			"pethPsePortDetectionStatus 4 = fault, gezählt über alle Ports", 300},
		{"Aruba: PoE-Ports mit Strom", "snmp_oid",
			`{"oid":"1.3.6.1.2.1.105.1.1.1.6","zusammenfassung":"anzahl_gleich","vergleichswert":3}`,
			"Ports, die gerade ein Gerät versorgen (nur Anzeige)", 300},
		{"Aruba: Firmware", "snmp_oid", `{"oid":"1.3.6.1.4.1.11.2.14.11.5.1.1.3.0","text_zeigen":true}`,
			"hpSwitchOsVersion: zeigt die Version als Text, z. B. WC.16.11.0012 (nur Anzeige)", 3600},
		{"Aruba: LLDP-Nachbarn", "snmp_oid",
			`{"oid":"1.0.8802.1.1.2.1.4.1.1.4","zusammenfassung":"anzahl","warnung_unter":1}`,
			"lldpRemTable: Zahl der Nachbarn, die sich per LLDP melden; Warnung, wenn keiner mehr da ist. " +
				"Die Schwelle auf die übliche Zahl des Geräts setzen, dann fällt ein fehlender Uplink auf", 300},
	}
}

// arubaTemperatur: Temperatur des Gehäuses (2930, 5400R; die 2530 hat keinen Fühler).
// Das Gerät liefert Text wie „29C“, deshalb „Zahl aus Text“; bei einem Stack Mitglied 1.
func arubaTemperatur() satzEintrag {
	return satzEintrag{"Aruba: Temperatur", "snmp_oid",
		`{"oid":"1.3.6.1.4.1.11.2.14.11.1.2.8.1.1.3.0","zahl_aus_text":"erste","einheit":"°C","warnung_ueber":50,"kritisch_ueber":60}`,
		"hpSystemAirCurrentTemp; Vorbelegung, an die eigenen Geräte anpassen", 300}
}

// lancomSX4: Sensoren für LANCOM-Switche mit LCOS SX 4.x (gemessen an einem
// GS-3628XUP mit LCOS SX 4.30).
func lancomSX4() []satzEintrag {
	return []satzEintrag{
		{"LANCOM: Temperatur 1", "snmp_oid",
			`{"oid":"1.3.6.1.4.1.2356.14.1.1.1.22.0","zahl_aus_text":"erste","einheit":"°C","warnung_ueber":80,"kritisch_ueber":90}`,
			"lcsSystemInfoTemperature1; der wärmste Fühler, im Betrieb um 70 °C", 300},
		{"LANCOM: Temperatur 2", "snmp_oid",
			`{"oid":"1.3.6.1.4.1.2356.14.1.1.1.23.0","zahl_aus_text":"erste","einheit":"°C","warnung_ueber":60,"kritisch_ueber":70}`,
			"lcsSystemInfoTemperature2", 300},
		{"LANCOM: Temperatur 3", "snmp_oid",
			`{"oid":"1.3.6.1.4.1.2356.14.1.1.1.34.0","zahl_aus_text":"erste","einheit":"°C","warnung_ueber":60,"kritisch_ueber":70,"fehlt_ok":true}`,
			"lcsSystemInfoTemperature3; fehlt an manchen Geräten (z. B. GS-3510XP), dann OK", 300},
		{"LANCOM: Lüfter", "snmp_oid",
			`{"oid":"1.3.6.1.4.1.2356.14.1.1.1.17.0","zahl_aus_text":"erste","einheit":"RPM","kritisch_unter":300,"erst_nach_anlauf":true,"fehlt_ok":true}`,
			"lcsSystemInfoFanSpeed („1500RPM“); kritisch, wenn der Lüfter lief und steht; Geräte ohne Lüfter melden 0 und bleiben ohne Alarm", 300},
		{"LANCOM: CPU (10 s)", "snmp_oid",
			`{"oid":"1.3.6.1.4.1.2356.14.1.1.1.24.0","zahl_aus_text":"nach","zahl_nach":"10s:","einheit":"%","warnung_ueber":85,"kritisch_ueber":95}`,
			"lcsSystemInfoCPULoad, Mittel über 10 Sekunden", 60},
		{"LANCOM: PoE-Leistung", "snmp_oid", `{"oid":"1.3.6.1.4.1.2356.14.1.1.1.204.0","faktor":0.1,"einheit":"W"}`,
			"abgegebene PoE-Leistung (Wert des Geräts in 0,1 W); nur Anzeige, Schwelle je nach Budget selbst setzen", 300},
		{"LANCOM: PoE-Budget", "snmp_oid", `{"oid":"1.3.6.1.2.1.105.1.3.1.1.2.1","einheit":"W"}`,
			"pethMainPsePower: verfügbare PoE-Leistung (nur Anzeige)", 3600},
		{"LANCOM: PoE-Versorgung", "snmp_oid", `{"oid":"1.3.6.1.2.1.105.1.3.1.1.3.1","gleich":"1"}`,
			"pethMainPseOperStatus 1 = an (2 = aus, 3 = gestört); bei Modellen ohne PoE löschen", 300},
		{"LANCOM: PoE-Ports im Fehler", "snmp_oid",
			`{"oid":"1.3.6.1.2.1.105.1.1.1.6","zusammenfassung":"anzahl_gleich","vergleichswert":4,"warnung_ueber":0}`,
			"pethPsePortDetectionStatus 4 = fault, gezählt über alle Ports", 300},
		{"LANCOM: PoE-Ports mit Strom", "snmp_oid",
			`{"oid":"1.3.6.1.2.1.105.1.1.1.6","zusammenfassung":"anzahl_gleich","vergleichswert":3}`,
			"Ports, die gerade ein Gerät versorgen (nur Anzeige)", 300},
		{"LANCOM: Firmware", "snmp_oid", `{"oid":"1.3.6.1.4.1.2356.14.1.1.1.10.0","text_zeigen":true}`,
			"lcsSystemInfoFirmwareVersion: zeigt die Version als Text (nur Anzeige)", 3600},
		{"LANCOM: LLDP-Nachbarn", "snmp_oid",
			`{"oid":"1.0.8802.1.1.2.1.4.1.1.4","zusammenfassung":"anzahl","warnung_unter":1}`,
			"lldpRemTable: Zahl der Nachbarn, die sich per LLDP melden; Warnung, wenn keiner mehr da ist. " +
				"Die Schwelle auf die übliche Zahl des Geräts setzen, dann fällt ein fehlender Uplink auf", 300},
	}
}

// lancomSX5 (1.0.16): LANCOM-Switche mit LCOS SX 5.x, gemessen an einem
// GS-4530XP (Stack aus zwei Einheiten) mit 5.20. Tabellen der
// LCOS-SX-GENERAL-MIB (2356.100) je Einheit des Stacks: Temperaturen als Zahl,
// Lüfter, Netzteile. Zustände nach MonitoringModuleStatus (1 notpresent,
// 2 operational, 3 failed, 4 powering, 5 nopower …) und dem Zustand der
// Temperaturfühler (1 normal, 2 warning, 3 critical). Fehlende Lüfter oder
// Netzteile haben keine Zeile oder „notpresent“ und bleiben ohne Alarm.
func lancomSX5() []satzEintrag {
	return []satzEintrag{
		{"LANCOM: Temperatur (höchste)", "snmp_oid",
			`{"oid":"1.3.6.1.4.1.2356.100.1.1.1.1.6","zusammenfassung":"maximum","einheit":"°C","warnung_ueber":70,"kritisch_ueber":80}`,
			"lcsMonitoringTempSensorTemperature, höchster Wert aller Fühler aller Einheiten (im Betrieb um 60 °C); Schwellen sind eine Vorbelegung", 300},
		{"LANCOM: Temperaturfühler Warnung", "snmp_oid",
			`{"oid":"1.3.6.1.4.1.2356.100.1.1.1.1.5","zusammenfassung":"anzahl_gleich","vergleichswert":2,"warnung_ueber":0}`,
			"lcsMonitoringTempSensorState 2 = warning, gezählt über alle Fühler (Schwelle des Geräts)", 300},
		{"LANCOM: Temperaturfühler kritisch", "snmp_oid",
			`{"oid":"1.3.6.1.4.1.2356.100.1.1.1.1.5","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_ueber":0}`,
			"lcsMonitoringTempSensorState 3 = critical, gezählt über alle Fühler", 300},
		{"LANCOM: Lüfter ausgefallen", "snmp_oid",
			`{"oid":"1.3.6.1.4.1.2356.100.1.1.3.1.5","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_ueber":0}`,
			"lcsMonitoringFanState 3 = failed; Geräte ohne Lüfter haben keine Zeilen und bleiben bei 0", 300},
		{"LANCOM: Lüfter (langsamster)", "snmp_oid",
			`{"oid":"1.3.6.1.4.1.2356.100.1.1.3.1.6","zusammenfassung":"minimum","einheit":"RPM"}`,
			"lcsMonitoringFanSpeed, niedrigste Drehzahl aller Lüfter (im Betrieb um 5200 RPM; nur Anzeige)", 300},
		{"LANCOM: Netzteil ausgefallen", "snmp_oid",
			`{"oid":"1.3.6.1.4.1.2356.100.1.1.4.1.5","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_ueber":0}`,
			"lcsMonitoringPSUState 3 = failed, gezählt über alle Netzteile; leere Schächte (1 = notpresent) zählen nicht", 300},
		{"LANCOM: Netzteil ohne Strom", "snmp_oid",
			`{"oid":"1.3.6.1.4.1.2356.100.1.1.4.1.5","zusammenfassung":"anzahl_gleich","vergleichswert":5,"warnung_ueber":0}`,
			"lcsMonitoringPSUState 5 = nopower: eingestecktes Netzteil ohne Strom (Kabel, Sicherung)", 300},
		{"LANCOM: Firmware", "snmp_oid", `{"oid":"1.3.6.1.4.1.2356.16.1.1.1.1.13.0","text_zeigen":true}`,
			"Firmware-Version als Text (nur Anzeige)", 3600},
		{"LANCOM: LLDP-Nachbarn", "snmp_oid",
			`{"oid":"1.0.8802.1.1.2.1.4.1.1.4","zusammenfassung":"anzahl","warnung_unter":1}`,
			"lldpRemTable: Zahl der Nachbarn; Schwelle auf die übliche Zahl des Geräts setzen", 300},
	}
}

// lancomPoESX5 (1.0.16): PoE aus der POWER-ETHERNET-MIB über alle
// Versorgungseinheiten (der GS-4530XP hat zwei).
func lancomPoESX5() []satzEintrag {
	return []satzEintrag{
		{"LANCOM: PoE-Leistung", "snmp_oid",
			`{"oid":"1.3.6.1.2.1.105.1.3.1.1.4","zusammenfassung":"summe","einheit":"W"}`,
			"pethMainPseConsumptionPower, Summe aller Versorgungseinheiten; nur Anzeige, Schwelle je nach Budget selbst setzen", 300},
		{"LANCOM: PoE-Budget", "snmp_oid", `{"oid":"1.3.6.1.2.1.105.1.3.1.1.2","zusammenfassung":"summe","einheit":"W"}`,
			"pethMainPsePower, Summe aller Versorgungseinheiten (nur Anzeige)", 3600},
		{"LANCOM: PoE-Versorgung gestört", "snmp_oid",
			`{"oid":"1.3.6.1.2.1.105.1.3.1.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_ueber":0}`,
			"pethMainPseOperStatus 3 = gestört, gezählt über alle Versorgungseinheiten", 300},
		{"LANCOM: PoE-Ports im Fehler", "snmp_oid",
			`{"oid":"1.3.6.1.2.1.105.1.1.1.6","zusammenfassung":"anzahl_gleich","vergleichswert":4,"warnung_ueber":0}`,
			"pethPsePortDetectionStatus 4 = fault, gezählt über alle Ports", 300},
		{"LANCOM: PoE-Ports mit Strom", "snmp_oid",
			`{"oid":"1.3.6.1.2.1.105.1.1.1.6","zusammenfassung":"anzahl_gleich","vergleichswert":3}`,
			"Ports, die gerade ein Gerät versorgen (nur Anzeige)", 300},
	}
}

func lancomModellNotiz(modell, firmware string) string {
	return "Nur für " + modell + " (" + firmware + "): legt Sensoren nur an Geräten an, deren Systembeschreibung oder sysObjectID „" +
		modell + "“ enthält. Passt der Text nicht, „Als eigenen“ kopieren und das Modell anpassen. Braucht eine SNMP-Abfrage am Gerät."
}

func builtinSet(id string) (vorlagenSatz, bool) {
	for _, t := range builtinSets {
		if t.ID == id {
			return t, true
		}
	}
	return vorlagenSatz{}, false
}

func builtinTemplate(id string) (vorlageOut, bool) {
	for _, t := range builtinTemplates {
		if t.ID == id {
			return t, true
		}
	}
	return vorlageOut{}, false
}

type vorlageIn struct {
	Name      string          `json:"name"`
	Typ       string          `json:"typ"`
	Ziel      json.RawMessage `json:"ziel"`
	Intervall int             `json:"intervall_sekunden"`
	Notiz     string          `json:"notiz"`
	Kennfarbe *string         `json:"kennfarbe_id"` // nur in eigenen Vorlagensätzen (1.0.1)
	// 1.0.6: 1 bis 10, 0 oder leer = Standard der Zentrale
	Fehlversuche *int    `json:"fehlversuche"`
	Anleitung    *string `json:"anleitung"`
	// 1.0.16: nur für diese Modelle (nur in Vorlagensätzen)
	Modelle []string `json:"modelle"`
	// 1.0.17, nur beim Anlegen: Kennung der eingebauten Vorlage, die für
	// diesen Mandanten angepasst wird
	WerkID string `json:"werk_id"`
}

// schonAngepasst macht aus dem Verstoß gegen „je Mandant eine angepasste
// Fassung“ oder gegen den eindeutigen Namen eine verständliche Antwort.
func schonAngepasst(err error, name string) error {
	var pe *pgconn.PgError
	if !errors.As(err, &pe) || pe.Code != "23505" {
		return err
	}
	switch pe.ConstraintName {
	case "sensor_templates_builtin", "sensor_template_sets_builtin":
		return &apiError{http.StatusConflict, "Für diesen Mandanten gibt es schon eine angepasste Fassung. Bitte die Seite neu laden."}
	case "sensor_templates_name":
		return &apiError{http.StatusConflict, "Bei diesem Mandanten gibt es schon eine eigene Vorlage mit dem Namen „" + name +
			"“. Bitte einen anderen Namen wählen oder die eigene Vorlage umbenennen."}
	case "sensor_template_sets_name":
		return &apiError{http.StatusConflict, "Bei diesem Mandanten gibt es schon einen eigenen Vorlagensatz mit dem Namen „" + name +
			"“. Bitte einen anderen Namen wählen oder den eigenen Satz umbenennen."}
	}
	return err
}

func parseTemplateIn(in vorlageIn) (vorlageIn, []byte, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > 60 || strings.ContainsFunc(in.Name, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
		return in, nil, badRequest("Name: 1 bis 60 Zeichen, keine Steuerzeichen.")
	}
	in.Notiz = strings.TrimSpace(in.Notiz)
	if utf8.RuneCountInString(in.Notiz) > 200 || strings.ContainsFunc(in.Notiz, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
		return in, nil, badRequest("Notiz: höchstens 200 Zeichen, keine Steuerzeichen.")
	}
	if in.Intervall == 0 {
		in.Intervall = 300
	}
	if in.Intervall < 30 || in.Intervall > 86400 || checks.IsAgentKind(in.Typ) && in.Intervall < 60 {
		return in, nil, badRequest("Intervall: 30 Sekunden bis 1 Tag, auf dem Agent mindestens 60 Sekunden.")
	}
	if len(in.Ziel) == 0 {
		in.Ziel = json.RawMessage("{}")
	}
	target, err := checks.ParseTemplate(in.Typ, in.Ziel)
	if err != nil {
		return in, nil, badRequest(err.Error() + ".")
	}
	if in.Fehlversuche, err = parseThreshold(in.Fehlversuche); err != nil {
		return in, nil, err
	}
	if in.Anleitung, err = parseAnleitung(in.Anleitung); err != nil {
		return in, nil, err
	}
	return in, target, nil
}

func (s *Server) handleTemplateList(w http.ResponseWriter, r *http.Request) {
	s.handle(w, r, "vorlagen", func(ctx context.Context, tx pgx.Tx) (int, any, error) {
		rows, err := tx.Query(ctx, `SELECT id::text, tenant_id::text, name, kind, target, interval_s, note, changed_at, fail_threshold,
				coalesce(builtin_id, ''), anleitung
			FROM openwacht.sensor_templates ORDER BY lower(name), id`)
		if err != nil {
			return 0, nil, err
		}
		own, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (vorlageOut, error) {
			var v vorlageOut
			var tid string
			var target []byte
			var changed time.Time
			err := row.Scan(&v.ID, &tid, &v.Name, &v.Typ, &target, &v.Intervall, &v.Notiz, &changed, &v.Fehlversuche, &v.WerkID, &v.Anleitung)
			if b, ok := builtinTemplate(v.WerkID); ok {
				v.Modelle = b.Modelle
			}
			v.MandantID, v.Ziel, v.Geaendert = &tid, target, &changed
			v.AmAgent, v.BrauchtAdresse = checks.IsAgentKind(v.Typ), checks.UsesPlaceholder(target)
			return v, err
		})
		if err != nil {
			return 0, nil, err
		}
		if own == nil {
			own = []vorlageOut{}
		}
		sets, err := ownSets(ctx, tx)
		if err != nil {
			return 0, nil, err
		}
		return http.StatusOK, map[string]any{"eingebaut": builtinTemplates, "eigene": own, "saetze": builtinSets, "eigene_saetze": sets}, nil
	})
}

func (s *Server) handleTemplateCreate(w http.ResponseWriter, r *http.Request) {
	tid, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var in vorlageIn
	if !readJSON(w, r, &in) {
		return
	}
	s.handle(w, r, "vorlage anlegen", func(ctx context.Context, tx pgx.Tx) (int, any, error) {
		in, target, err := parseTemplateIn(in)
		if err != nil {
			return 0, nil, err
		}
		if in.WerkID != "" {
			if _, ok := builtinTemplate(in.WerkID); !ok {
				return 0, nil, badRequest("Eingebaute Vorlage unbekannt.")
			}
		}
		var id string
		if err := tx.QueryRow(ctx, `INSERT INTO openwacht.sensor_templates (tenant_id, name, kind, target, interval_s, note, fail_threshold,
				builtin_id, anleitung)
			VALUES ($1, $2, $3, $4, $5, $6, nullif($7::smallint, 0), nullif($8, ''), nullif($9, '')) RETURNING id::text`,
			tid, in.Name, in.Typ, target, in.Intervall, in.Notiz, in.Fehlversuche, in.WerkID, in.Anleitung).Scan(&id); err != nil {
			return 0, nil, schonAngepasst(err, in.Name) // fremder Mandant oder Leser: 42501 → 403
		}
		details := map[string]any{"id": id, "name": in.Name, "typ": in.Typ}
		if in.WerkID != "" {
			details["eingebaut"] = in.WerkID
		}
		if err := audit(ctx, tx, &tid, "vorlage.angelegt", details); err != nil {
			return 0, nil, err
		}
		return http.StatusCreated, map[string]any{"id": id}, nil
	})
}

func (s *Server) handleTemplateUpdate(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var in vorlageIn
	if !readJSON(w, r, &in) {
		return
	}
	s.handle(w, r, "vorlage ändern", func(ctx context.Context, tx pgx.Tx) (int, any, error) {
		in, target, err := parseTemplateIn(in)
		if err != nil {
			return 0, nil, err
		}
		var tid string
		if err := tx.QueryRow(ctx, `UPDATE openwacht.sensor_templates SET name = $2, kind = $3, target = $4, interval_s = $5, note = $6,
				fail_threshold = CASE WHEN $7::smallint IS NULL THEN fail_threshold ELSE nullif($7::smallint, 0) END,
				anleitung = CASE WHEN $8::text IS NULL THEN anleitung ELSE nullif($8::text, '') END
			WHERE id = $1 RETURNING tenant_id::text`, id, in.Name, in.Typ, target, in.Intervall, in.Notiz, in.Fehlversuche, in.Anleitung).Scan(&tid); err != nil {
			return 0, nil, schonAngepasst(err, in.Name) // nicht sichtbar oder nur Leser: 404
		}
		if err := audit(ctx, tx, &tid, "vorlage.geaendert", map[string]any{"id": id, "name": in.Name, "typ": in.Typ}); err != nil {
			return 0, nil, err
		}
		return http.StatusNoContent, nil, nil
	})
}

func (s *Server) handleTemplateDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	s.handle(w, r, "vorlage löschen", func(ctx context.Context, tx pgx.Tx) (int, any, error) {
		var tid, name string
		if err := tx.QueryRow(ctx, `DELETE FROM openwacht.sensor_templates WHERE id = $1 RETURNING tenant_id::text, name`, id).
			Scan(&tid, &name); err != nil {
			return 0, nil, err
		}
		if err := audit(ctx, tx, &tid, "vorlage.geloescht", map[string]any{"id": id, "name": name}); err != nil {
			return 0, nil, err
		}
		return http.StatusNoContent, nil, nil
	})
}

// --- Anwenden ----------------------------------------------------------------------

type anwendenIn struct {
	VorlageID      string   `json:"vorlage_id"`
	SatzID         string   `json:"satz_id"` // statt vorlage_id: ein Vorlagensatz (0.44.0)
	Geraete        []string `json:"geraete"`
	GruppeID       string   `json:"gruppe_id"`
	MitUntergruppe bool     `json:"mit_untergruppen"`
}

type uebersprungen struct {
	GeraetID string `json:"geraet_id"`
	Geraet   string `json:"geraet"`
	Sensor   string `json:"sensor,omitempty"` // bei Sätzen: welcher Sensor
	Grund    string `json:"grund"`
}

// templateSensorName: der Name der Vorlage, wie „Ping“. Seit Etappe 18c sind
// Namen je Gerät eindeutig, der Gerätename steht nicht mehr davor (Alarme und
// Listen zeigen ihn ohnehin). Gibt es am Gerät den Namen schon, wird die
// Vorlage dort übersprungen: Zweimal anwenden legt nichts doppelt an.
func templateSensorName(template string) string {
	n := template
	if utf8.RuneCountInString(n) > 100 {
		n = string([]rune(n)[:100])
	}
	return strings.TrimSpace(n)
}

func (s *Server) loadTemplate(ctx context.Context, tx pgx.Tx, id string) (vorlageOut, error) {
	if t, ok := builtinTemplate(id); ok {
		return t, nil
	}
	if !uuidPattern.MatchString(id) {
		return vorlageOut{}, badRequest("Vorlage: ungültige ID.")
	}
	var v vorlageOut
	var target []byte
	err := tx.QueryRow(ctx, `SELECT id::text, name, kind, target, interval_s, fail_threshold, coalesce(builtin_id, ''), anleitung
		FROM openwacht.sensor_templates WHERE id = $1`, id).
		Scan(&v.ID, &v.Name, &v.Typ, &target, &v.Intervall, &v.Fehlversuche, &v.WerkID, &v.Anleitung)
	v.Ziel = target
	if b, ok := builtinTemplate(v.WerkID); ok {
		v.Modelle = b.Modelle
	}
	return v, err
}

// angepasst: was beim Anwenden für einen Mandanten statt des gewählten
// eingebauten Stücks gilt (1.0.17).
type angepasst struct {
	items  []vorlageOut
	origin string
}

// angepassteVorlagen liefert je Mandant die angepasste Fassung der
// eingebauten Vorlage werk; nur sichtbare Mandanten (RLS).
func angepassteVorlagen(ctx context.Context, tx pgx.Tx, werk string) (map[string]angepasst, error) {
	rows, err := tx.Query(ctx, `SELECT tenant_id::text, id::text, name, kind, target, interval_s, fail_threshold, anleitung
		FROM openwacht.sensor_templates WHERE builtin_id = $1`, werk)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	b, _ := builtinTemplate(werk)
	out := map[string]angepasst{}
	for rows.Next() {
		var tid string
		var target []byte
		v := vorlageOut{WerkID: werk, Modelle: b.Modelle}
		if err := rows.Scan(&tid, &v.ID, &v.Name, &v.Typ, &target, &v.Intervall, &v.Fehlversuche, &v.Anleitung); err != nil {
			return nil, err
		}
		v.Ziel = target
		out[tid] = angepasst{[]vorlageOut{v}, v.Name}
	}
	return out, rows.Err()
}

// angepassteSaetze: dasselbe für den eingebauten Satz werk.
func angepassteSaetze(ctx context.Context, tx pgx.Tx, werk string) (map[string]angepasst, error) {
	rows, err := tx.Query(ctx, `SELECT tenant_id::text, id::text, name, items FROM openwacht.sensor_template_sets WHERE builtin_id = $1`, werk)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]angepasst{}
	for rows.Next() {
		var tid, id, name string
		var raw []byte
		if err := rows.Scan(&tid, &id, &name, &raw); err != nil {
			return nil, err
		}
		items, err := setItemsOut(id, raw)
		if err != nil {
			return nil, err
		}
		out[tid] = angepasst{items, name}
	}
	return out, rows.Err()
}

// handleTemplateApply legt aus einer Vorlage je Gerät einen Sensor an (eine
// Transaktion). Übersprungen werden Geräte ohne passende Adresse, ohne Agent
// (für Agent-Arten), mit gesperrtem Ziel oder vergebenem Namen; der Rest wird
// angelegt. Rechte und Mandant setzt die Datenbank (RLS, Fremdschlüssel).
func (s *Server) handleTemplateApply(w http.ResponseWriter, r *http.Request) {
	var in anwendenIn
	if !readJSONMax(w, r, &in, maxIDListe) {
		return
	}
	s.handle(w, r, "vorlage anwenden", func(ctx context.Context, tx pgx.Tx) (int, any, error) {
		var items []vorlageOut
		origin, isSet := "", false
		// 1.0.17: Bei einem eingebauten Stück (oder seiner angepassten Fassung)
		// bekommt jedes Gerät die Fassung seines Mandanten, sofern es dort eine gibt.
		var eigeneFassung map[string]angepasst
		var err error
		switch {
		case in.SatzID != "" && in.VorlageID != "":
			return 0, nil, badRequest("Entweder eine Vorlage oder einen Vorlagensatz angeben.")
		case in.SatzID != "":
			werk := in.SatzID
			if set, ok := builtinSet(in.SatzID); ok {
				items, origin, isSet = set.Sensoren, set.Name, true
			} else {
				// eigener Satz (0.46.0): nur sichtbare (RLS), sonst 404
				var list []vorlageOut
				var name string
				if list, name, werk, err = loadOwnSet(ctx, tx, in.SatzID); err != nil {
					return 0, nil, err
				}
				items, origin, isSet = list, name, true
			}
			if werk != "" {
				if eigeneFassung, err = angepassteSaetze(ctx, tx, werk); err != nil {
					return 0, nil, err
				}
			}
		default:
			t, err := s.loadTemplate(ctx, tx, in.VorlageID)
			if err != nil {
				return 0, nil, err
			}
			items, origin = []vorlageOut{t}, t.Name
			werk := t.WerkID
			if t.MandantID == nil && werk == "" {
				if _, ok := builtinTemplate(t.ID); ok {
					werk = t.ID
				}
			}
			if werk != "" {
				if eigeneFassung, err = angepassteVorlagen(ctx, tx, werk); err != nil {
					return 0, nil, err
				}
			}
		}
		if (len(in.Geraete) > 0) == (in.GruppeID != "") {
			return 0, nil, badRequest("Entweder Geräte oder eine Gruppe angeben.")
		}
		var rows pgx.Rows
		if in.GruppeID != "" {
			if !uuidPattern.MatchString(in.GruppeID) {
				return 0, nil, badRequest("Gruppe: ungültige ID.")
			}
			var x string
			if err := tx.QueryRow(ctx, `SELECT id::text FROM openwacht.device_groups WHERE id = $1`, in.GruppeID).Scan(&x); err != nil {
				return 0, nil, err // nicht sichtbar: 404
			}
			rows, err = tx.Query(ctx, `WITH RECURSIVE g AS (
					SELECT id, 0 AS depth FROM openwacht.device_groups WHERE id = $1
					UNION ALL
					SELECT c.id, g.depth + 1 FROM openwacht.device_groups c JOIN g ON c.parent_id = g.id WHERE $2 AND g.depth < 4)
				SELECT d.id::text, d.tenant_id::text, d.name, coalesce(d.address, ''),
					EXISTS (SELECT 1 FROM openwacht.agents a WHERE a.device_id = d.id AND a.revoked_at IS NULL),
					EXISTS (SELECT 1 FROM openwacht.snmp_sources s WHERE s.device_id = d.id AND s.version IN ('1', '2c', '3')),
					coalesce((SELECT concat_ws(' ', s.snapshot->'system'->>'beschreibung', s.snapshot->'system'->>'objekt_id')
						FROM openwacht.snmp_sources s WHERE s.device_id = d.id), '')
				FROM openwacht.devices d WHERE d.group_id IN (SELECT id FROM g) ORDER BY lower(d.name)`,
				in.GruppeID, in.MitUntergruppe)
		} else {
			for _, id := range in.Geraete {
				if !uuidPattern.MatchString(id) {
					return 0, nil, badRequest("Geräte: ungültige ID.")
				}
			}
			rows, err = tx.Query(ctx, `SELECT d.id::text, d.tenant_id::text, d.name, coalesce(d.address, ''),
					EXISTS (SELECT 1 FROM openwacht.agents a WHERE a.device_id = d.id AND a.revoked_at IS NULL),
					EXISTS (SELECT 1 FROM openwacht.snmp_sources s WHERE s.device_id = d.id AND s.version IN ('1', '2c', '3')),
					coalesce((SELECT concat_ws(' ', s.snapshot->'system'->>'beschreibung', s.snapshot->'system'->>'objekt_id')
						FROM openwacht.snmp_sources s WHERE s.device_id = d.id), '')
				FROM openwacht.devices d WHERE d.id = ANY($1::uuid[]) ORDER BY lower(d.name)`, in.Geraete)
		}
		if err != nil {
			return 0, nil, err
		}
		type dev struct {
			id, tenant, name, addr string
			agent, snmp            bool
			system                 string // Systembeschreibung und sysObjectID (Modell-Filter)
		}
		devs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (dev, error) {
			var d dev
			err := row.Scan(&d.id, &d.tenant, &d.name, &d.addr, &d.agent, &d.snmp, &d.system)
			return d, err
		})
		if err != nil {
			return 0, nil, err
		}
		if len(devs) == 0 {
			return 0, nil, badRequest("Keine Geräte gefunden.")
		}
		skipped := []uebersprungen{}
		created := map[string][]string{}
		for _, d := range devs {
			items, origin := items, origin
			if f, ok := eigeneFassung[d.tenant]; ok {
				items, origin = f.items, f.origin
			}
			for _, t := range items {
				sensor := ""
				if isSet {
					sensor = t.Name
				}
				skip := func(d dev, why string) { skipped = append(skipped, uebersprungen{d.id, d.name, sensor, why}) }
				if len(t.Modelle) > 0 && strings.TrimSpace(d.system) == "" {
					skip(d, "Modell unbekannt (noch keine SNMP-Abfrage mit Systemdaten)")
					continue
				}
				if !modellPasst(t.Modelle, d.system) {
					skip(d, "Modell passt nicht (nur für "+strings.Join(t.Modelle, ", ")+")")
					continue
				}
				raw := []byte(t.Ziel)
				if checks.UsesPlaceholder(raw) {
					if d.addr == "" {
						skip(d, "Gerät hat keine Adresse")
						continue
					}
					raw = checks.Substitute(raw, d.addr)
				}
				if checks.IsAgentKind(t.Typ) && !d.agent {
					skip(d, "Gerät hat keinen Agent")
					continue
				}
				if checks.IsSNMPKind(t.Typ) && !d.snmp {
					skip(d, "Gerät hat keine SNMP-Abfrage")
					continue
				}
				spec, err := checks.Parse(t.Typ, raw)
				if err != nil {
					skip(d, "Ziel passt nicht: "+err.Error())
					continue
				}
				blocked := false
				for _, a := range spec.LiteralAddrs() {
					if !s.guard.Allowed(a) {
						skip(d, "Adresse "+a.String()+" ist für Sensoren der Zentrale nicht freigegeben")
						blocked = true
						break
					}
				}
				if blocked {
					continue
				}
				target, err := json.Marshal(spec)
				if err != nil {
					return 0, nil, err
				}
				var id string
				// Kennfarbe aus dem eigenen Satz (1.0.1) nur, wenn sie zum Mandanten des Geräts passt.
				err = tx.QueryRow(ctx, `INSERT INTO openwacht.checks (device_id, name, kind, target, interval_s, enabled, origin, kennfarbe_id,
					fail_threshold, anleitung)
				VALUES ($1, $2, $3, $4, $5, true, $6,
					CASE WHEN openwacht.kennfarbe_allowed($7::uuid, $8::uuid) THEN $7::uuid END, $9::smallint, nullif($10, ''))
				ON CONFLICT DO NOTHING RETURNING id::text`,
					d.id, templateSensorName(t.Name), t.Typ, target, t.Intervall, origin, t.Kennfarbe, d.tenant, t.Fehlversuche, t.Anleitung).Scan(&id)
				switch {
				case errors.Is(err, pgx.ErrNoRows):
					skip(d, "Name „"+templateSensorName(t.Name)+"“ ist schon vergeben")
					continue
				case err != nil:
					return 0, nil, err // Leser: 42501 → 403, nichts angelegt
				}
				created[d.tenant] = append(created[d.tenant], id)
			}
		}
		n := 0
		for tid, ids := range created {
			n += len(ids)
			// Audit-Einträge sind auf 8 KiB begrenzt: höchstens 100 IDs.
			details := map[string]any{"vorlage": origin, "anzahl": len(ids), "checks": ids[:min(len(ids), 100)]}
			if isSet {
				details["satz"] = in.SatzID
			} else {
				details["typ"] = items[0].Typ
			}
			if err := audit(ctx, tx, &tid, "vorlage.angewandt", details); err != nil {
				return 0, nil, err
			}
		}
		return http.StatusOK, map[string]any{"angelegt": n, "uebersprungen": skipped}, nil
	})
}

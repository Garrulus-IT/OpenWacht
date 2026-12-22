# Release-Notizen OpenWacht

Englische Fassung: [`release-notes.md`](release-notes.md). Jede Änderung hier gehört auch dorthin.

## Unveröffentlicht

- **Verbund: Verbindungen ohne Abtippen.** Unter Einstellungen → Benutzer und Zugänge → Verbund lassen sich Anträge von
  OpenPforte bestätigen (Geräte und Zustand lesen) und eigene stellen (Alarme als Tickets senden). Der Schlüssel entsteht
  erst nach der Bestätigung mit einem frischen Code und geht verschlüsselt hinüber. Neuer Befehl `openwacht verbund`,
  Migration 0091 ([Kapitel 19](handbuch/19-anbindungen.md#verbund-verbinden-ohne-abtippen)).
- **Verbund: Vorschläge eines Einrichters.** Das Firmenverzeichnis (LDAPS oder OpenID Connect) und ein Menü mit den anderen
  Programmen kommen als Vorschlag und werden nur noch bestätigt. Migration 0092.
- **Anleitung am Sensor.** Eine Adresse, die sagt, was bei einem Alarm zu tun ist; sichtbar am Alarm und in der Alarm-Mail,
  auch an Vorlagen und Vorlagensätzen. Migration 0093 ([Kapitel 7](handbuch/07-sensoren-und-vorlagen.md)).
- **Seriennummer und MAC-Adressen.** Agent und SNMP-Abfrage lesen sie, `GET /api/v1/geraete` nennt sie, damit ein Inventar ein
  Gerät wiederfindet. Zuerst die Zentrale aktualisieren, dann die Agents
  ([Kapitel 4](handbuch/04-hosts.md#seriennummer-und-mac-adressen)).
- **Befehle im Container.** `openwacht einrichtungslink` und die übrigen Befehle finden im Container die Datenbank selbst.
- **SNMPv3: fehlende Rechte am Gerät verständlich.** Statt „Gerät meldet Fehler AuthorizationError“ steht jetzt, dass die
  Anmeldung klappt und am Gerät Gruppe oder Zugriffsrecht fehlt; das Gerät gilt dabei nicht mehr als ausgefallen
  (Warnung statt kritisch). Geräte, deren Lese-Ansicht nur den Zweig des Herstellers freigibt, lassen sich jetzt
  überwachen ([Kapitel 6](handbuch/06-snmp.md#snmp-an-einem-gerät)).
- **Mein Profil.** Oben rechts und unten in der Seitenleiste: Name, Funktion, Abteilung, Telefon, Mobilnummer für SMS,
  Alarm-Mails an/aus, Layout und Zeitzone der Alarm-Mails, Darstellung, Hinweise und Ton, Wiederherstellungscodes und
  Passkeys an einer Stelle. Funktion, Abteilung und Telefon stehen in der Benutzerliste; die Mobilnummer bleibt privat.
  Bei AD-Anmeldung füllt OpenWacht leere Felder aus dem Verzeichnis. Migration 0089
  ([Kapitel 3](handbuch/03-mandanten-und-rollen.md#mein-profil)).
- **Fünf Layouts für Alarm-Mails:** Standard, Kompakt, Großer Zustand, Tabelle, Nur Text; Vorgabe je Mandant, Wahl je
  Benutzer, mit Vorschau ([Kapitel 8](handbuch/08-alarme-und-wartung.md#layout-der-alarm-mails)).
- **Erinnerung und Sammelmail je Kanal** statt fest 12 Stunden und 10 Ereignisse. Migration 0090.
- **Übersichtlicher:** Einstellungen mit Suchfeld und Sprungmarken; Aktionen am Gerät oben statt unter den Graphen;
  unter Alarme → Aktiv stehen Sensoren mit aktivem Alarm nicht mehr doppelt; die Seitenleiste ist unten aufgeräumt.

- **Mehrere Alarme auf einmal bestätigen.** Unter Alarme → Aktiv lassen sich Alarme per Kästchen auswählen, alle oder
  alle eines Geräts, und mit einem Kommentar zusammen bestätigen. Dazu „… Alarme bestätigen“ am Gerät und unter Hosts →
  Mehrere bearbeiten für alle markierten Geräte. Jeder Alarm steht einzeln im Audit-Log; was nicht mehr offen ist oder
  wofür das Recht fehlt, wird übersprungen und gezählt. Neuer Aufruf `POST /api/v1/alarme/bestaetigen`, Alarme nennen
  ihr Gerät (`geraet_id`, `geraet`) ([Kapitel 8](handbuch/08-alarme-und-wartung.md#mehrere-alarme-auf-einmal-bestätigen)).
- **Auswahl auch bei Sensoren und Wartungen.** Checks und eigene Sensoren eines Geräts lassen sich markieren und zusammen
  jetzt prüfen, pausieren, fortsetzen oder löschen; laufende Wartungen zusammen beenden.
- **Kästchen neben dem Text.** Im Formular „Bereitschaft und Eskalation“ und an anderen Stellen stand das Kästchen über
  seinem Text.
- **Agent: `-hostname` bleibt.** Ein bei `registrieren -hostname` gewählter eigener Name galt nur bis zur ersten Meldung;
  danach stand der Systemname in der Agent-Liste. Jetzt bleibt er, solange er vom Systemnamen abweicht.
- **API-Token und Dashboard-Layout.** Ein API-Token kann das Layout nur noch lesen, nicht ändern oder zurücksetzen
  (bisher ging das Zurücksetzen auch mit einem Leser-Token).
- **Management-Controller.** Bei iDRAC (erkannt an der sysObjectID) und Geräten, die sich als iLO, XClarity oder BMC
  beschreiben, steht die Tabelle der Schnittstellen eingeklappt; sie zählen nicht als Switch.
- **Schichtenplan und Hostliste.** Linien zwischen Mandanten laufen nicht mehr durch Texte; in der schmalen Hostliste
  hat die zweite Zeile zwei Zeilen Platz und den ganzen Text im Tooltip.

## 1.0.22

- **Alarmkanal: Stufe und Geräte.** Je Kanal lässt sich einstellen, dass er nur kritische Probleme meldet und nur für
  ausgewählte Gruppen (mit Untergruppen) und Geräte, z. B. SMS nur für die Core-Switches. Eskalationen an so einen Kanal
  folgen der Auswahl; eine leer gewordene Auswahl meldet nichts statt alles. Neuer Knopf „Stufe und Geräte“ am Kanal,
  Audit `alarmkanal.auswahl` ([Kapitel 8](handbuch/08-alarme-und-wartung.md#alarmkanäle), Migration 0083).
- **Netz durchsuchen.** Admins geben unter Hosts einen Bereich an (höchstens /16, nur in den freigegebenen Netzen); die
  Zentrale pingt jede Adresse und fragt mit einem SNMP-Zugangsprofil Name und Typ ab. Neue Geräte lassen sich mit einem
  Klick anlegen, mit SNMP-Abfrage oder Ping-Sensor; bekannte Adressen erscheinen nicht. Ergebnisse nur im Speicher,
  Audit `netz.durchsucht` ([Kapitel 4](handbuch/04-hosts.md#netz-durchsuchen), Migration 0087).
- **Adresse gehört zum Gerät.** Gerät und Abfrage hatten bisher getrennte Adressen. Jetzt schreibt die Abfrage ihre
  Adresse ins Gerät, und eine neue Adresse am Gerät zieht Abfrage und Sensoren mit derselben Adresse mit (Zugangsdaten
  werden neu verschlüsselt; bei Geräten mit Abfrage nur durch Admins). Das Update gleicht vorhandene Geräte an die
  Adresse ihrer Abfrage an (Migration 0085).
- **Neustart ohne Alarm.** Ein erkannter Neustart erzeugt keine Warnung und keine Meldung mehr; er steht weiter als
  „Neustart erkannt vor …“ an der Abfrage. Die Standard-Trap-Regeln für coldStart/warmStart schreiben nur noch ins
  Trap-Protokoll; unveränderte vorhandene Regeln stellt das Update um (Migration 0084).
- **Ein Ausfall, eine Meldung.** Ist ein Gerät nicht erreichbar (Ping kritisch, Agent oder Abfrage stumm), melden
  seine übrigen Sensoren danach nichts Eigenes mehr. Bisher kamen etwa die Ports eines ausgefallenen Servers einige
  Minuten nach Ping und Erreichbarkeit als zweite Mail (Migration 0088).
- **Gerät löschen ohne Warten.** Ein Gerät mit großem Verlauf ist sofort weg; der Verlauf fällt danach im Hintergrund
  in Portionen. Bisher lief das Löschen in derselben Anfrage und brach bei viel Verlauf mit „Die Zentrale ist nicht
  erreichbar“ ab. Gilt ebenso für Sensoren, Agents und Abfragen; dazu Indizes für das Alarmprotokoll (Migration 0086).
- **Schneller bei vielen Geräten.** Die großen Listen (Geräte, Sensoren, Checks, Abfragen, Alarme, Dashboard) kommen
  gzip-komprimiert, bei 250 Geräten mit 2400 Sensoren etwa 260 KB statt 4,8 MB je Aktualisierung der Seite Hosts. Die
  Seite Hosts ordnet Sensoren und Abfragen einmal je Gerät zu statt für jedes Gerät alle Listen zu durchsuchen.
  Leistungsprobe `go test -tags leistung -run TestLeistung ./internal/zentrale`.
- **Go 1.27.5.** Behebt sechs Schwachstellen der Standardbibliothek (u. a. `net/http`, `encoding/json`), die
  `govulncheck` für 1.27.4 meldet.
- **SMS über brevis.one am echten Gateway geprüft** (Test-SMS, Meldung bei fehlendem API-Recht); Handbuch nennt die
  Warteschlange des Gateways, wenn eine angenommene SMS nicht ankommt.

## 1.0.21

Die Fassungen 1.0.15 bis 1.0.20 sind nie als Release erschienen; ihre Änderungen stehen hier mit der Nummer in Klammern.
Einträge ohne Nummer sind neu in 1.0.21.

- **Handbuch: Abnahmestand.** Kapitel 19 nennt je Anbindung, für Windows, systemd, Docker und die Vorlagensätze, was
  an einem echten System geprüft ist, was nur gegen eine Attrappe in den Tests und was ungeprüft.
- **Erscheinungsbild: die gewählte Farbe gilt.** Die Markenfarbe steht jetzt genau so auf Knöpfen, dem aktiven Eintrag
  der Leiste und Akzenten, hell wie dunkel; bisher wurde sie für den Kontrast heller oder dunkler gerechnet oder bei
  Nähe zu einer Zustandsfarbe durch Grau ersetzt. Kontrast und Nähe zu Zuständen stehen als Hinweis mit Messwert auf
  der Seite und sperren nicht mehr; Verweise bekommen einen lesbaren Ton der Farbe. Zustandsfarben aus dem Feinschliff
  werden weiter geprüft, der Fokusring bleibt fest. Modul `erscheinungsbild` in neuer Fassung.
- **Seite „Erscheinungsbild“ geordnet.** Jedes Feld steht mit Beschriftung, Eingabe und „Für Mandanten sperren“ als
  ein Block in einem ruhigen Raster mit Abschnitten; am Handy eine Spalte.
- **Reiter „Sensoren“ am Handy.** Die Zeile je Herkunft (Satz, Zahl, „Kennfarbe für alle …“, „Von diesem Gerät
  entfernen“) brach nicht um, die Seite war bei 390 px rund 570 px breit. Jetzt steht je Herkunft ein Block mit Auswahl
  und Knopf in voller Breite, mindestens 44 px hoch; lange Namen brechen um.
- **Wandanzeige „Lageplan“ schneidet nichts mehr ab.** Ein Raum mit vielen Geräten zeigte bei 1920 × 1080 nicht alle,
  das letzte fehlte ohne Hinweis; ein schmaler Raum kürzte seinen Namen. Jetzt bekommt jeder Raum Fläche nach Inhalt,
  die auffälligen Geräte stehen zuerst, und reicht der Platz nicht, endet der Raum mit „+ n weitere“ in Form und Farbe
  des schlimmsten verdeckten Zustands. Namen schmaler Räume werden kleiner statt abgeschnitten.
- **Sammler: lange Namen mit Leerzeichen an der Schnittstelle.** Ein Text vom Gerät mit mehr als 200 Zeichen, der genau
  hinter einem Leerzeichen gekürzt wurde, behielt das Leerzeichen am Ende. Fragte ein Agent als Sammler so ein Gerät ab,
  lehnte die Zentrale das ganze Ergebnis ab („kein bereinigter Text“). Gekürzte Texte enden jetzt nie mit Leerzeichen
  (Zentrale und Agent; gefunden vom Fuzz-Ziel `FuzzPollAntworten`).
- **SNMPv3 mit MD5 und DES (1.0.20).** Für Geräte, die nichts anderes können (z. B. manche Access Points), gehen jetzt
  MD5 als Authentifizierung und DES als Verschlüsselung, weiter nur authPriv (Web, Desktop-App, Profile, Traps;
  Migration 0082). Auswahl, Gerät und Profil-Liste kennzeichnen sie als „schwach“. 3DES bleibt abgelehnt. Ein Agent,
  der als Sammler abfragt, braucht dafür 1.0.20 ([Kapitel 6](handbuch/06-snmp.md#snmp-an-einem-gerät)).
- **Tabellen in falscher Reihenfolge (1.0.20).** Manche Geräte liefern Tabellen nicht in OID-Ordnung, z. B. TP-Link
  Omada bei LLDP und ARP. Bisher brach die Abfrage der Tabelle ab, die Topologie blieb leer und „OIDs auslesen“ endete
  dort. Jetzt folgen Zentrale, Sammler und Werkzeug der Reihenfolge des Geräts (wie `snmpwalk -Cc`); erst eine OID, die
  doppelt kommt, gilt als Schleife.
- **Omada-Sätze (1.0.20).** Je ein Satz für SX3016F, SG3428XPP-M2 und SG3210XHP-M2 (CPU, Speicher, bei PoE-Modellen
  Leistung, Reserve und höchster Port), für die Omada-Access-Points (Uplink eth0, seine Geschwindigkeit,
  Weboberfläche) und für den Omada-Controller OC300/OC400 (Port 29814 der Geräteverwaltung, Weboberfläche, Zertifikat).
  Der Satz „TP-Link JetStream/Omada“ bekommt die PoE-Reserve. sysObjectID und die Werte der Access Points sind an
  Geräten gemessen, die privaten TP-Link-Werte nicht.
- **Vier neue Vorlagensätze (1.0.20).** „LANCOM VDSL-Router (1803VA, 1926VAG, 1936VAG)“ mit Leitung synchron und
  Datenrate (Status/VDSL und Status/xDSL), „LANCOM Mobilfunk-Router (4G/5G)“ mit Empfang, RSRP, Netz und
  Modemtemperatur, „LANCOM Unified Firewall (LCOS FX)“ mit Weboberfläche und Zertifikat (z. B. UF-760) sowie
  „pfSense / OPNsense“ mit Paketfilter und Zustandstabelle (BEGEMOT-PF-MIB über bsnmpd). OIDs aus den MIBs, an
  keinem Gerät gemessen.
- **TP-Link-Satz nur für Switche (1.0.20).** „TP-Link JetStream/Omada“ gilt jetzt nur für sysObjectID
  `1.3.6.1.4.1.11863.5.x`. Omada-Access-Points (`11863.3.x`) bekamen ihn bisher auch, liefern aber keinen der Werte.
- **Geräte von Untermandanten beim Obermandanten (1.0.19).** Ein Gerät eines Untermandanten kann zusätzlich in einer
  Gruppe je übergeordnetem Mandanten stehen (Gerät bearbeiten › „Zusätzlich in Gruppe von …“, Web und Desktop-App,
  Migration 0081). Ansichten ab dem übergeordneten Mandanten zeigen es in dessen Gruppe, Ansichten des Untermandanten in
  seiner eigenen; es steht immer nur einmal im Baum (Hosts, Wandanzeige, Desktop-App). Mandant, Rechte und Alarme
  bleiben beim Untermandanten; der Untermandant sieht die Gruppe oben nicht. Audit `geraet.gruppe_oben`, API
  `PUT /api/v1/geraete/{id}/gruppe-oben` ([Kapitel 4](handbuch/04-hosts.md#zusätzlich-in-einer-gruppe-des-übergeordneten-mandanten)).
- **„hängt ab von“ über die Mandantengrenze (1.0.19).** Ein Gerät darf von einem Gerät eines übergeordneten Mandanten
  abhängen, nicht umgekehrt und nicht seitwärts (Datenbank und Anwendung prüfen das). Fällt der Uplink oben aus, ruhen
  die Alarme darunter wie bisher. Wer nur den Untermandanten sieht, liest „wegen eines Geräts des übergeordneten
  Mandanten“ ohne Namen, auch im Hinweis „Alarme unterdrückt“, und kann diese Abhängigkeit nicht ändern
  ([Kapitel 4](handbuch/04-hosts.md#abhängigkeiten)).

- **Erscheinungsbild je Mandant und für die Installation (1.0.18).** Neue Seite Verwaltung › Erscheinungsbild aus dem
  gemeinsamen Modul der Familie (wie in OpenPforte): Name, Logo, Markenfarbe, Leiste, Schrift, Siegel, Favicon, Bild
  und Hinweis der Anmeldeseite, Fußzeile, Name und Knopffarbe der Alarm-Mails, Feinschliff jedes Werts. Die Zentrale
  prüft alle Kontraste, Untermandanten erben, zehn Fassungen zum Zurückholen, Export und Import als
  `erscheinungsbild.json` (Migration 0080). Die Vorgabe der Installation ändert nur der Betreiber, mit Code aus der
  Authenticator-App ([Kapitel 3](handbuch/03-mandanten-und-rollen.md#erscheinungsbild)).
- **Docker für sich allein (1.0.18).** Neues Container-Abbild ohne Betriebssystem, gebaut von `tools/build` ohne
  Dockerfile und ohne Basis-Abbild (`openwacht-zentrale_<version>_<arch>.oci.tar`, reproduzierbar, mit den Downloads).
  `deploy/docker/compose.yaml` startet Zentrale, Trap-Dienst und eine eigene PostgreSQL: Passwörter und Hauptschlüssel
  erzeugt der Datenbank-Container selbst (Volume `geheim`, keine `.env` mit Passwörtern mehr), die Datenbank ist nach
  außen nicht erreichbar, beide Programm-Container laufen schreibgeschützt ohne root und ohne Capabilities. SNMP-Traps
  gehen jetzt auch mit Docker (Port 162/udp, eigener Container unter eigenem Konto nur mit dem Trap-Schlüssel).
  Sicherung im Datenbank-Container nach Zeitplan aus dem Browser, „Jetzt sichern“ und vor jedem Update von selbst
  (Migration 0079), Zurückspielen per Skript, Offline-Paket mit Docker für Debian 13. Umstieg von der alten
  Compose-Datei: `deploy/docker/LIESMICH.md` ([Kapitel 1](handbuch/01-installation.md#docker)).
- **Betriebsart und eigene Wurzeln im Browser (1.0.18).** Unter Einstellungen › Installation lässt sich der Betrieb
  hinter einem Reverse Proxy einstellen (Migration 0078; Startoptionen gehen vor; Neustart von selbst), mit Notausgang
  `openwacht-zentrale betriebsart-zuruecksetzen`. Eigene Wurzeln aus der eigenen PKI gelten für ausgehende
  Verbindungen (ntfy, Webhook, Mail, Firmen-Login, Verzeichnis, Webseiten-Sensoren, Syslog) ohne Neustart
  ([Kapitel 2](handbuch/02-erste-einrichtung.md#einstellungen), [Kapitel 17](handbuch/17-haertung.md#3-betrieb-hinter-einem-reverse-proxy)).
- **Zertifikat für IP-Adressen auch für curl und OpenSSL (1.0.18).** Mit eigener Wurzel stand bei Installationen nur
  mit IP-Adresse die Adresse im CN des Serverzertifikats; OpenSSL lehnte das gegen die Beschränkung der Wurzel ab
  (Browser nicht). Das Serverzertifikat hat jetzt nur noch DNS-Namen im CN; ein älteres erneuert die Zentrale beim
  Start, die Wurzel bleibt.
- **70 Vorlagensätze nach Herstellern, Sätze nach Hersteller geordnet (1.0.17).** Neue SNMP-Sätze für USV (Standard-MIB, APC,
  Eaton, CyberPower), NAS (Synology, QNAP, TrueNAS), Server-Controller (Dell iDRAC, HPE iLO, Fujitsu iRMC, Lenovo XCC,
  Huawei iBMC, Cisco CIMC, Supermicro), VMware ESXi, Linux, Windows, Drucker, Firewalls (Fortinet, Palo Alto,
  Check Point, Sophos, SonicWall, Zyxel), Switche und Router (Cisco, Juniper, Aruba CX, HPE Comware, Dell, Netgear,
  Ubiquiti, MikroTik, D-Link, TP-Link, Huawei, Allied Telesis, Ruckus, Extreme, LANCOM-Router), WLAN-Controller,
  Meinberg, innovaphone, Axis, F5 und Kemp, dazu Rechenzentrum: Rittal CMC III, NetBotz, AKCP, HW group, Geist,
  Steckdosenleisten (APC, Eaton, Raritan, Schleifenbauer, Vertiv), Liebert-Klima, Cisco ASA und Nexus, Arista,
  Hirschmann, Stormshield, Barracuda, Dell EqualLogic, Hikvision-Rekorder, Ruckus-Controller und Peplink. Die OIDs sind beim Bau aus den MIBs der Hersteller aufgelöst und geprüft,
  an keinem Gerät gemessen; Herstellersätze gelten nur für Geräte des Herstellers. Weboberfläche und Desktop-App ordnen
  alle eingebauten Sätze nach Hersteller ([Kapitel 7](handbuch/07-sensoren-und-vorlagen.md#sätze-nach-herstellern)).
- **Agent-Setup räumt Reste selbst weg (1.0.17).** Ist nur noch der Dienst eingetragen, aber weder Paket noch Programmdatei
  da (abgebrochene Installation), bietet das Setup „Reste entfernen“ an und richtet danach neu ein. Bisher brach es ab
  und empfahl einen Befehl, der ohne Programmdatei nicht läuft ([Kapitel 5](handbuch/05-agent.md)).
- **Vorlagensätze im Geräte-Import (1.0.17).** Die Spalte `vorlage` nimmt auch einen Vorlagensatz an, etwa
  `LANCOM GS-3510XP`. Sensoren ohne Modellbindung entstehen sofort; Sensoren für bestimmte Modelle warten auf die
  erste erfolgreiche SNMP-Abfrage und entstehen dann nur bei passendem Modell (Migration 0077,
  [Kapitel 6](handbuch/06-snmp.md#geräte-aus-csv-importieren)).
- **Agent lässt sich auf Domänencontrollern einrichten (1.0.17).** Die Einrichtung brach dort ab, weil Windows das Dienstkonto
  nicht in die Gruppe „Leistungsüberwachungsbenutzer“ aufnimmt („Falscher Parameter“). Das ist jetzt ein Hinweis in
  der Ausgabe; der Agent wird eingerichtet und registriert. Leistungsindikatoren können auf Domänencontrollern
  „kein Zugriff“ melden ([Kapitel 5](handbuch/05-agent.md)).
- **Agent-Setup nennt den richtigen Grund (1.0.17).** Scheiterte die Einrichtung aus einem anderen Grund als Netz oder
  Zertifikat, stand dort immer „Die Zentrale hat das Token abgelehnt“. Das steht jetzt nur noch da, wenn die Zentrale
  das Token wirklich abgelehnt hat; sonst verweist das Setup auf die letzte Zeile des Protokolls.
- **MSI: Fehlermeldungen statt Fehler 2814 (1.0.17).** Wollte Windows Installer eine Meldung im Fehlerdialog zeigen, kam
  stattdessen „unexpected error … 2814“, weil die Tab-Reihenfolge Knöpfe nannte, die Windows Installer je Meldung
  ausblendet. Der Fehlerdialog ist jetzt aufgebaut wie im SDK (ungeprüft auf echtem Windows).
- **Eingebaute Vorlagen und Vorlagensätze anpassen (1.0.17).** „Bearbeiten“ steht jetzt auch an eingebauten Vorlagen und
  Sätzen und passt das Stück für den gewählten Mandanten an, ohne Kopie unter anderem Namen. Beim Anwenden bekommen
  die Geräte dieses Mandanten die angepasste Fassung, auch über Geräte-Import, Desktop-App und API mit der
  eingebauten Kennung; andere Mandanten behalten den Auslieferungszustand. „Zurücksetzen“ stellt ihn wieder her.
  Die Desktop-App übernimmt beim Bearbeiten von Sätzen jetzt auch die Modellbindung der Einträge (Migration 0076,
  [Kapitel 7](handbuch/07-sensoren-und-vorlagen.md#eingebaute-vorlagen-und-sätze-anpassen)).
- **Kein Port-Bild mehr bei Servern (1.0.17).** Windows- und Linux-Rechner, die über SNMP acht oder mehr
  Ethernet-Schnittstellen melden (Windows zählt Filter und Miniports mit), galten als Switch: Das Gerät zeigte ein
  Bild der Ports, der Schichtenplan ordnete es als Switch ein, das Netzbild nannte „Ports“. Rechner erkennt
  OpenWacht jetzt an sysObjectID und Systembeschreibung; die Tabelle der Schnittstellen bleibt.
- **Vorlage anwenden schließt sich von selbst (1.0.17).** Hat „Anwenden“ einer Vorlage oder eines Vorlagensatzes alles
  angelegt, schließt sich das Formular; die Rückmeldung nennt die Zahl der Sensoren. Nur wenn Geräte oder Sensoren
  übersprungen wurden, bleibt es mit den Gründen offen. Ein Klick auf „Anwenden“ bei einem anderen Satz ersetzt ein
  noch offenes Ergebnis, statt es stehen zu lassen.
- **Topologie als Schichtenplan (1.0.17).** Die Topologie zeigt das Netz in festen Spalten Internet → Kern → Verteilung →
  Access → Endgeräte, je Mandant ein Band; ruhige Switche fallen zu einer Zeile zusammen. Oben steht je Ursache eine
  Zeile; Ursache ist ein ausgefallenes Gerät, hinter dem andere ruhen, oder ein überwachter Port im Zustand down, an dem
  zuletzt per LLDP ein Gerät hing (die Zentrale merkt sich verschwundene Nachbarn je Port bis zu 30 Tage). Das
  Seitenfeld nennt den Grund in einem Satz, zeigt Frontblende, Weg zum Internet mit Bruchstelle und die Geräte
  dahinter. Die Ebene eines Geräts ergibt sich aus „hängt ab von“ und LLDP oder steht fest im neuen Feld „Ebene“
  (Migration 0074). Netzbild und Bäume bleiben als zweite Ansicht ([Kapitel 4](handbuch/04-hosts.md#topologie)).
- **Desktop-App: Ansicht der Wandanzeige (1.0.17).** Unter Wandanzeigen wählt der Knopf „Ansicht“ Sonnendiagramm, Lageplan,
  Plakat, Fokus oder Relief und schaltet „Meldungen zeigen“ ein oder aus, wie im Web.
- **Agent-Liste als CSV (1.0.17).** Unter Agents › Updates lädt „Agent-Liste als CSV“ Rechner, Mandant, Betriebssystem,
  Version, Adresse, zuletzt gemeldet und gesperrt als Datei; für Skripte `GET /api/v1/agents/csv`
  ([Kapitel 12](handbuch/12-agent-updates.md#agent-liste-als-csv)).
- **Wandanzeige: Ansicht je Anzeige (1.0.17).** Neben dem Sonnendiagramm gibt es **Lageplan** (jede Gruppe ein Raum, jedes
  Gerät an festem Platz), **Plakat** (Gruppen untereinander, die Schrift wächst mit der Schwere), **Fokus** (die
  wichtigste Meldung füllt die Wand) und **Relief** (jede Gruppe eine Stelle in einer Ebene, Probleme türmen
  Höhenlinien auf; Migration 0075). Admins wählen je Anzeige unter Einrichten → Wandanzeigen → „Ansicht“;
  bestehende Anzeigen behalten das Sonnendiagramm. Neu ist auch **„Meldungen zeigen“** (ab Werk aus): Erst damit
  bekommt eine Anzeige Sensor und Meldung des auffälligen Geräts; ohne den Haken weiter nur Gerät, Zustand und neu
  „seit wann“ (Migration 0073, [Kapitel 4](handbuch/04-hosts.md#dashboard-und-wandanzeige)).
- **Desktop-App: Update über die Zentrale, Zwischenablage, CSV (1.0.16).** Die App findet ein neueres Setup auf der Zentrale
  und installiert es nach Rückfrage, nur mit signierten Prüfsummen (`SHA256SUMS.sig`; die Zentrale liefert dafür
  `SHA256SUMS` und `SHA256SUMS.sig` unter Downloads aus). Kopiertes landet nicht im Verlauf der Zwischenablage und
  nicht in der Cloud. CSV-Dateien zeigt die App im Explorer, statt sie mit Excel zu öffnen (Befunde H1, H2, H5).
- **Hysterese und Flatter-Schutz (1.0.16).** Sensoren mit Schwellen bekommen eine Hysterese: Sie werden erst milder, wenn der
  Wert die Schwelle um diesen Abstand hinter sich lässt. Wechselt ein Sensor in 30 Minuten viermal oder öfter den
  Zustand, wird er erst nach drei guten Ergebnissen in Folge wieder OK. Beides entscheidet die Zentrale, auch für
  ältere Agents (Migration 0072).
- **Verlauf der Messwerte (1.0.16).** Sensoren mit einer Zahl als Messwert (Temperatur, Lüfter, PoE, Leistungsindikatoren,
  Dateialter, JSON-Werte …) haben im Verlauf einen Graphen mit Mittel, Minimum und Maximum, verdichtet auf 5 Minuten
  und 1 Stunde wie die übrigen Verläufe; auch für ältere Agents (Migration 0071).
- **Wandanzeige aus der Entfernung lesbar (1.0.16).** Die Übersicht fasst Geräte ohne Problem je Gruppe zu einem dunklen Feld
  mit ihrer Zahl zusammen; Geräte mit Problem stehen einzeln, breit, mit Namen und Zustandsform. OK und Wartung sind
  leise, Warnung und Kritisch laut. Schrift und Abstände wachsen mit dem Bildschirm, die Sonne nutzt die volle Höhe,
  die Liste „Aktuell“ den Rest (mehrere Spalten, so viele Zeilen wie passen). Bei sehr vielen Problemen fallen Geräte
  einer Gruppe zusammen, damit die Anzeige auch mit mehreren tausend Geräten lesbar bleibt. Die Ansicht „Alle Namen“
  zeigt weiter jedes Gerät ([Kapitel 4](handbuch/04-hosts.md#dashboard-und-wandanzeige)).
- **Tests wiederholbar (B7) (1.0.16).** `go test -count=N` läuft für die Zentrale in jeder Wiederholung auf einer frischen
  Testdatenbank; ein Test der Datenbank zählte Audit-Einträge absolut.
- **Netzbild ohne Querscrollen (1.0.16).** Das Netzbild unter Topologie passt sich der Breite an: Ebenen mit vielen Geräten
  brechen in weitere Reihen um, Teile stehen nebeneinander, bis die Zeile voll ist. Linien über eine Reihe hinweg laufen
  durch eine Gasse am Rand statt quer durch die Karten. Zoom (− / + / 100 %, im Browser gemerkt) und Vollbild.
- **Lüfter und Modelle (1.0.16).** Vorlagensätze kennen „nur für Modelle“: Ein Eintrag wird nur an Geräten angelegt, deren
  Systembeschreibung oder sysObjectID passt. Neue eingebaute Sätze je LANCOM-Modell, an je einem Gerät ausgelesen:
  GS-3510XP, GS-3628XUP, GS-3652XP (LCOS SX 4.30) und GS-4530XP (LCOS SX
  5.20, LCOS-SX-GENERAL-MIB je Einheit eines Stacks: Temperaturen, Lüfter, Netzteile, dazu Firmware, PoE über beide
  Versorgungseinheiten, LLDP); XS-6128QF wie GS-4530XP angenommen, noch nicht ausgelesen. Neuer Haken am SNMP-OID-Sensor „Fehlt die
  OID am Gerät: OK“: Geräte desselben Modells mit einem Temperaturfühler oder Lüfter weniger bleiben ohne Alarm, ein Satz
  passt für alle (in den LANCOM-Sätzen für LCOS SX 4 gesetzt für Temperatur 3 und Lüfter). SNMP-OID-Sensoren können
  „Unter“-Schwellen erst nach dem ersten Anlauf prüfen: Modelle ohne Lüfter melden 0 und bleiben ohne Alarm; der Lüfter
  im Satz „LANCOM 3000“ tut das jetzt (Migration 0070). Bereits angelegte Lüfter-Sensoren bleiben, wie sie sind.
- **Vorlagensatz HP 5400zl (1.0.16).** Für die Chassis 5406zl und 5412zl (ProCurve, K.15) dieselben Sensoren wie „Aruba 5400R“,
  mit Modell-Filter; an einem 5406zl gemessen. Die OIDs der Sätze „Aruba 2530“ und „Aruba 5400R“ sind damit an Geräten bestätigt (2530-48G-PoEP, 5406zl).
- **Sensor entfernen für mehrere Geräte (1.0.16).** In „Mehrere bearbeiten“ einen Sensor nach Namen an allen markierten Geräten
  löschen, wahlweise nur dort, wo er gerade kritisch ist.
- **OIDs auslesen (1.0.16).** Admins lesen im SNMP-Teil eines Geräts einen Teilbaum und laden ihn als Textdatei herunter (wie
  snmpwalk), direkt von der Zentrale oder über den Sammler (Agent ab 1.0.16). Nichts davon wird gespeichert.
- **Fehler behoben (1.0.16):** Eigene Vorlagensätze mit „Fehlversuche bis zum Alarm“ an einem Eintrag lehnte die Datenbank ab
  („Ungültige Eingabe“).
- **Keine Mengengrenzen mehr (1.0.16).** Geräte, Sensoren, SNMP-Sensoren je Gerät, Gruppen, Vorlagen und Vorlagensätze (auch
  Sensoren je Satz), Trap-Regeln, Wartungsfenster, Alarmkanäle und ihre Empfänger (Mail und SMS), API-Tokens,
  SNMP-Profile, überwachte Schnittstellen, freigegebene Netze, Alarmziele, Widgets und Seiten der Startseite sind nicht
  mehr gezählt. „Vorlage anwenden“ und „Gruppe zuordnen“ gehen für beliebig viele Geräte auf einmal. Mails an mehr als
  100 Empfänger gehen in mehreren Sendungen hinaus. Es bleiben technische Grenzen (Feldlängen, Tiefe des Gruppenbaums,
  Schutz vor zu vielen Anmeldeversuchen und Anfragen); Migration 0069. Auch interne Höchstzahlen in den Abfragen der
  Alarme, Wartung und Traps entfallen. Ein Agent nimmt ab 1.0.16 beliebig viele Sensoren, als Sammler beliebig viele
  Geräte und eigene OIDs je Gerät an; ältere Agents bekommen weiter höchstens 200 Sensoren, 500 Geräte und 32 eigene
  OIDs je Gerät (sie lehnen mehr ganz ab), die Zentrale schreibt dann eine Warnung ins Protokoll.
- **CSV-Import: Auswahl bei vorhandenen Namen (1.0.16).** Statt „Ein Gerät mit diesem Namen gibt es im Mandanten schon“ fragt
  die Vorschau je Zeile oder für alle: überspringen, aktualisieren (Adresse, Gruppe) oder löschen und neu anlegen. Nach
  dem Übernehmen lassen sich neu angelegte Geräte einzeln oder alle wieder entfernen. Keine Grenze von 500 Zeilen mehr
  (Datei bis 32 MiB).
- **Setup mit eigenem Fenster für Agent und Desktop-App (1.0.15).** `openwacht-agent-setup_<version>_<arch>.exe` richtet den
  Agent ein: Zentrale und Token mit Verbindungstest (verbraucht das Token nicht), Sensoren, Sammler, Installation mit
  Fortschritt, am Ende der Zustand des Dienstes. Das Token geht über die Standardeingabe an den Agent und steht in
  keiner Befehlszeile ([Kapitel 5](handbuch/05-agent.md#setup-unter-windows-empfohlen-ab-1015)).
  `openwacht-desktop-setup_<version>_<arch>.exe` installiert die Desktop-App für alle Benutzer nach
  `C:\Program Files\OpenWacht\Desktop`, mit Startmenü und Eintrag in „Apps und Features“; „Jetzt starten“ startet sie
  ohne Administratorrechte ([Kapitel 8](handbuch/08-alarme-und-wartung.md#desktop-app-für-windows-ab-104)). Beide
  fragen beim Start per UAC nach Administratorrechten, erkennen eine vorhandene Installation (Aktualisieren,
  Reparieren, beim Agent Neu einrichten, Entfernen), stufen nie herab, folgen der Sprache von Windows (Deutsch oder
  Englisch), hell und dunkel, bei jeder Skalierung und vollständig per Tastatur. Das MSI bleibt für GPO und Intune
  unverändert. Bei einem neuen Zertifikat warnt SmartScreen anfangs.
- **Desktop-App: „Mit Windows starten“ beim ersten Start (1.0.15).** Die Anmeldung bietet beim ersten Start je Benutzer an, die
  App mit Windows zu starten (vorbelegt an); das Setup schreibt nichts in das Profil der Benutzer.
- **Downloads (1.0.15):** Die beiden Setups stehen ganz oben als empfohlener Weg unter Windows.
- **Signieren (1.0.15):** neuer Schritt `go run ./tools/build -setup-neu` (Setups aus den signierten Programmen und dem
  signierten MSI); `authenticode.ps1` signiert jetzt elf Dateien je Release ([Kapitel 15](handbuch/15-signieren-und-verteilen.md)).
- **Downloads direkt aufrufbar (1.0.15).** Ein Link auf `/downloads`, Neuladen und „Zurück“ landeten auf dem Dashboard; jetzt
  lässt sich jede Seite der Leiste direkt aufrufen, auch künftige (ein Test prüft alle). Die Tabellen der Seite fluchten
  untereinander, Agents stehen je Art in der Reihenfolge x64, ARM64, ARMv7, ein Klick auf die Prüfsumme zeigt sie ganz,
  und der Hinweis auf die Authenticode-Signatur gilt ausdrücklich für Releases (ein eigener Bau ist nicht signiert).
- **Windows Server: Datenordner geschützt (1.0.15).** `dienst-einrichten` und der Dienst setzen die Rechte von
  `C:\ProgramData\OpenWacht` selbst (nur SYSTEM und Administratoren, nichts geerbt). Bisher erbte der Ordner von
  ProgramData Lesen für alle Benutzer des Servers; Hauptschlüssel und `zentrale.env` mit den Passwörtern der Datenbank
  waren damit für jedes Konto lesbar, das sich am Server anmelden darf. Wer 1.0.14 schon unter Windows betreibt: Dienst
  einmal neu starten und die Passwörter der beiden Datenbankrollen wechseln.
- **Dashboard am Handy (1.0.15):** Der Knopf „An Fenster anpassen“ entfällt unter 600 px (dort wirkt er nicht); der Kopf passt
  wieder in 390 px.
- **Eskalation hängt nicht mehr bei vollem Verbindungspool (1.0.15).** Das Vermerken einer verschickten Eskalation wartet
  höchstens 30 Sekunden auf eine freie Datenbankverbindung. Klappt es nicht, gilt der Versand als fehlgeschlagen und
  die Eskalation geht im nächsten Durchlauf noch einmal raus, statt den Alarmdurchlauf anzuhalten.
- **Zertifikate (1.0.15):** Die Meldung bei bald ablaufenden Zertifikaten lautet „läuft in 9 Tagen ab“ (bisher „in 9 Tage ab“).
- **Protokoll (1.0.15):** Bricht der Browser eine Anfrage ab (schneller Seitenwechsel, Neuladen), steht dafür kein Eintrag
  „interner Fehler … context canceled“ mehr mit Stufe ERROR im Protokoll der Zentrale.
- **Handbuch (1.0.15):** Die Befehle zum Kopieren in Kapitel 1, 5 und 14 nennen die Pakete von 1.0.15 (bisher 1.0.14).
- **Zweiter Faktor (1.0.15):** Die Sperre nach zehn falschen Codes in 15 Minuten hält jetzt auch gleichzeitig geschickten Codes
  stand. Bisher wurde die Sperre vor der Prüfung nur abgefragt und erst danach gezählt; viele gleichzeitige Codes kamen
  so an ihr vorbei. Jeder Versuch wird jetzt vor der Prüfung gebucht (Migration 0065).
- **Datenbank kurz weg (1.0.15):** Ist PostgreSQL kurz nicht erreichbar (Neustart, Update), meldet die Zentrale niemanden mehr
  ab. Bisher löschte sie dabei das Sitzungs-Cookie, und alle Browser und Desktop-Apps mit Konto mussten sich neu
  anmelden. Jetzt antwortet sie mit 503, die Sitzung gilt danach weiter.
- **Agent-Setup auf Englisch (1.0.15):** Die Meldungen der Eingabeprüfung (z. B. bei einem Token mit falscher Länge) erscheinen
  im englischen Setup auf Englisch. Ändert sich Zentrale oder Token nach „Verbindung prüfen“, verschwindet das alte
  Ergebnis.
- **Desktop-Setup (1.0.15):** Der Hinweis auf der Seite „Entfernt“ empfiehlt nicht mehr einen Befehl der schon entfernten App.
- **Barrierefreiheit (1.0.15):** Die Seiten Hosts, Topologie, SNMP-Profile und Wandanzeigen haben eine Hauptüberschrift für
  Screenreader.
- **Stückliste (1.0.15):** Die Go-Module stehen mit ihrer Lizenz in der Stückliste (CycloneDX).
- **Agent-Setup unter Windows (1.0.15):** Die Installation brach mit „Windows Installer meldet Fehler 1619“ ab. Das Setup hielt
  das ausgepackte MSI mit Schreibrecht offen, und Windows Installer konnte es deshalb nicht öffnen. Jetzt hält das
  Setup das Paket nach der Prüfung nur noch lesend offen (weiter gegen Ändern und Löschen gesperrt) und prüft es danach
  noch einmal.
- **Signieren unter Windows 11 mit Smart App Control (1.0.16):** `authenticode.ps1` brach nach den Programmen ab, weil Windows
  das mit `go run` gebaute Werkzeug im Temp-Ordner blockierte. Das Skript baut Bau- und Signierwerkzeug jetzt einmal,
  signiert beide und benutzt sie für alle weiteren Schritte; am Ende nennt es die Befehle für die Update-Signaturen.
- **Update-Signaturen (1.0.16):** `tools/signieren` überspringt Agents, die sich nicht selbst aktualisieren (armv7, Windows auf
  ARM), mit einem Hinweis, statt bei ihnen abzubrechen. Bisher fehlte nach dem Befehl aus Kapitel 15 die Signatur des
  Windows-Agents. Kapitel 15 nennt die drei Agents und alle vier `SHA256SUMS` ausdrücklich.
- **API-Tokens entfernen (1.0.16):** Widerrufene und abgelaufene Tokens lassen sich mit „Entfernen“ endgültig aus der Liste
  nehmen; das Konto des Tokens geht mit, das Audit-Log behält den Eintrag (`api_token.entfernt`). Gültige Tokens erst
  widerrufen (Migration 0066, [Kapitel 11](handbuch/11-api-tokens.md)).
- **Agent-Setup: Ordner wählen (1.0.16).** Unter „Dateien und Ordner“ öffnet **Ordner hinzufügen …** die Ordnerauswahl von
  Windows; der Ordner kommt mit Komma an die Liste, doppelte nicht ([Kapitel 5](handbuch/05-agent.md)).
- **Agent-Setup: Port der Zentrale (1.0.16).** Fehlt in der Adresse der Port (z. B. die Adresse der Weboberfläche
  `https://openwacht.firma.de/`), ergänzt das Setup den Agent-Port `:8444`. Bisher meldete der Verbindungstest dann
  „Zertifikat passt nicht zum Token“.
- **Hostliste: Version des Agents (1.0.16).** Die Zeile eines Hosts nennt die Version seines Agents („Agent 1.0.15 meldet sich“),
  ältere als die Zentrale mit „(älter)“; im Detail steht „älter als die Zentrale“ bei der Version.
- **Einstellungen › Sicherungen (1.0.16):** Die Liste zeigt die letzten drei Sicherungen, ältere zum Aufklappen, dazu den Platz,
  den die vorhandenen Sicherungen zusammen belegen, und den freien Platz mit Schätzung, für wie viele weitere
  Sicherungen er reicht (Warnung ab 90 % oder unter drei).
- **Verwaltung neu aufgeteilt (1.0.16).** Statt „Benutzer und Mandanten“ mit sechs Reitern und „Downloads“ daneben stehen in der
  Seitenleiste **Mandanten**, **Benutzer und Zugänge** (Benutzer, API-Tokens, Anmeldung AD/SSO) und **Agents** (Tokens,
  Updates, Downloads); in der Desktop-App ebenso. Alte Adressen (`/verwaltung/…`, `/downloads`) führen auf die neue Stelle.
- **Agent-Updates bei Agents vor 1.0.0 (1.0.16):** Statt „wird beim nächsten Melden aktualisiert“ steht dort, dass sie einmal
  das MSI bzw. Paket von Hand brauchen; sie kennen meist noch keinen Update-Schlüssel.
- **SNMP: Verkehr mit 32-Bit-Zählern (1.0.16).** Kann ein 32-Bit-Zähler zwischen zwei Abfragen mehrfach überlaufen (schnelle
  Ports ohne 64-Bit-Zähler), war der Verkehr still zu niedrig. Jetzt steht er als Untergrenze mit „≥“ und Hinweis da
  ([Kapitel 6](handbuch/06-snmp.md)).
- **Abgelehnte Meldungen sichtbar (1.0.16):** Lehnt die Zentrale die Meldung eines Agents ab (meist: Uhr falsch), steht der Grund
  beim Host, z. B. „Uhr des Agents geht 20 Min. vor“, statt nur „meldet sich nicht“ (Migration 0067).
- **Agent bei Ausfall der Zentrale (1.0.16):** Die Ergebnisse der Sensoren schickt er mit wachsendem Abstand (bis 5 Minuten)
  statt alle 5 Sekunden und warnt einmal, danach höchstens stündlich; nach dem Ausfall ein Hinweis „wieder gesendet“.
- **Protokoll der Zentrale (1.0.16):** Schließt eine Gegenstelle die Verbindung vor dem TLS-Handshake (TCP-Sensor oder Scanner
  auf den Port der Zentrale), steht das nur noch im Debug-Protokoll statt bei jedem Lauf als „TLS handshake error“.
- **Datenbank (1.0.16):** Keine Funktion mit SECURITY DEFINER ist mehr für PUBLIC ausführbar (Migration 0068; betraf 21
  Trigger-Funktionen, wirkungslos, aber unordentlich). Ein Test hält das fest.

## 1.0.14

- **Seite „Downloads“.** Alle Agents (Windows, Linux, macOS, FreeBSD), die MSI, die Desktop-App und die Agent-Pakete
  liegen auf der Zentrale selbst und kommen mit jedem Update der Zentrale neu mit; herunterladen geht ohne Internet.
  Angeboten wird nur, was zur mitgelieferten Prüfsumme passt. Für alle angemeldeten Benutzer
  ([Kapitel 5](handbuch/05-agent.md#von-der-zentrale-laden)). Das Paket der Zentrale wird dadurch größer (rund 70 MB).
- **Agents kommen mit dem Update der Zentrale.** Signierte Agents im Paket legt die Zentrale beim Start selbst unter
  „Agent-Updates“ ab, ohne Hochladen von Hand. Mit „Automatisch übernehmen“ aktualisieren sich die Agents beim nächsten
  Melden ([Kapitel 12](handbuch/12-agent-updates.md)).
- **Docker.** Die Zentrale als Image (ohne root) mit `docker compose` und PostgreSQL 17; Vorlage in `deploy/docker`
  ([Kapitel 1](handbuch/01-installation.md#docker)).
- **Windows Server.** Die Zentrale als Windows-Dienst (`dienst-einrichten`), als ZIP mit den Downloads; Ping unter
  Windows über IPv4 ([Kapitel 1](handbuch/01-installation.md#windows-server-ab-1014)). Noch nicht auf echtem Windows
  Server geprüft.
- **Befehl `dienst`** für den Betrieb ohne systemd: legt den Hauptschlüssel an, migriert, startet und zeigt den Link
  zum Einrichtungsassistenten.
- **Größere Pakete hochladen:** Das Update der Zentrale aus der Oberfläche und die Downloads haben 15 Minuten Zeit.
- **Signieren:** `authenticode.ps1` baut nach dem Signieren das Paket der Zentrale neu (`-pakete-neu`), damit die
  Downloads signiert sind; ein Release braucht sieben Signaturen.

## 1.0.13

- **Vorlagensätze für Aruba:** „Aruba 2530“, „Aruba 2930“ und „Aruba 5400R“ für Switche mit ArubaOS-Switch über SNMP:
  CPU, freier Speicher, Zustand von Lüftern, Netzteilen und Temperatur, PoE über alle Karten oder Stack-Mitglieder,
  LLDP-Nachbarn und Firmware; 2930 und 5400R mit Temperatur, 5400R mit Netzteilen
  ([Kapitel 7](handbuch/07-sensoren-und-vorlagen.md)). Die OIDs stammen aus der Doku von HPE; bitte an den eigenen
  Geräten prüfen.
- **Bild der Ports für Chassis und Stacks:** Ein Chassis mit Karten (5400R, Slots A bis F) und ein Stack (2930) zeigen
  jede Karte oder jedes Mitglied als eigene Zeile; die Ports heißen wie am Gerät („C7“, „2/14“), ein freier Slot
  erscheint als Blende. PoE erscheint im Bild jetzt auch bei mehreren PoE-Gruppen ([Kapitel 6](handbuch/06-snmp.md)).
- **Bauergebnis je Betriebssystem in einem Ordner.** `tools/build` legt die Dateien nach `dist/linux`, `dist/windows`,
  `dist/darwin` und `dist/freebsd`, jeder Ordner mit eigener `SHA256SUMS` (Dateinamen ohne Pfad, wie bisher) und
  eigener Stückliste. Signiert wird je Ordner; `authenticode.ps1` nimmt `dist\windows`, `paket-bauen.sh` findet
  `dist/linux` selbst.
- **Windows-Agent mit Programmsymbol** (wie die Desktop-App).
- **Bau unter Windows:** `web/src/widgets.ts` heißt `widgetModell.ts`; neben `Widgets.tsx` brach der Bau der
  Oberfläche unter Windows ab.
- **Alarmdurchlauf ohne zweite Verbindung.** Der Durchlauf las die Platten-Prognose und die sammelnden Kanäle über eine
  zweite Verbindung aus dem Pool, während er die erste in seiner Transaktion hielt. Bei kleinem oder ausgelastetem Pool
  wartete er dabei auf sich selbst (die Prognose brach nach 30 Sekunden ab). Die Prognose wird jetzt vor der Transaktion
  erneuert, die Kanäle liest der Durchlauf in ihr.
- **Unterpfad.** Zentrale und Oberfläche laufen auch unter einem Pfad wie `https://beispiel.de/openwacht/`; die
  Basis-URL bestimmt ihn. Cookies gelten dann nur für diesen Pfad.
- **Klick-Demo als echtes Programm** (`demo/`, siehe `demo/LIESMICH.md`): die Zentrale als WebAssembly mit PostgreSQL
  (PGlite) im Browser, Agents und Gegenstellen simuliert.
- **Windows-Download:** Der Fingerabdruck des Code-Signing-Zertifikats (Certum, gültig bis 28.11.2027) steht in
  `internal/update/authenticode.txt`; Agent, Desktop-App und MSI sind ab dieser Version signiert
  ([Kapitel 15](handbuch/15-signieren-und-verteilen.md)).

## 1.0.12

- **LLDP-Nachbarn ins Monitoring aufnehmen.** Im Bild der Ports (Einzelheiten eines Ports) und im Netzbild der Seite
  Topologie lässt sich ein Nachbar, der noch kein Gerät in OpenWacht ist, per Klick aufnehmen: Name und Adresse kommen
  aus LLDP, das neue Gerät landet in Mandant und Gruppe des Switches, auf Wunsch mit dem Switch als Elterngerät und
  einem Ping-Sensor; danach öffnet es sich. Ist der Nachbar schon ein Gerät, öffnet ein Klick auf seinen Namen dieses
  Gerät ([Kapitel 6](handbuch/06-snmp.md)).
- **Verwaltungsadresse der Nachbarn.** Die SNMP-Abfrage liest zusätzlich die Adresse, die ein Nachbar per LLDP meldet
  (IPv4 bevorzugt, sonst IPv6). Über einen Sammler braucht das den Agent 1.0.12.
- **Die Oberfläche führt nach einer Aktion.** Öffnet ein Knopf einen Bereich außerhalb des sichtbaren Teils (etwa
  „Anwenden“ bei einer Vorlage oder einem Vorlagensatz, „Host hinzufügen“, „Bearbeiten“), rollt die Seite dorthin, und
  das erste Feld hat den Fokus. Esc schließt den Bereich, danach steht der Blick wieder beim Knopf, der ihn geöffnet
  hat; ebenso nach „Anlegen“ oder „Abbrechen“. Fehlermeldungen bleiben beim Rollen oben unter der Kopfleiste sichtbar.
  Nur direkt nach einem Klick oder einer Taste; was durch Aktualisieren erscheint, bewegt nichts.
- **Vorlagensatz direkt am Gerät:** Im Reiter „Sensoren“ legt „+ Vorlagensatz“ einen Satz für dieses Gerät an.
- **Mehrere Geräte bearbeiten:** Unter Hosts „Mehrere bearbeiten“: Geräte markieren und für alle zusammen eine Vorlage
  oder einen Vorlagensatz anwenden, eine Wartung setzen oder beenden oder sie einer Gruppe zuordnen
  ([Kapitel 4](handbuch/04-hosts.md#mehrere-geräte-bearbeiten)).
- **Bestätigung nach Aktionen:** Unten erscheint kurz, was passiert ist („Sensor angelegt“, „Wartung für 3 Geräte
  gesetzt“).
- **Warnung vor ungespeicherten Eingaben** beim Wechsel der Seite und beim Schließen des Fensters.
- **Schnellsuche:** Ohne Suchbegriff stehen die zuletzt geöffneten Geräte oben (nur in diesem Browser gemerkt).
- **Kleinigkeiten:** „Host hinzufügen“ ist als Hauptaktion hervorgehoben; Laufzeiten ohne „0 Std.“ vorweg; der Zustand in
  der Sensortabelle am Gerät bricht seltener um; der Hash im Audit-Log ist kleiner gesetzt.
- **API:** `POST /api/v1/mandanten/{id}/geraete` nimmt `abhaengig_von` an (Elterngerät im selben Mandanten).
- **Vorlagensatz „LANCOM 3000“** ohne den Sensor „STP letzter Wechsel“ aus 1.0.11. Ein schon angelegter Sensor dieses
  Namens bleibt am Gerät; wer ihn nicht will, löscht ihn im Reiter „Sensoren“.

## 1.0.11

- **Netzbild auf der Seite Topologie.** Über den Bäumen der Abhängigkeiten zeigt die Seite, welche Geräte miteinander
  verbunden sind, so wie sie es per LLDP melden: Geräte als Karten mit Zustand, Linien mit den Ports an beiden Enden,
  dicke Linien für mehrere Verbindungen. Ein Klick öffnet das Gerät. Nachbarn ohne Gerät in OpenWacht stehen grau
  darunter. Einzurichten ist nichts ([Kapitel 4](handbuch/04-hosts.md#topologie)).
- **Bild der Ports:** Ports mit weniger als 1 Gbit/s tragen ein Dreieck als Hinweis; die Einzelheiten nennen, seit
  wann ein Port verbunden oder getrennt ist.
- **Vorlagensatz „LANCOM 3000“** mit dem Sensor „STP letzter Wechsel“. Wer den Satz schon angewendet hat, wendet ihn
  erneut an.
- **Laufzeiten lesbar.** Ein SNMP-OID-Sensor, der eine Dauer misst, zeigt sie als Stunden, Minuten und Sekunden, etwa
  „26 Std. 14 Min. 5 Sek.“ statt „9444500“; die Meldung nennt die Schwelle genauso („Laufzeit über 26 Std. 0 Min.
  0 Sek.“). Das gilt für die Laufzeit des Systems (`hrSystemUptime`, `sysUpTime`), also auch für „Citrix VDA: Neustart
  verpasst (SNMP)“, und für jeden Sensor mit der Einheit „s“. Vorhandene Sensoren zeigen es nach der nächsten Abfrage
  von selbst; die Schwellen bleiben, wie sie eingetragen sind.
- **Nachbar je Port.** Die SNMP-Abfrage liest die LLDP-Nachbarn eines Geräts. In den Einzelheiten eines Ports im Bild
  der Ports steht unter „Nachbar (LLDP)“, welches Gerät an diesem Port hängt und an welchem seiner Ports, etwa
  „sw-keller, Port GigabitEthernet 1/24“. Gelesen werden nur Name und Port des Nachbarn, je höchstens 64 Zeichen,
  ohne Verlauf ([Kapitel 6](handbuch/06-snmp.md)). Über einen Sammler braucht das den Agent 1.0.11.

## 1.0.10

Korrekturen und eine Ergänzung bei den Ausnahmen. Das Update bringt die Migration 0063 mit.

- **Seite „Hosts“ lädt schneller.** Die Seite wartete bei jedem Laden und danach alle 15 Sekunden auf die Prognose der
  Platten. Diese Abfrage rechnet über 30 Tage Stundenwerte und wird mit dem Bestand langsamer. Die Liste erscheint
  jetzt, ohne auf sie zu warten; die Prognose kommt daneben und wird alle 5 Minuten erneuert.
- **Prognose liest weniger Rohwerte.** Für die laufende Stunde las die Abfrage die Rohwerte des ganzen Tages und
  verwarf fast alle. Sie liest jetzt nur noch die Werte seit dem letzten verdichteten Stand.
- **Ausgenommene Werte ganz entfernen.** Eine alte SnapMirror-Beziehung oder ein anderer Wert einer Quelle (SNMP,
  Proxmox, NetApp, XenServer …) stand nach „Ausnehmen“ weiter grau in jeder Liste. Am Gerät im Reiter „Sensoren“ gibt
  es dafür jetzt „Entfernen“: beim Ausnehmen als Haken „Auch aus allen Listen entfernen“, bei schon ausgenommenen
  Werten als eigener Knopf. Der Wert steht dann nicht mehr bei den Sensoren, im Dashboard und auf Wandanzeigen. Löschen
  lässt er sich nicht, weil das Gerät ihn weiter meldet; unter der Tabelle steht deshalb „Entfernte Werte“ mit
  Begründung und „Wieder überwachen“. Rechte wie beim Ausnehmen, im Audit-Log als `sensor.entfernt`
  ([Kapitel 19](handbuch/19-anbindungen.md)).
- **Sensoren zeigen den gelesenen Wert.** Ein Sensor mit Schwellen meldete in den Listen nur „Wert im Rahmen“, der Wert
  selbst stand allein in den Einzelheiten. Jetzt steht er vor der Meldung, etwa „1500 RPM · Wert im Rahmen“ oder
  „12 ms · erreichbar“: am Gerät unter „Sensoren, letzte 24 Stunden“, im Reiter „Sensoren“, auf der Seite „Alarme“ und
  in den Widgets des Dashboards. Die API nennt ihn unter `/api/v1/sensoren` als `messwert`. Die Desktop-App zeigt ihn
  noch nicht.
- **Bild der Ports am Switch.** Ein Gerät mit SNMP und mindestens acht physischen Ports zeigt über der Tabelle der
  Schnittstellen seine Ports in zwei Reihen wie auf der Frontplatte, ungerade oben, gerade unten, Uplinks rechts
  abgesetzt. Jeder Port trägt seinen Zustand als Form und Farbe: verbunden, nicht verbunden, nicht verbunden und
  überwacht, abgeschaltet. Ein Klick zeigt darunter Name, Status, Geschwindigkeit, Verkehr mit Verlauf und neue Fehler
  und den Schalter „Überwachen“ ([Kapitel 6](handbuch/06-snmp.md)).
- **PoE je Port.** Meldet das Gerät die PoE-Tabelle (POWER-ETHERNET-MIB), zeigt das Bild, welche Ports Strom liefern
  oder einen PoE-Fehler haben. In den Einzelheiten eines Ports legt „PoE-Sensor für diesen Port anlegen“ einen Sensor
  an, der kritisch wird, sobald der Port keinen Strom mehr liefert. Die Zuordnung gilt für Geräte mit einer
  PoE-Gruppe, bei denen die Nummer des PoE-Ports dem Index der Schnittstelle entspricht; über einen Sammler braucht
  das den Agent 1.0.10.
- **Text des Geräts anzeigen.** Ein SNMP-OID-Sensor kann den Text einer OID selbst als Messwert zeigen, etwa die
  Firmware-Version. Das ist eine Ausnahme von der Regel, dass von Texten nur ein Prüfwert gespeichert wird: Sie gilt
  nur für Sensoren, an denen jemand den Haken setzt, für den zuletzt gelesenen Text und höchstens 50 Zeichen
  ([Kapitel 7](handbuch/07-sensoren-und-vorlagen.md)). Über einen Sammler braucht das den Agent 1.0.10.
- **Vorlagensatz „LANCOM 3000“** zählt zusätzlich die LLDP-Nachbarn und zeigt die Firmware-Version. Wer den Satz schon
  angewendet hat, wendet ihn erneut an; vorhandene Sensoren bleiben.
- **Handbuch** nennt wieder die aktuelle Version, auch in den Beispielnamen der Pakete.

## 1.0.9

Nur Korrekturen, keine neuen Funktionen.

- **Desktop-App lädt Windows-DLLs nur noch aus dem Systemordner.** Bisher suchte Windows `msimg32.dll`, `dwmapi.dll` und
  `uxtheme.dll` zuerst im Ordner der App: Eine gleichnamige Datei neben `openwacht-desktop.exe`, etwa im Ordner
  Downloads, wäre beim Start geladen worden. Die Datei gehört trotzdem in einen eigenen Ordner
  ([Kapitel 8](handbuch/08-alarme-und-wartung.md#desktop-app-für-windows-ab-104)).
- **Desktop-App: Adressen erst im Aufruf an Windows übergeben.** An 20 Stellen ging die Adresse einer Variablen über
  eine Hilfsfunktion als Zahl an Windows. Go hält die Variable dann nicht fest: Zog der Stack während des Aufrufs um,
  schrieb Windows an die alte Stelle. Möglich waren seltene Abstürze oder eine verlorene Fensternachricht.
- **Desktop-App: Pfade und Texte abgesichert.** Anfragen und „Im Browser öffnen“ nehmen nur Pfade an, die mit `/`
  beginnen; so wird aus Adresse und Pfad nie ein anderer Host. Ein Nullzeichen in einem Text beendet ihn, statt dass
  Windows einen leeren Zeiger bekommt.

## 1.0.8

- **Zahl aus Text:** Ein SNMP-OID-Sensor liest eine Zahl aus einem Text des Geräts: die erste, die n-te oder die Zahl
  nach einem Text („1500RPM“ → 1500; „100ms:52%, 1s:57%, 10s:50%“ nach „10s:“ → 50). Gespeichert wird nur die Zahl,
  nie der Text. Über einen Sammler braucht das den Agent 1.0.8
  ([Kapitel 7](handbuch/07-sensoren-und-vorlagen.md#zahl-aus-text-faktor-und-einheit)).
- **Faktor und Einheit** für SNMP-OID-Sensoren, auch für Spalten: „810“ in Zehntel-Watt wird mit Faktor 0,1 und Einheit W
  zu „81 W“; Schwellen gelten auf den umgerechneten Wert.
- **Vorlagensatz „LANCOM 3000“** für Switche der Serie GS-3000 mit LCOS SX 4.x: Temperaturen, Lüfter, CPU und PoE über
  SNMPv3, gemessen an einem GS-3628XUP.

## 1.0.7

- **Dashboard frei anpassbar:** Jedes Widget hat eine freie Breite (2 bis 12 Spalten) und Höhe (1 bis 6 Reihen), zum
  Ziehen an der Ecke oder über ⚙; dazu eigene Titel, jede Art beliebig oft (bis 60 Widgets), „verdoppeln“ und bis zu
  acht benannte Seiten als Reiter. Neue Widgets: Zertifikate, Wartung, Einzelner Sensor, Uhr und Notiz. Alte Layouts
  bleiben, wie sie sind ([Kapitel 4](handbuch/04-hosts.md#dashboard-und-wandanzeige)).
- **Dashboard passt sich dem Fenster an:** Das Raster richtet sich nach seinem eigenen Platz (12, 6 oder 1 Spalte) statt
  nach festen Bildschirmbreiten. „⤢ An Fenster anpassen“ verteilt die Höhe des Fensters auf die Reihen, das Dashboard
  passt dann ohne Rollen auf den Bildschirm; die Wahl gilt je Browser.
- **Desktop-App mit demselben Dashboard:** Die App zeigt das Layout deines Kontos mit allen Widgets, Seiten und „An
  Fenster anpassen“ und lässt es bearbeiten (Menü „Ändern“ am Widget). Sie ersetzt die feste Ansicht aus Sonne und
  Übersicht; ein Klick auf ein Gerät öffnet weiter die Sonne mit den Sensoren daneben. Mit API-Token zeigt sie das
  Standard-Layout ([Kapitel 8](handbuch/08-alarme-und-wartung.md)).
- **Sonnendiagramm und Wandanzeige kürzen Namen seltener:** Fehlen einem Namen nur wenige Zeichen, wird seine Schrift
  um bis zu ein Fünftel kleiner und der Name bleibt ganz. Bisher stand dort etwa „Garage Feuerwe…“, obwohl die drei
  Punkte so viel Platz brauchen wie die zwei gekürzten Buchstaben. Gilt im Web, auf der Wandanzeige und in der
  Desktop-App.
- Migration 0062 (läuft beim Update von selbst).

## 1.0.6

- **Kalte Zweitinstanz als geführter Ablauf:** `openwacht-zentrale zweitinstanz -einrichten -quelle <Ordner>` auf einem
  zweiten Rechner; ein Timer spielt jede neue Sicherung der Hauptinstanz ein und prüft sie (Hauptschlüssel, Schema-Stand,
  Audit-Kette), `-umschalten` macht die Zweitinstanz mit einem Befehl zur Zentrale. Die Sicherungen kopiert der Betreiber
  selbst in den Ordner; OpenWacht holt nichts über das Netz ([Handbuch Kapitel 16](handbuch/16-betrieb-und-skalierung.md#ausfallkonzept-kalte-zweitinstanz)).
- **SSO: Signatur des ID-Tokens geprüft:** zusätzlich zur geprüften TLS-Verbindung zum Token-Endpunkt gegen die
  Schlüssel des Identity Providers (JWKS), nur RS256 und ES256, mit Zwischenspeicher und Schlüsselwechsel beim IdP.
  **Vor dem Update prüfen:** Ein IdP, der ID-Tokens mit HS256 oder PS256 signiert, wird danach abgelehnt
  ([Kapitel 10](handbuch/10-ad-und-sso.md#firmen-login-per-oidc-keycloak-adfs-entra-id)).
- **Offline-Paket mit Zusatzpaketen:** `paket-bauen.sh -zusatz realmd,sssd,adcli,…` nimmt weitere Debian-Pakete samt
  Abhängigkeiten auf, z. B. für den Beitritt zur Domäne ohne Internet; `installieren.sh` installiert sie mit
  ([Kapitel 14](handbuch/14-betrieb-ohne-internet.md#zusatzpakete-z-b-für-den-beitritt-zur-domäne)).
- **Beschriebene API:** `docs/api/openapi.json` (OpenAPI 3.1) für die 21 lesenden Endpunkte, die ein API-Token mit der
  Rolle Leser nutzen darf; liegt auch im Paket unter `/usr/share/doc/openwacht-zentrale/`. Ein Test prüft die Datei
  gegen den Code ([Kapitel 11](handbuch/11-api-tokens.md#beschreibung-der-api-openapi)).
- **Schnellsuche:** Strg+K (⌘K) bzw. „Suchen“ oben rechts sucht über Geräte, Sensoren, Mandanten und Seiten, mit
  Pfeiltasten und Enter ([Kapitel 4](handbuch/04-hosts.md)).
- **Wandanzeige im Vollbild:** Knopf bzw. Taste F; Ansicht „Alle Namen“ (Taste N, auch als `?ansicht=namen` in der
  Adresse) zeigt nur das Sonnendiagramm mit jedem Gerät beschriftet; Zeiger und Knöpfe verschwinden nach drei Sekunden
  ([Kapitel 4](handbuch/04-hosts.md#dashboard-und-wandanzeige)).
- **Geräte in einen anderen Mandanten verschieben:** im Menü des Geräts, für Admins beider Mandanten. Agent, Abfragen,
  Sensoren, Alarme und Verlauf ziehen mit, der Agent braucht keine neue Registrierung; Gruppe, Abhängigkeiten,
  Wartungsfenster und nicht geltende Kennfarben fallen weg ([Handbuch Kapitel 4](handbuch/04-hosts.md#in-einen-anderen-mandanten-verschieben)).
- **Citrix:** Abfrage des Monitor Service einer Citrix-Site (OData, Windows-Anmeldung, nur HTTPS, nur lesend): nicht
  registrierte VDAs mit Namen und fehlgeschlagene Verbindungen der letzten Stunde je Fehlerart, nie Benutzer
  ([Kapitel 19](handbuch/19-anbindungen.md#citrix-monitor-service-odata)). Bisher nur gegen eine nachgebaute Gegenstelle
  getestet, noch nicht gegen einen echten Delivery Controller.
- **Meldungen bei verdächtigen Anmeldungen:** Mail an das Konto bei einer Anmeldung von einem neuen Rechner; bei Sperren
  nach Fehlversuchen und bei Notfall-Befehlen auf der Zentrale auch an den Betreiber. Braucht den eingerichteten
  Mailversand ([Kapitel 3](handbuch/03-mandanten-und-rollen.md)).
- **Zweiter Faktor kontoweit gebremst:** Zehn falsche Codes binnen 15 Minuten sperren die Anmeldung mit Code für
  15 Minuten, egal von wie vielen Rechnern; Passkeys gehen weiter.
- **Notfall-Befehl `passwort-setzen`:** neues Passwort für ein lokales Konto auf der Zentrale, z. B. wenn das einzige
  Admin-Passwort verloren ist ([Kapitel 3](handbuch/03-mandanten-und-rollen.md)).
- **Automatische Windows-Dienste:** Dienste, deren Einstellungen der Agent nicht lesen darf, werden nicht mehr still
  übersprungen; die Meldung nennt ihre Zahl, steht einer davon, gibt es eine Warnung. Braucht den Agent 1.0.6.
- **Konten löschen:** gesperrte Konten löscht OpenWacht 90 Tage nach dem Sperren, vorher von Hand; das Audit-Log bleibt
  ([Kapitel 3](handbuch/03-mandanten-und-rollen.md#konten-sperren-und-löschen)).
- **Oberfläche aufgeräumt:** Dashboard-Widget „Zustand“ neu (Zahlen je Zustand statt Sechsecke; Probleme bleiben auch
  unter vielen OK-Sensoren sichtbar); Gruppen unter Hosts ab Werk zugeklappt, mit „Alle aufklappen“; Sensor-Vorlagen mit
  Suche, Abschnitten zum Zuklappen und nach Ort und Art geordnet, lange Hinweise gekürzt.
- **Desktop-App mit eigenem Fenster wie die Weboberfläche:** Start der Datei oder Linksklick aufs Symbol öffnet ein
  Fenster ohne Browser, aufgebaut wie die Weboberfläche: Seitenleiste mit Mandantenwahl, „mit Untermandanten“ und den
  Piktogrammen des Webs, Kopf mit Brotkrumen und Suche, Darstellung wie System, hell oder dunkel. Das **Dashboard**
  zeigt dauerhaft das Sonnendiagramm wie im Web (Fugen, Namen entlang des Bogens) und daneben Geräte je Zustand und
  „Aktuell“; ein Klick auf ein Gerät öffnet daneben seine Sensoren. **Kennfarben** färben Sonne, „Aktuell“ und
  Sensorliste wie in der Wandanzeige („Rot gewinnt immer“). **Jeder Punkt der Seitenleiste ist eine Seite der App:**
  Hosts (Baum und Gerät), Topologie, Zertifikate, Alarme, Berichte (mit PDF in den Ordner Downloads), Sensor-Vorlagen
  mit Kennfarben, SNMP-Profile, Wandanzeigen, Wartung sowie Benutzer und Mandanten mit allen Reitern (Benutzer,
  Agent- und API-Tokens, Agent-Updates, Anmeldung über AD und SSO), jeweils mit Anlegen, Ändern und Löschen wie im
  Web. Im Browser bleiben nur Formulare für Wartungsfenster und „hängt ab von“, Alarmwege, Einstellungen und das eigene
  Konto. Mit einem API-Token der Rolle **Operator** lassen sich Geräte und Sensoren anlegen, ändern, löschen,
  pausieren, jetzt abfragen, in Wartung setzen und Alarme bestätigen; mit **Leser** nur ansehen. Angemeldet wird in einem eigenen Fenster statt in der Konsole,
  „Abmelden“ steht unten in der Seitenleiste. **Anmeldung wie im Browser:** mit E-Mail, Passwort und Code aus der
  Authenticator-App führt die App dieselbe Sitzung wie der Browser und darf genau, was das Konto darf, auch als Admin,
  mit frischem Code für heikle Änderungen; die Sitzung lebt nur im Speicher. Das API-Token bleibt als zweiter Weg für
  Rechner, die nur im Infobereich wachen. Die Zentrale ändert sich dafür nicht. Dazu: ein Klick öffnet nicht mehr
  zwei Tabs, „Mit Windows starten“ meldet, ob es geklappt hat, der Autostart startet nur ins Infobereich, und die Datei
  trägt Programmbeschreibung, Version und das Bildzeichen
  ([Kapitel 8](handbuch/08-alarme-und-wartung.md#fenster-wie-die-weboberfläche-ab-106)). Unter Wine getestet, auf
  echtem Windows noch nicht. Die Stückliste führt die eingebetteten Schriften (TTF) mit.
- **Signieren unter Windows vorbereitet:** `tools/signieren/authenticode.ps1` signiert mit dem Zertifikat aus Certum
  SimplySign Agent und Desktop-App, baut die MSI aus den signierten Agents neu, signiert sie, berechnet
  `SHA256SUMS` neu und prüft alles ([Kapitel 15](handbuch/15-signieren-und-verteilen.md)). Die Dateien von 1.0.6
  sind noch unsigniert, bis das Zertifikat ausgestellt ist.
- **Agent-MSI mit Assistent:** Per Doppelklick führt das MSI durch Zentrale, Token, Sensor-Freigaben (Dienste,
  automatische Dienste, Prozesse, Dateien mit Ordnern, Leistungsindikatoren, Hyper-V) und Sammler-Netze, mit Prüfung
  der Eingaben und eigenem Kopf in Nachtblau. Still per GPO/Intune gehen dieselben Freigaben über die neuen
  Eigenschaften `SENSOREN`, `ORDNER`, `INDIKATOREN` und `NETZE`; `paket-einrichten` kennt dafür `-arten`, `-ordner`,
  `-indikatoren` und `-netze`. Ist schon ein Agent installiert, fragt das MSI zuerst: Aktualisieren, Neu einrichten
  (neues Token ersetzt die Registrierung, `paket-einrichten -wahl neu`) oder Entfernen (wahlweise samt Registrierung,
  `paket-entfernen -registrierung 1`). Die Einrichtung schreibt Ausgabe und Fehler in die Ereignisanzeige (Quelle
  `openwacht-agent`), richtet den Dienst vor der Registrierung ein (ein Fehler kostet kein Token), räumt nach einer
  gescheiterten Registrierung auf und benennt die Ursache (Name, Verbindung, TLS, Zertifikat, Antwort). Behoben: Die
  Tabelle ServiceControl startete den Dienst statt ihn vor einem Update anzuhalten. Texte im MSI dürfen jetzt Umlaute
  enthalten (Codepage 1252)
  ([Kapitel 5](handbuch/05-agent.md#msi-unter-windows-doppelklick-gpo-intune)). Unter Wine getestet, auf echtem
  Windows noch nicht.
- **Alarm erst nach 3 Fehlschlägen, je Sensor einstellbar:** Sensoren melden „kritisch“ jetzt nach 3 statt 2
  Fehlschlägen in Folge, damit kurze Aussetzer (Neustart, verlorenes Paket) keinen Alarm auslösen. Am Sensor, in eigenen
  Vorlagen und Vorlagensätzen lässt sich „Alarm nach“ von 1 (sofort) bis 10 setzen, im Web und in der Desktop-App;
  die API kennt dafür `fehlversuche` und zeigt die geltende Zahl als `fehlversuche_gilt`. Warnungen gehen weiter
  sofort raus ([Kapitel 7](handbuch/07-sensoren-und-vorlagen.md#sensoren)).
- **Neustart-Meldung ruhiger:** Ein Neustart wird nur noch gemeldet, wenn das Gerät davor mindestens 27 Stunden lief;
  geplante nächtliche Neustarts (Citrix-Worker, Terminalserver) melden nichts mehr. SNMP liest dafür die Laufzeit des
  Rechners (`hrSystemUptime`) statt nur die des SNMP-Dienstes, so löst ein Neustart allein des SNMP-Dienstes keine
  Meldung mehr aus. Gilt auch für Proxmox, NetApp, XenServer und FRITZ!Box
  ([Kapitel 6](handbuch/06-snmp.md#snmp-an-einem-gerät)). Für die Rechnerlaufzeit über einen Sammler braucht dieser den
  Agent 1.0.6.
- Beim Anlegen eines Benutzers lautet die Meldung für eine vergebene Adresse immer gleich; höchstens 20 solcher
  Ablehnungen je Admin und Stunde.
- Die Warnung beim Start ohne Alarmziele nennt richtig, was gesperrt ist (Mail geht weiter).
- Kennfarben: Der Vorschlag Braun (#8a5a2b) hatte auf dunklem Grund nur 2,9:1 Kontrast und fiel durch die eigene
  Prüfung; jetzt #9a6530 (3,5:1 dunkel, 4,9:1 hell).
- Migrationen 0056 bis 0061 (laufen beim Update von selbst).

## 1.0.5

- **Sensor „Automatische Windows-Dienste“:** ein Sensor prüft alle Dienste mit Starttyp „Automatisch“ und meldet die
  Namen der gestoppten. Dienste mit Auslöser zählen nicht, verzögert startende erst 15 Minuten nach dem Systemstart;
  Ausnahmen je Name oder mit `*`. Braucht den Agent 1.0.5 und die Freigabe `-arten autodienste`
  ([Handbuch Kapitel 7](handbuch/07-sensoren-und-vorlagen.md#automatische-windows-dienste)).
- **Zertifikate:** neue Seite mit allen TLS-Zertifikaten, sortiert nach Ablauf, mit Filtern „bald fällig“ und „mit
  Problem“ ([Kapitel 4](handbuch/04-hosts.md#zertifikate)).
- **Härtung (Hinweise aus dem Pentest):** Grenzen je Benutzer (8 Anfragen gleichzeitig, 1200 je Minute) und
  `statement_timeout` von 60 Sekunden für Abfragen von Benutzern und Wandanzeigen; Meldungen eines Agents auch in der
  Datenbank begrenzt; eine Wandanzeige liest in der Datenbank nur noch offene Alarme
  ([Kapitel 17](handbuch/17-haertung.md)).
- Migrationen 0054 und 0055 (laufen beim Update von selbst). Agents nur für den neuen Sensor aktualisieren.

## 1.0.4

- **Update der Zentrale in der Oberfläche:** Einstellungen → Update der Zentrale (Betreiber, mit Zweitfaktor). Paket,
  `SHA256SUMS` und `SHA256SUMS.sig` hochladen; die Zentrale prüft Signatur, Prüfsumme, Plattform und Version, ein
  getrennter Dienst mit root-Rechten prüft noch einmal und installiert mit apt. Nur bei Installation als
  Debian-Paket; das Update **auf** 1.0.4 selbst noch von Hand ([Handbuch Kapitel 1](handbuch/01-installation.md)).
- **Agent-Updates automatisch:** je Mandant Pilotgruppe, Wartezeit und Zeitfenster; die übrigen Agents folgen nur, wenn
  kein Pilot einen Fehler meldet. Freigaben von Hand gehen vor ([Kapitel 12](handbuch/12-agent-updates.md)).
- **Desktop-App für Windows:** `openwacht-desktop` im Infobereich mit Zustandssymbol und Benachrichtigungen, nur lesend
  mit einem API-Token der Rolle Leser ([Kapitel 8](handbuch/08-alarme-und-wartung.md)).
- Migration 0053 (läuft beim Update von selbst). Agents müssen nicht aktualisiert werden.

## 1.0.3

- **Kürzere Alarm-Mails:** Der Betreff nennt nur noch Zustand, Gerät und Sensor (höchstens 90 Zeichen), die Meldung steht
  groß oben im Text. Sammelmails haben den schlimmsten Zustand vorn im Betreff und getrennte Abschnitte „Probleme“ und
  „Wieder in Ordnung“ ([Handbuch Kapitel 8](handbuch/08-alarme-und-wartung.md)).
- **Topologie:** neue Seite mit den Abhängigkeiten der Geräte als Bäume, Zustand je Gerät, Klick öffnet das Gerät
  ([Kapitel 4](handbuch/04-hosts.md)).
- **Windows-Benachrichtigungen:** neue Alarme, Verschlechterungen und Entwarnungen auf Wunsch zusätzlich als
  Benachrichtigung des Systems, wenn OpenWacht im Hintergrund ist; OpenWacht lässt sich in Edge und Chrome als App
  installieren ([Kapitel 8](handbuch/08-alarme-und-wartung.md)).
- **CSV-Import:** Dateien, in denen Excel jede Zeile in Anführungszeichen gesetzt hat, werden erkannt und gelesen.
- **Handbuch:** neues Kapitel 19 „Anbindungen“ (Proxmox, vCenter, NetApp, XenServer, FRITZ!Box, Hyper-V, Docker, Windows
  ohne Agent) und der Update-Ablauf Schritt für Schritt in Kapitel 1.
- Keine Migration. Agents müssen nicht aktualisiert werden.

## 1.0.2

- **Wandanzeige:** Sonnendiagramm neu gezeichnet, ruhiger und besser lesbar: Geräte mit Problem treten nach außen vor,
  klare Fugen, fette Schrift, Zeichen und Wortmarke in der Mitte.
- **Hinweise am Rand:** kurzer Hinweis unten rechts bei neuen Alarmen, Verschlechterung und Entwarnung, je Benutzer
  abschaltbar (unten in der Leiste „Hinweise und Ton“).
- **Ton:** je Benutzer und je Wandanzeige einstellbar: aus, nur Kritisch oder Warnung und Kritisch, Klang Bling, Gong
  oder Doppelton, Lautstärke, leiser Ton bei Entwarnung. Die Klänge erzeugt der Browser, es werden keine Dateien
  geladen. Die Wandanzeige spielt Ton nach einem Klick auf „Ton einschalten“
  ([Handbuch Kapitel 4](handbuch/04-hosts.md) und [Kapitel 8](handbuch/08-alarme-und-wartung.md)).
- Migration 0052 (läuft beim Update von selbst).

## 1.0.1

- **Sammeln:** Mail- und SMS-Kanäle sammeln Meldungen eine Minute lang und schicken sie gemeinsam, Entwarnungen
  inklusive; ist ein Sensor innerhalb der Minute wieder OK, kommt keine Meldung. Nach einem Fehlschlag (z. B. Grenze
  des Relays, `421`) erst nach einer Minute erneut. Je Kanal unter „Zustellung“ abschaltbar, ab Werk an
  ([Handbuch Kapitel 8](handbuch/08-alarme-und-wartung.md)).
- **Kennfarben für Vorlagensätze:** Kennfarbe je Eintrag im eigenen Vorlagensatz und in einem Schritt für alle Sensoren
  einer Herkunft, an einem Gerät oder auf allen ([Handbuch Kapitel 7](handbuch/07-sensoren-und-vorlagen.md)).
- **Korrektur MSI:** Das MSI des Windows-Agents brach unter Windows mit Fehler 1603 ab (Fehler 2228, Tabelle `Signature`
  fehlte); Installation und Update per MSI gehen wieder.
- **Vorlagensätze für Citrix-Worker:** „Citrix Worker (VDA, Agent)“ (bisher „Citrix Worker (VDA)“) prüft Dienste nach
  festen Dienstnamen statt übersetzter Anzeigenamen; den Dienst „Citrix ICA Service“ gibt es auf aktuellen VDAs nicht,
  der Sensor entfällt. Neu „Citrix Worker (VDA, SNMP)“ für Worker ohne Agent, etwa aus PVS oder MCS: CPU, Arbeitsspeicher
  und Neustarts über SNMP, dazu Neustart verpasst, Ping, ICA und Sitzungszuverlässigkeit.
- **Doku:** Befehl für die Sicherung von Hand vor einem Update ergänzt.
- Migrationen 0050 und 0051 (laufen beim Update von selbst).

## 1.0.0

Erste veröffentlichte Version. OpenWacht überwacht Server, Netzwerkgeräte und Dienste für mehrere Mandanten von einer
Zentrale aus und läuft vollständig im eigenen Netz, auch ohne Internet. Einzelheiten stehen im
[Handbuch](handbuch/README.md).

**Zentrale und Installation**
- Zentrale als Debian-Paket für Debian 13 (amd64, arm64) mit PostgreSQL; das Paket richtet Datenbank, Rollen, Dienste
  und HTTPS selbst ein und gibt einen Link zum Einrichtungsassistenten im Browser aus.
- Offline-Paket mit PostgreSQL und allen Abhängigkeiten für Netze ohne Internet.
- Jeder Build liefert `SHA256SUMS`, mit dem Update-Schlüssel signiert (`SHA256SUMS.sig`), und eine Stückliste
  (CycloneDX).

**Mandanten und Anmeldung**
- Mandantenbaum mit Rollen Admin, Operator und Leser; wer eine Rolle hat, sieht seinen Mandanten und alle darunter,
  nie Geschwister oder Eltern. Die Trennung gilt in der Anwendung und zusätzlich in der Datenbank (Row-Level Security).
- Lokale Konten mit Zwei-Faktor-Anmeldung (TOTP oder Passkey), Wiederherstellungscodes, Sperre nach Fehlversuchen,
  Rezertifizierung der Rollen, Anträge auf Untermandanten.
- Anmeldung über Active Directory (LDAPS, auch verschachtelte Gruppen) und per OIDC (SSO), API-Tokens für Skripte.

**Überwachen**
- Agent für Linux und Windows (als `.deb`, `.rpm` und MSI), weitere Systeme ohne Gewähr. Der Agent sendet nur, öffnet
  keinen Port und nimmt keine Befehle an. Optional fragt er als Sammler SNMP-Geräte in seinem Netz ab.
- Sensoren der Zentrale: Ping, TCP-Port, HTTP(S), TLS-Zertifikat, DNS, HTTP-JSON-Wert, TCP-Banner, Zeitserver.
  Sensoren des Agents: Dienst, Prozess, Datei- oder Ordneralter, Docker-Container, Windows-Leistungsindikatoren,
  Hyper-V.
- SNMP v1, v2c und v3 mit Zugangsprofilen, eigenen OIDs und Tabellenspalten, Traps, CSV-Import von Geräten.
- Abfragequellen, nur lesend: Proxmox VE, VMware vCenter, NetApp ONTAP, XenServer und XCP-ng, Router von AVM (TR-064).
- Sensor-Vorlagen und Vorlagensätze, darunter Exchange mit DAG, Domänencontroller, SQL Server, Druckserver,
  Hyper-V-Host, Citrix, NetScaler, Swyx, Ferrari OfficeMaster und IQ4docs; eigene Vorlagensätze je Mandant.
- Gruppenbaum, Abhängigkeiten, Kennfarben je Sensor, einzelne Werte einer Quelle mit Begründung ausnehmen.
- Dashboard, Wandanzeige als Sonnendiagramm über einen geheimen Link ohne Konto, Monatsberichte als Ansicht, PDF und Mail.

**Alarme**
- Kanäle Mail, signierter Webhook, ntfy, Microsoft Teams und SMS über ein brevis.one-Gateway im eigenen Netz.
- Bereitschaftszeiten, Eskalation, Wartungsfenster, Bestätigen von Alarmen, Totmannschalter und Selbstüberwachung
  der Zentrale.

**Betrieb und Sicherheit**
- Agent-Updates nur mit Signatur des Offline-Schlüssels (Ed25519), mit Reserveschlüssel und Widerruf; ein getrennter
  Installationsdienst tauscht das Programm.
- Tägliche Sicherung und Sicherung vor jedem Update mit Schemaänderung, Wiederherstellung, Wechsel von Hauptschlüssel
  und Agent-CA, Audit-Log mit Prüfung und Export.
- Härtungsleitfaden, `security.txt` mit Meldeweg, Vorlagen für Datenschutz, BSI-Grundschutz und Barrierefreiheit.

**Bekannte Grenzen**
- Programm und MSI für Windows sind nicht Authenticode-signiert; die Echtheit lässt sich über die signierten Prüfsummen
  prüfen ([Handbuch Kapitel 15](handbuch/15-signieren-und-verteilen.md)).
- NetApp ONTAP ist gegen eine Attrappe nach der ONTAP-REST-Referenz getestet.
- XenServer und XCP-ng sind gegen eine Attrappe nach dem XAPI-Datenmodell getestet.
- VMware vCenter ist gegen eine Attrappe getestet.
- Hyper-V ist nur gebaut und statisch geprüft, nicht auf einem echten Hyper-V-Host ausgeführt.
- Router von AVM (TR-064) sind gegen eine Attrappe getestet.
- Docker ist gegen eine Attrappe des Socket-Proxys getestet.
- Das SMS-Gateway von brevis.one ist gegen eine Attrappe nach dessen HTTP-API-Dokumentation getestet.
- Microsoft Teams und Exchange als Mail-Relay sind gegen Attrappen getestet.
- Verschachtelte AD-Gruppen sind gegen OpenLDAP getestet, nicht gegen ein echtes Active Directory.
- Die Vorlagensätze für Windows-Anwendungen (Exchange, Domänencontroller, SQL Server, Druckserver, Hyper-V, Citrix,
  NetScaler, Swyx, Ferrari OfficeMaster, IQ4docs) folgen der Dokumentation der Hersteller.
- Kein Hinweis „neue Version verfügbar“, keine Umleitung von Port 80 auf 443.

## Update allgemein

Ein Update ist immer derselbe Weg:

1. **Sicherung:** Das Paket sichert die Datenbank selbst, aber nur, wenn Migrationen ausstehen. Vor jedem Update
   zusätzlich von Hand sichern ([Handbuch Kapitel 13](handbuch/13-sicherung.md)):

   ```bash
   sudo -u svc_openwacht_db env OPENWACHT_DB_EIGENTUEMER="host=/run/postgresql user=openwacht_owner dbname=openwacht" \
     openwacht-zentrale sichern -verzeichnis /var/backups/openwacht -jetzt
   ```
2. **Paket prüfen:** Signatur von `SHA256SUMS` prüfen, dann die Prüfsumme des Pakets vergleichen
   (`sha256sum -c --ignore-missing SHA256SUMS`, [Handbuch Kapitel 1](handbuch/01-installation.md)).
3. **Installieren:** `sudo apt install ./openwacht-zentrale_<version>_amd64.deb`. Das Paket führt alle fehlenden
   Migrationen der Reihe nach aus und startet die Dienste neu. Ohne Internet: das Offline-Paket mit
   `sudo sh installieren.sh` (siehe [Handbuch, Installation](handbuch/01-installation.md)).
4. **Prüfen:** Die Fußzeile der Oberfläche zeigt die neue Version. `journalctl -u openwacht-migrieren -u openwacht-zentrale -b`
   zeigt die Migrationen.

Mehrere Versionen auf einmal zu überspringen ist erlaubt. Die Migrationen laufen nacheinander in einer Transaktion je
Migration. **Zurück** geht es nur über die Sicherung, weil Migrationen das Schema ändern und nicht umkehrbar sind: die
Sicherung von vor dem Update in eine Datenbank einspielen und das alte Paket installieren. Läuft die Zentrale in einer VM
oder einem Container, ist ein Snapshot von vorher der einfachste Rückweg.

Agents müssen nicht gleichzeitig aktualisiert werden. Alte Agents melden weiter; neue Funktionen auf dem Agent brauchen
aber die neue Agent-Version. Agents lassen sich über signierte Updates aus der Zentrale aktualisieren
([Handbuch Kapitel 12](handbuch/12-agent-updates.md)).

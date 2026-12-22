# 7. Sensoren und Vorlagen

## Sensoren

Am Gerät „Sensoren“ → **+ Sensor** (oder Aktionsmenü „Sensor hinzufügen“). Ohne Namen erzeugt OpenWacht einen aus Art
und Ziel („Ping“, „TCP 443“, „Zertifikat host“); Namen sind je Gerät eindeutig.

| Art | prüft | wo |
| --- | --- | --- |
| Ping | Erreichbarkeit, Verlust und Antwortzeit (mehrere Pakete) | Zentrale |
| TCP | Port offen | Zentrale |
| HTTP(S) | Statuscode, optional Text in der Antwort | Zentrale |
| TLS-Zertifikat | Restlaufzeit (Warnung/Fehler in Tagen) | Zentrale |
| DNS | Name löst auf (Resolver der Zentrale oder freigegebener Server) | Zentrale |
| HTTP-JSON | Zahl oder Text an einem Pfad in einer JSON-Antwort, mit Schwellen | Zentrale |
| TCP-Banner | erste Zeile eines Dienstes (z. B. SMTP 220), optional mit TLS | Zentrale |
| NTP | Zeitabweichung eines Zeitservers | Zentrale |
| SNMP-OID | eigener Wert per SNMP (Zahl, Zähler als Rate, Text nur als Prüfsumme) oder eine Tabellenspalte zusammengefasst | Zentrale/Sammler |
| Dienst, Prozess | läuft ein Dienst bzw. Prozess (nur Namen) | Agent, nach Freigabe |
| Datei/Ordner | Alter und Größe (z. B. letzte Sicherung), nie Inhalte oder Dateinamen | Agent, nach Freigabe |
| Docker | Zustand und Health eines Containers über einen nur-lesenden Socket-Proxy | Agent, nach Freigabe |
| Hyper-V | VM läuft (Name und Zustand) | Windows-Agent, nach Freigabe |
| Windows-Leistungsindikator | Zahl aus `\Objekt(Instanz)\Indikator` mit Schwellen, optional in Prozent eines zweiten Indikators | Windows-Agent, nach Freigabe je Objekt |
| Automatische Windows-Dienste | alle Dienste mit Starttyp „Automatisch“ laufen, mit Ausnahmen; meldet nur die Namen gestoppter Dienste | Windows-Agent, nach Freigabe |

Alle Ziele der Zentrale müssen in der Netzfreigabe liegen ([Kapitel 2](02-erste-einrichtung.md#netzfreigabe)).
Agent-Sensoren laufen höchstens jede Minute; Messwerte vom Agent kommen gesammelt.

Agent-Sensoren sind **feste Messarten mit Parametern**, keine Skripte: Die Zentrale kann darüber nichts ausführen.

**Alarm nach:** Ein Sensor meldet „kritisch“ oder „unbekannt“ erst nach **3 Fehlschlägen in Folge** (bis 1.0.5 nach 2),
damit ein kurzer Aussetzer, etwa ein Neustart oder ein verlorenes Ping-Paket, keinen Alarm auslöst. Am Sensor lässt
sich das unter „Alarm nach“ ändern: 1 (sofort) bis 10 Fehlschläge. Mit 5 Minuten Takt und 3 Fehlschlägen kommt ein
Alarm also nach etwa 10 bis 15 Minuten. Warnungen (z. B. Zertifikat läuft bald ab) gehen weiter sofort raus. Eigene
Vorlagen und eigene Vorlagensätze tragen den Wert mit und geben ihn beim Anwenden an den Sensor weiter. Für Agents
(„meldet sich nicht“) und SNMP-Geräte („antwortet nicht“) gilt eigenes: Sie gelten erst nach drei ausgebliebenen
Meldungen bzw. Abfragen als stumm.

**Anleitung** (ab 1.0.23, freiwillig): eine Adresse mit dem, was bei einem Alarm zu tun ist, etwa eine Seite im eigenen Wiki.
Sie steht als Link am Alarm, am Sensor und in der Alarm-Mail (auch in Teams und im Webhook). Erlaubt sind `https://` und
`http://` ohne Zugangsdaten. OpenWacht ruft die Adresse nie selbst auf. Eigene Vorlagen und Vorlagensätze geben sie beim
Anwenden an den Sensor weiter; wer sie dort später ändert, ändert vorhandene Sensoren nicht mit.

**Löschen** direkt im Reiter „Sensoren“: unter dem Namen „Löschen“, mit Bestätigung. Über der Tabelle
steht je Vorlage bzw. Vorlagensatz, aus dem Sensoren stammen, „Von diesem Gerät entfernen“: Das löscht alle Sensoren
dieser Herkunft am Gerät auf einmal (z. B. einen versehentlich angewandten Satz), andere Sensoren bleiben. Verlauf und
Alarme der gelöschten Sensoren gehen verloren; das Audit-Log nennt Satz, Zahl und Namen.

![Satz vom Gerät entfernen](bilder/host-sensoren-loeschen.webp)

**Mehrere Sensoren auf einmal:** Hat ein Gerät mehr als einen Check oder eigenen Sensor, steht in der Übersicht unter
„Checks und eigene Sensoren“ vor jedem ein Kästchen, darüber „alle auswählen“. Für die markierten bietet die Leiste unten
**Jetzt prüfen**, **Pausieren**, **Fortsetzen** und **Löschen …** (mit Rückfrage). Jede Aktion läuft je Sensor mit
deinen Rechten; was scheitert, steht danach mit Grund da.

**Verlauf des Messwerts (ab 1.0.16):** Ist der Messwert eines Sensors eine Zahl mit Einheit (z. B. „47 °C“,
„1500 RPM“, „31,6 %“, eine Dauer wie „3 Std. 14 Min.“), zeigt der Verlauf des Sensors einen Graphen „Messwert“ mit
Mittel, Minimum und Maximum je Schritt, über 1 Stunde bis 30 Tage wie die übrigen Verläufe. Das gilt für alle Arten,
auch für Sensoren auf älteren Agents; Messwerte ohne genau eine Zahl („healthy“, „13/24“) haben keinen Graphen.
Werte unter 0 (z. B. dBm) zeigt der Graph als 0.

### Automatische Windows-Dienste

Ein Sensor für alle Dienste statt einem je Dienst: Fehler, sobald ein Dienst mit Starttyp „Automatisch“ steht. Die
Meldung nennt die gestoppten Dienste mit ihrem Dienstnamen („2 Dienste gestoppt: Spooler, W32Time“).

- **Zählen nicht:** Dienste mit Auslöser („Automatisch (Start durch Auslöser)“; sie beenden sich absichtlich), Dienste
  je Benutzer, verzögert startende in den ersten 15 Minuten nach dem Systemstart.
- **Ausnahmen:** je Zeile ein Dienst- oder Anzeigename, Groß/Klein egal, mit `*` am Ende für alle, die so beginnen
  (`edgeupdate*`). Die Vorlage „Automatische Dienste (Windows)“ bringt `gupdate`, `edgeupdate`, `sppsvc`, `MapsBroker`
  und `RemoteRegistry` mit; Dienste, die auf euren Servern absichtlich stehen, dort ergänzen.
- Am Rechner freigeben: `openwacht-agent sensoren -arten "dienst,autodienste"` (Liste der Arten vollständig angeben,
  siehe [Kapitel 5](05-agent.md#sensoren-auf-dem-rechner-freigeben)). Der Agent liest nur Name, Anzeigename, Starttyp
  und Zustand, nie Dienstkonto oder Programmpfad.
- **Nicht lesbare Dienste (ab Agent 1.0.6):** Darf das Dienstkonto des Agents die Einstellungen eines Dienstes nicht
  lesen (manche Virenschutz- und Herstellerdienste schränken das ein), ist sein Starttyp unbekannt. Die Meldung nennt
  dann ihre Zahl („; 2 nicht lesbar“); steht ein solcher Dienst, ist das eine **Warnung** mit seinem Namen, weil er
  automatisch starten sollen könnte. Ist das gewollt, den Dienst als Ausnahme eintragen.

### SNMP-Tabellenspalten

Viele Geräte melden Zustände als Tabelle, je Zeile ein Zertifikat, ein virtueller Server oder eine Platte. Unter
„Abfrage“ fasst ein SNMP-OID-Sensor eine **Spalte** zusammen: kleinster Wert, größter Wert, Summe, Zahl der Zeilen,
Zeilen mit Wert gleich bzw. ungleich einem Vergleichswert. Als OID die Spalte ohne Index eintragen, z. B.
`1.3.6.1.4.1.5951.4.1.1.56.1.1.5` (Restlaufzeit der Zertifikate am NetScaler) mit „kleinster Wert“ und „Fehler unter
14“. Beispiel Zustand: Spalte `1.3.6.1.4.1.5951.4.1.3.1.1.5` (Zustand der virtuellen Server), „Zeilen mit Wert gleich“,
Vergleichswert 1 (down), „Fehler über 0“.

### Zahl aus Text, Faktor und Einheit

Manche Geräte liefern Messwerte als Text mit Beiwerk, zum Beispiel LANCOM-Switche den Lüfter als „1500RPM“ und die CPU
als „100ms:52%, 1s:57%, 10s:50%“. Ab 1.0.8 liest ein SNMP-OID-Sensor daraus eine Zahl, unter **„Zahl aus Text“**:

| Art | liest | Beispiel |
| --- | --- | --- |
| erste Zahl im Text | die erste Zahl | „1500RPM“ → 1500, „994 M“ → 994 |
| n-te Zahl im Text | die 1. bis 16. Zahl | „100ms:52%, 1s:57%, 10s:50%“, 6. Zahl → 50 |
| Zahl nach einem Text | die erste Zahl hinter dem genannten Text | nach „10s:“ → 50 |

- Eine Zahl sind Ziffern mit höchstens einem Punkt oder Komma („41,5“); ein Minus direkt davor zählt als Vorzeichen.
- Der Text vor der Zahl wird genau verglichen, auch Groß- und Kleinschreibung und Leerzeichen.
- Steht an der Stelle keine Zahl, wird der Sensor „unbekannt“ mit dem Grund.
- **Gespeichert wird nur die Zahl.** Der Text des Geräts verlässt die Abfrage nicht, auch nicht als Verlauf.
- Fragt ein Agent als **Sammler** das Gerät ab, braucht er dafür die Version 1.0.8; mit einem älteren bleibt der Sensor
  „unbekannt“ („Zahl aus Text noch nicht gelesen“).
- Geht nicht zusammen mit einer Tabellenspalte, einer Rate oder „Wert gleich Text“.

**Laufzeiten (ab 1.0.11):** Misst ein SNMP-OID-Sensor eine Dauer, zeigt er sie als Stunden, Minuten und Sekunden
(„26 Std. 14 Min. 5 Sek.“), und die Meldung nennt die Schwelle genauso. Als Dauer gelten die Laufzeit des Systems
(`1.3.6.1.2.1.25.1.1.0` und `1.3.6.1.2.1.1.3.0`, vom Gerät in Hundertstelsekunden gemeldet) ohne Faktor und Einheit
und jeder Sensor mit der Einheit „s“. Die Schwellen trägt man weiter in der Zahl des Sensors ein: bei der Laufzeit
des Systems in Hundertstelsekunden (26 Stunden = 9 360 000), mit Faktor 0,01 und Einheit „s“ in Sekunden (93 600).

**Text des Geräts anzeigen (ab 1.0.10):** Manche Werte sind Text und sollen als Text sichtbar sein, etwa die
Firmware-Version. Mit dem Haken „Text des Geräts anzeigen“ am Sensor speichert die Zentrale den zuletzt gelesenen Text
dieser einen OID (höchstens 50 Zeichen, ohne Steuerzeichen) und zeigt ihn als Messwert.

- Das ist eine bewusste Ausnahme: Ohne den Haken bleibt es dabei, dass von einem Text nur ein Prüfwert gespeichert
  wird. Den Haken nur für Werte ohne Personenbezug setzen, nicht für Felder wie Kontakt oder angemeldete Benutzer.
- Gespeichert wird nur der letzte Text, kein Verlauf.
- Schwellen, Faktor, Einheit, Rate, Tabellenspalte und „Zahl aus Text“ gehen damit nicht zusammen; „Wert gleich Text“
  geht weiter und meldet, wenn der Text abweicht (zum Beispiel nach einem Firmware-Update).
- Fragt ein Agent als **Sammler** das Gerät ab, braucht er dafür die Version 1.0.10.

**Faktor und Einheit** gelten für alle Zahlen eines SNMP-OID-Sensors, auch für Summe, Minimum und Maximum einer
Spalte: Der Wert wird mit dem Faktor malgenommen und mit der Einheit gezeigt (°C, %, W, V, A, RPM, MB, GB, s, ms, bit/s,
dBm). Beispiel: Ein Switch meldet die PoE-Leistung in Zehntel-Watt, mit Faktor 0,1 und Einheit W steht dort „81 W“.
**Schwellen gelten auf den umgerechneten Wert**, hier also in Watt.

**„Unter“-Schwellen erst nach dem ersten Anlauf** (ab 1.0.16, Haken am SNMP-OID-Sensor): Die Schwellen „unter“ gelten
erst, wenn der Wert einmal über 0 lag. Gedacht für Lüfter: Ein Modell ohne Lüfter meldet dauerhaft 0 und bleibt ohne
Alarm („Noch nie angelaufen“); ein Lüfter, der lief und steht, alarmiert wie gewohnt. Die Zentrale merkt sich den ersten
Anlauf je Sensor. Ein Lüfter, der schon beim Anlegen des Sensors steht, fällt damit nicht auf.

**Fehlt die OID am Gerät: OK** (ab 1.0.16, Haken am SNMP-OID-Sensor, nur für einen einzelnen Wert): Liefert das Gerät
die OID nicht, ist der Sensor OK („an diesem Gerät nicht vorhanden“) statt unbekannt. Gedacht für Modelle einer Serie,
die einen Temperaturfühler oder Lüfter weniger haben: Ein Satz passt dann für alle. Ein Tippfehler in der OID fällt mit
dem Haken nicht mehr auf; deshalb nur setzen, wenn der Wert an einem anderen Gerät schon gelesen wurde.

- Gelesen wird nur lesend (GETNEXT/GETBULK), höchstens 2000 Zeilen je Spalte; bei mehr steht „nur die ersten 2000
  Zeilen“ in der Meldung.
- Gemeldet und gespeichert werden nur die Kennzahlen, **nie die Indizes der Zeilen** (darin stehen oft Namen) und nie
  Texte.
- Zählen nach Werten geht nur bei Zustandsspalten mit höchstens 32 verschiedenen ganzen Zahlen.

## Vorlagen

**Einrichten → Sensor-Vorlagen**: Vorlagensätze (siehe unten), 21 eingebaute Vorlagen (Ping mit Verlust, HTTPS-Seite, TLS-Zertifikat, SSH-, SMB-, RDP- und
IMAPS-Port, DNS, NTP, SMTP- und SSH-Banner, Dienste, automatische Windows-Dienste, Docker, Backup-Datei, vzdump,
Synology-Status und -Temperatur, Hyper-V-VM) und eigene.

![Sensor-Vorlagen](bilder/sensor-vorlagen.webp)

**Anwenden** legt auf ausgewählten Geräten oder einer ganzen Gruppe (optional mit Untergruppen, beliebig viele Geräte) eine
**Kopie** an. `{adresse}` steht für die Adresse des Geräts. Übersprungen werden Geräte ohne Adresse bzw. ohne Agent,
nicht freigegebene Ziele und schon vergebene Namen. Spätere Änderungen an der Vorlage ändern bestehende Sensoren
nicht. Ist alles angelegt, schließt sich das Formular und eine kurze Rückmeldung nennt die Zahl der Sensoren; wurde
etwas übersprungen, bleibt es mit der Liste der Gründe offen. „Als eigene“ macht aus einer eingebauten
Vorlage eine eigene Kopie unter eigenem Namen.

#### Eingebaute Vorlagen und Sätze anpassen

„Bearbeiten“ an einer eingebauten Vorlage oder einem eingebauten Vorlagensatz passt das Stück **für den gewählten
Mandanten** an; eine Kopie unter anderem Namen ist dafür nicht mehr nötig. Die Zeile bleibt an ihrem Platz und trägt
die Marke „angepasst“.

- **Wirkung:** Beim Anwenden bekommen die Geräte dieses Mandanten deine Fassung, egal ob über die Seite, im Reiter
  „Sensoren“ eines Geräts, über „Vorlage anwenden“ bei mehreren Geräten, den Geräte-Import, die Desktop-App oder die
  API mit der eingebauten Kennung (`std-…`, `satz-…`). Andere Mandanten, auch Untermandanten, behalten den
  Auslieferungszustand, bis dort ebenfalls angepasst wird. Wendest du deine Fassung auf Geräte mehrerer Mandanten an,
  bekommt jedes Gerät die Fassung seines eigenen Mandanten, falls es dort eine gibt, sonst deine.
- **Zurücksetzen** verwirft die Fassung; ab dann gilt wieder die eingebaute. Schon angelegte Sensoren bleiben, wie sie
  sind.
- Je Mandant gibt es höchstens eine Fassung je eingebautem Stück. Rechte wie bei eigenen Vorlagen: Operatoren und
  Admins des Mandanten ändern, Leser sehen.
- Eine neue Version von OpenWacht ändert angepasste Fassungen nicht. Verbessert eine Version das eingebaute Stück,
  kommt das bei dir erst nach „Zurücksetzen“ an.

![Angepasste eingebaute Vorlage](bilder/vorlage-angepasst.webp)

## Vorlagensätze

Ein **Vorlagensatz** legt mehrere Sensoren für eine Anwendung auf einmal an. Eingebaut sind 104 Sätze,
nach Hersteller geordnet: für Windows-Server und Anwendungen über den Agent, für den NetScaler, für LANCOM- und
Aruba-Switche sowie für die gängigen Hersteller über SNMP (siehe unten „Sätze nach Herstellern“). Jeder Sensor heißt „Satz: …“ und merkt sich den
Satz als Herkunft.

![Vorlagensätze](bilder/sensor-vorlagensaetze.webp)

**Am Gerät (ab 1.0.12):** Im Reiter „Sensoren“ eines Geräts legt **„+ Vorlagensatz“** einen Satz direkt für dieses Gerät
an, ohne Umweg über die Seite Sensor-Vorlagen. Für mehrere Geräte auf einmal: Hosts → „Mehrere bearbeiten“.

| Satz | Sensoren | Freigabe am Rechner |
| --- | --- | --- |
| **Swyx** | Dienste SwyxServer, ConfigDataStore, LinkManager; Server aktiv; Leitungen angemeldet; Leitung abgemeldet (eine Leitung reicht für kritisch); Kanalauslastung (Warnung 80 %, kritisch 95 %); Gespräche; Benutzerlizenzen in Prozent (Warnung 90 %, kritisch 98 %); SIP-Geräte | `-arten "dienst,leistungsindikator" -indikatoren "SwyxServer,SwyxWare Trunk"` |
| **Ferrari OfficeMaster** | Windows-SNMP-Dienst, Webdienst (IIS), Faxe eingehend aktiv (SNMP-OID) | `-arten dienst`, dazu SNMP nur auf dem Rechner ([Kapitel 5](05-agent.md#snmp-nur-auf-dem-rechner-selbst-z-b-ferrari-officemaster)) |
| **Exchange** | Dienste Informationsspeicher, Transport, Frontend-Transport, Zustellung, Übermittlung, AD-Topologie, Replikation, IIS; Warteschlangen intern und extern (Warnung 500, kritisch 3000), Wiederholung intern, extern und unerreichbar (50/100), Poison (soll 0 sein, ab 5 kritisch); DAG Kopier- und Wiedergabe-Warteschlange (höchster Wert aller Kopien); Zustand von OWA, ECP, EWS, ActiveSync, MAPI und Autodiscover über `healthcheck.htm`; SMTP-Banner; Zertifikat | `-arten "dienst,leistungsindikator" -indikatoren "MSExchangeTransport Queues,MSExchange Replication"` |
| **Domänencontroller** | Dienste NTDS, Netlogon, KDC, DNS-Server, DFS-Replikation, Zeit, Intersite Messaging, AD-Webdienste; ausstehende Replikationen (Warnung 10, kritisch 50); LDAP-Sitzungen; von der Zentrale LDAP (389), LDAPS-Zertifikat (636), Kerberos (88), DNS (53), Zeitabweichung (NTP) | `-arten "dienst,leistungsindikator" -indikatoren DirectoryServices` |
| **SQL Server** | Dienste Datenbankmodul und Agent (Standardinstanz); blockierte Prozesse (5/20), Verbindungen, Deadlocks je Sekunde (0,1/1), vollstes Transaktionsprotokoll (80 %/95 %), wartende Speicheranforderungen, Seitenlebensdauer (Warnung unter 300 s); Port 1433 | `-arten "dienst,leistungsindikator" -indikatoren "SQLServer:General Statistics,SQLServer:Locks,SQLServer:Databases,SQLServer:Memory Manager,SQLServer:Buffer Manager"` |
| **IQ4docs** | Dienste `IQ4docsMongoDB`, `IQ4docsRabbitMQ`, Fleet Agent (`iq4dService`) und Watchdog (`iq4dWatchdog`), IIS; Anwendungspool gestoppt; Weboberfläche (HTTPS); Zertifikat | `-arten "dienst,leistungsindikator" -indikatoren APP_POOL_WAS` |
| **Druckserver** | Druckwarteschlange (Spooler); Aufträge in der vollsten Warteschlange (Warnung 25, kritisch 100); Aufträge gesamt; Zahl der Warteschlangen (kritisch bei 0); Auftragsfehler und „nicht bereit“ seit Dienststart; SMB (445) | `-arten "dienst,leistungsindikator" -indikatoren "Print Queue"` |
| **Hyper-V-Host** | Dienste VM-Verwaltung (vmms) und Host Compute; VMs in kritischem Zustand (ab 1 kritisch); VMs in Ordnung; Auslastung des Hypervisors (80 %/95 %); freier Arbeitsspeicher (Warnung unter 4096 MB, kritisch unter 1024 MB) | `-arten "dienst,leistungsindikator" -indikatoren "Hyper-V Virtual Machine Health Summary,Hyper-V Hypervisor Logical Processor,Memory"` |
| **Citrix Worker (VDA, Agent)** | Desktop Service, Group Policy Engine, Remotedesktopdienste; aktive Sitzungen; höchste Sitzungslatenz (200/500 ms); Neustart verpasst (Laufzeit über 26 Stunden); Ping; ICA (1494) und Sitzungszuverlässigkeit (2598) | `-arten "dienst,leistungsindikator" -indikatoren "Terminal Services,ICA Session,System"` |
| **Citrix Worker (VDA, SNMP)** | ohne Agent: CPU, Arbeitsspeicher, Platten und Neustart aus der SNMP-Abfrage des Geräts; Neustart verpasst über `hrSystemUptime` (über 26 Stunden); Ping; ICA (1494) und Sitzungszuverlässigkeit (2598). Für Worker aus PVS/MCS: SNMP einmal im Master-Image einrichten | keine; am Worker Windows-Feature „SNMP-Dienst“, Community nur lesen, nur die Zentrale zulassen (nur v1/v2c) |
| **Citrix StoreFront** | Credential Wallet, Default Domain Services, Peer Resolution, Subscriptions Store, Configuration Replication, IIS, Net.Tcp Port Sharing; Store-Erkennung `https://…/Citrix/Store/discovery`; Zertifikat (30/14 Tage) | `-arten dienst` |
| **Citrix Delivery Controller** | Broker, Configuration, Host, Machine Creation, Monitor, Delegated Administration, AD Identity; Port 80 (Anmeldung der VDAs); Lizenzserver: Dienst Citrix Licensing, Ports 27000, 7279, 8083 | `-arten dienst` |
| **Citrix Cloud Connector** | Dienste Agent System, WatchDog, Agent Discovery, AD Provider, Credential Provider, WebRelay, Message Broker, Remote Broker Provider (`XaXdCloudProxy`), STA, Config Synchronizer, High Availability (Local Host Cache), Remote HCL, Cloud Gateway, Monitor; VDA-Anmeldung auf Port 80 | `-arten dienst` |
| **Citrix Provisioning** | Dienste Stream Service, SOAP Server, API, TFTP, PXE, Two-Stage Boot; SOAP-Port 54321 | `-arten dienst` |
| **NetScaler** | über SNMP: CPU (80 %/95 %), Speicher (80 %/90 %), HA-Zustand, virtuelle Server down (ab 1 kritisch), Dienste down (Warnung ab 1), **kürzeste Restlaufzeit aller Zertifikate** (Warnung 30, kritisch 14 Tage), Zahl der Zertifikate; Zertifikat der Verwaltung | keine; SNMPv3 am Gerät ([Kapitel 6](06-snmp.md)) |
| **LANCOM 3000** (ab 1.0.8) | über SNMP, für Switche der Serie GS-3000 mit LCOS SX 4.x: Temperatur 1 (80/90 °C), Temperatur 2 und 3 (60/70 °C; Temperatur 3 ab 1.0.16 „Fehlt die OID: OK“), Lüfter (kritisch unter 300 RPM, ab 1.0.16 erst nach dem ersten Anlauf und „Fehlt die OID: OK“), CPU über 10 s (85 %/95 %), PoE-Leistung in W, PoE-Budget, PoE-Versorgung an, PoE-Ports im Fehler (Warnung ab 1), PoE-Ports mit Strom, ab 1.0.10 LLDP-Nachbarn (Warnung, wenn keiner mehr da ist; Schwelle auf die übliche Zahl setzen) und die Firmware-Version als Text. Die Schwellen der Temperaturen sind eine Vorbelegung: erst die eigenen Werte ansehen, dann anpassen | keine; SNMPv3 am Gerät ([Kapitel 6](06-snmp.md)) |
| **LANCOM GS-3510XP**, **GS-3628XUP**, **GS-3652XP** (ab 1.0.16) | dieselben Sensoren wie „LANCOM 3000“, aber nur für das jeweilige Modell (Modell-Filter): Auf eine Gruppe mit gemischten Modellen angewandt, legt jeder Satz nur an seinen Geräten an. Geräte desselben Modells unterscheiden sich (der GS-3510XP hat mal einen Lüfter, mal keinen, mal einen Temperaturfühler weniger): Der Lüfter alarmiert erst nach dem ersten Anlauf, Temperatur 3 ist „Fehlt die OID: OK“; so passt ein Satz für alle. Alle drei an je einem Gerät mit LCOS SX 4.30 ausgelesen | keine; SNMPv3 am Gerät |
| **LANCOM GS-4530XP**, **XS-6128QF** (ab 1.0.16) | über SNMP, für LCOS SX 5.x (LCOS-SX-GENERAL-MIB, je Einheit eines Stacks): höchste Temperatur (70/80 °C, Vorbelegung), Temperaturfühler in Warnung und kritisch (Schwellen des Geräts), Lüfter ausgefallen, langsamster Lüfter (Anzeige), Netzteil ausgefallen, Netzteil ohne Strom (Warnung), Firmware, LLDP-Nachbarn; der GS-4530XP dazu PoE (Leistung und Budget über beide Versorgungseinheiten, Versorgung gestört, Ports im Fehler, Ports mit Strom). Leere Netzteil-Schächte und Geräte ohne Lüfter bleiben ohne Alarm. Am GS-4530XP mit LCOS SX 5.20 ausgelesen. Der XS-6128QF ist wie der GS-4530XP angenommen, **noch nicht ausgelesen**: mit „OIDs auslesen“ ([Kapitel 6](06-snmp.md)) prüfen | keine; SNMPv3 am Gerät |
| **Aruba 2530**, **Aruba 2930**, **Aruba 5400R** (ab 1.0.13) | über SNMP, für Switche mit ArubaOS-Switch: CPU (85 %/95 %), freier Speicher in MB, Hardware gestört (Lüfter, Netzteil, Übertemperatur; ab 1 kritisch) und mit Warnung, PoE-Leistung und PoE-Budget über alle Karten oder Stack-Mitglieder, PoE-Versorgung gestört, PoE-Ports im Fehler und mit Strom, LLDP-Nachbarn und die Firmware-Version als Text. 2930 und 5400R zusätzlich die Temperatur (50/60 °C, Vorbelegung); die 2530 hat keinen Fühler. 5400R zusätzlich Netzteile mit Strom (kritisch unter 2; auf die Zahl der eingebauten setzen) und Netzteil ausgefallen. Die OIDs stammen aus der Doku von HPE; gemessen an einer Aruba 2530-48G-PoEP (YA.16.06) und einem HP 5406zl (K.15.12), an 2930 und 5400R noch nicht | keine; SNMP am Gerät ([Kapitel 6](06-snmp.md)) |
| **HP 5400zl** (ab 1.0.16) | dieselben Sensoren wie „Aruba 5400R“, nur für die Chassis 5406zl und 5412zl (Modell-Filter, ProCurve-Firmware K.15). An einem 5406zl mit K.15.12 gemessen | keine; SNMP am Gerät |

![Swyx-Sensoren an einem Gerät](bilder/host-sensoren-swyx.webp)

Hinweise:

- Namen von Diensten und Indikatoren stammen aus der Doku der Hersteller (Stand 11/2026), die von Swyx aus
  einer echten Installation (`Get-Counter -ListSet SwyxServer`, `Get-Counter -ListSet "SwyxWare Trunk"`). Heißt das
  Objekt der Leitungen bei einer anderen Version „Swyx Trunk“, den Sensor anpassen und das Objekt so freigeben.
  Welche Namen es gibt, zeigt `Get-Counter -ListSet <Objekt>` auf dem Server; englische Namen stehen in der Registry
  unter `HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Perflib\009` (Wert `Counter`).
- In PowerShell die Liste hinter `-arten` in Anführungszeichen setzen (`-arten "dienst,leistungsindikator"`): Ohne sie
  übergibt PowerShell zwei Argumente, und der Agent meldet „unerwartetes Argument“.
- Für Ferrari nennt die Doku den Dienst des Messaging Servers und die OID der Fax-Warteschlange nicht. Beides am Server
  ablesen (`Get-CimInstance Win32_Service | Where-Object PathName -like '*FFUMS*'` bzw. MIB unter
  `C:\Program Files\FFUMS\snmp\MIB`) und als eigene Sensoren ergänzen. Das Checkmk-Plugin von Ferrari fragt mit einem
  Administratorkonto ab; diesen Weg nutzt OpenWacht bewusst nicht.
- **Exchange:** Das Gerät mit dem DNS-Namen anlegen, auf den das Exchange-Zertifikat lautet (z. B. `mail.beispiel.example`),
  sonst schlagen die HTTPS-Sensoren an der Namensprüfung fehl; bei einer eigenen CA diese am Sensor hinterlegen.
  `healthcheck.htm` meldet 200, solange Exchange (Managed Availability) den Dienst für gesund hält, sonst 404. Der Satz
  ist für Server in einer DAG gedacht; bei verzögerten Kopien (Lag) die Schwellen der Wiedergabe-Warteschlange anheben.
  Namen von Postfächern, Datenbanken und Warteschlangen liest OpenWacht nicht; die DAG-Werte sind der höchste Wert aller
  Kopien auf dem Server. Die Schwellen der Warteschlangen sind Startwerte für kleine und mittlere Umgebungen.
- **Domänencontroller:** Die Sensoren „DNS-Server“ und „DNS (53)“ nur auf DCs, die auch DNS-Server sind. Der Indikator
  stammt aus dem Objekt „DirectoryServices“ (Instanz NTDS, ab Windows Server 2012 R2).
- **SQL Server:** Der Satz gilt für die **Standardinstanz**. Bei einer benannten Instanz heißen Dienst und Objekte anders
  (`MSSQL$NAME`, `SQLAgent$NAME`, `MSSQL$NAME:General Statistics` …): den Satz mit „Als eigenen“ kopieren, die betroffenen
  Vorlagen als eigene Vorlagen anpassen und im Satz austauschen. SQL Server Express hat keinen Agent.
- „Anwendungspool gestoppt“ prüft **alle** Pools: Absichtlich gestoppte Pools (z. B. DefaultAppPool) am Server entfernen
  oder den Sensor auf einzelne Pools (Instanz = Name des Pools) ändern.
- **Druckserver:** Warteschlangen zählt OpenWacht nur zusammen; Namen von Druckern, Benutzern und Dokumenten liest es
  nicht. Die Fehlerzähler laufen seit dem Start des Dienstes hoch und sind deshalb nur Anzeige; Ausfälle eines Druckers
  zeigt die Zahl der Aufträge in der vollsten Warteschlange.
- **Hyper-V-Host:** Einzelne VMs prüft weiter die Vorlage „Hyper-V-VM läuft“. Die Schwellen für freien Speicher an die
  Größe des Hosts anpassen.
- **Citrix:** Die Sätze gelten für 2402 LTSR und 2507 LTSR; Dienste mit Leerzeichen im Namen sind Anzeigenamen, die
  der Agent selbst auflöst. Die Registrierung der VDAs und fehlgeschlagene Verbindungen sieht nur der Controller, dafür
  kommt eine eigene Citrix-Anbindung. „Profile Management“ ist nicht im Satz, weil es nicht überall eingesetzt wird.
  StoreFront: Das Gerät mit dem Namen anlegen, auf den das Zertifikat lautet; heißt der Store nicht „Store“, die URL
  anpassen. Liegt der Lizenzserver auf einem eigenen Server, die vier Lizenz-Sensoren dort anlegen und am Controller
  löschen.
- **NetScaler:** Das Gerät mit SNMPv3 (authPriv) abfragen; am NetScaler eine Ansicht nur zum Lesen
  (`add snmp view`), eine Gruppe mit `authPriv` und `-readViewName` und einen Benutzer in dieser Gruppe anlegen, dazu
  die Zentrale bzw. den Sammler als SNMP-Manager eintragen. Die Zertifikats-Sensoren sehen **alle** Zertifikate auf dem
  NetScaler, auch solche, die an keinen virtuellen Server gebunden sind, aber nur die kürzeste Restlaufzeit, keine
  Namen. Welches Zertifikat abläuft, zeigt der NetScaler selbst (Traffic Management → SSL → Zertifikate). Den
  HA-Sensor nur bei einem HA-Paar behalten.
- Drucker hinter IQ4docs überwacht OpenWacht weiter über SNMP ([Kapitel 6](06-snmp.md)). Druckaufträge, Benutzer- und
  Dokumentnamen liest OpenWacht nicht.

### Sätze nach Herstellern

Für die gängigen Hersteller gibt es Sätze über SNMP: USV, NAS, Server-Controller, Firewalls, Switche, WLAN-Controller,
Zeitserver, Telefonanlagen, Kameras und Load Balancer, dazu Rack- und Raumüberwachung, Steckdosenleisten (PDU),
Klimageräte, Rechenzentrums- und Industrie-Switche, Storage und WAN-Router. Die Seite Sensor-Vorlagen, die Auswahl „Vorlagensatz“ am Gerät
und die Desktop-App ordnen alle eingebauten Sätze nach **Hersteller**; eigene Sätze stehen unter „Eigene
Vorlagensätze“.

- **Herkunft:** Die OIDs stammen aus den MIBs der Hersteller und sind beim Bau mit den Net-SNMP-Werkzeugen gegen die
  MIB aufgelöst; jeder Zustandswert ist gegen die Aufzählung der MIB geprüft. **An einem Gerät gemessen ist keiner
  dieser Sätze**; das steht in der Notiz jedes Satzes. Schwellen sind eine Vorbelegung.
- **Modellbindung:** Sätze mit OIDs eines Herstellers gelten nur für Geräte, deren sysObjectID unter der Firmennummer
  des Herstellers liegt oder deren Systembeschreibung das Produkt nennt (Cisco ASA, Nexus) (Marke „nur Geräte des Herstellers“). Falsch angewandt, legen sie also keine Sensoren am
  falschen Gerät an. Ohne Bindung sind die allgemeinen Sätze (USV, Drucker, Linux) sowie Synology, weil DSM sich als
  Linux meldet.
- **Zustände:** Wo eine MIB Zustände als Zahlen liefert, zählt der Sensor die Zeilen mit einem schlechten Wert
  („anzahl gleich“) oder nimmt den schlechtesten Wert („Maximum“), damit leere Steckplätze keinen Alarm geben.
- **Grenzen:** Supermicro-BMCs liefern über SNMP keinen Gesamtzustand (nur über Redfish). WatchGuard meldet CPU und
  Verbindungen als Zähler und ist deshalb nicht dabei. Gude-Steckdosenleisten haben je Modell eine eigene MIB,
  Didactum meldet Zustände nur als Text, für Stulz-Klimageräte und Nutanix gibt es keine frei verfügbare MIB: Für sie
  gibt es keinen Satz. Stormshield meldet Zustände ebenfalls als Text; der Satz zeigt den Gesamtzustand nur an.

| Hersteller | Sätze |
| --- | --- |
| AKCP | AKCP sensorProbe/securityProbe |
| Allgemein (Standard-MIBs) | Drucker (Printer-MIB), Linux (Net-SNMP), USV (Standard-MIB, RFC 1628), Windows (SNMP-Dienst) |
| Allied Telesis | Allied Telesis (AlliedWare Plus) |
| APC (Schneider Electric) | APC Rack PDU (AP8xxx, APDU), APC Smart-UPS (Network Management Card), NetBotz |
| Arista | Arista EOS |
| Axis | Axis Netzwerkkameras |
| Barracuda | Barracuda CloudGen Firewall |
| Check Point | Check Point Gaia |
| Cisco | Cisco ASA/Firepower (ASA-Software), Cisco Business/Small Business (CBS, Catalyst 1x00), Cisco Catalyst/ISR (IOS, IOS-XE), Cisco Nexus (NX-OS), Cisco UCS C-Serie (CIMC), Cisco WLC (AireOS) |
| CyberPower | CyberPower USV (RMCARD) |
| D-Link | D-Link DGS/DXS |
| Dell | Dell EqualLogic PS, Dell Networking (OS10), Dell Networking (OS9/FTOS), Dell PowerEdge (iDRAC) |
| Eaton | Eaton ePDU (G3, G4), Eaton USV (Network-M2/ConnectUPS) |
| Extreme Networks | Extreme Networks (EXOS) |
| F5 | F5 BIG-IP |
| Fortinet | FortiGate |
| Fujitsu | Fujitsu PRIMERGY (iRMC) |
| Hikvision | Hikvision NVR/DVR |
| Hirschmann (Belden) | Hirschmann (HiOS, Classic) |
| HPE | HPE FlexNetwork/H3C (Comware), HPE ProLiant (iLO) |
| HPE Aruba Networking | Aruba CX (AOS-CX), Aruba Mobility Controller (AOS 8) |
| Huawei / xFusion | Huawei (VRP), Huawei/xFusion FusionServer (iBMC) |
| HW group | HW group STE2/WLD2 |
| innovaphone | innovaphone (IP-PBX/Gateways) |
| iXsystems | TrueNAS (CORE/SCALE) |
| Juniper Networks | Juniper (Junos) |
| Kemp (Progress) | Kemp/Progress LoadMaster |
| LANCOM | LANCOM Router/Gateways (LCOS), LANCOM VDSL-Router (1803VA, 1926VAG, 1936VAG), LANCOM Mobilfunk-Router (4G/5G), LANCOM Unified Firewall (LCOS FX) |
| Lenovo | Lenovo ThinkSystem (XCC) |
| Meinberg | Meinberg LANTIME |
| MikroTik | MikroTik (RouterOS) |
| Netgear | Netgear Smart/Managed (M4250, M4300, GS7xx) |
| Palo Alto Networks | Palo Alto PAN-OS |
| Peplink | Peplink/Pepwave (Balance, MAX) |
| pfSense / OPNsense | pfSense / OPNsense |
| QNAP | QNAP NAS (QTS/QuTS) |
| Raritan (Legrand) | Raritan PX2/PX3 PDU |
| Rittal | Rittal CMC III |
| Ruckus (CommScope) | Ruckus ICX (FastIron), Ruckus SmartZone, Ruckus ZoneDirector/Unleashed |
| Schleifenbauer | Schleifenbauer PDU |
| SonicWall | SonicWall (SonicOS) |
| Sophos | Sophos Firewall (SFOS) |
| Stormshield | Stormshield SNS |
| Supermicro | Supermicro (BMC) |
| Synology | Synology NAS (DSM) |
| TP-Link | TP-Link JetStream/Omada, TP-Link Omada SX3016F, TP-Link Omada SG3428XPP-M2, TP-Link Omada SG3210XHP-M2, TP-Link Omada Access Point (EAP), TP-Link Omada Controller (OC300/OC400) |
| Ubiquiti | Ubiquiti EdgeSwitch/UniFi Switch |
| Vertiv | Geist Watchdog/Environet (Vertiv), Vertiv Geist PDU (rPDU), Vertiv Liebert (Klima, USV, PDU) |
| VMware (Broadcom) | VMware ESXi |
| Zyxel | Zyxel USG/ZyWALL/ATP (ZLD) |

## Eigene Vorlagensätze

Unter **Einrichten → Sensor-Vorlagen → Vorlagensätze** legt „+ Vorlagensatz“ einen eigenen Satz für den gewählten
Mandanten an, z. B. „Standard-Windows-Server“. Einträge kommen aus eigenen Vorlagen, eingebauten Vorlagen und den
Sensoren der eingebauten Sätze; „Als eigenen“ kopiert einen eingebauten Satz unter eigenem Namen, „Bearbeiten“ passt
ihn für den Mandanten an (siehe oben). Sensoren je Satz und Sätze je
Mandant sind nicht begrenzt.

![Eigener Vorlagensatz](bilder/vorlagensatz-eigen.webp)

- Jeder Eintrag ist eine **Kopie**: Ändert man später eine Vorlage, bleibt der Satz unverändert, ebenso angelegte
  Sensoren, wenn man den Satz ändert oder löscht.
- Rechte wie bei eigenen Vorlagen: Sehen und anwenden können alle mit Rolle im Mandanten des Satzes oder darüber;
  anlegen, ändern und löschen Operatoren und Admins. Untermandanten sehen die Sätze ihrer Eltern nicht.
- Um einen Eintrag zu ändern (z. B. einen Dienstnamen), die Vorlage als eigene Vorlage anpassen, den alten Eintrag im
  Satz entfernen und die eigene Vorlage hinzufügen.
- **Nur für Modelle (ab 1.0.16):** Jeder Eintrag hat ein Feld „alle Modelle“. Stehen dort Texte (mit Komma getrennt,
  z. B. `GS-3628XUP, GS-3652XP`), legt „Anwenden“ den Sensor nur an Geräten an, deren Systembeschreibung oder
  sysObjectID einen davon enthält (ohne Groß/klein). Andere Geräte stehen mit „Modell passt nicht“ in der Liste der
  übersprungenen, Geräte ohne SNMP-Systemdaten mit „Modell unbekannt“. So lässt sich ein Satz auf eine Gruppe mit
  gemischten Modellen anwenden. Die Systembeschreibung steht im SNMP-Teil des Geräts.

## Kennfarben

![Kennfarben](bilder/kennfarben.webp)

Eine **Kennfarbe** ist ein Name mit einer frei gewählten Farbe, z. B. „Neustart verpasst“ in Pink. Ist ein Sensor mit
Kennfarbe nicht OK, erscheint er in dieser Farbe statt in Gelb bzw. Rot: in der Sensorliste, unter Alarme, im Signal von
Gerät und Gruppe, im Dashboard und auf der Wandanzeige.

- **Anlegen** unter Einrichten → Sensor-Vorlagen → Kennfarben (Operatoren und Admins, im gewählten Mandanten). Die
  Farbe ist frei wählbar, braucht aber auf hellem und dunklem Grund je mindestens 3:1 Kontrast; die Vorschau zeigt beide.
  Sehr helle Töne (Zitronengelb) und sehr dunkle (Nachtblau) lehnt die Zentrale ab.
- **Zuordnen** im Reiter „Sensoren“ eines Geräts, Spalte „Kennfarbe“: für eigene Sensoren und für die eingebauten
  Messwerte von Agent und SNMP (Erreichbarkeit, Speicher, Platten, Schnittstellen …). An **Trap-Regeln** mit Wirkung
  Warnung oder Kritisch gilt die Kennfarbe für alle Zustände und Protokolleinträge der Regel.
- **Für eine ganze Herkunft:** Im Reiter „Sensoren“ steht je Vorlage bzw. Vorlagensatz „Kennfarbe für alle …“. Danach
  wählt man „Nur auf <Gerät>“ oder „Auf allen Geräten“ (alle Geräte, deren Sensoren man ändern darf). Sensoren in
  Mandanten, zu denen die Kennfarbe nicht passt, bleiben unverändert; die Meldung nennt ihre Zahl.
- **Im eigenen Vorlagensatz:** Jeder Eintrag kann eine Kennfarbe tragen (Kennfarbe des Mandanten des Satzes oder eines
  übergeordneten). Beim Anwenden bekommt der neue Sensor sie mit.
- **Was bleibt:** Form und Text der Schwere (Dreieck = Warnung, Achteck = kritisch) und die Schwere für
  Benachrichtigungen. OK, Unbekannt, Wartung und Pausiert zeigen nie eine Kennfarbe.
- **Rot gewinnt immer:** Hat ein Gerät mehrere Probleme gleicher Schwere, zeigt es die Farbe ohne Kennfarbe. Eine
  schlimmere Schwere gewinnt trotz Kennfarbe (ein pinker kritischer Sensor steht über einer gelben Warnung). Dasselbe
  gilt für Gruppen und Mandanten.
- **Rechte:** Kennfarben eines Mandanten sehen alle, die ihn, einen Mandanten darunter oder darüber sehen;
  Geschwister nicht. Zuordnen lässt sich eine Kennfarbe nur im eigenen Mandanten oder darunter. Löschen nimmt die
  Farbe von allen Sensoren und Regeln, die Sensoren bleiben. Anlegen, Ändern, Löschen und Zuordnen stehen im Audit-Log.

## Schwellen

Platte und Arbeitsspeicher: Warnung ab 90 %, kritisch ab 95 %; CPU (Mittel über 15 Minuten): 90 % und 98 %;
Entwarnung jeweils 2 Punkte darunter. Ändern lassen sich die Schwellen für die ganze Installation (Einstellungen), je
Mandant und je Gerät (Aktionsmenü „Schwellen …“).

**Hysterese für Sensoren (ab 1.0.16):** Sensoren mit Schwellen „über“ oder „unter“ (SNMP eigene OID, HTTP-JSON,
Leistungsindikator) haben ein Feld **Hysterese**: ein Abstand in der Einheit des Messwerts. Ein Sensor in Warnung oder
kritisch wird erst wieder milder, wenn der Wert die verletzte Schwelle um diesen Abstand hinter sich lässt. Beispiel:
kritisch über 70 °C mit Hysterese 3 bleibt kritisch, bis 67 °C oder weniger gemessen werden. Die Zentrale wertet das aus,
auch für Sensoren auf älteren Agents.

**Flattern (ab 1.0.16, für alle Sensoren):** Wechselt ein Sensor in 30 Minuten viermal oder öfter den Zustand, wird er
erst nach drei guten Ergebnissen in Folge wieder OK; die Meldung lautet dann „Flattert …, jetzt n von 3“. Alarme folgen
dem Zustand und melden deshalb nicht bei jedem Wechsel neu. „Fehlversuche bis zum Alarm“ dämpft die andere Richtung.
Der Verlauf zeigt weiter jedes Ergebnis, wie es kam.

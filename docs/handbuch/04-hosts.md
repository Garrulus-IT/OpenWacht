# 4. Hosts, Gruppen und Abhängigkeiten

![Hosts](bilder/hosts.webp)

Die Seite **Hosts** zeigt alle Geräte des gewählten Mandanten im Gruppenbaum, mit Zustand (Punkt), CPU, RAM und Platte.
Ein Klick öffnet das Gerät mit den Reitern „Übersicht“ (Werte, Verlauf, Graphen) und „Sensoren“.

**Schnellsuche** (ab 1.0.6): **Strg+K** (am Mac ⌘K) oder „Suchen“ oben rechts öffnet ein Suchfeld über alle Geräte,
Sensoren, Mandanten und Seiten, die du sehen darfst, unabhängig vom gewählten Mandanten. Mehrere Wörter grenzen ein
(„db platte“). Treffer am Anfang des Namens stehen vorn, bei gleicher Güte die schlimmsten Zustände. Pfeiltasten wählen,
Enter öffnet: ein Gerät mit seiner Übersicht, ein Sensor das Gerät mit dem Reiter „Sensoren“, ein Mandant wechselt den
Mandanten. Ohne Suchbegriff stehen ab 1.0.12 oben bis zu fünf **zuletzt geöffnete Geräte** (gemerkt nur in diesem Browser,
nur die IDs), darunter die Seiten.

**Bedienung (ab 1.0.12):** Öffnet ein Knopf ein Formular außerhalb des sichtbaren Teils (etwa „Anwenden“ bei einem
Vorlagensatz), rollt die Seite dorthin, und das erste Feld hat den Fokus. **Esc** schließt das Formular, danach steht der
Blick wieder beim Knopf. Nach einer Aktion erscheint unten kurz eine Bestätigung („Sensor angelegt“, „12 Sensoren
angelegt“). Wer eine Seite verlässt, während ein Formular Eingaben enthält, die noch nicht abgeschickt sind, wird vorher
gefragt; das gilt auch beim Schließen des Browserfensters.

![Schnellsuche](bilder/schnellsuche.webp)

![Gerät mit SNMP](bilder/host-snmp.webp)

## Host hinzufügen

![Host hinzufügen](bilder/host-hinzufuegen.webp)

Name, optional Adresse und Gruppe, dann die Art der Überwachung:

- **Mit Agent:** Linux oder Windows; meldet CPU, Arbeitsspeicher, Platten und Sensoren auf dem Rechner
  ([Kapitel 5](05-agent.md)). Es entsteht ein Einmal-Token mit dem fertigen Befehl.
- **Per SNMP:** Switches, Access Points, NAS, Drucker, USV ([Kapitel 6](06-snmp.md)).
- **Nur von außen (Checks):** Die Zentrale prüft Ping, Ports, Webseiten, Zertifikate ([Kapitel 7](07-sensoren-und-vorlagen.md)).

Weitere Quellen im Aktionsmenü eines Geräts (nur Admins): **Proxmox**, **vCenter**, **NetApp ONTAP**,
**XenServer/XCP-ng** und für kleine Standorte ein **Router von AVM** (TR-064). Einrichtung, Rechte und Alarme jeder
Quelle stehen in [Kapitel 19](19-anbindungen.md). Je Gerät gibt es eine dieser Abfragequellen. Läuft auf einem Proxmox-Host auch
ein Agent, sind das zwei Geräte (z. B. `pve-01` mit Agent und `pve-01 (Proxmox)`).

**Adresse am Gerät** (ab 1.0.22): Die Adresse gehört zum Gerät. Eine Abfrage (SNMP, Proxmox, vCenter, …) schreibt
ihre Adresse beim Anlegen und Ändern ins Gerät. Ändert sich die Adresse am Gerät, ziehen die Abfrage und alle Sensoren
mit derselben Adresse mit; Sensoren mit anderem Ziel behalten es. Hat das Gerät eine Abfrage, darf nur ein Admin die
Adresse ändern (die Zugangsdaten werden dafür neu verschlüsselt). Beim Update übernimmt jedes Gerät mit Abfrage deren
Adresse (Migration 0085).

### Seriennummer und MAC-Adressen

Ab 1.0.23 liest OpenWacht zu jedem Gerät Seriennummer und MAC-Adressen, damit ein Inventar es wiederfindet. Sie stehen in der
Schnittstelle unter `GET /api/v1/geraete` (`seriennummer`, `macs`).

- **Agent unter Windows:** Seriennummer aus dem BIOS, MAC-Adressen der Netzwerkkarten.
- **Agent unter Linux:** MAC-Adressen. Die Seriennummer darf dort nur root lesen; der Agent läuft ohne Root und lässt sie weg.
- **SNMP:** MAC-Adressen der Schnittstellen, Seriennummer des Gehäuses (ENTITY-MIB), bei Druckern und Synology aus deren MIB.

Lokal vergebene Adressen (Container, Brücken, zufällige WLAN-Adressen) und Platzhalter wie „Default string“ fallen weg. Zuerst die
Zentrale aktualisieren, dann die Agents: Eine ältere Zentrale lehnt Meldungen mit den neuen Angaben ab.

## Netz durchsuchen

![Netz durchsuchen](bilder/netzsuche.webp)

Ab 1.0.22, nur für Admins: **Hosts → Netz durchsuchen**. Einen Bereich angeben (z. B. `10.64.13.0/24`, höchstens
`/16`) und optional ein SNMP-Zugangsprofil ([Kapitel 6](06-snmp.md)). Die Zentrale pingt jede Adresse (64 gleichzeitig),
fragt den DNS-Namen ab und mit dem Profil per SNMP Name, Beschreibung, Standort und Typ (`sysObjectID`), auch bei
Geräten, die keinen Ping beantworten. Die Liste zeigt nur Adressen, die noch keinem Gerät gehören; Name und Gruppe
lassen sich vorher anpassen. **Zum Monitoring hinzufügen** legt je Zeile ein Gerät an: mit SNMP-Antwort mit
SNMP-Abfrage über das Profil, sonst mit einem Ping-Sensor. Vorlagensätze danach wie gewohnt anwenden.

- Erlaubt sind nur Bereiche in den freigegebenen Netzen der Installation und des Mandanten; die Zentrale verbindet sich
  nirgends sonst hin. Netze, die nur ein Sammler erreicht, durchsucht sie nicht.
- Je Person läuft eine Suche. Das Ergebnis liegt eine Stunde im Speicher der Zentrale und nie in der Datenbank; jede
  Suche steht im Audit-Log (`netz.durchsucht`).
- Eine `/16` dauert je nach Netz einige Minuten (jede stumme Adresse wartet eine Sekunde auf Ping und mit Profil bis zu
  drei Sekunden auf SNMP).

## Mehrere Geräte bearbeiten

**Mehrere bearbeiten** (ab 1.0.12, für Operatoren und Admins) zeigt die Geräte als Kacheln zum Markieren, mit Filter
nach Name, Adresse oder Gruppe und „alle“. Die Leiste unten wirkt auf alle markierten Geräte:

- **Vorlage anwenden …:** eine Vorlage oder einen Vorlagensatz für alle markierten anlegen; das Ergebnis nennt, was
  übersprungen wurde (z. B. SNMP-Sensoren bei Geräten ohne SNMP).
- **Wartung …:** Wartung mit Dauer und Grund setzen; **Wartung beenden** für alle markierten in Wartung.
- **Gruppe …:** einer Gruppe zuordnen oder aus ihr nehmen; geht nur für Geräte eines Mandanten.
- **Sensor entfernen … (ab 1.0.16):** einen Sensor nach Namen an allen markierten Geräten löschen, zum Beispiel
  „LANCOM: Lüfter“. Die Liste schlägt die Namen der Sensoren an den markierten Geräten vor, mit der Zahl der kritischen.
  Mit **„Nur dort, wo er gerade kritisch ist“** bleiben die Sensoren an Geräten, an denen er passt. „Prüfen“ nennt erst
  die Zahl, dann wird gelöscht (mit Verlauf und Zustand, im Audit-Log als `check.name_geloescht`).
- **Alarme bestätigen …:** alle offenen, unbestätigten Alarme der markierten Geräte auf einmal, mit einem Kommentar
  (siehe [Kapitel 8](08-alarme-und-wartung.md#mehrere-alarme-auf-einmal-bestätigen)). Der Knopf nennt die Zahl.

Jede Aktion läuft je Gerät mit deinen Rechten. Was scheitert, steht danach mit Grund da; der Rest ist erledigt.

## Gruppen

![Gruppen ordnen](bilder/gruppen.webp)

**Gruppen ordnen:** Gruppen je Mandant als Baum (bis 4 Ebenen), Reihenfolge von Hand, Geräte per Auswahl oder Ziehen
zuordnen. Wird eine Gruppe mit Inhalt gelöscht, rutschen Geräte und Untergruppen eine Ebene höher. Gruppen ordnen die
Übersicht und die Wandanzeige und sind Ziel für Wartungsfenster und Vorlagen. Unter Hosts sind Gruppen ab Werk **zugeklappt** (ab 1.0.6) und
zeigen trotzdem den schlimmsten Zustand und die Zahl der Geräte mit Problemen; „Alle aufklappen“ öffnet alle. Welche offen
sind, merkt sich der Browser.

### Zusätzlich in einer Gruppe des übergeordneten Mandanten

Ein Gerät eines Untermandanten kann **zusätzlich** in einer Gruppe eines übergeordneten Mandanten stehen, z. B. der
Switch der Fertigung in der Gruppe „Netzwerk“ der IT. Unter „Gerät bearbeiten“ steht dafür je übergeordnetem Mandanten
eine Auswahl „Zusätzlich in Gruppe von …“, je Mandant höchstens eine Gruppe. Einstellen darf das, wer im übergeordneten
Mandanten Gruppen pflegt (Operator oder Admin dort); die Auswahl erscheint in einer Ansicht ab diesem Mandanten mit
„mit Untermandanten“.

- **Das Gerät bleibt, wo es ist:** Mandant, eigene Gruppe, Rechte, Sensoren und Alarme bleiben beim Untermandanten.
- **Die Ansicht entscheidet:** Ansichten ab dem übergeordneten Mandanten (Hosts mit Untermandanten, Wandanzeige mit
  Untermandanten, Desktop-App) zeigen das Gerät in dessen Gruppe, Ansichten des Untermandanten in seiner eigenen. Gibt
  es mehrere übergeordnete Mandanten mit Gruppe, gilt die des obersten in der Ansicht. Das Gerät steht immer genau
  einmal im Baum und wird nicht doppelt gezählt.
- **Der Untermandant erfährt davon nichts:** Wer nur den Untermandanten sieht, sieht weder die Gruppe noch, dass es sie
  gibt.
- Wird die Gruppe gelöscht, rutscht das Gerät wie die eigenen eine Ebene höher; auf der obersten Ebene endet die
  zusätzliche Zuordnung. Zieht das Gerät in einen anderen Mandanten um, bleibt sie nur bei Mandanten, die auch über dem
  neuen liegen. Im Audit-Log des übergeordneten Mandanten steht `geraet.gruppe_oben`.
- Per API: `PUT /api/v1/geraete/{id}/gruppe-oben` mit `mandant_id` und `gruppe_id` (leer = herausnehmen).

## Abhängigkeiten

Unter „Gerät bearbeiten“ kann ein Gerät **von einem Elterngerät abhängen** (z. B. Drucker hinter einem Switch; keine
Kreise). Ist das Elterngerät nicht erreichbar (Ping kritisch, Agent stumm oder Abfragequelle stumm), gibt es für die
Geräte darunter keine eigenen Alarme; Hosts zeigt „nicht erreichbar wegen …“. Entwarnungen gehen weiter raus.

**Das ausgefallene Gerät selbst** (ab 1.0.22): Ist ein Gerät nicht erreichbar (Ping kritisch, Agent oder Abfrage
stumm), melden seine übrigen Sensoren (Ports, Webseiten, eigene OIDs) danach nichts Eigenes mehr; sie sind Folgen des
Ausfalls. So kommt ein Ausfall als **eine** Meldung, nicht als zweite Mail ein paar Minuten später, wenn die Ports
ihre Fehlversuche voll haben. Fallen sie im selben Durchlauf aus wie der Ping, stehen sie mit in der Meldung.

**Über die Mandantengrenze:** Das Elterngerät darf im selben **oder in einem übergeordneten Mandanten**
liegen, z. B. hängt der Switch der Fertigung am Kernswitch der IT. Fällt der Kernswitch aus, ruhen die Alarme der
Fertigung dahinter wie bisher. Nicht erlaubt sind die Gegenrichtung (oben hängt von unten ab) und Geräte von
Geschwistern; das prüft auch die Datenbank.

- Setzen kann es nur, wer beide Geräte sieht, also z. B. ein Admin oder Operator der IT.
- Wer nur den Untermandanten sieht, liest „hängt ab von einem Gerät des übergeordneten Mandanten“ bzw. „nicht
  erreichbar wegen eines Geräts des übergeordneten Mandanten“, ohne Namen. Auch der Hinweis „Alarme unterdrückt“ nennt
  ihm keinen Namen. Ändern oder lösen kann er diese Abhängigkeit nicht; das macht der übergeordnete Mandant.
- Im Schichtenplan der Topologie hängt das Netz des Untermandanten dann am Gerät oben, wenn die Ansicht beide Mandanten
  zeigt.

## In einen anderen Mandanten verschieben

Ab 1.0.6, im Menü des Geräts: **In anderen Mandanten verschieben …**, neuen Mandanten wählen, „Verschieben“. Das dürfen
nur Admins, die **beide** Mandanten verwalten (z. B. ein Admin des gemeinsamen übergeordneten Mandanten).

![Gerät verschieben](bilder/geraet-verschieben.webp)

- **Zieht mit um:** Agent (ohne neue Registrierung: Das Zertifikat enthält nur die ID des Agents, den Mandanten kennt
  die Zentrale), Abfrage (SNMP, Proxmox, vCenter, FRITZ!Box, NetApp, XenServer; die Zugangsdaten werden für den neuen
  Mandanten neu verschlüsselt), Sensoren, Schwellen, Trap-Regeln des Geräts, Ausnahmen, offene und beendete Alarme,
  Verlauf und Messwerte.
- **Fällt weg:** Gruppe, Abhängigkeiten in beide Richtungen, Wartungen und Wartungsfenster des Geräts, Kennfarben, die im
  neuen Mandanten nicht gelten, Freigaben für Agent-Updates und unbenutzte Registrierungs-Tokens.
- **Abgelehnt** mit Hinweis, wenn die Abfrage über den Sammler eines anderen Geräts läuft oder der Agent des Geräts für
  andere Geräte sammelt, wenn ein SNMP-Profil im neuen Mandanten nicht gilt oder wenn eine Trap-Regel über „beendet“ mit
  einer Regel ohne dieses Gerät verbunden ist. Erst lösen, dann verschieben.
- Danach gelten die **Netze des neuen Mandanten**: Liegt ein Ziel dort nicht in den freigegebenen Netzen, schlagen die
  betroffenen Sensoren fehl. Im Audit-Log beider Mandanten steht `geraet.verschoben`.

## Topologie

**Schichtenplan (Standard):** **Topologie** in der Seitenleiste zeigt das Netz in festen Spalten
Internet → Kern → Verteilung → Access → Endgeräte, je Mandant in einem Band. Endgeräte stehen als Zeichen in der Zeile
ihres Switches. Ruhige Switche nebeneinander fallen zu einer Zeile zusammen („sw-401 … sw-408, 8 Switche, alle OK“),
ein Band ohne Problem zu einer Zeile; ein Klick klappt beides auf.

![Topologie als Schichtenplan](bilder/topologie.webp)

- **Woher die Spalte kommt:** Die Wurzel ist ein Gerät mit der Ebene „Internet“, sonst je Mandant das Gerät, von dem die
  meisten anderen abhängen, sonst der Switch mit den meisten LLDP-Nachbarn. Darunter zählt die Tiefe: 1 Kern,
  2 Verteilung, ab 3 Access. Geräte ohne eigene Kinder und mit weniger als acht Ports sind Endgeräte, ebenso
  Rechner mit Windows oder Linux, auch wenn sie über SNMP viele Netzwerkkarten melden. Jedes Gerät hängt
  im Plan an einem Gerät darüber: zuerst „hängt ab von“, sonst der LLDP-Nachbar, der der Wurzel am nächsten ist.
  Stimmt die Automatik nicht, legt im Seitenfeld unter „Einordnen“ (oder per API, Feld `ebene`) eine feste Ebene fest
  (Operator und Admin; Migration 0074). Ein Gerät steht immer rechts von dem Gerät, an dem es hängt.
- **Ursache:** Oben steht je Ursache eine Zeile, z. B. „sw-441 · Port 12 an sw-vert-3 down seit 18:10 · 4 Geräte
  dahinter ruhen“. Ursache ist ein ausgefallenes Gerät, hinter dem andere ruhen (dieselbe Regel wie bei den Alarmen,
  „hängt ab von“), und zusätzlich ein überwachter Port im Zustand down, an dem laut LLDP zuletzt ein Gerät aus OpenWacht
  hing. Dafür merkt sich die Zentrale je Port den Nachbarn, der dort verschwunden ist, bis zu 30 Tage. Die Ursache trägt
  ein rotes Achteck an ihrer Verbindung nach oben, die Geräte dahinter stehen grau gestrichelt. Fehlt bei ihnen „hängt
  ab von“, sagt das Seitenfeld, dass ihre Alarme weiterlaufen.
- **Seitenfeld:** Ein Klick auf ein Gerät (ohne Auswahl: die erste Ursache) zeigt einen Satz, warum es so steht
  („Nicht erreichbar: Port 12 an sw-vert-3 down …“, „Erreichbar über sw-vert-1, sw-core …“), die Frontblende mit den
  Ports (bei einer Port-Ursache die des Switches mit dem toten Port), den **Weg zum Internet** mit der Bruchstelle und
  die Geräte dahinter. Meldet ein Gerät seinen Switch nur per LLDP, bietet das Seitenfeld an, ihn als „hängt ab von“ zu
  übernehmen; dann ruhen seine Alarme, wenn der Switch ausfällt.
- Bedienung mit der Tastatur: Jede Karte ist ein Knopf, die Reihenfolge folgt den Zeilen. Auf schmalen Bildschirmen
  stehen die Karten eingerückt untereinander, ohne Linien; jede nennt dann das Gerät, an dem sie hängt.

**Netzbild und Abhängigkeiten:** Der Knopf „Netzbild und Abhängigkeiten“ über dem Plan zeigt die bisherige Ansicht; die
Wahl bleibt im Browser gespeichert. Dort stehen die Abhängigkeiten als Bäume, je Mandant: oben das Gerät, von dem andere
abhängen, darunter die abhängigen Geräte, mit eigenen Kindern auch über mehrere Ebenen. Jedes Gerät trägt seinen
Zustand (Form und Farbe); der farbige Rand links ist die Linie zu ihm in seinem Zustand, gestrichelt, wenn es ruht
(Elterngerät nicht erreichbar), unbekannt oder noch nicht geprüft ist. Ein Klick öffnet das Gerät. Geräte ohne
Abhängigkeit in beide Richtungen stehen nur als Zahl darunter. Die Seite zeigt nur, was du auch unter Hosts siehst.

**Netzbild (ab 1.0.11):** Über den Bäumen zeigt die Seite, welche Geräte miteinander verbunden sind. Das Bild entsteht
von selbst aus den Nachbarn, die Geräte mit SNMP-Abfrage per LLDP melden; einzurichten ist nichts, LLDP muss nur an
den Switches eingeschaltet sein.

- Jedes Gerät steht als Karte mit seinem Zustand; ein Klick öffnet es unter Hosts. Das Gerät mit den meisten
  Verbindungen steht oben, die anderen in Ebenen darunter.
- Ab 1.0.16 passt sich das Bild der Breite an und scrollt nie seitlich: Eine Ebene mit mehr Geräten, als nebeneinander
  passen, bricht in weitere Reihen um; Linien über eine Reihe hinweg laufen durch eine Gasse am Rand. Über dem Bild
  ändern **− / +** die Größe der Karten (**100 %** setzt zurück, der Browser merkt sich die Wahl), **Vollbild** nutzt
  den ganzen Bildschirm.
- Jede Linie ist eine gemeldete Verbindung, an beiden Enden steht der Port. Eine dicke Linie steht für mehrere
  Verbindungen zwischen denselben Geräten (zum Beispiel ein Bündel).
- Ein Nachbar wird einem Gerät zugeordnet, wenn sein LLDP-Name zum Namen des Geräts in OpenWacht passt oder zu dem
  Namen, den das Gerät per SNMP von sich meldet. Groß- und Kleinschreibung und die Domäne zählen nicht
  („SW-Keller.intern.example“ passt zu „sw-keller“); bei mehreren Treffern wird nichts zugeordnet.
- Nachbarn ohne Gerät in OpenWacht (Access Points, Telefone, fremde Switches) stehen unter dem Bild je Gerät als graue
  Marken mit dem Port. Die Karte des Geräts nennt ihre Zahl. Ab 1.0.12 öffnet ein Klick auf eine Marke (mit „+“) das
  Formular „Ins Monitoring aufnehmen“ wie im Bild der Ports ([Kapitel 6](06-snmp.md)); Leser sehen die Marken ohne
  Klick.
- Das Netzbild ersetzt die Abhängigkeiten nicht: Welche Alarme ruhen, wenn ein Gerät ausfällt, bestimmt weiter
  „hängt ab von“.

## Zertifikate

**Zertifikate** in der Seitenleiste listet alle Sensoren „TLS-Zertifikat“ im gewählten Bereich: Adresse, Gerät,
Ablaufdatum, Resttage und Aussteller (bei einem Problem wie falschem Namen stattdessen der Hinweis), das zuerst
ablaufende oben. „Bald fällig“ zeigt nur Zertifikate, die in den nächsten 14, 30, 60 oder 90 Tagen ablaufen, „Mit
Problem“ nur Warnung, Kritisch und Unbekannt. Ein Klick auf das Gerät öffnet es. Datum und Aussteller stammen aus dem
letzten Lauf des Sensors; neue Zertifikate kommen über einen Sensor am Gerät dazu. Die Seite zeigt nur, was du auch
unter Hosts siehst.

![Zertifikate](bilder/zertifikate.webp)

## Darstellung

Unter **Mein Profil → Oberfläche → Darstellung**: wie System, hell oder dunkel. Die Wahl gilt je Browser.

![Hosts, dunkel](bilder/hosts-dunkel.webp)

Auf dem Handy klappt die Seitenleiste ein:

![Dashboard auf dem Handy](bilder/dashboard-handy.webp)

## Dashboard und Wandanzeige

Das **Dashboard** besteht aus Widgets (Zustand, Sensoren nicht OK, aktive Alarme, CPU und RAM, vollste Platten,
Alarme je Tag, Platten-Prognose, Verfügbarkeit, Graph, Sonnendiagramm, Ereignisse). Jeder Benutzer stellt es sich
selbst zusammen; das Layout liegt bei seinem Konto und folgt ihm auf jedes Gerät.

Ab 1.0.7 ist es frei anpassbar. „✎ Anpassen“ schaltet in den Bearbeiten-Modus:

- **Größe:** Jedes Widget ist 2 bis 12 Spalten breit und 1 bis 6 Reihen hoch. Die Ecke ◢ unten rechts ziehen, oder
  über ⚙ Breite und Höhe wählen (so geht es auch mit der Tastatur).
- **Reihenfolge:** am ⠿ ziehen oder ▲▼. Lücken füllt das Raster von selbst mit den nächsten passenden Widgets.
- **⚙ Einstellungen:** eigener Titel, Größe, Seite, fester Mandant und der Inhalt (Graph: Wert, Zeitraum, Gerät).
- **⧉ verdoppeln, ✕ entfernen, „+ Widget hinzufügen“:** Jede Art gibt es beliebig oft, zum Beispiel „Zustand“ einmal
  je Standort mit festem Mandanten. Widgets sind nicht begrenzt.
- **Seiten:** beliebig viele benannte Seiten (z. B. „Leitstand“, „Auslastung“) als Reiter über dem Raster; „+ Seite“,
  „Umbenennen“ und „Seite löschen“ stehen im Bearbeiten-Modus rechts neben den Reitern.
- **Standard wiederherstellen** verwirft alle Seiten und Widgets.

Neue Widgets ab 1.0.7:

| Widget | zeigt |
| --- | --- |
| Zertifikate | die TLS-Zertifikate im Bereich, das zuerst ablaufende oben |
| Wartung | laufende Wartungen und die nächsten Wartungsfenster |
| Einzelner Sensor | einen gewählten Sensor groß mit Zustand, Meldung und „seit“ |
| Uhr | Uhrzeit und Datum, für den Leitstand |
| Notiz | eigenen Text, höchstens 500 Zeichen, etwa die Nummer der Bereitschaft |

![Dashboard anpassen](bilder/dashboard-anpassen.webp)

**Fenstergröße:** Das Raster richtet sich nach dem Platz, den es hat. Ab etwa 780 px Breite stehen 12 Spalten
nebeneinander, darunter sechs (Widgets halb oder ganz breit), am Handy eine. Der Knopf **„⤢ An Fenster anpassen“**
teilt zusätzlich die Höhe des Fensters unter den Reihen auf, sodass das ganze Dashboard ohne Rollen auf den Bildschirm
passt, auch im Vollbild auf einem großen Leitstand-Bildschirm. Werden die Reihen dabei zu niedrig (unter etwa
110 px), bleibt es beim Rollen. Die Wahl merkt sich der Browser, nicht das Konto, weil ein Wandbildschirm etwas anderes
braucht als ein Notebook.

![Dashboard an die Fensterhöhe angepasst](bilder/dashboard-fenster.webp)

„Zustand“ zeigt ab 1.0.6 je Zeile Geräte und Sensoren die Zahlen je Zustand, Kritisch, Warnung und Unbekannt groß vorn.
Der Balken darunter gibt die Verteilung wieder; jedes Problem ist darin mindestens so breit, dass es zu sehen bleibt, auch
unter Tausenden OK-Sensoren (dann nicht maßstabsgetreu). Ein Klick auf „Geräte“ öffnet die Hosts, auf „Sensoren“ die
Alarme.

Die **Wandanzeige** (Einrichten → Wandanzeigen) zeigt ein Sonnendiagramm Mandant → Gruppen → Geräte ohne Anmeldung
über einen geheimen Link (nur einmal angezeigt, mit QR-Code). Löschen sperrt die Anzeige sofort.

In der Liste der Wandanzeigen (nur Admins des Mandanten):

- **Klick auf den Namen** öffnet eine **Vorschau** in einem neuen Tab, in deiner Sitzung und ohne Link. Sie zeigt genau
  den Ausschnitt des Bildschirms (mit oder ohne Untermandanten), auch wenn du selbst mehr siehst. Die Netzfreigabe der
  Anzeige gilt für die Vorschau nicht.
- **Neuer Link** ersetzt den Link nach Rückfrage: Der alte Link und alle damit angemeldeten Bildschirme gelten sofort
  nicht mehr, der neue erscheint einmal mit QR-Code. Gespeichert ist weiter nur sein Hash; das steht im Audit-Log.
- **Ton** (1.0.2): ab Werk nur bei Kritisch mit Bling; wahlweise aus oder bei Warnung und Kritisch, mit Klang,
  Lautstärke und leisem Ton bei Entwarnung. Der Ton klingt, wenn ein Gerät neu in Warnung oder Kritisch geht. Am
  Bildschirm muss einmal **Ton einschalten** angeklickt werden (rechts oben in der Seitenleiste), sonst spielen Browser
  keinen Ton ab; nach einem Neuladen der Seite erneut. Das steht im Audit-Log.

- **Ansicht**: Je Anzeige wählst du, was der Bildschirm zeigt. Der Bildschirm übernimmt die Änderung mit
  der nächsten Abfrage, ohne neuen Link. Das steht im Audit-Log.
  - **Sonnendiagramm** (ab Werk): wie unten beschrieben.
  - **Lageplan:** Jede Gruppe (oder jeder Untermandant) ist ein Raum an seinem festen Platz; ein Raum bekommt so viel
    Fläche, wie sein Inhalt braucht. Darin stehen die auffälligen Geräte zuerst, das schlimmste vorn, als große Form
    mit Namen; die ruhigen folgen als leise Punkte. Passt nicht alles, endet der Raum mit „+ n weitere“ in Form und
    Farbe des schlimmsten verdeckten Zustands. Ist ein Raum schmal, wird die Schrift der Namen in seiner Reihe kleiner.
  - **Plakat:** die Gruppen untereinander in fester Reihenfolge; die Schrift wächst mit der Schwere. Aus der größten
    Entfernung lesbar.
  - **Fokus:** Die wichtigste Meldung füllt die Wand (das schlimmste Gerät, bei gleicher Schwere das neueste),
    darunter alle Gruppen in einer Leiste.
  - **Relief:** Jede Gruppe ist eine Stelle in einer Ebene, immer am selben Platz. Probleme türmen dort Höhenlinien
    auf: Kritisch vier, Warnung und Bestätigt zwei, Unbekannt eine. Je schwerer, desto höher der Berg; ein ruhiger Ort
    ist eine flache, leise Linie.
- **Meldungen zeigen** (im selben Dialog, ab Werk aus): Die Anzeige läuft ohne Anmeldung; wer den Link hat
  oder vor dem Bildschirm steht, liest mit. Deshalb bekommt sie ab Werk nur Gerät, Zustand und seit wann. Erst mit dem
  Haken liefert die Zentrale dieser einen Anzeige auch Sensor und Meldung des auffälligen Geräts („Platte C: 97 %“),
  nie Messwerte ruhiger Sensoren.

![Wandanzeigen verwalten](bilder/wandanzeige-verwaltung.webp)

![Wandanzeige, Ansicht „Lageplan“](bilder/wandanzeige-lageplan.webp)

![Wandanzeige, Ansicht „Plakat“](bilder/wandanzeige-plakat.webp)

![Wandanzeige, Ansicht „Fokus“](bilder/wandanzeige-fokus.webp)

![Wandanzeige, Ansicht „Relief“](bilder/wandanzeige-relief.webp)

Das **Sonnendiagramm:**


![Wandanzeige](bilder/wandanzeige.webp)

Die Übersicht ist für den Blick aus der Entfernung gebaut:

- **Laut ist nur, was ein Problem hat.** Geräte mit Warnung, Kritisch, Bestätigt oder Unbekannt stehen einzeln, breit,
  mit Namen und Zustandsform und ragen über den Rand. Geräte, die OK oder in Wartung sind, stehen je Gruppe als ein
  dunkles Feld mit ihrer Zahl („44 OK“, „5 Wartung“).
- **Die Breite folgt der Wichtigkeit, nicht der Zahl der Geräte.** Eine Gruppe mit Problemen wird größer; 4000 gesunde
  Geräte verdrängen nichts.
- **Bei sehr vielen Problemen** fallen Geräte derselben Gruppe mit demselben Zustand zu einem Feld zusammen („37
  Kritisch“), bei einer Störung überall bleibt je Gruppe ein Feld („12 Probleme“) in der Farbe des schlimmsten Zustands.
  Die Namen stehen dann in der Liste „Aktuell“. So bleibt die Anzeige auch mit mehreren tausend Geräten lesbar.
- **Schrift und Abstände wachsen mit dem Bildschirm:** Auf einem Bildschirm mit 2160 Zeilen ist alles doppelt so groß
  wie bei 1080 Zeilen. Die Sonne nutzt die volle Höhe, der Rest der Breite gehört der Leiste.

Rechts daneben (bei hochkant gestelltem Bildschirm darunter):

- **Uhr** mit Sekunden, dazu „Stand“ der letzten Daten. Bleiben die Sekunden stehen, ist die Seite eingefroren
  (Browser hängt); fehlt die Verbindung zur Zentrale, erscheint ein roter Hinweis, nach zwei Minuten wird das
  Diagramm grau.
- **Zahlen je Zustand**, Zustände ohne Gerät treten zurück; Kritisch und Warnung stehen als volle Farbfläche.
- **Aktuell:** die Geräte, die nicht OK sind, schlimmste zuerst, mit Mandant und Gruppe und gegebenenfalls dem Namen der
  Kennfarbe. Die Liste füllt den Platz der Leiste, auf breiten Bildschirmen in mehreren Spalten. Passt nicht alles,
  fallen Geräte derselben Gruppe mit demselben Zustand zu einer Zeile zusammen („12 Geräte“), zuerst bei Unbekannt,
  zuletzt bei Kritisch; der Rest steht als Zahl.
- **Kennfarben:** alle Kennfarben, die die Anzeige kennt, mit der Zahl der Geräte, die gerade in dieser Farbe stehen.
  Die Anzeige zeigt weiter nur Namen und Farben, keine Sensoren und keine Meldungen.

**Vollbild und Ansicht „Namen“** (ab 1.0.6), am Bildschirm und in der Vorschau:

- **Vollbild** (Knopf unten links oder Taste **F**) blendet die Leisten des Browsers aus; Esc beendet es.
- **Alle Namen** (Taste **N**) zeigt nur das Sonnendiagramm, so groß es geht, mit dem Namen der Anzeige und der Uhr
  darüber. Jedes Gerät ist beschriftet, die Schrift wird dafür bei vielen Geräten kleiner statt wegzufallen. Zahlen,
  „Aktuell“ und Kennfarben stehen nur in der Übersicht; „Übersicht“ bzw. N schaltet zurück.
- Die Ansicht steht in der Adresse (`/anzeige?ansicht=namen`): Ein Bildschirm, der mit dieser Adresse startet, zeigt
  gleich die Namen. Gespeichert wird im Browser nichts.
- Nach drei Sekunden ohne Maus verschwinden Mauszeiger und Knöpfe.

![Wandanzeige, Ansicht „Namen“](bilder/wandanzeige-namen.webp)

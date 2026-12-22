# 6. SNMP, Zugangsprofile und CSV-Import

## SNMP an einem Gerät

Am Gerät im Aktionsmenü „SNMP einrichten“ (oder bei „Host hinzufügen“ → „Per SNMP“): Adresse, Port (161), Takt,
Version und Zugangsdaten bzw. ein **Profil**.

- **v1/v2c:** Community. Sie wird im Klartext übertragen; die Oberfläche kennzeichnet das.
- **v3:** nur **authPriv** mit SHA-1/SHA-2 und AES-128/192/256. **MD5 und DES** gehen für Geräte, die
  nichts anderes können (z. B. manche Access Points); Auswahl und Anzeige kennzeichnen sie als „schwach“. DES lässt
  sich mit vertretbarem Aufwand entschlüsseln, Anfragen fälschen geht ohne Passwort trotzdem nicht. Besser als v2c; kann
  das Gerät SHA und AES, das einstellen. 3DES und Stufen ohne Verschlüsselung gehen weiter nicht.

Gelesen werden feste Werte (keine MIB-Dateien): Name, Laufzeit (Neustart), CPU, Arbeitsspeicher, Platten,
Schnittstellen mit Verkehr, Temperaturen, Toner, USV und RAID bei Synology. „Schnittstelle down“ alarmiert nur
für Ports, die man als überwacht markiert. Antwortet ein Gerät drei Intervalle nicht, gibt es „antwortet nicht“.

**Wenn das Gerät antwortet, aber nichts freigibt:**

- „Das Gerät antwortet, gibt diesem Benutzer aber keine Rechte“ (SNMP: `authorizationError`): Benutzer, Passwörter und
  Verfahren stimmen. Am Gerät fehlt die Zuordnung des Benutzers zu einer Gruppe, das Zugriffsrecht der Gruppe für
  authPriv oder die dort genannte Lese-Ansicht. An OpenWacht ist nichts zu ändern. Das Gerät gilt damit nicht als
  ausgefallen: Statt „antwortet nicht“ (kritisch) gibt es eine Warnung.
- „gibt … Name, Beschreibung und Laufzeit nicht frei“: Die Lese-Ansicht am Gerät enthält MIB-2 (`1.3.6.1.2.1`) nicht,
  nur den Zweig des Herstellers. Das Gerät ist trotzdem grün, eigene OIDs aus dem freigegebenen Zweig gehen. Es fehlen
  Schnittstellen, Laufzeit und die Erkennung des Modells, damit auch Vorlagensätze mit Modell-Filter. Fragt ein Agent
  als Sammler ab, braucht er dafür dieselbe Version wie die Zentrale.

**Verkehr mit 32-Bit-Zählern (ab 1.0.16):** Hat ein Gerät für einen Port nur 32-Bit-Zähler (ohne `ifHCInOctets`),
läuft der Zähler an schnellen Ports zwischen zwei Abfragen womöglich mehrfach über, an 1 Gbit/s alle 34 Sekunden. Wie
oft, verraten die Zähler nicht. OpenWacht zeigt den Verkehr dann als Untergrenze mit „≥“; genau wird er mit
64-Bit-Zählern (SNMP v2c oder v3 statt v1) oder einem kürzeren Abfrageintervall.

**Bild der Ports (ab 1.0.10):** Hat ein Gerät mindestens acht physische Ports und ist es kein Rechner mit Windows oder
Linux (erkannt an sysObjectID und Systembeschreibung), steht über der Tabelle der
Schnittstellen ein Bild wie die Frontplatte: zwei Reihen, ungerade Ports oben, gerade unten, Uplinks rechts abgesetzt.
Die Nummer zählt die physischen Ports in der Reihenfolge des Geräts; der Name des Geräts für den Port steht in den
Einzelheiten. Jeder Port zeigt seinen Zustand als Form und Farbe: verbunden, nicht verbunden, nicht verbunden und
überwacht (rot), abgeschaltet (gestrichelt). Ein Klick auf einen Port zeigt darunter Status, Geschwindigkeit, Verkehr
mit Verlauf und neue Fehler, und dort lässt sich der Port als überwacht markieren.

**Karten und Stacks (ab 1.0.13):** Heißen die Ports wie bei einem Chassis mit Karten (Aruba 5400R: „A1“ bis „F24“)
oder wie bei einem Stack („1/1“, „2/1“ …), zeigt das Bild jede Karte oder jedes Mitglied als eigene Zeile mit dem
Buchstaben oder der Nummer links und der Zahl der verbundenen Ports. Die Nummer am Port zählt dann auf der Karte; die
Einzelheiten nennen den Port mit vollem Namen („Port C7“). Ein freier Slot zwischen zwei bestückten erscheint als
Blende „kein Modul gemeldet“. PoE ordnet das Bild auch bei mehreren PoE-Gruppen zu: Gruppe 1 ist Slot A oder
Mitglied 1, Gruppe 2 Slot B oder Mitglied 2 und so weiter.

**PoE je Port:** Meldet das Gerät die POWER-ETHERNET-MIB, steht am Port „PoE“, wenn er Strom liefert, und „PoE!“ bei
einem PoE-Fehler. In den Einzelheiten legt „PoE-Sensor für diesen Port anlegen“ einen Sensor an, der kritisch wird,
sobald der Port keinen Strom mehr liefert, etwa für Access Points oder Kameras. OpenWacht ordnet den PoE-Port n der
Schnittstelle mit dem Index n zu; das stimmt bei üblichen Switchen mit einer PoE-Gruppe. Bei mehreren Gruppen (Stack)
bleibt PoE im Bild weg. Fragt ein Agent als Sammler das Gerät ab, braucht er dafür die Version 1.0.10.

**Nachbar je Port (ab 1.0.11):** Meldet das Gerät seine Nachbarn per LLDP, stehen in den Einzelheiten eines Ports unter
„Nachbar (LLDP)“ der Name des Nachbarn und dessen Port, etwa „sw-keller, Port GigabitEthernet 1/24“; derselbe Text
steht im Hinweis, wenn die Maus auf dem Port ruht. Gelesen werden aus der LLDP-Tabelle nur diese beiden Angaben,
je höchstens 64 Zeichen, und nur der aktuelle Stand ohne Verlauf. Ist die Portkennung des Nachbarn eine
MAC-Adresse, steht sie als solche da. Auch Telefone und PCs können sich per LLDP melden: Ihr Gerätename erscheint
dann ebenfalls. Fragt ein Agent als Sammler das Gerät ab, braucht er dafür die Version 1.0.11.

**Nachbarn aufnehmen (ab 1.0.12):** Ist ein Nachbar schon ein Gerät in OpenWacht, öffnet ein Klick auf seinen Namen
dieses Gerät. Ist er es noch nicht, steht daneben „+ Ins Monitoring aufnehmen“ (für Operatoren und Admins). Das öffnet
ein kurzes Formular: Name aus LLDP, Adresse aus der Verwaltungsadresse, die der Nachbar per LLDP meldet (falls er eine
meldet), dazu zwei Haken, beide ab Werk an: „Hängt ab von <Switch>“ und „Ping-Sensor anlegen“ (nur mit Adresse). Das
Gerät kommt in Mandant und Gruppe des Switches; danach öffnet es sich, und dort richtet man Agent, SNMP oder weitere
Sensoren ein. Liegt die Adresse nicht in der Netzfreigabe, legt OpenWacht das Gerät trotzdem an und meldet, dass der
Ping-Sensor fehlt. Die Verwaltungsadresse liest die Abfrage ab 1.0.12 (über einen Sammler mit Agent 1.0.12).

**Geschwindigkeit und „seit wann“ (ab 1.0.11):** Ein Port, der verbunden ist, aber weniger als 1 Gbit/s ausgehandelt
hat, trägt im Bild ein Dreieck statt des Kreises. Das ist ein Hinweis, kein Alarm: Drucker und Telefone können oft
nur 100 Mbit/s; bei einem PC oder Access Point deutet es auf ein schlechtes Kabel. Die Einzelheiten nennen außerdem,
seit wann der Port in seinem Zustand ist, wenn das Gerät den Zeitpunkt des letzten Wechsels meldet.

**Neustart:** Die Laufzeit kommt aus `hrSystemUptime` (Laufzeit des Rechners); nur wenn ein Gerät sie nicht liefert,
aus `sysUpTime`. Diese zählt nur den SNMP-Dienst und springt auch zurück, wenn nur er neu startet. Erkannt wird ein
Neustart nur, wenn das Gerät **davor mindestens 27 Stunden** lief; er steht dann als „Neustart erkannt vor …“ an der
Abfrage. **Ab 1.0.22 ist ein Neustart kein Alarm mehr** (vorher 15 Minuten Warnung): kein gelber Zustand, keine Mail
oder SMS. Ob ein geplanter Neustart ausgeblieben ist, prüft weiter der Sensor „Neustart verpasst“. Dieselbe Regel gilt
für Proxmox, NetApp, XenServer und FRITZ!Box. Auch die Standard-Trap-Regeln für coldStart und warmStart schreiben den
Trap nur noch ins Trap-Protokoll; vorhandene, unveränderte Standardregeln stellt das Update um (Migration 0084), eigene
Regeln bleiben, wie sie sind.

![SNMP-Sensoren eines Switches](bilder/host-sensoren.webp)

Zugangsdaten liegen verschlüsselt in der Datenbank und sind an Gerät, Adresse und Port gebunden; ändert man die
Adresse, muss man sie neu eingeben (bei Profilen nicht, siehe unten).

## Zugangsprofile

**Einrichten → SNMP-Profile** (nur Admins): Version und Zugangsdaten einmal anlegen, an beliebig vielen Geräten nutzen.

![SNMP-Profile](bilder/snmp-profile.webp)

- Ein Profil gilt für seinen Mandanten und alle darunter. Admins eines Untermandanten sehen Profile der Eltern nicht
  (an ihrem Gerät steht dann „Profil eines übergeordneten Mandanten“).
- **Zugangsdaten wechseln:** Profil bearbeiten und die neuen Daten eingeben. Alle Geräte mit dem Profil übernehmen sie
  sofort, in einer Transaktion (auch der Trap-Dienst). Die Geräte selbst vorher umstellen, sonst antworten sie nicht mehr.
- **Gerät lösen:** im SNMP-Formular „Eigene Zugangsdaten“. **Profil löschen:** Die Geräte behalten ihre Kopie.
- Hinweis: Profile sind nicht an eine Adresse gebunden (sonst wären sie nicht wiederverwendbar). Ein Admin kann ein
  Profil an jedes Gerät innerhalb der Netzfreigabe hängen.

## Geräte aus CSV importieren

**Hosts → Importieren** (Admins und Operatoren), Datei wählen oder Text einfügen. Aus Excel als „CSV UTF-8“ speichern.

```text
name;adresse;gruppe;profil;vorlage
switch-og1;10.20.0.21;Hauptsitz/Keller;Switche Hauptsitz;
nas-archiv;10.20.0.30;Hauptsitz;;std-ping
```

- Kopfzeile Pflicht, nur `name` muss darin stehen; Trennzeichen `;` oder `,`; beliebig viele Zeilen, Datei bis 32 MiB.
- Hat Excel jede Zeile als **ein** Feld in Anführungszeichen gespeichert (passiert, wenn fertige CSV-Zeilen in
  Spalte A eingefügt wurden), erkennt der Import das und liest den Inhalt der Felder. Einfacher: Text direkt ins
  Feld „Text einfügen“ kopieren oder die Datei im Editor als UTF-8 speichern.
- `gruppe` als Pfad `Hauptsitz/Keller`; die Gruppen müssen schon bestehen.
- `profil`: Name eines SNMP-Profils (nur Admins). Dann fragt die Zentrale per SNMP auf Port 161 alle 60 s ab.
- `vorlage`: Name einer Sensor-Vorlage oder ID einer eingebauten (`std-ping`). Keine Agent-Vorlagen.
- **Vorlagensätze in `vorlage`:** auch der Name eines Satzes (`LANCOM GS-3510XP`) oder seine ID
  (`satz-lancom-gs3510xp`); eine Vorlage gleichen Namens geht vor. Hat der Mandant den Satz angepasst, gilt seine
  Fassung. Sensoren ohne Modellbindung legt der Import gleich an. Sensoren, die nur für bestimmte Modelle gelten (wie
  in den LANCOM- und HP-Sätzen), warten auf die erste erfolgreiche SNMP-Abfrage und entstehen dann nur, wenn
  Systembeschreibung oder sysObjectID zum Modell passen; sonst entfallen sie. Sensoren für den Agent überspringt der
  Import. Die Vorschau nennt je Zeile, wie viele Sensoren sofort entstehen und wie viele warten.
- **Prüfen** zeigt je Zeile OK oder den Fehler. **Übernehmen** geht erst, wenn alles fehlerfrei ist, und übernimmt
  alles oder nichts.
- **Namen, die es im Mandanten schon gibt (ab 1.0.16):** Die Vorschau fragt je Zeile in der Spalte „Vorhanden“ (oder
  für alle auf einmal): **Überspringen** (das Gerät bleibt, wie es ist), **Aktualisieren** (Adresse und Gruppe aus der
  Datei übernehmen; leere Felder lassen den Wert, Sensoren und Verlauf bleiben; Profil und Vorlage gelten nur für neue
  Geräte) oder **Löschen und neu anlegen** (das vorhandene Gerät wird mit Sensoren, SNMP-Abfrage und Agent gelöscht wie
  bei „Gerät löschen“). Ohne Auswahl ist die Zeile ein Fehler; ein zweiter Import legt also nie etwas doppelt an.
- **Wieder entfernen:** Nach dem Übernehmen steht jede Zeile mit ihrem Ergebnis da; neu angelegte Geräte lassen sich
  einzeln oder alle zusammen wieder entfernen (mit ihren Sensoren).

![Vorschau mit einem Fehler (Gruppe fehlt)](bilder/import-vorschau.webp)

## OIDs auslesen

Welche OIDs kennt ein Modell wirklich, etwa für Lüfter oder Temperaturen? **OIDs auslesen …** (ab 1.0.16, nur Admins)
steht im SNMP-Teil eines Geräts. Es liest einen Teilbaum, Standard `1.3.6.1.4.1` (private OIDs aller Hersteller), für
LANCOM `1.3.6.1.4.1.2356`, für die Standard-MIB `1.3.6.1.2.1`, und bietet ihn als Textdatei an, im Format von
`snmpwalk -On` mit Systembeschreibung und sysObjectID im Kopf.

- Nur lesend (GETNEXT/GETBULK), höchstens 20 000 Zeilen; bei mehr steht „Gekürzt“ in der Datei.
- Fragt die Zentrale das Gerät ab, liest sie sofort. Fragt ein **Sammler** ab, holt er den Auftrag beim nächsten
  Abgleich und liest mit seinen Zugangsdaten und Netzen (Agent ab 1.0.16; sonst meldet die Seite nach zehn Minuten, dass
  der Sammler den Auftrag nicht erledigt hat).
- Die Datei kann **vertrauliche Werte** des Geräts enthalten. Die Zentrale speichert sie nicht in der Datenbank; sie
  liegt eine Stunde im Speicher, nur für die Person, die ausgelesen hat. Das Auslesen steht im Audit-Log
  (`snmp.ausgelesen`).

**Ohne Zentrale:** `tools/oidsauslesen` macht dasselbe als eigenes Programm (z. B. für ein Modell, das noch nicht in
OpenWacht ist): `go build -o openwacht-oidsauslesen.exe ./tools/oidsauslesen`, starten, Adresse und Zugangsdaten
eingeben (Passwörter werden nicht angezeigt). Gelesen werden Systemdaten, ENTITY-MIB, ENTITY-SENSOR-MIB, PoE und alle
privaten OIDs; das Ergebnis steht in `oids_<adresse>_<datum>.txt`.

Aus der Datei baut man eigene Sensoren (Typ „SNMP eigene OID“, [Kapitel 7](07-sensoren-und-vorlagen.md)) oder einen
eigenen Vorlagensatz je Modell.

## Traps

Der Trap-Dienst (eigener Prozess, Port 162/udp) nimmt v1/v2c-Traps und -Informs sowie v3 (authPriv) an. Zuordnung über
die Absenderadresse der SNMP-Quelle; unbekannte Absender werden verworfen. **Trap-Regeln** (Hosts → Trap-Regeln, nur
Admins) setzen je Trap-OID einen Zustand, Entwarnung per Gegen-Trap, nach Zeit oder von Hand. Das Trap-Protokoll hält
30 Tage. Traps gehen nur bei eingeschalteter Abfrage und nicht über einen Sammler.

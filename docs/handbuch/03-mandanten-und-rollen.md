# 3. Mandanten und Rollen

## Mandantenbaum

Ganz oben steht der Hauptmandant (z. B. „Beispiel GmbH“), darunter Untermandanten (z. B. „Fertigung“, „Vertrieb“), die
wieder Untermandanten haben können. Eine Rolle gilt immer für einen Mandanten **und alles darunter**, nie für
Geschwister oder Eltern: Ein Admin der Fertigung verwaltet nur die Fertigung, der Hauptmandant sieht alles.

![Mandanten](bilder/mandanten.webp)

**Mandanten:** „Untermandant anlegen“ und „Umbenennen“. Links oben in der Seitenleiste wählt
man, welchen Mandanten man gerade ansieht; „mit Untermandanten“ blendet deren Geräte und Alarme mit ein.

Geräte eines Untermandanten können zusätzlich in einer Gruppe eines übergeordneten Mandanten stehen und von einem Gerät
eines übergeordneten Mandanten abhängen (nur nach oben, nie seitwärts). Rechte und Alarme bleiben beim
Untermandanten; wer nur ihn sieht, erfährt keine Namen von oben. Einzelheiten in
[Kapitel 4](04-hosts.md#zusätzlich-in-einer-gruppe-des-übergeordneten-mandanten).

## Rollen

| Rolle | darf |
| --- | --- |
| Leser | alles im eigenen Teilbaum ansehen |
| Operator | zusätzlich Geräte, Sensoren, Gruppen, Wartung pflegen, Alarme bestätigen, CSV-Import |
| Admin | zusätzlich Benutzer, Rollen, Alarmkanäle, SNMP-Profile, AD/SSO, API-Tokens, Untermandanten |
| Betreiber | Einstellungen der Installation (kein Mandantenrecht; sieht nur die Namen der Mandanten) |

Niemand kann Rechte vergeben, die er selbst nicht hat. Die Trennung prüft die Anwendung und zusätzlich die Datenbank
(Row-Level Security): Auch ein Fehler in der Anwendung zeigt keine fremden Daten.

![Benutzer](bilder/benutzer.webp)

**Benutzer und Zugänge → Benutzer:** „Benutzer anlegen“ (E-Mail, Name, Startpasswort), danach die Rolle je Mandant
setzen. Konten aus AD oder SSO entstehen von selbst beim ersten Anmelden ([Kapitel 10](10-ad-und-sso.md)).

Der Betreiber wird per Shell festgelegt (Eigentümer der Datenbank):

```bash
sudo -u svc_openwacht_db env OPENWACHT_DB_EIGENTUEMER="host=/run/postgresql user=openwacht_owner dbname=openwacht" \
  openwacht-zentrale betreiber -email erika.mustermann@beispiel.example
```

Er muss ein aktives Konto des Hauptmandanten mit Zwei-Faktor-Anmeldung sein. Vergabe und Entzug stehen im Audit.

## Wiederherstellungscodes und verlorenes Handy

Beim Einrichten der Zwei-Faktor-Anmeldung zeigt OpenWacht zehn Wiederherstellungscodes (Form `xxxxx-xxxxx`). Sie
erscheinen nur einmal; getrennt vom Handy aufbewahren (ausgedruckt oder im Passwort-Manager). Fehlt das Handy, bei der
Anmeldung „Gerät verloren? Wiederherstellungscode verwenden“ wählen. Jeder Code gilt einmal. Neue Codes (die alten
verfallen) gibt es unter **Mein Profil → Sicherheit → Wiederherstellungscodes** mit einem Code aus der App. Gespeichert
sind nur HMAC-Werte; wer die Datenbank liest, kann die Codes nicht ausprobieren.

Ohne App und ohne Code setzt der Betreiber die Zwei-Faktor-Anmeldung auf der Zentrale zurück (vorher die Identität der
Person prüfen). Alle Sitzungen des Kontos enden, bei der nächsten Anmeldung richtet es die App neu ein:

```bash
sudo -u svc_openwacht_db env OPENWACHT_DB_EIGENTUEMER="host=/run/postgresql user=openwacht_owner dbname=openwacht" \
  openwacht-zentrale zweifaktor-zuruecksetzen -email erika.mustermann@beispiel.example
```

In der Oberfläche kann niemand die Zwei-Faktor-Anmeldung eines anderen zurücksetzen: Wer ein Admin-Konto übernimmt,
soll damit nicht fremde Konten übernehmen können.

## Untermandanten beantragen

Neue Mandanten legen nur Admins des Hauptmandanten an. Admins eines Untermandanten **beantragen** einen neuen Mandanten
in ihrem Teil des Baums: Verwaltung → Mandanten → Mandant wählen → „Untermandant beantragen“, Name und eine kurze
Begründung. Der Antrag erscheint unter dem Mandanten in der Liste „Anträge auf Untermandanten“.

- Sehen dürfen ihn die Admins des Mandanten, unter dem er entstehen soll, und alle darüber; Geschwister und
  Untermandanten nicht.
- Admins des Hauptmandanten sehen alle offenen Anträge, geben frei (der Mandant wird sofort angelegt) oder lehnen ab,
  jeweils mit optionaler Notiz.
- Antrag, Freigabe und Ablehnung stehen im Audit-Log (`mandant.beantragt`, `mandant.antrag_freigegeben`,
  `mandant.antrag_abgelehnt`). Höchstens 20 offene Anträge je Mandant.

## Passkeys

Ein Passkey (Sicherheitsschlüssel, Windows Hello, Touch ID, Handy) ersetzt bei der Anmeldung den sechsstelligen Code.
Einrichten: Seitenleiste → „Passkeys“ → Name eingeben, Code aus der App, „Passkey hinzufügen“, dann bestätigt der Browser
bzw. das Gerät. Bei der nächsten Anmeldung erscheint nach dem Passwort „Mit Passkey anmelden“.

- Passkeys gibt es nur **zusätzlich** zur Authenticator-App. Die App bestätigt weiter heikle Änderungen und ist der Weg,
  wenn der Passkey fehlt. Wird die App zurückgesetzt (`zweifaktor-zuruecksetzen`), verfallen auch alle Passkeys.
- Voraussetzung: Die Oberfläche läuft unter einem **DNS-Namen** mit HTTPS (z. B. `openwacht.example.com`). Unter einer
  IP-Adresse erlauben Browser keine Passkeys.
- Höchstens zehn je Konto. Die Zentrale speichert nur öffentliche Schlüssel; Anmeldungen und Änderungen stehen im
  Audit-Log (`anmeldung.passkey`, `passkey.angelegt`, `passkey.geloescht`). Ein Zähler, der rückwärts läuft (Hinweis auf
  einen kopierten Schlüssel), lehnt die Anmeldung ab.

## Rezertifizierung

Admins eines Mandanten laden unter Verwaltung → Mandanten → „Rezertifizierung (PDF)“ bzw. „(CSV)“ eine Liste: je Rolle im
Mandanten und darunter das Konto, Herkunft (lokal, AD, SSO, API-Token), Heimatmandant, App und Passkeys, Sperre und
**letzte Anmeldung**. Konten, die seit über 90 Tagen nicht angemeldet waren, sind im PDF gelb markiert. Die CSV
(Semikolon, UTF-8) lässt sich in Excel öffnen; Zellen, die wie eine Formel beginnen, stehen mit vorangestelltem `'`.
Jeder Abruf steht im Audit-Log.

## Konten mit Rollen in anderen Mandanten

Ein Konto kann Rollen auf Mandanten außerhalb seines Heimatmandanten haben (z. B. Konto im Lager, zusätzlich
Operator in der IT). Passwort setzen, sperren, entsperren und umbenennen darf ein Admin dann nur, wenn er **alle**
Mandanten verwaltet, auf denen das Konto Rollen hat; sonst meldet OpenWacht „Dieses Konto hat Rollen auf Mandanten, die
du nicht verwaltest“. Im Beispiel kann das nur ein Admin der IT. So kann sich ein Admin eines Untermandanten nicht über
den Passwort-Reset fremde Rechte verschaffen. Setzt ein Admin das Passwort, enden alle Sitzungen des Kontos und eine
begonnene, noch nicht bestätigte Einrichtung der Zwei-Faktor-Anmeldung wird verworfen.

## Konten sperren und löschen

**Sperren** (Benutzer und Zugänge → Benutzer → „Deaktivieren“) beendet die Anmeldung sofort; Rollen und Einstellungen
bleiben, „Aktivieren“ holt das Konto zurück.

**Löschen (ab 1.0.6):** Ein gesperrtes Konto löscht OpenWacht **90 Tage nach dem Sperren** von selbst; die Liste zeigt
das Datum („wird am … gelöscht“). Vorher geht es von Hand mit „Löschen …“ in der Zeile des gesperrten Kontos, durch einen
Admin, der das Konto ganz verwaltet. Nicht gelöscht werden das eigene Konto und Betreiber (erst das Kennzeichen auf der
Zentrale entziehen).

Mit dem Konto gehen Rollen, Sitzungen, Passkeys, Wiederherstellungscodes, API-Tokens und persönliche Einstellungen weg.
Bestätigte Alarme behalten den Namen als Text, Wartungen und Anträge verlieren nur den Verweis. Das **Audit-Log bleibt
unverändert** (`benutzer.geloescht` mit Quelle „hand“ bzw. „frist“): Es ist eine Hash-Kette und fällt erst mit seiner
Aufbewahrungsfrist weg (Einstellungen → Installation, ab Werk unbegrenzt). Konten aus dem AD legt der Abgleich bei der nächsten Anmeldung neu
an, wenn sie dort noch aktiv sind; Rollen aus AD-Gruppen kommen dann wieder, von Hand vergebene nicht.

## Fehlversuche und Sperre

Nach fünf falschen Passwörtern oder Codes sperrt OpenWacht die **Quelle** (IPv4-Adresse bzw. IPv6-Netz /64) für dieses
Konto: erst 1 Minute, dann 2, 4, 8 … höchstens 60 Minuten. Das Konto selbst bleibt nutzbar: Von anderen Rechnern geht
die Anmeldung weiter, laufende Sitzungen bleiben bestehen. Damit kann niemand, der die Anmeldeseite erreicht, Admins
aussperren. Von Quellen, von denen sich das Konto in den letzten 90 Tagen nicht angemeldet hat, wartet die Zentrale nach
fünf Fehlversuchen vor jeder Prüfung (1, 2, 4 … höchstens 15 Sekunden), damit verteilte Angriffe langsam bleiben.
Fehlversuche bei der Bestätigung heikler Änderungen zählen mit. Die Meldung bleibt immer dieselbe („Anmeldung
fehlgeschlagen“), auch bei einer Sperre.

**Zweiter Faktor (ab 1.0.6):** Zusätzlich zählt die Zentrale falsche Codes (App oder Wiederherstellungscode) für das
**ganze Konto**: Nach zehn falschen Codes binnen 15 Minuten, egal von welchen Rechnern, ist die Anmeldung mit Code für
15 Minuten gesperrt. Passkeys gehen weiter. Wer so viele Codes ausprobiert, kennt das Passwort schon; die Sperre bremst
ihn, kann das Konto aber auch kurz blockieren. `entsperren` hebt sie auf.

**Meldungen per Mail (ab 1.0.6):** Ist der Mailversand eingerichtet, schreibt OpenWacht dem Konto bei

- einer Anmeldung von einem Rechner bzw. Netz, von dem es sich in den letzten 90 Tagen nicht angemeldet hat (nicht bei
  der allerersten Anmeldung),
- einer Sperre nach Fehlversuchen, der Sperre des zweiten Faktors und wenn auf der Zentrale die Zwei-Faktor-Anmeldung
  zurückgesetzt oder das Passwort gesetzt wurde.

Die Meldungen außer „neuer Rechner“ gehen zusätzlich an den Betreiber. Je Konto und Art kommt höchstens eine Mail je
Stunde. Die Mail nennt Konto und Zeit, aber keine Adresse: Die Zentrale speichert Quellen nur als HMAC.

Gespeichert ist die Quelle nur als HMAC (die Zentrale kann vergleichen, aber keine Adresse auslesen); Einträge
verfallen nach 90 Tagen ohne Aktivität. Sperre vorzeitig aufheben (als Eigentümer der Datenbank, mit Audit-Eintrag):

```bash
sudo -u svc_openwacht_db env OPENWACHT_DB_EIGENTUEMER="host=/run/postgresql user=openwacht_owner dbname=openwacht" \
  openwacht-zentrale entsperren -email erika.mustermann@beispiel.example
```

**Passwort vergessen (ab 1.0.6):** Ein lokales Konto bekommt in der Oberfläche ein neues Passwort von einem Admin, der es
verwaltet (Benutzer und Zugänge → Benutzer → in der Zeile des Kontos „Passwort neu setzen“). Gibt es keinen solchen
Admin mehr, etwa weil das einzige Admin-Passwort verloren ist, setzt der Eigentümer der Datenbank es auf der Zentrale neu
(am Terminal verdeckt, zweimal):

```bash
sudo -u svc_openwacht_db env OPENWACHT_DB_EIGENTUEMER="host=/run/postgresql user=openwacht_owner dbname=openwacht" \
  openwacht-zentrale passwort-setzen -email erika.mustermann@beispiel.example
```

Alle Sitzungen des Kontos enden, Sperren nach Fehlversuchen sind aufgehoben, die Zwei-Faktor-Anmeldung bleibt (fehlt auch
das Handy: zusätzlich `zweifaktor-zuruecksetzen`). Im Audit-Log steht `passwort.gesetzt` mit Quelle `shell`. Für Konten
aus dem AD oder per SSO lehnt der Befehl ab: Deren Passwort ändert man dort.

Hinter einem Reverse Proxy zählt die Adresse aus `X-Forwarded-For` nur, wenn der Proxy mit `-proxy` als
vertrauenswürdig eingetragen ist; sonst teilen sich alle Benutzer die Adresse des Proxys und damit auch dessen Sperre.

## Mein Profil

![Mein Profil](bilder/profil.webp)

Oben rechts (Name mit Anfangsbuchstaben) und unten in der Seitenleiste öffnet jeder **Mein Profil**. Dort steht alles,
was nur dich betrifft:

- **Person:** Anzeigename (nur bei lokalen Konten; bei AD und SSO kommt er aus dem Verzeichnis), Funktion, Abteilung,
  Telefon. Diese drei sehen alle, die dich in OpenWacht sehen, etwa Admins unter *Benutzer und Zugänge*, damit man dich
  bei einem Alarm erreicht. Bei Anmeldung über AD füllt OpenWacht leere Felder aus dem Verzeichnis (`telephoneNumber`,
  `mobile`, `title`, `department`); was du einträgst, überschreibt das AD nicht.
- **Erreichbarkeit für Alarme:** Mobilnummer für SMS-Kanäle (privat, siehe [Kapitel 8](08-alarme-und-wartung.md#sms-über-ein-brevisone-gateway))
  und ob du Alarm-Mails bekommst.
- **Meine Alarm-Mails:** eins von fünf Layouts mit Vorschau, oder die Vorgabe deines Mandanten, dazu die Zeitzone der
  Uhrzeiten in den Mails (siehe [Kapitel 8](08-alarme-und-wartung.md#layout-der-alarm-mails)).
- **Oberfläche:** Darstellung (wie System, hell, dunkel) sowie Hinweise am Rand und Ton.
- **Sicherheit:** Wiederherstellungscodes und Passkeys (mit Zwei-Faktor-Anmeldung).

Im Audit steht nur, *welche* Felder sich geändert haben, nie die Werte.

## Erscheinungsbild

Verwaltung › Erscheinungsbild: Admins eines Mandanten passen dessen Erscheinungsbild an, der Betreiber zusätzlich die
Vorgabe der Installation (Auswahl oben auf der Seite). Einstellbar sind Name, Logo hell und dunkel (SVG oder PNG),
Markenfarbe, Leiste, Schrift (auch eine eigene als WOFF2), Herkunftssiegel, Favicon, Bild und Hinweis der
Anmeldeseite, Text der Fußzeile (unten in der Leiste) sowie Name und Knopffarbe in Mails: Alarm-Mails und Test-Mails
eines Kanals kommen dann mit diesem Namen als Absender, der Link „In OpenWacht öffnen“ in der Knopffarbe. Im
**Feinschliff** lässt sich jeder Wert einzeln setzen (jede Farbe für hell und dunkel, Schriftgrößen, Abstände,
Rundungen).

![Erscheinungsbild der Installation](bilder/erscheinungsbild.webp)

Die gewählte Markenfarbe gilt genau so, hell wie dunkel: für Knöpfe, den aktiven Eintrag der Leiste und Akzente (ab
1.0.21). Die Zentrale rechnet daraus nur die Schrift auf der Marke (weiß oder dunkel, was besser lesbar ist) und einen
lesbaren Ton für Verweise und aktive Reiter. Sie misst alle Kontraste (WCAG AA) und die Nähe zu den Zustandsfarben;
was darunter liegt, steht als „Hinweis zur Lesbarkeit“ mit Messwert auf der Seite, etwa „Kontrast 1,3:1, empfohlen
3:1“ oder „ähnlich wie Zustand Kritisch“, und sperrt nichts. Nur Zustandsfarben aus dem Feinschliff, die unlesbar
oder verwechselbar würden, lehnt sie ab. Zustände bleiben immer auch an ihrer Form erkennbar, der Fokusring ändert sich
nicht. Freies CSS gibt es nicht. Untermandanten erben, leere Felder heißen „wie darüber“. Jede Änderung
steht im Audit-Log, die letzten zehn Fassungen lassen sich zurückholen; Export und Import als `erscheinungsbild.json`
mit Prüfsumme (dieselbe Datei passt in jedes Programm der Familie, etwa aus OpenPforte).

Die Vorgabe der Installation gilt für alle Mandanten und die Anmeldeseite; der Betreiber kann einzelne Felder für
Mandanten sperren. Speichern, Einspielen, Zurückholen und Zurücksetzen dieser Vorgabe verlangen den Code aus der
Authenticator-App. Vor der Anmeldung zeigt OpenWacht nur die Vorgabe der Installation, nie die eines Mandanten. Die
Links auf Lizenz (AGPL) und Quellcode auf der Anmeldeseite bleiben immer.

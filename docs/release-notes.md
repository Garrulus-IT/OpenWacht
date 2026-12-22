# OpenWacht release notes

English translation of [`release-notizen.md`](release-notizen.md). The interface is German; interface terms are given
in German with a translation in brackets. Links point to the [English handbook](handbook/README.md).

## Unreleased

- **Verbund (connections without typing).** Under Einstellungen → Benutzer und Zugänge → Verbund (Settings → Users and
  access → Connections) requests from OpenPforte can be confirmed (read devices and state) and own requests made (send
  alerts as tickets). The key is only created after confirmation with a fresh code and is transferred encrypted. New
  command `openwacht verbund`, migration 0091 ([chapter 19](handbook/19-anbindungen.md#verbund-connecting-without-typing)).
- **Connections: suggestions from an installer.** The company directory (LDAPS or OpenID Connect) and a menu with the other
  programs arrive as suggestions and only need confirming. Migration 0092.
- **Instructions on a sensor.** An address that says what to do in case of an alert; visible on the alert and in the alert mail,
  also on templates and template sets. Migration 0093 ([chapter 7](handbook/07-sensoren-und-vorlagen.md)).
- **Serial number and MAC addresses.** Agent and SNMP polling read them and `GET /api/v1/geraete` returns them so that an inventory
  can recognise a device. Update the server first, then the agents
  ([chapter 4](handbook/04-hosts.md#serial-number-and-mac-addresses)).
- **Commands inside the container.** `openwacht einrichtungslink` and the other commands now find the database themselves
  inside the container.
- **SNMPv3: missing rights on the device explained.** Instead of “Gerät meldet Fehler AuthorizationError” the message now
  says that sign-in works and that the group or access right is missing on the device; the device no longer counts as
  down (warning instead of critical). Devices whose read view only releases the vendor's branch can now be monitored
  ([chapter 6](handbook/06-snmp.md#snmp-on-a-device)).
- **My profile.** At the top right and at the bottom of the sidebar: name, job title, department, phone, mobile number
  for SMS, alert mails on/off, layout and time zone of alert mails, appearance, notices and sound, recovery codes and
  passkeys in one place. Job title, department and phone appear in the user list; the mobile number stays private. With
  AD sign-in, OpenWacht fills empty fields from the directory. Migration 0089
  ([chapter 3](handbook/03-mandanten-und-rollen.md#my-profile)).
- **Five layouts for alert mails:** standard, compact, large state, table, text only; default per tenant, choice per user,
  with preview ([chapter 8](handbook/08-alarme-und-wartung.md#layout-of-alert-mails)).
- **Reminder and summary mail per channel** instead of a fixed 12 hours and 10 events. Migration 0090.
- **Clearer:** settings with a search box and jump links; device actions at the top instead of below the graphs; under
  Alerts → Active, sensors with an active alert are no longer listed twice; the bottom of the sidebar is tidied up.

- **Acknowledge several alerts at once.** Under Alarme → Aktiv (Alerts → Active) alerts can be selected with checkboxes,
  all of them or all of one device, and acknowledged together with one comment. In addition “… Alarme bestätigen”
  (acknowledge alerts) on the device and under Hosts → Mehrere bearbeiten (edit several) for all marked devices. Each
  alert is recorded separately in the audit log; alerts that are no longer open or for which the right is missing are
  skipped and counted. New call `POST /api/v1/alarme/bestaetigen`; alerts name their device (`geraet_id`, `geraet`)
  ([chapter 8](handbook/08-alarme-und-wartung.md#acknowledging-several-alerts-at-once)).
- **Selection for sensors and maintenance as well.** Checks and own sensors of a device can be marked and together
  checked now, paused, resumed or deleted; running maintenances ended together.
- **Checkbox next to its text.** In the form “Bereitschaft und Eskalation” (on-call and escalation) and elsewhere the
  checkbox stood above its text.
- **Agent: `-hostname` sticks.** A name of its own chosen with `registrieren -hostname` only applied until the first
  report; afterwards the agent list showed the system's name. Now it stays as long as it differs from the system's name.
- **API token and dashboard layout.** An API token can only read the layout, not change or reset it (until now a reader
  token could reset it).
- **Management controllers.** For iDRAC (recognised by the sysObjectID) and devices describing themselves as iLO,
  XClarity or BMC, the interface table is collapsed; they do not count as a switch.
- **Layer plan and host list.** Lines between tenants no longer run through texts; in the narrow host list the second
  line has room for two lines and the full text in the tooltip.

## 1.0.22

- **Alert channel: level and devices.** Per channel you can set that it reports only critical problems and only for
  selected groups (with subgroups) and devices, e.g. SMS only for the core switches. Escalations to such a channel
  follow the selection; a selection that became empty reports nothing rather than everything. New button “Stufe und
  Geräte” (level and devices) on the channel, audit `alarmkanal.auswahl`
  ([chapter 8](handbook/08-alarme-und-wartung.md#alert-channels), migration 0083).
- **Scanning a network.** Under Hosts, admins enter a range (at most /16, only within the allowed networks); the central
  server pings every address and asks for name and type with an SNMP credential profile. New devices can be created
  with one click, with an SNMP source or a ping sensor; known addresses do not appear. Results only in memory, audit
  `netz.durchsucht` ([chapter 4](handbook/04-hosts.md#scanning-a-network), migration 0087).
- **The address belongs to the device.** Device and source used to have separate addresses. Now the source writes its
  address into the device, and a new address on the device moves the source and sensors with the same address along
  (credentials are re-encrypted; for devices with a source only by admins). The update aligns existing devices with the
  address of their source (migration 0085).
- **Restart without an alert.** A detected restart no longer raises a warning or a message; it is still shown as
  “Neustart erkannt vor …” (restart detected … ago) at the source. The default trap rules for coldStart/warmStart only
  write to the trap log; the update switches unchanged existing rules (migration 0084).
- **One failure, one message.** If a device is unreachable (ping critical, agent or source silent), its other sensors
  no longer report anything of their own. Previously, for example, the ports of a failed server arrived as a second
  mail a few minutes after ping and reachability (migration 0088).
- **Deleting a device without waiting.** A device with a large history is gone at once; the history is then deleted in
  the background in batches. Previously deletion ran in the same request and, with a lot of history, aborted with “Die
  Zentrale ist nicht erreichbar” (central server not reachable). The same applies to sensors, agents and sources; plus
  indexes for the alert log (migration 0086).
- **Faster with many devices.** The large lists (devices, sensors, checks, sources, alerts, dashboard) are sent
  gzip-compressed, with 250 devices and 2400 sensors about 260 KB instead of 4.8 MB per refresh of the Hosts page. The
  Hosts page assigns sensors and sources once per device instead of searching all lists for every device. Performance
  probe `go test -tags leistung -run TestLeistung ./internal/zentrale`.
- **Go 1.27.5.** Fixes six vulnerabilities in the standard library (including `net/http`, `encoding/json`) that
  `govulncheck` reports for 1.27.4.
- **SMS via brevis.one checked against a real gateway** (test SMS, message for a missing API right); the handbook names
  the gateway’s queue when an accepted SMS does not arrive.

## 1.0.21

Versions 1.0.15 to 1.0.20 were never published as a release; their changes are listed here with the number in brackets.
Entries without a number are new in 1.0.21.

- **Handbook: acceptance status.** Chapter 19 states per integration, for Windows, systemd, Docker and the template
  sets what has been verified on a real system, what only against a mock in the tests and what is not verified.
- **Appearance: the chosen colour applies.** The brand colour now appears exactly as chosen on buttons, the active
  sidebar entry and accents, light and dark; previously it was made lighter or darker for contrast or replaced by grey
  when close to a state colour. Contrast and closeness to states are shown as a note with the measured value and no
  longer block saving; links get a legible tone of the colour. State colours from fine-tuning are still checked, the
  focus ring stays fixed. New version of the `erscheinungsbild` module.
- **“Erscheinungsbild” (appearance) page tidied.** Every field forms one block with label, input and “Für Mandanten
  sperren” (lock for tenants) in a calm grid with sections; one column on phones.
- **“Sensoren” (sensors) tab on phones.** The row per origin (set, count, “Kennfarbe für alle …”, “Von diesem Gerät
  entfernen”) did not wrap; at 390 px the page was about 570 px wide. Each origin is now a block with selection and
  button at full width, at least 44 px high; long names wrap.
- **Wall display “Lageplan” (floor plan) no longer cuts anything off.** A room with many devices did not show all of
  them at 1920 × 1080; the last one was missing without notice, and a narrow room shortened its name. Every room now
  gets space according to its content, conspicuous devices come first, and if there is not enough space the room ends
  with “+ n weitere” (n more) in the shape and colour of the worst hidden state. Names of narrow rooms get smaller
  instead of being cut off.
- **Collector: long names with a space at the cut.** A text from a device longer than 200 characters that was cut right
  after a space kept that space at its end. When an agent queried such a device as a collector, the central server
  rejected the whole result ("kein bereinigter Text"). Shortened texts now never end with a space (central server and
  agent; found by the fuzz target `FuzzPollAntworten`).
- **SNMPv3 with MD5 and DES (1.0.20).** For devices that support nothing else (e.g. some access points), MD5 as
  authentication and DES as encryption now work, still authPriv only (web, desktop app, profiles, traps; migration
  0082). Selection, device and profile list mark them as “schwach” (weak). 3DES is still rejected. An agent polling as a
  collector needs 1.0.20 for this ([chapter 6](handbook/06-snmp.md#snmp-on-a-device)).
- **Tables in the wrong order (1.0.20).** Some devices return tables out of OID order, e.g. TP-Link Omada for LLDP and
  ARP. Previously reading the table stopped, the topology stayed empty and “OIDs auslesen” (read OIDs) ended there. The
  central server, collectors and the tool now follow the device's order (like `snmpwalk -Cc`); only an OID returned
  twice counts as a loop.
- **Omada sets (1.0.20).** One set each for SX3016F, SG3428XPP-M2 and SG3210XHP-M2 (CPU, memory, for PoE models
  power, reserve and highest port), for Omada access points (uplink eth0, its speed, web interface) and for the Omada
  controller OC300/OC400 (device management port 29814, web interface, certificate). The set “TP-Link JetStream/Omada”
  gains the PoE reserve. sysObjectID and the access point values were measured on devices, the private TP-Link values
  were not.
- **Four new template sets (1.0.20).** “LANCOM VDSL-Router (1803VA, 1926VAG, 1936VAG)” with line in sync and data
  rate (Status/VDSL and Status/xDSL), “LANCOM Mobilfunk-Router (4G/5G)” (cellular routers) with signal, RSRP, network
  and modem temperature, “LANCOM Unified Firewall (LCOS FX)” with web interface and certificate (e.g. UF-760) and
  “pfSense / OPNsense” with packet filter and state table (BEGEMOT-PF-MIB via bsnmpd). OIDs from the MIBs, not
  measured on any device.
- **TP-Link set for switches only (1.0.20).** “TP-Link JetStream/Omada” now applies only to sysObjectID
  `1.3.6.1.4.1.11863.5.x`. Omada access points (`11863.3.x`) used to get it too but provide none of its values.
- **Devices of sub-tenants at the parent tenant (1.0.19).** A device of a sub-tenant can additionally sit in one group
  per parent tenant (edit device › “Zusätzlich in Gruppe von …” (additionally in group of …), web and desktop app,
  migration 0081). Views from the parent tenant show it in that group, views of the sub-tenant in its own; it always
  appears only once in the tree (Hosts, wall display, desktop app). Tenant, rights and alerts stay with the sub-tenant;
  the sub-tenant does not see the group above. Audit `geraet.gruppe_oben`, API `PUT /api/v1/geraete/{id}/gruppe-oben`
  ([chapter 4](handbook/04-hosts.md#additionally-in-a-group-of-the-parent-tenant)).
- **“hängt ab von” (depends on) across the tenant boundary (1.0.19).** A device may depend on a device of a parent
  tenant, not the other way round and not sideways (database and application check this). If the uplink above fails,
  the alerts below rest as before. Whoever only sees the sub-tenant reads “wegen eines Geräts des übergeordneten
  Mandanten” (because of a device of the parent tenant) without a name, also in the notice “Alarme unterdrückt” (alerts
  suppressed), and cannot change this dependency ([chapter 4](handbook/04-hosts.md#dependencies)).

- **Appearance per tenant and for the installation (1.0.18).** New page Verwaltung › Erscheinungsbild (Administration ›
  Appearance) from the shared module of the family (as in OpenPforte): name, logo, brand colour, sidebar, font, seals,
  favicon, image and note on the login page, footer, name and button colour of alarm mails, fine-tuning of every value.
  The central server checks all contrasts, sub-tenants inherit, ten versions to restore, export and import as
  `erscheinungsbild.json` (migration 0080). Only the operator changes the installation default, with a code from the
  authenticator app ([chapter 3](handbook/03-mandanten-und-rollen.md#appearance)).
- **Docker on its own (1.0.18).** New container image without an operating system, built by `tools/build` without a
  Dockerfile or base image (`openwacht-zentrale_<version>_<arch>.oci.tar`, reproducible, with the downloads).
  `deploy/docker/compose.yaml` starts the central server, the trap service and its own PostgreSQL: the database
  container generates passwords and master key itself (volume `geheim`, no `.env` with passwords any more), the database
  is not reachable from outside, both program containers run read-only without root and without capabilities. SNMP
  traps now work with Docker too (port 162/udp, own container with its own account and only the trap key). Backup in the
  database container on a schedule set in the browser, “Jetzt sichern” (back up now) and before every update on its own
  (migration 0079), restore by script, offline package with Docker for Debian 13. Moving from the old compose file:
  `deploy/docker/LIESMICH.md` ([chapter 1](handbook/01-installation.md#docker)).
- **Operating mode and own root certificates in the browser (1.0.18).** Under Einstellungen › Installation (Settings ›
  Installation) operation behind a reverse proxy can be set (migration 0078; start options take precedence; restarts on
  its own), with the emergency exit `openwacht-zentrale betriebsart-zuruecksetzen`. Root certificates from your own PKI
  apply to outgoing connections (ntfy, webhook, mail, company login, directory, website sensors, syslog) without a
  restart ([chapter 2](handbook/02-erste-einrichtung.md#settings), [chapter 17](handbook/17-haertung.md#3-operation-behind-a-reverse-proxy)).
- **Certificate for IP addresses also for curl and OpenSSL (1.0.18).** With an own root, installations with only an IP
  address had that address in the CN of the server certificate; OpenSSL rejected it against the root's name
  constraints (browsers did not). The server certificate now only has DNS names in the CN; the central server renews an
  older one on start, the root stays.
- **70 template sets by manufacturer, sets ordered by manufacturer (1.0.17).** New SNMP sets for UPS (standard MIB, APC, Eaton,
  CyberPower), NAS (Synology, QNAP, TrueNAS), server controllers (Dell iDRAC, HPE iLO, Fujitsu iRMC, Lenovo XCC, Huawei
  iBMC, Cisco CIMC, Supermicro), VMware ESXi, Linux, Windows, printers, firewalls (Fortinet, Palo Alto, Check Point,
  Sophos, SonicWall, Zyxel), switches and routers (Cisco, Juniper, Aruba CX, HPE Comware, Dell, Netgear, Ubiquiti,
  MikroTik, D-Link, TP-Link, Huawei, Allied Telesis, Ruckus, Extreme, LANCOM routers), WLAN controllers, Meinberg,
  innovaphone, Axis, F5 and Kemp, plus data centre: Rittal CMC III, NetBotz, AKCP, HW group, Geist, power distribution
  units (APC, Eaton, Raritan, Schleifenbauer, Vertiv), Liebert cooling, Cisco ASA and Nexus, Arista, Hirschmann,
  Stormshield, Barracuda, Dell EqualLogic, Hikvision recorders, Ruckus controllers and Peplink. The OIDs were resolved and checked from the manufacturers' MIBs at build time, not
  measured on any device; manufacturer sets apply only to that manufacturer's devices. Web interface and desktop app
  order all built-in sets by manufacturer ([chapter 7](handbook/07-sensoren-und-vorlagen.md#sets-by-manufacturer)).
- **Agent setup removes remains itself (1.0.17).** If only the service is still registered, but neither package nor program
  file is there (interrupted installation), setup offers “Reste entfernen” (remove remains) and then sets up again.
  Before, it stopped and suggested a command that does not run without the program file
  ([chapter 5](handbook/05-agent.md)).
- **Template sets in the device import (1.0.17).** The column `vorlage` also accepts a template set, for example
  `LANCOM GS-3510XP`. Sensors without a model binding are created at once; sensors for certain models wait for the
  first successful SNMP query and are then created only if the model matches (migration 0077,
  [chapter 6](handbook/06-snmp.md#importing-devices-from-csv)).
- **Agent can be set up on domain controllers (1.0.17).** Setup stopped there because Windows does not add the service account
  to the group “Performance Monitor Users” (“The parameter is incorrect”). This is now a note in the output; the agent
  is set up and registered. Performance counters may report “kein Zugriff” (no access) on domain controllers
  ([chapter 5](handbook/05-agent.md)).
- **Agent setup names the right reason (1.0.17).** If setup failed for a reason other than network or certificate, it always
  said “The central server rejected the token”. It now says so only when the central server really rejected the
  token; otherwise setup points to the last line of the log.
- **MSI: error messages instead of error 2814 (1.0.17).** When Windows Installer wanted to show a message in the error dialog,
  “unexpected error … 2814” appeared instead, because the tab order named buttons that Windows Installer hides per
  message. The error dialog is now built as in the SDK (not yet checked on real Windows).
- **Adjust built-in templates and template sets (1.0.17).** “Bearbeiten” (edit) is now also available on built-in templates
  and sets and adjusts the item for the selected tenant, without a copy under another name. When applying, the
  devices of this tenant get the adjusted version, also through device import, desktop app and API with the built-in
  ID; other tenants keep the delivery state. “Zurücksetzen” (reset) restores it. When editing sets, the desktop app
  now also keeps the model binding of the entries (migration 0076,
  [chapter 7](handbook/07-sensoren-und-vorlagen.md#adjusting-built-in-templates-and-sets)).
- **No port picture on servers any more (1.0.17).** Windows and Linux hosts that report eight or more Ethernet interfaces via
  SNMP (Windows also counts filters and miniports) were treated as a switch: the device showed a port picture, the
  layer plan placed it as a switch, the network map said “Ports”. OpenWacht now recognises hosts by sysObjectID and
  system description; the table of interfaces stays.
- **Applying a template closes by itself (1.0.17).** When “Anwenden” (apply) of a template or template set has created
  everything, the form closes; the message gives the number of sensors. Only if devices or sensors were skipped does
  it stay open with the reasons. Clicking “Anwenden” on another set replaces a result that is still open instead of
  leaving it.
- **Topology as a layer plan (1.0.17).** The topology shows the network in fixed columns Internet → core → distribution →
  access → end devices, one band per tenant; quiet switches collapse into one row. At the top there is one line per
  cause; a cause is a failed device that others rest behind, or a watched port that is down where a device was last
  seen via LLDP (the central server remembers vanished neighbours per port for up to 30 days). The side panel states
  the reason in one sentence and shows the front panel, the path to the internet with the break and the devices behind
  it. A device's layer follows from "hängt ab von" (depends on) and LLDP or is fixed in the new field "Ebene" (migration
  0074). The network picture and the trees remain as a second view ([chapter 4](handbook/04-hosts.md#topology)).
- **Desktop app: wall display view (1.0.17).** Under Wandanzeigen the button "Ansicht" chooses sunburst, floor plan, poster,
  focus or relief and switches "Meldungen zeigen" (show messages) on or off, as in the web interface.
- **Agent list as CSV (1.0.17).** Under Agents › Updates, “Agent-Liste als CSV” downloads computer, tenant, operating system,
  version, address, last reported and blocked as a file; for scripts `GET /api/v1/agents/csv`
  ([chapter 12](handbook/12-agent-updates.md#agent-list-as-csv)).
- **Wall display: view per display (1.0.17).** Besides the sunburst chart there are **Lageplan** (floor plan: every group a
  room, every device in a fixed place), **Plakat** (poster: groups one below the other, the type grows with the
  severity), **Fokus** (focus: the most important message fills the wall) and **Relief** (every group a spot on a
  plane, problems pile up contour lines; migration 0075). Admins choose per display under
  Einrichten → Wandanzeigen → “Ansicht”; existing displays keep the sunburst chart. Also new: **“Meldungen zeigen”**
  (show messages, off by default): only then does a display get the sensor and message of the conspicuous device;
  without the tick it still gets only device, state and, new, since when (migration 0073,
  [chapter 4](handbook/04-hosts.md#dashboard-and-wall-display)).
- **Desktop app: update via the central server, clipboard, CSV (1.0.16).** The app finds a newer setup on the central server and
  installs it after asking, only with signed checksums (`SHA256SUMS.sig`; for this the central server serves
  `SHA256SUMS` and `SHA256SUMS.sig` under downloads). Copied content does not end up in the clipboard history or the
  cloud. The app shows CSV files in Explorer instead of opening them with Excel (findings H1, H2, H5).
- **Hysteresis and flapping protection (1.0.16).** Sensors with thresholds get a hysteresis: they only become milder when the
  value has left the threshold by this distance. If a sensor changes its state four times or more within 30 minutes, it
  only becomes OK again after three good results in a row. The central server decides both, also for older agents
  (migration 0072).
- **History of measurements (1.0.16).** Sensors with a number as measurement (temperature, fans, PoE, performance counters, file
  age, JSON values …) have a graph with mean, minimum and maximum in their history, condensed to 5 minutes and 1 hour
  like the other histories; also for older agents (migration 0071).
- **Wall display readable from a distance (1.0.16).** The overview merges devices without problems per group into one dark
  field with their number; devices with problems stand alone, wide, with name and state shape. OK and maintenance are
  quiet, Warnung and Kritisch loud. Type and spacing grow with the screen, the sun uses the full height, the list
  “Aktuell” the rest (several columns, as many lines as fit). With very many problems, devices of a group merge so the
  display stays readable with several thousand devices. The view “Alle Namen” (all names) still shows every device
  ([chapter 4](handbook/04-hosts.md#dashboard-and-wall-display)).
- **Repeatable tests (B7) (1.0.16).** `go test -count=N` runs every repetition of the central server tests on a fresh test
  database; a database test counted audit entries absolutely.
- **Network map without horizontal scrolling (1.0.16).** The network map under Topologie adapts to the width: levels with many
  devices wrap into further rows, parts stand side by side until the line is full. Lines across a row run through a
  lane at the edge instead of across the cards. Zoom (− / + / 100 %, remembered in the browser) and full screen.
- **Fans and models (1.0.16).** Template sets know “only for models”: an entry is only created on devices whose system description
  or sysObjectID matches. New built-in sets per LANCOM model, each read from one device: GS-3510XP, GS-3628XUP, GS-3652XP (LCOS SX 4.30) and GS-4530XP (LCOS SX 5.20, LCOS-SX-GENERAL-MIB
  per unit of a stack: temperatures, fans, power supplies, plus firmware, PoE across both power units, LLDP); XS-6128QF
  assumed to be like the GS-4530XP, not read yet. New tick on the SNMP OID sensor “OID missing on the device: OK”: devices of the same model with
  one temperature sensor or fan less stay without alert, one set fits all (set in the LANCOM sets for LCOS SX 4 for
  temperature 3 and fan). SNMP OID sensors can check “below” thresholds only
  after the first start: models without fans report 0 and stay without alert; the fan in the set “LANCOM 3000” now does
  this (migration 0070). Fan sensors already created stay as they are.
- **Template set HP 5400zl (1.0.16).** For the 5406zl and 5412zl chassis (ProCurve, K.15) the same sensors as “Aruba 5400R”,
  with model filter; measured on a 5406zl. The OIDs of the sets “Aruba 2530” and “Aruba 5400R” are thus confirmed on devices (2530-48G-PoEP, 5406zl).
- **Remove a sensor on several devices (1.0.16).** In “Mehrere bearbeiten” delete a sensor by name on all marked devices,
  optionally only where it is critical right now.
- **Read OIDs (1.0.16).** Admins read a subtree in the SNMP part of a device and download it as a text file (like snmpwalk),
  directly from the central server or via the collector (agent from 1.0.16). None of it is stored.
- **Fixed (1.0.16):** the database rejected own template sets with “Fehlversuche bis zum Alarm” on an entry (“Ungültige
  Eingabe”).
- **No more quantity limits (1.0.16).** Devices, sensors, SNMP sensors per device, groups, templates and template sets (also
  sensors per set), trap rules, maintenance windows, alert channels and their recipients (mail and SMS), API tokens, SNMP
  profiles, watched interfaces, allowed networks, alert targets, widgets and pages of the start page are no longer
  counted. “Vorlage anwenden” and “Gruppe zuordnen” work for any number of devices at once. Mails to more than 100
  recipients go out in several deliveries. Technical limits remain (field lengths, depth of the group tree, protection
  against too many sign-in attempts and requests); migration 0069. Internal maximums in the queries for alerts,
  maintenance and traps are gone as well. From 1.0.16 an agent accepts any number of sensors, and as a collector any
  number of devices and custom OIDs per device; older agents still get at most 200 sensors, 500 devices and 32 custom
  OIDs per device (they reject more entirely), and the central server logs a warning.
- **CSV import: choice for existing names (1.0.16).** Instead of “Ein Gerät mit diesem Namen gibt es im Mandanten schon” the
  preview asks per line or for all: skip, update (address, group) or delete and recreate. After applying, newly created
  devices can be removed again one by one or all together. No limit of 500 lines any more (file up to 32 MiB).
- **Setup with its own window for agent and desktop app (1.0.15).** `openwacht-agent-setup_<version>_<arch>.exe` sets up the
  agent: central server and token with a connection test (does not use up the token), sensors, collector, installation
  with progress, and finally the state of the service. The token is passed to the agent through standard input and
  appears in no command line ([chapter 5](handbook/05-agent.md#setup-on-windows-recommended-from-1015)).
  `openwacht-desktop-setup_<version>_<arch>.exe` installs the desktop app for all users into
  `C:\Program Files\OpenWacht\Desktop`, with a Start menu entry and an entry in “Apps and Features”; “Start now” starts it
  without administrator rights ([chapter 8](handbook/08-alarme-und-wartung.md)). Both ask for administrator rights via
  UAC at start, recognise an existing installation (update, repair, for the agent set up again, remove), never
  downgrade, follow the Windows language (German or English), light and dark, at every scaling and fully by keyboard.
  The MSI stays unchanged for GPO and Intune. With a new certificate SmartScreen warns at first.
- **Desktop app: “Mit Windows starten” (start with Windows) at first start (1.0.15).** The sign-in offers to start the app with
  Windows at each user's first start (preset to on); the setup writes nothing into the users' profiles.
- **Downloads (1.0.15):** both setups are listed at the top as the recommended way on Windows.
- **Signing (1.0.15):** new step `go run ./tools/build -setup-neu` (setups from the signed programs and the signed MSI);
  `authenticode.ps1` now signs eleven files per release ([chapter 15](handbook/15-signieren-und-verteilen.md)).
- **Downloads can be opened directly (1.0.15).** A link to `/downloads`, reloading the page and “Back” ended up on the dashboard;
  every page of the sidebar can now be opened directly, including future ones (a test checks all of them). The tables
  on the page line up with each other, agents are listed per kind in the order x64, ARM64, ARMv7, a click on the
  checksum shows it in full, and the note on the Authenticode signature explicitly applies to releases (a build of your
  own is not signed).
- **Windows Server: data folder protected (1.0.15).** `dienst-einrichten` and the service set the permissions of
  `C:\ProgramData\OpenWacht` themselves (only SYSTEM and administrators, nothing inherited). Until now the folder
  inherited read access for all users of the server from ProgramData, so the master key and `zentrale.env` with the
  database passwords were readable by every account allowed to sign in on the server. If you already run 1.0.14 on
  Windows: restart the service once and change the passwords of both database roles.
- **Dashboard on phones (1.0.15):** the button “An Fenster anpassen” (fit to window) is hidden below 600 px (it has no effect
  there); the header fits into 390 px again.
- **Escalation no longer hangs when the connection pool is full (1.0.15).** Recording a sent escalation waits at most 30 seconds
  for a free database connection. If that fails, the sending counts as failed and the escalation goes out again in the
  next run instead of holding up the alarm run.
- **Certificates (1.0.15):** The message for certificates that expire soon now reads „läuft in 9 Tagen ab“ (expires in 9 days);
  before, the German grammar was wrong („in 9 Tage ab“).
- **Log (1.0.15):** When the browser cancels a request (quick change of page, reload), the central server no longer writes an
  entry „interner Fehler … context canceled“ (internal error) at level ERROR.
- **Handbook (1.0.15):** The commands to copy in chapters 1, 5 and 14 name the packages of 1.0.15 (before: 1.0.14).
- **Second factor (1.0.15):** The lock after ten wrong codes in 15 minutes now also holds when codes are sent at the same time.
  Before, the lock was only checked before verifying and the failure counted afterwards; many simultaneous codes got
  past it. Every attempt is now counted before the code is checked (migration 0065).
- **Database briefly unavailable (1.0.15):** If PostgreSQL is briefly unreachable (restart, update), the central server no longer
  signs anyone out. Before, it deleted the session cookie and every browser and desktop app with an account had to sign
  in again. It now answers 503 and the session stays valid.
- **Agent setup in English (1.0.15):** The messages of the input checks (e.g. for a token of the wrong length) appear in English in
  the English setup. If the central server or token changes after “Check connection”, the old result disappears.
- **Desktop setup (1.0.15):** The note on the page “Removed” no longer recommends a command of the app that has just been removed.
- **Accessibility (1.0.15):** The pages Hosts, Topology, SNMP profiles and Wall displays have a main heading for screen readers.
- **Software bill of materials (1.0.15):** The Go modules are listed with their licence in the SBOM (CycloneDX).
- **Agent setup on Windows (1.0.15):** Installation stopped with “Windows Installer reports error 1619”. The setup kept the
  unpacked MSI open with write access, so Windows Installer could not open it. The setup now keeps the package open
  read-only after checking it (still locked against changes and deletion) and checks it once more.
- **Signing on Windows 11 with Smart App Control (1.0.16):** `authenticode.ps1` stopped after the programs because Windows blocked
  the tool built with `go run` in the temp folder. The script now builds the build and signing tools once, signs both
  and uses them for all further steps; at the end it prints the commands for the update signatures.
- **Update signatures (1.0.16):** `tools/signieren` skips agents that do not update themselves (armv7, Windows on ARM) with a
  note instead of stopping at them. Until now the signature of the Windows agent was missing after the command from
  chapter 15. Chapter 15 now names the three agents and all four `SHA256SUMS` explicitly.
- **Remove API tokens (1.0.16):** revoked and expired tokens can be taken out of the list for good with “Entfernen” (remove);
  the token's account goes with it, the audit log keeps the entry (`api_token.entfernt`). Revoke valid tokens first
  (migration 0066, [chapter 11](handbook/11-api-tokens.md)).
- **Agent setup: choose folders (1.0.16).** Under “Files and folders”, **Add folder …** opens the Windows folder picker; the
  folder is appended to the list with a comma, duplicates are skipped ([chapter 5](handbook/05-agent.md)).
- **Agent setup: port of the central server (1.0.16).** If the address has no port (for example the address of the web
  interface `https://openwacht.example.com/`), the setup adds the agent port `:8444`. Until now the connection test then
  reported “certificate does not match the token”.
- **Host list: agent version (1.0.16).** The row of a host shows the version of its agent (“Agent 1.0.15 meldet sich”), agents
  older than the central server with “(älter)”; the detail view marks the version as older than the central server.
- **Settings › Backups (1.0.16):** the list shows the last three backups, older ones can be expanded, plus the space the existing
  backups take up together, and the free space with an estimate of how many more backups it holds (warning from 90 %
  or fewer than three).
- **Administration reorganised (1.0.16).** Instead of “Benutzer und Mandanten” (users and tenants) with six tabs and “Downloads”
  next to it, the sidebar shows **Mandanten** (tenants), **Benutzer und Zugänge** (users and access: users, API tokens,
  sign-in AD/SSO) and **Agents** (tokens, updates, downloads); the desktop app likewise. Old addresses (`/verwaltung/…`,
  `/downloads`) lead to the new place.
- **Agent updates for agents before 1.0.0 (1.0.16):** instead of “will be updated at the next report” the page says that they need
  the MSI or package installed by hand once; they usually do not know an update key yet.
- **SNMP: traffic with 32-bit counters (1.0.16).** If a 32-bit counter can wrap several times between two polls (fast ports
  without 64-bit counters), the traffic was silently too low. Now it is shown as a lower bound with “≥” and a note
  ([chapter 6](handbook/06-snmp.md)).
- **Rejected reports visible (1.0.16):** if the central server rejects an agent’s report (usually: wrong clock), the reason is shown
  at the host, e.g. “Uhr des Agents geht 20 Min. vor” (agent clock 20 min ahead), instead of just “not reporting”
  (migration 0067).
- **Agent when the central server is down (1.0.16):** it sends the sensor results with a growing interval (up to 5 minutes)
  instead of every 5 seconds and warns once, then at most hourly; after the outage a note “wieder gesendet” (sent again).
- **Central server log (1.0.16):** if a peer closes the connection before the TLS handshake (TCP sensor or scanner on the central
  server’s port), this only goes to the debug log instead of a “TLS handshake error” on every run.
- **Database (1.0.16):** no SECURITY DEFINER function is executable by PUBLIC any more (migration 0068; affected 21 trigger
  functions, without effect, but untidy). A test keeps it that way.

## 1.0.14

- **Page “Downloads”.** All agents (Windows, Linux, macOS, FreeBSD), the MSI, the desktop app and the agent packages
  are stored on the central server itself and come with every update of the central server; downloading works without
  internet. Only what matches the included checksum is offered. For all signed-in users
  ([chapter 5](handbook/05-agent.md)). The package of the central server grows to about 70 MB.
- **Agents come with the update of the central server.** On start, the central server places signed agents from its
  package under “Agent-Updates” itself, without manual upload. With “Automatisch übernehmen” (apply automatically) the
  agents update on their next report ([chapter 12](handbook/12-agent-updates.md)).
- **Docker.** The central server as an image (without root) with `docker compose` and PostgreSQL 17; template in
  `deploy/docker` ([chapter 1](handbook/01-installation.md)).
- **Windows Server.** The central server as a Windows service (`dienst-einrichten`), as a ZIP with the downloads; ping
  on Windows over IPv4 ([chapter 1](handbook/01-installation.md)). Not yet tested on a real Windows Server.
- **Command `dienst`** for operation without systemd: creates the master key, migrates, starts and shows the link to the
  setup wizard.
- **Uploading larger packages:** the update of the central server from the interface and the downloads have
  15 minutes.
- **Signing:** `authenticode.ps1` rebuilds the package of the central server after signing (`-pakete-neu`) so that the
  downloads are signed; a release needs seven signatures.

## 1.0.13

- **Template sets for Aruba:** “Aruba 2530”, “Aruba 2930” and “Aruba 5400R” for switches with ArubaOS-Switch over SNMP:
  CPU, free memory, state of fans, power supplies and temperature, PoE across all modules or stack members, LLDP
  neighbours and firmware; 2930 and 5400R with temperature, 5400R with power supplies
  ([chapter 7](handbook/07-sensoren-und-vorlagen.md)). The OIDs come from HPE's documentation; please check them on your
  own devices.
- **Port view for chassis and stacks:** a chassis with modules (5400R, slots A to F) and a stack (2930) show each module
  or member as its own row; ports are named as on the device (“C7”, “2/14”), an empty slot appears as a blank panel.
  PoE now also appears in the view with several PoE groups ([chapter 6](handbook/06-snmp.md)).
- **Build output in one folder per operating system.** `tools/build` writes the files to `dist/linux`, `dist/windows`,
  `dist/darwin` and `dist/freebsd`, each folder with its own `SHA256SUMS` (file names without path, as before) and its
  own bill of materials. Signing happens per folder; `authenticode.ps1` takes `dist\windows`, `paket-bauen.sh` finds
  `dist/linux` itself.
- **Windows agent with program icon** (like the desktop app).
- **Building on Windows:** `web/src/widgets.ts` is now `widgetModell.ts`; next to `Widgets.tsx` the build of the
  interface failed on Windows.
- **Alarm run without a second connection.** The run read the disk forecast and the collecting channels over a second
  connection from the pool while it held the first one in its transaction. With a small or busy pool it waited for
  itself (the forecast gave up after 30 seconds). The forecast is now refreshed before the transaction, and the run
  reads the channels within it.
- **Sub-path.** The central server and the interface also run under a path such as `https://example.com/openwacht/`;
  the base URL determines it. Cookies then only apply to that path.
- **Click demo as the real program** (`demo/`, see `demo/LIESMICH.md`): the central server as WebAssembly with
  PostgreSQL (PGlite) in the browser, agents and remote systems simulated.
- **Windows download:** the fingerprint of the code signing certificate (Certum, valid until 28 Nov 2027) is in
  `internal/update/authenticode.txt`; agent, desktop app and MSI are signed from this version
  ([chapter 15](handbook/15-signieren-und-verteilen.md)).

## 1.0.12

- **Add LLDP neighbours to monitoring.** In the port view (details of a port) and in the network map on the page
  “Topologie” (topology), a neighbour that is not yet a device in OpenWacht can be added with one click: name and
  address come from LLDP, the new device lands in the tenant and group of the switch, optionally with the switch as
  parent device and a ping sensor; it then opens. If the neighbour is already a device, a click on its name opens that
  device ([chapter 6](handbook/06-snmp.md)).
- **Management address of neighbours.** The SNMP query also reads the address a neighbour reports via LLDP (IPv4
  preferred, otherwise IPv6). Through a collector this needs agent 1.0.12.
- **The interface guides you after an action.** If a button opens an area outside the visible part (for example
  “Anwenden” (apply) on a template or template set, “Host hinzufügen” (add host), “Bearbeiten” (edit)), the page scrolls
  there and the first field has focus. Esc closes the area, after which the view returns to the button that opened it;
  likewise after “Anlegen” (create) or “Abbrechen” (cancel). Error messages stay visible at the top below the header
  while scrolling. Only right after a click or key press; whatever appears through a refresh moves nothing.
- **Template set directly on the device:** in the tab “Sensoren” (sensors), “+ Vorlagensatz” creates a set for this
  device.
- **Edit several devices:** under Hosts, “Mehrere bearbeiten” (edit several): mark devices and apply a template or
  template set to all of them together, set or end maintenance, or assign them to a group
  ([chapter 4](handbook/04-hosts.md)).
- **Confirmation after actions:** a short note at the bottom says what happened (“Sensor angelegt”, “Wartung für
  3 Geräte gesetzt”).
- **Warning about unsaved input** when changing pages and when closing the window.
- **Quick search:** without a search term, the most recently opened devices are at the top (remembered only in this
  browser).
- **Small things:** “Host hinzufügen” is highlighted as the main action; uptimes without a leading “0 Std.”; the state
  in the sensor table of a device wraps less often; the hash in the audit log is set smaller.
- **API:** `POST /api/v1/mandanten/{id}/geraete` accepts `abhaengig_von` (parent device in the same tenant).
- **Template set “LANCOM 3000”** without the sensor “STP letzter Wechsel” (last STP change) from 1.0.11. A sensor of that
  name already created stays on the device; if you don't want it, delete it in the tab “Sensoren”.

## 1.0.11

- **Network map on the page “Topologie”.** Above the dependency trees the page shows which devices are connected to
  each other as they report it via LLDP: devices as cards with state, lines with the ports at both ends, thick lines for
  several connections. A click opens the device. Neighbours without a device in OpenWacht are shown grey below. Nothing
  to set up ([chapter 4](handbook/04-hosts.md)).
- **Port view:** ports below 1 Gbit/s carry a triangle as a hint; the details say since when a port has been connected
  or disconnected.
- **Template set “LANCOM 3000”** with the sensor “STP letzter Wechsel”. If you have already applied the set, apply it
  again.
- **Readable durations.** An SNMP OID sensor that measures a duration shows it as hours, minutes and seconds, e.g.
  “26 Std. 14 Min. 5 Sek.” instead of “9444500”; the message states the threshold the same way. This applies to the
  system uptime (`hrSystemUptime`, `sysUpTime`), so also to “Citrix VDA: Neustart verpasst (SNMP)” (missed restart), and
  to every sensor with the unit “s”. Existing sensors show it by themselves after the next query; thresholds stay as
  entered.
- **Neighbour per port.** The SNMP query reads the LLDP neighbours of a device. In the details of a port in the port
  view, “Nachbar (LLDP)” (neighbour) shows which device is connected to this port and on which of its ports, e.g.
  “sw-keller, Port GigabitEthernet 1/24”. Only name and port of the neighbour are read, at most 64 characters each,
  without history ([chapter 6](handbook/06-snmp.md)). Through a collector this needs agent 1.0.11.

## 1.0.10

Fixes and an addition to exclusions. The update brings migration 0063.

- **Page “Hosts” loads faster.** On every load and every 15 seconds afterwards, the page waited for the disk forecast.
  That query computes over 30 days of hourly values and gets slower with the inventory. The list now appears without
  waiting for it; the forecast arrives alongside and is refreshed every 5 minutes.
- **Forecast reads fewer raw values.** For the current hour the query read the raw values of the whole day and
  discarded almost all of them. It now only reads the values since the last condensed state.
- **Remove excluded values completely.** An old SnapMirror relationship or another value of a source (SNMP, Proxmox,
  NetApp, XenServer …) still appeared greyed out in every list after “Ausnehmen” (exclude). On the device, in the tab
  “Sensoren”, there is now “Entfernen” (remove): when excluding as the checkbox “Auch aus allen Listen entfernen” (also
  remove from all lists), for values already excluded as a separate button. The value then no longer appears among the
  sensors, on the dashboard and on wall displays. It cannot be deleted because the device keeps reporting it; below the
  table there is therefore “Entfernte Werte” (removed values) with reason and “Wieder überwachen” (monitor again). Rights
  as for excluding, in the audit log as `sensor.entfernt` ([chapter 19](handbook/19-anbindungen.md)).
- **Sensors show the value read.** A sensor with thresholds only reported “Wert im Rahmen” (value within range) in the
  lists; the value itself was only in the details. It now comes before the message, e.g. “1500 RPM · Wert im Rahmen”
  or “12 ms · erreichbar”: on the device under “Sensoren, letzte 24 Stunden”, in the tab “Sensoren”, on the page
  “Alarme” and in the dashboard widgets. The API returns it under `/api/v1/sensoren` as `messwert`. The desktop app does
  not show it yet.
- **Port view on the switch.** A device with SNMP and at least eight physical ports shows its ports above the table of
  interfaces in two rows as on the front panel, odd at the top, even at the bottom, uplinks set apart on the right. Each
  port shows its state as shape and colour: connected, not connected, not connected and monitored, disabled. A click
  shows name, status, speed, traffic with history and new errors below, and the switch “Überwachen” (monitor)
  ([chapter 6](handbook/06-snmp.md)).
- **PoE per port.** If the device reports the PoE table (POWER-ETHERNET-MIB), the view shows which ports deliver power or
  have a PoE fault. In the details of a port, “PoE-Sensor für diesen Port anlegen” creates a sensor that becomes
  critical as soon as the port stops delivering power. The mapping applies to devices with one PoE group where the
  number of the PoE port equals the interface index; through a collector this needs agent 1.0.10.
- **Show the device's text.** An SNMP OID sensor can show the text of an OID itself as the measured value, e.g. the
  firmware version. This is an exception to the rule that only a check value of texts is stored: it applies only to
  sensors where someone ticks the box, to the text read last and to at most 50 characters
  ([chapter 7](handbook/07-sensoren-und-vorlagen.md)). Through a collector this needs agent 1.0.10.
- **Template set “LANCOM 3000”** also counts the LLDP neighbours and shows the firmware version. If you have already
  applied the set, apply it again; existing sensors stay.
- **Handbook** states the current version again, also in the example package names.

## 1.0.9

Fixes only, no new features.

- **Desktop app loads Windows DLLs only from the system folder.** Until now Windows looked for `msimg32.dll`,
  `dwmapi.dll` and `uxtheme.dll` in the app's folder first: a file of the same name next to `openwacht-desktop.exe`, for
  example in the Downloads folder, would have been loaded at start. The file still belongs in a folder of its own
  ([chapter 8](handbook/08-alarme-und-wartung.md)).
- **Desktop app: addresses handed to Windows only within the call.** In 20 places the address of a variable went to
  Windows as a number via a helper function. Go then does not pin the variable: if the stack moved during the call,
  Windows wrote to the old location. Rare crashes or a lost window message were possible.
- **Desktop app: paths and texts secured.** Requests and “Im Browser öffnen” (open in browser) only accept paths starting
  with `/`; so address and path never turn into another host. A null character in a text ends it instead of Windows
  receiving an empty pointer.

## 1.0.8

- **Number from text:** an SNMP OID sensor reads a number from a text of the device: the first, the n-th or the number
  after a text (“1500RPM” → 1500; “100ms:52%, 1s:57%, 10s:50%” after “10s:” → 50). Only the number is stored, never the
  text. Through a collector this needs agent 1.0.8 ([chapter 7](handbook/07-sensoren-und-vorlagen.md)).
- **Factor and unit** for SNMP OID sensors, also for columns: “810” in tenths of a watt becomes “81 W” with factor 0.1
  and unit W; thresholds apply to the converted value.
- **Template set “LANCOM 3000”** for switches of the GS-3000 series with LCOS SX 4.x: temperatures, fans, CPU and PoE
  over SNMPv3, measured on a GS-3628XUP.

## 1.0.7

- **Freely customisable dashboard:** every widget has a free width (2 to 12 columns) and height (1 to 6 rows), dragged
  at the corner or set via ⚙; plus custom titles, every kind as often as you like (up to 60 widgets), “verdoppeln”
  (duplicate) and up to eight named pages as tabs. New widgets: certificates, maintenance, single sensor, clock and
  note. Old layouts stay as they are ([chapter 4](handbook/04-hosts.md)).
- **Dashboard adapts to the window:** the grid follows its own space (12, 6 or 1 column) instead of fixed screen widths.
  “⤢ An Fenster anpassen” (fit to window) distributes the window height across the rows, so the dashboard fits on the
  screen without scrolling; the choice applies per browser.
- **Desktop app with the same dashboard:** the app shows your account's layout with all widgets, pages and “An Fenster
  anpassen” and lets you edit it (menu “Ändern” (change) on the widget). It replaces the fixed view of sunburst and
  overview; a click on a device still opens the sunburst with the sensors next to it. With an API token it shows the
  default layout ([chapter 8](handbook/08-alarme-und-wartung.md)).
- **Sunburst and wall display shorten names less often:** if a name is only a few characters too long, its font gets up
  to a fifth smaller and the name stays whole. Until now it could show e.g. “Garage Feuerwe…”, although the three dots
  need as much space as the two shortened letters. Applies on the web, on the wall display and in the desktop app.
- Migration 0062 (runs by itself during the update).

## 1.0.6

- **Cold standby instance as a guided procedure:** `openwacht-zentrale zweitinstanz -einrichten -quelle <folder>` on a
  second computer; a timer restores every new backup of the main instance and checks it (master key, schema version,
  audit chain), `-umschalten` turns the standby instance into the central server with one command. The operator copies
  the backups into the folder; OpenWacht fetches nothing over the network
  ([chapter 16](handbook/16-betrieb-und-skalierung.md)).
- **SSO: signature of the ID token checked:** in addition to the verified TLS connection to the token endpoint, against
  the identity provider's keys (JWKS), only RS256 and ES256, with cache and key rollover at the IdP. **Check before the
  update:** an IdP that signs ID tokens with HS256 or PS256 is rejected afterwards
  ([chapter 10](handbook/10-ad-und-sso.md)).
- **Offline package with additional packages:** `paket-bauen.sh -zusatz realmd,sssd,adcli,…` includes further Debian
  packages with their dependencies, e.g. for joining the domain without internet; `installieren.sh` installs them too
  ([chapter 14](handbook/14-betrieb-ohne-internet.md)).
- **Described API:** `docs/api/openapi.json` (OpenAPI 3.1) for the 21 read endpoints an API token with the role reader
  may use; also in the package under `/usr/share/doc/openwacht-zentrale/`. A test checks the file against the code
  ([chapter 11](handbook/11-api-tokens.md)).
- **Quick search:** Ctrl+K (⌘K) or “Suchen” (search) at the top right searches devices, sensors, tenants and pages, with
  arrow keys and Enter ([chapter 4](handbook/04-hosts.md)).
- **Wall display in full screen:** button or key F; the view “Alle Namen” (all names) (key N, also `?ansicht=namen` in
  the address) shows only the sunburst with every device labelled; pointer and buttons disappear after three seconds
  ([chapter 4](handbook/04-hosts.md)).
- **Move devices to another tenant:** in the device menu, for admins of both tenants. Agent, queries, sensors, alarms and
  history move along, the agent needs no new registration; group, dependencies, maintenance windows and colour tags that
  do not apply are dropped ([chapter 4](handbook/04-hosts.md)).
- **Citrix:** query of the Monitor Service of a Citrix site (OData, Windows sign-in, HTTPS only, read only):
  unregistered VDAs by name and failed connections of the last hour per failure type, never users
  ([chapter 19](handbook/19-anbindungen.md)). So far only tested against a simulated counterpart, not yet against a real
  Delivery Controller.
- **Notices on suspicious sign-ins:** mail to the account on a sign-in from a new computer; on lockouts after failed
  attempts and on emergency commands on the central server also to the operator. Needs mail delivery set up
  ([chapter 3](handbook/03-mandanten-und-rollen.md)).
- **Second factor throttled per account:** ten wrong codes within 15 minutes block sign-in with a code for 15 minutes, no
  matter from how many computers; passkeys keep working.
- **Emergency command `passwort-setzen`:** new password for a local account on the central server, e.g. when the only
  admin password is lost ([chapter 3](handbook/03-mandanten-und-rollen.md)).
- **Automatic Windows services:** services whose settings the agent may not read are no longer skipped silently; the
  message gives their number, and if one of them is stopped there is a warning. Needs agent 1.0.6.
- **Deleting accounts:** OpenWacht deletes locked accounts 90 days after locking, earlier by hand; the audit log stays
  ([chapter 3](handbook/03-mandanten-und-rollen.md)).
- **Tidier interface:** new dashboard widget “Zustand” (state) (numbers per state instead of hexagons; problems stay
  visible even among many OK sensors); groups under Hosts collapsed by default, with “Alle aufklappen” (expand all);
  sensor templates with search, collapsible sections, ordered by location and kind, long hints shortened.
- **Desktop app with its own window like the web interface:** starting the file or left-clicking the icon opens a
  window without a browser, laid out like the web interface: sidebar with tenant selection, “mit Untermandanten” (with
  sub-tenants) and the pictograms of the web, header with breadcrumbs and search, appearance as system, light or dark.
  The **dashboard** permanently shows the sunburst as on the web (gaps, names along the arc) and next to it devices per
  state and “Aktuell” (current); a click on a device opens its sensors next to it. **Colour tags** colour the sunburst,
  “Aktuell” and the sensor list as on the wall display (“red always wins”). **Every item of the sidebar is a page of the
  app:** Hosts (tree and device), topology, certificates, alarms, reports (with PDF into the Downloads folder), sensor
  templates with colour tags, SNMP profiles, wall displays, maintenance, and users and tenants with all tabs (users,
  agent and API tokens, agent updates, sign-in via AD and SSO), each with create, change and delete as on the web. Only
  the forms for maintenance windows and “hängt ab von” (depends on), alarm routes, settings and your own account remain
  in the browser. With an API token of the role **operator**, devices and sensors can be created, changed, deleted,
  paused, queried now, put into maintenance, and alarms acknowledged; with **reader** only viewed. Sign-in happens in a
  window of its own instead of the console, “Abmelden” (sign out) is at the bottom of the sidebar. **Sign-in as in the
  browser:** with e-mail, password and a code from the authenticator app, the app holds the same session as the browser
  and may do exactly what the account may do, also as admin, with a fresh code for sensitive changes; the session lives
  only in memory. The API token remains as a second way for computers that only watch in the notification area. The
  central server does not change for this. Also: one click no longer opens two tabs, “Mit Windows starten” (start with
  Windows) reports whether it worked, autostart starts only into the notification area, and the file carries a program
  description, version and the icon ([chapter 8](handbook/08-alarme-und-wartung.md)). Tested under Wine, not yet on real
  Windows. The bill of materials lists the embedded fonts (TTF).
- **Signing on Windows prepared:** `tools/signieren/authenticode.ps1` signs agent and desktop app with the certificate
  from Certum SimplySign, rebuilds the MSI from the signed agents, signs it, recomputes `SHA256SUMS` and checks
  everything ([chapter 15](handbook/15-signieren-und-verteilen.md)). The files of 1.0.6 remain unsigned until the
  certificate is issued.
- **Agent MSI with wizard:** on double-click the MSI guides through central server, token, sensor approvals (services,
  automatic services, processes, files with folders, performance counters, Hyper-V) and collector networks, with input
  validation and a header of its own in night blue. Silently via GPO/Intune, the same approvals work through the new
  properties `SENSOREN`, `ORDNER`, `INDIKATOREN` and `NETZE`; `paket-einrichten` accepts `-arten`, `-ordner`,
  `-indikatoren` and `-netze` for this. If an agent is already installed, the MSI first asks: update, set up again (a new
  token replaces the registration, `paket-einrichten -wahl neu`) or remove (optionally including the registration,
  `paket-entfernen -registrierung 1`). Setup writes output and errors to the event log (source `openwacht-agent`), sets
  up the service before registering (an error costs no token), cleans up after a failed registration and names the
  cause (name, connection, TLS, certificate, response). Fixed: the ServiceControl table started the service instead of
  stopping it before an update. MSI texts may now contain umlauts (code page 1252)
  ([chapter 5](handbook/05-agent.md)). Tested under Wine, not yet on real Windows.
- **Alarm only after 3 failures, adjustable per sensor:** sensors now report “kritisch” (critical) after 3 instead of
  2 consecutive failures, so short dropouts (restart, lost packet) trigger no alarm. On the sensor, in your own templates
  and template sets, “Alarm nach” (alarm after) can be set from 1 (immediately) to 10, on the web and in the desktop app;
  the API uses `fehlversuche` for this and shows the effective number as `fehlversuche_gilt`. Warnings still go out
  immediately ([chapter 7](handbook/07-sensoren-und-vorlagen.md)).
- **Quieter restart notice:** a restart is only reported if the device had been running for at least 27 hours before;
  scheduled nightly restarts (Citrix workers, terminal servers) no longer report anything. SNMP reads the computer's
  uptime (`hrSystemUptime`) for this instead of only that of the SNMP service, so restarting only the SNMP service no
  longer triggers a notice. Also applies to Proxmox, NetApp, XenServer and FRITZ!Box ([chapter 6](handbook/06-snmp.md)).
  For the computer uptime through a collector, the collector needs agent 1.0.6.
- When creating a user, the message for an address already in use is always the same; at most 20 such rejections per
  admin and hour.
- The warning at start without alarm targets correctly states what is blocked (mail keeps working).
- Colour tags: the suggested brown (#8a5a2b) had only 2.9:1 contrast on dark background and failed the product's own
  check; now #9a6530 (3.5:1 dark, 4.9:1 light).
- Migrations 0056 to 0061 (run by themselves during the update).

## 1.0.5

- **Sensor “Automatische Windows-Dienste” (automatic Windows services):** one sensor checks all services with start type
  “Automatic” and reports the names of the stopped ones. Services with a trigger do not count, delayed-start services
  only 15 minutes after system start; exceptions by name or with `*`. Needs agent 1.0.5 and the approval
  `-arten autodienste` ([chapter 7](handbook/07-sensoren-und-vorlagen.md)).
- **Certificates:** new page with all TLS certificates, sorted by expiry, with the filters “bald fällig” (due soon) and
  “mit Problem” (with problem) ([chapter 4](handbook/04-hosts.md)).
- **Hardening (notes from the penetration test):** limits per user (8 concurrent requests, 1200 per minute) and a
  `statement_timeout` of 60 seconds for queries of users and wall displays; reports of an agent also limited in the
  database; a wall display only reads open alarms in the database ([chapter 17](handbook/17-haertung.md)).
- Migrations 0054 and 0055 (run by themselves during the update). Update agents only for the new sensor.

## 1.0.4

- **Update of the central server in the interface:** Einstellungen → Update der Zentrale (settings → update of the
  central server) (operator, with second factor). Upload package, `SHA256SUMS` and `SHA256SUMS.sig`; the central server
  checks signature, checksum, platform and version, a separate service with root rights checks again and installs with
  apt. Only for installations as a Debian package; the update **to** 1.0.4 itself still by hand
  ([chapter 1](handbook/01-installation.md)).
- **Automatic agent updates:** per tenant a pilot group, waiting time and time window; the remaining agents only follow
  if no pilot reports an error. Manual approvals take precedence ([chapter 12](handbook/12-agent-updates.md)).
- **Desktop app for Windows:** `openwacht-desktop` in the notification area with state icon and notifications, read only
  with an API token of the role reader ([chapter 8](handbook/08-alarme-und-wartung.md)).
- Migration 0053 (runs by itself during the update). Agents do not need to be updated.

## 1.0.3

- **Shorter alarm mails:** the subject only names state, device and sensor (at most 90 characters), the message is
  large at the top of the text. Digest mails have the worst state first in the subject and separate sections
  “Probleme” (problems) and “Wieder in Ordnung” (back to normal) ([chapter 8](handbook/08-alarme-und-wartung.md)).
- **Topology:** new page with the dependencies of the devices as trees, state per device, a click opens the device
  ([chapter 4](handbook/04-hosts.md)).
- **Windows notifications:** new alarms, deteriorations and all-clears optionally also as system notifications when
  OpenWacht is in the background; OpenWacht can be installed as an app in Edge and Chrome
  ([chapter 8](handbook/08-alarme-und-wartung.md)).
- **CSV import:** files in which Excel put every line in quotation marks are recognised and read.
- **Handbook:** new chapter 19 “Anbindungen” (integrations: Proxmox, vCenter, NetApp, XenServer, FRITZ!Box, Hyper-V,
  Docker, Windows without agent) and the update procedure step by step in chapter 1.
- No migration. Agents do not need to be updated.

## 1.0.2

- **Wall display:** sunburst redrawn, calmer and easier to read: devices with a problem stand out to the outside, clear
  gaps, bold font, mark and word mark in the centre.
- **Notes at the edge:** a short note at the bottom right on new alarms, deterioration and all-clear, can be switched off
  per user (at the bottom of the sidebar, “Hinweise und Ton” (notes and sound)).
- **Sound:** adjustable per user and per wall display: off, critical only, or warning and critical; sound Bling, Gong or
  double tone, volume, soft tone on all-clear. The browser generates the sounds, no files are loaded. The wall display
  plays sound after a click on “Ton einschalten” (turn sound on) ([chapter 4](handbook/04-hosts.md) and
  [chapter 8](handbook/08-alarme-und-wartung.md)).
- Migration 0052 (runs by itself during the update).

## 1.0.1

- **Collecting:** mail and SMS channels collect messages for one minute and send them together, all-clears included; if
  a sensor is OK again within the minute, no message is sent. After a failure (e.g. a limit of the relay, `421`) only
  after another minute. Can be switched off per channel under “Zustellung” (delivery), on by default
  ([chapter 8](handbook/08-alarme-und-wartung.md)).
- **Colour tags for template sets:** a colour tag per entry in your own template set and in one step for all sensors of
  one origin, on one device or on all ([chapter 7](handbook/07-sensoren-und-vorlagen.md)).
- **MSI fix:** the MSI of the Windows agent failed on Windows with error 1603 (error 2228, table `Signature` missing);
  installation and update via MSI work again.
- **Template sets for Citrix workers:** “Citrix Worker (VDA, Agent)” (formerly “Citrix Worker (VDA)”) checks services by
  fixed service names instead of translated display names; the service “Citrix ICA Service” does not exist on current
  VDAs, the sensor is dropped. New “Citrix Worker (VDA, SNMP)” for workers without agent, for example from PVS or MCS:
  CPU, memory and restarts over SNMP, plus missed restart, ping, ICA and session reliability.
- **Docs:** command for the manual backup before an update added.
- Migrations 0050 and 0051 (run by themselves during the update).

## 1.0.0

First published version. OpenWacht monitors servers, network devices and services for several tenants from one central
server and runs entirely in your own network, even without internet. Details are in the
[handbook](handbook/README.md).

**Central server and installation**
- Central server as a Debian package for Debian 13 (amd64, arm64) with PostgreSQL; the package sets up database, roles,
  services and HTTPS itself and prints a link to the setup wizard in the browser.
- Offline package with PostgreSQL and all dependencies for networks without internet.
- Every build delivers `SHA256SUMS`, signed with the update key (`SHA256SUMS.sig`), and a bill of materials (CycloneDX).

**Tenants and sign-in**
- Tenant tree with the roles admin, operator and reader; whoever has a role sees their tenant and everything below it,
  never siblings or parents. The separation applies in the application and additionally in the database (row-level
  security).
- Local accounts with two-factor sign-in (TOTP or passkey), recovery codes, lockout after failed attempts,
  recertification of roles, requests for sub-tenants.
- Sign-in via Active Directory (LDAPS, also nested groups) and via OIDC (SSO), API tokens for scripts.

**Monitoring**
- Agent for Linux and Windows (as `.deb`, `.rpm` and MSI), further systems without warranty. The agent only sends, opens
  no port and accepts no commands. Optionally it queries SNMP devices in its network as a collector.
- Sensors of the central server: ping, TCP port, HTTP(S), TLS certificate, DNS, HTTP JSON value, TCP banner, time
  server. Sensors of the agent: service, process, file or folder age, Docker container, Windows performance counters,
  Hyper-V.
- SNMP v1, v2c and v3 with access profiles, custom OIDs and table columns, traps, CSV import of devices.
- Query sources, read only: Proxmox VE, VMware vCenter, NetApp ONTAP, XenServer and XCP-ng, routers by AVM (TR-064).
- Sensor templates and template sets, among them Exchange with DAG, domain controller, SQL Server, print server, Hyper-V
  host, Citrix, NetScaler, Swyx, Ferrari OfficeMaster and IQ4docs; custom template sets per tenant.
- Group tree, dependencies, colour tags per sensor, excluding single values of a source with a reason.
- Dashboard, wall display as a sunburst via a secret link without an account, monthly reports as a view, PDF and mail.

**Alarms**
- Channels mail, signed webhook, ntfy, Microsoft Teams and SMS via a brevis.one gateway in your own network.
- On-call times, escalation, maintenance windows, acknowledging alarms, dead man's switch and self-monitoring of the
  central server.

**Operation and security**
- Agent updates only with the signature of the offline key (Ed25519), with a reserve key and revocation; a separate
  installation service replaces the program.
- Daily backup and a backup before every update with schema changes, restore, rotation of master key and agent CA,
  audit log with verification and export.
- Hardening guide, `security.txt` with a reporting channel, templates for data protection, BSI IT-Grundschutz and
  accessibility.

**Known limits**
- Program and MSI for Windows are not Authenticode-signed; authenticity can be checked via the signed checksums
  ([chapter 15](handbook/15-signieren-und-verteilen.md)).
- NetApp ONTAP is tested against a simulation following the ONTAP REST reference.
- XenServer and XCP-ng are tested against a simulation following the XAPI data model.
- VMware vCenter is tested against a simulation.
- Hyper-V is only built and statically checked, not run on a real Hyper-V host.
- Routers by AVM (TR-064) are tested against a simulation.
- Docker is tested against a simulation of the socket proxy.
- The brevis.one SMS gateway is tested against a simulation following its HTTP API documentation.
- Microsoft Teams and Exchange as mail relay are tested against simulations.
- Nested AD groups are tested against OpenLDAP, not against a real Active Directory.
- The template sets for Windows applications (Exchange, domain controller, SQL Server, print server, Hyper-V, Citrix,
  NetScaler, Swyx, Ferrari OfficeMaster, IQ4docs) follow the vendors' documentation.
- No “new version available” notice, no redirect from port 80 to 443.

## Updating in general

An update is always the same procedure:

1. **Backup:** the package backs up the database itself, but only if migrations are pending. Before every update also
   back up by hand ([chapter 13](handbook/13-sicherung.md)):

   ```bash
   sudo -u svc_openwacht_db env OPENWACHT_DB_EIGENTUEMER="host=/run/postgresql user=openwacht_owner dbname=openwacht" \
     openwacht-zentrale sichern -verzeichnis /var/backups/openwacht -jetzt
   ```
2. **Check the package:** check the signature of `SHA256SUMS`, then compare the checksum of the package
   (`sha256sum -c --ignore-missing SHA256SUMS`, [chapter 1](handbook/01-installation.md)).
3. **Install:** `sudo apt install ./openwacht-zentrale_<version>_amd64.deb`. The package runs all missing migrations in
   order and restarts the services. Without internet: the offline package with `sudo sh installieren.sh` (see
   [handbook, installation](handbook/01-installation.md)).
4. **Check:** the footer of the interface shows the new version. `journalctl -u openwacht-migrieren -u openwacht-zentrale -b`
   shows the migrations.

Skipping several versions at once is allowed. Migrations run one after another in one transaction per migration.
**Going back** is only possible via the backup, because migrations change the schema and cannot be reversed: restore the
backup from before the update into a database and install the old package. If the central server runs in a VM or a
container, a snapshot taken beforehand is the simplest way back.

Agents do not need to be updated at the same time. Old agents keep reporting; new agent features need the new agent
version, though. Agents can be updated through signed updates from the central server
([chapter 12](handbook/12-agent-updates.md)).

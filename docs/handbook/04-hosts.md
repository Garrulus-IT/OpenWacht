# 4. Hosts, groups and dependencies

![Hosts](../handbuch/bilder/hosts.webp)

The **Hosts** page shows all devices of the chosen tenant in the group tree, with state (dot), CPU, RAM and disk. A
click opens the device with the tabs “Übersicht” (overview: values, history, graphs) and “Sensoren” (sensors).

**Quick search** (from 1.0.6): **Ctrl+K** (⌘K on the Mac) or “Suchen” at the top right opens a search field over all
devices, sensors, tenants and pages you may see, independent of the chosen tenant. Several words narrow down (“db
platte”). Hits at the start of the name come first, with equal quality the worst states. Arrow keys select, Enter opens:
a device with its overview, a sensor opens the device with the tab “Sensoren”, a tenant switches the tenant. Without a
search term, from 1.0.12 up to five **recently opened devices** are at the top (remembered only in this browser, only the
IDs), with the pages below.

**Operation (from 1.0.12):** If a button opens a form outside the visible part (for example “Anwenden” (apply) for a
template set), the page scrolls there and the first field has the focus. **Esc** closes the form, after which the focus is
back on the button. After an action, a short confirmation appears at the bottom (“Sensor angelegt”, “12 Sensoren
angelegt”). Anyone leaving a page while a form contains input that has not been submitted is asked first; this also
applies when closing the browser window.

![Quick search](../handbuch/bilder/schnellsuche.webp)

![Device with SNMP](../handbuch/bilder/host-snmp.webp)

## Adding a host

![Add host](../handbuch/bilder/host-hinzufuegen.webp)

Name, optionally address and group, then the kind of monitoring:

- **With agent:** Linux or Windows; reports CPU, memory, disks and sensors on the computer ([chapter 5](05-agent.md)). A
  one-time token with the ready-made command is created.
- **Via SNMP:** switches, access points, NAS, printers, UPS ([chapter 6](06-snmp.md)).
- **Only from outside (checks):** the central server checks ping, ports, websites, certificates
  ([chapter 7](07-sensoren-und-vorlagen.md)).

Further sources in a device’s action menu (admins only): **Proxmox**, **vCenter**, **NetApp ONTAP**,
**XenServer/XCP-ng** and, for small sites, a **router from AVM** (TR-064). Setup, rights and alerts of each source are
described in [chapter 19](19-anbindungen.md). There is one of these polling sources per device. If an agent also runs
on a Proxmox host, these are two devices (for example `pve-01` with agent and `pve-01 (Proxmox)`).

**Address of a device** (from 1.0.22): the address belongs to the device. A source (SNMP, Proxmox, vCenter, …) writes
its address into the device when it is created or changed. If the address of the device changes, the source and all
sensors with the same address follow; sensors with another target keep it. If the device has a source, only an admin
may change the address (the credentials are re-encrypted for it). On update, every device with a source takes over its
address (migration 0085).

## Scanning a network

![Scanning a network](../handbuch/bilder/netzsuche.webp)

From 1.0.22, admins only: **Hosts → Netz durchsuchen** (scan network). Enter a range (e.g. `10.64.13.0/24`, at most
`/16`) and optionally an SNMP credential profile ([chapter 6](06-snmp.md)). The central server pings every address (64
at a time), looks up the DNS name and, with the profile, asks via SNMP for name, description, location and type
(`sysObjectID`), also for devices that do not answer ping. The list only shows addresses that do not belong to a device
yet; name and group can be adjusted first. **Zum Monitoring hinzufügen** (add to monitoring) creates one device per
row: with an SNMP answer with an SNMP source using the profile, otherwise with a ping sensor. Apply template sets
afterwards as usual.

- Only ranges within the allowed networks of the installation and the tenant are accepted; the central server connects
  nowhere else. Networks only a collector reaches are not scanned.
- One scan runs per person. The result stays in the central server’s memory for one hour and never in the database;
  every scan is in the audit log (`netz.durchsucht`).
- A `/16` takes a few minutes depending on the network (every silent address waits one second for ping and, with a
  profile, up to three seconds for SNMP).

### Serial number and MAC addresses

From 1.0.23 OpenWacht reads serial number and MAC addresses of every device so that an inventory can recognise it. The API
returns them under `GET /api/v1/geraete` (`seriennummer`, `macs`).

- **Agent on Windows:** serial number from the BIOS, MAC addresses of the network cards.
- **Agent on Linux:** MAC addresses. Only root may read the serial number there; the agent runs without root and omits it.
- **SNMP:** MAC addresses of the interfaces, serial number of the chassis (ENTITY-MIB); printers and Synology use their own MIB.

Locally administered addresses (containers, bridges, random Wi-Fi addresses) and placeholders such as “Default string” are
dropped. Update the server first, then the agents: an older server rejects reports with the new values.

## Editing several devices

**Mehrere bearbeiten** (edit several; from 1.0.12, for operators and admins) shows the devices as tiles to mark, with a
filter by name, address or group and “alle” (all). The bar at the bottom acts on all marked devices:

- **Vorlage anwenden …** (apply template): create a template or template set for all marked devices; the result states
  what was skipped (for example SNMP sensors for devices without SNMP).
- **Wartung …** (maintenance): set maintenance with duration and reason; **Wartung beenden** (end maintenance) for all
  marked devices in maintenance.
- **Gruppe …** (group): assign to a group or remove from it; only works for devices of one tenant.
- **Sensor entfernen …** (remove sensor; from 1.0.16): delete a sensor by name on all marked devices, for example
  “LANCOM: Lüfter”. The list suggests the names of the sensors on the marked devices, with the number of critical ones.
  With **“Nur dort, wo er gerade kritisch ist”** (only where it is critical right now) the sensors stay on devices where
  they fit. “Prüfen” (check) first states the number, then it is deleted (with history and state, in the audit log as
  `check.name_geloescht`).
- **Alarme bestätigen …** (acknowledge alerts): all open, unacknowledged alerts of the marked devices at once, with one
  comment (see [chapter 8](08-alarme-und-wartung.md#acknowledging-several-alerts-at-once)). The button states the
  number.

Each action runs per device with your rights. Whatever fails is listed afterwards with the reason; the rest is done.

## Groups

![Arrange groups](../handbuch/bilder/gruppen.webp)

**Gruppen ordnen** (arrange groups): groups per tenant as a tree (up to 4 levels), order by hand, assign devices by
selection or dragging. If a group with content is deleted, devices and subgroups move up one level. Groups organise the
overview and the wall display and are targets for maintenance windows and templates. Under Hosts, groups are
**collapsed** by default (from 1.0.6) and still show the worst state and the number of devices with problems; “Alle
aufklappen” (expand all) opens all. The browser remembers which are open.

### Additionally in a group of the parent tenant

A device of a sub-tenant can **additionally** sit in a group of a parent tenant, for example the production switch in
the IT group “Netzwerk”. Under “Gerät bearbeiten” (edit device) there is one choice “Zusätzlich in Gruppe von …”
(additionally in group of …) per parent tenant, at most one group per tenant. It may be set by whoever maintains groups
in the parent tenant (operator or admin there); the choice appears in a view from that tenant with “mit
Untermandanten” (with sub-tenants).

- **The device stays where it is:** tenant, own group, rights, sensors and alerts stay with the sub-tenant.
- **The view decides:** views from the parent tenant (Hosts with sub-tenants, wall display with sub-tenants, desktop
  app) show the device in its group, views of the sub-tenant in its own. If several parent tenants have a group, the
  topmost one in the view wins. The device always appears exactly once in the tree and is not counted twice.
- **The sub-tenant learns nothing about it:** whoever only sees the sub-tenant sees neither the group nor that it
  exists.
- If the group is deleted, the device moves up one level like the group’s own devices; at the top level the additional
  assignment ends. If the device moves to another tenant, it is kept only for tenants that are also above the new one.
  The parent tenant’s audit log shows `geraet.gruppe_oben`.
- Via the API: `PUT /api/v1/geraete/{id}/gruppe-oben` with `mandant_id` and `gruppe_id` (empty = remove).

## Dependencies

Under “Gerät bearbeiten” (edit device) a device can **depend on a parent device** (for example a printer behind a
switch; no cycles). If the parent device is unreachable (ping critical, agent silent or polling source silent), there
are no separate alerts for the devices below; Hosts shows “nicht erreichbar wegen …” (unreachable because of …).
All-clear notifications still go out.

**The failed device itself** (from 1.0.22): if a device is unreachable (ping critical, agent or source silent), its
other sensors (ports, web pages, custom OIDs) no longer report anything of their own; they are consequences of the
failure. A failure thus arrives as **one** message, not as a second mail a few minutes later once the ports have used
up their failed attempts. If they fail in the same round as the ping, they are included in the message.

**Across the tenant boundary:** the parent device may be in the same **or in a parent tenant**, for
example the production switch depends on the IT core switch. If the core switch fails, production’s alerts behind it
rest as before. The opposite direction (above depends on below) and devices of sibling tenants are not allowed; the
database checks this as well.

- Only someone who sees both devices can set it, for example an admin or operator of IT.
- Whoever only sees the sub-tenant reads “hängt ab von einem Gerät des übergeordneten Mandanten” (depends on a device of
  the parent tenant) or “nicht erreichbar wegen eines Geräts des übergeordneten Mandanten” (unreachable because of a
  device of the parent tenant), without a name. The notice “Alarme unterdrückt” (alerts suppressed) does not name it
  either. They cannot change or remove this dependency; the parent tenant does that.
- In the layer plan of the topology, the sub-tenant’s network then hangs from the device above when the view shows both
  tenants.

## Moving to another tenant

From 1.0.6, in the device’s menu: **In anderen Mandanten verschieben …** (move to another tenant), choose the new
tenant, “Verschieben”. Only admins who manage **both** tenants may do this (for example an admin of the common parent
tenant).

![Move device](../handbuch/bilder/geraet-verschieben.webp)

- **Moves along:** agent (without new registration: the certificate only contains the agent’s ID, the central server
  knows the tenant), polling (SNMP, Proxmox, vCenter, FRITZ!Box, NetApp, XenServer; the credentials are re-encrypted for
  the new tenant), sensors, thresholds, the device’s trap rules, exceptions, open and ended alerts, history and
  measurements.
- **Is dropped:** group, dependencies in both directions, maintenance and maintenance windows of the device, identifier
  colours that do not apply in the new tenant, releases for agent updates and unused registration tokens.
- **Rejected** with a notice if the polling runs through another device’s collector or the device’s agent collects for
  other devices, if an SNMP profile does not apply in the new tenant or if a trap rule is linked via “beendet” (ended)
  with a rule without this device. Resolve first, then move.
- Afterwards the **networks of the new tenant** apply: if a target is not in the allowed networks there, the affected
  sensors fail. The audit log of both tenants shows `geraet.verschoben`.

## Topology

**Layer plan (default):** **Topologie** in the sidebar shows the network in fixed columns
Internet → Core → Distribution → Access → End devices, with one band per tenant. End devices appear as marks in the row
of their switch. Quiet switches next to each other collapse into one row ("sw-401 … sw-408, 8 switches, all OK"), a band
without problems into one row; a click expands either.

![Topology as layer plan](../handbuch/bilder/topologie.webp)

- **Where the column comes from:** The root is a device with the layer "Internet", otherwise per tenant the device most
  others depend on, otherwise the switch with the most LLDP neighbours. Below it the depth counts: 1 core,
  2 distribution, 3 and more access. Devices without children of their own and with fewer than eight ports are end
  devices, as are Windows or Linux hosts even if they report many network cards via SNMP. In the plan every device hangs off one device above it: first "hängt ab von" (depends on), otherwise the LLDP
  neighbour closest to the root. If the automatic choice is wrong, set a fixed layer in the side panel under
  "Einordnen" (or via the API, field `ebene`) (operator and admin; migration 0074). A device always stands to the right
  of the device it hangs off.
- **Cause:** At the top there is one line per cause, e.g. "sw-441 · Port 12 an sw-vert-3 down seit 18:10 · 4 Geräte
  dahinter ruhen". A cause is a failed device that others rest behind (the same rule as for alarms, "hängt ab von"), and
  in addition a watched port that is down where, according to LLDP, a device known to OpenWacht was last seen. For this
  the central server remembers, per port, the neighbour that disappeared there, for up to 30 days. The cause carries a
  red octagon on its connection upwards, the devices behind it are drawn grey and dashed. If they lack "hängt ab von",
  the side panel says that their alarms keep running.
- **Side panel:** A click on a device (without a selection: the first cause) shows a sentence on why it is in this
  state, the front panel with the ports (for a port cause, the one of the switch with the dead port), the **path to the
  internet** with the break, and the devices behind it. If a device reports its switch only via LLDP, the side panel
  offers to take it over as "hängt ab von"; its alarms then rest when the switch fails.
- Keyboard: every card is a button, the order follows the rows. On narrow screens the cards are indented one below the
  other without lines; each then names the device it hangs off.

**Network picture and dependencies:** The button "Netzbild und Abhängigkeiten" above the plan shows the previous view;
the choice is kept in the browser. There the dependencies appear as trees, per tenant: at the top the device others depend on, below
it the dependent devices, with their own children over several levels. Every device carries its state (shape and
colour); the coloured left edge is the line to it in its state, dashed if it rests (parent device unreachable), is
unknown or not yet checked. A click opens the device. Devices without dependencies in either direction only appear as a
number below. The page only shows what you also see under Hosts.

**Network picture (from 1.0.11):** Above the trees, the page shows which devices are connected to each other. The
picture builds itself from the neighbours that devices with SNMP polling report via LLDP; there is nothing to set up,
LLDP only has to be switched on at the switches.

- Every device appears as a card with its state; a click opens it under Hosts. The device with the most connections is
  at the top, the others in levels below it.
- From 1.0.16 the picture adapts to the width and never scrolls sideways: a level with more devices than fit side by
  side wraps into further rows; lines across a row run through a lane at the edge. Above the picture, **− / +** change
  the size of the cards (**100 %** resets, the browser remembers the choice), **Vollbild** (full screen) uses the whole
  screen.
- Every line is a reported connection, with the port at both ends. A thick line stands for several connections between
  the same devices (for example a bundle).
- A neighbour is assigned to a device if its LLDP name matches the device's name in OpenWacht or the name the device
  reports about itself via SNMP. Case and domain do not count (“SW-Keller.intern.example” matches “sw-keller”); with
  several matches nothing is assigned.
- Neighbours without a device in OpenWacht (access points, phones, other switches) appear below the picture per device
  as grey tags with the port. The device's card shows their number. From 1.0.12 a click on a tag (with “+”) opens the
  form “Ins Monitoring aufnehmen” (add to monitoring) as in the port picture ([chapter 6](06-snmp.md)); readers see the
  tags without a click.
- The network picture does not replace the dependencies: which alerts rest when a device fails is still decided by
  “depends on”.

## Certificates

**Zertifikate** in the sidebar lists all “TLS-Zertifikat” (TLS certificate) sensors in the chosen area: address, device,
expiry date, remaining days and issuer (with a problem such as a wrong name, the notice instead), the earliest expiring
at the top. “Bald fällig” (due soon) only shows certificates expiring in the next 14, 30, 60 or 90 days, “Mit Problem”
(with problem) only warning, critical and unknown. A click on the device opens it. Date and issuer come from the
sensor’s last run; new certificates are added through a sensor on the device. The page only shows what you also see
under Hosts.

![Certificates](../handbuch/bilder/zertifikate.webp)

## Appearance

Under **Mein Profil → Oberfläche → Darstellung** (my profile → interface → appearance): as system, light or dark. The
choice applies per browser.

![Hosts, dark](../handbuch/bilder/hosts-dunkel.webp)

On the phone the sidebar collapses:

![Dashboard on the phone](../handbuch/bilder/dashboard-handy.webp)

## Dashboard and wall display

The **dashboard** consists of widgets (state, sensors not OK, active alerts, CPU and RAM, fullest disks, alerts per
day, disk forecast, availability, graph, sunburst chart, events). Every user composes it themselves; the layout belongs
to their account and follows them to every device.

From 1.0.7 it can be freely adjusted. “✎ Anpassen” (customise) switches to editing mode:

- **Size:** every widget is 2 to 12 columns wide and 1 to 6 rows high. Drag the corner ◢ at the bottom right, or choose
  width and height via ⚙ (this also works with the keyboard).
- **Order:** drag at ⠿ or ▲▼. The grid fills gaps by itself with the next fitting widgets.
- **⚙ Settings:** own title, size, page, fixed tenant and the content (graph: value, period, device).
- **⧉ duplicate, ✕ remove, “+ Widget hinzufügen” (add widget):** every kind can be used any number of times, for
  example “Zustand” once per site with a fixed tenant. Widgets are not limited.
- **Pages:** any number of named pages (for example “Leitstand”, “Auslastung”) as tabs above the grid; “+ Seite”,
  “Umbenennen” and “Seite löschen” (add, rename, delete page) are on the right next to the tabs in editing mode.
- **Standard wiederherstellen** (restore default) discards all pages and widgets.

New widgets from 1.0.7:

| Widget | shows |
| --- | --- |
| Certificates | the TLS certificates in the area, the earliest expiring at the top |
| Maintenance | running maintenance and the next maintenance windows |
| Single sensor | a chosen sensor large with state, message and “since” |
| Clock | time and date, for the control room |
| Note | your own text, at most 500 characters, for example the on-call number |

![Customise dashboard](../handbuch/bilder/dashboard-anpassen.webp)

**Window size:** The grid adapts to the space it has. From about 780 px width, 12 columns stand side by side, below that
six (widgets half or full width), on the phone one. The button **“⤢ An Fenster anpassen”** (fit to window) additionally
divides the window height among the rows so that the whole dashboard fits on the screen without scrolling, also in full
screen on a large control-room screen. If the rows become too low (below about 110 px), scrolling remains. The browser
remembers the choice, not the account, because a wall screen needs something different from a notebook.

![Dashboard fitted to the window height](../handbuch/bilder/dashboard-fenster.webp)

From 1.0.6, “Zustand” (state) shows per line devices and sensors the numbers per state, critical, warning and unknown
large in front. The bar below reflects the distribution; every problem is at least wide enough to remain visible, even
among thousands of OK sensors (then not to scale). A click on “Geräte” opens the hosts, on “Sensoren” the alerts.

The **wall display** (Einrichten → Wandanzeigen) shows a sunburst chart tenant → groups → devices without sign-in via a
secret link (shown only once, with QR code). Deleting blocks the display immediately.

In the list of wall displays (admins of the tenant only):

- **A click on the name** opens a **preview** in a new tab, in your session and without a link. It shows exactly the
  screen’s section (with or without sub-tenants), even if you yourself see more. The display’s network restriction does
  not apply to the preview.
- **Neuer Link** (new link) replaces the link after confirmation: the old link and all screens signed in with it are
  invalid immediately, the new one appears once with QR code. As before, only its hash is stored; this is recorded in
  the audit log.
- **Sound** (1.0.2): by default only for critical with a bling; optionally off or for warning and critical, with sound,
  volume and a soft tone on all-clear. The sound plays when a device newly goes into warning or critical. On the screen,
  **Ton einschalten** (switch on sound, top right of the sidebar) has to be clicked once, otherwise browsers play no
  sound; again after reloading the page. This is recorded in the audit log.

- **Ansicht** (view): per display you choose what the screen shows. The screen picks up the change with
  its next query, without a new link. This is recorded in the audit log.
  - **Sonnendiagramm** (sunburst chart, the default): as described below.
  - **Lageplan** (floor plan): every group (or sub-tenant) is a room in its fixed place; a room gets as much space as
    its content needs. Inside, conspicuous devices come first, the worst at the front, as a large shape with its name;
    quiet devices follow as faint dots. If not everything fits, the room ends with “+ n weitere” (n more) in the shape
    and colour of the worst hidden state. If a room is narrow, the names in its row get smaller.
  - **Plakat** (poster): the groups one below the other in a fixed order; the type grows with the severity. Readable
    from the greatest distance.
  - **Fokus** (focus): the most important message fills the wall (the worst device, the newest one if several are
    equally bad), below it all groups in a bar.
  - **Relief** (relief map): every group is a spot on a plane, always in the same place. Problems pile up contour
    lines there: four for critical, two for warning and acknowledged, one for unknown. The worse, the higher the hill;
    a quiet spot is a flat, faint line.
- **Meldungen zeigen** (show messages, in the same dialog, off by default): the display runs without
  sign-in; whoever has the link or stands in front of the screen reads along. By default it therefore only gets
  device, state and since when. Only with the tick does the central server give this one display the sensor and
  message of the conspicuous device as well (“Platte C: 97 %”), never readings of quiet sensors.

![Manage wall displays](../handbuch/bilder/wandanzeige-verwaltung.webp)

![Wall display, view “Lageplan”](../handbuch/bilder/wandanzeige-lageplan.webp)

![Wall display, view “Plakat”](../handbuch/bilder/wandanzeige-plakat.webp)

![Wall display, view “Fokus”](../handbuch/bilder/wandanzeige-fokus.webp)

![Wall display, view “Relief”](../handbuch/bilder/wandanzeige-relief.webp)

The **sunburst chart:**


![Wall display](../handbuch/bilder/wandanzeige.webp)

The overview is built to be read from a distance:

- **Only problems are loud.** Devices in Warnung, Kritisch, Bestätigt or Unbekannt stand alone, wide, with name and
  state shape, and stick out over the rim. Devices that are OK or in maintenance appear per group as one dark field
  with their number (“44 OK”, “5 Wartung”).
- **Width follows importance, not the number of devices.** A group with problems grows; 4000 healthy devices crowd
  out nothing.
- **With very many problems**, devices of the same group in the same state merge into one field (“37 Kritisch”); if
  there is trouble everywhere, one field per group remains (“12 Probleme”) in the colour of the worst state. The names
  are then in the list “Aktuell”. This keeps the display readable with several thousand devices.
- **Type and spacing grow with the screen:** on a screen with 2160 lines everything is twice as large as with 1080
  lines. The sun uses the full height, the rest of the width belongs to the side bar.

On the right next to it (below on a portrait screen):

- **Clock** with seconds, plus “Stand” (as of) of the last data. If the seconds stop, the page is frozen (browser hangs);
  if the connection to the central server is missing, a red notice appears, after two minutes the chart turns grey.
- **Numbers per state**; states without devices recede; Kritisch and Warnung are full colour fields.
- **Aktuell** (current): the devices that are not OK, worst first, with tenant and group and, where applicable, the name
  of the identifier colour. The list fills the side bar, in several columns on wide screens. If not everything fits,
  devices of the same group in the same state merge into one line (“12 Geräte”), first for Unbekannt, last for
  Kritisch; the rest is shown as a number.
- **Identifier colours:** all identifier colours the display knows, with the number of devices currently in this
  colour. As before, the display only shows names and colours, no sensors and no messages.

**Full screen and view “Namen”** (from 1.0.6), on the screen and in the preview:

- **Full screen** (button at the bottom left or key **F**) hides the browser bars; Esc ends it.
- **Alle Namen** (all names, key **N**) only shows the sunburst chart, as large as possible, with the display’s name and
  the clock above. Every device is labelled; with many devices the font gets smaller instead of names being dropped.
  Numbers, “Aktuell” and identifier colours only appear in the overview; “Übersicht” or N switches back.
- The view is in the address (`/anzeige?ansicht=namen`): a screen that starts with this address shows the names
  immediately. Nothing is stored in the browser.
- After three seconds without the mouse, pointer and buttons disappear.

![Wall display, view “Namen”](../handbuch/bilder/wandanzeige-namen.webp)

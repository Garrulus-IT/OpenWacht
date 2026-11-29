// SPDX-License-Identifier: AGPL-3.0-only

// Command openwacht-agent-setup richtet den OpenWacht-Agent mit eigenem
// Fenster ein: Zentrale und Token mit Verbindungstest, Sensoren, Sammler,
// Installation über das eingebettete MSI (Windows Installer im Prozess) und
// Registrierung mit dem Token über die Standardeingabe. Erkennt eine
// vorhandene Installation (Aktualisieren, Reparieren, Neu einrichten,
// Entfernen). Für die Verteilung per GPO/Intune bleibt das MSI.
package main

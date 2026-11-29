// SPDX-License-Identifier: AGPL-3.0-only

// Command openwacht-desktop-setup installiert OpenWacht Desktop für alle
// Benutzer nach C:\Program Files\OpenWacht\Desktop, mit Startmenü, Symbol
// auf dem Desktop und Eintrag in „Apps und Features“. Erkennt eine
// vorhandene Installation (Aktualisieren, Reparieren, Entfernen). Das
// Programm selbst steckt als Ressource in dieser exe; der Bau schreibt es
// hinein (tools/build).
package main

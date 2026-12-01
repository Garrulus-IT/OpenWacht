// SPDX-License-Identifier: AGPL-3.0-only

// Woran die Oberfläche einen Switch erkennt: an der Zahl seiner physischen
// Ports. Rechner melden über SNMP oft ebenso viele Ethernet-Schnittstellen
// (Windows zählt Filter und Miniports je Karte mit, Linux virtuelle Karten);
// sie sind keine Switche und bekommen kein Bild der Ports (1.0.17).

import type { SnmpSchnittstelle } from "./api";

// ifType der physischen Ports: Ethernet, Fast Ethernet (alt), Gigabit (alt)
const physisch = new Set([6, 62, 69, 117]);

// Ab so vielen physischen Ports gilt ein Gerät als Switch.
export const switchAbPorts = 8;

export function physischePorts(ifs: SnmpSchnittstelle[]) {
  return ifs.filter((i) => physisch.has(i.typ)).sort((a, b) => a.index - b.index);
}

// istRechner: Windows (sysObjectID von Microsoft oder „Windows Version“ in der
// Beschreibung) und Linux mit dem Agent Net-SNMP in der Standardeinstellung.
export function istRechner(system: { beschreibung: string; objekt_id: string } | undefined) {
  if (!system) return false;
  const oid = system.objekt_id.replace(/^\./, "");
  const text = system.beschreibung;
  if (oid.startsWith("1.3.6.1.4.1.311.") || /\bWindows Version\b/i.test(text)) return true;
  return oid.startsWith("1.3.6.1.4.1.8072.3.2.") && /^Linux /.test(text);
}

// istSwitch: genug physische Ports und kein Rechner.
export function istSwitch(system: { beschreibung: string; objekt_id: string } | undefined, ifs: SnmpSchnittstelle[]) {
  return !istRechner(system) && physischePorts(ifs).length >= switchAbPorts;
}

// SPDX-License-Identifier: AGPL-3.0-only

// Navigation über die Adresse im Browser, ohne Router-Bibliothek.
//
// Jede Seite der Seitenleiste hat einen eigenen Pfad; Mandant und „mit
// Untermandanten“ stehen in der Abfrage. So funktionieren Zurück-Taste,
// Lesezeichen und Neuladen. Die Zentrale liefert für jeden Pfad ohne
// Dateiendung index.html.
//
// Alte Pfade aus der Zeit der Reiter (bis Etappe 16) gelten weiter: lesen()
// ordnet sie der neuen Seite zu, useOrt() schreibt die Adresse dann ohne
// neuen Eintrag im Verlauf auf den neuen Pfad um.
//
// Die Werte aus der Adresse sind Eingaben wie jede andere: Der Mandant wird
// nur übernommen, wenn er in der Liste der sichtbaren Mandanten steht, und
// die API prüft ohnehin jede Anfrage selbst.

import { useCallback, useEffect, useState } from "react";
import { mitBasis, ohneBasis } from "./basis";

export type Reiter =
  "dashboard" | "hosts" | "topologie" | "zertifikate" | "alarme" | "berichte" | "vorlagen" | "snmpprofile" | "anzeigen" | "wartung" | "mandanten" | "zugaenge" | "agents" | "erscheinungsbild" | "einstellungen" | "profil";
// Reiter innerhalb der Seiten „Benutzer und Zugänge“ und „Agents“ (seit 1.0.16;
// bis dahin alle unter „Benutzer und Mandanten“, Downloads als eigene Seite).
export type VerwaltungsReiter = "mandanten" | "benutzer" | "api" | "verbund" | "anmeldung" | "tokens" | "updates" | "downloads";
export type AlarmReiter = "aktiv" | "protokoll" | "kanaele";
export type GeraetReiter = "uebersicht" | "sensoren";

export interface Ort {
  reiter: Reiter;
  unter: VerwaltungsReiter;
  alarm: AlarmReiter;
  mandant: string;
  // auch Untermandanten zeigen (Standard: ja)
  mitUnter: boolean;
  // gewähltes Gerät auf der Seite Hosts
  geraet: string;
  geraetReiter: GeraetReiter;
}

export const seitenPfad: Record<Reiter, string> = {
  dashboard: "/",
  hosts: "/hosts",
  topologie: "/topologie",
  zertifikate: "/zertifikate",
  alarme: "/alarme",
  berichte: "/berichte",
  vorlagen: "/sensor-vorlagen",
  snmpprofile: "/snmp-profile",
  anzeigen: "/wandanzeigen",
  wartung: "/wartung",
  mandanten: "/mandanten",
  zugaenge: "/benutzer",
  agents: "/agents",
  erscheinungsbild: "/erscheinungsbild",
  einstellungen: "/einstellungen",
  profil: "/profil",
};

export const seitenTitel: Record<Reiter, string> = {
  dashboard: "Dashboard",
  hosts: "Hosts",
  topologie: "Topologie",
  zertifikate: "Zertifikate",
  alarme: "Alarme",
  berichte: "Berichte",
  vorlagen: "Sensor-Vorlagen",
  snmpprofile: "SNMP-Profile",
  anzeigen: "Wandanzeigen",
  wartung: "Wartung",
  mandanten: "Mandanten",
  zugaenge: "Benutzer und Zugänge",
  agents: "Agents",
  erscheinungsbild: "Erscheinungsbild",
  einstellungen: "Einstellungen",
  profil: "Mein Profil",
};

// Gruppen der Seitenleiste (Entwurf B). „bald“ markiert Punkte, die erst mit
// einer späteren Etappe eine Funktion bekommen; ohne Seite sind sie kein Link.
export interface NavPunkt {
  id: Reiter;
  // nur für den Betreiber sichtbar
  betreiber?: boolean;
  // nur für den Betreiber und Admins des gewählten Mandanten (1.0.18)
  verwalter?: boolean;
  text: string;
  bald?: string;
}
export const navGruppen: { titel: string; punkte: NavPunkt[] }[] = [
  {
    titel: "Überwachen",
    punkte: [
      { id: "dashboard", text: "Dashboard" },
      { id: "hosts", text: "Hosts" },
      { id: "topologie", text: "Topologie" },
      { id: "zertifikate", text: "Zertifikate" },
      { id: "alarme", text: "Alarme" },
      { id: "berichte", text: "Berichte" },
    ],
  },
  {
    titel: "Einrichten",
    punkte: [
      { id: "vorlagen", text: "Sensor-Vorlagen" },
      { id: "snmpprofile", text: "SNMP-Profile" },
      { id: "anzeigen", text: "Wandanzeigen" },
      { id: "wartung", text: "Wartung" },
    ],
  },
  {
    titel: "Verwaltung",
    punkte: [
      { id: "mandanten", text: "Mandanten" },
      { id: "zugaenge", text: "Benutzer und Zugänge" },
      { id: "agents", text: "Agents" },
      { id: "erscheinungsbild", text: "Erscheinungsbild", verwalter: true },
      { id: "einstellungen", text: "Einstellungen", betreiber: true },
    ],
  },
];

// Reiter je Seite; der erste ist der Standard und steht ohne eigenen Pfadteil.
export const unterListe: Partial<Record<Reiter, { id: VerwaltungsReiter; text: string }[]>> = {
  zugaenge: [
    { id: "benutzer", text: "Benutzer" },
    { id: "api", text: "API-Tokens" },
    { id: "verbund", text: "Verbund" },
    { id: "anmeldung", text: "Anmeldung (AD, SSO)" },
  ],
  agents: [
    { id: "tokens", text: "Tokens" },
    { id: "updates", text: "Updates" },
    { id: "downloads", text: "Downloads" },
  ],
};

// gueltigerUnter: der Reiter, wenn er zur Seite gehört, sonst ihr erster.
export function gueltigerUnter(r: Reiter, u?: string): VerwaltungsReiter {
  const l = unterListe[r];
  if (!l) return "mandanten";
  return l.find((x) => x.id === u)?.id ?? l[0]!.id;
}

// Bis 1.0.15 lagen diese Reiter unter /verwaltung/<reiter>.
const alterVerwaltungsReiter: Record<string, [Reiter, VerwaltungsReiter]> = {
  benutzer: ["zugaenge", "benutzer"],
  api: ["zugaenge", "api"],
  // Einrichter und die anderen Programme verlinken /verwaltung/verbund
  verbund: ["zugaenge", "verbund"],
  anmeldung: ["zugaenge", "anmeldung"],
  tokens: ["agents", "tokens"],
  updates: ["agents", "updates"],
};

export const alarmListe: { id: AlarmReiter; text: string }[] = [
  { id: "aktiv", text: "Aktiv" },
  { id: "protokoll", text: "Protokoll" },
  { id: "kanaele", text: "Kanäle" },
];

// Jede Seite aus seitenPfad ist auch direkt aufrufbar (Link, Neuladen,
// Zurück). Bis 1.0.14 stand jede Seite hier noch einmal von Hand; „Downloads“
// fehlte und landete auf dem Dashboard.
const reiterZuPfad = new Map(
  (Object.entries(seitenPfad) as [Reiter, string][]).filter(([, p]) => p !== "/").map(([r, p]) => [p.slice(1), r] as const),
);

const uuid = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;

export function lesen(loc: { pathname: string; search: string }): Ort {
  const teile = ohneBasis(loc.pathname).split("/").filter(Boolean);
  const erstes = teile[0] ?? "";
  let reiter: Reiter = "dashboard";
  let unter: VerwaltungsReiter = "mandanten";
  let alarm: AlarmReiter = "aktiv";
  // Den Reiter Checks gibt es seit Etappe 8 nicht mehr; Checks stehen bei ihrem Gerät.
  if (erstes === "hosts" || erstes === "checks") reiter = "hosts";
  else if (erstes === "alarme") {
    reiter = "alarme";
    alarm = alarmListe.find((x) => x.id === teile[1])?.id ?? "aktiv";
  } else if (erstes === "alarmierung") {
    // bis Etappe 16: Reiter „Alarmierung“ mit den Alarmkanälen
    reiter = "alarme";
    alarm = "kanaele";
  } else if (erstes === "verwaltung") {
    // bis Etappe 16: Wandanzeigen unter Verwaltung; bis 1.0.15: alle Reiter
    // von „Benutzer und Mandanten“ unter /verwaltung
    if (teile[1] === "anzeigen") reiter = "anzeigen";
    else [reiter, unter] = alterVerwaltungsReiter[teile[1] ?? ""] ?? ["mandanten", "mandanten"];
  } else if (erstes === "downloads") {
    // bis 1.0.15 eigene Seite
    reiter = "agents";
    unter = "downloads";
  } else {
    reiter = reiterZuPfad.get(erstes) ?? "dashboard";
    unter = gueltigerUnter(reiter, teile[1]);
  }
  const q = new URLSearchParams(loc.search);
  const m = (q.get("mandant") ?? "").toLowerCase();
  const g = (q.get("geraet") ?? "").toLowerCase();
  const geraet = reiter === "hosts" && uuid.test(g) ? g : "";
  return {
    reiter,
    unter,
    alarm,
    mandant: uuid.test(m) ? m : "",
    mitUnter: q.get("unter") !== "nein",
    geraet,
    geraetReiter: geraet && q.get("ansicht") === "sensoren" ? "sensoren" : "uebersicht",
  };
}

export function adresse(o: Ort): string {
  let pfad = seitenPfad[o.reiter];
  const u = gueltigerUnter(o.reiter, o.unter);
  if (unterListe[o.reiter] && u !== unterListe[o.reiter]![0]!.id) pfad += "/" + u;
  if (o.reiter === "alarme" && o.alarm !== "aktiv") pfad += "/" + o.alarm;
  const q = new URLSearchParams();
  if (o.mandant) q.set("mandant", o.mandant);
  if (!o.mitUnter) q.set("unter", "nein");
  if (o.reiter === "hosts" && o.geraet) {
    q.set("geraet", o.geraet);
    if (o.geraetReiter !== "uebersicht") q.set("ansicht", o.geraetReiter);
  }
  const s = q.toString();
  return s ? `${pfad}?${s}` : pfad;
}

function hier() {
  return window.location.pathname + window.location.search;
}

// useOrt liefert den aktuellen Ort und eine Funktion zum Wechseln. Mit
// ersetzen=true entsteht kein neuer Eintrag im Verlauf (z. B. beim
// Korrigieren eines ungültigen Mandanten).
export function useOrt() {
  const [ort, setOrt] = useState<Ort>(() => lesen(window.location));

  // Alte oder unvollständige Adressen auf die heutige Form bringen.
  useEffect(() => {
    const ziel = mitBasis(adresse(lesen(window.location)));
    if (ziel !== hier()) window.history.replaceState(null, "", ziel + window.location.hash);
  }, []);

  useEffect(() => {
    const zurueck = () => setOrt(lesen(window.location));
    window.addEventListener("popstate", zurueck);
    return () => window.removeEventListener("popstate", zurueck);
  }, []);

  const gehe = useCallback((aenderung: Partial<Ort>, ersetzen = false) => {
    const alt = lesen(window.location);
    const neu = { ...alt, ...aenderung };
    neu.unter = gueltigerUnter(neu.reiter, neu.unter);
    // Eine andere Seite oder ein anderer Mandant wählt kein Gerät mehr, außer es ist ausdrücklich genannt.
    // Ein Link ohne Mandant (alt.mandant leer) behält sein Gerät, wenn der Mandant nachgetragen wird.
    if (!("geraet" in aenderung) && (neu.reiter !== alt.reiter || (alt.mandant !== "" && neu.mandant !== alt.mandant))) neu.geraet = "";
    if (!("geraetReiter" in aenderung) && neu.geraet !== alt.geraet) neu.geraetReiter = "uebersicht";
    if (!neu.geraet) neu.geraetReiter = "uebersicht";
    const ziel = mitBasis(adresse(neu));
    if (ziel !== hier()) {
      if (ersetzen) window.history.replaceState(null, "", ziel);
      else window.history.pushState(null, "", ziel);
    }
    setOrt(neu);
  }, []);

  return { ort, gehe };
}

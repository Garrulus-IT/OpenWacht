// SPDX-License-Identifier: AGPL-3.0-only

// Sonnendiagramm der Wandanzeige: innen der Mandant, nach außen
// Untermandanten, Gruppen (auch verschachtelt) und Geräte. Jedes Gerät
// trägt den schlimmsten Zustand seiner Sensoren, jeder Ring den schlimmsten
// Zustand darunter. Nur Namen, Formen und Farben.
//
// Zwei Aufteilungen: zerlegen() gibt jedem Gerät dieselbe Breite (Widget im
// Dashboard, Ansicht „Namen“). verdichten() ist für den Blick aus der
// Entfernung gedacht (Übersicht der Wandanzeige): Geräte ohne Problem
// stehen je Gruppe als ein ruhiges Feld mit ihrer Zahl, jedes Gerät mit
// Problem bekommt ein eigenes, breites Feld mit Namen und Zustandsform.

import { useId, type CSSProperties } from "react";
import { schriftAuf } from "./kennfarbe";
import type { AnzeigeKnoten, AnzeigeStatus } from "./api";
import { Zeichen } from "./Zeichen";

// Koordinatensystem: viewBox -500 … 500, Winkel im Bogenmaß ab 12 Uhr im Uhrzeigersinn.
// 1.0.2 (nach der Klick-Demo): Alle Geräte enden am selben Außenrand AUSSEN;
// Geräte mit Problem treten um VOR hervor. Zwischen den Ringen liegt eine
// dunkle Fuge (FUGE), die Mitte ist eine dunkle Scheibe mit dem Zeichen.
const R = 492;
const VOR = 34;
const AUSSEN = R - VOR;
const LOCH = 0.27 * R;
const FUGE = 7;
const vortreten = new Set<AnzeigeStatus>(["warn", "crit", "quittiert", "unknown"]);

export const statusText: Record<AnzeigeStatus, string> = {
  ok: "OK",
  warn: "Warnung",
  crit: "Kritisch",
  quittiert: "Bestätigt",
  unknown: "Unbekannt",
  wartung: "Wartung oder pausiert",
};

export interface Segment {
  schluessel: string; // Pfad der Namen, eindeutig genug für die Hervorhebung
  pfad: string[];
  name: string;
  art: AnzeigeKnoten["art"];
  status: AnzeigeStatus;
  tiefe: number;
  a0: number;
  a1: number;
  blatt: boolean;
  farbe?: string;
  kennfarbe?: string;
  // nur verdichten(): Zahl der Geräte in einem zusammengefassten Feld und
  // ihre Schlüssel (wie zerlegen() sie vergibt, für die Hervorhebung)
  zahl?: number;
  mitglieder?: string[];
  // Beschriftungen in der Reihenfolge des Vorzugs; fehlt: der Name
  texte?: string[];
  // Zustandsform an der Außenkante (Gerät oder Feld mit Problem)
  form?: boolean;
  // Feld „n Probleme“: Geräte in verschiedenen Zuständen, Farbe des schlimmsten
  gemischt?: boolean;
}

const HEX = /^#[0-9a-f]{6}$/i;

// Kennfarbe eines Segments als CSS-Variablen (Wert von der Zentrale geprüft).
export function segmentStil(farbe: string | undefined): { kenn: string; style?: CSSProperties } {
  if (!farbe || !HEX.test(farbe)) return { kenn: "" };
  return { kenn: " kenn", style: { "--kenn": farbe, "--auf-kenn": schriftAuf(farbe) } as CSSProperties };
}

function blaetter(k: AnzeigeKnoten): number {
  if (!k.kinder || k.kinder.length === 0) return 1;
  return k.kinder.reduce((n, c) => n + blaetter(c), 0);
}

// zerlegen: Segmente aller Ebenen unterhalb der Wurzel.
export function zerlegen(wurzel: AnzeigeKnoten): { segmente: Segment[]; tiefe: number } {
  const segmente: Segment[] = [];
  let tiefe = 0;
  const gehe = (k: AnzeigeKnoten, pfad: string[], t: number, a0: number, a1: number) => {
    tiefe = Math.max(tiefe, t);
    const kinder = k.kinder ?? [];
    if (t > 0) {
      segmente.push({
        schluessel: pfad.join("\u0000") + "\u0000" + t,
        pfad,
        name: k.name,
        art: k.art,
        status: k.status,
        tiefe: t,
        a0,
        a1,
        blatt: kinder.length === 0,
        farbe: k.farbe,
        kennfarbe: k.kennfarbe,
      });
    }
    const gesamt = blaetter(k);
    let a = a0;
    for (const c of kinder) {
      const b = a + ((a1 - a0) * blaetter(c)) / gesamt;
      gehe(c, [...pfad, c.name], t + 1, a, b);
      a = b;
    }
  };
  gehe(wurzel, [wurzel.name], 0, 0, 2 * Math.PI);
  return { segmente, tiefe };
}

// --- Verdichtete Aufteilung ---------------------------------------------------------------
//
// Winkel sind hier kein Maß für die Zahl der Geräte, sondern für das, was
// jemand aus der Entfernung lesen muss:
//   - Ein Gerät mit Problem bekommt WUNSCH Bogenmaß (bei sehr vielen weniger,
//     aber alle zusammen höchstens MAX_ANTEIL des Kreises).
//   - Geräte ohne Problem teilen sich den Rest; ein Feld mit n Geräten zählt
//     mit √n, damit 4000 gesunde Arbeitsplätze nicht alles andere verdrängen.
//   - Mehr als MAX_FELDER Felder mit Problem passen nicht lesbar auf den
//     Kreis. Dann fallen die längsten Reihen (gleiche Gruppe, gleicher
//     Zustand) zu je einem Feld „37 Kritisch“ zusammen, die Namen stehen in
//     der Liste daneben. Reicht das nicht (Störung überall), bleibt je
//     Gruppe ein Feld „12 Probleme“ in der Farbe des schlimmsten Zustands.
//   - Ein Feld mit vielen Geräten ist breiter als eines mit wenigen, aber
//     nur mit dem Logarithmus: Ein ausgefallenes Netz mit 100 Geräten soll
//     auffallen, ohne den Kreis zu füllen.
//   - Eine Gruppe ohne Problem, für deren Kinder der Winkel nicht reicht,
//     wird ein einziges Feld bis zum Außenrand.
// Damit bleibt die Zahl der Felder klein, egal wie viele Geräte es sind.
const WUNSCH = 0.085;
const MAX_ANTEIL = 0.62;
const MAX_FELDER = 110;
const MIN_KIND = 0.02;
const RUHIG = new Set<AnzeigeStatus>(["ok", "wartung"]);
// Reihenfolge der Felder in einer Gruppe und Breite eines Geräts je Zustand
const REIHE: AnzeigeStatus[] = ["crit", "quittiert", "warn", "unknown", "wartung", "ok"];
const BREITE: Record<AnzeigeStatus, number> = { crit: 1, warn: 1, quittiert: 0.8, unknown: 0.7, ok: 0, wartung: 0 };
const breiteFeld = (st: AnzeigeStatus, n: number) => BREITE[st] * (1 + Math.log2(n) / 2);

const zahlText: Record<AnzeigeStatus, string> = { ...statusText, wartung: "Wartung" };

interface Teil {
  k: AnzeigeKnoten;
  name: string;
  pfad: string[];
  tiefe: number;
  status: AnzeigeStatus;
  blatt: boolean;
  laut: number; // Breite der Felder mit Problem darunter
  leise: number; // Gewicht der Felder ohne Problem darunter
  geraete: number;
  kinder: Teil[];
  zahl?: number;
  mitglieder?: string[];
  gemischt?: boolean; // Feld mit Geräten in verschiedenen Zuständen
}

function schluesselVon(pfad: string[], tiefe: number): string {
  return pfad.join("\u0000") + "\u0000" + tiefe;
}

// reihen: Geräte je Gruppe und Zustand, in der Reihenfolge der Zentrale.
function reihen(k: AnzeigeKnoten): Map<AnzeigeStatus, AnzeigeKnoten[]> {
  const m = new Map<AnzeigeStatus, AnzeigeKnoten[]>();
  for (const c of k.kinder ?? []) {
    if (c.art !== "geraet" || (c.kinder?.length ?? 0) > 0) continue;
    const l = m.get(c.status);
    if (l) l.push(c);
    else m.set(c.status, [c]);
  }
  return m;
}

// Stufe der Verdichtung: Reihen mit Problem bis zur Länge einzeln bleiben
// einzelne Geräte; jeGruppe: nur noch ein Feld je Gruppe für alle Probleme.
interface Stufe {
  einzeln: number;
  jeGruppe: boolean;
}

function stufe(wurzel: AnzeigeKnoten): Stufe {
  const laengen: number[] = [];
  const gehe = (k: AnzeigeKnoten) => {
    for (const [st, l] of reihen(k)) if (!RUHIG.has(st)) laengen.push(l.length);
    for (const c of k.kinder ?? []) if ((c.kinder?.length ?? 0) > 0) gehe(c);
  };
  gehe(wurzel);
  const felder = (g: number) => laengen.reduce((n, l) => n + (l <= g ? l : 1), 0);
  if (felder(Infinity) <= MAX_FELDER) return { einzeln: Infinity, jeGruppe: false };
  for (const g of [...new Set(laengen)].sort((a, b) => b - a)) if (felder(g) <= MAX_FELDER) return { einzeln: g, jeGruppe: false };
  return { einzeln: 1, jeGruppe: felder(1) > MAX_FELDER };
}

function teile(k: AnzeigeKnoten, pfad: string[], tiefe: number, g: Stufe): Teil {
  const kinder: Teil[] = [];
  const blatt = (c: AnzeigeKnoten, mehr: Partial<Teil>): Teil => ({
    k: c,
    name: c.name,
    pfad: [...pfad, c.name],
    tiefe: tiefe + 1,
    status: c.status,
    blatt: true,
    laut: 0,
    leise: 0,
    geraete: 1,
    kinder: [],
    ...mehr,
  });
  // Untergruppen in der Reihenfolge der Zentrale (auch leere, als ruhiges Feld)
  for (const c of k.kinder ?? []) {
    if ((c.kinder?.length ?? 0) > 0) kinder.push(teile(c, [...pfad, c.name], tiefe + 1, g));
    else if (c.art !== "geraet") kinder.push(blatt(c, RUHIG.has(c.status) ? { leise: 1, geraete: 0 } : { laut: BREITE[c.status], geraete: 0 }));
  }
  // Geräte: schlimmster Zustand zuerst
  const r = reihen(k);
  const schluessel = (l: AnzeigeKnoten[]) => l.map((c) => schluesselVon([...pfad, c.name], tiefe + 1));
  if (g.jeGruppe) {
    // alle Probleme der Gruppe als ein Feld im schlimmsten Zustand
    const laut = REIHE.filter((st) => !RUHIG.has(st)).flatMap((st) => r.get(st) ?? []);
    const erster = laut[0];
    if (erster && laut.length > 1) {
      const gleich = laut.every((c) => c.status === erster.status);
      for (const st of REIHE) if (!RUHIG.has(st)) r.delete(st);
      kinder.push(
        blatt(erster, {
          name: gleich ? `${laut.length} ${zahlText[erster.status]}` : `${laut.length} Probleme`,
          pfad,
          zahl: laut.length,
          geraete: laut.length,
          gemischt: !gleich,
          mitglieder: schluessel(laut),
          laut: breiteFeld(erster.status, laut.length),
        }),
      );
    }
  }
  for (const st of REIHE) {
    const l = r.get(st);
    if (!l) continue;
    const ruhig = RUHIG.has(st);
    if (l.length === 1 || (!ruhig && l.length <= g.einzeln)) {
      for (const c of l) kinder.push(blatt(c, ruhig ? { leise: 1 } : { laut: BREITE[st] }));
      continue;
    }
    const erster = l[0] as AnzeigeKnoten;
    kinder.push(
      blatt(erster, {
        name: `${l.length} ${zahlText[st]}`,
        pfad,
        zahl: l.length,
        geraete: l.length,
        mitglieder: schluessel(l),
        ...(ruhig ? { leise: Math.sqrt(l.length) } : { laut: breiteFeld(st, l.length) }),
      }),
    );
  }
  const geraete = kinder.reduce((n, c) => n + c.geraete, 0);
  const laut = kinder.reduce((n, c) => n + c.laut, 0);
  // Ohne Problem darunter zählt die Gruppe als Ganzes mit √n.
  const leise = laut === 0 ? Math.sqrt(Math.max(1, geraete)) : kinder.reduce((n, c) => n + c.leise, 0);
  return { k, name: k.name, pfad, tiefe, status: k.status, blatt: false, laut, leise, geraete, kinder };
}

// verdichten: Segmente wie zerlegen(), aber Geräte ohne Problem je Gruppe als
// ein Feld und Winkel nach Wichtigkeit (siehe oben).
export function verdichten(wurzel: AnzeigeKnoten): { segmente: Segment[]; tiefe: number } {
  const baum = teile(wurzel, [wurzel.name], 0, stufe(wurzel));
  const voll = 2 * Math.PI;
  let anteil = 0;
  if (baum.laut > 0) {
    anteil = baum.leise === 0 ? 1 : Math.max(Math.min(MAX_ANTEIL, (baum.laut * WUNSCH) / voll), baum.laut / (baum.laut + baum.leise));
  }
  const jeLaut = baum.laut > 0 ? (anteil * voll) / baum.laut : 0;

  const segmente: Segment[] = [];
  let tiefe = 0;
  const feld = (t: Teil, a0: number, a1: number, mehr: Partial<Segment>) => {
    tiefe = Math.max(tiefe, t.tiefe);
    segmente.push({
      schluessel: schluesselVon(t.pfad, t.tiefe) + (t.zahl ? "\u0000" + t.status : ""),
      pfad: t.pfad,
      name: t.name,
      art: t.k.art,
      status: t.status,
      tiefe: t.tiefe,
      a0,
      a1,
      blatt: t.blatt,
      farbe: t.zahl ? undefined : t.k.farbe,
      kennfarbe: t.zahl ? undefined : t.k.kennfarbe,
      ...mehr,
    });
  };
  const gehe = (t: Teil, a0: number, a1: number) => {
    if (t.blatt) {
      const laut = !RUHIG.has(t.status);
      if (t.zahl) feld(t, a0, a1, { zahl: t.zahl, mitglieder: t.mitglieder, texte: [t.name, String(t.zahl)], form: laut, gemischt: t.gemischt });
      else feld(t, a0, a1, { form: laut && t.k.art === "geraet" });
      return;
    }
    // Gruppe ohne Problem, zu schmal für ihre Kinder: ein Feld bis außen
    if (t.tiefe > 0 && t.laut === 0 && t.kinder.length > 0 && (a1 - a0) / t.kinder.length < MIN_KIND) {
      feld(t, a0, a1, { blatt: true, zahl: t.geraete });
      return;
    }
    if (t.tiefe > 0) feld(t, a0, a1, {});
    // Kinder: mit Problem nach Breite, ohne Problem teilen sie sich den Rest
    const summeLeise = t.kinder.reduce((n, c) => n + c.leise, 0);
    const laut = t.laut * jeLaut;
    const rest = Math.max(0, a1 - a0 - laut);
    let a = a0;
    for (const c of t.kinder) {
      const b = a + c.laut * jeLaut + (summeLeise > 0 ? (rest * c.leise) / summeLeise : 0);
      gehe(c, a, b);
      a = b;
    }
  };
  gehe(baum, 0, voll);
  return { segmente, tiefe };
}

// Radien der Ringe: Ring 0 (Mandant) schmal, der äußerste breiter für
// die radial geschriebenen Gerätenamen.
export function radien(tiefe: number): number[] {
  const gewicht = (t: number) => (t === 0 ? 0.45 : t === tiefe && tiefe >= 2 ? 1.6 : 1);
  let summe = 0;
  for (let t = 0; t <= tiefe; t++) summe += gewicht(t);
  const r = [LOCH];
  let innen = LOCH;
  for (let t = 0; t <= tiefe; t++) {
    innen += ((AUSSEN - LOCH) * gewicht(t)) / summe;
    r.push(innen);
  }
  return r; // Ring t liegt zwischen r[t] und r[t+1]
}

function ring(r: number[], t: number): [number, number] {
  return [r[t] ?? LOCH, r[t + 1] ?? AUSSEN];
}

// band: Radien eines Segments mit Fugen. Ein Gerät (Blatt) reicht immer bis
// zum Außenrand, auch wenn es weiter innen im Baum hängt; mit Problem tritt
// es hervor.
export function band(r: number[], s: { tiefe: number; blatt: boolean; status: AnzeigeStatus }): [number, number] {
  const [r0] = ring(r, s.tiefe);
  let r1 = s.blatt ? AUSSEN : ring(r, s.tiefe)[1];
  if (s.blatt && vortreten.has(s.status)) r1 = R;
  return [r0 + FUGE / 2, r1 - FUGE / 2];
}

function punkt(r: number, a: number): string {
  return `${(r * Math.sin(a)).toFixed(2)} ${(-r * Math.cos(a)).toFixed(2)}`;
}

function sektor(r0: number, r1: number, a0: number, a1: number): string {
  if (a1 - a0 >= 2 * Math.PI - 1e-6) {
    // voller Ring: zwei Kreise, das Loch über evenodd
    return (
      `M ${punkt(r1, 0)} A ${r1} ${r1} 0 1 1 ${punkt(r1, Math.PI)} A ${r1} ${r1} 0 1 1 ${punkt(r1, 0)} Z ` +
      `M ${punkt(r0, 0)} A ${r0} ${r0} 0 1 1 ${punkt(r0, Math.PI)} A ${r0} ${r0} 0 1 1 ${punkt(r0, 0)} Z`
    );
  }
  const gross = a1 - a0 > Math.PI ? 1 : 0;
  return (
    `M ${punkt(r0, a0)} L ${punkt(r1, a0)} A ${r1} ${r1} 0 ${gross} 1 ${punkt(r1, a1)} ` +
    `L ${punkt(r0, a1)} A ${r0} ${r0} 0 ${gross} 0 ${punkt(r0, a0)} Z`
  );
}

// Beschriftung: tangential (entlang des Rings) oder radial, je nachdem, wo
// mehr vom Namen lesbar ist. Gibt null zurück, wenn nichts Sinnvolles passt.
const ZEICHEN = 0.56; // mittlere Zeichenbreite in em
const MAX_SCHRIFT = 19;
const MIN_SCHRIFT = 6.5;
// Ansicht „Namen“ der Wandanzeige (1.0.6): Schrift darf kleiner werden, damit
// jedes Gerät beschriftet ist (aus der Nähe lesbar, am Bildschirm im Vollbild).
const MIN_SCHRIFT_NAMEN = 3.2;

export interface Beschriftung {
  art: "tangential" | "radial";
  text: string;
  schrift: number;
}

// Fehlen dem Namen nur wenige Zeichen, wird die Schrift um bis zu ein Fünftel
// kleiner, statt zu kürzen (1.0.7): „Garage Feuerwe…“ spart gegenüber „Garage
// Feuerwehr“ keinen Platz, die drei Punkte sind so breit wie die zwei Buchstaben.
const SCHRUMPFEN = 0.8;

function kuerzen(name: string, platz: number, schrift: number, min: number): { text: string; schrift: number } | null {
  const n = Math.floor(platz / (schrift * ZEICHEN));
  if (n >= name.length) return { text: name, schrift };
  const passend = platz / (name.length * ZEICHEN);
  if (passend >= Math.max(min, schrift * SCHRUMPFEN)) return { text: name, schrift: passend };
  if (n < 3) return null;
  return { text: name.slice(0, n - 1).trimEnd() + "…", schrift };
}

export function beschriftung(name: string, r0: number, r1: number, a0: number, a1: number, min = MIN_SCHRIFT, max = MAX_SCHRIFT): Beschriftung | null {
  const dicke = r1 - r0;
  const mitte = (r0 + r1) / 2;
  const spanne = Math.min(a1 - a0, Math.PI);
  const bogen = mitte * spanne;
  const innenBogen = r0 * spanne;
  const kandidaten: Beschriftung[] = [];
  // tangential: Schrifthöhe durch die Ringdicke begrenzt
  {
    const schrift = Math.min(max, dicke * 0.5);
    if (schrift >= min) {
      const t = kuerzen(name, bogen * 0.88, schrift, min);
      if (t) kandidaten.push({ art: "tangential", ...t });
    }
  }
  // radial: Schrifthöhe durch die Bogenbreite am Innenrand begrenzt
  {
    const schrift = Math.min(max, innenBogen * 0.8);
    if (schrift >= min) {
      const t = kuerzen(name, dicke * 0.9, schrift, min);
      if (t) kandidaten.push({ art: "radial", ...t });
    }
  }
  // mehr sichtbare Zeichen gewinnt, bei Gleichstand die größere Schrift
  kandidaten.sort((x, y) => sichtbar(y) - sichtbar(x) || y.schrift - x.schrift);
  return kandidaten[0] ?? null;
}

function sichtbar(b: Beschriftung): number {
  return b.text.endsWith("…") ? b.text.length - 1 : b.text.length + 0.5;
}

// Verdichtete Aufteilung: Geräte mit Problem dürfen größer geschrieben sein
// als die Ringe, sie sind das, was aus der Entfernung gelesen wird.
const MAX_SCHRIFT_LAUT = 24;
// … und kleiner als so wird dort nichts geschrieben: Was aus der Entfernung
// niemand liest, bleibt weg (Farbe und Form tragen den Zustand).
const MIN_SCHRIFT_DICHT = 9;

// erste Beschriftung, die ungekürzt passt, sonst die letzte (kürzeste). Bei
// Feldern mit Problem lieber kleiner schreiben als kürzen: Der ganze Name
// eines Geräts zählt dort mehr als die größte Schrift.
function beschriften(s: Segment, r0: number, r1: number, min: number, max: number): Beschriftung | null {
  let b: Beschriftung | null = null;
  for (const text of s.texte ?? [s.name]) {
    for (const m of s.form ? [max, max * 0.8, max * 0.64] : [max]) {
      const versuch = beschriftung(text, r0, r1, s.a0, s.a1, min, m);
      if (versuch && !versuch.text.endsWith("…")) return versuch;
      b = b && !s.texte ? b : versuch;
    }
  }
  // Eine gekürzte Zahl („12…“) wäre falsch, dann lieber nichts.
  return s.texte ? null : b;
}

// Zustandsformen wie web/public/formen/ (Raster 16), hier als Pfade, weil
// sie im SVG der Sonne stehen. Aufrecht, nicht mit dem Segment gedreht.
const FORM_MAX = 20;
const FORM_MIN = 7;
const FORM_RAND = 6;

// formPlatz: Kantenlänge der Form an der Außenkante, 0 = passt nicht.
function formPlatz(s: Segment, r1: number): number {
  if (!s.form) return 0;
  const g = Math.min(FORM_MAX, (r1 - FORM_RAND - FORM_MAX / 2) * (s.a1 - s.a0) * 0.62);
  return g >= FORM_MIN ? g : 0;
}

function Form(props: { status: AnzeigeStatus; x: number; y: number; g: number; className: string; style?: CSSProperties }) {
  const t = `translate(${(props.x - props.g / 2).toFixed(2)} ${(props.y - props.g / 2).toFixed(2)}) scale(${(props.g / 16).toFixed(3)})`;
  const linie = { fill: "none", stroke: "currentColor" } as const;
  let form;
  switch (props.status) {
    case "warn":
      form = <path d="M8 1 15.5 14.5H.5z" fill="currentColor" />;
      break;
    case "crit":
      form = <path d="M5.1 1h5.8L15 5.1v5.8L10.9 15H5.1L1 10.9V5.1z" fill="currentColor" />;
      break;
    case "quittiert":
      form = (
        <>
          <path d="M5.5 2h5L14 5.5v5L10.5 14h-5L2 10.5v-5z" {...linie} strokeWidth="1.6" strokeLinejoin="round" />
          <path d="m5 8.2 2 2 4-4.2" {...linie} strokeWidth="1.8" />
        </>
      );
      break;
    case "unknown":
      form = <path d="M2 2h12v12H2z" {...linie} strokeWidth="2" strokeDasharray="3 2" />;
      break;
    default:
      return null;
  }
  return (
    <g className={props.className} style={props.style} transform={t}>
      {form}
    </g>
  );
}

function grad(a: number) {
  return (a * 180) / Math.PI;
}

// mitte: "name" zeigt den Mandanten (Dashboard-Widget), "marke" Bildzeichen
// und Wortmarke (Wandanzeige, Corporate Design). alleNamen: auch kleine
// Segmente beschriften (Ansicht „Namen“ der Wandanzeige). dicht: verdichtete
// Aufteilung für den Blick aus der Entfernung (Übersicht der Wandanzeige).
export function Sonne(props: { baum: AnzeigeKnoten; neu: Set<string>; titel: string; mitte?: "name" | "marke"; alleNamen?: boolean; dicht?: boolean }) {
  const id = useId().replace(/[^a-zA-Z0-9_-]/g, "");
  const { segmente, tiefe } = props.dicht ? verdichten(props.baum) : zerlegen(props.baum);
  const r = radien(tiefe);
  const wurzel = props.baum;
  const wStil = segmentStil(wurzel.farbe);

  const [w0, w1] = ring(r, 0);
  const mitteText = kuerzen(wurzel.name, LOCH * 1.8, 26, 26 * SCHRUMPFEN);
  return (
    <svg className={props.dicht ? "sonne sonne-dicht" : "sonne"} viewBox="-500 -500 1000 1000" role="img" aria-label={props.titel}>
      <title>{props.titel}</title>
      <circle className="sonne-grund" cx="0" cy="0" r={AUSSEN + FUGE} />
      <circle className="sonne-scheibe" cx="0" cy="0" r={LOCH - FUGE / 2} />
      <path
        className={`sonne-seg sonne-${wurzel.status} sonne-ring${wStil.kenn}`}
        style={wStil.style}
        d={sektor(w0 + FUGE / 2, w1 - FUGE / 2, 0, 2 * Math.PI)}
        fillRule="evenodd"
      >
        <title>{`${wurzel.name}: ${statusText[wurzel.status]}${wurzel.kennfarbe ? ` · ${wurzel.kennfarbe}` : ""}`}</title>
      </path>
      {props.mitte === "marke" ? (
        <g aria-hidden="true">
          <Zeichen x={-55} y={-58} width={110} height={62} />
          <text className="sonne-mitte sonne-wortmarke" x="0" y="34" textAnchor="middle" dominantBaseline="middle">
            <tspan className="sonne-wortmarke-open">Open</tspan>Wacht
          </text>
        </g>
      ) : (
        <text className="sonne-mitte" x="0" y="0" textAnchor="middle" dominantBaseline="middle"
          style={mitteText && mitteText.schrift < 26 ? { fontSize: `${mitteText.schrift.toFixed(1)}px` } : undefined}
        >
          {mitteText?.text ?? ""}
        </text>
      )}
      {segmente.map((s, i) => {
        const [r0, r1] = band(r, s);
        const neu = props.neu.has(s.schluessel) || (s.mitglieder?.some((m) => props.neu.has(m)) ?? false);
        const st = segmentStil(s.farbe);
        const wo = s.pfad.slice(1).join(" › ");
        const geraete = s.zahl === 1 ? "1 Gerät" : `${s.zahl} Geräte`;
        const was = !s.zahl ? statusText[s.status] : s.gemischt ? `${geraete} mit Problem, schlimmster Zustand ${statusText[s.status]}` : `${geraete} ${statusText[s.status]}`;
        return (
          <path
            key={s.schluessel + i}
            className={`sonne-seg sonne-${s.status}${s.blatt ? "" : " sonne-ring"}${neu ? " sonne-neu" : ""}${st.kenn}`}
            style={st.style}
            d={sektor(r0, r1, s.a0, s.a1)}
            fillRule="evenodd"
          >
            <title>{`${wo}: ${was}${s.kennfarbe ? ` · ${s.kennfarbe}` : ""}`}</title>
          </path>
        );
      })}
      <g className="sonne-texte" aria-hidden="true">
        {segmente.map((s, i) => {
          const [r0, aussen] = band(r, s);
          const am = (s.a0 + s.a1) / 2;
          const st = segmentStil(s.farbe);
          const cls = `sonne-text sonne-text-${s.status}${s.blatt ? "" : " sonne-text-ring"}${st.kenn}`;
          // Zustandsform an der Außenkante, die Schrift rückt nach innen
          const g = formPlatz(s, aussen);
          const r1 = g ? aussen - FORM_RAND - g - FORM_RAND / 2 : aussen;
          const [fx, fy] = punkt(aussen - FORM_RAND - g / 2, am).split(" ").map(Number) as [number, number];
          const form = g ? <Form key={s.schluessel + i + "f"} status={s.status} x={fx} y={fy} g={g} className={`sonne-form sonne-text-${s.status}${st.kenn}`} style={st.style} /> : null;
          const b = beschriften(s, r0, r1, props.alleNamen ? MIN_SCHRIFT_NAMEN : props.dicht ? MIN_SCHRIFT_DICHT : MIN_SCHRIFT, s.form ? MAX_SCHRIFT_LAUT : MAX_SCHRIFT);
          if (!b) return form;
          const mitte = (r0 + r1) / 2;
          if (b.art === "radial") {
            const links = am > Math.PI;
            const drehung = grad(am) + (links ? 90 : -90);
            const [x, y] = punkt(mitte, am).split(" ");
            return (
              <g key={s.schluessel + i}>
                <text
                  className={cls}
                  style={st.style}
                  fontSize={b.schrift.toFixed(1)}
                  textAnchor="middle"
                  dy="0.35em"
                  transform={`translate(${x} ${y}) rotate(${drehung.toFixed(2)})`}
                >
                  {b.text}
                </text>
                {form}
              </g>
            );
          }
          // tangential: Bogen in Leserichtung, unten rückwärts
          const halb = Math.min(s.a1 - s.a0, Math.PI) / 2;
          const unten = am > Math.PI / 2 && am < (3 * Math.PI) / 2;
          const von = unten ? am + halb : am - halb;
          const bis = unten ? am - halb : am + halb;
          const pid = `${id}-b${i}`;
          return (
            <g key={s.schluessel + i}>
              <path id={pid} d={`M ${punkt(mitte, von)} A ${mitte} ${mitte} 0 0 ${unten ? 0 : 1} ${punkt(mitte, bis)}`} fill="none" />
              <text className={cls} style={st.style} fontSize={b.schrift.toFixed(1)} dy="0.35em">
                <textPath href={`#${pid}`} startOffset="50%" textAnchor="middle">
                  {b.text}
                </textPath>
              </text>
              {form}
            </g>
          );
        })}
      </g>
    </svg>
  );
}

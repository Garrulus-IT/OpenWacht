// SPDX-License-Identifier: AGPL-3.0-only

// Aufteilung der Wandanzeige „Lageplan“ (1.0.21), ohne React, damit sie sich
// mit node --test prüfen lässt (werkzeuge/lageplan.test.ts).
//
// Platz bekommt ein Raum nach Inhalt: Jeder Raum braucht eine Fläche für
// Kopf, Probleme und Punkte (Bedarf); die Breite im Raum der Reihe und die
// Höhe der Reihe folgen diesem Bedarf. Die Zahl der Reihen wählt reihen() so,
// dass möglichst nichts verdeckt bleibt. Im Raum stehen die Probleme zuerst;
// was nicht passt, fasst „+ n weitere“ zusammen (verdeckt()).

import type { AnzeigeKnoten, AnzeigeStatus } from "./api";

export const RANG: Record<AnzeigeStatus, number> = { crit: 0, quittiert: 1, warn: 2, unknown: 3, wartung: 4, ok: 5 };
export const istProblem = (s: AnzeigeStatus) => RANG[s] < 4;

// Was die Aufteilung von einem Ort braucht.
export interface RaumInhalt {
  name: string;
  geraete: AnzeigeKnoten[];
  // auffällige Geräte, schlimmste zuerst
  probleme: AnzeigeKnoten[];
}

// Bedarf in Flächeneinheiten (etwa Quadrat-em der Wand): Kopf, ein Feld je
// Problem (etwa 17 × 5,2 em mit Abstand), ein Punkt je ruhigem Gerät
// (2,75 × 2,75 em).
export const BEDARF = { kopf: 60, problem: 100, punkt: 8 } as const;

export function bedarf(o: Pick<RaumInhalt, "geraete" | "probleme">): number {
  return BEDARF.kopf + o.probleme.length * BEDARF.problem + (o.geraete.length - o.probleme.length) * BEDARF.punkt;
}

// teilen verteilt die Orte in fester Reihenfolge auf `zahl` Reihen mit etwa
// gleichem Bedarf. Die Höhe einer Reihe folgt der Summe ihres Bedarfs.
function teilen<T extends RaumInhalt>(liste: T[], zahl: number): T[][] {
  const summe = liste.reduce((s, o) => s + bedarf(o), 0);
  const out: T[][] = [];
  let akt: T[] = [];
  let voll = 0;
  liste.forEach((o, i) => {
    akt.push(o);
    voll += bedarf(o);
    const rest = liste.length - i - 1;
    const offen = zahl - out.length - 1;
    if (offen > 0 && (voll >= (summe / zahl) * (out.length + 1) || rest <= offen)) {
      out.push(akt);
      akt = [];
    }
  });
  if (akt.length > 0) out.push(akt);
  return out;
}

// Maße in em der Wand, wie in styles.css (Lageplan).
const MASS = { abstand: 1, kopf: 2.98 + 1.5, problemBreite: 17, problemHoehe: 5.2, punkt: 2, luecke: 0.75, spalte: 1.5 };

// mindestHoehe einer Reihe in em: Kopf und eine Zeile Punkte, mit einem
// Problem im Raum dazu ein Problemfeld.
export function mindestHoehe(reihe: Pick<RaumInhalt, "probleme">[]): number {
  return Math.ceil(MASS.kopf + (reihe.some((o) => o.probleme.length > 0) ? MASS.problemHoehe + MASS.luecke : 0) + MASS.punkt + 0.5);
}

// Fläche des Lageplans in Pixeln und die Größe eines em der Wand.
export interface Flaeche {
  breite: number;
  hoehe: number;
  em: number;
}

// verborgen schätzt für eine Aufteilung, wie viele Probleme und ruhige
// Geräte nicht in ihren Raum passen würden, und wie weit die Fläche eines
// Raums von seinem Bedarf abweicht. Kleiner ist besser.
export function verborgen<T extends RaumInhalt>(rs: T[][], f: Flaeche): number {
  const em = f.em;
  const summe = rs.flat().reduce((s, o) => s + bedarf(o), 0);
  const hoeheFrei = f.hoehe - (rs.length - 1) * MASS.abstand * em;
  // Passen die Reihen schon mit ihrer Mindesthöhe nicht untereinander, fiele
  // eine ganze Reihe unten heraus: nie wählen.
  const mindestens = rs.reduce((s, r) => s + mindestHoehe(r) * em, 0);
  let wert = mindestens > hoeheFrei + 0.5 ? 1e9 : 0;
  for (const reihe of rs) {
    const h = Math.max(mindestHoehe(reihe) * em, (hoeheFrei * reihe.reduce((s, o) => s + bedarf(o), 0)) / summe);
    const frei = f.breite - (reihe.length - 1) * MASS.abstand * em;
    // Breiten wie flex-grow mit Mindestbreite für den Namen.
    const raeume = reihe.map((o) => ({ o, bed: bedarf(o), mind: Math.min(namenBreite(o.name) * em, frei / reihe.length), breite: 0, fest: false }));
    let rest = frei;
    for (let runde = 0; runde < raeume.length; runde++) {
      const offen = raeume.filter((r) => !r.fest);
      const g = offen.reduce((s, r) => s + r.bed, 0);
      const zuKlein = offen.filter((r) => (rest * r.bed) / g < r.mind);
      if (zuKlein.length === 0) {
        for (const r of offen) r.breite = (rest * r.bed) / g;
        break;
      }
      for (const r of zuKlein) {
        r.breite = r.mind;
        r.fest = true;
        rest -= r.mind;
      }
    }
    for (const { o, bed, breite } of raeume) {
      const innenB = breite - 2 * em;
      let innenH = h - MASS.kopf * em;
      // Schmaler als ein Problemfeld: Probleme wären nicht lesbar, gelten als verdeckt.
      const spalten = Math.max(0, Math.floor((innenB + MASS.spalte * em) / ((MASS.problemBreite + MASS.spalte) * em)));
      const pz = Math.max(0, Math.floor((innenH + MASS.luecke * em) / ((MASS.problemHoehe + MASS.luecke) * em)));
      const p = o.probleme.length;
      const pSicht = Math.min(p, pz * spalten);
      innenH -= (spalten > 0 ? Math.ceil(pSicht / spalten) : 0) * (MASS.problemHoehe + MASS.luecke) * em;
      const punkteJeZeile = Math.max(1, Math.floor((innenB + MASS.luecke * em) / ((MASS.punkt + MASS.luecke) * em)));
      const punktZeilen = Math.max(0, Math.floor((innenH + MASS.luecke * em) / ((MASS.punkt + MASS.luecke) * em)));
      const q = o.geraete.length - p;
      const qSicht = pSicht < p ? 0 : Math.min(q, punktZeilen * punkteJeZeile);
      const soll = (f.breite * f.hoehe * bed) / summe;
      const gekuerzt = breite + 0.5 < namenBreite(o.name) * em ? 50 : 0;
      wert += (p - pSicht) * 1000 + (q - qSicht) * 10 + gekuerzt + Math.abs(Math.log((breite * h) / soll));
    }
  }
  return wert;
}

// namenBreite: Platz für Name und Zahl im Kopf eines Raums, in em der Wand
// (wie --wa-name-breite in styles.css).
function namenBreite(name: string): number {
  return Math.min(name.length, 24) * 0.58 * 1.9375 + 3 * 1.5625 + 0.75 + 2;
}

// reihen wählt 1 bis 4 Reihen. Mit bekannter Fläche die Aufteilung, bei der
// am wenigsten verdeckt bleibt; sonst nach der Zahl der Orte.
export function reihen<T extends RaumInhalt>(liste: T[], f?: Flaeche): T[][] {
  const grob = Math.min(4, Math.max(1, Math.round(Math.sqrt(liste.length / 2))));
  if (!f || f.breite <= 0 || f.hoehe <= 0 || f.em <= 0) return teilen(liste, grob);
  let beste = teilen(liste, grob);
  let besterWert = verborgen(beste, f);
  for (let zahl = 1; zahl <= Math.min(4, liste.length); zahl++) {
    const rs = teilen(liste, zahl);
    const w = verborgen(rs, f);
    if (w < besterWert - 1e-9) {
      beste = rs;
      besterWert = w;
    }
  }
  return beste;
}

// reihenfolge: was ein Raum zeigt, in dieser Folge: Probleme nach Schwere,
// dann die ruhigen Geräte (Wartung, OK) an ihrem Platz.
export function reihenfolge(o: Pick<RaumInhalt, "geraete" | "probleme">): AnzeigeKnoten[] {
  return [...o.probleme, ...o.geraete.filter((g) => !istProblem(g.status))];
}

// verdeckt: Zahl, Zahl der Probleme und schlimmster Zustand der Geräte, die
// nach den ersten `sichtbar` nicht mehr in den Raum passen; null, wenn alle
// passen.
export function verdeckt(folge: AnzeigeKnoten[], sichtbar: number): { zahl: number; probleme: number; status: AnzeigeStatus } | null {
  const rest = folge.slice(Math.max(0, sichtbar));
  if (rest.length === 0) return null;
  const status = rest.reduce<AnzeigeStatus>((s, g) => (RANG[g.status] < RANG[s] ? g.status : s), "ok");
  return { zahl: rest.length, probleme: rest.filter((g) => istProblem(g.status)).length, status };
}

// passend: wie viele Felder in die Fläche passen. Die Felder stehen in
// Lesefolge; das erste, das unten herausragt, beendet die Zählung.
export function passend(unterkanten: number[], grenze: number): number {
  const i = unterkanten.findIndex((u) => u > grenze + 0.5);
  return i < 0 ? unterkanten.length : i;
}

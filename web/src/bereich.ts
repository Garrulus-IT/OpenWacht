// SPDX-License-Identifier: AGPL-3.0-only

// Der Bereich, den die Reiter Hosts, Checks und Alarmierung zeigen: der im
// Kopf gewählte Mandant und, wenn gewünscht, alle Mandanten darunter.
//
// Die Listen der API liefern ohne Filter alles, was der Benutzer sehen darf
// (Row-Level Security in der Datenbank). Die Oberfläche grenzt das nur noch
// auf den Bereich ein; sie erweitert nie, was die Zentrale herausgibt.

import type { Mandant, Rolle } from "./api";

export interface Bereich {
  // gewählter Mandant; neue Hosts, Checks und Kanäle landen hier
  mandant: Mandant;
  // IDs im Bereich (der gewählte Mandant und ggf. alle darunter)
  ids: Set<string>;
  nachId: Map<string, Mandant>;
  // Mehr als ein Mandant im Bereich: Zeilen zeigen ihren Mandanten.
  mehrere: boolean;
}

export function kinderVon(mandanten: Mandant[]) {
  const k = new Map<string, Mandant[]>();
  for (const m of mandanten) {
    if (!m.uebergeordnet_id) continue;
    const liste = k.get(m.uebergeordnet_id) ?? [];
    liste.push(m);
    k.set(m.uebergeordnet_id, liste);
  }
  for (const liste of k.values()) liste.sort((a, b) => a.name.localeCompare(b.name, "de"));
  return k;
}

// Wurzeln aus Sicht des Benutzers: Knoten, deren Eltern er nicht sieht.
export function wurzeln(ms: Mandant[]) {
  const ids = new Set(ms.map((m) => m.id));
  return ms.filter((m) => m.uebergeordnet_id === null || !ids.has(m.uebergeordnet_id)).sort((a, b) => a.name.localeCompare(b.name, "de"));
}

// Mandanten in Baumreihenfolge mit Tiefe, für Auswahllisten.
export function baumReihe(ms: Mandant[]): { m: Mandant; tiefe: number }[] {
  const kinder = kinderVon(ms);
  const out: { m: Mandant; tiefe: number }[] = [];
  const besuchen = (m: Mandant, tiefe: number) => {
    out.push({ m, tiefe });
    for (const k of kinder.get(m.id) ?? []) besuchen(k, tiefe + 1);
  };
  for (const w of wurzeln(ms)) besuchen(w, 0);
  return out;
}

export function bereichFuer(ms: Mandant[], id: string, mitUnter: boolean): Bereich | null {
  const nachId = new Map(ms.map((m) => [m.id, m]));
  const mandant = nachId.get(id);
  if (!mandant) return null;
  const ids = new Set([id]);
  if (mitUnter) {
    const kinder = kinderVon(ms);
    const offen = [id];
    while (offen.length) {
      for (const k of kinder.get(offen.pop()!) ?? []) {
        if (!ids.has(k.id)) {
          ids.add(k.id);
          offen.push(k.id);
        }
      }
    }
  }
  return { mandant, ids, nachId, mehrere: ids.size > 1 };
}

export function rolleIn(b: Bereich, mandantId: string): Rolle | "" {
  return b.nachId.get(mandantId)?.rolle ?? "";
}

// Hosts und Checks pflegen dürfen Admins und Operatoren.
export function darfPflegen(b: Bereich, mandantId: string) {
  const r = rolleIn(b, mandantId);
  return r === "admin" || r === "operator";
}

export function mandantName(b: Bereich, mandantId: string) {
  return b.nachId.get(mandantId)?.name ?? "";
}

// Übergeordnete Mandanten (nächster zuerst), soweit der Benutzer sie sieht.
export function vorfahren(nachId: Map<string, Mandant>, id: string): Mandant[] {
  const out: Mandant[] = [];
  let cur = nachId.get(id)?.uebergeordnet_id ?? null;
  for (let n = 0; cur && n < 64; n++) {
    const m = nachId.get(cur);
    if (!m) break;
    out.push(m);
    cur = m.uebergeordnet_id;
  }
  return out;
}

// Gruppe, in der ein Gerät in diesem Bereich steht (1.0.19): Steht es
// zusätzlich in einer Gruppe eines übergeordneten Mandanten, der im Bereich
// liegt, gilt die des obersten davon; sonst seine eigene. So steht es in
// Ansichten ab dem übergeordneten Mandanten dort und nur einmal.
export function wirksameGruppe(
  g: { mandant_id: string; gruppe_id: string | null; gruppen_oben?: { mandant_id: string; gruppe_id: string }[] },
  b: Bereich,
  gruppen: Set<string>,
): string | null {
  const oben = (g.gruppen_oben ?? []).filter((l) => b.ids.has(l.mandant_id) && gruppen.has(l.gruppe_id));
  if (oben.length === 0) return g.gruppe_id;
  const tiefe = (id: string) => vorfahren(b.nachId, id).filter((m) => b.ids.has(m.id)).length;
  return oben.reduce((a, l) => (tiefe(l.mandant_id) < tiefe(a.mandant_id) ? l : a)).gruppe_id;
}

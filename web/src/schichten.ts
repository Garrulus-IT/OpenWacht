// SPDX-License-Identifier: AGPL-3.0-only

// Modell des Schichtenplans (1.0.17): Jedes Gerät steht in einer festen
// Spalte (Internet, Kern, Verteilung, Access, Endgeräte), jeder Mandant im
// Bereich ist ein Band. Die Spalte kommt aus dem Feld „Ebene“ am Gerät oder,
// ohne Angabe, aus der Tiefe ab der Wurzel. Wurzel ist ein Gerät mit Ebene
// „Internet“, sonst je Mandant das Gerät, von dem die meisten anderen
// abhängen, sonst der Switch mit den meisten LLDP-Nachbarn.
//
// Jedes Gerät hat einen Hauptweg nach oben (Elterngerät im Plan): zuerst
// „hängt ab von“, sonst der LLDP-Nachbar, der der Wurzel am nächsten ist.
//
// Ursachen: dieselbe Regel wie die Alarmunterdrückung (ausgefallenes Gerät,
// hinter dem andere ruhen) und zusätzlich ein überwachter Port im Zustand
// down, an dem laut zuletzt gesehenem LLDP ein Gerät aus OpenWacht hing.

import type { Geraet, GeraetEbene, Sensor, Snmp, SnmpSchnittstelle } from "./api";
import { rang, type Anzeige } from "./Checks";
import { finder, netz } from "./Netzbild";
import { istSwitch, portBezeichnung } from "./PortBild";

export type Stand = Anzeige | "wartung" | "best";

export const ebenen: GeraetEbene[] = ["internet", "kern", "verteilung", "access", "endgeraet"];

export const ebeneText: Record<GeraetEbene, string> = {
  internet: "Internet",
  kern: "Kern",
  verteilung: "Verteilung",
  access: "Access",
  endgeraet: "Endgeräte",
};

// Einzahl für Satz und Seitenfeld
export const ebeneEinzeln: Record<GeraetEbene, string> = {
  internet: "Übergang ins Internet",
  kern: "Kern",
  verteilung: "Verteilung",
  access: "Access",
  endgeraet: "Endgerät",
};

// ruhig: Zustand ohne Problem (für Bündel und eingeklappte Bänder)
export function ruhig(s: Stand) {
  return s === "ok" || s === "neu" || s === "pause" || s === "wartung";
}

// standVon: schlimmster Zustand der Sensoren; Wartung vor allem anderen;
// kritisch mit lauter bestätigten Alarmen gilt als bestätigt.
export function standVon(g: Geraet, sensoren: Sensor[]): Stand {
  if (g.wartung) return "wartung";
  if (sensoren.length === 0) return "neu";
  const s = sensoren.map((x) => x.status as Anzeige).reduce((a, b) => (rang[b] < rang[a] ? b : a));
  if (s === "crit" && sensoren.filter((x) => x.status === "crit").every((x) => x.alarm?.bestaetigt_am)) return "best";
  return s;
}

export interface PlanGeraet {
  g: Geraet;
  stand: Stand;
  // schlimmster Sensor (für den Antwortsatz), falls einer ein Problem hat
  sensor?: Sensor;
  ebene: GeraetEbene;
  // von Hand gesetzt (Feld „Ebene“) oder automatisch
  vonHand: boolean;
  // Spalte im Bild 0 … 3 (Endgeräte stehen als Zeichen in der Zeile davor)
  spalte: number;
  eltern: string | null;
  // Elterngerät kommt aus LLDP, nicht aus „hängt ab von“
  ausLldp: boolean;
  kinder: string[];
  // Port an diesem Gerät zum Elterngerät und Port dort (aus LLDP), falls bekannt
  portHier?: string;
  portDort?: string;
  // weitere Verbindungen nach oben (Redundanz), nur gezählt
  weitere: number;
  quelle?: Snmp;
  // Switch: hat Kinder oder mindestens 8 physische Ports und ist kein Rechner
  switch: boolean;
}

export interface Ursache {
  // Gerät hinter der Bruchstelle (das Achteck sitzt an seiner Verbindung nach oben)
  id: string;
  // Text nach dem Namen: „Port 12 an sw-vert-3 down“ oder „Ping kritisch“
  grund: string;
  seit: string | null;
  folgen: string[];
  // Folgen ohne „hängt ab von“: deren Alarme ruhen nicht
  ohneRuhe: number;
  // Port-Ursache: Switch und Port, an dem die Verbindung fehlt
  an?: { id: string; port: string; index: number };
}

export interface Zeile {
  // Gerät in der Zeile (Spalte 0 … 3); bei einem Bündel das erste
  id: string;
  // Bündel ruhiger Switche: alle IDs
  buendel?: string[];
  // Zeile nur für die Endgeräte eines Geräts, das auch Switche darunter hat
  nurEndgeraete?: boolean;
}

export interface Band {
  mandant: string;
  // Knoten mit ihrer Lage im Gitter: erste Zeile und Zahl der Zeilen
  zeilen: Zeile[];
  lage: Map<string, { zeile: number; spanne: number }>;
  // Geräte ohne bekannte Verbindung
  ohne: string[];
  geraete: number;
  ruhig: boolean;
}

export interface Plan {
  knoten: Map<string, PlanGeraet>;
  // Endgeräte je Gerät der Zeile (flach: auch Endgeräte hinter Endgeräten)
  endgeraete: Map<string, string[]>;
  ursachen: Ursache[];
  // Gerät → Ursache, wegen der es ruht (Folgen) oder die es ist
  folgeVon: Map<string, Ursache>;
  ursacheVon: Map<string, Ursache>;
  spalten: number[];
  baender: Band[];
  leer: boolean;
}

function nachName(a: Geraet, b: Geraet) {
  return a.name.localeCompare(b.name, "de", { numeric: true });
}

// portName: „Port 12“ für ein Gerät mit Bild der Ports, sonst der Name der Schnittstelle
export function portName(ifs: SnmpSchnittstelle[], index: number) {
  const nr = portBezeichnung(ifs, index);
  if (nr) return `Port ${nr}`;
  return ifs.find((i) => i.index === index)?.name ?? `Index ${index}`;
}

export function plan(
  geraete: Geraet[],
  sensoren: Sensor[],
  quellen: Snmp[],
  mandanten: string[],
  offen: { buendel: Set<string>; baender: Set<string>; gewaehlt: string | null },
): Plan {
  const nachId = new Map(geraete.map((g) => [g.id, g]));
  const jeGeraet = new Map<string, Sensor[]>();
  for (const s of sensoren) if (nachId.has(s.geraet_id)) jeGeraet.set(s.geraet_id, [...(jeGeraet.get(s.geraet_id) ?? []), s]);
  const quelleVon = new Map(quellen.filter((q) => nachId.has(q.geraet_id)).map((q) => [q.geraet_id, q]));
  const n = netz(geraete, quellen);

  // Nachbarn aus LLDP (ungerichtet) und aus „hängt ab von“
  const nachbarn = new Map<string, Set<string>>();
  const verbinde = (a: string, b: string) => {
    if (!nachbarn.has(a)) nachbarn.set(a, new Set());
    if (!nachbarn.has(b)) nachbarn.set(b, new Set());
    nachbarn.get(a)!.add(b);
    nachbarn.get(b)!.add(a);
  };
  const kante = new Map<string, { hier: string[]; dort: string[] }>();
  for (const k of n.kanten) {
    verbinde(k.a, k.b);
    kante.set(`${k.a}|${k.b}`, { hier: k.portsA, dort: k.portsB });
    kante.set(`${k.b}|${k.a}`, { hier: k.portsB, dort: k.portsA });
  }
  // Verbindungen an Ports, die gerade down sind: Der Nachbar meldet sich per
  // LLDP nicht mehr, gehört aber weiter an diese Stelle im Plan.
  const findeZuletzt = finder(geraete, quellen);
  for (const q of quellen) {
    const m = q.messwerte;
    if (!m?.lldp_zuletzt || !nachId.has(q.geraet_id)) continue;
    for (const r of m.lldp_zuletzt) {
      const i = m.schnittstellen.find((x) => x.index === r.index);
      const ziel = findeZuletzt(r.name);
      if (!i || i.status === "up" || !ziel || ziel === q.geraet_id || kante.has(`${q.geraet_id}|${ziel}`)) continue;
      verbinde(q.geraet_id, ziel);
      const port = portName(m.schnittstellen, r.index);
      kante.set(`${q.geraet_id}|${ziel}`, { hier: [port], dort: r.port ? [r.port] : [] });
      kante.set(`${ziel}|${q.geraet_id}`, { hier: r.port ? [r.port] : [], dort: [port] });
    }
  }
  const abhaengige = new Map<string, string[]>();
  for (const g of geraete) {
    if (g.abhaengig_von && nachId.has(g.abhaengig_von)) {
      verbinde(g.id, g.abhaengig_von);
      abhaengige.set(g.abhaengig_von, [...(abhaengige.get(g.abhaengig_von) ?? []), g.id]);
    }
  }
  const leer = nachbarn.size === 0;

  // Wurzeln: von Hand „Internet“; sonst je Mandant der Wurzelbaum mit den
  // meisten Abhängigen, sonst der Knoten mit den meisten Nachbarn.
  const zahlUnter = (id: string, besucht = new Set<string>()): number => {
    if (besucht.has(id)) return 0;
    besucht.add(id);
    return (abhaengige.get(id) ?? []).reduce((s, c) => s + 1 + zahlUnter(c, besucht), 0);
  };
  const wurzeln = new Set(geraete.filter((g) => g.ebene === "internet").map((g) => g.id));
  const erreichbar = () => {
    const r = new Set(wurzeln);
    const stapel = [...wurzeln];
    while (stapel.length > 0) {
      for (const x of nachbarn.get(stapel.pop()!) ?? []) {
        if (!r.has(x)) {
          r.add(x);
          stapel.push(x);
        }
      }
    }
    return r;
  };
  // Mandanten der Reihe nach (der gewählte zuerst): Ein Mandant, dessen Netz
  // schon an einer Wurzel hängt (z. B. Switch eines Standorts am Kern des
  // Obermandanten), bekommt keine eigene.
  for (const m of mandanten) {
    const eigene = geraete.filter((g) => g.mandant_id === m && nachbarn.has(g.id));
    const r = erreichbar();
    if (eigene.length === 0 || eigene.some((g) => r.has(g.id))) continue;
    const baum = eigene
      .filter((g) => !g.abhaengig_von || !nachId.has(g.abhaengig_von))
      .map((g) => ({ g, z: zahlUnter(g.id) }))
      .filter((x) => x.z > 0)
      .sort((a, b) => b.z - a.z || nachName(a.g, b.g));
    const kandidat =
      baum[0]?.g ?? eigene.slice().sort((a, b) => (nachbarn.get(b.id)?.size ?? 0) - (nachbarn.get(a.id)?.size ?? 0) || nachName(a, b))[0];
    if (kandidat) wurzeln.add(kandidat.id);
  }
  // Teile ohne Verbindung zu einer Wurzel (z. B. ein Hypervisor mit seinen
  // VMs): je Teil eine eigene Wurzel, die aber nicht als Internet gilt.
  const nebenWurzeln = new Set<string>();
  for (let r = erreichbar(); ; r = erreichbar()) {
    const rest = geraete.filter((g) => nachbarn.has(g.id) && !r.has(g.id));
    if (rest.length === 0) break;
    const teil = new Set<string>([rest[0]!.id]);
    const stapel = [rest[0]!.id];
    while (stapel.length > 0) {
      for (const x of nachbarn.get(stapel.pop()!) ?? []) {
        if (!teil.has(x)) {
          teil.add(x);
          stapel.push(x);
        }
      }
    }
    const im = geraete.filter((g) => teil.has(g.id));
    const w =
      im
        .filter((g) => !g.abhaengig_von || !nachId.has(g.abhaengig_von))
        .sort((a, b) => zahlUnter(b.id) - zahlUnter(a.id) || (nachbarn.get(b.id)?.size ?? 0) - (nachbarn.get(a.id)?.size ?? 0) || nachName(a, b))[0] ?? im[0]!;
    wurzeln.add(w.id);
    nebenWurzeln.add(w.id);
  }

  // Tiefe: Breitensuche ab allen Wurzeln
  const tiefe = new Map<string, number>();
  let welle = [...wurzeln].filter((id) => nachbarn.has(id) || nachId.has(id));
  for (const id of welle) tiefe.set(id, 0);
  while (welle.length > 0) {
    const naechste: string[] = [];
    for (const id of welle) {
      for (const x of [...(nachbarn.get(id) ?? [])].sort((a, b) => nachName(nachId.get(a)!, nachId.get(b)!))) {
        if (!tiefe.has(x)) {
          tiefe.set(x, tiefe.get(id)! + 1);
          naechste.push(x);
        }
      }
    }
    welle = naechste;
  }

  // Elterngerät im Plan: „hängt ab von“, sonst der LLDP-Nachbar mit der kleinsten Tiefe
  const eltern = new Map<string, { id: string; lldp: boolean }>();
  for (const g of geraete) {
    if (wurzeln.has(g.id) || !nachbarn.has(g.id)) continue;
    if (g.abhaengig_von && nachId.has(g.abhaengig_von)) eltern.set(g.id, { id: g.abhaengig_von, lldp: false });
  }
  const kreis = (id: string, kandidat: string) => {
    let x: string | undefined = kandidat;
    for (let i = 0; x && i < 10_000; i++) {
      if (x === id) return true;
      x = eltern.get(x)?.id;
    }
    return false;
  };
  for (const g of geraete) {
    if (wurzeln.has(g.id) || eltern.has(g.id) || !nachbarn.has(g.id)) continue;
    const t = tiefe.get(g.id);
    if (t === undefined) continue;
    const wahl = [...(nachbarn.get(g.id) ?? [])]
      .filter((x) => (tiefe.get(x) ?? Infinity) < t && !kreis(g.id, x))
      .sort((a, b) => tiefe.get(a)! - tiefe.get(b)! || nachName(nachId.get(a)!, nachId.get(b)!))[0];
    if (wahl) eltern.set(g.id, { id: wahl, lldp: true });
  }
  // nur Eltern, die selbst im Plan stehen (Wurzel oder mit Eltern)
  for (const [id, e] of [...eltern]) if (!wurzeln.has(e.id) && !eltern.has(e.id)) eltern.delete(id);
  const kinder = new Map<string, string[]>();
  for (const [id, e] of eltern) kinder.set(e.id, [...(kinder.get(e.id) ?? []), id]);

  // Knoten mit Ebene
  const knoten = new Map<string, PlanGeraet>();
  const stufe = (id: string) => {
    let t = 0;
    for (let x = eltern.get(id)?.id; x && t < 10_000; x = eltern.get(x)?.id) t++;
    return t;
  };
  const imPlan = geraete.filter((g) => wurzeln.has(g.id) || eltern.has(g.id));
  for (const g of imPlan) {
    const sens = jeGeraet.get(g.id) ?? [];
    const q = quelleVon.get(g.id);
    const viele = q?.messwerte ? istSwitch(q.messwerte.system, q.messwerte.schnittstellen) : false;
    const hatKinder = (kinder.get(g.id) ?? []).length > 0;
    const sw = viele || (hatKinder && g.ebene !== "endgeraet");
    let ebene: GeraetEbene;
    if (g.ebene) ebene = g.ebene;
    else if (wurzeln.has(g.id) && !nebenWurzeln.has(g.id)) ebene = "internet";
    else if (nebenWurzeln.has(g.id)) ebene = sw ? "kern" : "access";
    else if (!sw) ebene = "endgeraet";
    else ebene = (["internet", "kern", "verteilung", "access"] as const)[Math.min(stufe(g.id), 3)]!;
    const e = eltern.get(g.id);
    const k = e ? kante.get(`${g.id}|${e.id}`) : undefined;
    const schlimm = sens.filter((s) => s.status !== "ok" && s.status !== "pause").sort((a, b) => rang[a.status as Anzeige] - rang[b.status as Anzeige])[0];
    knoten.set(g.id, {
      g,
      stand: standVon(g, sens),
      sensor: schlimm,
      ebene,
      vonHand: !!g.ebene,
      spalte: 0,
      eltern: e?.id ?? null,
      ausLldp: e?.lldp ?? false,
      kinder: (kinder.get(g.id) ?? []).slice().sort((a, b) => nachName(nachId.get(a)!, nachId.get(b)!)),
      portHier: k?.hier.join(", ") || undefined,
      portDort: k?.dort.join(", ") || undefined,
      weitere: [...(nachbarn.get(g.id) ?? [])].filter((x) => x !== e?.id && (tiefe.get(x) ?? Infinity) < (tiefe.get(g.id) ?? 0)).length,
      quelle: q,
      switch: sw,
    });
  }
  // Spalte: Ebene, aber immer rechts vom Elterngerät (Endgeräte stehen in der Zeile des Elterngeräts)
  const spalteVon = (id: string, tiefeRek = 0): number => {
    const k = knoten.get(id)!;
    if (k.spalte > 0 || tiefeRek > 10_000) return k.spalte;
    const eigene = Math.min(ebenen.indexOf(k.ebene), 3);
    const e = k.eltern ? knoten.get(k.eltern) : undefined;
    const s = e && e.ebene !== "endgeraet" ? Math.max(eigene, Math.min(spalteVon(e.g.id, tiefeRek + 1) + 1, 3)) : eigene;
    k.spalte = s;
    return s;
  };
  for (const id of knoten.keys()) spalteVon(id);

  // Endgeräte flach je Gerät der Zeile: das nächste Elterngerät, das kein Endgerät ist
  const endgeraete = new Map<string, string[]>();
  const traeger = (id: string) => {
    let x = knoten.get(id)?.eltern ?? null;
    for (let i = 0; x && i < 10_000; i++) {
      if (knoten.get(x)!.ebene !== "endgeraet") return x;
      x = knoten.get(x)!.eltern;
    }
    return null;
  };
  for (const k of knoten.values()) {
    if (k.ebene !== "endgeraet") continue;
    const t = traeger(k.g.id);
    if (t) endgeraete.set(t, [...(endgeraete.get(t) ?? []), k.g.id]);
  }
  for (const l of endgeraete.values()) l.sort((a, b) => nachName(nachId.get(a)!, nachId.get(b)!));

  // Ursachen (a): ausgefallenes Gerät, hinter dem andere ruhen (Alarmunterdrückung)
  const ursachen = new Map<string, Ursache>();
  for (const g of geraete) {
    if (!g.nicht_erreichbar_wegen) continue;
    let x = g.abhaengig_von;
    for (let i = 0; x && i < 10_000; i++) {
      const v = nachId.get(x);
      if (!v) break;
      if (v.name === g.nicht_erreichbar_wegen) break;
      x = v.abhaengig_von;
    }
    const v = x ? nachId.get(x) : undefined;
    if (!v) continue;
    const u = ursachen.get(v.id) ?? { id: v.id, grund: "", seit: null, folgen: [], ohneRuhe: 0 };
    u.folgen.push(g.id);
    ursachen.set(v.id, u);
  }
  for (const u of ursachen.values()) {
    const k = knoten.get(u.id);
    const s = k?.sensor ?? (jeGeraet.get(u.id) ?? []).find((x) => x.status === "crit");
    u.grund = s ? `${s.name} kritisch` : "nicht erreichbar";
    u.seit = s?.seit ?? null;
  }
  // Ursachen (b): überwachter Port down, an dem zuletzt ein Gerät aus OpenWacht hing
  const finde = findeZuletzt;
  for (const q of quellen) {
    const m = q.messwerte;
    if (!m?.lldp_zuletzt || !nachId.has(q.geraet_id)) continue;
    for (const r of m.lldp_zuletzt) {
      const i = m.schnittstellen.find((x) => x.index === r.index);
      if (!i || !i.admin_an || i.status === "up" || !q.ueberwacht.includes(i.name)) continue;
      const ziel = finde(r.name);
      if (!ziel || ziel === q.geraet_id) continue;
      const port = portName(m.schnittstellen, r.index);
      const sw = nachId.get(q.geraet_id)!.name;
      const u = ursachen.get(ziel) ?? { id: ziel, grund: "", seit: null, folgen: [], ohneRuhe: 0 };
      u.an = { id: q.geraet_id, port, index: r.index };
      u.grund = `${port} an ${sw} down`;
      const seitS = i.seit_s;
      const seit = seitS !== undefined && m.erfasst ? new Date(Date.parse(m.erfasst) - seitS * 1000).toISOString() : r.gesehen;
      u.seit = seit;
      ursachen.set(ziel, u);
    }
  }
  // Folge ist, wer ohne die Ursache keinen Weg mehr zu einer Wurzel hat
  // (redundante Uplinks zählen), dazu, was die Datenbank als ruhend meldet.
  const hauptWurzeln = [...wurzeln].filter((w) => !nebenWurzeln.has(w));
  const erreicht = (ohne: string | null, ohneKante: string | null) => {
    const r = new Set<string>();
    const stapel = hauptWurzeln.filter((w) => w !== ohne);
    for (const w of stapel) r.add(w);
    while (stapel.length > 0) {
      const x = stapel.pop()!;
      for (const y of nachbarn.get(x) ?? []) {
        if (r.has(y) || y === ohne || `${x}|${y}` === ohneKante) continue;
        r.add(y);
        stapel.push(y);
      }
    }
    return r;
  };
  const basis = erreicht(null, null);
  const folgeVon = new Map<string, Ursache>();
  const ursacheVon = new Map<string, Ursache>();
  for (const u of ursachen.values()) {
    const ohne = erreicht(u.id, u.an ? `${u.an.id}|${u.id}` : null);
    const alle = new Set([...u.folgen, ...[...basis].filter((x) => !ohne.has(x))]);
    alle.delete(u.id);
    u.folgen = [...alle].sort((a, b) => nachName(nachId.get(a)!, nachId.get(b)!));
    u.ohneRuhe = u.folgen.filter((id) => !nachId.get(id)?.nicht_erreichbar_wegen).length;
    ursacheVon.set(u.id, u);
    for (const f of u.folgen) if (!folgeVon.has(f)) folgeVon.set(f, u);
  }
  // Ursache hinter einer anderen Ursache ist nur Folge
  const liste = [...ursachen.values()]
    .filter((u) => !folgeVon.has(u.id))
    .sort((a, b) => (b.seit ?? "").localeCompare(a.seit ?? "") || nachName(nachId.get(a.id)!, nachId.get(b.id)!));
  for (const u of [...ursacheVon.values()]) if (folgeVon.has(u.id)) ursacheVon.delete(u.id);

  const problem = (id: string) => {
    const k = knoten.get(id)!;
    return !ruhig(k.stand) || ursacheVon.has(id) || folgeVon.has(id) || (endgeraete.get(id) ?? []).some((e) => !ruhig(knoten.get(e)!.stand) || folgeVon.has(e));
  };

  // Bänder: je Mandant; darin Tiefensuche ab den Knoten, deren Elterngerät nicht im Band liegt
  const baender: Band[] = [];
  for (const m of mandanten) {
    const imBand = [...knoten.values()].filter((k) => k.g.mandant_id === m && k.ebene !== "endgeraet");
    const alle = geraete.filter((g) => g.mandant_id === m);
    const ohne = alle.filter((g) => !knoten.has(g.id)).map((g) => g.id);
    if (imBand.length === 0 && ohne.length === 0) continue;
    const zeilen: Zeile[] = [];
    const lage = new Map<string, { zeile: number; spanne: number }>();
    const legen = (id: string) => {
      const k = knoten.get(id)!;
      const start = zeilen.length;
      const sw = k.kinder.filter((c) => knoten.get(c)!.ebene !== "endgeraet" && knoten.get(c)!.g.mandant_id === m);
      const hatEnd = (endgeraete.get(id) ?? []).length > 0;
      if (sw.length === 0) zeilen.push({ id });
      else {
        if (hatEnd) zeilen.push({ id, nurEndgeraete: true });
        // ruhige Blätter in Folge bündeln (ab drei), außer das gewählte
        let lauf: string[] = [];
        const leeren = () => {
          if (lauf.length >= 3 && !offen.buendel.has(lauf[0]!)) {
            const z = zeilen.length;
            zeilen.push({ id: lauf[0]!, buendel: lauf });
            for (const x of lauf) lage.set(x, { zeile: z, spanne: 1 });
          } else for (const x of lauf) legen(x);
          lauf = [];
        };
        for (const c of sw) {
          const ck = knoten.get(c)!;
          const blatt = ck.kinder.every((x) => knoten.get(x)!.ebene === "endgeraet");
          if (blatt && !problem(c) && c !== offen.gewaehlt && !(endgeraete.get(c) ?? []).includes(offen.gewaehlt ?? "")) lauf.push(c);
          else {
            leeren();
            legen(c);
          }
        }
        leeren();
      }
      lage.set(id, { zeile: start, spanne: Math.max(1, zeilen.length - start) });
    };
    const anfang = imBand
      .filter((k) => !k.eltern || knoten.get(k.eltern)?.g.mandant_id !== m || knoten.get(k.eltern)?.ebene === "endgeraet")
      .sort((a, b) => a.spalte - b.spalte || nachName(a.g, b.g));
    for (const k of anfang) if (!lage.has(k.g.id)) legen(k.g.id);
    const ids = [...imBand.map((k) => k.g.id), ...imBand.flatMap((k) => endgeraete.get(k.g.id) ?? [])];
    baender.push({
      mandant: m,
      zeilen,
      lage,
      ohne,
      geraete: alle.length,
      ruhig: !ids.some(problem),
    });
  }
  const spalten = [...new Set([...knoten.values()].filter((k) => k.ebene !== "endgeraet").map((k) => k.spalte))].sort();
  return { knoten, endgeraete, ursachen: liste, folgeVon, ursacheVon, spalten, baender, leer };
}

// wegNachOben: Gerät, Elterngerät, … bis zur Wurzel
export function wegNachOben(p: Plan, id: string): PlanGeraet[] {
  const out: PlanGeraet[] = [];
  const besucht = new Set<string>();
  for (let x: string | null = id; x && !besucht.has(x); x = p.knoten.get(x)?.eltern ?? null) {
    besucht.add(x);
    const k = p.knoten.get(x);
    if (!k) break;
    out.push(k);
  }
  return out;
}

// dahinter: alle Geräte unter einem Gerät im Plan
export function dahinter(p: Plan, id: string): string[] {
  const out: string[] = [];
  const stapel = [...(p.knoten.get(id)?.kinder ?? [])];
  const besucht = new Set<string>([id]);
  while (stapel.length > 0) {
    const x = stapel.pop()!;
    if (besucht.has(x)) continue;
    besucht.add(x);
    out.push(x);
    stapel.push(...(p.knoten.get(x)?.kinder ?? []));
  }
  return out;
}

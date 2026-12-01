// SPDX-License-Identifier: AGPL-3.0-only

// Ansichten der Wandanzeige neben dem Sonnendiagramm (1.0.17): Lageplan,
// Plakat, Fokus und Relief. Welche eine Anzeige zeigt, wählt ein Admin je Anzeige.
//
// Gemeinsam: Ein „Ort“ ist ein Kind der Wurzel (Untermandant oder Gruppe)
// mit allen Geräten darunter, in der Reihenfolge der Zentrale. Die
// Reihenfolge ändert sich nicht mit dem Zustand, damit jeder Ort seinen
// festen Platz behält. Laut ist nur, was ein Problem hat; der Zustand steht
// immer als Form und Farbe (Corporate Design).

import type { AnzeigeKnoten, AnzeigeStatus } from "./api";
import { statusText } from "./Sonne";
import { vor } from "./zeit";
import { Zeichen } from "./Zeichen";

export type WandAnsichtArt = "lageplan" | "plakat" | "fokus" | "relief";

export function istWandAnsicht(a: string | undefined): a is WandAnsichtArt {
  return a === "lageplan" || a === "plakat" || a === "fokus" || a === "relief";
}

const RANG: Record<AnzeigeStatus, number> = { crit: 0, quittiert: 1, warn: 2, unknown: 3, wartung: 4, ok: 5 };
const istProblem = (s: AnzeigeStatus) => RANG[s] < 4;

export interface Ort {
  name: string;
  geraete: AnzeigeKnoten[];
  // auffällige Geräte, schlimmste zuerst, dann die neuesten
  probleme: AnzeigeKnoten[];
  status: AnzeigeStatus;
}

// orte zerlegt den Baum in Orte. Geräte ohne Gruppe direkt an der Wurzel
// bilden einen eigenen Ort am Ende.
export function orte(baum: AnzeigeKnoten): Ort[] {
  const sammeln = (k: AnzeigeKnoten, ziel: AnzeigeKnoten[]) => {
    if (k.art === "geraet") ziel.push(k);
    else for (const c of k.kinder ?? []) sammeln(c, ziel);
  };
  const roh: { name: string; geraete: AnzeigeKnoten[] }[] = [];
  const lose: AnzeigeKnoten[] = [];
  for (const c of baum.kinder ?? []) {
    if (c.art === "geraet") {
      lose.push(c);
      continue;
    }
    const g: AnzeigeKnoten[] = [];
    sammeln(c, g);
    if (g.length > 0) roh.push({ name: c.name, geraete: g });
  }
  if (lose.length > 0) roh.push({ name: roh.length > 0 ? "Ohne Gruppe" : baum.name, geraete: lose });
  return roh.map((o) => {
    const probleme = o.geraete.filter((g) => istProblem(g.status)).sort(nachSchwere);
    const wartung = o.geraete.some((g) => g.status === "wartung");
    return { ...o, probleme, status: probleme[0]?.status ?? (wartung && o.geraete.every((g) => g.status === "wartung") ? "wartung" : "ok") };
  });
}

function nachSchwere(a: AnzeigeKnoten, b: AnzeigeKnoten) {
  return RANG[a.status] - RANG[b.status] || (b.seit ?? "").localeCompare(a.seit ?? "") || a.name.localeCompare(b.name, "de");
}

function Form({ status, className }: { status: AnzeigeStatus; className?: string }) {
  return <span className={`signal wand-signal-${status}${className ? " " + className : ""}`} role="img" aria-label={statusText[status]} />;
}

function dauer(g: AnzeigeKnoten, jetzt: number) {
  return g.seit ? vor(g.seit, jetzt) : "";
}

function seitText(g: AnzeigeKnoten, jetzt: number) {
  if (!g.seit) return "";
  const t = new Date(g.seit).toLocaleTimeString("de-DE", { hour: "2-digit", minute: "2-digit" });
  return `seit ${t} (${vor(g.seit, jetzt)})`;
}

const anzahl = (n: number, eins: string, viele: string) => `${n} ${n === 1 ? eins : viele}`;

// --- Kopf -------------------------------------------------------------------

const ZAEHLER: AnzeigeStatus[] = ["crit", "quittiert", "warn", "unknown", "wartung", "ok"];

// Kopfzeile aller neuen Ansichten: Zeichen und Name wie in der Oberfläche,
// Name der Anzeige, Zahl der Geräte je Zustand. Uhr und Hinweise kommen von
// der Seite (children).
export function WandKopf({ baum, anzeige, children }: { baum: AnzeigeKnoten; anzeige: string; children?: React.ReactNode }) {
  const n: Record<AnzeigeStatus, number> = { ok: 0, warn: 0, crit: 0, quittiert: 0, unknown: 0, wartung: 0 };
  const gehe = (k: AnzeigeKnoten) => {
    if (k.art === "geraet") n[k.status] += 1;
    for (const c of k.kinder ?? []) gehe(c);
  };
  gehe(baum);
  return (
    <header className="wa-kopf">
      <div className="wortmarke wa-marke">
        <Zeichen className="zeichen" />
        <span>
          Open<span className="wortmarke-rest">Wacht</span>
        </span>
      </div>
      <p className="wa-anzeige">{anzeige}</p>
      <ul className="wa-zaehler" aria-label="Geräte nach Zustand">
        {ZAEHLER.filter((s) => n[s] > 0).map((s) => (
          <li key={s} className={istProblem(s) ? "wa-zahl" : "wa-zahl wa-zahl-leise"}>
            <Form status={s} />
            <span className="wa-zahl-wert">{n[s]}</span>
          </li>
        ))}
      </ul>
      {children}
    </header>
  );
}

// --- Lageplan ---------------------------------------------------------------

// Die Orte stehen als Räume in Reihen; die Breite eines Raums folgt der Zahl
// seiner Geräte. Jedes Gerät hat darin seinen festen Platz: ruhige als leiser
// Punkt, ein auffälliges als eigene Zeile mit großer Form an seiner Stelle.
function reihen(liste: Ort[]): Ort[][] {
  const zahl = Math.min(4, Math.max(1, Math.round(Math.sqrt(liste.length / 2))));
  const gewicht = (o: Ort) => o.geraete.length + 6 + o.probleme.length * 10;
  const summe = liste.reduce((s, o) => s + gewicht(o), 0);
  const out: Ort[][] = [];
  let akt: Ort[] = [];
  let voll = 0;
  liste.forEach((o, i) => {
    akt.push(o);
    voll += gewicht(o);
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

function Lageplan({ liste, jetzt }: { liste: Ort[]; jetzt: number }) {
  return (
    <div className="wa-lageplan">
      {reihen(liste).map((reihe, i) => (
        <div className="wa-reihe" key={i}>
          {reihe.map((o) => (
            <section
              key={o.name}
              className={o.probleme.length > 0 ? "wa-raum wa-raum-laut" : "wa-raum"}
              style={{ flexGrow: o.geraete.length + 6 + o.probleme.length * 10 }}
              aria-label={o.name}
            >
              <h2 className="wa-raum-kopf">
                <span className="wa-raum-name">{o.name}</span>
                <span className="wa-raum-zahl">{o.geraete.length}</span>
              </h2>
              <ul className="wa-plaetze">
                {o.geraete.map((g, k) =>
                  istProblem(g.status) ? (
                    <li key={k} className={`wa-platz wa-platz-problem wa-platz-${g.status}`}>
                      <Form status={g.status} />
                      <span className="wa-platz-text">
                        <b>{g.name}</b>
                        {g.meldung && <span className="wa-meldung">{g.meldung}</span>}
                        <span className="wa-dauer">{dauer(g, jetzt)}</span>
                      </span>
                    </li>
                  ) : (
                    <li key={k} className={`wa-platz wa-platz-${g.status}`} title={g.name}>
                      <Form status={g.status} />
                    </li>
                  ),
                )}
              </ul>
            </section>
          ))}
        </div>
      ))}
    </div>
  );
}

// --- Plakat -----------------------------------------------------------------

// Nur Schrift: die Orte untereinander in fester Reihenfolge. Die Schrift
// wächst mit der Schwere; was ruhig ist, steht klein und leise.
function Plakat({ liste, jetzt }: { liste: Ort[]; jetzt: number }) {
  // Bei vielen Orten schrumpft alles gemeinsam, damit jede Zeile sichtbar bleibt.
  const last = liste.reduce((s, o) => s + ({ crit: 2.4, quittiert: 1.6, warn: 1.6, unknown: 1.4, wartung: 1, ok: 1 } as const)[o.status], 0);
  const f = Math.min(1, 13 / Math.max(1, last));
  return (
    <ul className="wa-plakat" style={{ "--wa-f": f } as React.CSSProperties}>
      {liste.map((o) => {
        const [a, b] = o.probleme;
        return (
          <li key={o.name} className={`wa-zeile wa-zeile-${o.status}`}>
            <span className="wa-ort">{o.name}</span>
            {a ? (
              <span className="wa-haupt">
                <Form status={a.status} />
                <span className="wa-haupt-text">
                  <b>{a.name}</b>
                  <span className="wa-meldung">{[a.meldung, dauer(a, jetzt)].filter(Boolean).join(" · ")}</span>
                </span>
              </span>
            ) : (
              <span className="wa-ruhe">{anzahl(o.geraete.length, "Gerät", "Geräte")} in Ordnung</span>
            )}
            {b && (
              <span className="wa-neben">
                <Form status={b.status} />
                <span className="wa-haupt-text">
                  <b>{b.name}</b>
                  <span className="wa-meldung">{o.probleme.length > 2 ? `und ${o.probleme.length - 2} weitere` : (b.meldung ?? dauer(b, jetzt))}</span>
                </span>
              </span>
            )}
          </li>
        );
      })}
    </ul>
  );
}

// --- Fokus ------------------------------------------------------------------

// Die wichtigste Meldung beherrscht die Wand: das schlimmste Gerät, bei
// gleicher Schwere das neueste. Darunter die Ortsleiste mit allen Orten an
// ihrem festen Platz.
function Fokus({ liste, jetzt }: { liste: Ort[]; jetzt: number }) {
  const alle = liste.flatMap((o) => o.probleme.map((g) => ({ g, ort: o.name }))).sort((a, b) => nachSchwere(a.g, b.g));
  const erst = alle[0];
  const gleiche = erst ? alle.filter((x) => x.g.status === erst.g.status) : [];
  const geraete = liste.reduce((s, o) => s + o.geraete.length, 0);
  const wartung = liste.reduce((s, o) => s + o.geraete.filter((g) => g.status === "wartung").length, 0);
  return (
    <div className="wa-fokus">
      {erst ? (
        <section className={`wa-fokus-haupt wa-fokus-${erst.g.status}`} aria-live="polite">
          <p className="wa-fokus-lage">
            {statusText[erst.g.status]} · 1 von {gleiche.length}
          </p>
          <Form status={erst.g.status} className="wa-fokus-form" />
          <div className="wa-fokus-text">
            <p className="wa-fokus-ort">{erst.ort}</p>
            <p className="wa-fokus-geraet">{erst.g.name}</p>
            {erst.g.meldung && <p className="wa-fokus-meldung">{erst.g.meldung}</p>}
            <p className="wa-fokus-seit">{seitText(erst.g, jetzt)}</p>
          </div>
          {alle.length > 1 && (
            <ul className="wa-fokus-weitere">
              {alle.slice(1, 3).map((x, i) => (
                <li key={i}>
                  <Form status={x.g.status} />
                  <span className="wa-haupt-text">
                    <b>
                      {x.ort} · {x.g.name}
                    </b>
                    <span className="wa-meldung">{[x.g.meldung, dauer(x.g, jetzt)].filter(Boolean).join(" · ")}</span>
                  </span>
                </li>
              ))}
              {alle.length > 3 && <li className="wa-fokus-rest">und {anzahl(alle.length - 3, "weiteres", "weitere")}</li>}
            </ul>
          )}
        </section>
      ) : (
        <section className="wa-fokus-haupt wa-fokus-ruhe">
          <Zeichen className="wa-fokus-zeichen" />
          <div className="wa-fokus-text">
            <p className="wa-fokus-ort">Alles in Ordnung</p>
            <p className="wa-fokus-seit">
              {anzahl(geraete, "Gerät", "Geräte")}
              {wartung > 0 ? ` · ${wartung} in Wartung` : ""}
            </p>
          </div>
        </section>
      )}
      <ul className="wa-ortsleiste" aria-label="Orte">
        {liste.map((o) => {
          const ok = o.geraete.filter((g) => g.status === "ok").length;
          const w = o.geraete.filter((g) => g.status === "wartung").length;
          return (
            <li key={o.name} className={o.probleme.length > 0 ? "wa-ortsfeld wa-ortsfeld-laut" : "wa-ortsfeld"}>
              <span className="wa-ortsfeld-name">{o.name}</span>
              <span className="wa-ortsfeld-formen">
                {o.probleme.length > 0 ? (
                  o.probleme.slice(0, 4).map((g, i) => <Form key={i} status={g.status} />)
                ) : (
                  <Form status="ok" className="wa-leise" />
                )}
                {o.probleme.length > 4 && <span className="wa-mehr">+{o.probleme.length - 4}</span>}
              </span>
              <span className="wa-ortsfeld-zahl">
                {ok} OK{w > 0 ? ` · ${w} Wartung` : ""}
              </span>
            </li>
          );
        })}
      </ul>
    </div>
  );
}

// --- Relief -----------------------------------------------------------------

// Jeder Ort ist eine Stelle in einer Ebene, immer am selben Platz. Probleme
// türmen dort Höhenlinien auf: Kritisch vier, Warnung und Bestätigt zwei,
// Unbekannt eine. Die schwersten Linien liegen innen; ein ruhiger Ort ist
// eine flache, leise Linie.
const HOEHE: Partial<Record<AnzeigeStatus, number>> = { crit: 4, quittiert: 2, warn: 2, unknown: 1 };
const RELIEF_MAX = 7;

// Geschlossene, leicht unrunde Linie um die Mitte des Bildes (440 × 360).
function hoehenlinie(r: number, phase: number) {
  let d = "";
  for (let a = 0; a <= 360; a += 6) {
    const t = (a * Math.PI) / 180;
    const q = r * (1 + 0.07 * Math.sin(3 * t + phase) + 0.045 * Math.sin(5 * t + 2 * phase));
    d += `${a ? "L" : "M"}${(220 + q * Math.cos(t) * 1.2).toFixed(1)} ${(180 + q * Math.sin(t)).toFixed(1)}`;
  }
  return d + "Z";
}

function Relief({ liste, jetzt }: { liste: Ort[]; jetzt: number }) {
  const spalten = Math.max(1, Math.ceil(Math.sqrt(liste.length * 1.8)));
  return (
    <ul className="wa-relief" style={{ gridTemplateColumns: `repeat(${spalten}, minmax(0, 1fr))` }}>
      {liste.map((o, i) => {
        // außen die leichteren, innen die schwersten Linien
        const ringe: AnzeigeStatus[] = [];
        for (const g of [...o.probleme].reverse()) for (let k = 0; k < (HOEHE[g.status] ?? 0); k++) ringe.push(g.status);
        const sicht = ringe.slice(-RELIEF_MAX);
        const erst = o.probleme[0];
        return (
          <li key={o.name} className={erst ? "wa-berg wa-berg-laut" : "wa-berg"}>
            <div className="wa-berg-bild">
              <svg viewBox="0 0 440 360" aria-hidden="true">
                <path className="wa-hoehe wa-hoehe-ruhe" d={hoehenlinie(30 + sicht.length * 15 + 20, i)} />
                {sicht.length === 0 && <path className="wa-hoehe wa-hoehe-ruhe" d={hoehenlinie(30, i)} />}
                {sicht.map((s, k) => (
                  <path key={k} className={`wa-hoehe wa-hoehe-${s}`} d={hoehenlinie(30 + (sicht.length - k) * 15, i + k * 0.15)} />
                ))}
              </svg>
              {erst ? <Form status={erst.status} className={`wa-berg-form wa-berg-form-${erst.status}`} /> : <Form status="ok" className="wa-berg-form wa-leise" />}
            </div>
            <h2 className="wa-berg-ort">{o.name}</h2>
            {erst ? (
              <ul className="wa-berg-liste">
                {o.probleme.slice(0, 2).map((g, k) => (
                  <li key={k}>
                    <Form status={g.status} />
                    <b>{g.name}</b>
                    <span className="wa-meldung">{k === 1 && o.probleme.length > 2 ? `und ${o.probleme.length - 2} weitere` : (g.meldung ?? dauer(g, jetzt))}</span>
                  </li>
                ))}
              </ul>
            ) : (
              <p className="wa-berg-ruhe">{anzahl(o.geraete.length, "Gerät", "Geräte")} in Ordnung</p>
            )}
          </li>
        );
      })}
    </ul>
  );
}

export function WandAnsicht({ art, baum, jetzt }: { art: WandAnsichtArt; baum: AnzeigeKnoten; jetzt: number }) {
  const liste = orte(baum);
  if (liste.length === 0) return <p className="wa-leer">Noch keine Geräte in dieser Anzeige.</p>;
  if (art === "plakat") return <Plakat liste={liste} jetzt={jetzt} />;
  if (art === "relief") return <Relief liste={liste} jetzt={jetzt} />;
  if (art === "fokus") return <Fokus liste={liste} jetzt={jetzt} />;
  return <Lageplan liste={liste} jetzt={jetzt} />;
}

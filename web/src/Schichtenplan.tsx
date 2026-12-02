// SPDX-License-Identifier: AGPL-3.0-only

// Schichtenplan (1.0.17): die Topologie in festen Spalten Internet → Kern →
// Verteilung → Access → Endgeräte, je Mandant ein Band. Oben steht je
// Ursache eine Zeile; die Ursache trägt ein rotes Achteck an ihrer
// Verbindung nach oben, die Geräte dahinter stehen grau gestrichelt. Ruhige
// Switche nebeneinander fallen zu einer Zeile zusammen, ein ruhiges Band zu
// einer Zeile. Das Seitenfeld beantwortet für das gewählte Gerät, warum es
// so ist, zeigt seine Frontblende und den Weg zum Internet.
//
// Die Linien sind Schmuck (aria-hidden): Jede Karte nennt ihr Elterngerät
// auch als Text, und auf schmalen Bildschirmen stehen die Karten eingerückt
// untereinander ohne Linien.

import { useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { api, type Geraet, type GeraetEbene, type Sensor, type Snmp } from "./api";
import { darfPflegen, type Bereich } from "./bereich";
import { finder } from "./Netzbild";
import { istSwitch, physischePorts, PortBild } from "./PortBild";
import { auffrischen } from "./quelle";
import { dahinter, ebenen, ebeneEinzeln, ebeneText, plan, portName, ruhig, wegNachOben, type Plan, type PlanGeraet, type Stand } from "./schichten";
import { vor } from "./zeit";
import { Q } from "./Widgets";

const standText: Record<Stand, string> = {
  ok: "OK",
  warn: "Warnung",
  crit: "Kritisch",
  unknown: "Unbekannt",
  neu: "noch nicht geprüft",
  pause: "Pausiert",
  wartung: "Wartung",
  best: "Kritisch, bestätigt",
};

// nachbar: „sw-441, Port 49“ (kein „Port Port 49“, wenn der Nachbar seinen Port schon so nennt)
function nachbar(n: { name?: string; port?: string }) {
  const port = n.port ? (/^port\b/i.test(n.port) ? n.port : `Port ${n.port}`) : "";
  return [n.name, port].filter(Boolean).join(", ");
}

function geraeteText(n: number) {
  return n === 1 ? "1 Gerät" : `${n} Geräte`;
}

function Form({ stand, gross }: { stand: Stand; gross?: boolean }) {
  return <span className={`signal signal-${stand === "best" ? "crit plan-best" : stand}${gross ? " plan-form-gross" : ""}`} aria-hidden="true" />;
}

function seitText(seit: string | null, jetzt: number) {
  if (!seit) return "";
  const d = new Date(seit);
  const uhr = d.toLocaleTimeString("de-DE", { hour: "2-digit", minute: "2-digit" });
  return ` seit ${uhr} (${vor(seit, jetzt)})`;
}

interface Linie {
  d: string;
  art: "" | "ursache" | "folge";
}

export function Schichtenplan(props: {
  bereich: Bereich;
  geraete: Geraet[];
  sensoren: Sensor[];
  quellen: Snmp[];
  onOeffnen: (id: string) => void;
  melden: (e: unknown) => void;
}) {
  const { bereich } = props;
  const [gewaehlt, setGewaehltRoh] = useState<string | null>(null);
  // nach einem Klick: Seitenfeld in den Blick holen, wenn es unter dem Plan steht
  const [springen, setSpringen] = useState(false);
  const setGewaehlt = (id: string) => {
    setGewaehltRoh(id);
    setSpringen(true);
  };
  const [buendel, setBuendel] = useState<Set<string>>(new Set());
  const [baender, setBaender] = useState<Set<string>>(new Set());
  const mandanten = useMemo(
    () =>
      [...bereich.ids].sort((a, b) =>
        a === bereich.mandant.id ? -1 : b === bereich.mandant.id ? 1 : (bereich.nachId.get(a)?.name ?? "").localeCompare(bereich.nachId.get(b)?.name ?? "", "de"),
      ),
    [bereich],
  );
  const p = useMemo(
    () => plan(props.geraete, props.sensoren, props.quellen, mandanten, { buendel, baender, gewaehlt }),
    [props.geraete, props.sensoren, props.quellen, mandanten, buendel, baender, gewaehlt],
  );
  const aktiv = gewaehlt && p.knoten.has(gewaehlt) ? gewaehlt : (p.ursachen[0]?.id ?? null);
  const jetzt = Date.now();

  if (p.leer) {
    return (
      <p className="leer">
        Noch kein Plan. Er entsteht von selbst, sobald Geräte mit SNMP-Abfrage ihre Nachbarn per LLDP melden oder unter Hosts
        am Gerät „hängt ab von“ gesetzt ist.
      </p>
    );
  }
  const name = (id: string) => p.knoten.get(id)?.g.name ?? props.geraete.find((g) => g.id === id)?.name ?? "";
  const alleImPlan = [...p.knoten.values()];
  const wartung = alleImPlan.filter((k) => k.stand === "wartung").length;
  // Ruhen Geräte wegen eines Geräts oben, das der Benutzer nicht sieht (1.0.19),
  // steht das als eigene Zeile da, ohne Namen.
  const oben = alleImPlan.filter((k) => k.g.nicht_erreichbar_wegen_oben).length;
  return (
    <div className="plan">
      <div className="plan-ursachen" role="list" aria-label="Ursachen">
        {oben > 0 && (
          <p className="plan-ursache plan-ursache-oben" role="listitem">
            <Form stand="crit" />
            <span className="plan-ursache-text">
              <strong>Gerät des übergeordneten Mandanten</strong> · nicht erreichbar
            </span>
            <span className="plan-ursache-folgen klein">Ursache oben · {geraeteText(oben)} hier ruhen</span>
          </p>
        )}
        {oben > 0 && p.ursachen.length === 0 ? null : p.ursachen.length === 0 ? (
          <p className="plan-ruhe" role="listitem">
            <strong>Keine Störung im Netz.</strong>
            <span className="klein">
              {geraeteText(alleImPlan.length)} im Plan{wartung > 0 ? ` · ${wartung} in Wartung` : ""}
            </span>
          </p>
        ) : (
          p.ursachen.map((u) => (
            <button key={u.id} type="button" role="listitem" className={`plan-ursache${aktiv === u.id ? " plan-ursache-aktiv" : ""}`} onClick={() => setGewaehlt(u.id)}>
              <Form stand="crit" />
              <span className="plan-ursache-text">
                <strong>{name(u.id)}</strong> · {u.grund}
                {seitText(u.seit, jetzt)}
              </span>
              <span className="plan-ursache-folgen klein">
                Ursache · {u.folgen.length === 0 ? "nichts dahinter" : `${geraeteText(u.folgen.length)} dahinter${u.ohneRuhe === 0 ? " ruhen" : u.ohneRuhe === u.folgen.length ? "" : `, ${u.folgen.length - u.ohneRuhe} ruhen`}`}
              </span>
            </button>
          ))
        )}
      </div>
      <div className="plan-teile">
        <Flaeche p={p} bereich={bereich} aktiv={aktiv} name={name} setGewaehlt={setGewaehlt} buendel={buendel} setBuendel={setBuendel} baender={baender} setBaender={setBaender} onOeffnen={props.onOeffnen} />
        {aktiv && p.knoten.has(aktiv) ? (
          <Seitenfeld key={aktiv} springen={springen} p={p} id={aktiv} bereich={bereich} quellen={props.quellen} geraete={props.geraete} name={name} jetzt={jetzt} setGewaehlt={setGewaehlt} onOeffnen={props.onOeffnen} melden={props.melden} />
        ) : (
          <aside className="plan-seite" aria-label="Gewähltes Gerät">
            <p className="klein">Ein Klick auf ein Gerät zeigt hier, warum es so steht, seine Ports und den Weg zum Internet.</p>
          </aside>
        )}
      </div>
    </div>
  );
}

function Flaeche(props: {
  p: Plan;
  bereich: Bereich;
  aktiv: string | null;
  name: (id: string) => string;
  setGewaehlt: (id: string) => void;
  buendel: Set<string>;
  setBuendel: (s: Set<string>) => void;
  baender: Set<string>;
  setBaender: (s: Set<string>) => void;
  onOeffnen: (id: string) => void;
}) {
  const { p } = props;
  const flaeche = useRef<HTMLDivElement>(null);
  const [linien, setLinien] = useState<{ w: number; h: number; l: Linie[] }>({ w: 0, h: 0, l: [] });
  const sp = p.spalten;
  const spalte = (s: number) => sp.indexOf(s) + 1;
  const endSpalte = sp.length + 1;

  // Linien nach dem Layout messen: von der rechten Kante des Elterngeräts zur
  // linken Kante des Kinds, rechtwinklig mit dem Knick kurz vor dem Kind.
  const messen = () => {
    const f = flaeche.current;
    if (!f) return;
    const r0 = f.getBoundingClientRect();
    const orte = new Map<string, DOMRect>();
    f.querySelectorAll<HTMLElement>("[data-plan]").forEach((el) => {
      for (const id of (el.dataset.plan ?? "").split(" ")) orte.set(id, el.getBoundingClientRect());
    });
    const l: Linie[] = [];
    f.querySelectorAll<HTMLElement>("[data-eltern]").forEach((el) => {
      const e = orte.get(el.dataset.eltern ?? "");
      if (!e) return;
      const c = el.getBoundingClientRect();
      if (c.width === 0 || e.right > c.left) return;
      const x1 = e.right - r0.left;
      const y1 = e.top + e.height / 2 - r0.top;
      const x2 = c.left - r0.left;
      const y2 = c.top + c.height / 2 - r0.top;
      const mx = Math.max(x1 + 8, x2 - 16);
      l.push({ d: `M${x1.toFixed(1)} ${y1.toFixed(1)} H${mx.toFixed(1)} V${y2.toFixed(1)} H${x2.toFixed(1)}`, art: (el.dataset.art ?? "") as Linie["art"] });
    });
    const neu = { w: Math.round(r0.width), h: Math.round(r0.height), l };
    setLinien((alt) => (JSON.stringify(alt) === JSON.stringify(neu) ? alt : neu));
  };
  useLayoutEffect(messen);
  useEffect(() => {
    const f = flaeche.current;
    if (!f || typeof ResizeObserver === "undefined") return;
    const ro = new ResizeObserver(() => messen());
    ro.observe(f);
    return () => ro.disconnect();
  });

  const linienArt = (id: string): Linie["art"] => (p.ursacheVon.has(id) ? "ursache" : p.folgeVon.has(id) ? "folge" : "");

  return (
    <div className="plan-flaeche" ref={flaeche} style={{ "--plan-spalten": sp.length } as React.CSSProperties}>
      <svg className="plan-linien" width={linien.w} height={linien.h} aria-hidden="true">
        {linien.l
          .slice()
          .sort((a, b) => (a.art === "ursache" ? 1 : 0) - (b.art === "ursache" ? 1 : 0))
          .map((x, i) => (
            <path key={i} d={x.d} className={`plan-linie${x.art ? ` plan-linie-${x.art}` : ""}`} />
          ))}
      </svg>
      <div className="plan-kopf plan-gitter" aria-hidden="true">
        {sp.map((s) => (
          <span key={s} style={{ gridColumn: spalte(s) }}>
            {ebeneText[ebenen[s]!]}
          </span>
        ))}
        <span style={{ gridColumn: endSpalte }}>{ebeneText.endgeraet}</span>
      </div>
      {p.baender.map((b) => {
        const m = props.bereich.nachId.get(b.mandant);
        const zu = b.ruhig && b.mandant !== props.bereich.mandant.id && !props.baender.has(b.mandant);
        const mitEltern = b.zeilen.length > 0;
        return (
          <section key={b.mandant} className={`plan-band${zu ? " plan-band-zu" : ""}`} aria-label={m?.name ?? "Mandant"}>
            {(props.bereich.mehrere || zu) && <h3 className="plan-band-name">{m?.name}</h3>}
            {zu ? (
              <button type="button" className="plan-band-knopf" aria-expanded="false" onClick={() => props.setBaender(new Set([...props.baender, b.mandant]))}>
                <Form stand="ok" />
                <span>
                  {geraeteText(b.geraete)}, alle ohne Problem <span className="klein">· aufklappen</span>
                </span>
              </button>
            ) : (
              mitEltern && <Gitter b={b} {...props} spalte={spalte} endSpalte={endSpalte} linienArt={linienArt} />
            )}
            {!zu && b.ohne.length > 0 && (
              <details className="erweitert plan-ohne">
                <summary>{geraeteText(b.ohne.length)} ohne bekannte Verbindung</summary>
                <ul className="plan-ohne-liste">
                  {b.ohne
                    .map((id) => ({ id, n: props.name(id) }))
                    .sort((a, c) => a.n.localeCompare(c.n, "de", { numeric: true }))
                    .map((x) => (
                      <li key={x.id}>
                        <button type="button" className="knopf-text" onClick={() => props.onOeffnen(x.id)}>
                          {x.n}
                        </button>
                      </li>
                    ))}
                </ul>
                <p className="klein">Diese Geräte melden keine LLDP-Nachbarn und hängen von keinem anderen Gerät ab. „Hängt ab von“ am Gerät setzt sie in den Plan.</p>
              </details>
            )}
          </section>
        );
      })}
    </div>
  );
}

type Band = Plan["baender"][number];

function Gitter(props: {
  b: Band;
  p: Plan;
  aktiv: string | null;
  name: (id: string) => string;
  setGewaehlt: (id: string) => void;
  buendel: Set<string>;
  setBuendel: (s: Set<string>) => void;
  spalte: (s: number) => number;
  endSpalte: number;
  linienArt: (id: string) => Linie["art"];
}) {
  const { b, p } = props;
  // Zellen in Lesereihenfolge (Zeile, dann Spalte): so stimmen Tab-Reihenfolge
  // und die schmale Darstellung untereinander.
  const zellen: { zeile: number; spalte: number; el: React.ReactNode }[] = [];
  const gebuendelt = new Set(b.zeilen.flatMap((z) => z.buendel ?? []));
  for (const [id, l] of b.lage) {
    if (gebuendelt.has(id)) continue;
    const k = p.knoten.get(id)!;
    zellen.push({
      zeile: l.zeile,
      spalte: props.spalte(k.spalte),
      el: <Karte key={id} k={k} p={p} aktiv={props.aktiv === id} zeile={l.zeile} spanne={l.spanne} spalte={props.spalte(k.spalte)} name={props.name} art={props.linienArt(id)} onWahl={props.setGewaehlt} />,
    });
  }
  b.zeilen.forEach((z, i) => {
    if (z.buendel) {
      const k0 = p.knoten.get(z.id)!;
      const ends = z.buendel.flatMap((id) => p.endgeraete.get(id) ?? []);
      zellen.push({
        zeile: i,
        spalte: props.spalte(k0.spalte),
        el: (
          <div key={`b${z.id}`} className="plan-zelle" style={{ gridColumn: props.spalte(k0.spalte), gridRow: i + 1, "--plan-einzug": props.spalte(k0.spalte) - 1 } as React.CSSProperties} data-plan={z.buendel.join(" ")} data-eltern={k0.eltern ?? undefined}>
            <button type="button" className="plan-karte plan-buendel" aria-expanded="false" onClick={() => props.setBuendel(new Set([...props.buendel, z.id]))}>
              <span className="plan-karte-kopf">
                <Form stand="ok" />
                <span className="plan-name plan-name-buendel">
                  <span className="plan-ganz">{props.name(z.buendel[0]!)} …</span> <span className="plan-ganz">{props.name(z.buendel[z.buendel.length - 1]!)}</span>
                </span>
              </span>
              <span className="plan-unter">
                {z.buendel.length} Switche, alle OK{k0.eltern ? ` · über ${props.name(k0.eltern)}` : ""}
              </span>
            </button>
          </div>
        ),
      });
      if (ends.length > 0) zellen.push({ zeile: i, spalte: props.endSpalte, el: <Endgeraete key={`e${z.id}`} p={p} ids={ends} von={z.buendel[0]!} zeile={i} spalte={props.endSpalte} art="" ohnePunkte /> });
      return;
    }
    const k = p.knoten.get(z.id)!;
    const ends = p.endgeraete.get(z.id) ?? [];
    const eigene = z.nurEndgeraete || !k.kinder.some((c) => p.knoten.get(c)!.ebene !== "endgeraet" && p.knoten.get(c)!.g.mandant_id === b.mandant);
    if (ends.length > 0 && eigene) {
      const art: Linie["art"] = p.ursacheVon.has(z.id) || p.folgeVon.has(z.id) ? "folge" : ends.every((e) => p.folgeVon.has(e)) ? "folge" : "";
      zellen.push({ zeile: i, spalte: props.endSpalte, el: <Endgeraete key={`e${z.id}`} p={p} ids={ends} von={z.id} zeile={i} spalte={props.endSpalte} art={art} onWahl={props.setGewaehlt} aktiv={props.aktiv} /> });
    }
  });
  zellen.sort((a, c) => a.zeile - c.zeile || a.spalte - c.spalte);
  return (
    <div className="plan-gitter" style={{ gridTemplateRows: `repeat(${b.zeilen.length}, auto)` }}>
      {zellen.map((x) => x.el)}
    </div>
  );
}

function Karte(props: {
  k: PlanGeraet;
  p: Plan;
  aktiv: boolean;
  zeile: number;
  spanne: number;
  spalte: number;
  name: (id: string) => string;
  art: Linie["art"];
  onWahl: (id: string) => void;
}) {
  const { k, p } = props;
  const u = p.ursacheVon.get(k.g.id);
  const f = p.folgeVon.get(k.g.id);
  const q = k.quelle?.messwerte;
  const ports = q ? physischePorts(q.schnittstellen) : [];
  let unter: string;
  if (u) unter = u.grund;
  else if (f) unter = `${k.g.nicht_erreichbar_wegen ? "ruht" : "nicht erreichbar"} · wegen ${props.name(f.id)}`;
  else if (k.g.nicht_erreichbar_wegen_oben) unter = "ruht · wegen eines Geräts des übergeordneten Mandanten";
  else if (k.stand === "wartung") unter = "Wartung";
  else if (!ruhig(k.stand) && k.sensor) unter = `${k.sensor.name}: ${standText[k.stand]}`;
  else if (q && istSwitch(q.system, q.schnittstellen)) unter = `${ports.filter((i) => i.admin_an && i.status === "up").length} von ${ports.length} Ports`;
  else unter = k.g.adresse ?? standText[k.stand];
  const ueber = k.eltern ? `über ${props.name(k.eltern)}${k.portDort ? `, ${k.portDort}` : ""}` : "";
  return (
    <div
      className={`plan-zelle${u ? " plan-zelle-ursache" : ""}`}
      style={{ gridColumn: props.spalte, gridRow: `${props.zeile + 1} / span ${props.spanne}`, "--plan-einzug": props.spalte - 1 } as React.CSSProperties}
      data-plan={k.g.id}
      data-eltern={k.eltern ?? undefined}
      data-art={props.art}
    >
      {u && k.eltern && (
        <span className="plan-bruch" aria-hidden="true">
          <Form stand="crit" />
        </span>
      )}
      <button
        type="button"
        className={`plan-karte plan-${k.stand}${f ? " plan-folge" : ""}${u ? " plan-ursache-karte" : ""}${props.aktiv ? " plan-karte-aktiv" : ""}`}
        aria-pressed={props.aktiv}
        onClick={() => props.onWahl(k.g.id)}
      >
        <span className="plan-karte-kopf">
          <Form stand={f ? "unknown" : k.stand} />
          <span className="plan-name">{k.g.name}</span>
        </span>
        <span className="plan-unter">
          <span className="sr-only">{u ? "Ursache, " : f ? "Folge, " : `${standText[k.stand]}, `}</span>
          {unter}
        </span>
        {ueber && <span className="plan-ueber">{ueber}</span>}
      </button>
    </div>
  );
}

function Endgeraete(props: {
  p: Plan;
  ids: string[];
  von: string;
  zeile: number;
  spalte: number;
  art: Linie["art"];
  aktiv?: string | null;
  onWahl?: (id: string) => void;
  ohnePunkte?: boolean;
}) {
  const { p, ids } = props;
  const zeigen = props.ohnePunkte ? [] : ids.slice(0, 16);
  const probleme = ids.filter((id) => !ruhig(p.knoten.get(id)!.stand) && !p.folgeVon.has(id));
  // weg: hinter einer Ursache; „ruhen“ nur, wenn die Zentrale ihre Alarme wirklich ruhen lässt
  const weg = ids.filter((id) => p.folgeVon.has(id));
  const wegText = weg.every((id) => p.knoten.get(id)!.g.nicht_erreichbar_wegen) ? "ruhen" : "nicht erreichbar";
  const text = [
    weg.length === ids.length ? `${geraeteText(ids.length)} ${wegText}` : geraeteText(ids.length),
    weg.length > 0 && weg.length < ids.length ? `${weg.length} ${wegText}` : "",
    probleme.length > 0 ? `${probleme.length} mit Problem` : "",
  ]
    .filter(Boolean)
    .join(" · ");
  return (
    <div className="plan-zelle plan-end" style={{ gridColumn: props.spalte, gridRow: props.zeile + 1, "--plan-einzug": props.spalte - 1 } as React.CSSProperties} data-eltern={props.von} data-art={props.art}>
      <span className="plan-punkte" aria-hidden="true">
        {zeigen.map((id) => {
          const k = p.knoten.get(id)!;
          return <Form key={id} stand={p.folgeVon.has(id) ? "unknown" : k.stand} />;
        })}
        {zeigen.length > 0 && ids.length > zeigen.length && <span className="klein">+{ids.length - zeigen.length}</span>}
      </span>
      <span className="plan-end-text klein">{text}</span>
      {probleme.length > 0 && props.onWahl && (
        <span className="plan-end-probleme">
          {probleme.slice(0, 3).map((id) => (
            <button key={id} type="button" className="knopf-text" aria-pressed={props.aktiv === id} onClick={() => props.onWahl!(id)}>
              {p.knoten.get(id)!.g.name}
            </button>
          ))}
        </span>
      )}
    </div>
  );
}

function Seitenfeld(props: {
  springen: boolean;
  p: Plan;
  id: string;
  bereich: Bereich;
  quellen: Snmp[];
  geraete: Geraet[];
  name: (id: string) => string;
  jetzt: number;
  setGewaehlt: (id: string) => void;
  onOeffnen: (id: string) => void;
  melden: (e: unknown) => void;
}) {
  const { p, id, name } = props;
  const k = p.knoten.get(id)!;
  const u = p.ursacheVon.get(id);
  const f = p.folgeVon.get(id);
  const unten = dahinter(p, id);
  const weg = wegNachOben(p, id);
  const mandant = props.bereich.nachId.get(k.g.mandant_id)?.name ?? "";
  const darf = darfPflegen(props.bereich, k.g.mandant_id);
  const [laeuft, setLaeuft] = useState(false);
  const feld = useRef<HTMLElement>(null);
  useEffect(() => {
    const el = feld.current;
    if (!props.springen || !el || el.getBoundingClientRect().top < window.innerHeight) return;
    const ruhig = window.matchMedia?.("(prefers-reduced-motion: reduce)").matches;
    el.scrollIntoView({ behavior: ruhig ? "auto" : "smooth", block: "start" });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // Frontblende: bei einer Port-Ursache der Switch mit dem toten Port, sonst das Gerät selbst
  const blendeVon = u?.an ? u.an.id : id;
  const blendeQ = props.quellen.find((q) => q.geraet_id === blendeVon);
  const finde = useMemo(() => finder(props.geraete, props.quellen), [props.geraete, props.quellen]);
  const startPort = useMemo(() => {
    if (u?.an) return u.an.index;
    const m = blendeQ?.messwerte;
    if (!m || !k.eltern) return null;
    return m.lldp?.find((n) => finde(n.name) === k.eltern)?.index ?? null;
  }, [u, blendeQ, k.eltern, finde]);
  const [port, setPort] = useState<number | null>(startPort);
  const mw = blendeQ?.messwerte;
  const gewaehlterPort = mw && port !== null ? mw.schnittstellen.find((i) => i.index === port) : undefined;

  let satz: string;
  if (u) {
    const ruhen = u.folgen.length - u.ohneRuhe;
    satz = `Nicht erreichbar: ${u.grund}${seitText(u.seit, props.jetzt)}. ${u.folgen.length === 0 ? "Dahinter hängt nichts." : `${geraeteText(u.folgen.length)} dahinter${ruhen === u.folgen.length ? " ruhen, ohne eigene Alarme." : ruhen === 0 ? "; ihre Alarme laufen weiter, weil „hängt ab von“ fehlt." : `, ${ruhen} davon ruhen.`}`}`;
  } else if (f) {
    satz = `Nicht erreichbar, weil ${name(f.id)} ausgefallen ist (${f.grund}). ${k.g.nicht_erreichbar_wegen ? "Seine Alarme ruhen." : "Seine Alarme laufen weiter, weil „hängt ab von“ fehlt."}`;
  } else if (k.g.nicht_erreichbar_wegen_oben) {
    satz = "Nicht erreichbar, weil ein Gerät des übergeordneten Mandanten ausgefallen ist. Seine Alarme ruhen.";
  } else if (k.stand === "wartung") {
    satz = "In Wartung.";
  } else if (!ruhig(k.stand) && k.sensor) {
    satz = `${k.sensor.name}: ${k.sensor.meldung || standText[k.stand]}${seitText(k.sensor.seit, props.jetzt)}.`;
  } else if (weg.length > 1) {
    const ueber = weg.slice(1, 4).map((x) => x.g.name);
    satz = `Erreichbar über ${ueber.join(", ")}${weg.length > 4 ? " …" : ""}.${unten.length > 0 ? ` ${geraeteText(unten.length)} dahinter${unten.every((x) => ruhig(p.knoten.get(x)!.stand)) ? ", alle ohne Problem" : ""}.` : ""}`;
  } else {
    satz = `${ebeneEinzeln[k.ebene]}. ${geraeteText(unten.length)} dahinter.`;
  }

  const aendern = async (body: Record<string, unknown>) => {
    setLaeuft(true);
    try {
      await api("PUT", `/api/v1/geraete/${id}`, { name: k.g.name, adresse: k.g.adresse ?? "", ...body });
      auffrischen(Q.geraete);
    } catch (e) {
      props.melden(e);
    } finally {
      setLaeuft(false);
    }
  };
  const vorschlag = k.ausLldp && !k.g.abhaengig_von && k.eltern && p.knoten.get(k.eltern)?.g.mandant_id === k.g.mandant_id ? k.eltern : null;
  const top = weg[weg.length - 1];

  return (
    <aside className="plan-seite" aria-labelledby="plan-seite-titel" ref={feld}>
      <div className="plan-seite-kopf">
        <Form stand={f ? "unknown" : k.stand} gross />
        <h3 id="plan-seite-titel">{k.g.name}</h3>
        <span className="klein">
          {ebeneEinzeln[k.ebene]}
          {mandant ? ` · ${mandant}` : ""}
        </span>
      </div>
      <p className="plan-satz" aria-live="polite">
        {satz}
      </p>
      <div className="aktionen">
        <button type="button" className="knopf knopf-klein" onClick={() => props.onOeffnen(id)}>
          Gerät öffnen
        </button>
      </div>

      {mw && blendeQ && istSwitch(mw.system, mw.schnittstellen) && (
        <section className="plan-abschnitt" aria-label="Frontblende">
          <h4 className="plan-abschnitt-titel">Frontblende{blendeVon !== id ? ` · ${name(blendeVon)}` : ""}</h4>
          <PortBild ifs={mw.schnittstellen} poe={mw.poe} system={mw.system} lldp={mw.lldp} ueberwacht={blendeQ.ueberwacht} gewaehlt={port} name={name(blendeVon)} onWahl={setPort} />
          {gewaehlterPort && (
            <p className="klein plan-port">
              <strong>{portName(mw.schnittstellen, gewaehlterPort.index)}</strong>
              {gewaehlterPort.alias ? ` (${gewaehlterPort.alias})` : ""}: {gewaehlterPort.admin_an ? (gewaehlterPort.status === "up" ? "verbunden" : "nicht verbunden") : "abgeschaltet"}
              {gewaehlterPort.seit_s !== undefined && gewaehlterPort.status !== "up" && mw.erfasst
                ? ` seit ${vor(new Date(Date.parse(mw.erfasst) - gewaehlterPort.seit_s * 1000).toISOString(), props.jetzt).replace(/^vor /, "")}`
                : ""}
              {(() => {
                const jetzt = (mw.lldp ?? []).filter((n) => n.index === gewaehlterPort.index);
                if (jetzt.length > 0) return ` · Nachbar ${jetzt.map(nachbar).join("; ")}`;
                const alt = (mw.lldp_zuletzt ?? []).filter((n) => n.index === gewaehlterPort.index);
                return alt.length > 0 ? ` · zuletzt ${alt.map(nachbar).join("; ")} (${vor(alt[0]!.gesehen, props.jetzt)})` : "";
              })()}
            </p>
          )}
        </section>
      )}

      {weg.length > 0 && (
        <section className="plan-abschnitt" aria-label="Weg zum Internet">
          <h4 className="plan-abschnitt-titel">Weg zum Internet</h4>
          <ol className="plan-weg">
            {weg.map((x, i) => {
              const bruch = p.ursacheVon.get(x.g.id);
              return (
                <li key={x.g.id}>
                  <button type="button" className={`plan-weg-geraet${bruch ? " plan-weg-ursache" : ""}${x.g.id === id ? " plan-weg-hier" : ""}`} onClick={() => props.setGewaehlt(x.g.id)}>
                    <Form stand={p.folgeVon.has(x.g.id) ? "unknown" : x.stand} />
                    <span className="plan-weg-name">{x.g.name}</span>
                    <span className="plan-weg-port klein">{x.portHier ?? ""}</span>
                  </button>
                  {i < weg.length - 1 && (
                    <span className={`plan-weg-stueck${bruch ? " plan-weg-bruch" : ""}`}>
                      {bruch && (
                        <>
                          <Form stand="crit" />
                          <span>Bruchstelle{bruch.an ? ` · ${bruch.an.port} an ${name(bruch.an.id)}` : ""}</span>
                        </>
                      )}
                    </span>
                  )}
                </li>
              );
            })}
            {top && top.ebene === "internet" && (
              <li>
                <span className="plan-weg-stueck" />
                <span className="plan-weg-geraet plan-weg-internet">Internet</span>
              </li>
            )}
          </ol>
          {!top || top.ebene !== "internet" ? <p className="klein">Kein Gerät mit der Ebene „Internet“ über diesem Gerät; der Weg endet bei {top?.g.name}.</p> : null}
        </section>
      )}

      {unten.length > 0 && (
        <section className="plan-abschnitt" aria-label="Dahinter">
          <h4 className="plan-abschnitt-titel">Dahinter ({unten.length})</h4>
          <ul className="plan-dahinter">
            {unten
              .map((x) => p.knoten.get(x)!)
              .sort((a, b) => a.g.name.localeCompare(b.g.name, "de", { numeric: true }))
              .slice(0, 16)
              .map((x) => (
                <li key={x.g.id}>
                  <button type="button" className="knopf-text" onClick={() => props.setGewaehlt(x.g.id)}>
                    <Form stand={p.folgeVon.has(x.g.id) ? "unknown" : x.stand} /> {x.g.name}
                  </button>
                </li>
              ))}
          </ul>
          {unten.length > 16 && <p className="klein">und {unten.length - 16} weitere</p>}
        </section>
      )}

      {darf && (
        <section className="plan-abschnitt" aria-label="Einordnen">
          <h4 className="plan-abschnitt-titel">Einordnen</h4>
          <label className="feld">
            <span>Ebene im Plan</span>
            <select value={k.g.ebene ?? ""} disabled={laeuft} onChange={(e) => void aendern({ ebene: e.target.value as GeraetEbene | "" })}>
              <option value="">automatisch{k.vonHand ? "" : ` (jetzt ${ebeneEinzeln[k.ebene]})`}</option>
              {ebenen.map((x) => (
                <option key={x} value={x}>
                  {ebeneEinzeln[x]}
                </option>
              ))}
            </select>
          </label>
          {vorschlag && (
            <p className="klein">
              Laut LLDP hängt {k.g.name} an {name(vorschlag)}. Als „hängt ab von“ übernommen, ruhen seine Alarme, wenn {name(vorschlag)} ausfällt.{" "}
              <button type="button" className="knopf knopf-klein" disabled={laeuft} onClick={() => void aendern({ abhaengig_von: vorschlag })}>
                Übernehmen
              </button>
            </p>
          )}
        </section>
      )}
    </aside>
  );
}

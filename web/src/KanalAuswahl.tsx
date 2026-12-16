// SPDX-License-Identifier: AGPL-3.0-only

// Auswahl eines Alarmkanals (1.0.22): welche Stufe und welche Geräte er meldet,
// z. B. SMS nur bei kritischen Problemen wichtiger Geräte.

import { useEffect, useMemo, useState, type FormEvent } from "react";
import { api, type Alarmkanal, type Geraet, type Gruppe, type Mandant } from "./api";
import { kinderVon } from "./bereich";

// Mandanten, aus denen der Kanal Geräte melden kann: sein eigener und, wenn
// eingeschaltet, alle darunter (die Zentrale prüft das noch einmal).
function erlaubteMandanten(k: Alarmkanal, nachId: Map<string, Mandant>): Set<string> {
  const ids = new Set([k.mandant_id]);
  if (!k.auch_untermandanten) return ids;
  const kinder = kinderVon([...nachId.values()]);
  const offen = [k.mandant_id];
  while (offen.length) {
    for (const m of kinder.get(offen.pop()!) ?? []) {
      if (!ids.has(m.id)) {
        ids.add(m.id);
        offen.push(m.id);
      }
    }
  }
  return ids;
}

// Kurztext für die Eckdaten des Kanals.
export function auswahlText(k: Alarmkanal): string {
  if (!k.eingeschraenkt) return "alle Geräte";
  const gr = k.auswahl.filter((a) => a.art === "gruppe").length;
  const ge = k.auswahl.length - gr;
  if (k.auswahl.length === 0) return "keine (die gewählten Gruppen und Geräte gibt es nicht mehr)";
  const teile = [];
  if (gr) teile.push(`${gr} ${gr === 1 ? "Gruppe" : "Gruppen"}`);
  if (ge) teile.push(`${ge} ${ge === 1 ? "Gerät" : "Geräte"}`);
  return `nur ${teile.join(" und ")}: ${k.auswahl.map((a) => a.name).join(", ")}`;
}

export function KanalAuswahl(props: { k: Alarmkanal; nachId: Map<string, Mandant>; onFertig: () => void; melden: (e: unknown) => void }) {
  const { k } = props;
  const [stufe, setStufe] = useState(k.stufe);
  const [eingeschraenkt, setEingeschraenkt] = useState(k.eingeschraenkt);
  const [gruppen, setGruppen] = useState(() => new Set(k.auswahl.filter((a) => a.art === "gruppe").map((a) => a.id)));
  const [geraete, setGeraete] = useState(() => new Set(k.auswahl.filter((a) => a.art === "geraet").map((a) => a.id)));
  const [daten, setDaten] = useState<{ gruppen: Gruppe[]; geraete: Geraet[] } | null>(null);
  const [filter, setFilter] = useState("");
  const [laeuft, setLaeuft] = useState(false);
  const { melden } = props;

  useEffect(() => {
    if (!eingeschraenkt || daten) return;
    let aus = false;
    Promise.all([api<{ gruppen: Gruppe[] }>("GET", "/api/v1/gruppen"), api<{ geraete: Geraet[] }>("GET", "/api/v1/geraete")])
      .then(([g, d]) => !aus && setDaten({ gruppen: g.gruppen, geraete: d.geraete }))
      .catch(melden);
    return () => {
      aus = true;
    };
  }, [eingeschraenkt, daten, melden]);

  const erlaubt = useMemo(() => erlaubteMandanten(k, props.nachId), [k, props.nachId]);
  const mehrere = erlaubt.size > 1;

  // Gruppen in Baumreihenfolge mit Tiefe, je Mandant
  const baum = useMemo(() => {
    if (!daten) return [];
    const liste = daten.gruppen.filter((g) => erlaubt.has(g.mandant_id));
    const kinder = new Map<string, Gruppe[]>();
    const ids = new Set(liste.map((g) => g.id));
    for (const g of liste) {
      const p = g.eltern_id && ids.has(g.eltern_id) ? g.eltern_id : "";
      kinder.set(p, [...(kinder.get(p) ?? []), g]);
    }
    for (const l of kinder.values()) l.sort((a, b) => a.position - b.position || a.name.localeCompare(b.name, "de"));
    const out: { g: Gruppe; tiefe: number }[] = [];
    const besuchen = (p: string, tiefe: number) => {
      for (const g of kinder.get(p) ?? []) {
        out.push({ g, tiefe });
        besuchen(g.id, tiefe + 1);
      }
    };
    besuchen("", 0);
    return out;
  }, [daten, erlaubt]);

  // Gruppen, die über eine gewählte Obergruppe schon drin sind
  const ueberGruppe = useMemo(() => {
    const drin = new Set<string>();
    if (!daten) return drin;
    const eltern = new Map(daten.gruppen.map((g) => [g.id, g.eltern_id]));
    for (const g of daten.gruppen) {
      for (let p = eltern.get(g.id) ?? null, n = 0; p && n < 8; p = eltern.get(p) ?? null, n++) {
        if (gruppen.has(p)) {
          drin.add(g.id);
          break;
        }
      }
    }
    return drin;
  }, [daten, gruppen]);
  const gruppeDrin = (id: string | null) => !!id && (gruppen.has(id) || ueberGruppe.has(id));

  const name = (id: string) => props.nachId.get(id)?.name ?? "";
  const f = filter.trim().toLowerCase();
  const sichtbareGeraete = (daten?.geraete ?? [])
    .filter((d) => erlaubt.has(d.mandant_id))
    .filter((d) => !f || d.name.toLowerCase().includes(f) || (d.adresse ?? "").toLowerCase().includes(f))
    .sort((a, b) => a.name.localeCompare(b.name, "de"));
  const sichtbareGruppen = baum.filter(({ g }) => !f || g.name.toLowerCase().includes(f));
  const gruppenName = new Map((daten?.gruppen ?? []).map((g) => [g.id, g.name]));

  const umschalten = (menge: Set<string>, setzen: (s: Set<string>) => void, id: string, an: boolean) => {
    const neu = new Set(menge);
    if (an) neu.add(id);
    else neu.delete(id);
    setzen(neu);
  };

  const anzahl = gruppen.size + geraete.size;
  const speichern = async (e: FormEvent) => {
    e.preventDefault();
    setLaeuft(true);
    try {
      await api("PUT", `/api/v1/alarm-kanaele/${k.id}/auswahl`, {
        stufe,
        eingeschraenkt,
        gruppen: eingeschraenkt ? [...gruppen] : [],
        geraete: eingeschraenkt ? [...geraete] : [],
      });
      props.onFertig();
    } catch (err) {
      melden(err);
    } finally {
      setLaeuft(false);
    }
  };

  return (
    <form className="formular formular-flach" onSubmit={speichern} aria-label="Was dieser Kanal meldet">
      <fieldset className="feld-gruppe formular-voll">
        <legend>Stufe</legend>
        <label className="feld-check">
          <input type="radio" name={`stufe-${k.id}`} checked={stufe === "alle"} onChange={() => setStufe("alle")} />
          <span>Warnungen und Fehler (wie bisher)</span>
        </label>
        <label className="feld-check">
          <input type="radio" name={`stufe-${k.id}`} checked={stufe === "kritisch"} onChange={() => setStufe("kritisch")} />
          <span>
            Nur kritische Probleme. Warnungen (z. B. Platte zu 85 % voll) und „unbekannt“ gehen nicht über diesen Kanal; die Entwarnung zu
            einem gemeldeten Problem schon.
          </span>
        </label>
      </fieldset>
      <fieldset className="feld-gruppe formular-voll">
        <legend>Geräte</legend>
        <label className="feld-check">
          <input type="radio" name={`umfang-${k.id}`} checked={!eingeschraenkt} onChange={() => setEingeschraenkt(false)} />
          <span>Alle Geräte {k.auch_untermandanten ? "dieses Mandanten und seiner Untermandanten" : "dieses Mandanten"}</span>
        </label>
        <label className="feld-check">
          <input type="radio" name={`umfang-${k.id}`} checked={eingeschraenkt} onChange={() => setEingeschraenkt(true)} />
          <span>Nur ausgewählte Gruppen und Geräte</span>
        </label>
        {eingeschraenkt &&
          (daten === null ? (
            <p className="klein" aria-busy="true">
              Lädt …
            </p>
          ) : (
            <>
              <p className="klein">
                Eine Gruppe schließt ihre Untergruppen und alle Geräte darin ein, auch solche, die später dazukommen. Hinweise der Zentrale
                über sich selbst (z. B. „SMS-Gateway nicht erreichbar“) gehen weiter an alle Kanäle.
              </p>
              <label className="feld">
                <span>Suchen</span>
                <input type="search" value={filter} onChange={(e) => setFilter(e.target.value)} placeholder="Name oder Adresse" />
              </label>
              <div className="kanal-auswahl-listen">
                <fieldset className="kanal-auswahl-liste">
                  <legend>Gruppen</legend>
                  {sichtbareGruppen.length === 0 && <p className="klein">{f ? "Keine passende Gruppe." : "Keine Gruppen angelegt."}</p>}
                  {sichtbareGruppen.map(({ g, tiefe }) => {
                    const geerbt = ueberGruppe.has(g.id);
                    return (
                      <label className="feld-check" key={g.id} style={{ paddingInlineStart: `${tiefe * 1.2}rem` }}>
                        <input
                          type="checkbox"
                          checked={gruppen.has(g.id) || geerbt}
                          disabled={geerbt}
                          onChange={(e) => umschalten(gruppen, setGruppen, g.id, e.target.checked)}
                        />
                        <span>
                          {g.name}
                          {mehrere && <span className="klein"> · {name(g.mandant_id)}</span>}
                          {geerbt && <span className="klein"> (über die Obergruppe)</span>}
                        </span>
                      </label>
                    );
                  })}
                </fieldset>
                <fieldset className="kanal-auswahl-liste">
                  <legend>Geräte</legend>
                  {sichtbareGeraete.length === 0 && <p className="klein">{f ? "Kein passendes Gerät." : "Keine Geräte."}</p>}
                  {sichtbareGeraete.map((d) => {
                    const geerbt = gruppeDrin(d.gruppe_id);
                    return (
                      <label className="feld-check" key={d.id}>
                        <input
                          type="checkbox"
                          checked={geraete.has(d.id) || geerbt}
                          disabled={geerbt}
                          onChange={(e) => umschalten(geraete, setGeraete, d.id, e.target.checked)}
                        />
                        <span>
                          {d.name}
                          {d.adresse && <span className="klein"> · {d.adresse}</span>}
                          {mehrere && <span className="klein"> · {name(d.mandant_id)}</span>}
                          {geerbt && <span className="klein"> (über Gruppe „{gruppenName.get(d.gruppe_id!) ?? ""}“)</span>}
                        </span>
                      </label>
                    );
                  })}
                </fieldset>
              </div>
              <p className="klein" role="status">
                {anzahl === 0
                  ? "Noch nichts ausgewählt."
                  : `Ausgewählt: ${gruppen.size} ${gruppen.size === 1 ? "Gruppe" : "Gruppen"}, ${geraete.size} ${geraete.size === 1 ? "Gerät" : "Geräte"}.`}
              </p>
            </>
          ))}
      </fieldset>
      <div className="aktionen">
        <button className="knopf knopf-haupt" disabled={laeuft || (eingeschraenkt && anzahl === 0)}>
          Speichern
        </button>
        <button type="button" className="knopf" onClick={props.onFertig}>
          Abbrechen
        </button>
      </div>
    </form>
  );
}

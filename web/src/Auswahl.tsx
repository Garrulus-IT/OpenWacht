// SPDX-License-Identifier: AGPL-3.0-only

// Auswahl in Listen (1.0.23): Einträge per Kästchen markieren und für alle
// zusammen eine Aktion ausführen. Ein Baustein für alle Listen, damit sich
// das Markieren überall gleich anfühlt: Kästchen je Zeile, „alle“ im Kopf,
// unten eine Leiste mit der Zahl, den Aktionen und „Auswahl aufheben“.

import { useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from "react";

export interface Auswahl {
  // markierte IDs, nur solche, die es in der Liste noch gibt
  ids: string[];
  hat: (id: string) => boolean;
  setze: (id: string, an: boolean) => void;
  // mehrere auf einmal markieren oder abwählen
  setzeAlle: (ids: string[], an: boolean) => void;
  leeren: () => void;
}

// useAuswahl merkt sich die markierten IDs. Verschwindet ein Eintrag aus der
// Liste (z. B. Alarm bestätigt oder beendet), fällt er aus der Auswahl.
export function useAuswahl(moeglich: string[]): Auswahl {
  const [wahl, setWahl] = useState<Set<string>>(() => new Set());
  const schluessel = moeglich.join(",");
  const da = useMemo(() => new Set(schluessel ? schluessel.split(",") : []), [schluessel]);
  useEffect(() => {
    setWahl((w) => {
      const n = new Set([...w].filter((id) => da.has(id)));
      return n.size === w.size ? w : n;
    });
  }, [da]);
  const setze = useCallback((id: string, an: boolean) => {
    setWahl((w) => {
      const n = new Set(w);
      if (an) n.add(id);
      else n.delete(id);
      return n;
    });
  }, []);
  const setzeAlle = useCallback((ids: string[], an: boolean) => {
    setWahl((w) => {
      const n = new Set(w);
      for (const id of ids) {
        if (an) n.add(id);
        else n.delete(id);
      }
      return n;
    });
  }, []);
  const leeren = useCallback(() => setWahl(new Set()), []);
  const ids = useMemo(() => [...wahl].filter((id) => da.has(id)), [wahl, da]);
  const hat = useCallback((id: string) => wahl.has(id) && da.has(id), [wahl, da]);
  return { ids, hat, setze, setzeAlle, leeren };
}

// AlleKaestchen: „alle“ im Kopf einer Liste; halb gesetzt, wenn nur ein Teil
// markiert ist. text "" zeigt nur das Kästchen (Kopf einer Tabellenspalte).
export function AlleKaestchen(props: { auswahl: Auswahl; ids: string[]; text?: string }) {
  const { auswahl, ids } = props;
  const zahl = ids.filter((id) => auswahl.hat(id)).length;
  const ref = useRef<HTMLInputElement>(null);
  useEffect(() => {
    if (ref.current) ref.current.indeterminate = zahl > 0 && zahl < ids.length;
  }, [zahl, ids.length]);
  return (
    <label className="haken auswahl-alle">
      <input
        ref={ref}
        type="checkbox"
        disabled={ids.length === 0}
        checked={ids.length > 0 && zahl === ids.length}
        onChange={(e) => auswahl.setzeAlle(ids, e.target.checked)}
        aria-label={props.text === "" ? "alle auswählen" : undefined}
      />
      {props.text !== "" && <span>{props.text ?? "alle auswählen"}</span>}
    </label>
  );
}

// ZeilenKaestchen: Kästchen am Anfang einer Zeile; die Beschriftung bleibt
// für Bildschirmleser lesbar, sichtbar ist nur das Kästchen.
export function ZeilenKaestchen(props: { auswahl: Auswahl; id: string; name: string }) {
  return (
    <input
      type="checkbox"
      className="auswahl-kaestchen"
      checked={props.auswahl.hat(props.id)}
      onChange={(e) => props.auswahl.setze(props.id, e.target.checked)}
      aria-label={`${props.name} auswählen`}
    />
  );
}

// AuswahlLeiste: bleibt unten am Rand stehen, solange etwas markiert ist.
export function AuswahlLeiste(props: {
  auswahl: Auswahl;
  // Einzahl und Mehrzahl, z. B. ["Alarm", "Alarme"]
  wort: [string, string];
  children: ReactNode;
}) {
  const n = props.auswahl.ids.length;
  if (n === 0) return null;
  return (
    <div className="ordnen-leiste auswahl-leiste" role="region" aria-label="Auswahl">
      <strong aria-live="polite">
        {n === 1 ? `1 ${props.wort[0]}` : `${n} ${props.wort[1]}`} ausgewählt
      </strong>
      {props.children}
      <button type="button" className="knopf-text auswahl-aufheben" onClick={props.auswahl.leeren}>
        Auswahl aufheben
      </button>
    </div>
  );
}

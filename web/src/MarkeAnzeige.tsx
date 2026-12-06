// SPDX-License-Identifier: AGPL-3.0-only

// Erscheinungsbild in der Oberfläche (1.0.18): eigenes Logo und eigener Name
// in der Seitenleiste und auf der Anmeldeseite, Hinweis und Bild auf der
// Anmeldeseite, eigene Fußzeile. Ohne eigenes Erscheinungsbild bleibt alles
// wie in der Familie (Zeichen, Wortmarke „OpenWacht“).

import { useEffect, useState, type ReactNode } from "react";
import { dateiAdresse, logoAdresse, MARKE_EREIGNIS, MarkeKontext, useMarke, useMarkeLaden } from "./markeLaufzeit";

/** Lädt das wirksame Erscheinungsbild (Installation bei leerem Mandanten)
 *  und lädt es nach jedem Speichern neu. */
export function MarkeRahmen({ mandant, children }: { mandant: string; children: ReactNode }) {
  const [stand, setStand] = useState(0);
  useEffect(() => {
    const neu = () => setStand((x) => x + 1);
    window.addEventListener(MARKE_EREIGNIS, neu);
    return () => window.removeEventListener(MARKE_EREIGNIS, neu);
  }, []);
  const marke = useMarkeLaden(mandant, stand);
  return <MarkeKontext.Provider value={marke}>{children}</MarkeKontext.Provider>;
}

/** Name: eigener Name ungeteilt, sonst „Open“ fett und der Rest normal. */
export function MarkenName() {
  const marke = useMarke();
  const name = marke.name || "OpenWacht";
  if (name.startsWith("Open") && name.length > 4) {
    return (
      <span>
        Open<span className="wortmarke-rest">{name.slice(4)}</span>
      </span>
    );
  }
  return <span className="wortmarke-rest">{name}</span>;
}

/** Eigenes Logo auf heller Platte, sonst das übergebene Zeichen. */
export function MarkenZeichen({ gross = false, sonst }: { gross?: boolean; sonst: ReactNode }) {
  const marke = useMarke();
  if (!marke.logo.hell) return <>{sonst}</>;
  return (
    <span className={gross ? "logo-platte gross" : "logo-platte"}>
      <img src={logoAdresse(marke, false)} alt="" />
    </span>
  );
}

/** Bild und Hinweis für die Anmeldeseite, wenn gesetzt. */
export function AnmeldeZusatz() {
  const marke = useMarke();
  return (
    <>
      {marke.dateien.anmeldebild && <img className="anmelde-bild" src={dateiAdresse(marke, "anmeldebild")} alt="" />}
      {marke.hinweis_anmeldung && <p className="anmelde-hinweis">{marke.hinweis_anmeldung}</p>}
    </>
  );
}

/** Eigene Fußzeile; ohne Eintrag nichts (OpenWacht hat sonst keine). */
export function MarkenFusszeile() {
  const marke = useMarke();
  if (!marke.fusszeile) return null;
  return <p className="leiste-fusszeile">{marke.fusszeile}</p>;
}

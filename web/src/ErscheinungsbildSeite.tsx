// SPDX-License-Identifier: AGPL-3.0-only

import { useEffect, useState } from "react";
import type { Ich } from "./api";
import type { Bereich } from "./bereich";
import { Erscheinungsbild } from "./Erscheinungsbild";
import { ladeErscheinungsbildTexte } from "./erscheinungsbildUmgebung";

// Verwaltung › Erscheinungsbild (1.0.18): Vorgabe der Installation (nur
// Betreiber, mit Code) und je Mandant (Admins des Mandanten). Die Seite
// selbst kommt unverändert aus dem Modul erscheinungsbild.

export function ErscheinungsbildSeite({ ich, bereich }: { ich: Ich; bereich: Bereich }) {
  const [bereit, setBereit] = useState(false);
  const [fehler, setFehler] = useState("");
  const admin = bereich.mandant.rolle === "admin";
  const [ebene, setEbene] = useState<"installation" | "mandant">(ich.betreiber ? "installation" : "mandant");
  useEffect(() => {
    ladeErscheinungsbildTexte()
      .then(() => setBereit(true))
      .catch((e: unknown) => setFehler(e instanceof Error ? e.message : String(e)));
  }, []);
  if (fehler) return <p className="meldung meldung-fehler">{fehler}</p>;
  if (!bereit) return <p className="klein">Lädt …</p>;
  if (!ich.betreiber && !admin) {
    return (
      <section className="ansicht">
        <h1 className="sr-only">Erscheinungsbild</h1>
        <p className="leer">Das Erscheinungsbild ändern der Betreiber (für die Installation) und die Admins eines Mandanten.</p>
      </section>
    );
  }
  const wahl = ebene === "mandant" && admin ? bereich.mandant.id : ich.betreiber ? "installation" : bereich.mandant.id;
  return (
    <section className="ansicht eb-rahmen" aria-labelledby="eb-titel">
      <h1 id="eb-titel" className="sr-only">
        Erscheinungsbild
      </h1>
      {ich.betreiber && admin && (
        <fieldset className="eb-auswahl">
          <legend className="sr-only">Ebene</legend>
          <label className="haken-feld">
            <input type="radio" name="eb-ebene" checked={ebene === "installation"} onChange={() => setEbene("installation")} />
            <span>Installation (Vorgabe für alle)</span>
          </label>
          <label className="haken-feld">
            <input type="radio" name="eb-ebene" checked={ebene === "mandant"} onChange={() => setEbene("mandant")} />
            <span>Mandant {bereich.mandant.name}</span>
          </label>
        </fieldset>
      )}
      <Erscheinungsbild key={wahl} ebene={wahl} />
    </section>
  );
}

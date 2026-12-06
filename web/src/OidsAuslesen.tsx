// SPDX-License-Identifier: AGPL-3.0-only

// OIDs auslesen (1.0.16): Ein Admin liest einen Teilbaum des Geräts und lädt
// ihn als Textdatei herunter (wie snmpwalk). Damit sieht man, welche OIDs ein
// Modell wirklich kennt, und baut daraus Sensoren oder Vorlagensätze. Fragt
// ein Sammler das Gerät ab, erledigt er den Auftrag beim nächsten Abgleich.

import { useEffect, useState } from "react";
import { api } from "./api";

interface Stand {
  id: string;
  teilbaum: string;
  fertig: boolean;
  sammler: boolean;
  fehler?: string;
  zeilen?: number;
}

const vorschlaege: [string, string][] = [
  ["1.3.6.1.4.1", "Alle Hersteller (private OIDs)"],
  ["1.3.6.1.4.1.2356", "LANCOM"],
  ["1.3.6.1.2.1", "Standard (MIB-2)"],
];

export function OidsAuslesen(props: { geraetId: string; geraetName: string }) {
  const [offen, setOffen] = useState(false);
  const [basis, setBasis] = useState("1.3.6.1.4.1");
  const [stand, setStand] = useState<Stand | null>(null);
  const [fehler, setFehler] = useState("");
  const pfad = `/api/v1/geraete/${props.geraetId}/snmp/auslesen`;

  useEffect(() => {
    if (!stand || stand.fertig) return;
    const t = setTimeout(async () => {
      try {
        setStand(await api<Stand>("GET", `${pfad}/${stand.id}`));
      } catch (e) {
        setFehler(e instanceof Error ? e.message : String(e));
        setStand(null);
      }
    }, 1500);
    return () => clearTimeout(t);
  }, [stand, pfad]);

  const starten = async () => {
    setFehler("");
    try {
      setStand(await api<Stand>("POST", pfad, { basis }));
    } catch (e) {
      setFehler(e instanceof Error ? e.message : String(e));
    }
  };

  if (!offen) {
    return (
      <button type="button" className="knopf-text" onClick={() => setOffen(true)}>
        OIDs auslesen …
      </button>
    );
  }
  const laeuft = stand !== null && !stand.fertig;
  return (
    <div className="einschub oids-auslesen">
      <h4 className="einschub-titel">OIDs auslesen</h4>
      <p className="hinweis">
        Liest einen Teilbaum von „{props.geraetName}“ (nur lesend, höchstens 20 000 Zeilen) und bietet ihn als Textdatei an, im
        Format von <code>snmpwalk -On</code>. Die Datei kann vertrauliche Werte des Geräts enthalten; sie wird nicht gespeichert und
        steht eine Stunde zum Herunterladen bereit.
      </p>
      <label className="feld">
        <span>Teilbaum</span>
        <input value={basis} onChange={(e) => setBasis(e.target.value)} spellCheck={false} disabled={laeuft} />
      </label>
      <p className="klein">
        {vorschlaege.map(([o, t], i) => (
          <span key={o}>
            {i > 0 && " · "}
            <button type="button" className="knopf-text" onClick={() => setBasis(o)} disabled={laeuft}>
              {t}
            </button>
          </span>
        ))}
      </p>
      {fehler && (
        <p className="meldung meldung-fehler" role="alert">
          {fehler}
        </p>
      )}
      {stand && (
        <p className={stand.fehler ? "meldung meldung-fehler" : "meldung"} role="status">
          {!stand.fertig
            ? stand.sammler
              ? "Wartet auf den Sammler (er holt den Auftrag beim nächsten Abgleich, meist innerhalb einer Minute) …"
              : "Liest …"
            : stand.fehler
              ? stand.fehler
              : `${stand.zeilen ?? 0} Zeilen gelesen.`}
        </p>
      )}
      <div className="aktionen">
        <button type="button" className="knopf knopf-haupt" onClick={() => void starten()} disabled={laeuft || !basis.trim()}>
          {laeuft ? "Liest …" : "Auslesen"}
        </button>
        {stand?.fertig && !stand.fehler && (
          <a className="knopf" href={`${pfad}/${stand.id}/datei`} download>
            Datei herunterladen
          </a>
        )}
        <button type="button" className="knopf" onClick={() => setOffen(false)}>
          Schließen
        </button>
      </div>
    </div>
  );
}

// SPDX-License-Identifier: AGPL-3.0-only

// Geräte aus einer CSV-Datei anlegen (Etappe 27): erst prüfen, dann anlegen.
// Die Zentrale legt alles in einer Transaktion an; hat eine Zeile einen
// Fehler, wird nichts angelegt. Gibt es einen Namen schon (1.0.16), wählt man
// je Zeile: überspringen, aktualisieren (Adresse, Gruppe) oder löschen und
// neu anlegen. Nach dem Anlegen lässt sich jedes Gerät wieder entfernen.

import { useState, type ChangeEvent } from "react";
import { api, ApiError, type Mandant } from "./api";

interface Zeile {
  zeile: number;
  name: string;
  ok: boolean;
  fehler?: string;
  vorhanden?: boolean;
  aktion?: string;
  hinweis?: string;
  id?: string;
  gruppe?: string;
  profil?: string;
  vorlage?: string;
}

interface Antwort {
  zeilen: Zeile[];
  fehlerhaft: number;
  angelegt: number;
  aktualisiert?: number;
  uebersprungen?: number;
  fehler?: string;
}

type Wahl = "" | "ueberspringen" | "aktualisieren" | "neu";

const wahlText: Record<Exclude<Wahl, "">, string> = {
  ueberspringen: "Überspringen",
  aktualisieren: "Aktualisieren (Adresse, Gruppe)",
  neu: "Löschen und neu anlegen",
};

const aktionText: Record<string, string> = {
  angelegt: "Angelegt",
  ueberspringen: "Übersprungen",
  aktualisieren: "Aktualisiert",
  neu: "Gelöscht und neu angelegt",
};

const schluessel = (name: string) => name.trim().toLowerCase();

const beispiel =
  "name;adresse;gruppe;profil;vorlage\nsw-hauptsitz-01;10.10.0.2;Hauptsitz/Keller;Switches;Ping mit Verlust\ndrucker-2og;drucker2.lan;;;";

export function GeraeteImport(props: { mandant: Mandant; onSchliessen: (angelegt: boolean) => void; melden: (e: unknown) => void }) {
  const [text, setText] = useState("");
  const [ergebnis, setErgebnis] = useState<Antwort | null>(null);
  const [geprueft, setGeprueft] = useState("");
  const [fehler, setFehler] = useState("");
  const [arbeitet, setArbeitet] = useState(false);
  // Auswahl je vorhandenem Namen (klein geschrieben)
  const [wahl, setWahl] = useState<Record<string, Wahl>>({});
  const [geprueftWahl, setGeprueftWahl] = useState("");
  // nach dem Anlegen: Ergebnis mit IDs, und was schon wieder entfernt ist
  const [fertig, setFertig] = useState<Antwort | null>(null);
  const [entfernt, setEntfernt] = useState<Record<string, boolean>>({});
  const [alleFragen, setAlleFragen] = useState(false);

  const wahlJSON = JSON.stringify(wahl);
  const senden = async (nurPruefen: boolean) => {
    setFehler("");
    setArbeitet(true);
    const vorhanden = Object.fromEntries(Object.entries(wahl).filter(([, w]) => w !== ""));
    try {
      const r = await api<Antwort>("POST", `/api/v1/mandanten/${props.mandant.id}/geraete/import`, {
        csv: text,
        nur_pruefen: nurPruefen,
        vorhanden,
      });
      if (nurPruefen) {
        setErgebnis(r);
        setGeprueft(text);
        setGeprueftWahl(wahlJSON);
      } else {
        setFertig(r);
      }
    } catch (err) {
      if (err instanceof ApiError && Array.isArray(err.body.zeilen)) {
        setErgebnis(err.body as unknown as Antwort);
        setGeprueft(text);
        setGeprueftWahl(wahlJSON);
      } else {
        setErgebnis(null);
        setFehler(err instanceof Error ? err.message : String(err));
      }
    } finally {
      setArbeitet(false);
    }
  };

  const datei = async (e: ChangeEvent<HTMLInputElement>) => {
    const f = e.target.files?.[0];
    if (!f) return;
    if (f.size > 32 * 1024 * 1024) {
      setFehler("Die Datei ist zu groß (höchstens 32 MiB).");
      return;
    }
    setText(await f.text());
    setErgebnis(null);
  };

  const entfernen = async (z: Zeile) => {
    if (!z.id) return;
    setFehler("");
    try {
      // wie „Gerät löschen“ mit bestätigtem Namen: auch Sensoren und SNMP-Abfrage
      await api("DELETE", `/api/v1/geraete/${z.id}`, { bestaetigung: z.name });
      setEntfernt((e) => ({ ...e, [z.id!]: true }));
    } catch (err) {
      props.melden(err);
    }
  };

  if (fertig) {
    const neu = fertig.zeilen.filter((z) => z.id && (z.aktion === "angelegt" || z.aktion === "neu"));
    const offen = neu.filter((z) => !entfernt[z.id!]);
    return (
      <div className="einschub">
        <div className="formular formular-flach">
          <h3 className="einschub-titel">Geräte importiert</h3>
          <p className="meldung meldung-ok formular-voll" role="status">
            {fertig.angelegt} angelegt
            {fertig.aktualisiert ? `, ${fertig.aktualisiert} aktualisiert` : ""}
            {fertig.uebersprungen ? `, ${fertig.uebersprungen} übersprungen` : ""}.
          </p>
          <div className="tabelle-rahmen formular-voll">
            <table className="tabelle">
              <thead>
                <tr>
                  <th scope="col">Zeile</th>
                  <th scope="col">Name</th>
                  <th scope="col">Ergebnis</th>
                  <th scope="col">
                    <span className="sr-only">Aktion</span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {fertig.zeilen.map((z) => (
                  <tr key={z.zeile}>
                    <td>{z.zeile}</td>
                    <td className="name umbruch">{z.name}</td>
                    <td className="umbruch">
                      {z.id && entfernt[z.id] ? "Wieder entfernt" : (aktionText[z.aktion ?? "angelegt"] ?? z.aktion)}
                      {z.hinweis && <span className="hinweis"> · {z.hinweis}</span>}
                    </td>
                    <td>
                      {z.id && (z.aktion === "angelegt" || z.aktion === "neu") && !entfernt[z.id] && (
                        <button type="button" className="knopf-text" onClick={() => void entfernen(z)}>
                          Wieder entfernen
                        </button>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          {fehler && (
            <p className="meldung meldung-fehler formular-voll" role="alert">
              {fehler}
            </p>
          )}
          <div className="aktionen">
            {offen.length > 1 && !alleFragen && (
              <button type="button" className="knopf" onClick={() => setAlleFragen(true)}>
                Alle {offen.length} neuen wieder entfernen …
              </button>
            )}
            {offen.length > 1 && alleFragen && (
              <>
                <span className="hinweis">{offen.length} Geräte mit ihren Sensoren löschen?</span>
                <button
                  type="button"
                  className="knopf knopf-gefahr"
                  onClick={async () => {
                    setAlleFragen(false);
                    for (const z of offen) await entfernen(z);
                  }}
                >
                  Ja, entfernen
                </button>
                <button type="button" className="knopf" onClick={() => setAlleFragen(false)}>
                  Nein
                </button>
              </>
            )}
            <button type="button" className="knopf knopf-haupt" onClick={() => props.onSchliessen(true)}>
              Fertig
            </button>
          </div>
        </div>
      </div>
    );
  }

  const bereit =
    ergebnis !== null && ergebnis.fehlerhaft === 0 && geprueft === text && geprueftWahl === wahlJSON && text.trim() !== "";
  const vorhandene = ergebnis?.zeilen.filter((z) => z.vorhanden) ?? [];
  const alleWaehlen = (w: Wahl) => setWahl(Object.fromEntries(vorhandene.map((z) => [schluessel(z.name), w])));
  return (
    <div className="einschub">
      <div className="formular formular-flach">
        <h3 className="einschub-titel">Geräte importieren (CSV)</h3>
        <p className="hinweis formular-voll">
          Neue Geräte in „{props.mandant.name}“. Kopfzeile mit den Spalten{" "}
          <code>name;adresse;gruppe;profil;vorlage</code> (Trennzeichen <code>;</code> oder <code>,</code>, nur <code>name</code> ist
          Pflicht). Gruppen als Pfad <code>Oben/Unten</code>, sie müssen schon bestehen. Profil ist ein SNMP-Profil (nur Admins), Vorlage
          eine Sensor-Vorlage ohne Agent oder ein Vorlagensatz; Sensoren für bestimmte Modelle entstehen nach der ersten
          SNMP-Abfrage.
        </p>
        <label className="feld formular-voll">
          <span>Datei</span>
          <input type="file" accept=".csv,text/csv,text/plain" onChange={(e) => void datei(e)} />
        </label>
        <label className="feld formular-voll">
          <span>Inhalt</span>
          <textarea
            className="csv-feld"
            rows={8}
            spellCheck={false}
            value={text}
            placeholder={beispiel}
            onChange={(e) => {
              setText(e.target.value);
              setErgebnis(null);
            }}
          />
        </label>
        {fehler && (
          <p className="meldung meldung-fehler formular-voll" role="alert">
            {fehler}
          </p>
        )}
        {ergebnis && (
          <div className="formular-voll">
            <p className={ergebnis.fehlerhaft ? "meldung meldung-fehler" : "meldung meldung-ok"} role="status">
              {ergebnis.fehlerhaft
                ? `${ergebnis.fehlerhaft} von ${ergebnis.zeilen.length} Zeilen haben Fehler. Bitte korrigieren und erneut prüfen; angelegt wird nur alles oder nichts.`
                : `${ergebnis.zeilen.length} ${ergebnis.zeilen.length === 1 ? "Zeile ist" : "Zeilen sind"} bereit.`}
            </p>
            {vorhandene.length > 0 && (
              <p className="hinweis">
                {vorhandene.length} {vorhandene.length === 1 ? "Name gibt" : "Namen gibt"} es schon. Für alle:{" "}
                <button type="button" className="knopf-text" onClick={() => alleWaehlen("ueberspringen")}>
                  überspringen
                </button>{" "}
                ·{" "}
                <button type="button" className="knopf-text" onClick={() => alleWaehlen("aktualisieren")}>
                  aktualisieren
                </button>{" "}
                ·{" "}
                <button type="button" className="knopf-text" onClick={() => alleWaehlen("neu")}>
                  löschen und neu anlegen
                </button>
                . Danach erneut prüfen.
              </p>
            )}
            <div className="tabelle-rahmen">
              <table className="tabelle">
                <thead>
                  <tr>
                    <th scope="col">Zeile</th>
                    <th scope="col">Name</th>
                    <th scope="col">Gruppe</th>
                    <th scope="col">Profil</th>
                    <th scope="col">Vorlage</th>
                    <th scope="col">Ergebnis</th>
                    <th scope="col">Vorhanden</th>
                  </tr>
                </thead>
                <tbody>
                  {ergebnis.zeilen.map((z) => (
                    <tr key={z.zeile} className={z.ok ? undefined : "zeile-fehler"}>
                      <td>{z.zeile}</td>
                      <td className="name umbruch">{z.name}</td>
                      <td className="umbruch">{z.gruppe}</td>
                      <td className="umbruch">{z.profil}</td>
                      <td className="umbruch">{z.vorlage}</td>
                      <td className="umbruch">
                        {z.ok ? (aktionText[z.aktion ?? "angelegt"] ?? "OK") : z.fehler}
                        {z.hinweis && <span className="hinweis"> · {z.hinweis}</span>}
                      </td>
                      <td>
                        {z.vorhanden && (
                          <select
                            aria-label={`Vorhandenes Gerät ${z.name}`}
                            value={wahl[schluessel(z.name)] ?? ""}
                            onChange={(e) => setWahl({ ...wahl, [schluessel(z.name)]: e.target.value as Wahl })}
                          >
                            <option value="">Bitte wählen</option>
                            {(Object.keys(wahlText) as Exclude<Wahl, "">[]).map((w) => (
                              <option key={w} value={w}>
                                {wahlText[w]}
                              </option>
                            ))}
                          </select>
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        )}
        <div className="aktionen">
          <button type="button" className="knopf" disabled={arbeitet || !text.trim()} onClick={() => void senden(true)}>
            {arbeitet ? "Prüft …" : "Prüfen"}
          </button>
          <button type="button" className="knopf knopf-haupt" disabled={arbeitet || !bereit} onClick={() => void senden(false)}>
            {bereit ? `${ergebnis.zeilen.length} übernehmen` : "Übernehmen"}
          </button>
          <button type="button" className="knopf" onClick={() => props.onSchliessen(false)}>
            Abbrechen
          </button>
        </div>
      </div>
    </div>
  );
}

// SPDX-License-Identifier: AGPL-3.0-only

// Netz durchsuchen (1.0.22): Bereich angeben, die Zentrale pingt jede Adresse
// und fragt mit einem Zugangsprofil per SNMP nach Name und Typ. Die Liste
// zeigt nur Adressen ohne Gerät; „Zum Monitoring hinzufügen“ legt Gerät und
// SNMP-Abfrage (mit Profil) bzw. einen Ping-Sensor an.

import { useEffect, useState, type FormEvent } from "react";
import { api, type Gruppe, type Mandant } from "./api";
import { optionen } from "./Gruppen";
import { useSnmpProfile } from "./Snmp";

interface Fund {
  adresse: string;
  name: string;
  dns?: string;
  ping: boolean;
  ping_ms?: number;
  snmp: boolean;
  beschreibung?: string;
  snmp_name?: string;
  standort?: string;
  objekt_id?: string;
  snmp_fehler?: string;
}

interface Stand {
  auftrag: string;
  bereich: string;
  profil: string;
  gesamt: number;
  geprueft: number;
  fertig: boolean;
  abgebrochen: boolean;
  fehler: string;
  funde: Fund[];
  bekannt: number;
}

export function NetzSuche(props: {
  mandant: Mandant;
  gruppen: Gruppe[];
  onSchliessen: (angelegt: boolean) => void;
  melden: (e: unknown) => void;
}) {
  const { mandant, melden } = props;
  const profile = useSnmpProfile(mandant.id);
  const [bereich, setBereich] = useState("");
  const [profil, setProfil] = useState("");
  const [auftrag, setAuftrag] = useState("");
  const [stand, setStand] = useState<Stand | null>(null);
  const [wahl, setWahl] = useState<Set<string>>(new Set());
  const [namen, setNamen] = useState<Record<string, string>>({});
  const [gruppe, setGruppe] = useState("");
  const [laeuft, setLaeuft] = useState(false);
  const [ergebnis, setErgebnis] = useState<{ ok: number; fehler: string[] } | null>(null);
  const [angelegt, setAngelegt] = useState(false);

  // Stand abfragen, solange die Suche läuft (danach einmal nach jedem Hinzufügen)
  useEffect(() => {
    if (!auftrag) return;
    let aus = false;
    let t = 0;
    const holen = async () => {
      try {
        const s = await api<Stand>("GET", `/api/v1/netzsuche/${auftrag}`);
        if (aus) return;
        setStand(s);
        if (!s.fertig) t = window.setTimeout(() => void holen(), 1500);
      } catch (e) {
        if (!aus) melden(e);
      }
    };
    void holen();
    return () => {
      aus = true;
      window.clearTimeout(t);
    };
  }, [auftrag, melden]);

  const starten = async (e: FormEvent) => {
    e.preventDefault();
    setErgebnis(null);
    setWahl(new Set());
    setStand(null);
    try {
      const r = await api<{ auftrag: string }>("POST", `/api/v1/mandanten/${mandant.id}/netzsuche`, { bereich, profil });
      setAuftrag(r.auftrag);
    } catch (err) {
      melden(err);
    }
  };
  const abbrechen = async () => {
    try {
      await api("DELETE", `/api/v1/netzsuche/${auftrag}`);
    } catch (err) {
      melden(err);
    }
  };

  const profilDaten = profile.find((p) => p.id === (stand?.profil ?? profil));
  const funde = stand?.funde ?? [];
  const alleGewaehlt = funde.length > 0 && funde.every((f) => wahl.has(f.adresse));

  const hinzufuegen = async () => {
    setLaeuft(true);
    const fehler: string[] = [];
    let ok = 0;
    for (const f of funde.filter((x) => wahl.has(x.adresse))) {
      const name = (namen[f.adresse] ?? f.name).trim() || f.adresse;
      try {
        const g = await api<{ id: string }>("POST", `/api/v1/mandanten/${mandant.id}/geraete`, {
          name,
          adresse: f.adresse,
          gruppe_id: gruppe,
        });
        if (f.snmp && profilDaten) {
          await api("PUT", `/api/v1/geraete/${g.id}/snmp`, { version: profilDaten.version, adresse: f.adresse, profil: profilDaten.id });
        } else {
          await api("POST", `/api/v1/geraete/${g.id}/checks`, { typ: "ping", ziel: { host: f.adresse } });
        }
        ok++;
      } catch (err) {
        fehler.push(`${f.adresse} (${name}): ${err instanceof Error ? err.message : String(err)}`);
      }
    }
    setErgebnis({ ok, fehler });
    if (ok) setAngelegt(true);
    setWahl(new Set());
    setLaeuft(false);
    // Liste neu laden: Angelegte fallen heraus
    try {
      setStand(await api<Stand>("GET", `/api/v1/netzsuche/${auftrag}`));
    } catch (err) {
      melden(err);
    }
  };

  return (
    <section className="einschub" aria-labelledby="netzsuche-titel">
      <h3 id="netzsuche-titel" className="einschub-titel">
        Netz durchsuchen
      </h3>
      <form className="formular formular-flach" onSubmit={starten}>
        <label className="feld">
          <span>Bereich (z. B. 10.64.13.0/24, höchstens /16)</span>
          <input required value={bereich} onChange={(e) => setBereich(e.target.value)} placeholder="10.64.13.0/24" />
        </label>
        <label className="feld">
          <span>SNMP-Zugangsprofil (für Name und Gerätetyp)</span>
          <select value={profil} onChange={(e) => setProfil(e.target.value)}>
            <option value="">ohne SNMP (nur Ping und DNS)</option>
            {profile.map((p) => (
              <option key={p.id} value={p.id}>
                {p.name} (SNMP {p.version === "3" ? "v3" : `v${p.version}`})
              </option>
            ))}
          </select>
        </label>
        <p className="hinweis klein formular-voll">
          Die Zentrale pingt jede Adresse des Bereichs (64 gleichzeitig) und fragt mit dem Profil per SNMP nach Name, Beschreibung und Typ,
          auch bei Geräten, die keinen Ping beantworten. Erlaubt sind nur Bereiche in den freigegebenen Netzen. Die Suche steht im
          Audit-Log; das Ergebnis bleibt eine Stunde im Speicher der Zentrale und wird nicht gespeichert. Adressen, die schon zu einem Gerät
          gehören, erscheinen nicht.
        </p>
        <div className="aktionen formular-voll">
          <button className="knopf knopf-haupt" disabled={!!stand && !stand.fertig}>
            {stand && !stand.fertig ? "Sucht …" : "Suche starten"}
          </button>
          {stand && !stand.fertig && (
            <button type="button" className="knopf" onClick={() => void abbrechen()}>
              Abbrechen
            </button>
          )}
          <button type="button" className="knopf" onClick={() => props.onSchliessen(angelegt)}>
            Schließen
          </button>
        </div>
      </form>

      {stand && (
        <>
          <p className="klein" role="status" aria-live="polite">
            {stand.bereich}: {stand.geprueft} von {stand.gesamt} Adressen geprüft
            {stand.fertig ? (stand.abgebrochen ? ", abgebrochen" : ", fertig") : " …"} · {funde.length}{" "}
            {funde.length === 1 ? "neues Gerät" : "neue Geräte"}
            {stand.bekannt ? ` · ${stand.bekannt} schon überwacht` : ""}
          </p>
          {stand.fehler && <p className="meldung meldung-fehler">{stand.fehler}</p>}
          {funde.length > 0 && (
            <>
              <div className="tabelle-rahmen">
                <table className="tabelle">
                  <thead>
                    <tr>
                      <th scope="col">
                        <input
                          type="checkbox"
                          aria-label="alle auswählen"
                          checked={alleGewaehlt}
                          onChange={(e) => setWahl(e.target.checked ? new Set(funde.map((f) => f.adresse)) : new Set())}
                        />
                      </th>
                      <th scope="col">Adresse</th>
                      <th scope="col">Name</th>
                      <th scope="col">DNS</th>
                      <th scope="col">Ping</th>
                      <th scope="col">SNMP</th>
                      <th scope="col">Beschreibung</th>
                    </tr>
                  </thead>
                  <tbody>
                    {funde.map((f) => (
                      <tr key={f.adresse}>
                        <td>
                          <input
                            type="checkbox"
                            aria-label={`${f.adresse} auswählen`}
                            checked={wahl.has(f.adresse)}
                            onChange={(e) => {
                              const n = new Set(wahl);
                              if (e.target.checked) n.add(f.adresse);
                              else n.delete(f.adresse);
                              setWahl(n);
                            }}
                          />
                        </td>
                        <td className="mono">{f.adresse}</td>
                        <td>
                          <input
                            aria-label={`Name für ${f.adresse}`}
                            value={namen[f.adresse] ?? f.name}
                            maxLength={100}
                            onChange={(e) => setNamen({ ...namen, [f.adresse]: e.target.value })}
                          />
                        </td>
                        <td className="klein">{f.dns ?? ""}</td>
                        <td className="klein">{f.ping ? (f.ping_ms !== undefined ? `${f.ping_ms.toFixed(1)} ms` : "ja") : "nein"}</td>
                        <td className="klein" title={f.objekt_id ?? f.snmp_fehler ?? ""}>
                          {f.snmp ? `ja${f.standort ? `, ${f.standort}` : ""}` : f.snmp_fehler ? "keine Antwort" : "–"}
                        </td>
                        <td className="klein">{f.beschreibung ?? ""}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
              <div className="formular formular-flach">
                <label className="feld">
                  <span>In Gruppe</span>
                  <select value={gruppe} onChange={(e) => setGruppe(e.target.value)}>
                    <option value="">– keine –</option>
                    {optionen(props.gruppen, mandant.id).map((o) => (
                      <option key={o.id} value={o.id}>
                        {o.text}
                      </option>
                    ))}
                  </select>
                </label>
                <p className="hinweis klein formular-voll">
                  {profilDaten
                    ? `Mit SNMP-Antwort: Gerät mit SNMP-Abfrage über das Profil „${profilDaten.name}“, sonst mit Ping-Sensor.`
                    : "Jedes Gerät bekommt einen Ping-Sensor."}{" "}
                  Vorlagensätze lassen sich danach wie gewohnt anwenden.
                </p>
                <div className="aktionen formular-voll">
                  <button className="knopf knopf-haupt" disabled={laeuft || wahl.size === 0} onClick={() => void hinzufuegen()}>
                    {laeuft ? "Wird angelegt …" : `Zum Monitoring hinzufügen (${wahl.size})`}
                  </button>
                </div>
              </div>
            </>
          )}
          {ergebnis && (
            <div role="status">
              {ergebnis.ok > 0 && (
                <p className="meldung meldung-erfolg">
                  {ergebnis.ok} {ergebnis.ok === 1 ? "Gerät" : "Geräte"} angelegt.
                </p>
              )}
              {ergebnis.fehler.length > 0 && (
                <div className="meldung meldung-fehler">
                  <p>Nicht angelegt:</p>
                  <ul>
                    {ergebnis.fehler.map((x) => (
                      <li key={x}>{x}</li>
                    ))}
                  </ul>
                </div>
              )}
            </div>
          )}
        </>
      )}
    </section>
  );
}

// SPDX-License-Identifier: AGPL-3.0-only

import { Fragment, useCallback, useEffect, useState, type ReactNode } from "react";
import { api } from "./api";
import { bestaetigungFertig, CodeFeld } from "./Bestaetigung";

// Einstellungen › Installation (1.0.18): Betriebsart, eigene Wurzeln für
// ausgehende Verbindungen und die Sicherung im Betrieb mit Docker.

type PanelT = (p: { titel: string; id: string; rechts?: ReactNode; children: ReactNode }) => ReactNode;

function meldungText(e: unknown) {
  return e instanceof Error ? e.message : String(e);
}

function datum(s?: string | null) {
  return s ? new Date(s).toLocaleString("de-DE", { dateStyle: "short", timeStyle: "short" }) : "–";
}

function groesse(b: number | null | undefined) {
  if (b == null) return "–";
  const f = new Intl.NumberFormat("de-DE", { maximumFractionDigits: 1 });
  if (b >= 1024 ** 3) return f.format(b / 1024 ** 3) + " GB";
  if (b >= 1024 ** 2) return f.format(b / 1024 ** 2) + " MB";
  return f.format(Math.max(1, Math.round(b / 1024))) + " KB";
}

// --- Betriebsart -----------------------------------------------------------------

interface BetriebStand {
  art: "eigenes-https" | "proxy";
  aus_startoptionen: boolean;
  gespeichert: { proxy_url: string; proxy_adresse: string; vertraute_proxies: string[] | null };
  adresse: string;
  neustart_moeglich: boolean;
  container: boolean;
}

export function BetriebPanel({ Panel }: { Panel: PanelT }) {
  const [stand, setStand] = useState<BetriebStand | null>(null);
  const [proxy, setProxy] = useState(false);
  const [url, setUrl] = useState("");
  const [lauschen, setLauschen] = useState("");
  const [netze, setNetze] = useState("");
  const [code, setCode] = useState("");
  const [bearbeiten, setBearbeiten] = useState(false);
  const [fehler, setFehler] = useState("");
  const [info, setInfo] = useState("");
  const [arbeitet, setArbeitet] = useState(false);

  const laden = useCallback(async () => {
    try {
      const s = await api<BetriebStand>("GET", "/api/v1/einstellungen/betriebsart");
      setStand(s);
      setProxy(!!s.gespeichert.proxy_url || s.art === "proxy");
      setUrl(s.gespeichert.proxy_url || (s.art === "proxy" ? s.adresse : ""));
      setLauschen(s.gespeichert.proxy_adresse || "");
      setNetze((s.gespeichert.vertraute_proxies ?? []).join("\n"));
    } catch (e) {
      setFehler(meldungText(e));
    }
  }, []);
  useEffect(() => {
    void laden();
  }, [laden]);

  if (!stand) return fehler ? <p className="meldung meldung-fehler">{fehler}</p> : null;
  const speichern = async () => {
    setArbeitet(true);
    setFehler("");
    setInfo("");
    try {
      const r = await api<{ neustart: boolean }>("PUT", "/api/v1/einstellungen/betriebsart", {
        proxy_url: proxy ? url.trim() : "",
        proxy_adresse: proxy && !stand.container ? lauschen.trim() : "",
        vertraute_proxies: proxy ? netze.split(/[\s,;]+/).filter(Boolean) : [],
        code,
      });
      setCode("");
      setBearbeiten(false);
      setInfo(
        r.neustart
          ? "Gespeichert. Die Zentrale startet neu (etwa 15 Sekunden) und gilt danach in der neuen Betriebsart."
          : stand.aus_startoptionen
            ? "Gespeichert. Es gelten weiter die Startoptionen; die Einstellung greift, sobald sie aus der Unit entfernt sind."
            : "Gespeichert. Bitte die Zentrale neu starten (systemctl restart openwacht-zentrale).",
      );
      await laden();
    } catch (e) {
      setFehler(meldungText(e));
    } finally {
      setArbeitet(false);
    }
  };
  const gespeichertProxy = !!stand.gespeichert.proxy_url;
  return (
    <Panel
      id="einst-betriebsart"
      titel="Betriebsart"
      rechts={
        !bearbeiten && (
          <button className="knopf knopf-klein" onClick={() => setBearbeiten(true)}>
            Ändern …
          </button>
        )
      }
    >
      <dl className="zusammenfassung">
        <dt>Jetzt</dt>
        <dd>{stand.art === "proxy" ? "hinter einem Reverse Proxy" : "HTTPS durch die Zentrale"}</dd>
        <dt>Oberfläche</dt>
        <dd>{stand.adresse}</dd>
        {gespeichertProxy && (
          <>
            <dt>Vertraute Proxies</dt>
            <dd>{(stand.gespeichert.vertraute_proxies ?? []).join(", ") || "keine"}</dd>
          </>
        )}
      </dl>
      {stand.aus_startoptionen && (
        <p className="hinweis klein">
          Die Betriebsart kommt aus den Startoptionen (-basis-url, -adresse oder -tls-zertifikat in der Unit). Sie gehen vor; was hier
          steht, gilt erst ohne sie.
        </p>
      )}
      <p className="klein">
        Agent-Port (8444) und Trap-Empfang (162/udp) bleiben in beiden Betriebsarten direkt erreichbar: Ein Reverse Proxy kann die
        Client-Zertifikate der Agents nicht prüfen.
      </p>
      {info && <p className="meldung meldung-ok">{info}</p>}
      {bearbeiten && (
        <form
          className="formular"
          onSubmit={(e) => {
            e.preventDefault();
            void speichern();
          }}
        >
          <fieldset className="feld">
            <legend>Wer macht HTTPS?</legend>
            <label className="auswahl">
              <input type="radio" name="betriebsart" checked={!proxy} onChange={() => setProxy(false)} />
              <span>
                Die Zentrale selbst{" "}
                {stand.container ? "(Port 8443 im Container, nach außen OPENWACHT_PORT)" : "(Port 443 über openwacht-zentrale.socket)"}
              </span>
            </label>
            <label className="auswahl">
              <input type="radio" name="betriebsart" checked={proxy} onChange={() => setProxy(true)} />
              <span>Ein Reverse Proxy davor (Caddy, nginx, Traefik)</span>
            </label>
          </fieldset>
          {proxy && (
            <>
              <label className="feld">
                <span>Öffentliche Adresse des Proxys</span>
                <input className="mono" value={url} placeholder="https://wacht.firma.example" onChange={(e) => setUrl(e.target.value)} />
              </label>
              {stand.container ? (
                <p className="klein">
                  Im Container lauscht die Zentrale dafür auf Port 8080 (HTTP); nach außen legt ihn compose.yaml fest (OPENWACHT_PROXY_PORT,
                  Vorgabe 127.0.0.1:8080).
                </p>
              ) : (
                <label className="feld">
                  <span>Adresse zum Lauschen (HTTP)</span>
                  <input className="mono" value={lauschen} placeholder="127.0.0.1:8080" onChange={(e) => setLauschen(e.target.value)} />
                </label>
              )}
              <label className="feld">
                <span>Vertraute Proxies</span>
                <textarea
                  className="mono"
                  rows={3}
                  value={netze}
                  placeholder={stand.container ? "172.17.0.1" : "127.0.0.1"}
                  onChange={(e) => setNetze(e.target.value)}
                />
                <small className="klein">
                  Eine Adresse oder ein Netz je Zeile. Nur von dort übernimmt die Zentrale X-Forwarded-For für Drosselung, Sperren und
                  Audit-Log.
                </small>
              </label>
            </>
          )}
          <p className="hinweis">
            {stand.container
              ? "Die Zentrale startet danach im Container neu. Sperrt die neue Betriebsart den Zugang: docker compose exec zentrale openwacht-zentrale betriebsart-zuruecksetzen"
              : "Die Zentrale startet danach neu. Sperrt die neue Betriebsart den Zugang: sudo -E openwacht-zentrale betriebsart-zuruecksetzen (mit OPENWACHT_DB_EIGENTUEMER)"}
          </p>
          <CodeFeld wert={code} setWert={setCode} id="betriebsart-code" />
          <div className="knopf-reihe">
            <button type="button" className="knopf" onClick={() => setBearbeiten(false)}>
              Abbrechen
            </button>
            <button className="knopf knopf-haupt" disabled={arbeitet || !bestaetigungFertig(code)}>
              Speichern
            </button>
          </div>
        </form>
      )}
      {fehler && (
        <p className="meldung meldung-fehler" role="alert">
          {fehler}
        </p>
      )}
    </Panel>
  );
}

// --- Eigene Wurzeln --------------------------------------------------------------

interface Wurzel {
  name: string;
  fingerabdruck: string;
  gueltig_bis: string;
}

export function WurzelnPanel({ Panel }: { Panel: PanelT }) {
  const [liste, setListe] = useState<Wurzel[] | null>(null);
  const [pem, setPem] = useState("");
  const [code, setCode] = useState("");
  const [bearbeiten, setBearbeiten] = useState(false);
  const [fehler, setFehler] = useState("");
  const [info, setInfo] = useState("");
  const [arbeitet, setArbeitet] = useState(false);
  const laden = useCallback(async () => {
    try {
      const r = await api<{ pem: string; wurzeln: Wurzel[] }>("GET", "/api/v1/einstellungen/wurzeln");
      setListe(r.wurzeln);
      setPem(r.pem);
    } catch (e) {
      setFehler(meldungText(e));
    }
  }, []);
  useEffect(() => {
    void laden();
  }, [laden]);
  return (
    <Panel
      id="einst-wurzeln"
      titel="Eigene Wurzeln"
      rechts={
        !bearbeiten && (
          <button className="knopf knopf-klein" onClick={() => setBearbeiten(true)}>
            Bearbeiten
          </button>
        )
      }
    >
      <p className="klein">
        Wurzeln aus der eigenen PKI für ausgehende Verbindungen: Alarm per ntfy, Webhook und Mail, Firmenkonto, Verzeichnis und
        Webseiten-Sensoren, soweit dort keine eigene CA hinterlegt ist. Sie gelten zusätzlich zu denen des Systems (im Container: den
        eingebauten) und sofort, ohne Neustart.
      </p>
      {liste && liste.length === 0 && <p className="klein">Keine eigenen Wurzeln.</p>}
      {liste && liste.length > 0 && (
        <dl className="zusammenfassung">
          {liste.map((w) => (
            <Fragment key={w.fingerabdruck}>
              <dt>{w.name}</dt>
              <dd>
                <code className="abdruck">{w.fingerabdruck}</code>
                <br />
                gültig bis {datum(w.gueltig_bis)}
              </dd>
            </Fragment>
          ))}
        </dl>
      )}
      {info && <p className="meldung meldung-ok">{info}</p>}
      {bearbeiten && (
        <form
          className="formular"
          onSubmit={(e) => {
            e.preventDefault();
            setArbeitet(true);
            setFehler("");
            setInfo("");
            void api<{ anzahl: number }>("PUT", "/api/v1/einstellungen/wurzeln", { pem, code })
              .then(async (r) => {
                setCode("");
                setBearbeiten(false);
                setInfo(
                  r.anzahl === 0 ? "Gespeichert: keine eigenen Wurzeln mehr." : `Gespeichert: ${r.anzahl} Wurzel(n), gilt ab sofort.`,
                );
                await laden();
              })
              .catch((e) => setFehler(meldungText(e)))
              .finally(() => setArbeitet(false));
          }}
        >
          <label className="feld">
            <span>Wurzeln (PEM, mehrere hintereinander; leer = keine)</span>
            <textarea
              rows={5}
              className="mono"
              spellCheck={false}
              value={pem}
              placeholder="-----BEGIN CERTIFICATE-----"
              onChange={(e) => setPem(e.target.value)}
            />
            <small className="klein">Nur Wurzeln (CA), keine Schlüssel; höchstens 20.</small>
          </label>
          <CodeFeld wert={code} setWert={setCode} id="wurzeln-code" />
          <div className="knopf-reihe">
            <button type="button" className="knopf" onClick={() => setBearbeiten(false)}>
              Abbrechen
            </button>
            <button className="knopf knopf-haupt" disabled={arbeitet || !bestaetigungFertig(code)}>
              Speichern
            </button>
          </div>
        </form>
      )}
      {fehler && (
        <p className="meldung meldung-fehler" role="alert">
          {fehler}
        </p>
      )}
    </Panel>
  );
}

// --- Sicherung im Betrieb mit Docker ----------------------------------------------

interface SicherungLauf {
  id: number;
  art: "zeitplan" | "hand" | "vor-update";
  status: "offen" | "laeuft" | "fertig" | "fehler";
  angefordert: string;
  beendet?: string;
  datei?: string;
  groesse?: number;
  schluessel?: boolean;
  fehler?: string;
  von_version?: string;
  nach_version?: string;
  entfernt?: string;
}

interface SicherungStand {
  container: boolean;
  plan?: { aktiv: boolean; uhrzeit: string; aufbewahrung: number; schluessel_mitsichern: boolean };
  schleife_aktiv?: boolean;
  lebenszeichen?: string | null;
  ziel?: string | null;
  frei_bytes?: number | null;
  laeufe?: SicherungLauf[];
}

const artText: Record<SicherungLauf["art"], string> = { zeitplan: "nach Zeitplan", hand: "von Hand", "vor-update": "vor dem Update" };
const statusText: Record<SicherungLauf["status"], [string, string]> = {
  offen: ["wartet", "marke-unknown"],
  laeuft: ["läuft", "marke-warn"],
  fertig: ["fertig", "marke-ok"],
  fehler: ["Fehler", "marke-crit"],
};

export function ContainerSicherungPanel({ Panel }: { Panel: PanelT }) {
  const [stand, setStand] = useState<SicherungStand | null>(null);
  const [aktiv, setAktiv] = useState(true);
  const [uhrzeit, setUhrzeit] = useState("02:30");
  const [anzahl, setAnzahl] = useState("14");
  const [mitSchluessel, setMitSchluessel] = useState(true);
  const [code, setCode] = useState("");
  const [bearbeiten, setBearbeiten] = useState(false);
  const [alle, setAlle] = useState(false);
  const [fehler, setFehler] = useState("");
  const [info, setInfo] = useState("");
  const [arbeitet, setArbeitet] = useState(false);
  const laden = useCallback(async () => {
    try {
      const s = await api<SicherungStand>("GET", "/api/v1/einstellungen/container-sicherung");
      setStand(s);
      if (s.plan) {
        setAktiv(s.plan.aktiv);
        setUhrzeit(s.plan.uhrzeit);
        setAnzahl(String(s.plan.aufbewahrung));
        setMitSchluessel(s.plan.schluessel_mitsichern);
      }
    } catch (e) {
      setFehler(meldungText(e));
    }
  }, []);
  useEffect(() => {
    void laden();
  }, [laden]);
  const offen = stand?.laeufe?.some((l) => l.status === "offen" || l.status === "laeuft") ?? false;
  useEffect(() => {
    if (!offen) return;
    const id = window.setInterval(() => void laden(), 5000);
    return () => window.clearInterval(id);
  }, [offen, laden]);
  if (!stand || !stand.container) return null;
  const p = stand.plan;
  const laeufe = stand.laeufe ?? [];
  return (
    <Panel
      id="einst-container-sicherung"
      titel="Sicherung"
      rechts={
        !bearbeiten && (
          <button className="knopf knopf-klein" onClick={() => setBearbeiten(true)}>
            Bearbeiten
          </button>
        )
      }
    >
      <p className="klein">
        Im Container der Datenbank (Volume „sicherung“): pg_dump im Format custom mit Prüfsummen, auf Wunsch mit dem Hauptschlüssel. Vor
        jedem Update mit Migrationen sichert die Zentrale von selbst.
      </p>
      <p>
        {stand.schleife_aktiv ? (
          <>
            <span className="marke marke-ok">bereit</span> Sicherungsschleife meldet sich
          </>
        ) : (
          <>
            <span className="marke marke-crit">aus</span> Sicherungsschleife meldet sich nicht (docker compose logs db)
          </>
        )}
        {stand.frei_bytes != null && <span className="klein"> · frei im Volume: {groesse(stand.frei_bytes)}</span>}
      </p>
      {!bearbeiten && p && (
        <dl className="zusammenfassung">
          <dt>Zeitplan</dt>
          <dd>{p.aktiv ? `täglich ${p.uhrzeit}` : "aus (nur von Hand und vor Updates)"}</dd>
          <dt>Aufbewahren</dt>
          <dd>{p.aufbewahrung} Sicherungen (vor Updates: die letzten 3)</dd>
          <dt>Hauptschlüssel</dt>
          <dd>{p.schluessel_mitsichern ? "wird mitgesichert" : "nicht dabei – getrennt aufbewahren"}</dd>
        </dl>
      )}
      {info && <p className="meldung meldung-ok">{info}</p>}
      {bearbeiten && (
        <form
          className="formular"
          onSubmit={(e) => {
            e.preventDefault();
            setArbeitet(true);
            setFehler("");
            void api("PUT", "/api/v1/einstellungen/container-sicherung", {
              aktiv,
              uhrzeit,
              aufbewahrung: Number(anzahl),
              schluessel_mitsichern: mitSchluessel,
              code,
            })
              .then(async () => {
                setCode("");
                setBearbeiten(false);
                setInfo("Gespeichert.");
                await laden();
              })
              .catch((e) => setFehler(meldungText(e)))
              .finally(() => setArbeitet(false));
          }}
        >
          <label className="auswahl">
            <input type="checkbox" checked={aktiv} onChange={(e) => setAktiv(e.target.checked)} />
            <span>Täglich nach Zeitplan sichern</span>
          </label>
          <label className="feld">
            <span>Uhrzeit</span>
            <input type="time" value={uhrzeit} onChange={(e) => setUhrzeit(e.target.value)} required />
          </label>
          <label className="feld">
            <span>Aufbewahren (Anzahl Sicherungen)</span>
            <input inputMode="numeric" value={anzahl} onChange={(e) => setAnzahl(e.target.value.replace(/\D/g, ""))} required />
          </label>
          <label className="auswahl">
            <input type="checkbox" checked={mitSchluessel} onChange={(e) => setMitSchluessel(e.target.checked)} />
            <span>Hauptschlüssel mitsichern</span>
          </label>
          <small className="klein">
            Ohne den Hauptschlüssel sind zweite Faktoren, Kennwörter der Anbindungen und SNMP-Zugangsdaten in einer Sicherung nicht lesbar.
            Wer ihn getrennt aufbewahrt (Passwortmanager), kann ihn hier weglassen.
          </small>
          <CodeFeld wert={code} setWert={setCode} id="sicherung-code" />
          <div className="knopf-reihe">
            <button type="button" className="knopf" onClick={() => setBearbeiten(false)}>
              Abbrechen
            </button>
            <button className="knopf knopf-haupt" disabled={arbeitet || !bestaetigungFertig(code)}>
              Speichern
            </button>
          </div>
        </form>
      )}
      <div className="knopf-reihe">
        <button
          type="button"
          className="knopf knopf-klein"
          disabled={offen || arbeitet}
          onClick={() => {
            setFehler("");
            void api("POST", "/api/v1/einstellungen/container-sicherung/jetzt")
              .then(async () => {
                setInfo("Sicherung angefordert; der Container der Datenbank arbeitet sie in wenigen Sekunden ab.");
                await laden();
              })
              .catch((e) => setFehler(meldungText(e)));
          }}
        >
          {offen ? "Sicherung läuft …" : "Jetzt sichern"}
        </button>
      </div>
      {laeufe.length === 0 ? (
        <p className="klein">Noch keine Sicherung gelaufen.</p>
      ) : (
        <div className="tabelle-rahmen" tabIndex={0} role="region" aria-label="Letzte Sicherungen">
          <table className="tabelle">
            <thead>
              <tr>
                <th>Zeit</th>
                <th>Art</th>
                <th>Zustand</th>
                <th>Datei</th>
                <th>Größe</th>
              </tr>
            </thead>
            <tbody>
              {laeufe.slice(0, alle ? 30 : 3).map((l) => (
                <tr key={l.id}>
                  <td>{datum(l.beendet ?? l.angefordert)}</td>
                  <td>
                    {artText[l.art]}
                    {l.art === "vor-update" && l.nach_version && (
                      <span className="klein"> ({[l.von_version, l.nach_version].filter(Boolean).join(" → ")})</span>
                    )}
                  </td>
                  <td>
                    <span className={"marke " + statusText[l.status][1]}>{statusText[l.status][0]}</span>
                    {l.fehler && <div className="klein">{l.fehler}</div>}
                  </td>
                  <td className="abdruck">
                    {l.datei ?? "–"}
                    {l.entfernt && <span className="klein"> (entfernt)</span>}
                    {l.schluessel && <span className="klein"> + Schlüssel</span>}
                  </td>
                  <td>{groesse(l.groesse)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {laeufe.length > 3 && (
        <p className="klein">
          <button type="button" className="knopf-text" aria-expanded={alle} onClick={() => setAlle(!alle)}>
            {alle ? "Nur die letzten 3 zeigen" : `Ältere anzeigen (${Math.min(laeufe.length, 30) - 3})`}
          </button>
        </p>
      )}
      <details>
        <summary>Sicherung zurückspielen</summary>
        <p className="klein">
          Auf dem Docker-Host im Ordner mit compose.yaml. Die bisherige Datenbank bleibt umbenannt erhalten, bis sie von Hand gelöscht wird.
        </p>
        <pre className="mono">
          {"docker compose stop zentrale traps\ndocker compose exec db sh /werkzeug/zurueckspielen.sh <datei>.dump\ndocker compose up -d"}
        </pre>
      </details>
      {fehler && (
        <p className="meldung meldung-fehler" role="alert">
          {fehler}
        </p>
      )}
    </Panel>
  );
}

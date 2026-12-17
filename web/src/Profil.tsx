// SPDX-License-Identifier: AGPL-3.0-only

// Mein Profil (1.0.23): alles, was nur mich betrifft, an einer Stelle.
// Person und Telefon (sehen alle, die mich sehen, wie ein Telefonbuch),
// Erreichbarkeit für Alarme (Mobilnummer privat, nur für SMS), Layout und
// Zeitzone meiner Alarm-Mails, Darstellung, Hinweise und Ton, Sicherheit.
// Vorher lag das verteilt unten in der Seitenleiste und unter Alarme → Kanäle.

import { useEffect, useMemo, useState, type FormEvent } from "react";
import { api, type Ich } from "./api";
import { bestaetigen as rueckmelden } from "./Rueckmeldung";
import type { Thema } from "./thema";
import { mitBasis } from "./basis";

export interface Profil {
  anzeigename: string;
  email: string;
  quelle: "lokal" | "ldap" | "oidc";
  anzeigename_aenderbar: boolean;
  telefon: string | null;
  mobil: string | null;
  funktion: string | null;
  abteilung: string | null;
  zeitzone: string | null;
  mail_layout: string | null;
  mail_layout_vorgabe: string;
  zeitzone_vorgabe: string;
}

export interface MailLayout {
  id: string;
  name: string;
  beschreibung: string;
}

// Reihenfolge und Texte wie in internal/alarm/layout.go
export const mailLayouts: MailLayout[] = [
  { id: "standard", name: "Standard", beschreibung: "Farbige Kopfzeile, alle Angaben, Graph des Verlaufs" },
  { id: "kompakt", name: "Kompakt", beschreibung: "Wenig Platz, ohne Graph, Angaben in einer Zeile" },
  { id: "status", name: "Großer Zustand", beschreibung: "Zustand groß oben, gut lesbar auf dem Handy" },
  { id: "tabelle", name: "Tabelle", beschreibung: "Alle Angaben als Tabelle mit Rahmen, ohne Graph" },
  { id: "text", name: "Nur Text", beschreibung: "Reiner Text ohne HTML, für einfache Mailprogramme" },
];

export function layoutName(id: string) {
  return mailLayouts.find((l) => l.id === id)?.name ?? id;
}

// Zeitzonen des Browsers; ältere Browser bekommen eine kurze Liste.
function zeitzonen(): string[] {
  const intl = Intl as unknown as { supportedValuesOf?: (k: string) => string[] };
  try {
    if (intl.supportedValuesOf) return intl.supportedValuesOf("timeZone");
  } catch {
    // ältere Browser
  }
  return ["Europe/Berlin", "Europe/Vienna", "Europe/Zurich", "Europe/London", "Europe/Lisbon", "UTC", "America/New_York", "Asia/Tokyo"];
}

const quelleText = { lokal: "lokales Konto", ldap: "Konto aus dem AD", oidc: "Konto über SSO" } as const;

export function ProfilSeite(props: {
  ich: Ich;
  thema: Thema;
  onThema: (t: Thema) => void;
  onTon: () => void;
  onPasskeys: () => void;
  onCodes: () => void;
  onGeaendert: () => void;
  melden: (e: unknown) => void;
}) {
  const { ich } = props;
  const [p, setP] = useState<Profil | null>(null);
  const [f, setF] = useState({ anzeigename: "", telefon: "", mobil: "", funktion: "", abteilung: "", zeitzone: "", mail_layout: "" });
  const [arbeitet, setArbeitet] = useState(false);
  const [mails, setMails] = useState(ich.alarm_mails);
  const zonen = useMemo(zeitzonen, []);

  const uebernehmen = (x: Profil) => {
    setP(x);
    setF({
      anzeigename: x.anzeigename,
      telefon: x.telefon ?? "",
      mobil: x.mobil ?? "",
      funktion: x.funktion ?? "",
      abteilung: x.abteilung ?? "",
      zeitzone: x.zeitzone ?? "",
      mail_layout: x.mail_layout ?? "",
    });
  };
  useEffect(() => {
    api<Profil>("GET", "/api/v1/ich/profil").then(uebernehmen).catch(props.melden);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  if (!p) {
    return (
      <p className="klein" aria-busy="true">
        Lädt …
      </p>
    );
  }
  const geaendert =
    f.anzeigename !== p.anzeigename ||
    f.telefon !== (p.telefon ?? "") ||
    f.mobil !== (p.mobil ?? "") ||
    f.funktion !== (p.funktion ?? "") ||
    f.abteilung !== (p.abteilung ?? "") ||
    f.zeitzone !== (p.zeitzone ?? "") ||
    f.mail_layout !== (p.mail_layout ?? "");

  const speichern = async (e: FormEvent) => {
    e.preventDefault();
    setArbeitet(true);
    try {
      const x = await api<Profil>("PUT", "/api/v1/ich/profil", f);
      uebernehmen(x);
      rueckmelden("Profil gespeichert");
      if (x.anzeigename !== ich.anzeigename) props.onGeaendert();
    } catch (err) {
      props.melden(err);
    } finally {
      setArbeitet(false);
    }
  };
  const feld = (k: keyof typeof f) => ({ value: f[k], onChange: (e: { target: { value: string } }) => setF({ ...f, [k]: e.target.value }) });

  return (
    <section className="ansicht profil-seite" aria-labelledby="profil-titel">
      <div className="seiten-kopf">
        <h1 id="profil-titel">Mein Profil</h1>
        <p className="klein">
          {p.email} · {quelleText[p.quelle]}
        </p>
      </div>

      <form className="profil-raster" onSubmit={speichern}>
        <section className="panel" aria-labelledby="profil-person">
          <div className="panel-kopf">
            <h2 className="panel-titel" id="profil-person">Person</h2>
          </div>
          <div className="panel-inhalt formular formular-flach">
            <label className="feld">
              <span>Anzeigename</span>
              <input {...feld("anzeigename")} maxLength={100} disabled={!p.anzeigename_aenderbar} autoComplete="name" />
              {!p.anzeigename_aenderbar && <span className="klein">kommt bei jeder Anmeldung aus dem Verzeichnis</span>}
            </label>
            <label className="feld">
              <span>Funktion</span>
              <input {...feld("funktion")} maxLength={100} placeholder="z. B. Netzwerkadministration" autoComplete="organization-title" />
            </label>
            <label className="feld">
              <span>Abteilung</span>
              <input {...feld("abteilung")} maxLength={100} placeholder="z. B. IT-Betrieb" />
            </label>
            <label className="feld">
              <span>Telefon</span>
              <input {...feld("telefon")} type="tel" inputMode="tel" maxLength={30} placeholder="+49 30 1234-567" autoComplete="tel-national" />
            </label>
            <p className="klein formular-voll">
              Funktion, Abteilung und Telefon sehen alle, die dich in OpenWacht sehen (z. B. unter Benutzer und Zugänge), damit
              man dich bei einem Alarm erreicht.
              {p.quelle === "ldap" && " Leere Felder füllt OpenWacht bei der Anmeldung aus dem AD; was du einträgst, bleibt."}
            </p>
          </div>
        </section>

        <section className="panel" aria-labelledby="profil-erreichbarkeit">
          <div className="panel-kopf">
            <h2 className="panel-titel" id="profil-erreichbarkeit">Erreichbarkeit für Alarme</h2>
          </div>
          <div className="panel-inhalt formular formular-flach">
            <label className="feld">
              <span>Mobilnummer</span>
              <input {...feld("mobil")} type="tel" inputMode="tel" maxLength={30} placeholder="+49 170 1234567" autoComplete="tel" />
              <span className="klein">nur für dich und für SMS-Kanäle, in denen du Empfänger bist; andere sehen nur, ob eine da ist</span>
            </label>
            <label className="feld-check formular-voll">
              <input
                type="checkbox"
                checked={mails}
                onChange={async (e) => {
                  const neu = e.target.checked;
                  try {
                    await api("PUT", "/api/v1/ich/alarm-mails", { an: neu });
                    setMails(neu);
                    rueckmelden(neu ? "Alarm-Mails an" : "Alarm-Mails aus");
                  } catch (err) {
                    props.melden(err);
                  }
                }}
              />
              <span>Alarm-Mails an mich senden (alle Mail-Kanäle, in denen ich Empfänger bin)</span>
            </label>
          </div>
        </section>

        <section className="panel profil-mails" aria-labelledby="profil-meine">
          <div className="panel-kopf">
            <h2 className="panel-titel" id="profil-meine">Meine Alarm-Mails</h2>
          </div>
          <div className="panel-inhalt formular formular-flach">
            <fieldset className="formular-voll layout-wahl">
              <legend>Layout</legend>
              <LayoutKarte
                id=""
                name={`Vorgabe des Mandanten (${layoutName(p.mail_layout_vorgabe)})`}
                beschreibung="wie für alle in deinem Mandanten eingestellt"
                gewaehlt={f.mail_layout === ""}
                onWahl={() => setF({ ...f, mail_layout: "" })}
              />
              {mailLayouts.map((l) => (
                <LayoutKarte
                  key={l.id}
                  id={l.id}
                  name={l.name}
                  beschreibung={l.beschreibung}
                  gewaehlt={f.mail_layout === l.id}
                  onWahl={() => setF({ ...f, mail_layout: l.id })}
                />
              ))}
            </fieldset>
            <MailVorschau layout={f.mail_layout || p.mail_layout_vorgabe} melden={props.melden} />
            <label className="feld">
              <span>Zeitzone in Mails</span>
              <select {...feld("zeitzone")}>
                <option value="">wie die Installation ({p.zeitzone_vorgabe})</option>
                {zonen.map((z) => (
                  <option key={z} value={z}>
                    {z.replace(/_/g, " ")}
                  </option>
                ))}
              </select>
            </label>
          </div>
        </section>

        <div className="profil-speichern">
          <button className="knopf knopf-haupt" disabled={!geaendert || arbeitet}>
            Speichern
          </button>
          {geaendert && <span className="klein">Ungespeicherte Änderungen</span>}
        </div>
      </form>

      <div className="profil-raster">
        <section className="panel" aria-labelledby="profil-oberflaeche">
          <div className="panel-kopf">
            <h2 className="panel-titel" id="profil-oberflaeche">Oberfläche</h2>
          </div>
          <div className="panel-inhalt formular formular-flach">
            <label className="feld">
              <span>Darstellung</span>
              <select value={props.thema} onChange={(e) => props.onThema(e.target.value as Thema)}>
                <option value="system">wie System</option>
                <option value="hell">Hell</option>
                <option value="dunkel">Dunkel</option>
              </select>
            </label>
            <div className="feld">
              <span>Hinweise am Rand und Ton</span>
              <button type="button" className="knopf" onClick={props.onTon}>
                Einstellen …
              </button>
            </div>
          </div>
        </section>

        <section className="panel" aria-labelledby="profil-sicherheit">
          <div className="panel-kopf">
            <h2 className="panel-titel" id="profil-sicherheit">Sicherheit</h2>
          </div>
          <div className="panel-inhalt formular formular-flach">
            {ich.zwei_faktor_aktiv ? (
              <>
                <div className="feld">
                  <span>Wiederherstellungscodes</span>
                  <button
                    type="button"
                    className={ich.wiederherstellungscodes_offen <= 2 ? "knopf knopf-warn" : "knopf"}
                    onClick={props.onCodes}
                  >
                    {ich.wiederherstellungscodes_offen} offen …
                  </button>
                </div>
                <div className="feld">
                  <span>Passkeys</span>
                  <button type="button" className="knopf" onClick={props.onPasskeys}>
                    Verwalten …
                  </button>
                </div>
              </>
            ) : (
              <p className="klein formular-voll">Die Zwei-Faktor-Anmeldung ist für dieses Konto nicht eingerichtet.</p>
            )}
          </div>
        </section>
      </div>
    </section>
  );
}

function LayoutKarte(props: { id: string; name: string; beschreibung: string; gewaehlt: boolean; onWahl: () => void }) {
  return (
    <label className={`layout-karte${props.gewaehlt ? " layout-gewaehlt" : ""}`}>
      <input type="radio" name="mail-layout" checked={props.gewaehlt} onChange={props.onWahl} value={props.id} />
      <span className="layout-name">{props.name}</span>
      <span className="klein">{props.beschreibung}</span>
    </label>
  );
}

// MailVorschau: Beispiel-Alarm im gewählten Layout, abgeschottet im iframe.
export function MailVorschau(props: { layout: string; melden: (e: unknown) => void }) {
  const [v, setV] = useState<{ betreff: string; html: string; text: string } | null>(null);
  useEffect(() => {
    let weg = false;
    api<{ betreff: string; html: string; text: string }>("GET", `/api/v1/mail-vorschau?layout=${encodeURIComponent(props.layout)}`)
      .then((x) => !weg && setV(x))
      .catch(props.melden);
    return () => {
      weg = true;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [props.layout]);
  if (!v) return null;
  return (
    <figure className="mail-vorschau formular-voll">
      <figcaption className="klein">
        Vorschau: <strong>{v.betreff}</strong>
      </figcaption>
      {v.html ? (
        <iframe
          title={`Vorschau der Alarm-Mail im Layout ${layoutName(props.layout)}`}
          sandbox=""
          src={mitBasis(`/api/v1/mail-vorschau/seite?layout=${encodeURIComponent(props.layout)}`)}
        />
      ) : (
        <pre className="mail-vorschau-text">{v.text}</pre>
      )}
    </figure>
  );
}

// SPDX-License-Identifier: AGPL-3.0-only

// Seite „Sensor-Vorlagen“ (Etappe 18): eingebaute und eigene Vorlagen, eine
// Sensorart mit Vorbelegung. Anwenden legt je Gerät eine Kopie an (einmalig,
// auch für eine ganze Gruppe); Änderungen an der Vorlage ändern keine Sensoren.

import { useEffect, useMemo, useState, type FormEvent, type ReactNode } from "react";
import { api, type CheckTyp, type CheckZiel, type Geraet, type Gruppe, type Vorlage, type VorlagenSatz } from "./api";
import { darfPflegen, mandantName, type Bereich } from "./bereich";
import { CheckFormular, typText, zielText } from "./Checks";
import { modellText, nachHersteller, sichtFuer, useKennfarben, useVorlagen, type VorlagenListe } from "./SensorenReiter";
import { AnleitungLink } from "./Anleitung";
import { Kennfarben } from "./Kennfarben";

const intervallKurz = (s: number) => (s % 3600 === 0 ? `${s / 3600}\u00a0Std.` : s % 60 === 0 ? `${s / 60}\u00a0Min.` : `${s}\u00a0s`);

// Platzhalter-Gerät für das Formular: {adresse} bleibt stehen.
const vorlagenGeraet: Geraet = { id: "", mandant_id: "", name: "", adresse: "{adresse}" } as Geraet;

export function SensorVorlagen({ bereich, melden }: { bereich: Bereich; melden: (e: unknown) => void }) {
  // 1.0.17: Eingebaute Vorlagen und Sätze zeigt die Seite so, wie sie für den
  // gewählten Mandanten gelten (angepasst oder im Auslieferungszustand).
  const { liste: alleVorlagen, neuLaden } = useVorlagen(true, melden);
  const liste = useMemo(() => (alleVorlagen ? sichtFuer(alleVorlagen, bereich.mandant.id) : null), [alleVorlagen, bereich.mandant.id]);
  const [geraete, setGeraete] = useState<Geraet[]>([]);
  const [gruppen, setGruppen] = useState<Gruppe[]>([]);
  const [netze, setNetze] = useState<string[]>([]);
  // „neu“, ID einer eigenen Vorlage oder angepassten Fassung (bearbeiten),
  // „kopie:<id>“ oder „werk:<id>“ (eingebaute Vorlage für den Mandanten anpassen)
  const [form, setForm] = useState("");
  const [anwenden, setAnwenden] = useState<Vorlage | VorlagenSatz | null>(null);
  const [loeschen, setLoeschen] = useState<Vorlage | null>(null);
  // Satz-Formular (0.46.0): „neu“, ID eines eigenen Satzes oder einer angepassten
  // Fassung, „kopie:<id>“ oder „werk:<id>“ (eingebauter Satz)
  const [satzForm, setSatzForm] = useState("");
  const [satzLoeschen, setSatzLoeschen] = useState<VorlagenSatz | null>(null);
  const darf = darfPflegen(bereich, bereich.mandant.id);
  // Ordnung (1.0.6): Suche über Namen, Art und Notiz; Abschnitte zum Auf- und Zuklappen
  const [suche, setSuche] = useState("");
  const such = suche.trim().toLowerCase();
  const passt = (...t: (string | undefined | null)[]) => !such || t.some((x) => (x ?? "").toLowerCase().includes(such));

  useEffect(() => {
    let ok = true;
    Promise.all([
      api<{ geraete: Geraet[] }>("GET", "/api/v1/geraete"),
      api<{ gruppen: Gruppe[] }>("GET", "/api/v1/gruppen"),
      api<{ netze: string[] }>("GET", "/api/v1/checks"),
    ])
      .then(([g, gr, c]) => {
        if (!ok) return;
        setGeraete(g.geraete.filter((x) => bereich.ids.has(x.mandant_id)));
        setGruppen(gr.gruppen.filter((x) => bereich.ids.has(x.mandant_id)));
        setNetze(c.netze);
      })
      .catch((e) => ok && melden(e));
    return () => {
      ok = false;
    };
  }, [bereich, melden]);

  const eigene = (liste?.eigene ?? []).filter((v) => v.mandant_id && bereich.ids.has(v.mandant_id));
  const eigeneSaetze = (liste?.eigene_saetze ?? []).filter((s) => s.mandant_id && bereich.ids.has(s.mandant_id));
  const vorsatz = (s: string) => (s.startsWith("kopie:") ? 6 : s.startsWith("werk:") ? 5 : 0);
  const satzVorbelegt: VorlagenSatz | null = [...eigeneSaetze, ...(liste?.saetze ?? [])].find((s) => s.id === satzForm.slice(vorsatz(satzForm))) ?? null;
  const alle = liste ? [...liste.eingebaut, ...eigene] : [];
  const vorbelegt: Vorlage | null = alle.find((v) => v.id === form.slice(vorsatz(form))) ?? null;
  // Wo sonst im gewählten Bereich ein eingebautes Stück angepasst ist (Untermandanten)
  const auchAngepasst = (id: string) =>
    [...(alleVorlagen?.eigene ?? []), ...(alleVorlagen?.eigene_saetze ?? [])]
      .filter((v) => v.werk_id === id && v.mandant_id && v.mandant_id !== bereich.mandant.id && bereich.ids.has(v.mandant_id))
      .map((v) => mandantName(bereich, v.mandant_id!));
  const angepasstMarke = (v: Vorlage | VorlagenSatz) => {
    const andere = v.werk_id ? [] : auchAngepasst(v.id);
    return (
      <>
        {v.werk_id && (
          <span className="marke" title={`Für „${bereich.mandant.name}“ angepasst. „Zurücksetzen“ stellt den Auslieferungszustand wieder her.`}>
            angepasst
          </span>
        )}
        {andere.length > 0 && <span className="klein"> angepasst bei {andere.join(", ")}</span>}
      </>
    );
  };

  const speichern = async (body: { name: string; typ: CheckTyp; ziel: CheckZiel; intervall_sekunden: number; fehlversuche: number; anleitung: string }) => {
    if (form.startsWith("werk:")) {
      await api("POST", `/api/v1/mandanten/${bereich.mandant.id}/sensor-vorlagen`, { ...body, notiz: vorbelegt?.notiz ?? "", werk_id: form.slice(5) });
    } else if (form && !form.startsWith("kopie:") && form !== "neu") {
      await api("PUT", `/api/v1/sensor-vorlagen/${form}`, { ...body, notiz: vorbelegt?.notiz ?? "" });
    } else {
      await api("POST", `/api/v1/mandanten/${bereich.mandant.id}/sensor-vorlagen`, { ...body, notiz: vorbelegt?.notiz ?? "" });
    }
    neuLaden();
  };

  const zeile = (v: Vorlage, eigen: boolean) => (
    <tr key={v.id}>
      <td className="name">
        {v.name}
        {!eigen && angepasstMarke(v)}
        {v.notiz && (
          <span className="klein umbruch notiz-kurz" title={v.notiz}>
            {v.notiz}
          </span>
        )}
        {eigen && bereich.mehrere && v.mandant_id && <span className="mandant-marke">{mandantName(bereich, v.mandant_id)}</span>}
      </td>
      <td>{typText[v.typ]}</td>
      <td>{v.am_agent ? "Agent" : v.typ === "snmp_oid" ? "SNMP" : "Zentrale"}</td>
      <td className="umbruch klein">{zielText(v)}</td>
      <td>
        {intervallKurz(v.intervall_sekunden)}
        {v.fehlversuche ? <span className="klein"> · Alarm nach {v.fehlversuche}</span> : null}
        {v.anleitung && <AnleitungLink url={v.anleitung} />}
      </td>
      <td className="aktionen-zelle">
        {darf && (
          <button className="knopf knopf-klein knopf-haupt" onClick={() => setAnwenden(v)}>
            Anwenden
          </button>
        )}
        {darf && !eigen && !v.werk_id && (
          <button className="knopf knopf-klein" onClick={() => setForm(`werk:${v.id}`)}>
            Bearbeiten
          </button>
        )}
        {(eigen || v.werk_id) && v.mandant_id && darfPflegen(bereich, v.mandant_id) && (
          <>
            <button className="knopf knopf-klein" onClick={() => setForm(v.id)}>
              Bearbeiten
            </button>
            <button className="knopf knopf-klein knopf-gefahr" onClick={() => setLoeschen(v)}>
              {v.werk_id ? "Zurücksetzen" : "Löschen"}
            </button>
          </>
        )}
        {darf && !eigen && (
          <button className="knopf knopf-klein" onClick={() => setForm(`kopie:${v.id}`)}>
            Als eigene
          </button>
        )}
      </td>
    </tr>
  );

  // Vorlagen nach „misst“ (Zentrale, Agent, SNMP) gruppiert, darin nach Art und Name
  const wo = (v: Vorlage) => (v.am_agent ? "Agent" : v.typ === "snmp_oid" ? "SNMP" : "Zentrale");
  const gruppiert = (liste: Vorlage[], eigen: boolean) => {
    const gefiltert = liste
      .filter((v) => passt(v.name, typText[v.typ], v.notiz, wo(v)))
      .sort((a, b) => wo(a).localeCompare(wo(b), "de") || typText[a.typ].localeCompare(typText[b.typ], "de") || a.name.localeCompare(b.name, "de"));
    const teile = ["Zentrale", "Agent", "SNMP"].map((w) => [w, gefiltert.filter((v) => wo(v) === w)] as const).filter(([, l]) => l.length > 0);
    return teile.map(([w, l]) => (
      <tbody key={w}>
        <tr className="tabellen-gruppe">
          <th scope="rowgroup" colSpan={6}>
            {w === "Zentrale" ? "Prüfungen der Zentrale" : w === "Agent" ? "Auf dem Agent" : "Über SNMP"} ({l.length})
          </th>
        </tr>
        {l.map((v) => zeile(v, eigen))}
      </tbody>
    ));
  };
  const eingebauteVorlagen = liste?.eingebaut ?? [];
  const saetzeEigen = eigeneSaetze.filter((x) => passt(x.name, x.notiz, ...x.sensoren.map((v) => v.name))).sort((a, b) => a.name.localeCompare(b.name, "de"));
  const saetzeEingebaut = (liste?.saetze ?? [])
    .filter((x) => passt(x.name, x.notiz, ...x.sensoren.map((v) => v.name)))
    .sort((a, b) => a.name.localeCompare(b.name, "de"));

  const kopf = (
    <thead>
      <tr>
        <th scope="col">Vorlage</th>
        <th scope="col">Art</th>
        <th scope="col">misst</th>
        <th scope="col">Vorbelegung</th>
        <th scope="col">Takt</th>
        <th scope="col">
          <span className="sr-only">Aktionen</span>
        </th>
      </tr>
    </thead>
  );

  return (
    <section className="ansicht" aria-labelledby="vorlagen-titel">
      <div className="panel">
        <div className="panel-kopf">
          <h1 id="vorlagen-titel" className="panel-titel">
            Sensor-Vorlagen
          </h1>
          {darf && !form && (
            <button className="knopf knopf-haupt" onClick={() => setForm("neu")}>
              + Vorlage
            </button>
          )}
        </div>
        <div className="panel-inhalt">
          <p className="klein">
            Eine Vorlage ist eine Sensorart mit Vorbelegung. Anwenden legt je Gerät eine Kopie an, auch für alle Geräte einer Gruppe;
            spätere Änderungen an der Vorlage ändern keine Sensoren. {"{adresse}"} steht für die Adresse des Geräts. Sensoren auf dem Agent
            sind feste Messarten mit Parametern, keine Skripte, und messen nur, was am Rechner freigegeben ist.
          </p>
          <label className="feld feld-suche">
            <span>Suchen</span>
            <input type="search" value={suche} placeholder="Name, Art oder Notiz, z. B. Dienst, Citrix, Zertifikat" onChange={(e) => setSuche(e.target.value)} />
          </label>

          {form && (
            <CheckFormular
              key={form}
              geraet={vorlagenGeraet}
              geraete={[]}
              check={null}
              vorlage={vorbelegt}
              hatAgent
              netze={netze}
              titel={
                form === "neu"
                  ? `Neue Vorlage für „${bereich.mandant.name}“`
                  : form.startsWith("kopie:")
                    ? `Eigene Vorlage aus „${vorbelegt?.name ?? ""}“`
                    : form.startsWith("werk:") || vorbelegt?.werk_id
                      ? `Eingebaute Vorlage „${vorbelegt?.name ?? ""}“ für „${bereich.mandant.name}“ anpassen`
                      : `Vorlage „${vorbelegt?.name ?? ""}“ bearbeiten`
              }
              speichern={speichern}
              onFertig={() => setForm("")}
              melden={melden}
            />
          )}

          {loeschen && (
            <div className="bestaetigung" role="alertdialog" aria-label={loeschen.werk_id ? "Vorlage zurücksetzen" : "Vorlage löschen"}>
              <p>
                {loeschen.werk_id
                  ? `Angepasste Vorlage „${loeschen.name}“ zurücksetzen? Für „${mandantName(bereich, loeschen.mandant_id ?? "")}“ gilt dann wieder die eingebaute Fassung. `
                  : `Vorlage „${loeschen.name}“ löschen? `}
                Sensoren, die daraus angelegt wurden, bleiben.
              </p>
              <div className="aktionen">
                <button
                  className="knopf knopf-gefahr"
                  onClick={async () => {
                    try {
                      await api("DELETE", `/api/v1/sensor-vorlagen/${loeschen.id}`);
                      neuLaden();
                    } catch (e) {
                      melden(e);
                    }
                    setLoeschen(null);
                  }}
                >
                  {loeschen.werk_id ? "Zurücksetzen" : "Löschen"}
                </button>
                <button className="knopf" onClick={() => setLoeschen(null)}>
                  Abbrechen
                </button>
              </div>
            </div>
          )}

          {anwenden && (
            <Anwenden
              key={anwenden.id}
              v={anwenden}
              geraete={geraete}
              gruppen={gruppen}
              bereich={bereich}
              onFertig={() => setAnwenden(null)}
              melden={melden}
            />
          )}

          <details className="vorlagen-abschnitt" open>
            <summary>
              <h2 className="klein-titel">Eigene Vorlagen ({eigene.length})</h2>
            </summary>
            {eigene.length === 0 ? (
              <p className="klein">Noch keine. Mit „+ Vorlage“ oder „Als eigene“ bei einer eingebauten Vorlage anlegen.</p>
            ) : (
              <div className="tabelle-rahmen">
                <table className="tabelle tabelle-kompakt">
                  {kopf}
                  {gruppiert(eigene, true)}
                </table>
              </div>
            )}
          </details>
          <details className="vorlagen-abschnitt" open>
          <summary className="satz-kopf">
            <h2 className="klein-titel">Vorlagensätze ({eigeneSaetze.length + (liste?.saetze?.length ?? 0)})</h2>
            {darf && !satzForm && (
              <button
                className="knopf knopf-klein"
                onClick={(e) => {
                  e.preventDefault(); // nicht zugleich den Abschnitt zuklappen
                  setSatzForm("neu");
                }}
              >
                + Vorlagensatz
              </button>
            )}
          </summary>
          <p className="klein">
            Ein Satz legt mehrere Sensoren für eine Anwendung auf einmal an, z. B. Dienste und Kennzahlen eines Windows-Servers. Eigene
            Sätze stellst du aus Vorlagen zusammen. „Bearbeiten“ an einem eingebauten Satz oder einer eingebauten Vorlage passt das Stück
            für „{bereich.mandant.name}“ an: Beim Anwenden bekommen die Geräte dieses Mandanten dann deine Fassung, „Zurücksetzen“ stellt
            den Auslieferungszustand wieder her. „Als eigenen“ legt stattdessen eine Kopie unter eigenem Namen an.
          </p>
          {satzForm && liste && (
            <SatzFormular
              key={satzForm}
              satz={satzVorbelegt}
              kopie={satzForm.startsWith("kopie:")}
              werk={satzForm.startsWith("werk:") ? satzForm.slice(5) : ""}
              liste={liste}
              eigene={eigene}
              bereich={bereich}
              onFertig={() => {
                setSatzForm("");
                neuLaden();
              }}
            />
          )}
          {satzLoeschen && (
            <div className="bestaetigung" role="alertdialog" aria-label={satzLoeschen.werk_id ? "Vorlagensatz zurücksetzen" : "Vorlagensatz löschen"}>
              <p>
                {satzLoeschen.werk_id
                  ? `Angepassten Vorlagensatz „${satzLoeschen.name}“ zurücksetzen? Für „${mandantName(bereich, satzLoeschen.mandant_id ?? "")}“ gilt dann wieder die eingebaute Fassung. `
                  : `Vorlagensatz „${satzLoeschen.name}“ löschen? `}
                Sensoren, die daraus angelegt wurden, bleiben.
              </p>
              <div className="aktionen">
                <button
                  className="knopf knopf-gefahr"
                  onClick={async () => {
                    try {
                      await api("DELETE", `/api/v1/sensor-vorlagensaetze/${satzLoeschen.id}`);
                      neuLaden();
                    } catch (e) {
                      melden(e);
                    }
                    setSatzLoeschen(null);
                  }}
                >
                  {satzLoeschen.werk_id ? "Zurücksetzen" : "Löschen"}
                </button>
                <button className="knopf" onClick={() => setSatzLoeschen(null)}>
                  Abbrechen
                </button>
              </div>
            </div>
          )}
          <div className="tabelle-rahmen">
            <table className="tabelle tabelle-kompakt">
              <thead>
                <tr>
                  <th scope="col">Satz</th>
                  <th scope="col">Sensoren</th>
                  <th scope="col">
                    <span className="sr-only">Aktionen</span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {nachHersteller([...saetzeEigen, ...saetzeEingebaut]).flatMap(([hersteller, gruppe]) => [
                  <tr key={`h:${hersteller}`} className="zeile-hersteller">
                    <th scope="colgroup" colSpan={3}>
                      {hersteller} <span className="klein">({gruppe.length})</span>
                    </th>
                  </tr>,
                  ...gruppe.map((s) => (
                  <tr key={s.id}>
                    <td className="name">
                      {s.name}
                      {s.mandant_id && !s.werk_id && <span className="marke">eigen</span>}
                      {(!s.mandant_id || s.werk_id) && angepasstMarke(s)}
                      {s.notiz && (
                        <span className="klein umbruch notiz-kurz" title={s.notiz}>
                          {s.notiz}
                        </span>
                      )}
                      {s.mandant_id && bereich.mehrere && <span className="mandant-marke">{mandantName(bereich, s.mandant_id)}</span>}
                    </td>
                    <td className="klein umbruch">
                      {modellText(s.modelle) && (
                        <span className="marke" title={s.modelle!.join(", ")}>
                          {modellText(s.modelle)}
                        </span>
                      )}{" "}
                      <span className="satz-anzahl">{s.sensoren.length} Sensoren:</span>{" "}
                      {s.sensoren.map((v) => v.name.replace(/^[^:]+:\s*/, "")).join(" · ")}
                    </td>
                    <td className="aktionen-zelle">
                      {darf && (
                        <button className="knopf knopf-klein knopf-haupt" onClick={() => setAnwenden(s)}>
                          Anwenden
                        </button>
                      )}
                      {darf && !s.mandant_id && (
                        <button className="knopf knopf-klein" onClick={() => setSatzForm(`werk:${s.id}`)}>
                          Bearbeiten
                        </button>
                      )}
                      {s.mandant_id && darfPflegen(bereich, s.mandant_id) && (
                        <>
                          <button className="knopf knopf-klein" onClick={() => setSatzForm(s.id)}>
                            Bearbeiten
                          </button>
                          <button className="knopf knopf-klein knopf-gefahr" onClick={() => setSatzLoeschen(s)}>
                            {s.werk_id ? "Zurücksetzen" : "Löschen"}
                          </button>
                        </>
                      )}
                      {darf && (!s.mandant_id || s.werk_id) && (
                        <button className="knopf knopf-klein" onClick={() => setSatzForm(`kopie:${s.id}`)}>
                          Als eigenen
                        </button>
                      )}
                    </td>
                  </tr>
                  )),
                ])}
              </tbody>
            </table>
          </div>
          </details>
          <details className="vorlagen-abschnitt" open={!!such}>
            <summary>
              <h2 className="klein-titel">Eingebaute Vorlagen ({eingebauteVorlagen.length})</h2>
            </summary>
            <div className="tabelle-rahmen">
              <table className="tabelle tabelle-kompakt">
                {kopf}
                {gruppiert(eingebauteVorlagen, false)}
              </table>
            </div>
          </details>
        </div>
      </div>
      <Kennfarben bereich={bereich} melden={melden} />
    </section>
  );
}

const istSatz = (v: Vorlage | VorlagenSatz): v is VorlagenSatz => "sensoren" in v;

// Formular für eigene Vorlagensätze (0.46.0): Einträge sind Kopien von
// Vorlagen (eingebaute, eigene oder Sensoren eingebauter Sätze).
function SatzFormular(props: {
  satz: VorlagenSatz | null;
  kopie: boolean;
  werk: string; // 1.0.17: Kennung des eingebauten Satzes, der für den Mandanten angepasst wird
  liste: VorlagenListe;
  eigene: Vorlage[];
  bereich: Bereich;
  onFertig: () => void;
}) {
  const { satz, kopie, werk, bereich } = props;
  const neu = !satz || kopie || !!werk;
  const [name, setName] = useState(satz ? (kopie ? `${satz.name} (eigen)` : satz.name) : "");
  const [notiz, setNotiz] = useState(satz?.notiz ?? "");
  const [eintraege, setEintraege] = useState<Vorlage[]>(satz?.sensoren ?? []);
  // Kennfarbe je Eintrag (1.0.1); beim Anwenden bekommt der Sensor sie mit
  const kennfarben = useKennfarben(() => {});
  const [wahl, setWahl] = useState("");
  const [fehler, setFehler] = useState("");
  const [sendet, setSendet] = useState(false);
  const quellen: { titel: string; liste: Vorlage[] }[] = [
    { titel: "Eigene Vorlagen", liste: props.eigene },
    { titel: "Eingebaute Vorlagen", liste: props.liste.eingebaut },
    ...nachHersteller(props.liste.saetze ?? []).flatMap(([h, l]) => l.map((s) => ({ titel: `Satz ${h} · ${s.name}`, liste: s.sensoren }))),
  ];
  const alle = quellen.flatMap((q) => q.liste);

  const absenden = async (e: FormEvent) => {
    e.preventDefault();
    setSendet(true);
    setFehler("");
    const body = {
      name,
      notiz,
      sensoren: eintraege.map((v) => ({
        name: v.name,
        typ: v.typ,
        ziel: v.ziel,
        intervall_sekunden: v.intervall_sekunden,
        notiz: v.notiz,
        ...(v.kennfarbe_id ? { kennfarbe_id: v.kennfarbe_id } : {}),
        ...(v.anleitung ? { anleitung: v.anleitung } : {}),
        ...(v.fehlversuche ? { fehlversuche: v.fehlversuche } : {}),
        ...(v.modelle?.some((m) => m.trim()) ? { modelle: v.modelle.map((m) => m.trim()).filter(Boolean) } : {}),
      })),
    };
    try {
      if (neu) await api("POST", `/api/v1/mandanten/${bereich.mandant.id}/sensor-vorlagensaetze`, werk ? { ...body, werk_id: werk } : body);
      else await api("PUT", `/api/v1/sensor-vorlagensaetze/${satz!.id}`, body);
      props.onFertig();
    } catch (err) {
      setFehler(err instanceof Error ? err.message : String(err));
    }
    setSendet(false);
  };

  return (
    <div className="einschub">
      <form className="formular formular-flach" onSubmit={absenden} aria-label="Vorlagensatz">
        <h3 className="einschub-titel">
          {werk || (satz?.werk_id && !kopie)
            ? `Eingebauten Vorlagensatz „${satz!.name}“ für „${bereich.mandant.name}“ anpassen`
            : neu
              ? `Neuer Vorlagensatz für „${bereich.mandant.name}“`
              : `Vorlagensatz „${satz!.name}“ bearbeiten`}
        </h3>
        <label className="feld">
          <span>Name</span>
          <input required maxLength={60} value={name} onChange={(e) => setName(e.target.value)} />
        </label>
        <label className="feld feld-breit">
          <span>Notiz (optional)</span>
          <input maxLength={500} value={notiz} onChange={(e) => setNotiz(e.target.value)} />
        </label>
        <div className="formular-voll">
          <p className="klein">
            {eintraege.length} {eintraege.length === 1 ? "Sensor" : "Sensoren"}. Jeder Eintrag ist eine Kopie; spätere Änderungen an der Vorlage ändern den Satz
            nicht.
          </p>
          <ul className="satz-eintraege">
            {eintraege.map((v, i) => (
              <li key={`${v.name}-${i}`}>
                <span>
                  {v.name} <span className="klein">({typText[v.typ]})</span>
                </span>
                {kennfarben.liste.length > 0 && (
                  <select
                    aria-label={`Kennfarbe für ${v.name}`}
                    value={v.kennfarbe_id ?? ""}
                    onChange={(e) =>
                      setEintraege(eintraege.map((x, j) => (j === i ? { ...x, kennfarbe_id: e.target.value || undefined } : x)))
                    }
                  >
                    <option value="">keine Kennfarbe</option>
                    {kennfarben.liste.map((k) => (
                      <option key={k.id} value={k.id}>
                        {k.name}
                      </option>
                    ))}
                  </select>
                )}
                <input
                  className="modelle-feld"
                  aria-label={`Nur für Modelle: ${v.name}`}
                  placeholder="alle Modelle"
                  title="Nur für Geräte, deren Systembeschreibung oder sysObjectID einen dieser Texte enthält (mit Komma trennen), z. B. GS-3628XUP"
                  value={(v.modelle ?? []).join(", ")}
                  onChange={(e) =>
                    setEintraege(
                      eintraege.map((x, j) =>
                        j === i
                          ? {
                              ...x,
                              modelle: e.target.value
                                .split(",")
                                .map((m) => m.trimStart())
                                .filter((m, k, a) => m !== "" || k === a.length - 1),
                            }
                          : x,
                      ),
                    )
                  }
                />
                <button
                  type="button"
                  className="knopf knopf-klein"
                  aria-label={`${v.name} entfernen`}
                  onClick={() => setEintraege(eintraege.filter((_, j) => j !== i))}
                >
                  Entfernen
                </button>
              </li>
            ))}
          </ul>
        </div>
        <label className="feld feld-breit">
          <span>Vorlage hinzufügen</span>
          <select
            value={wahl}
            onChange={(e) => {
              const v = alle.find((x) => x.id === e.target.value);
              if (v && !eintraege.some((x) => x.name.toLowerCase() === v.name.toLowerCase())) setEintraege([...eintraege, v]);
              setWahl("");
            }}
          >
            <option value="">Bitte wählen</option>
            {quellen
              .filter((q) => q.liste.length > 0)
              .map((q) => (
                <optgroup key={q.titel} label={q.titel}>
                  {q.liste.map((v) => (
                    <option key={v.id} value={v.id} disabled={eintraege.some((x) => x.name.toLowerCase() === v.name.toLowerCase())}>
                      {v.name}
                    </option>
                  ))}
                </optgroup>
              ))}
          </select>
        </label>
        {fehler && (
          <p className="meldung meldung-fehler formular-voll" role="alert">
            {fehler}
          </p>
        )}
        <div className="aktionen">
          <button className="knopf knopf-haupt" disabled={sendet || eintraege.length === 0 || !name.trim()}>
            Speichern
          </button>
          <button type="button" className="knopf" onClick={props.onFertig}>
            Abbrechen
          </button>
        </div>
      </form>
    </div>
  );
}

function Anwenden(props: {
  v: Vorlage | VorlagenSatz;
  geraete: Geraet[];
  gruppen: Gruppe[];
  bereich?: Bereich;
  // feste Ziele (1.0.12): am Gerät oder für mehrere markierte Geräte; ohne Auswahl
  feste?: Geraet[];
  // oberhalb der Felder, z. B. die Wahl der Vorlage
  kopf?: ReactNode;
  onFertig: () => void;
  melden: (e: unknown) => void;
}) {
  const { v } = props;
  const feste = props.feste;
  const [ziel, setZiel] = useState<"geraete" | "gruppe">("geraete");
  const [wahl, setWahl] = useState<Set<string>>(new Set());
  const [gruppe, setGruppe] = useState("");
  const [unter, setUnter] = useState(true);
  const [sendet, setSendet] = useState(false);
  const [fehler, setFehler] = useState("");
  const [ergebnis, setErgebnis] = useState<{
    angelegt: number;
    uebersprungen: { geraet: string; sensor?: string; grund: string }[];
  } | null>(null);
  const satz = istSatz(v);
  const sensoren = satz ? v.sensoren : [v];
  const auswahl = satz ? { satz_id: v.id } : { vorlage_id: v.id };
  const sortiert = useMemo(() => props.geraete.slice().sort((a, b) => a.name.localeCompare(b.name, "de")), [props.geraete]);
  const pfad = (g: Gruppe): string => {
    const e = props.gruppen.find((x) => x.id === g.eltern_id);
    return e ? `${pfad(e)} / ${g.name}` : g.name;
  };

  const absenden = async (e: FormEvent) => {
    e.preventDefault();
    setSendet(true);
    setFehler("");
    try {
      const body = feste
        ? { ...auswahl, geraete: feste.map((g) => g.id) }
        : ziel === "gruppe"
          ? { ...auswahl, gruppe_id: gruppe, mit_untergruppen: unter }
          : { ...auswahl, geraete: [...wahl] };
      const r = await api<NonNullable<typeof ergebnis>>("POST", "/api/v1/sensor-vorlagen/anwenden", body);
      // Alles angelegt: schließen, die Rückmeldung nennt die Zahl. Wurde etwas
      // übersprungen, bleibt die Liste stehen, bis sie gelesen ist (1.0.17).
      if (r.uebersprungen.length === 0) {
        props.onFertig();
        return;
      }
      setErgebnis(r);
    } catch (err) {
      setFehler(err instanceof Error ? err.message : String(err));
    }
    setSendet(false);
  };

  return (
    <div className="einschub">
      <form className="formular formular-flach" onSubmit={absenden}>
        <h3 className="einschub-titel">{feste ? "Vorlage anwenden" : `„${v.name}“ anwenden`}</h3>
        {props.kopf}
        <p className="hinweis formular-voll">
          {satz ? `Legt je Gerät ${sensoren.length} Sensoren an. ` : `Legt je Gerät einen Sensor „${v.name}“ an. `}
          {sensoren.some((x) => x.braucht_adresse) ? "Geräte ohne Adresse werden dabei übersprungen. " : ""}
          {sensoren.some((x) => x.am_agent)
            ? "Sensoren auf dem Agent nur bei Geräten mit Agent; gemessen wird erst nach Freigabe am Rechner. "
            : ""}
          {sensoren.some((x) => x.typ === "snmp_oid") ? "SNMP-Sensoren nur bei Geräten mit SNMP-Abfrage. " : ""}
        </p>
        {feste ? (
          <p className="klein formular-voll">
            Für {feste.length === 1 ? `„${feste[0]!.name}“` : `${feste.length} markierte Geräte: ${feste.map((g) => g.name).slice(0, 6).join(", ")}${feste.length > 6 ? " …" : ""}`}
          </p>
        ) : (
        <>
        <fieldset className="formular-voll wahl-gruppe">
          <legend className="sr-only">Ziel</legend>
          <label className="haken">
            <input type="radio" name="ziel" checked={ziel === "geraete"} onChange={() => setZiel("geraete")} />
            <span>Einzelne Geräte</span>
          </label>
          <label className="haken">
            <input type="radio" name="ziel" checked={ziel === "gruppe"} onChange={() => setZiel("gruppe")} />
            <span>Alle Geräte einer Gruppe</span>
          </label>
        </fieldset>
        {ziel === "geraete" ? (
          <div className="formular-voll geraete-wahl" role="group" aria-label="Geräte">
            {sortiert.length === 0 && <p className="klein">Keine Geräte im gewählten Bereich.</p>}
            {sortiert.map((g) => (
              <label key={g.id} className="haken">
                <input
                  type="checkbox"
                  checked={wahl.has(g.id)}
                  onChange={(e) => {
                    const n = new Set(wahl);
                    if (e.target.checked) n.add(g.id);
                    else n.delete(g.id);
                    setWahl(n);
                  }}
                />
                <span>
                  {g.name}
                  {g.adresse ? <span className="klein"> · {g.adresse}</span> : null}
                </span>
              </label>
            ))}
          </div>
        ) : (
          <>
            <label className="feld">
              <span>Gruppe</span>
              <select required value={gruppe} onChange={(e) => setGruppe(e.target.value)}>
                <option value="">Bitte wählen</option>
                {props.gruppen
                  .map((g) => ({ g, p: pfad(g) }))
                  .sort((a, b) => a.p.localeCompare(b.p, "de"))
                  .map(({ g, p }) => (
                    <option key={g.id} value={g.id}>
                      {p}
                      {props.bereich?.mehrere ? ` (${mandantName(props.bereich, g.mandant_id)})` : ""}
                    </option>
                  ))}
              </select>
            </label>
            <label className="haken">
              <input type="checkbox" checked={unter} onChange={(e) => setUnter(e.target.checked)} />
              <span>mit Untergruppen</span>
            </label>
            <p className="klein formular-voll">Gilt einmalig für die Geräte, die jetzt in der Gruppe sind.</p>
          </>
        )}
        </>
        )}
        {fehler && (
          <p className="meldung meldung-fehler formular-voll" role="alert">
            {fehler}
          </p>
        )}
        {ergebnis && (
          <div className="meldung formular-voll" role="status">
            <p>
              {ergebnis.angelegt === 1 ? "1 Sensor angelegt" : `${ergebnis.angelegt} Sensoren angelegt`}
              {ergebnis.uebersprungen.length ? `, ${ergebnis.uebersprungen.length} übersprungen:` : "."}
            </p>
            {ergebnis.uebersprungen.length > 0 && (
              <ul className="klein">
                {ergebnis.uebersprungen.map((u, i) => (
                  <li key={i}>
                    {u.geraet}
                    {u.sensor ? ` · ${u.sensor}` : ""}: {u.grund}
                  </li>
                ))}
              </ul>
            )}
          </div>
        )}
        <div className="aktionen">
          {!ergebnis && (
            <button className="knopf knopf-haupt" disabled={sendet || (feste ? feste.length === 0 : ziel === "geraete" ? wahl.size === 0 : !gruppe)}>
              Anlegen
            </button>
          )}
          <button type="button" className="knopf" onClick={props.onFertig}>
            {ergebnis ? "Schließen" : "Abbrechen"}
          </button>
        </div>
      </form>
    </div>
  );
}

// AnwendenAuf (1.0.12): Vorlage oder Vorlagensatz für feste Geräte wählen und
// anwenden, ohne Umweg über die Seite Sensor-Vorlagen. Am Gerät (Reiter
// „Sensoren“) und für mehrere markierte Geräte in Hosts.
export function AnwendenAuf(props: { geraete: Geraet[]; nurSaetze?: boolean; onFertig: () => void; melden: (e: unknown) => void }) {
  // Angepasste Fassungen stehen nicht bei den eigenen; die Zentrale nimmt beim
  // Anwenden je Gerät die Fassung seines Mandanten (1.0.17).
  const { liste: alleVorlagen } = useVorlagen(true, props.melden);
  const liste = useMemo(() => (alleVorlagen ? sichtFuer(alleVorlagen, "") : null), [alleVorlagen]);
  const [wahl, setWahl] = useState("");
  const saetze = [...(liste?.eigene_saetze ?? []), ...(liste?.saetze ?? [])];
  const vorlagen = props.nurSaetze ? [] : [...(liste?.eigene ?? []), ...(liste?.eingebaut ?? [])];
  const gewaehlt: Vorlage | VorlagenSatz | undefined = wahl.startsWith("satz:")
    ? saetze.find((s) => s.id === wahl.slice(5))
    : vorlagen.find((v) => v.id === wahl.slice(8));
  const sortiert = <T extends { name: string }>(l: T[]) => l.slice().sort((a, b) => a.name.localeCompare(b.name, "de"));
  const auswahl = (
    <label className="feld formular-voll">
      <span>{props.nurSaetze ? "Vorlagensatz" : "Vorlage oder Vorlagensatz"}</span>
      <select value={wahl} onChange={(e) => setWahl(e.target.value)} autoFocus={wahl === ""}>
        <option value="">{liste ? "Bitte wählen" : "Lädt …"}</option>
        {(liste?.eigene_saetze?.length ?? 0) > 0 && (
          <optgroup label="Eigene Vorlagensätze">
            {sortiert(liste!.eigene_saetze!).map((s) => (
              <option key={s.id} value={`satz:${s.id}`}>
                {s.name} · {s.sensoren.length} Sensoren
              </option>
            ))}
          </optgroup>
        )}
        {nachHersteller(liste?.saetze ?? []).map(([h, l]) => (
          <optgroup key={h} label={`Vorlagensätze ${h}`}>
            {l.map((s) => (
              <option key={s.id} value={`satz:${s.id}`}>
                {s.name} · {s.sensoren.length} Sensoren
              </option>
            ))}
          </optgroup>
        ))}
        {!props.nurSaetze && (liste?.eigene.length ?? 0) > 0 && (
          <optgroup label="Eigene Vorlagen">
            {sortiert(liste!.eigene).map((v) => (
              <option key={v.id} value={`vorlage:${v.id}`}>
                {v.name}
              </option>
            ))}
          </optgroup>
        )}
        {!props.nurSaetze && (liste?.eingebaut.length ?? 0) > 0 && (
          <optgroup label="Vorlagen">
            {sortiert(liste!.eingebaut).map((v) => (
              <option key={v.id} value={`vorlage:${v.id}`}>
                {v.name}
              </option>
            ))}
          </optgroup>
        )}
      </select>
    </label>
  );
  if (!gewaehlt) {
    return (
      <div className="einschub">
        <div className="formular formular-flach">
          <h3 className="einschub-titel">{props.nurSaetze ? "Vorlagensatz anwenden" : "Vorlage anwenden"}</h3>
          {auswahl}
          <p className="klein formular-voll">
            {props.geraete.length === 1
              ? `Für „${props.geraete[0]!.name}“.`
              : `Für ${props.geraete.length} markierte Geräte.`}{" "}
            Ein Vorlagensatz legt mehrere Sensoren auf einmal an, z. B. alles für einen LANCOM-Switch.
          </p>
          <div className="aktionen">
            <button type="button" className="knopf" onClick={props.onFertig}>
              Abbrechen
            </button>
          </div>
        </div>
      </div>
    );
  }
  return (
    <Anwenden key={wahl} v={gewaehlt} geraete={props.geraete} gruppen={[]} feste={props.geraete} kopf={auswahl} onFertig={props.onFertig} melden={props.melden} />
  );
}

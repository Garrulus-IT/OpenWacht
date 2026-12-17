// SPDX-License-Identifier: AGPL-3.0-only

// Seiteninhalt (1.0.23): Für lange Seiten mit vielen Kästen (Einstellungen)
// oben ein Filter und Sprungmarken zu jedem Kasten. Liest die Kästen aus der
// Seite selbst (Überschrift mit id), damit neue Kästen von allein dazukommen.

import { useEffect, useRef, useState, type ReactNode } from "react";

interface Eintrag {
  id: string;
  titel: string;
}

export function Seiteninhalt(props: { auswahl: string; children: ReactNode }) {
  const ref = useRef<HTMLDivElement>(null);
  const [eintraege, setEintraege] = useState<Eintrag[]>([]);
  const [filter, setFilter] = useState("");
  const [treffer, setTreffer] = useState(0);

  // Kästen lesen, auch wenn sie später nachladen
  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const lesen = () => {
      const neu: Eintrag[] = [];
      el.querySelectorAll<HTMLElement>(props.auswahl).forEach((k) => {
        const h = k.querySelector<HTMLElement>("h2[id], h3[id]");
        if (h?.id) neu.push({ id: h.id, titel: (h.textContent ?? "").trim() });
      });
      setEintraege((alt) => (alt.map((x) => x.id).join() === neu.map((x) => x.id).join() ? alt : neu));
    };
    lesen();
    const mo = new MutationObserver(lesen);
    mo.observe(el, { childList: true, subtree: true });
    return () => mo.disconnect();
  }, [props.auswahl]);

  // Filter: Kästen ohne den Text ausblenden
  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const q = filter.trim().toLocaleLowerCase("de");
    let n = 0;
    el.querySelectorAll<HTMLElement>(props.auswahl).forEach((k) => {
      const passt = q === "" || (k.textContent ?? "").toLocaleLowerCase("de").includes(q);
      k.hidden = !passt;
      if (passt) n++;
    });
    setTreffer(n);
  }, [filter, eintraege, props.auswahl]);

  return (
    <div ref={ref}>
      <nav className="seiteninhalt" aria-label="Inhalt der Seite">
        <label className="seiteninhalt-filter">
          <span className="sr-only">Einstellungen filtern</span>
          <input type="search" value={filter} placeholder="Einstellung suchen, z. B. Mail oder Zeitzone" onChange={(e) => setFilter(e.target.value)} />
        </label>
        {filter && (
          <span className="klein" role="status">
            {treffer === 0 ? "nichts gefunden" : treffer === 1 ? "1 Kasten" : `${treffer} Kästen`}
          </span>
        )}
        {!filter && (
          <ul className="seiteninhalt-liste">
            {eintraege.map((e) => (
              <li key={e.id}>
                <a
                  href={`#${e.id}`}
                  onClick={(ev) => {
                    ev.preventDefault();
                    document.getElementById(e.id)?.scrollIntoView({ behavior: "smooth", block: "start" });
                  }}
                >
                  {e.titel}
                </a>
              </li>
            ))}
          </ul>
        )}
      </nav>
      {props.children}
    </div>
  );
}

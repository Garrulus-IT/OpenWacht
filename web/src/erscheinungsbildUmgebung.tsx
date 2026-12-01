// SPDX-License-Identifier: AGPL-3.0-only

// Was die Seite des Erscheinungsbilds (aus dem Modul
// github.com/garrulus-it/erscheinungsbild, web/) von OpenWacht braucht
// (1.0.18). Die Oberfläche von OpenWacht ist deutsch und hat keinen
// Sprachkatalog; die Texte der Seite (marke.*) kommen deshalb vom Server
// (/api/v1/marke/texte, aus dem Modul) und stehen nach ladeErscheinungsbildTexte()
// bereit.

import { useCallback, useState, type ReactNode } from "react";
import { api, ApiError } from "./api";
import { mitBasis } from "./basis";

export { api, ApiError };

export const adresse = mitBasis;

export const PRODUKT = "OpenWacht";

/** OpenWacht verschickt Alarm-Mails: Name und Knopffarbe sind einstellbar. */
export const MAILS = true;

// Eigene Texte: Vorschau (Leiste und Zustände wie in OpenWacht) und die
// allgemeinen Knöpfe, die das Modul aus dem Katalog des Programms nimmt.
const eigene: Record<string, string> = {
  "rahmen.hosts": "Hosts",
  "rahmen.alarme": "Alarme",
  "z.ok": "OK",
  "z.warn": "Warnung",
  "z.krit": "Kritisch",
  "verw.fehler": "Fehler: {1}",
  "anmeldung.fehler": "Die Zentrale ist nicht erreichbar.",
  "verw.speichern": "Speichern",
  "verw.abbrechen": "Abbrechen",
  "konto.gespeichert": "Gespeichert.",
};

let texte: Record<string, string> = { ...eigene };

export async function ladeErscheinungsbildTexte(): Promise<void> {
  const r = await api<{ texte: Record<string, string> }>("GET", "/api/v1/marke/texte");
  texte = { ...r.texte, ...eigene };
}

export type T = (key: string, ...args: (string | number)[]) => string;

const t: T = (key, ...args) => {
  const s = texte[key];
  if (s === undefined) return key;
  return s.replace(/\{([1-9])\}/g, (m, n: string) => {
    const v = args[Number(n) - 1];
    return v === undefined ? m : String(v);
  });
};

export function useT(): T {
  return t;
}

export function useTexte(): { sprache: "de" } {
  return { sprache: "de" };
}

export function datum(iso: string, _sprache?: string): string {
  return new Date(iso).toLocaleString("de-DE", { year: "numeric", month: "2-digit", day: "2-digit", hour: "2-digit", minute: "2-digit" });
}

export function useMeldung(tf: T) {
  const [meldung, setMeldung] = useState<{ text: string; fehler: boolean } | null>(null);
  const ausfuehren = useCallback(
    async (f: () => Promise<unknown>, ok?: string) => {
      setMeldung(null);
      try {
        await f();
        if (ok) setMeldung({ text: ok, fehler: false });
        return true;
      } catch (e) {
        setMeldung({ text: e instanceof ApiError ? tf("verw.fehler", e.message) : tf("anmeldung.fehler"), fehler: true });
        return false;
      }
    },
    [tf],
  );
  const anzeige: ReactNode = meldung ? (
    <p className={"meldung" + (meldung.fehler ? " fehler" : " ok")} role={meldung.fehler ? "alert" : "status"}>
      {meldung.text}
    </p>
  ) : null;
  return { ausfuehren, anzeige };
}

type Form = "ok" | "warn" | "krit";

/** Zustand als Form mit Wort, nie nur Farbe (Kreis, Dreieck, Achteck wie in OpenWacht). */
export function Zst({ form, text }: { form: Form; text: string }) {
  return (
    <span className="zst-form">
      <svg className={"zst-" + form} viewBox="0 0 16 16" width="12" height="12" aria-hidden="true" focusable="false">
        {form === "ok" ? <circle cx="8" cy="8" r="6" /> : form === "warn" ? <path d="M8 2l7 12H1z" /> : <path d="M5 1h6l4 4v6l-4 4H5l-4-4V5z" />}
      </svg>
      {text}
    </span>
  );
}

/** Vorschau: zwei Einträge der Leiste und drei Zustände. */
export const VORSCHAU: { nav: readonly string[]; zustaende: readonly (readonly [Form, string])[] } = {
  nav: ["rahmen.hosts", "rahmen.alarme"],
  zustaende: [
    ["ok", "z.ok"],
    ["krit", "z.krit"],
    ["warn", "z.warn"],
  ],
};

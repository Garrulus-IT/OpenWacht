// SPDX-License-Identifier: AGPL-3.0-only

// Anleitung eines Sensors: die Adresse, unter der steht, was bei einem Alarm
// zu tun ist. Angeklickt wird nur http und https.

export function AnleitungLink({ url, knopf }: { url: string; knopf?: boolean }) {
  if (!/^https?:\/\//.test(url)) return null;
  const link = (
    <a className={knopf ? "knopf knopf-klein" : "klein"} href={url} target="_blank" rel="noopener noreferrer" title={url} onClick={(e) => e.stopPropagation()}>
      Anleitung<span className="sr-only"> öffnen (neuer Tab)</span>
    </a>
  );
  return knopf ? link : <> · {link}</>;
}

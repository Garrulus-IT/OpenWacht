// SPDX-License-Identifier: AGPL-3.0-only

// Downloads (1.0.14): Setups (1.0.15), Agents, MSI, Desktop-App und Agent-Pakete direkt von
// der Zentrale. Die Dateien kommen mit dem Paket der Zentrale und werden mit
// jedem Update der Zentrale mit erneuert; der Download braucht kein Internet.
// Die Zentrale bietet nur an, was zur mitgelieferten SHA256SUMS passt.

import { mitBasis } from "./basis";
import { useQuelle } from "./quelle";

interface Datei {
  name: string;
  art: "agent-setup" | "desktop-setup" | "agent" | "msi" | "desktop" | "deb" | "rpm";
  arch?: string;
  groesse: number;
  sha256: string;
  signatur?: string;
}
interface System {
  os: string;
  dateien: Datei[];
}

const systemName: Record<string, string> = { windows: "Windows", linux: "Linux", darwin: "macOS", freebsd: "FreeBSD" };

const archName: Record<string, string> = { amd64: "x64 (Intel, AMD)", arm64: "ARM64", armv7: "ARMv7 (z. B. Raspberry Pi)" };

// Reihenfolge und Beschreibung je Art
const artRang: Record<Datei["art"], number> = { "agent-setup": 0, "desktop-setup": 1, msi: 2, desktop: 3, deb: 4, rpm: 5, agent: 6 };
const empfohlen = (d: Datei) => d.art === "agent-setup" || d.art === "desktop-setup";
const archRang: Record<string, number> = { amd64: 0, arm64: 1, armv7: 2 };
const reihenfolge = (a: Datei, b: Datei) =>
  artRang[a.art] - artRang[b.art] || (archRang[a.arch ?? ""] ?? 9) - (archRang[b.arch ?? ""] ?? 9) || a.name.localeCompare(b.name);
function beschreibung(os: string, d: Datei): string {
  switch (d.art) {
    case "agent-setup":
      return "Agent einrichten mit Assistent (Zentrale, Token, Sensoren)";
    case "desktop-setup":
      return "Desktop-App für alle Benutzer installieren";
    case "msi":
      return "Agent als Installer (MSI), auch zum Verteilen per GPO oder Intune";
    case "desktop":
      return "Desktop-App für den Infobereich (Alarme, Zustand)";
    case "deb":
      return "Agent als Paket für Debian und Ubuntu";
    case "rpm":
      return "Agent als Paket für RHEL, Rocky, Alma und SUSE";
    default:
      return os === "windows" ? "Agent als Programmdatei (ohne Installer)" : "Agent als Programmdatei";
  }
}

const mb = (n: number) => (n / 1048576).toLocaleString("de-DE", { maximumFractionDigits: 1 }) + " MB";

function link(os: string, name: string) {
  return mitBasis(`/api/v1/downloads/${encodeURIComponent(os)}/${encodeURIComponent(name)}`);
}

export function Downloads() {
  const q = useQuelle<{ version: string; systeme: System[] }>("/api/v1/downloads", 300_000);
  if (q.fehler) return <p className="meldung meldung-fehler">{q.fehler}</p>;
  if (!q.daten) {
    return (
      <p className="klein" aria-busy="true">
        Lädt …
      </p>
    );
  }
  const { version, systeme } = q.daten;
  return (
    <section className="ansicht downloads" aria-labelledby="downloads-titel">
      <h1 id="downloads-titel" className="sr-only">
        Downloads
      </h1>
      <p className="klein">
        Agents und Programme zu dieser Zentrale (Version {version}). Die Dateien liegen auf der Zentrale selbst und kommen mit jedem
        Update der Zentrale neu mit; der Download braucht kein Internet. Angeboten wird nur, was zur mitgelieferten Prüfsumme passt.
        In einem Release sind die Windows-Dateien mit dem Code-Signing-Zertifikat von Garrulus IT signiert (in Windows: Eigenschaften →
        Digitale Signaturen). Zum Anmelden eines Agents braucht es ein Token (Verwaltung → Benutzer und Mandanten → Agent-Tokens).
      </p>
      {systeme.length === 0 ? (
        <p className="leer">
          Auf dieser Zentrale liegen keine Downloads. Sie kommen mit dem Paket der Zentrale (ab 1.0.14); bei einer Installation aus
          einzelnen Dateien gehören sie in den Ordner <code>downloads</code> neben der Zentrale oder in den Ordner aus{" "}
          <code>OPENWACHT_DOWNLOADS</code>.
        </p>
      ) : (
        systeme.map((s) => (
          <div key={s.os} className="downloads-system">
            <h2>{systemName[s.os] ?? s.os}</h2>
            <div className="tabelle-rahmen">
              <table className="tabelle tabelle-kompakt downloads-tabelle">
                <colgroup>
                  <col className="sp-datei" />
                  <col className="sp-arch" />
                  <col className="sp-groesse" />
                  <col className="sp-summe" />
                  <col className="sp-aktion" />
                </colgroup>
                <thead>
                  <tr>
                    <th scope="col">Datei</th>
                    <th scope="col">Architektur</th>
                    <th scope="col" className="zahl">
                      Größe
                    </th>
                    <th scope="col">Prüfsumme (SHA-256)</th>
                    <th scope="col">
                      <span className="sr-only">Herunterladen</span>
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {[...s.dateien]
                    .sort(reihenfolge)
                    .map((d) => (
                      <tr key={d.name}>
                        <td>
                          <div className="name">
                            {beschreibung(s.os, d)}
                            {empfohlen(d) && <span className="downloads-empfohlen"> · empfohlen</span>}
                          </div>
                          <div className="klein mono">{d.name}</div>
                        </td>
                        <td className="arch">{d.arch ? (archName[d.arch] ?? d.arch) : "–"}</td>
                        <td className="zahl">{mb(d.groesse)}</td>
                        <td>
                          <details className="pruefsumme">
                            <summary title="Ganze Prüfsumme zeigen">
                              <code>{d.sha256.slice(0, 16)}…</code>
                              <span className="sr-only"> ganze Prüfsumme zeigen</span>
                            </summary>
                            <code className="pruefsumme-ganz">{d.sha256}</code>
                          </details>
                        </td>
                        <td>
                          <div className="downloads-aktion">
                            <a className="knopf knopf-klein" href={link(s.os, d.name)} download={d.name}>
                              Herunterladen
                            </a>
                            {d.signatur && (
                              <a className="klein" href={link(s.os, d.signatur)} download={d.signatur} title="Signatur für das Agent-Update">
                                .sig
                              </a>
                            )}
                          </div>
                        </td>
                      </tr>
                    ))}
                </tbody>
              </table>
            </div>
          </div>
        ))
      )}
    </section>
  );
}

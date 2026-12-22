// SPDX-License-Identifier: AGPL-3.0-only

// Texte der Seite Verbund. Die Seite ist in den Programmen der Familie gleich;
// diese Datei stellt bereit, was sie an Texten braucht.

const texte: Record<string, string> = {
  "verbund.titel": "Verbund",
  "verbund.hinweis": "Verbindungen zu anderen Programmen, ohne Adressen und Schlüssel abzutippen. Ein Antrag bewirkt nichts, bis ein Admin den Mandanten wählt und mit einem frischen Code bestätigt. Vor dem Bestätigen das Kennzeichen mit dem im anderen Programm vergleichen.",
  "verbund.eigene_adresse": "Dieses Programm meldet sich als",
  "verbund.offen": "Offene Anträge",
  "verbund.offen_leer": "Keine offenen Anträge.",
  "verbund.verbunden": "Verbunden",
  "verbund.verbunden_leer": "Noch keine Verbindung über den Verbund. Von Hand eingerichtete stehen unter API-Tokens und Alarme › Kanäle.",
  "verbund.erledigt": "Erledigt und abgelaufen ({1})",
  "verbund.mandant": "Mandant",
  "verbund.bitte_waehlen": "Bitte wählen",
  "verbund.bestaetigen": "Gewählte bestätigen ({1})",
  "verbund.bestaetigt": "Bestätigt: {1}",
  "verbund.rechte": "Einzeln bestätigen",
  "verbund.pflicht": "(nötig)",
  "verbund.netz": "{1} als Alarmziel zulassen und dem Wurzelzertifikat vertrauen (gilt für die ganze Installation)",
  "verbund.netz_fehlt": "{1} ist nicht als Alarmziel zugelassen oder das Wurzelzertifikat ist unbekannt. Beides muss der Betreiber bestätigen, sonst kommt kein Alarm an.",
  "verbund.ohne_adresse": "Adresse noch unbekannt",
  "verbund.kennzeichen": "Kennzeichen",
  "verbund.gilt_bis": "gilt bis {1}",
  "verbund.wartet_antwort": "Bestätigt für {2}. Es fehlt noch die Antwort von {1}.",
  "verbund.erst_antwort": "Antrag in {1} einspielen, dort bestätigen und die Antwort hier einspielen. Dann hier bestätigen.",
  "verbund.freigabe_noetig": "Der Betreiber muss diesen Antrag erst für diesen Mandanten freigeben.",
  "verbund.freigabe_hinweis": "Als Betreiber: einem Mandanten zuordnen. Bestätigen muss danach dessen Admin.",
  "verbund.freigeben": "Für diesen Mandanten freigeben",
  "verbund.freigegeben_ok": "Freigegeben für {1}",
  "verbund.ablehnen": "Ablehnen",
  "verbund.ablehnen_frage": "Antrag von {1} ablehnen? Er lässt sich danach nicht mehr benutzen.",
  "verbund.trennen": "Trennen",
  "verbund.trennen_frage": "Verbindung mit {1} trennen? Schlüssel und Adressen verlieren hier sofort ihre Wirkung. Im anderen Programm bitte auch trennen.",
  "verbund.abbrechen": "Abbrechen",
  "verbund.pruefen": "Prüfen",
  "verbund.pruefen_ok": "Verbindung mit {1} steht.",
  "verbund.fuer": "Mandant {1}",
  "verbund.antwort_datei": "Antwort als Datei",
  "verbund.antrag_datei": "Antrag als Datei",
  "verbund.zustand_abgelehnt": "abgelehnt",
  "verbund.zustand_abgelaufen": "abgelaufen",
  "verbund.zustand_getrennt": "getrennt",
  "verbund.datei_titel": "Von Hand mit Dateien",
  "verbund.datei_hinweis": "Ohne Einrichter, etwa wenn die Programme auf getrennten Rechnern laufen: Antrag hier herunterladen, im anderen Programm einspielen und bestätigen, die Antwort herunterladen und hier einspielen. Die Antwort ist verschlüsselt; lesen kann sie nur dieses Programm. Beides gilt 24 Stunden.",
  "verbund.antrag_art": "Gewünschte Verbindung",
  "verbund.antrag_stellen": "Antrag herunterladen",
  "verbund.antrag_ok": "Antrag heruntergeladen. Bitte in {1} einspielen: Verwaltung › Verbund.",
  "verbund.datei_waehlen": "Antrag oder Antwort einspielen",
  "verbund.datei_einspielen": "Einspielen",
  "verbund.datei_antrag_ok": "Antrag eingespielt, er steht jetzt unter „Offene Anträge“.",
  "verbund.datei_antwort_ok": "Antwort eingespielt.",
  "verbund.satz_anbieter_sensoren-lesen": "{1} möchte Geräte, Sensoren und ihren Zustand lesen. Das Token gilt ein Jahr.",
  "verbund.satz_antragsteller_alarme-senden": "OpenWacht möchte Alarme als Tickets an {1} schicken.",
  "verbund.kurz_alarme-senden": "Alarme als Tickets",
  "verbund.netz_ziel": "{1} in die Netzfreigabe aufnehmen (gilt für die ganze Installation)",
  "verbund.netz_ziel_fehlt": "{1} fehlt in der Netzfreigabe. Der Betreiber muss die Adresse freigeben, sonst kommt keine Verbindung zustande.",
  "verbund.umschalter": "Andere Programme",
  "verbund.satz_antragsteller_verzeichnis": "{1} schlägt vor, das Firmenverzeichnis für die Anmeldung anzubinden.",
  "verbund.satz_antragsteller_umschalter": "{1} schlägt ein Menü mit den anderen Programmen vor. Es enthält nur Verweise.",
  "verbund.angebot_anbindung": "Art",
  "verbund.angebot_ldap": "Active Directory (LDAPS)",
  "verbund.angebot_oidc": "OpenID Connect",
  "verbund.angebot_name": "Name",
  "verbund.angebot_server": "Server",
  "verbund.angebot_wurzel": "Eigene Wurzel",
  "verbund.angebot_basis": "Suchbasis",
  "verbund.angebot_konto": "Dienstkonto oder Client-ID",
  "verbund.angebot_netbios": "NetBIOS-Name",
  "verbund.angebot_domaenen": "Domänen",
  "verbund.angebot_verschachtelt": "Verschachtelte Gruppen",
  "verbund.angebot_ja": "ja",
  "verbund.angebot_admin_gruppe": "Diese Gruppe wird Admin",
  "verbund.angebot_gruppen_claim": "Claim für Gruppen",
  "verbund.angebot_adress_claim": "Claim für die Adresse",
  "verbund.angebot_kennwort": "Kennwort",
  "verbund.angebot_kennwort_text": "liegt verschlüsselt bei, wird nicht angezeigt",
};

function t(k: string, ...werte: (string | number)[]): string {
  return werte.reduce<string>((s, w, i) => s.replaceAll(`{${i + 1}}`, String(w)), texte[k] ?? k);
}

export const useT = () => t;
export const useTexte = () => ({ sprache: "de" });

export function datum(iso: string, _sprache: string): string {
  return new Date(iso).toLocaleString("de-DE", { year: "numeric", month: "2-digit", day: "2-digit", hour: "2-digit", minute: "2-digit" });
}

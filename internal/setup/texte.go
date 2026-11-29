// SPDX-License-Identifier: AGPL-3.0-only

package setup

// text: ein Eintrag der Tabelle, Deutsch und Englisch. „&“ markiert das
// Alt-Kürzel; Platzhalter wie in fmt.Sprintf müssen in beiden Sprachen in
// derselben Reihenfolge stehen (Test TestTexteVollstaendig).
type text struct{ de, en string }

var texte = map[string]text{}

func init() {
	for _, t := range []map[string]text{texteGemeinsam, texteDesktop, texteAgent} {
		for k, v := range t {
			if _, doppelt := texte[k]; doppelt {
				panic("Text doppelt: " + k)
			}
			texte[k] = v
		}
	}
}

var texteGemeinsam = map[string]text{
	"weiter":        {"&Weiter", "&Next"},
	"zurueck":       {"&Zurück", "&Back"},
	"abbrechen":     {"Abbrechen", "Cancel"},
	"installieren":  {"&Installieren", "&Install"},
	"fertig":        {"&Fertig", "&Finish"},
	"schliessen":    {"&Schließen", "&Close"},
	"entfernen":     {"&Entfernen", "&Remove"},
	"protokoll":     {"Protokoll", "Log"},
	"details":       {"Details", "Details"},
	"version_zeile": {"Version %s · %s · Herausgeber laut Signatur", "Version %s · %s · publisher as signed"},
	"schritt":       {"Schritt %d von %d", "Step %d of %d"},
	"ereignis":      {"Ereignisanzeige › Windows-Protokolle › Anwendung, Quelle %s", "Event Viewer › Windows Logs › Application, source %s"},
	"laeuft_schon": {"Das Setup läuft bereits (auch in einer anderen Sitzung). Bitte dort beenden und erneut starten.",
		"Setup is already running (possibly in another session). Please finish it there and start again."},
	"abbrechen_frage":  {"Setup abbrechen?", "Cancel setup?"},
	"abbrechen_text":   {"Bisher wurde nichts verändert.", "Nothing has been changed yet."},
	"abbrechen_ja":     {"&Abbrechen", "&Cancel setup"},
	"abbrechen_nein":   {"&Weitermachen", "&Continue"},
	"aktualisieren":    {"&Aktualisieren auf %s", "&Update to %s"},
	"reparieren":       {"&Reparieren", "&Repair"},
	"neuer_titel":      {"Eine neuere Version ist installiert.", "A newer version is installed."},
	"neuer_text":       {"Installiert ist %s, dieses Setup bringt %s. Ältere Versionen installiert das Setup nicht über neuere. Weiter: das neuere Setup verwenden oder hier entfernen.", "Version %s is installed, this setup contains %s. Setup does not install an older version over a newer one. Next: use the newer setup or remove the program here."},
	"arch_win_titel":   {"Dieses Setup passt nicht zu diesem Windows.", "This setup does not match this Windows."},
	"arch_win_text":    {"Das Setup ist für %s, Windows läuft auf %s. Bitte das Setup für %s verwenden.", "This setup is for %s, Windows runs on %s. Please use the setup for %s."},
	"arch_fremd_titel": {"Installiert ist die Fassung für eine andere Architektur.", "A version for a different architecture is installed."},
	"arch_fremd_text":  {"Installiert ist %s, dieses Setup ist für %s. Es installiert keine zweite Fassung daneben. Entfernen, dann neu installieren, oder das Setup für %s verwenden.", "The installed version is for %s, this setup is for %s. It does not install a second copy. Remove, then install again, or use the setup for %s."},
	"unklar_titel":     {"Es gibt Reste einer Installation ohne lesbare Version.", "There are remains of an installation without a readable version."},
	"unklar_text":      {"Bitte zuerst entfernen, dann neu installieren.", "Please remove first, then install again."},
	"win_alt_titel":    {"Windows ist zu alt.", "Windows is too old."},
	"win_alt_text":     {"OpenWacht braucht Windows 10 bzw. Windows Server 2016 oder neuer.", "OpenWacht requires Windows 10 or Windows Server 2016 or later."},
	"nicht_moeglich":   {"Installation nicht möglich", "Installation not possible"},
	"fehler_titel":     {"Es ist ein Fehler aufgetreten", "An error occurred"},
	"fehler_allgemein": {"Die Installation ist nicht vollständig gelungen. Was schon geändert war, wurde zurückgenommen, soweit möglich.", "Installation did not complete. Changes made so far were rolled back where possible."},
	"was_tun":          {"Was möchtest du tun?", "What would you like to do?"},
	"ist_installiert":  {"%s %s ist installiert", "%s %s is installed"},
	"entfernt_titel":   {"Entfernt", "Removed"},
	"rest_neustart":    {"Ein Rest des Setups wird beim nächsten Neustart gelöscht.", "A remainder of the setup will be deleted at the next restart."},
}

// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

// Verbund-Art „verzeichnis“: Der Einrichter schlägt die Anbindung an das
// Verzeichnis (LDAPS) oder einen Anmeldedienst (OpenID Connect) vor, damit sie
// nur einmal einzugeben ist. Der Admin sieht den Inhalt ohne Kennwort, bestätigt
// ihn und kann ihn danach wie jede andere Anbindung ändern.
//
// Diese Datei ist in den Programmen der Familie bis auf Namen gleich.

import (
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/garrulus-it/openwacht/internal/verbund"
)

// verbundDir ist der Inhalt eines Vorschlags. Was die Felder bedeuten, steht in
// docs/verbund.md; geprüft werden sie wie Eingaben von Hand.
type verbundDir struct {
	Art, Name, URL, CA, BaseDN, Konto, NetBIOS string
	Domaenen                                   []string
	Verschachtelt                              bool
	AdminGruppe                                string
	GruppenClaim, AdressClaim                  string
	Kennwort                                   string
}

var verbundDirFelder = []string{"anbindung", "name", "server", "wurzel", "basis", "konto", "netbios", "domaenen", "verschachtelt",
	"admin_gruppe", "gruppen_claim", "adress_claim"}

func verbundDirLesen(g *verbund.Secret) (*verbundDir, error) {
	for k := range g.Data {
		if !slices.Contains(verbundDirFelder, k) {
			return nil, verbundFehler(verbund.ErrFormat)
		}
	}
	d := &verbundDir{Art: g.Data["anbindung"], Name: g.Data["name"], URL: g.Data["server"], BaseDN: g.Data["basis"], Konto: g.Data["konto"],
		NetBIOS: g.Data["netbios"], Verschachtelt: g.Data["verschachtelt"] == "ja", AdminGruppe: g.Data["admin_gruppe"],
		GruppenClaim: g.Data["gruppen_claim"], AdressClaim: g.Data["adress_claim"]}
	pw, err := base64.StdEncoding.DecodeString(g.Value)
	if d.Art != "ldap" && d.Art != "oidc" || err != nil || len(pw) == 0 || !utf8.Valid(pw) || strings.ContainsRune(string(pw), 0) {
		return nil, verbundFehler(verbund.ErrFormat)
	}
	d.Kennwort = string(pw)
	d.Domaenen = strings.FieldsFunc(g.Data["domaenen"], func(r rune) bool { return r == ',' || r == ' ' })
	if w := g.Data["wurzel"]; w != "" {
		der, err := base64.StdEncoding.DecodeString(w)
		if err != nil {
			return nil, verbundFehler(verbund.ErrFormat)
		}
		if c, err := x509.ParseCertificate(der); err != nil || !c.IsCA {
			return nil, verbundFehler(verbund.ErrFormat)
		}
		d.CA = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	}
	return d, nil
}

func verbundDirZiel(g *verbund.Secret) string { return g.Data["server"] }

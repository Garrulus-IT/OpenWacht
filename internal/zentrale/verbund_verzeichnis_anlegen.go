// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

// Vorschlag „verzeichnis“ einrichten: dieselbe Anbindung, wie sie ein Admin von
// Hand anlegt (verzeichnisse.go), mit seinen Rechten.

import (
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/garrulus-it/openwacht/internal/verbund"
)

var verbundVerzeichnisArt = verbundArt{Art: "verzeichnis", Rolle: verbundAntragsteller, Partner: []string{"einrichter"}, Extras: []verbundExtra{},
	Braucht: map[string]string{}, Netz: true, ziel: verbundDirZiel, einrichten: verbundVerzeichnis, pruefen: verbundVerzeichnisPruefen,
	zuruecknehmen: func(ctx context.Context, tx pgx.Tx, z *verbundZeile) error {
		// Von Hand auf einen anderen Server umgestellt: gehört nicht mehr dazu.
		_, err := tx.Exec(ctx, `DELETE FROM openwacht.directories d USING openwacht.verbund v
			WHERE v.id = $1 AND d.id = v.ref AND d.url = v.settings->>'server'`, z.ID)
		return err
	}}

func verbundVerzeichnis(ctx context.Context, s *Server, user string, z *verbundZeile, tenant string, g *verbund.Secret) error {
	d, err := verbundDirLesen(g)
	if err != nil {
		return err
	}
	if u, err := url.Parse(d.URL); err != nil || d.Art == "ldap" && u.Scheme != "ldaps" {
		return badRequest("Server: ldaps://name[:port].")
	}
	in := dirIn{Art: d.Art, Mandant: tenant, Name: d.Name, URL: d.URL, CA: d.CA, Passwort: d.Kennwort, BaseDN: d.BaseDN, NetBIOS: d.NetBIOS,
		Domaenen: d.Domaenen, Verschachtelt: &d.Verschachtelt,
		// Für AD-Konten verlangt OpenWacht den zweiten Faktor nur mit diesem Schalter.
		ZweiFaktor: true}
	if d.Art == "oidc" {
		in.ClientID, in.BaseDN, in.GruppenClaim, in.AdressClaim = d.Konto, "", d.GruppenClaim, d.AdressClaim
	} else {
		in.BindDN = d.Konto
	}
	if d.AdminGruppe != "" {
		in.Gruppen = append(in.Gruppen, struct {
			Gruppe  string `json:"gruppe"`
			Mandant string `json:"mandant"`
			Rolle   string `json:"rolle"`
		}{d.AdminGruppe, tenant, "admin"})
	}
	if err := in.validate(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	_, err = s.dirAnlegen(ctx, user, &in, func(tx pgx.Tx, id string) error {
		_, err := tx.Exec(ctx, `SELECT openwacht.verbund_finish($1, $2, $3)`, z.ID, id, map[string]string{"anbindung": in.Art, "server": in.URL})
		return err
	})
	return err
}

func verbundVerzeichnisPruefen(ctx context.Context, s *Server, id, _ string) error {
	var ref *string
	if err := s.verbundDienst().QueryRow(ctx, `SELECT openwacht.verbund_dienst_ref($1)::text`, id).Scan(&ref); err != nil {
		return err
	}
	weg := badRequest("Die Anbindung fehlt oder ist abgeschaltet.")
	if ref == nil {
		return weg
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	d, err := scanDir(s.verbundDienst().QueryRow(ctx, `SELECT `+dirCols+` FROM openwacht.directory_sync_list() d WHERE d.id = $1`, ref))
	if errors.Is(err, pgx.ErrNoRows) {
		if d, err = scanDir(s.verbundDienst().QueryRow(ctx, `SELECT `+dirCols+` FROM openwacht.directory_oidc($1) d`, ref)); errors.Is(err, pgx.ErrNoRows) {
			return weg
		}
		if err != nil {
			return err
		}
		c, err := s.oidcConfig(d)
		if err == nil {
			_, err = c.Discover(ctx)
		}
		return err
	}
	if err != nil {
		return err
	}
	c, err := s.dirConfig(d)
	if err != nil {
		return err
	}
	c.Timeout = 10 * time.Second
	return c.Test(ctx)
}

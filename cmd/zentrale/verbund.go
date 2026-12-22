// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"context"
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/garrulus-it/openwacht/internal/auth"
	"github.com/garrulus-it/openwacht/internal/zentrale"
)

// cmdVerbund: `openwacht-zentrale verbund …` (docs/verbund.md). Im Container genügt
// `docker compose exec -T zentrale /usr/bin/openwacht-zentrale verbund …`; sonst
// braucht der Befehl OPENWACHT_DB und OPENWACHT_SCHLUESSEL wie der Dienst.
func cmdVerbund(ctx context.Context, args []string, in io.Reader, out io.Writer) error {
	dsn, keyFile := os.Getenv("OPENWACHT_DB"), os.Getenv("OPENWACHT_SCHLUESSEL")
	if dsn == "" && imContainerUmgebung() {
		c := containerFromEnv()
		pw, err := leseGeheim(ctx, c.geheim, "zentrale", time.Now())
		if err != nil {
			return err
		}
		dsn, keyFile = dsnFuer(c.host, "openwacht_zentrale", pw), filepath.Join(c.geheim, "schluessel")
	}
	if dsn == "" || keyFile == "" {
		return errors.New("OPENWACHT_DB und OPENWACHT_SCHLUESSEL (Datei mit dem Hauptschlüssel) setzen oder die Seite Benutzer und Zugänge › Verbund benutzen")
	}
	key, err := auth.LoadKeyFile(keyFile)
	if err != nil {
		return err
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()
	open, err := zentrale.SetupOpen(ctx, pool)
	if err != nil {
		return err
	}
	if open {
		return errors.New("Erst die Einrichtung im Browser abschließen")
	}
	cfg := zentrale.Config{SettingsFromDB: true}
	adresse := os.Getenv("OPENWACHT_BASIS_URL")
	if adresse == "" {
		b, err := zentrale.ReadBetrieb(ctx, pool)
		if err != nil {
			return err
		}
		adresse = b.ProxyURL
	}
	if adresse == "" {
		i, err := zentrale.ReadInstall(ctx, pool)
		if err != nil {
			return err
		}
		if i.BaseURL == nil {
			return errors.New("Keine Adresse gespeichert: OPENWACHT_BASIS_URL auf die öffentliche Adresse setzen")
		}
		adresse = *i.BaseURL
		if cfg.HTTPS, err = zentrale.LoadHTTPS(ctx, pool, key); err != nil {
			return err
		}
	}
	if cfg.BaseURL, err = url.Parse(adresse); err != nil {
		return err
	}
	srv, err := zentrale.New(cfg, pool, key)
	if err != nil {
		return err
	}
	if err := srv.ReloadSettings(ctx); err != nil {
		return err
	}
	if err := zentrale.LoadTrustRoots(ctx, pool); err != nil {
		return err
	}
	return srv.VerbundBefehl(ctx, args, in, out)
}

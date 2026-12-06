// SPDX-License-Identifier: AGPL-3.0-only

package main

// Betrieb mit Docker (deploy/docker/compose.yaml, ab 1.0.18):
//
//	openwacht-zentrale container         die Zentrale
//	openwacht-zentrale container-traps   der Trap-Dienst (eigener Container)
//
// `container` erledigt, was unter Linux `installieren` und systemd tun:
//
//  1. Zugangsdaten und Hauptschlüssel aus dem Ordner OPENWACHT_GEHEIM
//     (Vorgabe /geheim/app) lesen. Der Container der Datenbank legt sie beim
//     ersten Start an (Dateien mit Rechten 0400, nie in compose.yaml).
//  2. Warten, bis die Datenbank antwortet (höchstens zwei Minuten).
//  3. Stehen Migrationen an und gibt es schon Daten: vorher eine Sicherung
//     im Container der Datenbank anfordern und abwarten. Schlägt sie fehl,
//     wird nichts migriert.
//  4. Migrieren.
//  5. Starten: Oberfläche mit HTTPS der Zentrale auf Port 8443 im Container
//     oder, nach Umstellen im Browser, hinter einem Reverse Proxy auf Port
//     8080 (HTTP); Agent-Port 8444. Solange die Einrichtung offen ist, steht
//     der Einmal-Link im Log (docker compose logs zentrale). Ein Neustart für
//     eine neue Adresse oder Betriebsart geschieht im selben Prozess.
//
// `container-traps` läuft unter einem eigenen Konto (65533) mit eigener
// Datenbankrolle (openwacht_trapdienst, nur die Funktionen traps_*) und hat
// nur den Trap-Schlüssel, nicht den Hauptschlüssel: wie openwacht-traps.service
// unter systemd. Port 162/udp öffnet er ohne Sonderrechte (Docker setzt im
// Container net.ipv4.ip_unprivileged_port_start=0).

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/garrulus-it/openwacht/internal/auth"
	"github.com/garrulus-it/openwacht/internal/db"
	"github.com/garrulus-it/openwacht/internal/traps"
	"github.com/garrulus-it/openwacht/internal/version"
	"github.com/garrulus-it/openwacht/internal/zentrale"
)

// Ports im Container; nach außen legt sie compose.yaml fest.
const (
	containerHTTPS = ":8443"
	containerProxy = ":8080"
	containerAgent = ":8444"
	containerTraps = ":162"
)

// imContainer: Betrieb mit `openwacht-zentrale container` (Sicherung im
// Browser, feste Ports im Container, Neustart im Prozess).
var imContainer bool

// agentPortAussen: Port des Agent-Ports auf dem Docker-Host (für den
// Einzeiler und die Adresse in den Tokens); 0 = wie im Container.
var agentPortAussen int

// containerNamen: Namen des Docker-Hosts (OPENWACHT_NAMEN) für das vorläufige
// Zertifikat und den Einmal-Link.
var containerNamen []string

type containerConfig struct {
	geheim     string // Ordner mit eigentuemer, zentrale, schluessel bzw. dienst, schluessel (Traps)
	host       string // Name des Datenbank-Containers
	portAussen string
	agentPort  string
	namen      []string
}

func containerFromEnv() containerConfig {
	c := containerConfig{
		geheim:     envOr("OPENWACHT_GEHEIM", "/geheim/app"),
		host:       envOr("OPENWACHT_DB_HOST", "db"),
		portAussen: envOr("OPENWACHT_PORT", "8443"),
		agentPort:  envOr("OPENWACHT_AGENT_PORT", "8444"),
	}
	for _, n := range strings.Split(os.Getenv("OPENWACHT_NAMEN"), ",") {
		if n = strings.TrimSpace(strings.ToLower(n)); n != "" {
			c.namen = append(c.namen, n)
		}
	}
	return c
}

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

// dsnFuer baut die Verbindung für eine Rolle. Das Passwort steht in
// einfachen Anführungszeichen (libpq-Format), damit kein Zeichen die Angabe
// aufbricht. Die Verbindung bleibt im Netz der Compose-Datei; die Datenbank
// ist nach außen nicht veröffentlicht.
func dsnFuer(host, rolle, passwort string) string {
	esc := strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(passwort)
	return fmt.Sprintf("host=%s port=5432 user=%s password='%s' dbname=openwacht sslmode=disable connect_timeout=5", host, rolle, esc)
}

// leseGeheim liest eine Datei aus dem Ordner mit den Geheimnissen und wartet,
// bis der Container der Datenbank sie angelegt hat.
func leseGeheim(ctx context.Context, dir, name string, bis time.Time) (string, error) {
	p := filepath.Join(dir, name)
	for {
		b, err := os.ReadFile(p)
		if err == nil && len(strings.TrimSpace(string(b))) > 0 {
			return strings.TrimSpace(string(b)), nil
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("%s: %w", p, err)
		}
		if time.Now().After(bis) {
			return "", fmt.Errorf("%s fehlt: Der Container der Datenbank legt die Datei beim ersten Start an (docker compose logs db)", p)
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(time.Second):
		}
	}
}

func cmdContainer(ctx context.Context, args []string, out io.Writer) error {
	if len(args) > 0 {
		return errors.New("container hat keine Optionen; Ports und Namen kommen aus compose.yaml")
	}
	c := containerFromEnv()
	bis := time.Now().Add(2 * time.Minute)
	pw := map[string]string{}
	for _, n := range []string{"eigentuemer", "zentrale", "schluessel"} {
		v, err := leseGeheim(ctx, c.geheim, n, bis)
		if err != nil {
			return err
		}
		pw[n] = v
	}
	keyFile := filepath.Join(c.geheim, "schluessel")
	if _, err := auth.LoadKeyFile(keyFile); err != nil {
		return err
	}
	ownerDSN := dsnFuer(c.host, "openwacht_owner", pw["eigentuemer"])
	conn, err := waitForDB(ctx, ownerDSN, bis)
	if err != nil {
		return err
	}
	if err := migrateWithBackup(ctx, conn, out); err != nil {
		conn.Close(ctx)
		return err
	}
	conn.Close(ctx)

	// cmdServe liest die Verbindungen aus der Umgebung, wie unter systemd.
	os.Setenv("OPENWACHT_DB_EIGENTUEMER", ownerDSN)
	os.Setenv("OPENWACHT_DB", dsnFuer(c.host, "openwacht_zentrale", pw["zentrale"]))
	imContainer = true
	containerNamen = c.namen
	if p, err := strconv.Atoi(c.portAussen); err == nil && p > 0 && p < 65536 {
		zentrale.PortAussen = p
	}
	if p, err := strconv.Atoi(c.agentPort); err == nil && p > 0 && p < 65536 {
		agentPortAussen = p
	}
	neuerLinkHinweis = "docker compose restart zentrale"
	zentrale.NeuerLinkHinweis = neuerLinkHinweis
	for {
		linkCtx, stopLink := context.WithCancel(ctx)
		go containerLinkAusgeben(linkCtx, c, out)
		err := cmdServe(ctx, []string{"-schluessel", keyFile, "-adresse", containerHTTPS, "-agent-adresse", containerAgent})
		stopLink()
		if !errors.Is(err, errRestart) {
			return err
		}
		slog.Info("Neustart im Container für die neue Adresse bzw. Betriebsart")
	}
}

func waitForDB(ctx context.Context, dsn string, bis time.Time) (*pgx.Conn, error) {
	var last error
	for {
		conn, err := pgx.Connect(ctx, dsn)
		if err == nil {
			return conn, nil
		}
		last = err
		if time.Now().After(bis) {
			return nil, fmt.Errorf("Datenbank nicht erreichbar: %w", last)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
}

// migrateWithBackup: Stehen Migrationen an und gibt es schon Daten, zuerst
// eine Sicherung im Container der Datenbank (Auftrag „vor-update“) abwarten.
func migrateWithBackup(ctx context.Context, conn *pgx.Conn, out io.Writer) error {
	pending, fresh, err := db.Pending(ctx, conn)
	if err != nil {
		return err
	}
	if pending > 0 && !fresh {
		if err := containerBackupBeforeUpdate(ctx, conn, 30*time.Minute); err != nil {
			return err
		}
	}
	n, err := db.Migrate(ctx, conn)
	if err != nil {
		return fmt.Errorf("Migrationen: %w", err)
	}
	if n > 0 {
		fmt.Fprintf(out, "%d Migration(en) eingespielt (OpenWacht %s).\n", n, version.Version)
	}
	return nil
}

// containerBackupBeforeUpdate legt den Auftrag an und wartet auf das Ergebnis. Gibt es
// die Tabelle noch nicht (Datenbank aus einer Version vor 1.0.18, etwa beim
// Umstieg von der alten Compose-Datei), ist dies kein Update im Container,
// sondern ein Wechsel; dann ohne Sicherung weiter, mit Hinweis.
func containerBackupBeforeUpdate(ctx context.Context, conn *pgx.Conn, warten time.Duration) error {
	var da bool
	if err := conn.QueryRow(ctx, `SELECT to_regclass('openwacht.container_sicherung_lauf') IS NOT NULL`).Scan(&da); err != nil {
		return err
	}
	if !da {
		slog.Warn("keine Sicherung vor dem Update: Die Datenbank stammt aus einer Version ohne Sicherung im Container; bitte vorher selbst sichern")
		return nil
	}
	var alt string
	_ = conn.QueryRow(ctx, `SELECT coalesce('Schema ' || max(version), '') FROM openwacht.schema_migrations`).Scan(&alt)
	var id int64
	if err := conn.QueryRow(ctx, `INSERT INTO openwacht.container_sicherung_lauf (art, von_version, nach_version)
		VALUES ('vor-update', nullif($1, ''), $2) RETURNING id`, alt, version.Version).Scan(&id); err != nil {
		return err
	}
	slog.Info("Sicherung vor dem Update angefordert, warte auf den Container der Datenbank", "lauf", id)
	bis := time.Now().Add(warten)
	for {
		var status string
		var fehler, datei *string
		if err := conn.QueryRow(ctx, `SELECT status, fehler, datei FROM openwacht.container_sicherung_lauf WHERE id = $1`, id).
			Scan(&status, &fehler, &datei); err != nil {
			return err
		}
		switch status {
		case "fertig":
			slog.Info("Sicherung vor dem Update fertig", "datei", deref(datei))
			return nil
		case "fehler":
			return fmt.Errorf("Sicherung vor dem Update fehlgeschlagen, nichts migriert: %s", deref(fehler))
		}
		if time.Now().After(bis) {
			_, _ = conn.Exec(ctx, `UPDATE openwacht.container_sicherung_lauf SET status = 'fehler', beendet = now(),
				fehler = 'nicht abgearbeitet (Zeitüberschreitung)' WHERE id = $1 AND status = 'offen'`, id)
			return errors.New("Sicherung vor dem Update kam nicht zustande (läuft der Container der Datenbank mit der Sicherungsschleife?); nichts migriert")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// containerLinkAusgeben: Solange die Einrichtung offen ist, den Einmal-Link
// ins Log schreiben. Die Namen im Container kennt der Browser nicht; deshalb
// stehen dort die Namen des Docker-Hosts (OPENWACHT_NAMEN) mit dem Port aus
// compose.yaml.
func containerLinkAusgeben(ctx context.Context, c containerConfig, out io.Writer) {
	conn, err := connectEnv(ctx, "OPENWACHT_DB_EIGENTUEMER")
	if err != nil {
		slog.Warn("Einrichtungslink", "fehler", err)
		return
	}
	defer conn.Close(context.WithoutCancel(ctx))
	l, err := newSetupLink(ctx, conn, 30*time.Second)
	if err != nil {
		if ctx.Err() == nil {
			slog.Warn("Einrichtungslink", "fehler", err)
		}
		return
	}
	if !l.Offen {
		return
	}
	printContainerLink(out, l, c)
}

func printContainerLink(out io.Writer, l setupLink, c containerConfig) {
	fmt.Fprintf(out, "\nEinrichtung im Browser öffnen (gilt %d Minuten, nur einmal bis „Fertig“):\n\n", int(zentrale.SetupTokenTTL/time.Minute))
	hosts := c.namen
	if len(hosts) == 0 {
		hosts = []string{"<Adresse des Docker-Hosts>"}
	}
	port := ""
	if c.portAussen != "" && c.portAussen != "443" {
		port = ":" + c.portAussen
	}
	for _, h := range hosts {
		fmt.Fprintf(out, "    https://%s%s/einrichtung#%s\n", hostForURL(h), port, l.Token)
	}
	if l.Fingerabdruck != "" {
		fmt.Fprintf(out, "\nDer Browser warnt vor dem vorläufigen Zertifikat. Weiter nur, wenn er diesen\nSHA-256-Fingerabdruck zeigt:\n\n    %s\n", l.Fingerabdruck)
	}
	fmt.Fprintln(out, "\nNeuer Link (macht den alten ungültig): docker compose restart zentrale")
}

// imContainerUmgebung: läuft der Befehl im Container (docker compose exec)?
func imContainerUmgebung() bool {
	if os.Getenv("OPENWACHT_GEHEIM") != "" {
		return true
	}
	_, err := os.Stat("/.dockerenv")
	return err == nil
}

// --- Trap-Dienst im eigenen Container ------------------------------------------

func cmdContainerTraps(ctx context.Context, args []string) error {
	if len(args) > 0 {
		return errors.New("container-traps hat keine Optionen")
	}
	dir := envOr("OPENWACHT_GEHEIM", "/geheim/traps")
	host := envOr("OPENWACHT_DB_HOST", "db")
	bis := time.Now().Add(2 * time.Minute)
	pw, err := leseGeheim(ctx, dir, "dienst", bis)
	if err != nil {
		return err
	}
	keyFile := filepath.Join(dir, "schluessel")
	if _, err := leseGeheim(ctx, dir, "schluessel", bis); err != nil {
		return err
	}
	key, err := auth.LoadKeyFile(keyFile)
	if err != nil {
		return err
	}
	pool, err := pgxpool.New(ctx, dsnFuer(host, "openwacht_trapdienst", pw))
	if err != nil {
		return err
	}
	defer pool.Close()
	// Die Zentrale migriert; erst wenn alle Migrationen dieses Programms
	// eingespielt sind, passt die Datenbank zum Trap-Dienst.
	soll, err := db.Latest()
	if err != nil {
		return err
	}
	bis = time.Now().Add(30 * time.Minute)
	for {
		var stand int
		err := pool.QueryRow(ctx, `SELECT openwacht.schema_stand()`).Scan(&stand)
		if err == nil && stand < soll {
			err = fmt.Errorf("Schema %d von %d", stand, soll)
		}
		if err == nil {
			err = traps.CheckRole(ctx, pool)
		}
		if err == nil {
			break
		}
		if time.Now().After(bis) {
			return err
		}
		slog.Info("Trap-Dienst wartet auf die Datenbank (Migrationen der Zentrale)", "grund", err)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(5 * time.Second):
		}
	}
	conn, err := net.ListenPacket("udp", containerTraps)
	if err != nil {
		return fmt.Errorf("Port 162/udp: %w", err)
	}
	defer conn.Close()
	svc, err := traps.New(ctx, traps.Config{Pool: pool, Key: key, Conn: conn})
	if err != nil {
		return err
	}
	slog.Info("Trap-Dienst gestartet", "adresse", conn.LocalAddr().String(), "version", version.Version)
	return svc.Run(ctx)
}

// --- Notausgang Betriebsart ------------------------------------------------------

// cmdResetMode: Notausgang, wenn die im Browser eingestellte Betriebsart
// „hinter einem Reverse Proxy“ den Zugang versperrt. Danach macht die
// Zentrale wieder HTTPS selbst (Adresse und Zertifikat aus der Datenbank).
func cmdResetMode(ctx context.Context, args []string, out io.Writer) error {
	if len(args) > 0 {
		return errors.New("betriebsart-zuruecksetzen hat keine Optionen")
	}
	dsn := os.Getenv("OPENWACHT_DB_EIGENTUEMER")
	restart := "sudo systemctl restart openwacht-zentrale"
	if dsn == "" && imContainerUmgebung() {
		// docker compose exec zentrale openwacht-zentrale betriebsart-zuruecksetzen
		c := containerFromEnv()
		pw, err := leseGeheim(ctx, c.geheim, "eigentuemer", time.Now())
		if err != nil {
			return err
		}
		dsn = dsnFuer(c.host, "openwacht_owner", pw)
		restart = "docker compose restart zentrale"
	}
	if dsn == "" {
		return errors.New("OPENWACHT_DB_EIGENTUEMER setzen (wie bei migrieren, siehe Handbuch Kapitel 1) oder im Container aufrufen: " +
			"docker compose exec zentrale openwacht-zentrale betriebsart-zuruecksetzen")
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	var alt *string
	if err := conn.QueryRow(ctx, `SELECT proxy_url FROM openwacht.settings`).Scan(&alt); err != nil {
		return err
	}
	if alt == nil {
		fmt.Fprintln(out, "Nichts zu tun: Die Zentrale macht HTTPS schon selbst (keine Betriebsart „hinter einem Reverse Proxy“ gespeichert).")
		return nil
	}
	tx, err := conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `UPDATE openwacht.settings SET proxy_url = NULL, proxy_adresse = NULL, vertraute_proxies = '{}'`); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO openwacht.audit_log (tenant_id, action, details)
		VALUES (NULL, 'installation.betriebsart_zurueckgesetzt', jsonb_build_object('alt', $1::text, 'weg', 'kommandozeile'))`, *alt); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	fmt.Fprintf(out, "Betriebsart zurückgesetzt (vorher hinter dem Proxy %s). Nach dem Neustart macht die Zentrale wieder HTTPS selbst:\n  %s\n", *alt, restart)
	return nil
}

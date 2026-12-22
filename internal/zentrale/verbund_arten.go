// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

// Welche Verbindungen OpenWacht anbietet und selbst wünscht, mit festen Rechten
// je Art. Beschreibung: Handbuch, Kapitel 19, „Verbund“.

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/garrulus-it/openwacht/internal/alarm"
	"github.com/garrulus-it/openwacht/internal/auth"
	"github.com/garrulus-it/openwacht/internal/verbund"
	"github.com/garrulus-it/openwacht/internal/wurzeln"
)

const (
	verbundProdukt = "openwacht"
	verbundTitel   = "OpenWacht"
	verbundTage    = 365 // Höchstwert von api_token_create
)

// Es gibt nur eine Datenbankrolle; die Funktionen des Dienstes lehnen ab, sobald
// eine Person angemeldet ist (Migration 0091).
func (s *Server) verbundDienst() *pgxpool.Pool { return s.pool }

func (s *Server) verbundAdmin(ctx context.Context, tx pgx.Tx, tenant string) error {
	var ok bool
	if err := tx.QueryRow(ctx, `SELECT $1::uuid IN (SELECT openwacht.admin_tenants())`, tenant).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return errNotFound
	}
	return nil
}

func (s *Server) verbundWurzel() string {
	if s.https == nil {
		return ""
	}
	return string(s.https.caPEM())
}

var verbundArten []verbundArt

func init() {
	verbundArten = []verbundArt{
		verbundVerzeichnisArt,
		verbundUmschalter,
		// Geräte, Sensoren und ihr Zustand, nur lesend; für jedes Programm, das
		// ein Admin bestätigt.
		{Art: "sensoren-lesen", Rolle: verbundAnbieter, Partner: []string{"openpforte", "*"}, Extras: []verbundExtra{}, Braucht: map[string]string{},
			ausstellen: verbundToken,
			zuruecknehmen: func(ctx context.Context, tx pgx.Tx, z *verbundZeile) error {
				_, err := tx.Exec(ctx, `SELECT openwacht.api_token_revoke($1)`, z.Ref) // false: schon widerrufen
				return err
			}},
		// Alarme als Tickets: Webhook-Kanal mit Signatur.
		{Art: "alarme-senden", Rolle: verbundAntragsteller, Partner: []string{"openpforte"}, Extras: []verbundExtra{}, Braucht: map[string]string{}, Netz: true,
			herstellen: verbundKanal,
			pruefen: func(ctx context.Context, s *Server, id, _ string) error {
				var ref *string
				if err := s.pool.QueryRow(ctx, `SELECT openwacht.verbund_dienst_ref($1)::text`, id).Scan(&ref); err != nil {
					return err
				}
				var chs []sendChannel
				if ref != nil {
					var err error
					if chs, err = s.loadChannels(ctx, []string{*ref}); err != nil {
						return err
					}
				}
				if len(chs) != 1 {
					return errors.New("Der Alarmkanal fehlt oder ist abgeschaltet.")
				}
				return s.sendTest(ctx, chs[0]) // Probemeldung, öffnet kein Ticket
			},
			zuruecknehmen: func(ctx context.Context, tx pgx.Tx, z *verbundZeile) error {
				var name string
				err := tx.QueryRow(ctx, `DELETE FROM openwacht.alert_channels WHERE id = $1 RETURNING name`, z.Ref).Scan(&name)
				if errors.Is(err, pgx.ErrNoRows) {
					return nil // schon von Hand gelöscht
				}
				if err != nil {
					return err
				}
				return audit(ctx, tx, z.Mandant, "alarmkanal.geloescht", map[string]any{"id": z.Ref, "name": name})
			}},
	}
}

// verbundToken: API-Token mit der Rolle Leser für genau diesen Mandanten.
func verbundToken(ctx context.Context, s *Server, tx pgx.Tx, z *verbundZeile, tenant string, _ verbundWahl) (verbund.Secret, *string, error) {
	var g verbund.Secret
	raw, h, err := newToken()
	if err != nil {
		return g, nil, err
	}
	bis := s.now().Add(verbundTage * 24 * time.Hour)
	var id string
	if err := tx.QueryRow(ctx, `SELECT openwacht.api_token_create($1, $2, 'leser', $3, $4)::text`, tenant, verbundName(z)+" (Verbund)", h, bis).Scan(&id); err != nil {
		return g, nil, err
	}
	return verbund.Secret{Value: apiTokenPrefix + raw, Tenant: tenant, Data: map[string]string{"gueltig_bis": bis.UTC().Format(time.DateOnly)}}, &id, nil
}

// verbundKanal legt den Alarmkanal an; das Ziel muss beim bestätigten Programm liegen.
func verbundKanal(ctx context.Context, s *Server, id, tenant, adresse string, g *verbund.Secret) error {
	full, origin, err := alarm.NormalizeHookURL(g.Data["eingang"])
	if err != nil {
		return badRequest("Die Antwort nennt keinen gültigen Eingang.")
	}
	if !verbundUnter(adresse, full) {
		return badRequest("Die Antwort nennt einen Eingang auf einer anderen Adresse.")
	}
	if !strings.HasPrefix(g.Value, "whsec_") {
		return badRequest("Die Antwort enthält keinen Signaturschlüssel.")
	}
	if _, err := alarm.HookSignature(g.Value, "probe", s.now().Unix(), nil); err != nil {
		return badRequest("Die Antwort enthält keinen gültigen Signaturschlüssel.")
	}
	o, err := s.verbundOeffnen(ctx, id)
	if err != nil {
		return err
	}
	kanal, err := newUUID()
	if err != nil {
		return err
	}
	ziel, err := auth.Seal(s.boxKey, []byte(full), channelAAD(kanal, tenant, origin))
	if err != nil {
		return err
	}
	geheim, err := auth.Seal(s.boxKey, []byte(g.Value), hookSecretAAD(kanal, tenant))
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `SELECT openwacht.verbund_dienst_channel($1, $2, $3, $4, $5, $6)`,
		id, kanal, verbundPartner(o.produkt)+" (Verbund)", origin, ziel, geheim)
	return err
}

func verbundPartner(p string) string {
	if p == "openpforte" {
		return "OpenPforte"
	}
	return p
}

// verbundNetzFrei: Ist die Adresse als Alarmziel zugelassen und ihre Wurzel bekannt?
func (s *Server) verbundNetzFrei(ctx context.Context, z *verbundZeile) bool {
	if z.Ziel != "" { // Verzeichnis: Netzfreigabe statt Alarmziel
		ips, err := verbundAdressen(ctx, z.Ziel)
		return err == nil && !slices.ContainsFunc(ips, func(ip netip.Addr) bool { return !s.guard.Allowed(ip) })
	}
	if !s.alertTargets.AllowedURL(strings.TrimRight(*z.Adresse, "/") + "/") {
		return false
	}
	return z.CA == nil || verbundWurzelBekannt(wurzeln.PEM(), *z.CA)
}

func verbundWurzelBekannt(vorhanden, neu string) bool {
	da := wurzeln.Describe(vorhanden)
	for _, w := range wurzeln.Describe(neu) {
		if !slices.ContainsFunc(da, func(x wurzeln.Info) bool { return x.Fingerabdruck == w.Fingerabdruck }) {
			return false
		}
	}
	return true
}

func verbundAdressen(ctx context.Context, adresse string) ([]netip.Addr, error) {
	art, wert, ok := verbundZiel(adresse)
	if !ok {
		return nil, badRequest("Adresse ungültig.")
	}
	if art == "netz" {
		return []netip.Addr{netip.MustParsePrefix(wert).Addr()}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", wert)
	if err != nil || len(ips) == 0 {
		return nil, badRequest("Der Name „" + wert + "“ lässt sich nicht auflösen.")
	}
	for i := range ips {
		ips[i] = ips[i].Unmap()
		// Ein Name, der auf den Server selbst oder auf Metadaten-Dienste zeigt,
		// kommt nicht still in die Netzfreigabe; als IP-Adresse stünde das da.
		if ips[i].IsLoopback() || ips[i].IsLinkLocalUnicast() || ips[i].IsUnspecified() || ips[i].IsMulticast() {
			return nil, badRequest("Der Name „" + wert + "“ zeigt auf diesen Server selbst oder auf eine besondere Adresse. Bitte in der Netzfreigabe von Hand eintragen.")
		}
	}
	return ips, nil
}

// verbundNetzErgaenzen: genau die Adressen dieses einen Ziels in die Netzfreigabe.
func (s *Server) verbundNetzErgaenzen(ctx context.Context, tx pgx.Tx, z *verbundZeile) error {
	if s.pinned(setNets) {
		return badRequest("Die Netzfreigabe ist per Startoption gesetzt. Bitte dort ergänzen.")
	}
	ips, err := verbundAdressen(ctx, z.Ziel)
	if err != nil {
		return err
	}
	// Bisher nur der Vorgabewert: Was gilt, gilt weiter.
	netze := prefixStrings(s.guard.Networks())
	var eigene *[]string
	if err := tx.QueryRow(ctx, `SELECT check_nets::text[] FROM openwacht.settings`).Scan(&eigene); err != nil {
		return err
	}
	if eigene != nil {
		netze = *eigene
	}
	for _, ip := range ips {
		netze = append(netze, netip.PrefixFrom(ip, ip.BitLen()).String())
	}
	alle, err := parseNets(netze)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE openwacht.settings SET check_nets = $1`, alle)
	return err
}

// verbundNetzAufnehmen: genau dieses Alarmziel und, falls nötig, seine Wurzel.
// Beides gilt für die ganze Installation und darf nur der Betreiber.
func (s *Server) verbundNetzAufnehmen(ctx context.Context, tx pgx.Tx, z *verbundZeile) error {
	if err := requireOperator(ctx, tx); err != nil {
		return err
	}
	if z.Ziel != "" {
		return s.verbundNetzErgaenzen(ctx, tx, z)
	}
	_, origin, err := alarm.NormalizeHookURL(strings.TrimRight(*z.Adresse, "/") + "/")
	if err != nil {
		return badRequest("Adresse ungültig.")
	}
	if !s.alertTargets.AllowedURL(origin + "/") {
		if s.pinned(setTargets) {
			return badRequest("Die Alarmziele sind per Startoption gesetzt. Bitte dort ergänzen.")
		}
		// Aus dieser Transaktion lesen: Ein zweiter Antrag im selben Zug darf das
		// Ziel des ersten nicht verlieren.
		var liste []string
		if err := tx.QueryRow(ctx, `SELECT coalesce(alert_targets, '{}') FROM openwacht.settings`).Scan(&liste); err != nil {
			return err
		}
		t, err := alarm.ParseTargets(strings.Join(append(liste, origin), ","))
		if err != nil {
			return badRequest("Alarmziele: " + err.Error() + ".")
		}
		if tag, err := tx.Exec(ctx, `UPDATE openwacht.settings SET alert_targets = $1`, t.List()); err != nil {
			return err
		} else if tag.RowsAffected() != 1 {
			return &apiError{403, "Einstellungen ändern darf nur der Betreiber."}
		}
	}
	if z.CA == nil {
		return nil
	}
	var alt *string
	if err := tx.QueryRow(ctx, `SELECT openwacht.trust_roots()`).Scan(&alt); err != nil {
		return err
	}
	text := ""
	if alt != nil {
		text = *alt
	}
	if verbundWurzelBekannt(text, *z.CA) {
		return nil
	}
	clean, fps, err := wurzeln.Parse(text+"\n"+*z.CA, s.now())
	if err != nil {
		return badRequest(fmt.Sprintf("Wurzel: %s", err))
	}
	_, err = tx.Exec(ctx, `SELECT openwacht.install_set_roots($1, $2)`, clean, fps)
	return err
}

// verbundNetzNachher übernimmt Alarmziele und Wurzeln ohne Neustart.
func (s *Server) verbundNetzNachher(ctx context.Context) {
	s.reloadAfterWrite(ctx)
	if err := LoadTrustRoots(context.WithoutCancel(ctx), s.pool); err != nil {
		slog.Warn("Eigene Wurzeln nicht übernommen", "fehler", err)
	}
}

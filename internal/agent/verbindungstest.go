// SPDX-License-Identifier: AGPL-3.0-only

package agent

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/garrulus-it/openwacht/internal/agentproto"
	"github.com/garrulus-it/openwacht/internal/pki"
)

// PruefeZentrale prüft die Form der Adresse (https://host:port).
func PruefeZentrale(zentrale string) error {
	_, err := checkZentrale(zentrale)
	return err
}

// Verbindungstest baut nur die TLS-Verbindung zum Agent-Port auf und prüft
// das Zertifikat der Zentrale gegen die CA aus dem Token, wie Register beim
// ersten Kontakt. Er löst das Token nicht ein (keine Anfrage an die
// Zentrale) und ist nur ein Indiz: Der Dienst läuft später unter einem
// anderen Konto, eine Firewall kann ihn anders behandeln.
func Verbindungstest(ctx context.Context, zentrale, token string) error {
	u, err := checkZentrale(zentrale)
	if err != nil {
		return err
	}
	_, fp, err := agentproto.ParseToken(token)
	if err != nil {
		return err
	}
	host, port := u.Hostname(), u.Port()
	if port == "" {
		port = "443"
	}
	d := tls.Dialer{NetDialer: &net.Dialer{Timeout: 10 * time.Second}, Config: &tls.Config{
		MinVersion: tls.VersionTLS13,
		ServerName: host,
		// Die normale Prüfung entfällt nur, weil VerifyConnection sie durch die
		// strengere Prüfung gegen den Fingerabdruck ersetzt.
		InsecureSkipVerify: true,
		VerifyConnection: func(cs tls.ConnectionState) error {
			raw := make([][]byte, 0, len(cs.PeerCertificates))
			for _, c := range cs.PeerCertificates {
				raw = append(raw, c.Raw)
			}
			if _, err := pki.VerifyPinnedServer(raw, fp, host, time.Now()); err != nil {
				return errFremdeZentrale
			}
			return nil
		},
	}}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	c, err := d.DialContext(ctx, "tcp", net.JoinHostPort(host, port))
	if err != nil {
		if errors.Is(err, errFremdeZentrale) {
			return errFremdeZentrale
		}
		return err
	}
	return c.Close()
}

// ErrFremdeZentrale: Das Zertifikat passt nicht zur CA im Token.
var errFremdeZentrale = errors.New("das Zertifikat der Zentrale passt nicht zum Token (andere Zentrale oder anderer Port)")

// FremdeZentrale: der Fehler des Verbindungstests bei falscher CA.
func FremdeZentrale(err error) bool { return errors.Is(err, errFremdeZentrale) }

// RegistrierteZentrale: Adresse der Zentrale aus agent.json im Verzeichnis
// dir, leer wenn nicht registriert.
func RegistrierteZentrale(dir string) string {
	b, err := os.ReadFile(filepath.Join(dir, fileConfig))
	if err != nil {
		return ""
	}
	var c config
	if json.Unmarshal(b, &c) != nil {
		return ""
	}
	return c.Zentrale
}

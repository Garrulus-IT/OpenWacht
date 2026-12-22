// SPDX-License-Identifier: AGPL-3.0-only

// Package wurzeln verwaltet die eigenen Wurzeln für ausgehende Verbindungen
// der Zentrale (Einstellungen › Installation, ab 1.0.18): Zertifikate aus der
// eigenen PKI, denen die Zentrale zusätzlich zu denen des Systems vertraut.
//
// Pool liefert nil, solange keine eigenen Wurzeln eingestellt sind; ein
// tls.Config mit RootCAs = nil nimmt dann wie bisher die Wurzeln des Systems.
// Gibt es keine (Container ohne Zertifikatsverzeichnis), gelten die
// eingebauten (golang.org/x/crypto/x509roots/fallback, im Programm
// eingebunden): x509.SystemCertPool liefert dann diese.
//
// Verbindungen mit eigener CA (je Mailserver, Verzeichnis, Sensor) bleiben
// davon unberührt: Dort gilt nur die hinterlegte CA.
package wurzeln

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync/atomic"
	"time"

	"github.com/garrulus-it/openwacht/internal/pki"
)

// Max: höchstens so viele eigene Wurzeln.
const Max = 20

var (
	aktuell atomic.Pointer[x509.CertPool]
	eigene  atomic.Pointer[string] // PEM der eigenen Wurzeln
)

// PEM: die eigenen Wurzeln, leer = keine.
func PEM() string {
	if p := eigene.Load(); p != nil {
		return *p
	}
	return ""
}

// Pool: Wurzeln des Systems plus eigene; nil = keine eigenen eingestellt.
func Pool() *x509.CertPool {
	return aktuell.Load()
}

// Set übernimmt eigene Wurzeln (PEM); leer = keine.
func Set(pemText string) error {
	if strings.TrimSpace(pemText) == "" {
		aktuell.Store(nil)
		eigene.Store(nil)
		return nil
	}
	pool, err := x509.SystemCertPool()
	if err != nil || pool == nil {
		pool = x509.NewCertPool()
	}
	if !pool.AppendCertsFromPEM([]byte(pemText)) {
		return errors.New("eigene Wurzeln: kein Zertifikat lesbar")
	}
	aktuell.Store(pool)
	eigene.Store(&pemText)
	return nil
}

// Parse prüft PEM-Text: nur Wurzeln (CA), gültig, höchstens Max. Rückgabe:
// bereinigter PEM-Text und Fingerabdrücke (SHA-256 wie überall in der
// Oberfläche, AA:BB:…).
func Parse(text string, now time.Time) (string, []string, error) {
	rest := []byte(strings.TrimSpace(text))
	var out strings.Builder
	var fps []string
	for len(rest) > 0 {
		var b *pem.Block
		b, rest = pem.Decode(rest)
		if b == nil {
			if strings.TrimSpace(string(rest)) != "" {
				return "", nil, errors.New("Bitte nur Zertifikate im PEM-Format (-----BEGIN CERTIFICATE-----).")
			}
			break
		}
		if b.Type != "CERTIFICATE" {
			return "", nil, errors.New("Bitte nur Zertifikate, keine Schlüssel.")
		}
		c, err := x509.ParseCertificate(b.Bytes)
		if err != nil {
			return "", nil, errors.New("Ein Zertifikat ist nicht lesbar.")
		}
		if !c.IsCA {
			return "", nil, fmt.Errorf("%q ist keine Wurzel (CA).", c.Subject.CommonName)
		}
		if now.After(c.NotAfter) {
			return "", nil, fmt.Errorf("%q ist abgelaufen.", c.Subject.CommonName)
		}
		fps = append(fps, pki.SHA256Hex(c))
		out.Write(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: c.Raw}))
		if len(fps) > Max {
			return "", nil, fmt.Errorf("Höchstens %d Wurzeln.", Max)
		}
	}
	return out.String(), fps, nil
}

// Info beschreibt eine eingestellte Wurzel für die Oberfläche.
type Info struct {
	Name          string    `json:"name"`
	Fingerabdruck string    `json:"fingerabdruck"`
	GueltigBis    time.Time `json:"gueltig_bis"`
}

// Describe liest die Wurzeln aus PEM-Text (ungültige Blöcke fallen weg).
func Describe(text string) []Info {
	var out []Info
	rest := []byte(text)
	for {
		var b *pem.Block
		b, rest = pem.Decode(rest)
		if b == nil {
			return out
		}
		c, err := x509.ParseCertificate(b.Bytes)
		if err != nil {
			continue
		}
		name := c.Subject.CommonName
		if name == "" {
			name = c.Subject.String()
		}
		out = append(out, Info{Name: name, Fingerabdruck: pki.SHA256Hex(c), GueltigBis: c.NotAfter})
	}
}

// DialTLS: Aufbau von TLS-Verbindungen für HTTP-Clients, die lange leben
// (Versand an ntfy und Webhooks, Totmannschalter). Die Wurzeln gelten bei
// jedem Verbindungsaufbau so, wie sie gerade eingestellt sind; eine Änderung
// unter Einstellungen › Installation gilt damit ohne Neustart. Geprüft
// werden Kette und Name (auch IP-Adressen) wie bei der Standardprüfung.
func DialTLS(dial func(ctx context.Context, network, addr string) (net.Conn, error)) func(ctx context.Context, network, addr string) (net.Conn, error) {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, _, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		raw, err := dial(ctx, network, addr)
		if err != nil {
			return nil, err
		}
		tc := tls.Client(raw, &tls.Config{MinVersion: tls.VersionTLS12, ServerName: host, RootCAs: Pool(),
			NextProtos: []string{"h2", "http/1.1"}})
		if err := tc.HandshakeContext(ctx); err != nil {
			raw.Close()
			return nil, err
		}
		return tc, nil
	}
}

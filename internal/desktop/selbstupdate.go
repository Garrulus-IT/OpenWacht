// SPDX-License-Identifier: AGPL-3.0-only

package desktop

// Selbst-Update der Desktop-App (1.0.16, Befund H2): Die App fragt die
// Zentrale, ob dort ein neueres Setup der Desktop-App liegt (Seite
// „Downloads“). Geladen wird es nur, wenn die Prüfsummen der Zentrale mit
// einem der eingebetteten Offline-Schlüssel signiert sind (SHA256SUMS.sig,
// dieselben Schlüssel wie bei den Agent-Updates) und die Datei zu ihrer
// Prüfsumme passt. Eine kompromittierte Zentrale kann so kein fremdes
// Programm unterschieben. Gestartet wird das Setup erst nach Rückfrage.

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/garrulus-it/openwacht/internal/update"
)

// DesktopUpdate: ein neueres Setup auf der Zentrale.
type DesktopUpdate struct {
	Version string
	Datei   string
	SHA256  string
	Groesse int64
}

// setupName: openwacht-desktop-setup_1.0.16_amd64.exe
var setupName = regexp.MustCompile(`^openwacht-desktop-setup_([0-9]+\.[0-9]+\.[0-9]+)_([a-z0-9]+)\.exe$`)

// SucheUpdate fragt die Zentrale nach einem neueren Setup für arch. nil ohne Update.
func SucheUpdate(ctx context.Context, c Client, arch, aktuell string) (*DesktopUpdate, error) {
	var liste struct {
		Systeme []struct {
			OS      string `json:"os"`
			Dateien []struct {
				Name    string `json:"name"`
				Groesse int64  `json:"groesse"`
				SHA256  string `json:"sha256"`
			} `json:"dateien"`
		} `json:"systeme"`
	}
	if err := c.Anfrage(ctx, "GET", "/api/v1/downloads", nil, &liste); err != nil {
		return nil, err
	}
	var best *DesktopUpdate
	for _, s := range liste.Systeme {
		if s.OS != "windows" {
			continue
		}
		for _, d := range s.Dateien {
			m := setupName.FindStringSubmatch(d.Name)
			if m == nil || m[2] != arch || !update.Newer(m[1], aktuell) || (best != nil && !update.Newer(m[1], best.Version)) {
				continue
			}
			best = &DesktopUpdate{Version: m[1], Datei: d.Name, SHA256: strings.ToLower(d.SHA256), Groesse: d.Groesse}
		}
	}
	return best, nil
}

// LadeUpdate lädt das Setup, prüft signierte Prüfsummen und Datei und legt es
// in ordner ab. Rückgabe: Pfad des Setups.
func LadeUpdate(ctx context.Context, c Client, u DesktopUpdate, ordner string, keys *update.Keyring) (string, error) {
	if !setupName.MatchString(u.Datei) {
		return "", errors.New("unerwarteter Dateiname")
	}
	var summen, sig, setup []byte
	if err := c.Anfrage(ctx, "GET", "/api/v1/downloads/windows/SHA256SUMS", nil, &summen); err != nil {
		return "", fmt.Errorf("Prüfsummen: %w", err)
	}
	if err := c.Anfrage(ctx, "GET", "/api/v1/downloads/windows/SHA256SUMS.sig", nil, &sig); err != nil {
		return "", fmt.Errorf("Die Prüfsummen der Zentrale sind nicht signiert (%w); das Update bitte von Hand installieren", err)
	}
	s, err := update.ParseSumsSig(sig)
	if err != nil {
		return "", err
	}
	if err := keys.VerifySums(summen, s); err != nil {
		return "", fmt.Errorf("Signatur der Prüfsummen: %w", err)
	}
	soll := ""
	sc := bufio.NewScanner(bytes.NewReader(summen))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == u.Datei {
			soll = strings.ToLower(f[0])
		}
	}
	if len(soll) != 64 {
		return "", errors.New("das Setup steht nicht in den signierten Prüfsummen")
	}
	if err := c.Anfrage(ctx, "GET", "/api/v1/downloads/windows/"+u.Datei, nil, &setup); err != nil {
		return "", err
	}
	ist := sha256.Sum256(setup)
	if hex.EncodeToString(ist[:]) != soll {
		return "", errors.New("das geladene Setup passt nicht zur signierten Prüfsumme")
	}
	if err := os.MkdirAll(ordner, 0o700); err != nil {
		return "", err
	}
	pfad := filepath.Join(ordner, u.Datei)
	if err := os.WriteFile(pfad, setup, 0o600); err != nil {
		return "", err
	}
	return pfad, nil
}

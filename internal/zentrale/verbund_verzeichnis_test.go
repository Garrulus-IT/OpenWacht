// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"maps"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/garrulus-it/openwacht/internal/verbund"
)

func verbundProbeZertifikat(t *testing.T, ca bool) string {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	v := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Probe-Wurzel"}, NotBefore: time.Now().Add(-time.Hour),
		NotAfter: time.Now().Add(time.Hour), IsCA: ca, BasicConstraintsValid: true}
	b, err := x509.CreateCertificate(rand.Reader, v, v, k.Public(), k)
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(b)
}

func TestVerbundVerzeichnisInhalt(t *testing.T) {
	gut := map[string]string{"anbindung": "ldap", "name": "Firma", "server": "ldaps://dc.firma.example", "basis": "DC=firma,DC=example",
		"konto": "CN=svc,DC=firma,DC=example", "domaenen": "firma.example, filiale.example", "verschachtelt": "ja",
		"wurzel": verbundProbeZertifikat(t, true)}
	pw := base64.StdEncoding.EncodeToString([]byte("Größe & Leer zeichen"))
	d, err := verbundDirLesen(&verbund.Secret{Value: pw, Data: gut})
	if err != nil || d.Kennwort != "Größe & Leer zeichen" || len(d.Domaenen) != 2 || !d.Verschachtelt || !strings.HasPrefix(d.CA, "-----BEGIN CERT") {
		t.Fatalf("%+v %v", d, err)
	}
	if s := verbundWurzelText(gut["wurzel"]); !strings.HasPrefix(s, "Probe-Wurzel, SHA-256 ") || len(s) < 80 {
		t.Errorf("Wurzel zum Vergleichen: %q", s)
	}
	for name, f := range map[string]func(g *verbund.Secret){
		"unbekanntes Feld":  func(g *verbund.Secret) { g.Data["rolle"] = "admin" },
		"unbekannte Art":    func(g *verbund.Secret) { g.Data["anbindung"] = "nis" },
		"ohne Kennwort":     func(g *verbund.Secret) { g.Value = "" },
		"Kennwort offen":    func(g *verbund.Secret) { g.Value = "klar!text" },
		"Kennwort mit Null": func(g *verbund.Secret) { g.Value = base64.StdEncoding.EncodeToString([]byte("a\x00b")) },
		"Wurzel kein CA":    func(g *verbund.Secret) { g.Data["wurzel"] = verbundProbeZertifikat(t, false) },
		"Wurzel Unsinn":     func(g *verbund.Secret) { g.Data["wurzel"] = "abcd" },
	} {
		g := verbund.Secret{Value: pw, Data: maps.Clone(gut)}
		f(&g)
		if d, err := verbundDirLesen(&g); err == nil {
			t.Errorf("%s angenommen: %+v", name, d)
		}
	}
}

// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"strings"
	"testing"
)

// TestManifeste: Die Setups verlangen Administratorrechte (UAC-Abfrage beim
// Start), die Desktop-App läuft ohne.
func TestManifeste(t *testing.T) {
	for _, p := range []string{"openwacht-desktop-setup", "openwacht-agent-setup"} {
		m := string(setupManifest("OpenWacht."+p, "1.0.15"))
		if !strings.Contains(m, `level="requireAdministrator"`) || strings.Contains(m, "asInvoker") {
			t.Errorf("%s: Manifest ohne requireAdministrator", p)
		}
		if !strings.Contains(m, "PerMonitorV2") || !strings.Contains(m, "Common-Controls") {
			t.Errorf("%s: DPI oder Common Controls fehlen", p)
		}
	}
	d := string(desktopManifest("1.0.15"))
	if !strings.Contains(d, `level="asInvoker"`) || strings.Contains(d, "requireAdministrator") {
		t.Error("Desktop-App muss asInvoker bleiben")
	}
}

func TestSetupRessourcen(t *testing.T) {
	if err := os.Chdir("../.."); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir("tools/build")
	nutz := []byte("MZ nutzlast")
	res, err := setupRessourcen("openwacht-desktop-setup", "1.0.15", "amd64", "abc", nutz)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(nutz)
	var hatNutz, hatSumme, hatManifest, hatVersion bool
	for _, r := range res {
		switch {
		case r.typ == rtRCData && r.id == resNutzlast:
			hatNutz = bytes.Equal(r.data, nutz)
		case r.typ == rtRCData && r.id == resPruefsumme:
			hatSumme = bytes.Equal(r.data, sum[:])
		case r.typ == rtManifest:
			hatManifest = bytes.Contains(r.data, []byte("requireAdministrator"))
		case r.typ == rtVersion:
			hatVersion = bytes.Contains(r.data, utf16z("OpenWacht Desktop Setup"))
		}
	}
	if !hatNutz || !hatSumme || !hatManifest || !hatVersion {
		t.Errorf("Nutzlast %v, Prüfsumme %v, Manifest %v, Beschreibung %v", hatNutz, hatSumme, hatManifest, hatVersion)
	}
	if _, err := resourceSyso("amd64", res); err != nil {
		t.Fatal(err)
	}
	if setupDateiname("openwacht-agent-setup", "1.0.15", "arm64") != "openwacht-agent-setup_1.0.15_arm64.exe" {
		t.Error("Dateiname")
	}
}

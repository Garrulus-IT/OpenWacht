// SPDX-License-Identifier: AGPL-3.0-only

package main

// Setup-Programme für Windows (openwacht-desktop-setup, openwacht-agent-setup):
// ein Programm mit eigenem Fenster, das die Nutzlast (Desktop-App bzw. MSI
// des Agents) als Ressource RCDATA 1 und deren SHA-256 als RCDATA 2 in
// derselben .syso trägt wie Manifest, Programmbeschreibung und Symbol. Im
// Paketordner entsteht keine weitere Datei; die .syso wird nach dem Bau
// wieder gelöscht.

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

const (
	rtRCData      = 10
	resNutzlast   = 1
	resPruefsumme = 2
	resExeSumme   = 3 // nur Agent-Setup: SHA-256 der openwacht-agent.exe im MSI
)

// setupDateiname: openwacht-desktop-setup_1.0.15_amd64.exe
func setupDateiname(prog, ver, arch string) string {
	return fmt.Sprintf("%s_%s_%s.exe", prog, ver, arch)
}

// setupBeschreibung: Dateibeschreibung (steht in der UAC-Abfrage),
// sprachneutral.
func setupBeschreibung(prog string) string {
	switch prog {
	case "openwacht-desktop-setup":
		return "OpenWacht Desktop Setup"
	case "openwacht-agent-setup":
		return "OpenWacht Agent Setup"
	}
	return "OpenWacht Setup"
}

// setupManifest: wie die Desktop-App (Common Controls 6, PerMonitorV2),
// aber mit requireAdministrator: Windows fragt beim Start per UAC nach
// Administratorrechten und zeigt den Herausgeber aus der Signatur.
func setupManifest(name, ver string) []byte {
	ms, ls := versionWords(ver)
	v := fmt.Sprintf("%d.%d.%d.%d", ms>>16, ms&0xffff, ls>>16, ls&0xffff)
	return []byte(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
  <assemblyIdentity type="win32" name="` + name + `" version="` + v + `" processorArchitecture="*"/>
  <description>` + name + `</description>
  <dependency>
    <dependentAssembly>
      <assemblyIdentity type="win32" name="Microsoft.Windows.Common-Controls" version="6.0.0.0" processorArchitecture="*" publicKeyToken="6595b64144ccf1df" language="*"/>
    </dependentAssembly>
  </dependency>
  <application xmlns="urn:schemas-microsoft-com:asm.v3">
    <windowsSettings>
      <dpiAware xmlns="http://schemas.microsoft.com/SMI/2005/WindowsSettings">true/pm</dpiAware>
      <dpiAwareness xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">PerMonitorV2</dpiAwareness>
    </windowsSettings>
  </application>
  <compatibility xmlns="urn:schemas-microsoft-com:compatibility.v1">
    <application>
      <supportedOS Id="{8e0f7a12-bfb3-4fe8-b9a5-48fd50a15a9a}"/>
    </application>
  </compatibility>
  <trustInfo xmlns="urn:schemas-microsoft-com:asm.v3">
    <security>
      <requestedPrivileges>
        <requestedExecutionLevel level="requireAdministrator" uiAccess="false"/>
      </requestedPrivileges>
    </security>
  </trustInfo>
</assembly>
`)
}

// setupIcons: Programmsymbol der Setups (internal/setup/bilder, aus dem
// Generator der Familie).
func setupIcons() ([][]byte, error) {
	var out [][]byte
	for _, n := range []int{16, 20, 24, 32, 40, 48, 64, 256} {
		b, err := os.ReadFile(filepath.Join("internal", "setup", "bilder", fmt.Sprintf("setup-symbol-%d.png", n)))
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, nil
}

// setupRessourcen: alle Ressourcen eines Setups.
func setupRessourcen(prog, ver, arch, commit string, nutzlast []byte, zusatz ...winResource) ([]winResource, error) {
	icons, err := setupIcons()
	if err != nil {
		return nil, err
	}
	ic, err := iconResources(icons)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(nutzlast)
	res := []winResource{
		{rtVersion, 1, langDeutsch, versionInfo(verInfo{Description: setupBeschreibung(prog),
			OriginalName: setupDateiname(prog, ver, arch), Version: ver, Commit: commit})},
		{rtManifest, 1, 0, setupManifest("OpenWacht."+prog, ver)},
		{rtRCData, resNutzlast, 0, nutzlast},
		{rtRCData, resPruefsumme, 0, sum[:]},
	}
	res = append(res, zusatz...)
	return append(res, ic...), nil
}

// buildSetup baut ein Setup-Programm mit der Nutzlast aus der Datei
// nutzlast. Beim Agent-Setup kommt die Prüfsumme der exe im MSI dazu
// (agentExe), damit das Setup die installierte Datei prüfen kann, bevor es
// sie ausführt.
func buildSetup(out, pkg, prog string, t target, ver, commit, nutzlast, agentExe string) (string, error) {
	daten, err := os.ReadFile(nutzlast)
	if err != nil {
		return "", err
	}
	var zusatz []winResource
	if agentExe != "" {
		b, err := os.ReadFile(agentExe)
		if err != nil {
			return "", err
		}
		s := sha256.Sum256(b)
		zusatz = append(zusatz, winResource{rtRCData, resExeSumme, 0, s[:]})
	}
	res, err := setupRessourcen(prog, ver, t.arch, commit, daten, zusatz...)
	if err != nil {
		return "", err
	}
	b, err := resourceSyso(t.arch, res)
	if err != nil {
		return "", err
	}
	syso := filepath.Join("cmd", pkg, "zz_setup_windows_"+t.arch+".syso")
	if err := os.WriteFile(syso, b, 0o644); err != nil {
		return "", err
	}
	defer os.Remove(syso)
	name := setupDateiname(prog, ver, t.arch)
	cmd := exec.Command("go", "build", "-trimpath", "-buildvcs=false",
		"-ldflags", "-H windowsgui "+ldflags(ver, commit),
		"-o", filepath.Join(out, name), "./cmd/"+pkg)
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS=windows", "GOARCH="+t.arch)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	fmt.Printf("baue %-40s (%s)\n", name, t)
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s für %s: %w", prog, t, err)
	}
	return name, nil
}

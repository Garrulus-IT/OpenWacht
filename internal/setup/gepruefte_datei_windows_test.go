// SPDX-License-Identifier: AGPL-3.0-only

package setup

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

// Der Windows Installer öffnet das Paket nur lesend und verbietet dabei
// anderen das Schreiben. Das muss gehen, solange das Setup die geprüfte
// Datei offen hält; ändern oder löschen darf sie in der Zeit niemand.
func TestGepruefteDateiLesbarFuerWindowsInstaller(t *testing.T) {
	daten := []byte("Paket für den Test der Dateisperren")
	pfad := filepath.Join(t.TempDir(), "paket.msi")
	gd, err := SchreibenUndPruefen(pfad, daten, sha256.Sum256(daten))
	if err != nil {
		t.Fatal(err)
	}
	defer gd.Schliessen(true)

	p, _ := windows.UTF16PtrFromString(pfad)
	oeffnen := func(zugriff, freigabe uint32) error {
		h, err := windows.CreateFile(p, zugriff, freigabe, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
		if err == nil {
			windows.CloseHandle(h)
		}
		return err
	}
	if err := oeffnen(windows.GENERIC_READ, windows.FILE_SHARE_READ); err != nil {
		t.Fatalf("lesend mit Schreibsperre öffnen (wie der Windows Installer): %v", err)
	}
	if err := oeffnen(windows.GENERIC_WRITE, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE); err == nil {
		t.Fatal("die geprüfte Datei ließ sich zum Schreiben öffnen")
	}
	if err := os.Remove(pfad); err == nil {
		t.Fatal("die geprüfte Datei ließ sich löschen")
	}
}

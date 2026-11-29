// SPDX-License-Identifier: AGPL-3.0-only

//go:build windows

package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Rechte des Datenordners unter Windows: Hauptschlüssel, zentrale.env (mit
// den Passwörtern der Datenbank) und Protokoll dürfen nur SYSTEM und die
// Administratoren lesen. Ordner unter ProgramData erben sonst Lesen für alle
// Benutzer des Servers. Eigentümer sind die Administratoren, die Rechteliste
// ist geschützt (erbt nichts), alles darin erbt nur noch von ihr.
const datenSDDL = "O:BAD:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)"

func datenOrdnerSchuetzen(daten string) error {
	sd, err := windows.SecurityDescriptorFromString(datenSDDL)
	if err != nil {
		return err
	}
	fi, err := os.Lstat(daten)
	if errors.Is(err, fs.ErrNotExist) {
		if err := os.MkdirAll(filepath.Dir(daten), 0o755); err != nil {
			return err
		}
		p, err := windows.UTF16PtrFromString(daten)
		if err != nil {
			return err
		}
		sa := windows.SecurityAttributes{SecurityDescriptor: sd}
		sa.Length = uint32(unsafe.Sizeof(sa))
		if err := windows.CreateDirectory(p, &sa); err != nil {
			return fmt.Errorf("Datenordner %s anlegen: %w", daten, err)
		}
		return nil
	}
	if err != nil {
		return err
	}
	if !fi.IsDir() || fi.Mode()&fs.ModeSymlink != 0 || fi.Mode()&fs.ModeIrregular != 0 {
		return fmt.Errorf("%s ist kein normaler Ordner (Verknüpfung oder Datei); bitte prüfen", daten)
	}
	owner, _, err := sd.Owner()
	if err != nil {
		return err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	if err := windows.SetNamedSecurityInfo(daten, windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		owner, nil, dacl, nil); err != nil {
		return fmt.Errorf("Rechte für %s setzen: %w", daten, err)
	}
	// Alles darin: eigene Einträge entfernen, nur noch vom Ordner erben.
	leer, err := windows.ACLFromEntries(nil, nil)
	if err != nil {
		return err
	}
	return filepath.WalkDir(daten, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == daten {
			return nil
		}
		if d.Type()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
			return fmt.Errorf("unerwarteter Eintrag %s im Datenordner (Verknüpfung); bitte prüfen", p)
		}
		if err := windows.SetNamedSecurityInfo(p, windows.SE_FILE_OBJECT,
			windows.DACL_SECURITY_INFORMATION|windows.UNPROTECTED_DACL_SECURITY_INFORMATION,
			nil, nil, leer, nil); err != nil {
			return fmt.Errorf("Rechte für %s setzen: %w", p, err)
		}
		return nil
	})
}

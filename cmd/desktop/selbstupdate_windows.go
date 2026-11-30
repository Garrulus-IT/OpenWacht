// SPDX-License-Identifier: AGPL-3.0-only

package main

// Selbst-Update der Desktop-App (1.0.16): Nach der Anmeldung schaut die App
// still nach einem neueren Setup auf der Zentrale und meldet es im
// Infobereich; „Nach Update suchen …“ im Menü lädt es nach Rückfrage, prüft
// signierte Prüfsummen und Datei (internal/desktop/selbstupdate.go), startet
// das Setup und beendet sich.

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"github.com/garrulus-it/openwacht/internal/desktop"
	"github.com/garrulus-it/openwacht/internal/update"
	"github.com/garrulus-it/openwacht/internal/version"
)

func (a *app) updateSuchen(still bool) {
	var u *desktop.DesktopUpdate
	a.imHintergrund(func(ctx context.Context, c desktop.Client) error {
		var err error
		u, err = desktop.SucheUpdate(ctx, c, runtime.GOARCH, version.Version)
		return err
	}, func(err error) {
		switch {
		case err != nil && still:
			return
		case err != nil:
			meldung("OpenWacht Desktop", "Update nicht geprüft: "+fehlerText(err), true)
		case u == nil && !still:
			meldung("OpenWacht Desktop", "Die Desktop-App ist aktuell ("+version.Version+").", false)
		case u == nil:
		case still:
			a.blase("Update für OpenWacht Desktop", "Version "+u.Version+" liegt auf der Zentrale. Rechtsklick auf das Symbol → „Nach Update suchen …“.", niifInfo)
		default:
			a.updateInstallieren(*u)
		}
	})
}

func (a *app) updateInstallieren(u desktop.DesktopUpdate) {
	var owner syscall.Handle
	if a.f != nil && a.fensterOffen.Load() {
		owner = a.f.hwnd
	}
	if !bestaetigenDialog(owner, "Update auf "+u.Version+"?", "Die App lädt das Setup der Version "+u.Version+
		" von der Zentrale, prüft die Signatur der Prüfsummen und die Datei, startet das Setup und beendet sich.", "Installieren") {
		return
	}
	keys, err := update.Keys()
	if err != nil || !keys.Usable() {
		meldung("OpenWacht Desktop", "Diese Version kennt keinen Update-Schlüssel; das Update bitte von Hand installieren.", true)
		return
	}
	var pfad string
	a.imHintergrund(func(ctx context.Context, c desktop.Client) error {
		var err error
		pfad, err = desktop.LadeUpdate(ctx, c, u, filepath.Join(os.TempDir(), "OpenWacht-Update"), keys)
		return err
	}, func(err error) {
		if err != nil {
			meldung("OpenWacht Desktop", "Update nicht geladen: "+fehlerText(err), true)
			return
		}
		pShellExecuteW.Call(0, uintptr(unsafe.Pointer(utf16("open"))), uintptr(unsafe.Pointer(utf16(pfad))), 0, 0, swShowNormal)
		n := a.nid()
		pShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&n)))
		pPostQuitMessage.Call(0)
	})
}

// dateiZeigen (1.0.16, Befund H5): Eine CSV-Datei öffnet die App nicht mit
// dem Standardprogramm (Excel würde Formeln darin ausführen), sondern zeigt
// sie im Explorer markiert; andere Dateien (PDF) öffnet sie.
func dateiZeigen(pfad string) {
	if strings.EqualFold(filepath.Ext(pfad), ".csv") {
		pShellExecuteW.Call(0, uintptr(unsafe.Pointer(utf16("open"))), uintptr(unsafe.Pointer(utf16("explorer.exe"))),
			uintptr(unsafe.Pointer(utf16(`/select,"`+pfad+`"`))), 0, swShowNormal)
		return
	}
	pShellExecuteW.Call(0, uintptr(unsafe.Pointer(utf16("open"))), uintptr(unsafe.Pointer(utf16(pfad))), 0, 0, swShowNormal)
}

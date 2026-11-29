// SPDX-License-Identifier: AGPL-3.0-only

package main

// Kurznamen für die Bausteine aus internal/winui, die die App mit den
// Setup-Programmen teilt. So bleibt der Code der Seiten unverändert.

import (
	"github.com/garrulus-it/openwacht/internal/desktop"
	"github.com/garrulus-it/openwacht/internal/winui"
)

type (
	bmp       = winui.Bmp
	schriften = winui.Schriften
)

// rect, size und point bleiben eigene Typen der App (gleicher Aufbau wie in
// winui): Die Seiten schreiben sie ohne Feldnamen, das ginge mit einem Typ
// aus einem anderen Paket nicht durch go vet.
type (
	rect  struct{ Left, Top, Right, Bottom int32 }
	size  struct{ Cx, Cy int32 }
	point struct{ X, Y int32 }
)

type paintStruct struct {
	Hdc      uintptr
	Erase    int32
	Rc       rect
	Restore  int32
	IncUpd   int32
	Reserved [32]byte
}

func fuellen(hdc uintptr, r rect, c desktop.RGB) { winui.Fuellen(hdc, winui.Rect(r), c) }

func rund(hdc uintptr, r rect, rad int32, fill, rand desktop.RGB, mitFuellung, mitRand, gestrichelt bool) {
	winui.Rund(hdc, winui.Rect(r), rad, fill, rand, mitFuellung, mitRand, gestrichelt)
}

func schreiben(hdc uintptr, s string, r rect, font uintptr, c desktop.RGB, flags uintptr) {
	winui.Schreiben(hdc, s, winui.Rect(r), font, c, flags)
}

func haken(hdc uintptr, k rect, c desktop.RGB, w int32) { winui.Haken(hdc, winui.Rect(k), c, w) }

func malen(hwnd uintptr, fn func(hdc uintptr, r rect)) {
	winui.Malen(hwnd, func(hdc uintptr, r winui.Rect) { fn(hdc, rect(r)) })
}

const (
	dtCenter    = winui.DtCenter
	dtRight     = winui.DtRight
	dtWordBreak = winui.DtWordBreak
	dtCalcRect  = winui.DtCalcRect
)

var (
	th = winui.Th

	utf16    = winui.UTF16
	bisNull  = winui.BisNull
	setUTF16 = winui.SetUTF16
	cref     = winui.Cref
	dpiVon   = winui.DpiVon
	mischen  = winui.Mischen

	themaLesen     = winui.ThemaLesen
	themaSetzen    = winui.ThemaSetzen
	pinsel         = winui.Pinsel
	titelleiste    = winui.Titelleiste
	steuerThema    = winui.SteuerThema
	schriftenLaden = winui.SchriftenLaden
	neueSchrift    = winui.NeueSchrift

	bitmapAus     = winui.BitmapAus
	bitmapAusPNG  = winui.BitmapAusPNG
	alpha         = winui.Alpha
	form          = winui.Form
	formenLeeren  = winui.FormenLeeren
	waagrecht     = winui.Waagrecht
	senkrecht     = winui.Senkrecht
	breite        = winui.Breite
	hoehe         = winui.Hoehe
	mausVerlassen = winui.MausVerlassen
	appIcon       = winui.AppIcon
	platzhalter   = winui.Platzhalter
	chevron       = winui.Chevron
)

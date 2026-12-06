// SPDX-License-Identifier: AGPL-3.0-only

package main

// Zeichnen nach dem Corporate Design: Die Bausteine (Farben, Schriften,
// Flächen, Text, Bitmaps, Zustandsformen) kommen aus internal/winui; hier
// stehen nur die Teile, die allein die App braucht.

import "github.com/garrulus-it/openwacht/internal/desktop"

var (
	pCreatePen              = gdi32.NewProc("CreatePen")
	pMoveToEx               = gdi32.NewProc("MoveToEx")
	pLineTo                 = gdi32.NewProc("LineTo")
	pSetTextCharacterExtra  = gdi32.NewProc("SetTextCharacterExtra")
	pSetTimer               = user32.NewProc("SetTimer")
	pSaveDC                 = gdi32.NewProc("SaveDC")
	pRestoreDC              = gdi32.NewProc("RestoreDC")
	pIntersectClipRect      = gdi32.NewProc("IntersectClipRect")
	pGetSystemMetricsForDpi = user32.NewProc("GetSystemMetricsForDpi")
)

const (
	psSolid      = 0
	lrShared     = 0x8000
	wmMouseLeave = 0x02A3
)

// --- Piktogramme der Seitenleiste --------------------------------------------

type piktoSchluessel struct {
	name string
	c    desktop.RGB
	n    int32
}

var piktoCache = map[piktoSchluessel]bmp{}

// piktogramm zeichnet ein Piktogramm der Weboberfläche n×n bei (x, y).
func piktogramm(hdc uintptr, name string, c desktop.RGB, x, y, n int32) {
	k := piktoSchluessel{name, c, n}
	b, ok := piktoCache[k]
	if !ok {
		b = bitmapAus(desktop.PiktogrammBild(name, c, int(n)))
		piktoCache[k] = b
	}
	alpha(hdc, b, x, y)
}

func piktogrammeLeeren() {
	for k, b := range piktoCache {
		pDeleteObject.Call(b.H)
		delete(piktoCache, k)
	}
}

// SPDX-License-Identifier: AGPL-3.0-only

// Package winui enthält die Bausteine der Windows-Oberfläche, die sich die
// Desktop-App und die beiden Setup-Programme teilen: Fenster, Schrift, Farben
// aus den Tokens (desktop.Hell/Dunkel), hell und dunkel, Skalierung (DPI),
// Knöpfe, Kästchen, Felder und Fokus. Gezeichnet wird mit GDI über syscall,
// ohne weitere Abhängigkeit.
//
// DLLs lädt das Paket nur aus dem Systemordner (windows.NewLazySystemDLL),
// nie über den Suchpfad: Sonst lüde Windows eine gleichnamige Datei, die
// neben dem Programm liegt (z. B. im Ordner Downloads), zuerst. Einzige
// Ausnahme ist comctl32, das Windows über das Manifest auflöst.
package winui

import "github.com/garrulus-it/openwacht/internal/desktop"

// S rechnet geräteunabhängige Pixel (96 dpi) in Pixel bei dpi um.
func S(px, dpi int32) int32 { return px * dpi / 96 }

// Mischen: a zu p Prozent über b (für abgeschaltete Knöpfe).
func Mischen(a, b desktop.RGB, p int) desktop.RGB {
	m := func(sh uint) desktop.RGB {
		x := int(a>>sh&0xff)*p/100 + int(b>>sh&0xff)*(100-p)/100
		return desktop.RGB(x) << sh
	}
	return m(16) | m(8) | m(0)
}

// Cref: Farbe als COLORREF (0x00BBGGRR).
func Cref(c desktop.RGB) uintptr {
	return uintptr((c>>16)&0xff | (c & 0xff00) | (c&0xff)<<16)
}

// Rect entspricht RECT.
type Rect struct{ Left, Top, Right, Bottom int32 }

// Size entspricht SIZE.
type Size struct{ Cx, Cy int32 }

// Point entspricht POINT.
type Point struct{ X, Y int32 }

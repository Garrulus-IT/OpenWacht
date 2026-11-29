// SPDX-License-Identifier: AGPL-3.0-only

package winui

import (
	"syscall"
	"unsafe"

	"github.com/garrulus-it/openwacht/internal/desktop"
)

// Thema: aktuelle Farben (hell oder dunkel nach Windows-Einstellung).
type Thema struct {
	F      desktop.Farben
	Dunkel bool
	pinsel map[desktop.RGB]uintptr
}

// Th ist das Thema des Prozesses (nur im Oberflächen-Thread benutzt).
var Th = &Thema{F: desktop.Hell, pinsel: map[desktop.RGB]uintptr{}}

// ThemaLesen: „Apps im dunklen Modus“ aus HKCU\…\Themes\Personalize.
func ThemaLesen() bool {
	var v, n uint32 = 1, 4
	r, _, _ := pRegGetValueW.Call(hkeyCurrentUser,
		uintptr(unsafe.Pointer(UTF16(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`))),
		uintptr(unsafe.Pointer(UTF16("AppsUseLightTheme"))), rrfRtDword, 0, uintptr(unsafe.Pointer(&v)), uintptr(unsafe.Pointer(&n)))
	return r == 0 && v == 0
}

// ThemaSetzen wählt die Farben; die Pinsel der alten Farben werden frei.
func ThemaSetzen(dunkel bool) {
	for _, b := range Th.pinsel {
		pDeleteObject.Call(b)
	}
	Th.pinsel = map[desktop.RGB]uintptr{}
	Th.Dunkel = dunkel
	Th.F = desktop.Hell
	if dunkel {
		Th.F = desktop.Dunkel
	}
	DunkleMenues(dunkel)
}

// Pinsel liefert einen Pinsel der Farbe c (bleibt bis zum Themawechsel).
func Pinsel(c desktop.RGB) uintptr {
	if b, ok := Th.pinsel[c]; ok {
		return b
	}
	b, _, _ := pCreateSolidBrush.Call(Cref(c))
	Th.pinsel[c] = b
	return b
}

// DunkleMenues: Kontextmenüs und Bildlaufleisten dunkel (uxtheme, Ordinal
// 135 SetPreferredAppMode und 136 FlushMenuThemes, seit Windows 10 1903).
// Ohne diese Funktionen bleiben sie hell.
func DunkleMenues(dunkel bool) {
	if uxtheme.Load() != nil {
		return
	}
	h := uxtheme.Handle()
	setze, _, _ := pGetProcAddress.Call(h, 135)
	flush, _, _ := pGetProcAddress.Call(h, 136)
	if setze == 0 || flush == 0 {
		return
	}
	modus := uintptr(3) // ForceLight
	if dunkel {
		modus = 2 // ForceDark
	}
	syscall.SyscallN(setze, modus)
	syscall.SyscallN(flush)
}

// Titelleiste: dunkle Titelleiste im dunklen Modus (Windows 10 2004+).
func Titelleiste(hwnd syscall.Handle) {
	if pDwmSetWindowAttribute.Find() != nil {
		return
	}
	v := uint32(0)
	if Th.Dunkel {
		v = 1
	}
	pDwmSetWindowAttribute.Call(uintptr(hwnd), dwmwaDarkMode, uintptr(unsafe.Pointer(&v)), 4)
}

// SteuerThema: Bildlaufleisten und Auswahl der Steuerelemente passend.
func SteuerThema(h syscall.Handle) {
	if pSetWindowTheme.Find() != nil {
		return
	}
	name := "Explorer"
	if Th.Dunkel {
		name = "DarkMode_Explorer"
	}
	pSetWindowTheme.Call(uintptr(h), uintptr(unsafe.Pointer(UTF16(name))), 0)
}

// DpiVon: Skalierung des Fensters h (0 = System), sonst 96.
func DpiVon(h syscall.Handle) int32 {
	if h == 0 && pGetDpiForSystem.Find() == nil {
		if d, _, _ := pGetDpiForSystem.Call(); d != 0 {
			return int32(d)
		}
	}
	if pGetDpiForWindow.Find() == nil {
		if d, _, _ := pGetDpiForWindow.Call(uintptr(h)); d != 0 {
			return int32(d)
		}
	}
	return 96
}

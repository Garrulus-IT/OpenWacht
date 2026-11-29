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

// HochkontrastAn: Windows läuft mit einem Kontrastdesign.
func HochkontrastAn() bool {
	hc := struct {
		Size, Flags uint32
		Schema      uintptr
	}{}
	hc.Size = uint32(unsafe.Sizeof(hc))
	r, _, _ := pSystemParametersInfoW.Call(0x0042 /* SPI_GETHIGHCONTRAST */, uintptr(hc.Size), uintptr(unsafe.Pointer(&hc)), 0)
	return r != 0 && hc.Flags&1 != 0 // HCF_HIGHCONTRASTON
}

// KontrastSetzen: Farben aus dem Kontrastdesign von Windows (Systemfarben)
// statt der Tokens. Zustände behalten ihre Form, die Farbe ist dort Text.
func KontrastSetzen() {
	sys := func(i uintptr) desktop.RGB {
		c, _, _ := pGetSysColor.Call(i)
		return desktop.RGB((c&0xff)<<16 | (c & 0xff00) | (c>>16)&0xff)
	}
	fenster, text, hl, hlText, grau, knopf := sys(5), sys(8), sys(13), sys(14), sys(17), sys(15)
	ThemaSetzen(false)
	Th.F = desktop.Farben{
		Marke: hl, MarkeTief: hl, MarkeHauch: fenster, AufMarke: hlText,
		Nacht: fenster, NachtTinte: text, NachtLeise: text,
		Grund: fenster, Flaeche: fenster, Zart: knopf, Tinte: text, Leise: grau, Linie: text, LinieZart: grau,
		OK: text, OKHauch: fenster, TextOK: text, Warn: text, WarnHauch: fenster, TextWarn: text, AufWarn: fenster,
		Krit: text, KritHauch: fenster, TextKrit: text, AufKrit: fenster,
		Unbek: grau, UnbekHauch: fenster, Wartung: text, WartHauch: fenster, TextWartung: text, AufWartung: fenster,
	}
}

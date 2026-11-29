// SPDX-License-Identifier: AGPL-3.0-only

package setup

// Fenster des Assistenten: festes Fenster 600 × 400 (geräteunabhängig), oben
// ein Kopf (56) oder links ein Seitenbild (164 × 352), unten die Fußleiste
// (48) mit Zurück, Weiter und Abbrechen. Inhalt im Raster 4/8/16/24, Farben
// und Schrift aus internal/winui (hell, dunkel, Kontrastdesign). Bedienung
// vollständig per Tastatur: Tab, Alt-Kürzel, Enter (Weiter), Esc (Abbrechen).

import (
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/garrulus-it/openwacht/internal/desktop"
	"github.com/garrulus-it/openwacht/internal/winui"
)

// Maße in geräteunabhängigen Pixeln.
const (
	FensterBreite = 600
	FensterHoehe  = 400
	kopfHoehe     = 56
	fussHoehe     = 48
	rand24        = 24
)

var (
	pRegisterClassExW         = user32.NewProc("RegisterClassExW")
	pCreateWindowExW          = user32.NewProc("CreateWindowExW")
	pDefWindowProcW           = user32.NewProc("DefWindowProcW")
	pGetMessageW              = user32.NewProc("GetMessageW")
	pTranslateMessage         = user32.NewProc("TranslateMessage")
	pDispatchMessageW         = user32.NewProc("DispatchMessageW")
	pIsDialogMessageW         = user32.NewProc("IsDialogMessageW")
	pPostMessageW             = user32.NewProc("PostMessageW")
	pPostQuitMessage          = user32.NewProc("PostQuitMessage")
	pSendMessageW             = user32.NewProc("SendMessageW")
	pDestroyWindow            = user32.NewProc("DestroyWindow")
	pShowWindow               = user32.NewProc("ShowWindow")
	pSetWindowPos             = user32.NewProc("SetWindowPos")
	pMoveWindow               = user32.NewProc("MoveWindow")
	pInvalidateRect           = user32.NewProc("InvalidateRect")
	pSetFocus                 = user32.NewProc("SetFocus")
	pGetFocus                 = user32.NewProc("GetFocus")
	pSetWindowTextW           = user32.NewProc("SetWindowTextW")
	pGetWindowTextW           = user32.NewProc("GetWindowTextW")
	pGetWindowTextLengthW     = user32.NewProc("GetWindowTextLengthW")
	pEnableWindow             = user32.NewProc("EnableWindow")
	pGetModuleHandleW         = kernel32.NewProc("GetModuleHandleW")
	pLoadCursorW              = user32.NewProc("LoadCursorW")
	pLoadImageW               = user32.NewProc("LoadImageW")
	pAdjustWindowRectExForDpi = user32.NewProc("AdjustWindowRectExForDpi")
	pMonitorFromPoint         = user32.NewProc("MonitorFromPoint")
	pGetMonitorInfoW          = user32.NewProc("GetMonitorInfoW")
	pGetCursorPos             = user32.NewProc("GetCursorPos")
	pGetKeyState              = user32.NewProc("GetKeyState")
	pSetForegroundWindow      = user32.NewProc("SetForegroundWindow")
	pGetDC                    = user32.NewProc("GetDC")
	pReleaseDC                = user32.NewProc("ReleaseDC")
	pSetBkColor               = windows.NewLazySystemDLL("gdi32.dll").NewProc("SetBkColor")
	pSetTextColor             = windows.NewLazySystemDLL("gdi32.dll").NewProc("SetTextColor")
)

const (
	wsOverlapped     = 0x00000000
	wsCaption        = 0x00C00000
	wsSysMenu        = 0x00080000
	wsMinimizeBox    = 0x00020000
	wsChild          = 0x40000000
	wsVisible        = 0x10000000
	wsTabStop        = 0x00010000
	wsGroup          = 0x00020000
	wsVScroll        = 0x00200000
	wsClipChildren   = 0x02000000
	wsExCtrlParent   = 0x00010000
	esAutoHScroll    = 0x0080
	esPassword       = 0x0020
	esMultiline      = 0x0004
	esReadOnly       = 0x0800
	esAutoVScroll    = 0x0040
	bsOwnerDraw      = 0x000B
	wmCreate         = 0x0001
	wmDestroy        = 0x0002
	wmSetFocusMsg    = 0x0007
	wmPaint          = 0x000F
	wmClose          = 0x0010
	wmEraseBkgnd     = 0x0014
	wmSetFont        = 0x0030
	wmDrawItem       = 0x002B
	wmCommand        = 0x0111
	wmSysCommand     = 0x0112
	wmSysChar        = 0x0106
	wmCtlColorEdit   = 0x0133
	wmCtlColorStatic = 0x0138
	wmSettingChange  = 0x001A
	wmDpiChanged     = 0x02E0
	wmThemeChanged   = 0x031A
	wmApp            = 0x8000
	wmAufgabe        = wmApp + 1
	enSetFocus       = 0x0100
	enKillFocus      = 0x0200
	enChange         = 0x0300
	bnClicked        = 0
	bnSetFocus       = 6
	bnKillFocus      = 7
	idOK             = 1
	idCancel         = 2
	odsSelected      = 0x0001
	odsDisabled      = 0x0004
	odsFocus         = 0x0010
	swShow           = 5
	swpNoZOrder      = 0x0004
	swpNoActivate    = 0x0010
	emSetSel         = 0x00B1
	emReplaceSel     = 0x00C2
	emSetLimitText   = 0x00C5
	wmGetTextLength  = 0x000E
	scClose          = 0xF060
	vkMenu           = 0x12
	idcArrow         = 32512
	bsPushButton     = 0x0000
	csHRedraw        = 0x0002
	csVRedraw        = 0x0001
	firstID          = 100
)

// Art eines Elements der Seite.
type Art int

const (
	ArtText        Art = iota // Fließtext, umbrochen
	ArtTitel                  // großer Titel (Seiten mit Seitenbild)
	ArtFeld                   // Beschriftung und Eingabefeld
	ArtKasten                 // Kästchen (ja/nein)
	ArtOption                 // Optionsknopf mit leiser Unterzeile
	ArtKnopf                  // Knopf in der Seite, Ergebnis daneben
	ArtHinweis                // Fläche in --marke-hauch mit Rand links
	ArtFehler                 // Fläche in --krit-hauch
	ArtOK                     // Fläche in --ok-hauch
	ArtProtokoll              // mehrzeiliges Feld zum Lesen und Kopieren
	ArtFortschritt            // Balken mit Zeile darunter
	ArtTabelle                // Zeilen Schlüssel – Wert
	ArtSchritte               // Liste mit Zustandsform je Zeile
)

// Zustand einer Zeile in ArtSchritte oder des Ergebnisses eines Knopfs.
type Zustand int

const (
	Offen Zustand = iota
	Laeuft
	Erledigt
	Fehlgeschlagen
)

// Schritt: eine Zeile in ArtSchritte.
type Schritt struct {
	Text    string
	Zustand Zustand
}

// Element: ein Baustein der Seite. Welche Felder zählen, hängt von Art ab.
type Element struct {
	Art          Art
	Text         string // Text, Beschriftung, Titel (mit „&“ für Alt-Kürzel)
	Fett         string // fette erste Zeile (Hinweis, Fehler, OK)
	Unter        string // Unterzeile (Option), Ergebnis (Knopf), Zeile unter dem Balken
	Wert         string // Inhalt des Felds bzw. Protokolls
	Platzhalter  string
	An           bool // Kasten, Option
	Aus          bool // abgeschaltet
	Geheim       bool // Feld mit verdeckter Eingabe
	Mono         bool // JetBrains Mono (Werte, Pfade)
	Leise        bool // Text in --leise
	Klein        bool // Text 12 statt 13
	Einzug       bool // um 24 eingerückt
	Versteckt    bool // nimmt keinen Platz ein (z. B. Fehler, solange keiner da ist)
	Breite       int  // Feld: Breite (0 = ganze Zeile)
	Hoehe        int  // Protokoll: Höhe
	MaxLaenge    int  // Feld: höchstens so viele Zeichen
	Gruppe       int  // Optionsknöpfe derselben Gruppe schließen sich aus
	Anteil       float64
	Zeilen       [][2]string
	Schritte     []Schritt
	Ergebnis     Zustand // Knopf: Zustand des Ergebnisses
	BeiKlick     func()
	BeiAenderung func()

	hwnd      syscall.Handle
	id        int
	y, h      int32 // Lage in Pixeln
	rahmen    winui.Rect
	ausVorher bool
}

// Seite des Assistenten.
type Seite struct {
	Titel, Untertitel, Schritt string
	Seitenbild                 bool // links das Seitenbild statt des Kopfs
	Elemente                   []*Element
	Zurueck, Weiter, Abbrechen string // Knopftexte, leer = kein Knopf
	WeiterGefahr               bool
	BeiZurueck, BeiWeiter      func()
	BeiAbbrechen               func()
	Fokus                      *Element
}

// Assistent: das Fenster.
type Assistent struct {
	Sprache Sprache
	titel   string
	motiv   string // "agent" oder "desktop"

	hwnd     syscall.Handle
	dpi      int32
	sch      winui.Schriften
	schKlein uintptr
	seite    *Seite
	bild     winui.Bmp
	kopf     winui.Bmp
	icons    [2]uintptr

	zurueck, weiter, abbrechen syscall.Handle
	beschaeftigt               bool // Knöpfe gesperrt (Installation läuft)
	aufgaben                   chan func()
	naechsteID                 int
	elemente                   map[syscall.Handle]*Element
}

var aktiv *Assistent

// Neu legt das Fenster an (noch unsichtbar). Muss im Thread laufen, der
// danach Lauf aufruft.
func Neu(titel, motiv string, sp Sprache) (*Assistent, error) {
	runtime.LockOSThread()
	a := &Assistent{Sprache: sp, titel: titel, motiv: motiv, aufgaben: make(chan func(), 64), elemente: map[syscall.Handle]*Element{}}
	aktiv = a
	winui.SchriftenLaden()
	a.themaLesen()
	inst, _, _ := pGetModuleHandleW.Call(0)
	cursor, _, _ := pLoadCursorW.Call(0, idcArrow)
	klasse := winui.UTF16("OpenWachtSetup")
	wc := struct {
		Size, Style                uint32
		WndProc                    uintptr
		ClsExtra, WndExtra         int32
		Instance, Icon, Cursor, Bg uintptr
		MenuName, ClassName        *uint16
		IconSm                     uintptr
	}{Style: csHRedraw | csVRedraw, WndProc: syscall.NewCallback(wndProc), Instance: inst, Cursor: cursor, ClassName: klasse}
	wc.Size = uint32(unsafe.Sizeof(wc))
	wc.Icon = winui.AppIcon(32)
	wc.IconSm = winui.AppIcon(16)
	if r, _, err := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return nil, err
	}
	stil := uint32(wsOverlapped | wsCaption | wsSysMenu | wsMinimizeBox | wsClipChildren)
	h, _, err := pCreateWindowExW.Call(wsExCtrlParent, uintptr(unsafe.Pointer(klasse)), uintptr(unsafe.Pointer(winui.UTF16(titel))),
		uintptr(stil), 0, 0, 100, 100, 0, 0, inst, 0)
	if h == 0 {
		return nil, err
	}
	a.hwnd = syscall.Handle(h)
	a.dpi = winui.DpiVon(a.hwnd)
	a.schriften()
	winui.Titelleiste(a.hwnd)
	a.zurueck = a.knopf("")
	a.weiter = a.knopf("")
	a.abbrechen = a.knopf("")
	a.groesse(true)
	return a, nil
}

func (a *Assistent) themaLesen() {
	if winui.HochkontrastAn() {
		winui.KontrastSetzen()
		return
	}
	winui.ThemaSetzen(winui.ThemaLesen())
}

func (a *Assistent) s(px int) int32 { return int32(px) * a.dpi / 96 }

func (a *Assistent) schriften() {
	a.sch.Setzen(a.dpi)
	a.schKlein = a.sch.T12
	img, err := Bild("seite-"+a.motiv, SeitenbildBreite, SeitenbildHoehe, int(a.dpi))
	if err == nil {
		a.bild = winui.BitmapAus(img)
	}
	if k, err := Bild("kopf", KopfZeichen, KopfZeichen, int(a.dpi)); err == nil {
		a.kopf = winui.BitmapAus(k)
	}
}

// groesse setzt das Fenster auf 600 × 400 Innenmaß bei der aktuellen
// Skalierung, beim ersten Mal mittig auf dem Bildschirm mit dem Mauszeiger.
func (a *Assistent) groesse(mitte bool) {
	r := winui.Rect{Right: a.s(FensterBreite), Bottom: a.s(FensterHoehe)}
	pAdjustWindowRectExForDpi.Call(uintptr(unsafe.Pointer(&r)), wsOverlapped|wsCaption|wsSysMenu|wsMinimizeBox, 0, wsExCtrlParent, uintptr(a.dpi))
	w, h := r.Right-r.Left, r.Bottom-r.Top
	if !mitte {
		pSetWindowPos.Call(uintptr(a.hwnd), 0, 0, 0, uintptr(w), uintptr(h), swpNoZOrder|swpNoActivate|0x0002 /* SWP_NOMOVE */)
		return
	}
	var pt winui.Point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	mon, _, _ := pMonitorFromPoint.Call(uintptr(*(*uint64)(unsafe.Pointer(&pt))), 2 /* MONITOR_DEFAULTTONEAREST */)
	mi := struct {
		Size          uint32
		Monitor, Work winui.Rect
		Flags         uint32
	}{}
	mi.Size = uint32(unsafe.Sizeof(mi))
	pGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi)))
	x := mi.Work.Left + (mi.Work.Right-mi.Work.Left-w)/2
	y := mi.Work.Top + max((mi.Work.Bottom-mi.Work.Top-h)/2, 0)
	pSetWindowPos.Call(uintptr(a.hwnd), 0, uintptr(x), uintptr(y), uintptr(w), uintptr(h), swpNoZOrder)
}

func (a *Assistent) knopf(text string) syscall.Handle {
	inst, _, _ := pGetModuleHandleW.Call(0)
	a.naechsteID++
	h, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(winui.UTF16("BUTTON"))), uintptr(unsafe.Pointer(winui.UTF16(text))),
		wsChild|wsTabStop|bsOwnerDraw, 0, 0, 10, 10, uintptr(a.hwnd), uintptr(firstID+a.naechsteID), inst, 0)
	return syscall.Handle(h)
}

// Zeige wechselt zur Seite s.
func (a *Assistent) Zeige(s *Seite) {
	for h := range a.elemente {
		pDestroyWindow.Call(uintptr(h))
	}
	a.elemente = map[syscall.Handle]*Element{}
	a.seite = s
	inst, _, _ := pGetModuleHandleW.Call(0)
	for _, e := range s.Elemente {
		e.hwnd = 0
		var klasse string
		stil := uint32(wsChild | wsVisible | wsTabStop)
		switch e.Art {
		case ArtFeld:
			klasse = "EDIT"
			stil |= esAutoHScroll
			if e.Geheim {
				stil |= esPassword
			}
		case ArtProtokoll:
			klasse = "EDIT"
			stil |= esMultiline | esReadOnly | esAutoVScroll | wsVScroll
		case ArtKasten, ArtOption, ArtKnopf:
			klasse = "BUTTON"
			stil |= bsOwnerDraw
		default:
			continue
		}
		a.naechsteID++
		e.id = firstID + a.naechsteID
		text := e.Text
		if e.Art == ArtFeld || e.Art == ArtProtokoll {
			text = e.Wert
		}
		h, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(winui.UTF16(klasse))), uintptr(unsafe.Pointer(winui.UTF16(text))),
			uintptr(stil), 0, 0, 10, 10, uintptr(a.hwnd), uintptr(e.id), inst, 0)
		e.hwnd = syscall.Handle(h)
		a.elemente[e.hwnd] = e
		if e.Art == ArtFeld {
			if e.MaxLaenge > 0 {
				pSendMessageW.Call(h, emSetLimitText, uintptr(e.MaxLaenge), 0)
			}
			if e.Platzhalter != "" {
				winui.Platzhalter(e.hwnd, e.Platzhalter, false)
			}
		}
		pEnableWindow.Call(h, b2u(!e.Aus))
		e.ausVorher = e.Aus
	}
	for _, k := range []struct {
		h    syscall.Handle
		text string
	}{{a.zurueck, s.Zurueck}, {a.weiter, s.Weiter}, {a.abbrechen, s.Abbrechen}} {
		pSetWindowTextW.Call(uintptr(k.h), uintptr(unsafe.Pointer(winui.UTF16(k.text))))
		zeigen := uintptr(0)
		if k.text != "" {
			zeigen = swShow
		}
		pShowWindow.Call(uintptr(k.h), zeigen)
	}
	a.anordnen()
	a.Sperren(a.beschaeftigt)
	pInvalidateRect.Call(uintptr(a.hwnd), 0, 1)
	switch {
	case s.Fokus != nil && s.Fokus.hwnd != 0:
		pSetFocus.Call(uintptr(s.Fokus.hwnd))
	case s.Weiter != "":
		pSetFocus.Call(uintptr(a.weiter))
	case s.Abbrechen != "":
		pSetFocus.Call(uintptr(a.abbrechen))
	}
}

func b2u(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}

// innen: linker Rand und Breite des Inhalts in Pixeln.
func (a *Assistent) innen() (x, w, y0, y1 int32) {
	if a.seite != nil && a.seite.Seitenbild {
		x = a.s(SeitenbildBreite + rand24)
		y0 = a.s(rand24)
	} else {
		x = a.s(rand24)
		y0 = a.s(kopfHoehe + 16)
	}
	return x, a.s(FensterBreite-rand24) - x, y0, a.s(FensterHoehe - fussHoehe - 8)
}

// anordnen berechnet die Lage aller Elemente und setzt die Fenster der
// Felder und Knöpfe.
func (a *Assistent) anordnen() {
	if a.seite == nil {
		return
	}
	hdc, _, _ := pGetDC.Call(uintptr(a.hwnd))
	defer pReleaseDC.Call(uintptr(a.hwnd), hdc)
	x0, w0, y, _ := a.innen()
	for _, e := range a.seite.Elemente {
		x, w := x0, w0
		if e.Einzug {
			x, w = x+a.s(24), w-a.s(24)
		}
		e.y = y
		if e.Versteckt {
			e.h = 0
			if e.hwnd != 0 {
				pShowWindow.Call(uintptr(e.hwnd), 0)
			}
			continue
		}
		if e.hwnd != 0 {
			pShowWindow.Call(uintptr(e.hwnd), swShow)
		}
		switch e.Art {
		case ArtTitel:
			e.h = winui.Hoehe(hdc, e.Text, a.sch.T25b, w) + a.s(10)
		case ArtText:
			e.h = winui.Hoehe(hdc, e.Text, a.textSchrift(e), w) + a.s(8)
		case ArtFeld:
			lh := int32(0)
			if e.Text != "" {
				lh = a.s(20)
			}
			fw := w
			if e.Breite > 0 {
				fw = min(a.s(e.Breite), w)
			}
			e.rahmen = winui.Rect{Left: x, Top: y + lh, Right: x + fw, Bottom: y + lh + a.s(28)}
			e.h = lh + a.s(28) + a.s(10)
			if e.Text == "" {
				e.h = a.s(28) + a.s(6) // Feld zu einem Kästchen darüber
			}
			font := a.sch.T13
			if e.Mono {
				font = a.sch.M13
			}
			fh := a.s(18)
			pSendMessageW.Call(uintptr(e.hwnd), wmSetFont, font, 0)
			pMoveWindow.Call(uintptr(e.hwnd), uintptr(x+a.s(8)), uintptr(e.rahmen.Top+(a.s(28)-fh)/2), uintptr(fw-a.s(16)), uintptr(fh), 1)
		case ArtKasten:
			e.h = a.s(22) + a.s(4)
			bw := min(winui.Breite(hdc, OhneKuerzel(e.Text), a.sch.T13)+a.s(32), w)
			pMoveWindow.Call(uintptr(e.hwnd), uintptr(x-a.s(2)), uintptr(y), uintptr(bw), uintptr(a.s(22)), 1)
		case ArtOption:
			e.h = a.s(40) + a.s(6)
			pMoveWindow.Call(uintptr(e.hwnd), uintptr(x-a.s(4)), uintptr(y), uintptr(w+a.s(4)), uintptr(a.s(40)), 1)
		case ArtKnopf:
			bw := max(winui.Breite(hdc, OhneKuerzel(e.Text), a.sch.T13)+a.s(32), a.s(120))
			e.rahmen = winui.Rect{Left: x, Top: y, Right: x + bw, Bottom: y + a.s(28)}
			e.h = a.s(28) + a.s(8)
			if e.Unter != "" {
				uh := winui.Hoehe(hdc, e.Unter, a.sch.T13, w-bw-a.s(12)-a.s(36))
				e.h = max(e.h, uh+a.s(12)+a.s(8))
			}
			pMoveWindow.Call(uintptr(e.hwnd), uintptr(x), uintptr(y), uintptr(bw), uintptr(a.s(28)), 1)
		case ArtHinweis, ArtFehler, ArtOK:
			th := winui.Hoehe(hdc, e.Text, a.sch.T13, w-a.s(4+12+12))
			if e.Fett != "" {
				th += winui.Hoehe(hdc, e.Fett, a.sch.T13b, w-a.s(4+12+12))
			}
			e.h = th + a.s(16) + a.s(10)
		case ArtProtokoll:
			lh := int32(0)
			if e.Text != "" {
				lh = a.s(20)
			}
			hh := e.Hoehe
			if hh == 0 {
				hh = 70
			}
			e.rahmen = winui.Rect{Left: x, Top: y + lh, Right: x + w, Bottom: y + lh + a.s(hh)}
			e.h = lh + a.s(hh) + a.s(8)
			pSendMessageW.Call(uintptr(e.hwnd), wmSetFont, a.sch.M13, 0)
			pMoveWindow.Call(uintptr(e.hwnd), uintptr(x+a.s(6)), uintptr(e.rahmen.Top+a.s(4)), uintptr(w-a.s(8)), uintptr(a.s(hh)-a.s(8)), 1)
		case ArtFortschritt:
			e.h = a.s(10) + a.s(6)
			if e.Unter != "" {
				e.h += a.s(18)
			}
			e.h += a.s(8)
		case ArtTabelle:
			e.h = int32(len(e.Zeilen))*a.s(24) + a.s(8)
		case ArtSchritte:
			e.h = int32(len(e.Schritte))*a.s(22) + a.s(8)
		}
		y += e.h
	}
	// Fußleiste: rechts Zurück, Weiter, Abstand, Abbrechen
	fy := a.s(FensterHoehe-fussHoehe) + (a.s(fussHoehe)-a.s(28))/2
	xr := a.s(FensterBreite - 16)
	for _, k := range []struct {
		h    syscall.Handle
		text string
	}{{a.abbrechen, a.seite.Abbrechen}, {a.weiter, a.seite.Weiter}, {a.zurueck, a.seite.Zurueck}} {
		if k.text == "" {
			continue
		}
		bw := max(winui.Breite(hdc, OhneKuerzel(k.text), a.sch.T13)+a.s(32), a.s(88))
		xr -= bw
		pMoveWindow.Call(uintptr(k.h), uintptr(xr), uintptr(fy), uintptr(bw), uintptr(a.s(28)), 1)
		xr -= a.s(8)
		if k.h == a.abbrechen {
			xr -= a.s(8)
		}
	}
}

func (a *Assistent) textSchrift(e *Element) uintptr {
	switch {
	case e.Mono:
		return a.sch.M13
	case e.Klein:
		return a.schKlein
	}
	return a.sch.T13
}

// Neu zeichnen (nach Änderungen an Elementen) und Lage neu berechnen.
func (a *Assistent) Neuzeichnen() {
	for _, e := range a.seite.Elemente {
		if e.hwnd != 0 && e.Aus != e.ausVorher {
			pEnableWindow.Call(uintptr(e.hwnd), b2u(!e.Aus))
			e.ausVorher = e.Aus
		}
		if e.hwnd != 0 && (e.Art == ArtKasten || e.Art == ArtOption || e.Art == ArtKnopf) {
			pInvalidateRect.Call(uintptr(e.hwnd), 0, 0)
		}
	}
	a.anordnen()
	pInvalidateRect.Call(uintptr(a.hwnd), 0, 1)
}

// Wert liest den Inhalt eines Felds.
func (a *Assistent) Wert(e *Element) string {
	if e.hwnd == 0 {
		return e.Wert
	}
	n, _, _ := pGetWindowTextLengthW.Call(uintptr(e.hwnd))
	buf := make([]uint16, n+1)
	pGetWindowTextW.Call(uintptr(e.hwnd), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	e.Wert = syscall.UTF16ToString(buf)
	return e.Wert
}

// SetzeWert ersetzt den Inhalt des Felds e.
func (a *Assistent) SetzeWert(e *Element, s string) {
	e.Wert = s
	if e.hwnd != 0 {
		pSetWindowTextW.Call(uintptr(e.hwnd), uintptr(unsafe.Pointer(winui.UTF16(s))))
	}
}

// Anhaengen fügt Text an das Protokollfeld e an (mit Zeilenende).
func (a *Assistent) Anhaengen(e *Element, zeile string) {
	e.Wert += zeile + "\r\n"
	if e.hwnd == 0 {
		return
	}
	n, _, _ := pSendMessageW.Call(uintptr(e.hwnd), wmGetTextLength, 0, 0)
	pSendMessageW.Call(uintptr(e.hwnd), emSetSel, n, n)
	pSendMessageW.Call(uintptr(e.hwnd), emReplaceSel, 0, uintptr(unsafe.Pointer(winui.UTF16(zeile+"\r\n"))))
}

// Fokus setzt den Tastaturfokus auf e.
func (a *Assistent) Fokus(e *Element) {
	if e != nil && e.hwnd != 0 {
		pSetFocus.Call(uintptr(e.hwnd))
		if e.Art == ArtFeld {
			pSendMessageW.Call(uintptr(e.hwnd), emSetSel, 0, ^uintptr(0))
		}
	}
}

// Sperren schaltet die Knöpfe der Fußleiste ab (außer Abbrechen, das
// während einer Installation den Abbruch anfordert).
func (a *Assistent) Sperren(an bool) {
	a.beschaeftigt = an
	pEnableWindow.Call(uintptr(a.zurueck), b2u(!an))
	pEnableWindow.Call(uintptr(a.weiter), b2u(!an))
	for h, e := range a.elemente {
		if e.Art != ArtProtokoll {
			pEnableWindow.Call(uintptr(h), b2u(!an && !e.Aus))
		}
	}
}

// ImFenster führt fn im Thread des Fensters aus (aus einer Goroutine).
func (a *Assistent) ImFenster(fn func()) {
	a.aufgaben <- fn
	pPostMessageW.Call(uintptr(a.hwnd), wmAufgabe, 0, 0)
}

// Lauf zeigt das Fenster und verarbeitet Nachrichten bis Beenden.
func (a *Assistent) Lauf() {
	pShowWindow.Call(uintptr(a.hwnd), swShow)
	pSetForegroundWindow.Call(uintptr(a.hwnd))
	var m struct {
		Hwnd    uintptr
		Message uint32
		WParam  uintptr
		LParam  uintptr
		Time    uint32
		Pt      winui.Point
		_       uint32
	}
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		if m.Message == wmSysChar && a.kuerzel(rune(m.WParam)) {
			continue
		}
		if r, _, _ := pIsDialogMessageW.Call(uintptr(a.hwnd), uintptr(unsafe.Pointer(&m))); r != 0 {
			continue
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

// Beenden schließt das Fenster.
func (a *Assistent) Beenden() {
	pDestroyWindow.Call(uintptr(a.hwnd))
}

// kuerzel: Alt+Buchstabe. Knöpfe lösen aus, Kästchen und Optionen schalten
// und bekommen den Fokus, Felder bekommen den Fokus.
func (a *Assistent) kuerzel(c rune) bool {
	c = []rune(strings.ToLower(string(c)))[0]
	if a.seite == nil || a.beschaeftigt {
		return false
	}
	for _, k := range []struct {
		h    syscall.Handle
		text string
		fn   func()
	}{{a.weiter, a.seite.Weiter, a.seite.BeiWeiter}, {a.zurueck, a.seite.Zurueck, a.seite.BeiZurueck}} {
		if k.text != "" && Kuerzel(k.text) == c && k.fn != nil {
			k.fn()
			return true
		}
	}
	for _, e := range a.seite.Elemente {
		if e.hwnd == 0 || e.Aus || Kuerzel(e.Text) != c {
			continue
		}
		pSetFocus.Call(uintptr(e.hwnd))
		switch e.Art {
		case ArtKasten, ArtOption, ArtKnopf:
			a.klick(e)
		case ArtFeld:
			pSendMessageW.Call(uintptr(e.hwnd), emSetSel, 0, ^uintptr(0))
		}
		return true
	}
	return false
}

func (a *Assistent) klick(e *Element) {
	switch e.Art {
	case ArtKasten:
		e.An = !e.An
	case ArtOption:
		for _, x := range a.seite.Elemente {
			if x.Art == ArtOption && x.Gruppe == e.Gruppe {
				x.An = x == e
				pInvalidateRect.Call(uintptr(x.hwnd), 0, 0)
			}
		}
	}
	pInvalidateRect.Call(uintptr(e.hwnd), 0, 0)
	if e.BeiAenderung != nil && e.Art != ArtKnopf {
		e.BeiAenderung()
	}
	if e.BeiKlick != nil {
		e.BeiKlick()
	}
}

func wndProc(hwnd, m, wp, lp uintptr) uintptr {
	a := aktiv
	if a == nil || a.hwnd == 0 {
		r, _, _ := pDefWindowProcW.Call(hwnd, m, wp, lp)
		return r
	}
	switch uint32(m) {
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		winui.Malen(hwnd, a.malen)
		return 0
	case wmDrawItem:
		di := zeigerAus[struct {
			CtlType, CtlID, ItemID, ItemAction, ItemState uint32
			HwndItem, Hdc                                 uintptr
			Rc                                            winui.Rect
			ItemData                                      uintptr
		}](lp)
		a.knopfMalen(syscall.Handle(di.HwndItem), di.Hdc, di.Rc, di.ItemState)
		return 1
	case wmCtlColorEdit, wmCtlColorStatic:
		f := winui.Th.F
		bg := f.Flaeche
		if e := a.elemente[syscall.Handle(lp)]; e != nil && e.Art == ArtProtokoll {
			bg = f.Zart
		} else if e != nil && e.Aus {
			bg = f.Zart
		}
		pSetTextColor.Call(wp, winui.Cref(f.Tinte))
		pSetBkColor.Call(wp, winui.Cref(bg))
		return winui.Pinsel(bg)
	case wmCommand:
		code, id := uint32(wp>>16), uint32(wp&0xffff)
		h := syscall.Handle(lp)
		switch {
		case h == 0 && id == idOK:
			a.enter()
		case h == 0 && id == idCancel:
			a.esc()
		case h == a.weiter && code == bnClicked:
			if a.seite.BeiWeiter != nil && !a.beschaeftigt {
				a.seite.BeiWeiter()
			}
		case h == a.zurueck && code == bnClicked:
			if a.seite.BeiZurueck != nil && !a.beschaeftigt {
				a.seite.BeiZurueck()
			}
		case h == a.abbrechen && code == bnClicked:
			a.esc()
		case code == bnClicked:
			if e := a.elemente[h]; e != nil {
				a.klick(e)
			}
		case code == enSetFocus || code == enKillFocus:
			if e := a.elemente[h]; e != nil {
				r := e.rahmen
				r.Left, r.Top, r.Right, r.Bottom = r.Left-2, r.Top-2, r.Right+2, r.Bottom+2
				pInvalidateRect.Call(uintptr(a.hwnd), uintptr(unsafe.Pointer(&r)), 0)
			}
		case code == enChange:
			if e := a.elemente[h]; e != nil && e.BeiAenderung != nil {
				e.BeiAenderung()
			}
		}
		return 0
	case wmAufgabe:
		for {
			select {
			case fn := <-a.aufgaben:
				fn()
				continue
			default:
			}
			break
		}
		return 0
	case wmSysCommand:
		if wp&0xfff0 == scClose {
			a.esc()
			return 0
		}
	case wmClose:
		a.esc()
		return 0
	case wmSettingChange, wmThemeChanged:
		a.themaLesen()
		winui.Titelleiste(a.hwnd)
		winui.FormenLeeren()
		a.Neuzeichnen()
	case wmDpiChanged:
		a.dpi = int32(wp & 0xffff)
		winui.FormenLeeren()
		a.schriften()
		r := zeigerAus[winui.Rect](lp)
		pSetWindowPos.Call(hwnd, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), swpNoZOrder|swpNoActivate)
		a.groesse(false)
		a.anordnen()
		pInvalidateRect.Call(hwnd, 0, 1)
		return 0
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, m, wp, lp)
	return r
}

// zeigerAus: lParam einer Fensternachricht als Zeiger auf die Struktur, die
// Windows dafür vorsieht (gültig für die Dauer der Nachricht).
func zeigerAus[T any](lp uintptr) *T {
	return *(**T)(unsafe.Pointer(&lp))
}

// enter: Enter löst einen Knopf der Seite mit dem Fokus aus, sonst Weiter
// (wie in Dialogen von Windows; Kästchen schaltet die Leertaste).
func (a *Assistent) enter() {
	if a.beschaeftigt {
		return
	}
	f, _, _ := pGetFocus.Call()
	if e := a.elemente[syscall.Handle(f)]; e != nil && e.Art == ArtKnopf {
		a.klick(e)
		return
	}
	switch syscall.Handle(f) {
	case a.zurueck:
		if a.seite.BeiZurueck != nil {
			a.seite.BeiZurueck()
		}
		return
	case a.abbrechen:
		a.esc()
		return
	}
	if a.seite.Weiter != "" && a.seite.BeiWeiter != nil {
		a.seite.BeiWeiter()
	}
}

// esc: Esc, Abbrechen und Schließen des Fensters.
func (a *Assistent) esc() {
	if a.seite == nil {
		a.Beenden()
		return
	}
	switch {
	case a.seite.BeiAbbrechen != nil:
		a.seite.BeiAbbrechen()
	case a.seite.Abbrechen == "" && a.seite.BeiWeiter != nil && !a.beschaeftigt:
		a.seite.BeiWeiter() // nur „Fertig“ oder „Schließen“ da
	}
}

func (a *Assistent) malen(hdc uintptr, r winui.Rect) {
	f := winui.Th.F
	winui.Fuellen(hdc, r, f.Flaeche)
	s := a.seite
	if s == nil {
		return
	}
	if s.Seitenbild {
		winui.Alpha(hdc, a.bild, 0, 0)
		if a.bild.H == 0 {
			winui.Fuellen(hdc, winui.Rect{Right: a.s(SeitenbildBreite), Bottom: a.s(FensterHoehe - fussHoehe)}, f.Nacht)
		}
	} else {
		winui.Fuellen(hdc, winui.Rect{Right: r.Right, Bottom: a.s(3)}, f.Marke)
		tx := a.s(rand24)
		rechts := a.s(FensterBreite-16) - a.s(KopfZeichen)
		winui.Alpha(hdc, a.kopf, rechts, (a.s(kopfHoehe)-a.s(KopfZeichen))/2+a.s(1))
		if s.Schritt != "" {
			sb := winui.Breite(hdc, s.Schritt, a.schKlein)
			winui.Schreiben(hdc, s.Schritt, winui.Rect{Left: rechts - a.s(10) - sb, Top: 0, Right: rechts - a.s(10), Bottom: a.s(kopfHoehe)}, a.schKlein, f.Leise, 0)
			rechts -= sb + a.s(10)
		}
		if s.Untertitel == "" {
			winui.Schreiben(hdc, s.Titel, winui.Rect{Left: tx, Top: a.s(3), Right: rechts - a.s(12), Bottom: a.s(kopfHoehe)}, a.sch.T20b, f.Tinte, 0)
		} else {
			winui.Schreiben(hdc, s.Titel, winui.Rect{Left: tx, Top: a.s(8), Right: rechts - a.s(12), Bottom: a.s(32)}, a.sch.T20b, f.Tinte, 0)
			winui.Schreiben(hdc, s.Untertitel, winui.Rect{Left: tx, Top: a.s(32), Right: rechts - a.s(12), Bottom: a.s(50)}, a.sch.T13, f.Leise, 0)
		}
		winui.Waagrecht(hdc, 0, r.Right, a.s(kopfHoehe), f.Linie)
	}
	// Fußleiste
	winui.Fuellen(hdc, winui.Rect{Top: a.s(FensterHoehe - fussHoehe), Right: r.Right, Bottom: r.Bottom}, f.Zart)
	winui.Waagrecht(hdc, 0, r.Right, a.s(FensterHoehe-fussHoehe), f.Linie)

	x0, w0, _, _ := a.innen()
	fokus, _, _ := pGetFocus.Call()
	for _, e := range s.Elemente {
		x, w := x0, w0
		if e.Einzug {
			x, w = x+a.s(24), w-a.s(24)
		}
		if e.Versteckt {
			continue
		}
		y := e.y
		fg := f.Tinte
		if e.Leise || e.Aus {
			fg = f.Leise
		}
		switch e.Art {
		case ArtTitel:
			winui.Schreiben(hdc, e.Text, winui.Rect{Left: x, Top: y, Right: x + w, Bottom: y + e.h}, a.sch.T25b, f.Tinte, winui.DtWordBreak)
		case ArtText:
			winui.Schreiben(hdc, e.Text, winui.Rect{Left: x, Top: y, Right: x + w, Bottom: y + e.h}, a.textSchrift(e), fg, winui.DtWordBreak)
		case ArtFeld:
			if e.Text != "" {
				winui.SchreibenKuerzel(hdc, e.Text, winui.Rect{Left: x, Top: y, Right: x + w, Bottom: y + a.s(18)}, a.sch.T13b, fg, 0)
			}
			winui.FeldRahmen(hdc, e.rahmen, e.Aus, false, uintptr(e.hwnd) == fokus, a.dpi)
		case ArtKnopf:
			if e.Unter != "" {
				bx := e.rahmen.Right + a.s(12)
				a.flaeche(hdc, winui.Rect{Left: bx, Top: y, Right: x + w, Bottom: y + e.h - a.s(8)}, e.Ergebnis, "", e.Unter)
			}
		case ArtHinweis, ArtFehler, ArtOK:
			z := Erledigt
			switch e.Art {
			case ArtHinweis:
				z = Laeuft
			case ArtFehler:
				z = Fehlgeschlagen
			}
			a.flaeche(hdc, winui.Rect{Left: x, Top: y, Right: x + w, Bottom: y + e.h - a.s(10)}, z, e.Fett, e.Text)
		case ArtProtokoll:
			if e.Text != "" {
				winui.Schreiben(hdc, e.Text, winui.Rect{Left: x, Top: y, Right: x + w, Bottom: y + a.s(18)}, a.sch.T13b, f.Tinte, 0)
			}
			winui.Rund(hdc, e.rahmen, a.s(3), f.Zart, f.Linie, true, true, false)
		case ArtFortschritt:
			bar := winui.Rect{Left: x, Top: y, Right: x + w, Bottom: y + a.s(10)}
			winui.Rund(hdc, bar, a.s(3), f.Grund, f.Linie, true, true, false)
			if e.Anteil > 0 {
				voll := bar
				voll.Right = bar.Left + int32(float64(bar.Right-bar.Left)*min(e.Anteil, 1))
				winui.Rund(hdc, voll, a.s(3), f.Marke, f.Marke, true, true, false)
			}
			if e.Unter != "" {
				winui.Schreiben(hdc, e.Unter, winui.Rect{Left: x, Top: y + a.s(14), Right: x + w, Bottom: y + a.s(32)}, a.schKlein, f.Leise, 0)
			}
		case ArtTabelle:
			sp := a.s(130)
			for i, z := range e.Zeilen {
				zy := y + int32(i)*a.s(24)
				winui.Schreiben(hdc, z[0], winui.Rect{Left: x, Top: zy, Right: x + sp, Bottom: zy + a.s(24)}, a.sch.T13, f.Leise, 0)
				font := a.sch.T13
				if e.Mono {
					font = a.sch.M13
				}
				winui.Schreiben(hdc, z[1], winui.Rect{Left: x + sp, Top: zy, Right: x + w, Bottom: zy + a.s(24)}, font, f.Tinte, 0)
				winui.Waagrecht(hdc, x, x+w, zy+a.s(24)-1, f.LinieZart)
			}
		case ArtSchritte:
			for i, st := range e.Schritte {
				zy := y + int32(i)*a.s(22)
				a.zustandsform(hdc, st.Zustand, x, zy+(a.s(22)-a.s(12))/2, a.s(12))
				font, c := a.sch.T13, f.Tinte
				switch st.Zustand {
				case Laeuft:
					font = a.sch.T13b
				case Offen:
					c = f.Leise
				}
				winui.Schreiben(hdc, st.Text, winui.Rect{Left: x + a.s(20), Top: zy, Right: x + w, Bottom: zy + a.s(22)}, font, c, 0)
			}
		}
	}
}

// flaeche: Meldung mit Rand links (4 px) in der Farbe des Zustands, Form
// davor, fette erste Zeile und Text.
func (a *Assistent) flaeche(hdc uintptr, r winui.Rect, z Zustand, fett, text string) {
	f := winui.Th.F
	bg, rand := f.MarkeHauch, f.Marke
	switch z {
	case Erledigt:
		bg, rand = f.OKHauch, f.OK
	case Fehlgeschlagen:
		bg, rand = f.KritHauch, f.Krit
	case Offen:
		bg, rand = f.Zart, f.Linie
	}
	winui.Fuellen(hdc, r, bg)
	winui.Fuellen(hdc, winui.Rect{Left: r.Left, Top: r.Top, Right: r.Left + a.s(4), Bottom: r.Bottom}, rand)
	x := r.Left + a.s(4+10)
	y := r.Top + a.s(8)
	if z == Erledigt || z == Fehlgeschlagen {
		a.zustandsform(hdc, z, x, y+a.s(3), a.s(12))
		x += a.s(18)
	}
	if fett != "" {
		h := winui.Hoehe(hdc, fett, a.sch.T13b, r.Right-x-a.s(10))
		winui.Schreiben(hdc, fett, winui.Rect{Left: x, Top: y, Right: r.Right - a.s(10), Bottom: y + h}, a.sch.T13b, f.Tinte, winui.DtWordBreak)
		y += h
	}
	winui.Schreiben(hdc, text, winui.Rect{Left: x, Top: y, Right: r.Right - a.s(10), Bottom: r.Bottom}, a.sch.T13, f.Tinte, winui.DtWordBreak)
}

// zustandsform: Form nach den Zustandsformen der Familie (nie nur Farbe).
func (a *Assistent) zustandsform(hdc uintptr, z Zustand, x, y, n int32) {
	f := winui.Th.F
	switch z {
	case Erledigt:
		winui.Form(hdc, desktop.FormKreis, f.OK, x, y, n)
	case Fehlgeschlagen:
		winui.Form(hdc, desktop.FormAchteck, f.Krit, x, y, n)
	case Laeuft:
		winui.Form(hdc, desktop.FormRing, f.Marke, x, y, n)
	default:
		winui.Form(hdc, desktop.FormQuadrat, f.Unbek, x, y, n)
	}
}

func (a *Assistent) knopfMalen(h syscall.Handle, hdc uintptr, r winui.Rect, zustand uint32) {
	f := winui.Th.F
	z := winui.KnopfZustand{Gedrueckt: zustand&odsSelected != 0, Fokus: zustand&odsFocus != 0, Aus: zustand&odsDisabled != 0, Kuerzel: true}
	if h == a.zurueck || h == a.weiter || h == a.abbrechen {
		winui.Fuellen(hdc, r, f.Zart)
		art := winui.KnopfNormal
		text := a.seite.Zurueck
		switch h {
		case a.weiter:
			text = a.seite.Weiter
			art = winui.KnopfPrimaer
			if a.seite.WeiterGefahr {
				art = winui.KnopfGefahr
			}
		case a.abbrechen:
			text = a.seite.Abbrechen
		}
		winui.Knopf(hdc, r, text, art, z, a.sch.T13, a.dpi)
		return
	}
	winui.Fuellen(hdc, r, f.Flaeche)
	e := a.elemente[h]
	if e == nil {
		return
	}
	switch e.Art {
	case ArtKasten:
		winui.KastenMit(hdc, winui.Rect{Left: r.Left + a.s(2), Top: r.Top, Right: r.Right, Bottom: r.Bottom}, e.Text, e.An, z, a.sch.T13, a.dpi)
	case ArtOption:
		winui.Option(hdc, winui.Rect{Left: r.Left + a.s(4), Top: r.Top + a.s(2), Right: r.Right, Bottom: r.Bottom - a.s(1)}, e.Text, e.Unter, e.An, z, a.sch.T13, a.schKlein, a.dpi)
	case ArtKnopf:
		winui.Knopf(hdc, r, e.Text, winui.KnopfNormal, z, a.sch.T13, a.dpi)
	}
}

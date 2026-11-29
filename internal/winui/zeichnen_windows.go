// SPDX-License-Identifier: AGPL-3.0-only

package winui

// Zeichnen nach dem Corporate Design (docs/design/README.md): Flächen,
// Linien, Text, Bitmaps mit Alphakanal und Zustandsformen, alles mit GDI.

import (
	"bytes"
	"image"
	"image/draw"
	"image/png"
	"syscall"
	"unsafe"

	"github.com/garrulus-it/openwacht/internal/desktop"
)

// PaintStruct entspricht PAINTSTRUCT.
type PaintStruct struct {
	Hdc      uintptr
	Erase    int32
	Rc       Rect
	Restore  int32
	IncUpd   int32
	Reserved [32]byte
}

type bitmapInfoHeader struct {
	Size                   uint32
	Width, Height          int32
	Planes, BitCount       uint16
	Compression, SizeImage uint32
	XPels, YPels           int32
	ClrUsed, ClrImportant  uint32
}

// Bmp: Bitmap mit Alphakanal (H = Handle, W × Y Pixel).
type Bmp struct {
	H    uintptr
	W, Y int32
}

// BitmapAus: 32-bit-DIB mit vormultipliziertem Alpha (für AlphaBlend).
func BitmapAus(img *image.NRGBA) Bmp {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	bi := bitmapInfoHeader{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32, Compression: biRGB}
	var bits unsafe.Pointer
	hb, _, _ := pCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&bi)), dibRGBColors, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hb == 0 || bits == nil {
		return Bmp{}
	}
	px := unsafe.Slice((*byte)(bits), w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := img.NRGBAAt(img.Rect.Min.X+x, img.Rect.Min.Y+y)
			i := (y*w + x) * 4
			a := uint32(c.A)
			px[i+0] = byte(uint32(c.B) * a / 255)
			px[i+1] = byte(uint32(c.G) * a / 255)
			px[i+2] = byte(uint32(c.R) * a / 255)
			px[i+3] = c.A
		}
	}
	return Bmp{hb, int32(w), int32(h)}
}

// BitmapAusPNG dekodiert b; bei Fehler eine leere Bitmap.
func BitmapAusPNG(b []byte) Bmp {
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return Bmp{}
	}
	n := image.NewNRGBA(img.Bounds())
	draw.Draw(n, n.Bounds(), img, img.Bounds().Min, draw.Src)
	return BitmapAus(n)
}

// Alpha zeichnet b an (x, y) in Originalgröße.
func Alpha(hdc uintptr, b Bmp, x, y int32) {
	if b.H == 0 {
		return
	}
	mem, _, _ := pCreateCompatibleDC.Call(hdc)
	alt, _, _ := pSelectObject.Call(mem, b.H)
	blend := uintptr(255<<16 | acSrcAlpha<<24) // AC_SRC_OVER, Deckkraft 255, AC_SRC_ALPHA
	pAlphaBlend.Call(hdc, uintptr(x), uintptr(y), uintptr(b.W), uintptr(b.Y), mem, 0, 0, uintptr(b.W), uintptr(b.Y), blend)
	pSelectObject.Call(mem, alt)
	pDeleteDC.Call(mem)
}

type formSchluessel struct {
	form desktop.Form
	c    desktop.RGB
	n    int32
}

var formCache = map[formSchluessel]Bmp{}

// Form zeichnet eine Zustandsform n×n Pixel an (x, y).
func Form(hdc uintptr, f desktop.Form, c desktop.RGB, x, y, n int32) {
	k := formSchluessel{f, c, n}
	b, ok := formCache[k]
	if !ok {
		b = BitmapAus(desktop.FormBild(f, c, int(n)))
		formCache[k] = b
	}
	Alpha(hdc, b, x, y)
}

// FormenLeeren: nach Wechsel von Thema oder Skalierung.
func FormenLeeren() {
	for k, b := range formCache {
		pDeleteObject.Call(b.H)
		delete(formCache, k)
	}
}

// Fuellen füllt r mit c.
func Fuellen(hdc uintptr, r Rect, c desktop.RGB) {
	pFillRect.Call(hdc, uintptr(unsafe.Pointer(&r)), Pinsel(c))
}

// Rund: Rechteck mit Radius rad, gefüllt (fill) und/oder mit 1-px-Rand.
func Rund(hdc uintptr, r Rect, rad int32, fill, rand desktop.RGB, mitFuellung, mitRand bool, gestrichelt bool) {
	var stift uintptr
	if mitRand {
		stil := uintptr(psSolid)
		if gestrichelt {
			stil = psDash
		}
		stift, _, _ = pCreatePen.Call(stil, 1, Cref(rand))
	} else {
		stift, _, _ = pGetStockObject.Call(nullPen)
	}
	altP, _, _ := pSelectObject.Call(hdc, stift)
	var b uintptr
	if mitFuellung {
		b = Pinsel(fill)
	} else {
		b, _, _ = pGetStockObject.Call(nullBrush)
	}
	altB, _, _ := pSelectObject.Call(hdc, b)
	pRoundRect.Call(hdc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom), uintptr(2*rad), uintptr(2*rad))
	pSelectObject.Call(hdc, altB)
	pSelectObject.Call(hdc, altP)
	if mitRand {
		pDeleteObject.Call(stift)
	}
}

// Waagrecht: 1-px-Linie von x1 bis x2 auf Höhe y.
func Waagrecht(hdc uintptr, x1, x2, y int32, c desktop.RGB) {
	Fuellen(hdc, Rect{x1, y, x2, y + 1}, c)
}

// Senkrecht: 1-px-Linie von y1 bis y2 bei x.
func Senkrecht(hdc uintptr, x, y1, y2 int32, c desktop.RGB) {
	Fuellen(hdc, Rect{x, y1, x + 1, y2}, c)
}

// Schreiben: Text in r, einzeilig und senkrecht mittig, sonst flags.
func Schreiben(hdc uintptr, s string, r Rect, font uintptr, c desktop.RGB, flags uintptr) {
	if s == "" {
		return
	}
	pSelectObject.Call(hdc, font)
	pSetTextColor.Call(hdc, Cref(c))
	pSetBkMode.Call(hdc, transparent)
	if flags&DtWordBreak == 0 {
		flags |= DtSingleLine | DtVCenter | DtEndEllipsis
	}
	pDrawTextW.Call(hdc, uintptr(unsafe.Pointer(UTF16(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), flags|DtNoPrefix)
}

// SchreibenKuerzel: wie Schreiben, aber „&“ unterstreicht den folgenden
// Buchstaben (Alt-Kürzel, wie in Dialogen von Windows).
func SchreibenKuerzel(hdc uintptr, s string, r Rect, font uintptr, c desktop.RGB, flags uintptr) {
	if s == "" {
		return
	}
	pSelectObject.Call(hdc, font)
	pSetTextColor.Call(hdc, Cref(c))
	pSetBkMode.Call(hdc, transparent)
	if flags&DtWordBreak == 0 {
		flags |= DtSingleLine | DtVCenter | DtEndEllipsis
	}
	pDrawTextW.Call(hdc, uintptr(unsafe.Pointer(UTF16(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), flags)
}

// Breite: Breite des Textes in Pixeln.
func Breite(hdc uintptr, s string, font uintptr) int32 {
	pSelectObject.Call(hdc, font)
	u, _ := syscall.UTF16FromString(s)
	if len(u) <= 1 {
		return 0
	}
	var sz Size
	pGetTextExtentPoint32W.Call(hdc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&sz)))
	return sz.Cx
}

// Hoehe: Höhe eines umbrochenen Textes bei Breite w.
func Hoehe(hdc uintptr, s string, font uintptr, w int32) int32 {
	pSelectObject.Call(hdc, font)
	r := Rect{0, 0, w, 0}
	pDrawTextW.Call(hdc, uintptr(unsafe.Pointer(UTF16(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), DtWordBreak|DtCalcRect|DtNoPrefix)
	return r.Bottom
}

// Malen: doppelt gepuffertes Zeichnen für WM_PAINT.
func Malen(hwnd uintptr, fn func(hdc uintptr, r Rect)) {
	var ps PaintStruct
	hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	defer pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	var r Rect
	pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	if r.Right <= 0 || r.Bottom <= 0 {
		return
	}
	mem, _, _ := pCreateCompatibleDC.Call(hdc)
	bm, _, _ := pCreateCompatibleBitmap.Call(hdc, uintptr(r.Right), uintptr(r.Bottom))
	alt, _, _ := pSelectObject.Call(mem, bm)
	fn(mem, r)
	pBitBlt.Call(hdc, 0, 0, uintptr(r.Right), uintptr(r.Bottom), mem, 0, 0, srcCopy)
	pSelectObject.Call(mem, alt)
	pDeleteObject.Call(bm)
	pDeleteDC.Call(mem)
}

// MausVerlassen: WM_MOUSELEAVE anfordern (für Hervorhebung beim Überfahren).
func MausVerlassen(hwnd uintptr) {
	t := struct {
		Size, Flags uint32
		Hwnd        uintptr
		Hover       uint32
	}{Flags: tmeLeave, Hwnd: hwnd}
	t.Size = uint32(unsafe.Sizeof(t))
	pTrackMouseEvent.Call(uintptr(unsafe.Pointer(&t)))
}

// AppIcon: Programmsymbol (Ressource 1) in Größe n.
func AppIcon(n int32) uintptr {
	inst, _, _ := pGetModuleHandleW.Call(0)
	h, _, _ := pLoadImageW.Call(inst, 1, imageIcon, uintptr(n), uintptr(n), 0)
	return h
}

// --- Platzhalter in Eingabefeldern ---------------------------------------------

var (
	platzhalterProc   uintptr
	platzhalterFelder = map[syscall.Handle]platzhalterInfo{}
)

type platzhalterInfo struct {
	alt   uintptr
	text  string
	nacht bool // auf der Markenleiste (--nacht-leise statt --leise)
}

// Platzhalter zeigt text in --leise, solange das Feld leer ist und keinen
// Fokus hat (statt EM_SETCUEBANNER, das Systemgrau zeichnet).
func Platzhalter(h syscall.Handle, text string, nacht bool) {
	if platzhalterProc == 0 {
		platzhalterProc = syscall.NewCallback(platzhalterWndProc)
	}
	alt, _, _ := pSetWindowLongPtrW.Call(uintptr(h), gwlpWndProc, platzhalterProc)
	platzhalterFelder[h] = platzhalterInfo{alt, text, nacht}
}

func platzhalterWndProc(hwnd, m, wp, lp uintptr) uintptr {
	info, ok := platzhalterFelder[syscall.Handle(hwnd)]
	if !ok {
		r, _, _ := pDefWindowProcW.Call(hwnd, m, wp, lp)
		return r
	}
	r, _, _ := pCallWindowProcW.Call(info.alt, hwnd, m, wp, lp)
	switch uint32(m) {
	case wmPaint:
		fokus, _, _ := pGetFocus.Call()
		n, _, _ := pGetWindowTextLengthW.Call(hwnd)
		if n == 0 && fokus != hwnd {
			hdc, _, _ := pGetDC.Call(hwnd)
			font, _, _ := pSendMessageW.Call(hwnd, wmGetFont, 0, 0)
			var cr Rect
			pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&cr)))
			c := Th.F.Leise
			if info.nacht {
				c = Th.F.NachtLeise
			}
			cr.Left += 2
			Schreiben(hdc, info.text, cr, font, c, 0)
			pReleaseDC.Call(hwnd, hdc)
		}
	case wmSetFocus, wmKillFocus:
		pInvalidateRect.Call(hwnd, 0, 1)
	case wmNcDestroy:
		delete(platzhalterFelder, syscall.Handle(hwnd))
	}
	return r
}

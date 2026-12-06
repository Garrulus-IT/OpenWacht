// SPDX-License-Identifier: AGPL-3.0-only

package winui

// Bauteile wie in den Dialogen der Desktop-App: Knöpfe (Primär --marke,
// Gefahr --text-krit), Kästchen 16 mit Haken, Felder 32 hoch mit Rand
// --linie und Radius 3, Fokus 2 px --marke.

import "github.com/garrulus-it/openwacht/internal/desktop"

// Knopfart: wie ein Knopf aussieht.
type Knopfart int

const (
	KnopfNormal Knopfart = iota
	KnopfPrimaer
	KnopfGefahr
)

// KnopfZustand: Zustand eines Knopfs beim Zeichnen.
type KnopfZustand struct {
	Gedrueckt, Fokus, Aus bool
	// Kuerzel: „&“ im Text unterstreicht das Alt-Kürzel.
	Kuerzel bool
}

func schreibenWie(z KnopfZustand) func(uintptr, string, Rect, uintptr, desktop.RGB, uintptr) {
	if z.Kuerzel {
		return SchreibenKuerzel
	}
	return Schreiben
}

// Knopf zeichnet einen Knopf mit Text t in r (font, dpi für den Radius).
func Knopf(hdc uintptr, r Rect, t string, art Knopfart, z KnopfZustand, font uintptr, dpi int32) {
	f := Th.F
	fg, bg, rand := f.Tinte, f.Flaeche, f.Linie
	switch art {
	case KnopfGefahr:
		fg, rand = f.TextKrit, f.Krit
		if z.Gedrueckt {
			bg = f.KritHauch
		}
	case KnopfPrimaer:
		fg, bg, rand = f.AufMarke, f.Marke, f.Marke
		if z.Gedrueckt {
			bg, rand = f.MarkeTief, f.MarkeTief
		}
	}
	if z.Aus {
		fg, bg, rand = Mischen(fg, f.Flaeche, 55), Mischen(bg, f.Flaeche, 55), Mischen(rand, f.Flaeche, 55)
	}
	Rund(hdc, r, S(3, dpi), bg, rand, true, true, false)
	if z.Fokus {
		in := Rect{r.Left + 1, r.Top + 1, r.Right - 1, r.Bottom - 1}
		Rund(hdc, in, S(3, dpi), 0, f.Marke, false, true, false)
	}
	schreibenWie(z)(hdc, t, r, font, fg, DtCenter)
}

// Kasten zeichnet ein Ja/Nein-Kästchen 16 mit Haken links in r, Text daneben.
func Kasten(hdc uintptr, r Rect, t string, an, fokus bool, font uintptr, dpi int32) {
	KastenMit(hdc, r, t, an, KnopfZustand{Fokus: fokus}, font, dpi)
}

// KastenMit: wie Kasten, mit Zustand (abgeschaltet, Alt-Kürzel).
func KastenMit(hdc uintptr, r Rect, t string, an bool, z KnopfZustand, font uintptr, dpi int32) {
	f := Th.F
	fokus := z.Fokus
	k := Rect{r.Left, (r.Top + r.Bottom - S(16, dpi)) / 2, r.Left + S(16, dpi), (r.Top+r.Bottom-S(16, dpi))/2 + S(16, dpi)}
	if an {
		Rund(hdc, k, S(3, dpi), f.Marke, f.Marke, true, true, false)
		Haken(hdc, k, f.AufMarke, S(2, dpi))
	} else {
		Rund(hdc, k, S(3, dpi), f.Flaeche, f.Leise, true, true, false)
	}
	if fokus {
		Rund(hdc, Rect{k.Left - 2, k.Top - 2, k.Right + 2, k.Bottom + 2}, S(3, dpi), 0, f.Marke, false, true, false)
	}
	fg := f.Tinte
	if z.Aus {
		fg = f.Leise
	}
	schreibenWie(z)(hdc, t, Rect{k.Right + S(8, dpi), r.Top, r.Right, r.Bottom}, font, fg, 0)
}

// Option zeichnet einen Optionsknopf (Kreis 16, gewählt: Ring 5 px
// --marke) links oben in r, daneben Titel und darunter eine leise Zeile.
func Option(hdc uintptr, r Rect, titel, unter string, an bool, z KnopfZustand, font, fontUnter uintptr, dpi int32) {
	f := Th.F
	n := S(16, dpi)
	k := Rect{r.Left, r.Top + S(1, dpi), r.Left + n, r.Top + S(1, dpi) + n}
	rand, innen := f.Leise, f.Flaeche
	if an {
		rand = f.Marke
	}
	if z.Aus {
		rand = Mischen(rand, f.Flaeche, 45)
	}
	Kreis(hdc, k, rand)
	d := S(1, dpi)
	if an {
		d = S(5, dpi)
	}
	Kreis(hdc, Rect{k.Left + d, k.Top + d, k.Right - d, k.Bottom - d}, innen)
	if z.Fokus {
		Rund(hdc, Rect{r.Left - S(4, dpi), r.Top - S(2, dpi), r.Right, r.Bottom + S(1, dpi)}, S(3, dpi), 0, f.Marke, false, true, false)
	}
	fg, fu := f.Tinte, f.Leise
	if z.Aus {
		fg, fu = f.Leise, Mischen(f.Leise, f.Flaeche, 70)
	}
	zeile := S(18, dpi)
	tx := k.Right + S(8, dpi)
	schreibenWie(z)(hdc, titel, Rect{tx, r.Top, r.Right - S(4, dpi), r.Top + zeile}, font, fg, 0)
	Schreiben(hdc, unter, Rect{tx, r.Top + zeile, r.Right - S(4, dpi), r.Top + 2*zeile}, fontUnter, fu, 0)
}

// Kreis: gefüllter Kreis in r (ohne Rand).
func Kreis(hdc uintptr, r Rect, c desktop.RGB) {
	stift, _, _ := pGetStockObject.Call(nullPen)
	altP, _, _ := pSelectObject.Call(hdc, stift)
	altB, _, _ := pSelectObject.Call(hdc, Pinsel(c))
	pEllipse.Call(hdc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right+1), uintptr(r.Bottom+1))
	pSelectObject.Call(hdc, altB)
	pSelectObject.Call(hdc, altP)
}

// FeldRahmen zeichnet Grund und Rand eines Eingabefelds (aus: abgeschaltet,
// fehler: Rand --krit, fokus: 2 px --marke).
func FeldRahmen(hdc uintptr, r Rect, aus, fehler, fokus bool, dpi int32) {
	f := Th.F
	bg := f.Flaeche
	if aus {
		bg = f.Zart
	}
	rand := f.Linie
	if fehler {
		rand = f.Krit
	}
	Rund(hdc, r, S(3, dpi), bg, rand, true, true, false)
	if fokus {
		FokusRahmen(hdc, r, dpi)
	}
}

// FokusRahmen: 2 px --marke innen an r.
func FokusRahmen(hdc uintptr, r Rect, dpi int32) {
	Rund(hdc, r, S(3, dpi), 0, Th.F.Marke, false, true, false)
	in := Rect{r.Left + 1, r.Top + 1, r.Right - 1, r.Bottom - 1}
	Rund(hdc, in, S(3, dpi), 0, Th.F.Marke, false, true, false)
}

// Haken: Häkchen im Kästchen k.
func Haken(hdc uintptr, k Rect, c desktop.RGB, w int32) {
	stift, _, _ := pCreatePen.Call(psSolid, uintptr(w), Cref(c))
	alt, _, _ := pSelectObject.Call(hdc, stift)
	b := k.Right - k.Left
	pMoveToEx.Call(hdc, uintptr(k.Left+b*3/14), uintptr(k.Top+b*8/14), 0)
	pLineTo.Call(hdc, uintptr(k.Left+b*6/14), uintptr(k.Top+b*11/14))
	pLineTo.Call(hdc, uintptr(k.Left+b*11/14), uintptr(k.Top+b*4/14))
	pSelectObject.Call(hdc, alt)
	pDeleteObject.Call(stift)
}

// Chevron: kleiner Winkel nach unten (unten=true) bzw. nach rechts.
func Chevron(hdc uintptr, cx, cy, g int32, unten bool, c desktop.RGB) {
	stift, _, _ := pCreatePen.Call(psSolid, uintptr(max(g/2, 1)), Cref(c))
	alt, _, _ := pSelectObject.Call(hdc, stift)
	if unten {
		pMoveToEx.Call(hdc, uintptr(cx-g), uintptr(cy-g/2), 0)
		pLineTo.Call(hdc, uintptr(cx), uintptr(cy+g/2))
		pLineTo.Call(hdc, uintptr(cx+g+1), uintptr(cy-g/2-1))
	} else {
		pMoveToEx.Call(hdc, uintptr(cx-g/2), uintptr(cy-g), 0)
		pLineTo.Call(hdc, uintptr(cx+g/2), uintptr(cy))
		pLineTo.Call(hdc, uintptr(cx-g/2-1), uintptr(cy+g+1))
	}
	pSelectObject.Call(hdc, alt)
	pDeleteObject.Call(stift)
}

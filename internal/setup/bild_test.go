// SPDX-License-Identifier: AGPL-3.0-only

package setup

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestBildGroessen(t *testing.T) {
	for _, dpi := range []int{96, 120, 144, 168, 192, 240} {
		for _, n := range []string{"seite-agent", "seite-desktop"} {
			img, err := Bild(n, SeitenbildBreite, SeitenbildHoehe, dpi)
			if err != nil {
				t.Fatal(err)
			}
			if img.Rect.Dx() != SeitenbildBreite*dpi/96 || img.Rect.Dy() != SeitenbildHoehe*dpi/96 {
				t.Errorf("%s bei %d dpi: %v", n, dpi, img.Rect)
			}
		}
		k, err := Bild("kopf", KopfZeichen, KopfZeichen, dpi)
		if err != nil || k.Rect.Dx() != KopfZeichen*dpi/96 {
			t.Errorf("kopf bei %d dpi: %v %v", dpi, err, k)
		}
	}
	for _, px := range SymbolGroessen {
		b, err := Symbol(px)
		if err != nil {
			t.Fatal(err)
		}
		c, err := png.DecodeConfig(bytes.NewReader(b))
		if err != nil || c.Width != px || c.Height != px {
			t.Errorf("Symbol %d: %v %dx%d", px, err, c.Width, c.Height)
		}
	}
}

func TestSkalieren(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 30, 30))
	for y := 0; y < 30; y++ {
		for x := 0; x < 30; x++ {
			src.SetNRGBA(x, y, color.NRGBA{0x10, 0x22, 0x38, 0xff})
		}
	}
	// halbtransparenter Rand bleibt ohne dunklen Saum
	for y := 0; y < 30; y++ {
		src.SetNRGBA(29, y, color.NRGBA{0xff, 0xff, 0xff, 0x80})
	}
	for _, g := range [][2]int{{25, 25}, {20, 20}, {45, 45}, {1, 1}} {
		d := Skalieren(src, g[0], g[1])
		if d.Rect.Dx() != g[0] || d.Rect.Dy() != g[1] {
			t.Fatalf("Größe %v", d.Rect)
		}
		c := d.NRGBAAt(0, 0)
		if g[0] > 1 && (c.R != 0x10 || c.G != 0x22 || c.B != 0x38 || c.A != 0xff) {
			t.Errorf("%v: Fläche %v", g, c)
		}
	}
	// nur der durchsichtige Rand: Farbe bleibt weiß, nur Alpha sinkt
	rand := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	for i := 0; i < 4; i++ {
		rand.SetNRGBA(3, i, color.NRGBA{0xff, 0xff, 0xff, 0xff})
	}
	d := Skalieren(rand, 2, 2)
	if c := d.NRGBAAt(1, 0); c.R != 0xff || c.A != 0x80 {
		t.Errorf("Saum: %v", c)
	}
	if c := d.NRGBAAt(0, 0); c.A != 0 {
		t.Errorf("durchsichtig: %v", c)
	}
}

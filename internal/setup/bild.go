// SPDX-License-Identifier: AGPL-3.0-only

package setup

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/draw"
	"image/png"
)

// Die Bilder kommen aus dem Generator der Familie (bilder/LIESMICH.md).
//
//go:embed bilder/*.png
var bilder embed.FS

// Maße in geräteunabhängigen Pixeln (96 dpi).
const (
	SeitenbildBreite = 164
	SeitenbildHoehe  = 352
	KopfZeichen      = 32
)

// Bild lädt ein Bild (z. B. "seite-agent" oder "kopf") in der Größe für dpi:
// genau gerechnet aus der nächstgrößeren Ausgabe (100, 150, 200 %), damit
// Zwischenstufen wie 125 % nicht unscharf vergrößert werden.
func Bild(name string, w, h int, dpi int) (*image.NRGBA, error) {
	zw, zh := w*dpi/96, h*dpi/96
	quelle := 200
	for _, p := range []int{100, 150} {
		if zw <= w*p/100 {
			quelle = p
			break
		}
	}
	b, err := bilder.ReadFile(fmt.Sprintf("bilder/%s-%d.png", name, quelle))
	if err != nil {
		return nil, err
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	n := image.NewNRGBA(img.Bounds())
	draw.Draw(n, n.Bounds(), img, img.Bounds().Min, draw.Src)
	if n.Rect.Dx() == zw && n.Rect.Dy() == zh {
		return n, nil
	}
	return Skalieren(n, zw, zh), nil
}

// Symbol liefert das Programmsymbol der Setups in Größe px als PNG.
func Symbol(px int) ([]byte, error) {
	return bilder.ReadFile(fmt.Sprintf("bilder/setup-symbol-%d.png", px))
}

// SymbolGroessen: die Größen des Programmsymbols.
var SymbolGroessen = []int{16, 20, 24, 32, 40, 48, 64, 256}

// Skalieren rechnet src auf w × h um: beim Verkleinern als Flächenmittel
// (jedes Zielpixel mittelt die Quellpixel, die es überdeckt, anteilig), beim
// Vergrößern bilinear. Gemittelt wird mit vormultipliziertem Alpha, damit
// halbtransparente Ränder keine dunklen Säume bekommen.
func Skalieren(src *image.NRGBA, w, h int) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	sw, sh := src.Rect.Dx(), src.Rect.Dy()
	if w <= 0 || h <= 0 || sw == 0 || sh == 0 {
		return dst
	}
	px := func(x, y int) (r, g, b, a float64) {
		c := src.NRGBAAt(src.Rect.Min.X+x, src.Rect.Min.Y+y)
		a = float64(c.A) / 255
		return float64(c.R) * a, float64(c.G) * a, float64(c.B) * a, a
	}
	setze := func(x, y int, r, g, b, a float64) {
		if a <= 0 {
			return // bleibt vollständig durchsichtig
		}
		dst.Pix[dst.PixOffset(x, y)+0] = klemmen(r / a)
		dst.Pix[dst.PixOffset(x, y)+1] = klemmen(g / a)
		dst.Pix[dst.PixOffset(x, y)+2] = klemmen(b / a)
		dst.Pix[dst.PixOffset(x, y)+3] = klemmen(a * 255)
	}
	fx, fy := float64(sw)/float64(w), float64(sh)/float64(h)
	if fx >= 1 && fy >= 1 {
		for y := 0; y < h; y++ {
			y0, y1 := float64(y)*fy, float64(y+1)*fy
			for x := 0; x < w; x++ {
				x0, x1 := float64(x)*fx, float64(x+1)*fx
				var r, g, b, a, sum float64
				for sy := int(y0); sy < sh && float64(sy) < y1; sy++ {
					wy := min(y1, float64(sy+1)) - max(y0, float64(sy))
					for sx := int(x0); sx < sw && float64(sx) < x1; sx++ {
						wx := min(x1, float64(sx+1)) - max(x0, float64(sx))
						pr, pg, pb, pa := px(sx, sy)
						k := wx * wy
						r, g, b, a, sum = r+pr*k, g+pg*k, b+pb*k, a+pa*k, sum+k
					}
				}
				setze(x, y, r/sum, g/sum, b/sum, a/sum)
			}
		}
		return dst
	}
	for y := 0; y < h; y++ {
		sy := (float64(y)+0.5)*fy - 0.5
		y0 := max(int(sy), 0)
		y1 := min(y0+1, sh-1)
		ty := max(sy-float64(y0), 0)
		for x := 0; x < w; x++ {
			sx := (float64(x)+0.5)*fx - 0.5
			x0 := max(int(sx), 0)
			x1 := min(x0+1, sw-1)
			tx := max(sx-float64(x0), 0)
			var c [4]float64
			for _, p := range []struct {
				x, y int
				k    float64
			}{{x0, y0, (1 - tx) * (1 - ty)}, {x1, y0, tx * (1 - ty)}, {x0, y1, (1 - tx) * ty}, {x1, y1, tx * ty}} {
				r, g, b, a := px(p.x, p.y)
				c[0], c[1], c[2], c[3] = c[0]+r*p.k, c[1]+g*p.k, c[2]+b*p.k, c[3]+a*p.k
			}
			setze(x, y, c[0], c[1], c[2], c[3])
		}
	}
	return dst
}

func klemmen(v float64) uint8 {
	switch {
	case v <= 0:
		return 0
	case v >= 255:
		return 255
	}
	return uint8(v + 0.5)
}

// SPDX-License-Identifier: AGPL-3.0-only

package setup

import (
	"encoding/binary"
	"testing"

	"github.com/garrulus-it/openwacht/internal/desktop"
)

// zeichenVon liest die Zeichen, die eine TrueType-Schrift enthält (cmap,
// Format 4 und 12).
func zeichenVon(t *testing.T, b []byte) map[rune]bool {
	u16 := func(o int) int { return int(binary.BigEndian.Uint16(b[o:])) }
	u32 := func(o int) int { return int(binary.BigEndian.Uint32(b[o:])) }
	cmap := -1
	for i := 0; i < u16(4); i++ {
		r := 12 + 16*i
		if string(b[r:r+4]) == "cmap" {
			cmap = u32(r + 8)
		}
	}
	if cmap < 0 {
		t.Fatal("keine cmap")
	}
	out := map[rune]bool{}
	for i := 0; i < u16(cmap+2); i++ {
		r := cmap + 4 + 8*i
		st := cmap + u32(r+4)
		switch u16(st) {
		case 4:
			n := u16(st+6) / 2
			ends, starts, deltas, offs := st+14, st+16+2*n, st+16+4*n, st+16+6*n
			for s := 0; s < n; s++ {
				a, e := u16(starts+2*s), u16(ends+2*s)
				for c := a; c <= e && c != 0xffff; c++ {
					g := 0
					if ro := u16(offs + 2*s); ro == 0 {
						g = (c + u16(deltas+2*s)) & 0xffff
					} else if p := offs + 2*s + ro + 2*(c-a); p+1 < len(b) {
						g = u16(p)
					}
					if g != 0 {
						out[rune(c)] = true
					}
				}
			}
		case 12:
			for g := 0; g < u32(st+12); g++ {
				o := st + 16 + 12*g
				for c := u32(o); c <= u32(o+4); c++ {
					out[rune(c)] = true
				}
			}
		}
	}
	return out
}

// TestTexteInDDIN: Jedes Zeichen der Texte gibt es in D-DIN (sonst zeigt
// Windows ein Kästchen; z. B. hat D-DIN keine Pfeile).
func TestTexteInDDIN(t *testing.T) {
	z := zeichenVon(t, desktop.Schriften()["D-DIN.ttf"])
	if !z['a'] || !z['ü'] || z['→'] {
		t.Fatalf("cmap falsch gelesen: a=%v ü=%v →=%v", z['a'], z['ü'], z['→'])
	}
	for k, v := range texte {
		for _, s := range []string{v.de, v.en} {
			for _, c := range s {
				if !z[c] && c != '\n' {
					t.Errorf("%s: Zeichen %q (%U) fehlt in D-DIN", k, c, c)
				}
			}
		}
	}
}

// SPDX-License-Identifier: AGPL-3.0-only

package winui

import (
	"strings"
	"syscall"
)

// UTF16 liefert nie nil: Enthält s ein Nullzeichen, endet der Text dort,
// statt dass Windows einen leeren Zeiger bekommt.
func UTF16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(BisNull(s))
	return p
}

// BisNull kürzt s vor dem ersten Nullzeichen.
func BisNull(s string) string {
	if i := strings.IndexByte(s, 0); i >= 0 {
		return s[:i]
	}
	return s
}

// SetUTF16 kopiert s gekürzt in ein festes Feld (mit abschließender 0).
func SetUTF16(dst []uint16, s string) {
	u, _ := syscall.UTF16FromString(BisNull(s))
	if len(u) > len(dst) {
		u = u[:len(dst)]
		u[len(u)-1] = 0
	}
	copy(dst, u)
}

// SPDX-License-Identifier: AGPL-3.0-only

package setup

import (
	"encoding/binary"
	"io"
)

// peArch liest die Architektur aus dem PE-Kopf (MZ, e_lfanew, "PE\0\0",
// Machine).
func peArch(r io.ReaderAt) string {
	var b [4]byte
	if _, err := r.ReadAt(b[:2], 0); err != nil || b[0] != 'M' || b[1] != 'Z' {
		return ""
	}
	if _, err := r.ReadAt(b[:], 0x3c); err != nil {
		return ""
	}
	off := int64(binary.LittleEndian.Uint32(b[:]))
	var k [6]byte
	if off <= 0 || off > 1<<20 {
		return ""
	}
	if _, err := r.ReadAt(k[:], off); err != nil || string(k[:4]) != "PE\x00\x00" {
		return ""
	}
	switch binary.LittleEndian.Uint16(k[4:]) {
	case 0x8664:
		return "amd64"
	case 0xAA64:
		return "arm64"
	}
	return ""
}

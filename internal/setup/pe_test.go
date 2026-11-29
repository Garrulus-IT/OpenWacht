// SPDX-License-Identifier: AGPL-3.0-only

package setup

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestPEArch(t *testing.T) {
	bau := func(m uint16) []byte {
		b := make([]byte, 0x100)
		b[0], b[1] = 'M', 'Z'
		binary.LittleEndian.PutUint32(b[0x3c:], 0x80)
		copy(b[0x80:], "PE\x00\x00")
		binary.LittleEndian.PutUint16(b[0x84:], m)
		return b
	}
	if got := peArch(bytes.NewReader(bau(0x8664))); got != "amd64" {
		t.Error(got)
	}
	if got := peArch(bytes.NewReader(bau(0xAA64))); got != "arm64" {
		t.Error(got)
	}
	if got := peArch(bytes.NewReader([]byte("kein PE"))); got != "" {
		t.Error(got)
	}
}

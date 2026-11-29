// SPDX-License-Identifier: AGPL-3.0-only

//go:build !windows

package setup

import "os"

// Ohne Windows (Tests): ein Ordner im Temp-Verzeichnis.
func geschuetzterProtokollOrdner(praefix string) (string, error) {
	return os.MkdirTemp("", praefix+"-")
}

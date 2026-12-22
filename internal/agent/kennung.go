// SPDX-License-Identifier: AGPL-3.0-only

package agent

import (
	"net"

	"github.com/garrulus-it/openwacht/internal/kennung"
)

// macs: MAC-Adressen der Netzwerkkarten. Brücken, Container und
// Zufallsadressen tragen lokal vergebene Adressen und fallen weg.
func macs() []string {
	ifs, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var out []string
	for _, i := range ifs {
		if i.Flags&net.FlagLoopback == 0 {
			out = append(out, kennung.MAC(i.HardwareAddr))
		}
	}
	return kennung.Sortiert(out)
}

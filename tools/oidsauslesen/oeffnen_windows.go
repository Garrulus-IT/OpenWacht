// SPDX-License-Identifier: AGPL-3.0-only

package main

import "os/exec"

// browserOeffnen öffnet die Adresse im Standard-Browser.
func browserOeffnen(adresse string) error {
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", adresse).Start()
}

// SPDX-License-Identifier: AGPL-3.0-only

//go:build !windows

package main

import (
	"os/exec"
	"runtime"
)

// browserOeffnen öffnet die Adresse im Standard-Browser.
func browserOeffnen(adresse string) error {
	if runtime.GOOS == "darwin" {
		return exec.Command("open", adresse).Start()
	}
	return exec.Command("xdg-open", adresse).Start()
}

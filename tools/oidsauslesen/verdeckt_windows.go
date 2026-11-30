// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"bufio"
	"os"

	"golang.org/x/sys/windows"
)

// verdecktLesen: Eingabe ohne Echo in der Konsole.
func verdecktLesen(r *bufio.Reader) string {
	h := windows.Handle(os.Stdin.Fd())
	var mode uint32
	if err := windows.GetConsoleMode(h, &mode); err == nil {
		_ = windows.SetConsoleMode(h, mode&^windows.ENABLE_ECHO_INPUT)
		defer windows.SetConsoleMode(h, mode)
	}
	s, _ := r.ReadString('\n')
	return s
}

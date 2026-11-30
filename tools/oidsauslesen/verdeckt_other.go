// SPDX-License-Identifier: AGPL-3.0-only

//go:build !windows

package main

import (
	"bufio"
	"os"
	"os/exec"
)

// verdecktLesen: Eingabe ohne Echo (stty, wenn vorhanden).
func verdecktLesen(r *bufio.Reader) string {
	if c := exec.Command("stty", "-echo"); c != nil {
		c.Stdin = os.Stdin
		if c.Run() == nil {
			defer func() {
				c := exec.Command("stty", "echo")
				c.Stdin = os.Stdin
				_ = c.Run()
			}()
		}
	}
	s, _ := r.ReadString('\n')
	return s
}

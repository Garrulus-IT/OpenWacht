// SPDX-License-Identifier: AGPL-3.0-only

//go:build !windows

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "openwacht-desktop-setup gibt es nur für Windows.")
	os.Exit(2)
}

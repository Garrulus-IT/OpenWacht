// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"os"
	"strings"
	"testing"
)

// Nur ein vom System abweichender Name bleibt fest (Befund N2).
func TestEigenerName(t *testing.T) {
	h, err := os.Hostname()
	if err != nil {
		t.Skip(err)
	}
	for name, want := range map[string]bool{
		"":                      false,
		"  ":                    false,
		h:                       false,
		strings.ToUpper(h):      false,
		" " + h + " ":           false,
		"ganz-anderer-name-xyz": true,
	} {
		if got := eigenerName(name); got != want {
			t.Errorf("eigenerName(%q) = %v, erwartet %v", name, got, want)
		}
	}
}

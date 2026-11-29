// SPDX-License-Identifier: AGPL-3.0-only

// Package msiid: feste Kennungen (GUIDs) des Agent-MSI. Bau (tools/build)
// und Agent-Setup nutzen dieselben Werte; ändern sich die UpgradeCodes,
// erkennt kein Update mehr die vorhandene Installation. Ein Test hält sie fest.
package msiid

import (
	"crypto/sha256"
	"fmt"
	"strings"
)

// GUID: feste GUID aus einem Namen (wie UUID Version 5, mit SHA-256), damit
// derselbe Stand dieselben Kennungen bekommt.
func GUID(name string) string {
	h := sha256.Sum256([]byte("openwacht msi v1\n" + name))
	b := h[:16]
	b[6] = b[6]&0x0f | 0x50
	b[8] = b[8]&0x3f | 0x80
	return strings.ToUpper(fmt.Sprintf("{%x-%x-%x-%x-%x}", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]))
}

// UpgradeCode des Agent-MSI je Architektur ("amd64", "arm64").
func UpgradeCode(arch string) string { return GUID("agent upgrade " + arch) }

// ProductCode des Agent-MSI je Architektur und Version.
func ProductCode(arch, ver string) string { return GUID("agent product " + arch + " " + ver) }

// Architekturen, für die es ein Agent-MSI gibt.
var Architekturen = []string{"amd64", "arm64"}

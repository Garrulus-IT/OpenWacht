// SPDX-License-Identifier: AGPL-3.0-only

package main

// Eingebaute Wurzeln (Mozilla, golang.org/x/crypto/x509roots/fallback,
// BSD-3-Clause): Sie gelten nur, wenn das System keine hat, etwa im
// Container ohne Zertifikatsverzeichnis. Unter Debian und Windows gelten die
// des Systems.
import _ "golang.org/x/crypto/x509roots/fallback"

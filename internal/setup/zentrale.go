// SPDX-License-Identifier: AGPL-3.0-only

package setup

import (
	"net"
	"net/url"
	"strings"
)

// AgentPort ist der Standard-Port, auf dem die Zentrale Agents annimmt.
const AgentPort = "8444"

// ZentraleMitPort ergänzt den Agent-Port, wenn die Adresse keinen nennt:
// „https://openwacht.firma.de/“ und „openwacht.firma.de“ werden zu
// „https://openwacht.firma.de:8444“. Ohne Port spräche der Agent die
// Weboberfläche auf 443 an. Alles andere (anderer Port, Pfad, http, keine
// Adresse) bleibt unverändert; das meldet die Prüfung der Eingaben.
func ZentraleMitPort(s string) string {
	t := strings.TrimSpace(s)
	if t == "" || strings.ContainsAny(t, " \t") {
		return t
	}
	roh := t
	if !strings.Contains(t, "://") {
		roh = "https://" + t
	}
	u, err := url.Parse(roh)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.Port() != "" || u.User != nil ||
		(u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" || strings.HasSuffix(u.Host, ":") {
		return t
	}
	return "https://" + net.JoinHostPort(u.Hostname(), AgentPort)
}

// OrdnerAnhaengen hängt pfad mit Komma an die Liste der Ordner an, wenn er
// dort noch nicht steht (ohne Rücksicht auf Groß- und Kleinschreibung).
func OrdnerAnhaengen(liste, pfad string) string {
	pfad = strings.TrimSpace(pfad)
	var teile []string
	da := pfad == ""
	for _, t := range strings.Split(liste, ",") {
		if t = strings.TrimSpace(t); t != "" {
			teile = append(teile, t)
			da = da || strings.EqualFold(t, pfad)
		}
	}
	if !da {
		teile = append(teile, pfad)
	}
	return strings.Join(teile, ", ")
}

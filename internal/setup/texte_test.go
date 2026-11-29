// SPDX-License-Identifier: AGPL-3.0-only

package setup

import (
	"regexp"
	"strings"
	"testing"
)

// TestTexteVollstaendig: Jeder Text hat beide Sprachen, dieselben Platzhalter
// in derselben Reihenfolge und gleich viele Alt-Kürzel.
func TestTexteVollstaendig(t *testing.T) {
	verben := regexp.MustCompile(`%[-+# 0]*[0-9]*(\.[0-9]+)?[a-zA-Z%]`)
	if len(texte) < 40 {
		t.Fatalf("nur %d Texte", len(texte))
	}
	for k, v := range texte {
		if strings.TrimSpace(v.de) == "" || strings.TrimSpace(v.en) == "" {
			t.Errorf("%s: Sprache fehlt", k)
			continue
		}
		if a, b := strings.Join(verben.FindAllString(v.de, -1), ","), strings.Join(verben.FindAllString(v.en, -1), ","); a != b {
			t.Errorf("%s: Platzhalter %q gegen %q", k, a, b)
		}
		if (Kuerzel(v.de) == 0) != (Kuerzel(v.en) == 0) {
			t.Errorf("%s: Alt-Kürzel nur in einer Sprache", k)
		}
		for _, s := range []string{v.de, v.en} {
			if strings.Count(s, "&")-2*strings.Count(s, "&&") > 1 {
				t.Errorf("%s: mehr als ein Alt-Kürzel in %q", k, s)
			}
		}
	}
	if Deutsch.T("weiter") != "&Weiter" || Englisch.T("weiter") != "&Next" {
		t.Error("T")
	}
	if Deutsch.T("gibt-es-nicht") != "»gibt-es-nicht«" {
		t.Error("fehlender Schlüssel")
	}
}

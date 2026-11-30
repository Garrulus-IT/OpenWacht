// SPDX-License-Identifier: AGPL-3.0-only

package db

import (
	"context"
	"strings"
	"testing"
)

// Funktionen mit SECURITY DEFINER laufen mit den Rechten ihres Eigentümers.
// Aufrufen darf sie nur, wem es ausdrücklich erlaubt ist, nie PUBLIC. Bis
// 1.0.15 waren 21 Trigger-Funktionen für PUBLIC ausführbar (wirkungslos,
// weil PUBLIC das Schema nicht nutzen darf, aber unordentlich).
func TestDefinerNichtFuerPublic(t *testing.T) {
	rows, err := env.super.Query(context.Background(), `SELECT p.proname FROM pg_proc p
		JOIN pg_namespace n ON n.oid = p.pronamespace
		WHERE n.nspname = 'openwacht' AND p.prosecdef AND has_function_privilege('public', p.oid, 'EXECUTE')
		ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	var namen []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		namen = append(namen, n)
	}
	if len(namen) > 0 {
		t.Errorf("%d Funktionen mit SECURITY DEFINER für PUBLIC ausführbar: %s", len(namen), strings.Join(namen, ", "))
	}
}

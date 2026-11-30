// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"fmt"
	"testing"

	"github.com/garrulus-it/openwacht/internal/agentproto"
	"github.com/garrulus-it/openwacht/internal/snmp"
)

// Sammler vor 1.0.16 bekommen je Gerät höchstens 32 eigene OIDs und Spalten;
// „Text anzeigen“ und „Zahl aus Text“ nur für OIDs, die mitgehen.
func TestKuerzeFuerAlteSammler(t *testing.T) {
	d := agentproto.CollectorDevice{}
	for i := range 40 {
		o := fmt.Sprintf("1.3.6.1.4.1.2356.1.%d.0", i)
		d.Extra = append(d.Extra, o)
		d.Columns = append(d.Columns, fmt.Sprintf("1.3.6.1.4.1.2356.2.%d", i))
	}
	d.ExtraShow = []string{d.Extra[0], d.Extra[35]}
	d.ExtraText = []agentproto.CollectorTextNumber{{OID: d.Extra[1], N: 1}, {OID: d.Extra[39], N: 1}}
	kuerzeFuerAlteSammler(&d)
	if len(d.Extra) != snmp.MaxExtraOIDsAlt || len(d.Columns) != snmp.MaxExtraOIDsAlt {
		t.Errorf("Extra %d, Spalten %d", len(d.Extra), len(d.Columns))
	}
	if len(d.ExtraShow) != 1 || len(d.ExtraText) != 1 || d.ExtraText[0].OID != d.Extra[1] {
		t.Errorf("Show %v, Text %v", d.ExtraShow, d.ExtraText)
	}
	if err := snmp.CheckExtraOIDs(d.Extra); err != nil {
		t.Error(err)
	}
}

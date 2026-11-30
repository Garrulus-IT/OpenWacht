// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"context"
	"testing"
)

// 1.0.16: Die Datenbank liest die Zahl aus dem Messwert.
func TestMesswertZahl(t *testing.T) {
	ctx := context.Background()
	for text, want := range map[string]*float64{
		"47 °C":                           ptrF(47),
		"1500 RPM":                        ptrF(1500),
		"31,6 %":                          ptrF(31.6),
		"-3,25 dBm":                       ptrF(-3.25),
		"1.8 ms":                          ptrF(1.8),
		"12":                              ptrF(12),
		"3 Std. 14 Min. 5 Sek.":           ptrF(3*3600 + 14*60 + 5),
		"2 Min. 0 Sek.":                   ptrF(120),
		"0,5 Sek.":                        ptrF(0.5),
		"healthy":                         nil,
		"erreichbar, 0 % Verlust, 1.8 ms": nil,
		"13/24":                           nil,
		"4.30.0123":                       nil,
		"":                                nil,
	} {
		var got *float64
		if err := owner.QueryRow(ctx, `SELECT openwacht.messwert_zahl($1)`, text).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if (got == nil) != (want == nil) || got != nil && *got != *want {
			t.Errorf("%q: %v, erwartet %v", text, zahlOderNil(got), zahlOderNil(want))
		}
	}
}

func ptrF(f float64) *float64 { return &f }

func zahlOderNil(f *float64) any {
	if f == nil {
		return nil
	}
	return *f
}

// Verlauf eines Sensors liefert die Zahl je Schritt (Mittel, Min., Max.).
func TestMesswertVerlauf(t *testing.T) {
	verwaltungSetup(t)
	ctx := context.Background()
	r := newDevice(t, "v_fw", "Fertigung", "MV Switch", "")
	expectStatus(t, "Gerät", r, 201)
	var id string
	var rev int
	if err := owner.QueryRow(ctx, `INSERT INTO openwacht.checks (device_id, name, kind, target, interval_s)
		VALUES ($1, 'MV Temperatur', 'ping', '{"host":"mv.lan"}', 60) RETURNING id::text, revision`, r.body["id"]).Scan(&id, &rev); err != nil {
		t.Fatal(err)
	}
	for _, m := range []string{"40 °C", "50 °C", "kaputt"} {
		var ok bool
		if err := pool.QueryRow(ctx, `SELECT openwacht.check_record($1, $2, 'ok', 'x', $3, NULL)`, id, rev, m).Scan(&ok); err != nil || !ok {
			t.Fatal(ok, err)
		}
	}
	res := as(t, "v_fw").do("GET", "/api/v1/checks/"+id+"/verlauf?zeitraum=24h", nil)
	expectStatus(t, "Verlauf", res, 200)
	var n int
	var summe, lo, hi float64
	for _, x := range res.body["punkte"].([]any) {
		p := x.(map[string]any)
		if w, ok := p["wert"].(float64); ok {
			n++
			summe, lo, hi = summe+w, p["wert_min"].(float64), p["wert_max"].(float64)
		}
	}
	if n != 1 || summe != 45 || lo != 40 || hi != 50 {
		t.Errorf("Punkte: %s", res.raw)
	}
}

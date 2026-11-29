// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
)

// Kontoweite Bremse für den zweiten Faktor (H5) auch bei gleichzeitigen
// Codes: Wer das Passwort kennt, schickt von vielen Quellen gleichzeitig
// falsche Codes. Geprüft werden dürfen höchstens zehn je Sperrfenster; alle
// übrigen lehnt die Zentrale ab, ohne den Code anzusehen.
func TestZweiterFaktorBremseBeiGleichzeitigenCodes(t *testing.T) {
	_, srv, _ := quellenServer(t)
	ctx := context.Background()
	kontoMitRollen(t, "h5_rennen", "Fertigung", map[string]string{"Fertigung": "leser"}, false, false)
	resetLogin(t, "h5_rennen")
	t.Cleanup(func() {
		resetLogin(t, "h5_rennen")
		owner.Exec(ctx, `DELETE FROM openwacht.auth_notices WHERE user_id = $1`, ids["h5_rennen"])
	})
	home := from(t, srv, "198.51.100.21")
	expectStatus(t, "Anmeldung", home.login("h5_rennen"), 200)
	totpEinrichten(t, home)

	const quellen, jeQuelle = 20, 3
	var halbe []*client
	for i := 1; i <= quellen; i++ {
		owner.Exec(ctx, `UPDATE openwacht.users SET login_next_slot = NULL WHERE id = $1`, ids["h5_rennen"])
		c := from(t, srv, fmt.Sprintf("203.0.113.%d", 100+i))
		r := c.login("h5_rennen")
		if r.body["zweiter_faktor"] != true {
			t.Fatalf("Quelle %d: kein zweiter Faktor: %s", i, r.raw)
		}
		halbe = append(halbe, c)
	}
	var mu sync.Mutex
	geprueft := 0
	var wg sync.WaitGroup
	start := make(chan struct{})
	for _, c := range halbe {
		for range jeQuelle {
			wg.Add(1)
			// eigene Kopie je Anfrage: Der Client merkt sich Cookies in einer Map.
			k := *c
			k.cookies = map[string]*http.Cookie{}
			for n, v := range c.cookies {
				k.cookies[n] = v
			}
			go func(c *client) {
				defer wg.Done()
				<-start
				r := c.do("POST", "/api/v1/sitzung/zweiter-faktor", map[string]string{"code": "000000"})
				if strings.Contains(r.raw, "ungültig") {
					mu.Lock()
					geprueft++
					mu.Unlock()
				}
			}(&k)
		}
	}
	close(start)
	wg.Wait()
	if geprueft > 10 {
		t.Errorf("%d falsche Codes geprüft, höchstens 10 erlaubt", geprueft)
	}
	var locked bool
	owner.QueryRow(ctx, `SELECT openwacht.auth_mfa_locked($1)`, ids["h5_rennen"]).Scan(&locked)
	if !locked {
		t.Error("nach dem Ansturm nicht gesperrt")
	}
	var n int
	owner.QueryRow(ctx, `SELECT count(*) FROM openwacht.audit_log WHERE action = 'zweifaktor.gesperrt' AND details->>'benutzer' = $1`, ids["h5_rennen"]).Scan(&n)
	if n != 1 {
		t.Errorf("Audit zweifaktor.gesperrt: %d, erwartet 1", n)
	}
}

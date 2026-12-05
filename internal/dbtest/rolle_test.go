// SPDX-License-Identifier: AGPL-3.0-only

package dbtest

import (
	"context"
	"os"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
)

// TestGruppenRolleGleichzeitig: Legen viele Testpakete eine gemeinsame Rolle
// gleichzeitig an (frischer Server in der CI), scheitert keins.
func TestGruppenRolleGleichzeitig(t *testing.T) {
	dsn := os.Getenv("OPENWACHT_TEST_DSN")
	if dsn == "" {
		if os.Getenv("OPENWACHT_REQUIRE_DB") == "1" {
			t.Fatal("OPENWACHT_TEST_DSN fehlt")
		}
		t.Skip("keine Datenbank")
	}
	ctx := context.Background()
	name := "openwacht_t_" + randHex(4) + "_gruppe"
	aufraeumen := func() {
		if c, err := pgx.Connect(ctx, dsn); err == nil {
			c.Exec(ctx, "DROP ROLE IF EXISTS "+name)
			c.Close(ctx)
		}
	}
	defer aufraeumen()
	for runde := 0; runde < 20; runde++ {
		aufraeumen()
		var wg sync.WaitGroup
		fehler := make(chan error, 8)
		start := make(chan struct{})
		for i := 0; i < 8; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				c, err := pgx.Connect(ctx, dsn)
				if err != nil {
					fehler <- err
					return
				}
				defer c.Close(ctx)
				<-start
				if _, err := c.Exec(ctx, gruppenRolle(name)); err != nil {
					fehler <- err
				}
			}()
		}
		close(start)
		wg.Wait()
		close(fehler)
		for err := range fehler {
			t.Fatalf("Runde %d: %v", runde, err)
		}
	}
}

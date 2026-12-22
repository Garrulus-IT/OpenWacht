// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

import (
	"context"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/garrulus-it/openwacht/internal/alarm"
	"github.com/garrulus-it/openwacht/internal/auth"
	"github.com/garrulus-it/openwacht/internal/verbund"
	"github.com/garrulus-it/openwacht/internal/wurzeln"
)

// fixture passt die Testbesetzung an verbund_test.go an, der in allen
// Programmen gleich ist.
type fixture struct {
	t       *testing.T
	srv     *Server
	ts      *httptest.Server
	owner   *pgx.Conn
	users   map[string]string
	tenants map[string]string
}

var verbundNamen = map[string]string{"H": "v_it", "A": "v_fw", "G": "v_oa", "L": "v_lz", "P": "v_betreiber"}

func shared(t *testing.T) *fixture {
	t.Helper()
	verwaltungSetup(t)
	ctx := context.Background()
	if ids["v_betreiber"] == "" {
		var id string
		if err := owner.QueryRow(ctx, `INSERT INTO openwacht.users (tenant_id, email, display_name, password_hash, platform_operator)
			SELECT tenant_id, 'v_betreiber@test.invalid', 'v_betreiber', password_hash, true FROM openwacht.users WHERE id = $1 RETURNING id::text`,
			ids["v_it"]).Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids["v_betreiber"] = id
		secret, _ := auth.GenerateTOTPSecret()
		enc, _ := auth.Seal(vServer.boxKey, secret, []byte(id))
		vSecrets["v_betreiber"] = secret
		if _, err := owner.Exec(ctx, `UPDATE openwacht.users SET totp_secret_enc = $2, totp_enabled = true WHERE id = $1`, id, enc); err != nil {
			t.Fatal(err)
		}
	}
	setOperator(t, "v_betreiber", true)
	f := &fixture{t: t, srv: vServer, ts: vSrv, owner: owner, users: map[string]string{},
		tenants: map[string]string{"Haupt": ids["IT"], "Unter": ids["Fertigung"], "Bruder": ids["Organisation"]}}
	for k, n := range verbundNamen {
		f.users[k] = ids[n]
	}
	return f
}

type verbundClient struct{ c *client }

func (c verbundClient) do(method, path string, body any) (int, string) {
	origin := c.c.origin
	c.c.origin = "" // die Adresse des Servers ist im Test eine andere
	defer func() { c.c.origin = origin }()
	r := c.c.do(method, path, body)
	return r.status, r.raw
}

func (f *fixture) login(who string) verbundClient {
	f.exec(context.Background(), `UPDATE openwacht.users SET totp_last_step = 0 WHERE id = $1`, f.users[who]) // Code dieses Zeitschritts noch einmal
	return verbundClient{as(f.t, verbundNamen[who])}
}

func (f *fixture) totp(t *testing.T, who string) func() string {
	return func() string { return freshCode(t, verbundNamen[who]) }
}

func (f *fixture) exec(ctx context.Context, sql string, args ...any) error {
	_, err := owner.Exec(ctx, sql, args...)
	return err
}

func (f *fixture) asUser(ctx context.Context, who string, fn func(pgx.Tx) error) error {
	return vServer.withUser(ctx, f.users[who], fn)
}

func newID() string {
	var b [16]byte
	rand.Read(b[:])
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// verbundFall: womit verbund_test.go den Weg in diesem Programm prüft.
type verbundFall struct {
	art, partner         string // bietet dieses Programm an
	zusatz               []string
	angaben              func(f *fixture) map[string]string
	anfang               string // Anfang des Schlüssels
	wirkt                func(t *testing.T, f *fixture, g *verbund.Secret, soll bool)
	gestellt, gestelltAn string // wünscht dieses Programm
	antwort              func(von verbund.Party) verbund.Secret
	steht                func(t *testing.T, f *fixture) bool

	unter, unterAdmin, geschwister, geschwisterMandant, betreiber, keinAdmin string
}

func verbundMitToken(t *testing.T, f *fixture, method, pfad, token string) (int, string) {
	t.Helper()
	req, _ := http.NewRequest(method, f.ts.URL+pfad, strings.NewReader("{}"))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

const verbundWhsec = "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw"

func verbundProbe(*fixture) verbundFall {
	return verbundFall{
		art: "sensoren-lesen", partner: "openpforte", anfang: "owt1.",
		angaben: func(*fixture) map[string]string { return nil },
		wirkt: func(t *testing.T, f *fixture, g *verbund.Secret, soll bool) {
			t.Helper()
			c, b := verbundMitToken(t, f, http.MethodGet, "/api/v1/mandanten", g.Value)
			if (c == http.StatusOK) != soll {
				t.Errorf("Token wirkt nicht wie erwartet (%v): %d", soll, c)
			}
			if soll && (!strings.Contains(b, `"id":"`+f.tenants["Unter"]) || strings.Contains(b, `"id":"`+f.tenants["Haupt"]) || strings.Contains(b, `"id":"`+f.tenants["Bruder"])) {
				t.Errorf("Token sieht andere Mandanten: %s", b)
			}
			// Nur lesen, und mit dem Token kommt niemand an den Verbund.
			if c, _ := verbundMitToken(t, f, http.MethodPost, "/api/v1/mandanten/"+f.tenants["Unter"]+"/geraete", g.Value); c < 400 {
				t.Error("Leser-Token schreibt")
			}
			if c, _ := verbundMitToken(t, f, http.MethodGet, vWeg, g.Value); c < 400 {
				t.Error("Leser-Token sieht den Verbund")
			}
		},
		gestellt: "alarme-senden", gestelltAn: "openpforte",
		antwort: func(von verbund.Party) verbund.Secret {
			return verbund.Secret{Value: verbundWhsec, Data: map[string]string{"eingang": von.URL + "/api/ext/v1/eingang/" + newID()}}
		},
		steht: func(t *testing.T, f *fixture) bool {
			var n int
			f.owner.QueryRow(context.Background(), `SELECT count(*) FROM openwacht.alert_channels WHERE tenant_id = $1 AND kind = 'webhook'
				AND name = 'OpenPforte (Verbund)' AND server = 'https://openpforte.firma.example' AND enabled`, f.tenants["Unter"]).Scan(&n)
			return n == 1
		},
		unter: "Unter", unterAdmin: "A", geschwister: "G", geschwisterMandant: "Bruder", betreiber: "P", keinAdmin: "L",
	}
}

func verbundAufraeumen(f *fixture) {
	ctx := context.Background()
	f.exec(ctx, `DELETE FROM openwacht.alert_channels WHERE name LIKE '%(Verbund)'`)
	f.exec(ctx, `UPDATE openwacht.api_tokens SET revoked_at = now() WHERE name LIKE '%(Verbund)' AND revoked_at IS NULL`)
	f.exec(ctx, `UPDATE openwacht.users SET platform_operator = false`)
}

func (f *fixture) verbundSchluesselZahl(t *testing.T) (n int) {
	t.Helper()
	if err := f.owner.QueryRow(context.Background(), `SELECT count(*) FROM openwacht.api_tokens`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Angemeldete Personen erreichen die Funktionen des Dienstes nicht, obwohl es
// nur eine Datenbankrolle gibt.
func TestVerbundDienstNurOhnePerson(t *testing.T) {
	f := verbundVorbereiten(t)
	rows, err := f.owner.Query(context.Background(), `SELECT p.oid::regprocedure::text, p.pronargs FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
		WHERE n.nspname = 'openwacht' AND p.proname LIKE 'verbund\_dienst\_%' AND p.proname <> 'verbund_dienst_nur'`)
	if err != nil {
		t.Fatal(err)
	}
	type fn struct {
		Sig  string
		Args int
	}
	fns, err := pgx.CollectRows(rows, pgx.RowToStructByPos[fn])
	if err != nil || len(fns) != 6 {
		t.Fatalf("%v %v", fns, err)
	}
	for _, x := range fns {
		args := strings.TrimSuffix(strings.Repeat("NULL,", x.Args), ",")
		q := "SELECT * FROM " + x.Sig[:strings.Index(x.Sig, "(")] + "(" + args + ")"
		err := f.asUser(context.Background(), "H", func(tx pgx.Tx) error { _, err := tx.Exec(context.Background(), q); return err })
		if err == nil || !strings.Contains(err.Error(), "nur für den Dienst") {
			t.Errorf("%s: %v", x.Sig, err)
		}
	}
}

// Alarmziel und Wurzel kommen nur mit dem Betreiber dazu; danach geht die
// Probemeldung mit gültiger Signatur ans andere Programm.
func TestVerbundAlarmeNetz(t *testing.T) {
	f := verbundVorbereiten(t)
	ctx := context.Background()
	s, ts := settingsServer(t, Config{})
	alt, altF := vServer, f.srv
	vServer, f.srv = s, s
	eigen, _ := http.NewRequest(http.MethodGet, verbundEigen, nil)
	s.cfg.BaseURL = eigen.URL
	t.Cleanup(func() {
		vServer, f.srv = alt, altF
		f.exec(ctx, `UPDATE openwacht.settings SET trust_roots = NULL`)
		wurzeln.Set("")
		resetSettings(t)
	})
	var gueltig bool
	ziel := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gueltig = alarm.VerifyHookSignature(verbundWhsec, r.Header.Get("webhook-id"), r.Header.Get("webhook-timestamp"), r.Header.Get("webhook-signature"), b, time.Now(), time.Minute)
	}))
	defer ziel.Close()
	von := verbund.Party{Product: "openpforte", Name: "OpenPforte", URL: ziel.URL, Root: string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: ziel.Certificate().Raw}))}
	karte, err := verbund.NewCard(von)
	if err != nil {
		t.Fatal(err)
	}
	out, err := f.verbundCLI(t, karte, "antrag", "-art", "alarme-senden", "-karte")
	if err != nil {
		t.Fatal(err)
	}
	r, _ := verbund.ParseRequest(out, time.Now())
	h := verbundClient{loginOn(t, ts, "v_it")}
	e := verbundEintrag(r.ID, f.tenants["Unter"], nil, nil)
	e["netz"] = true
	if c, _ := h.do(http.MethodPost, vWeg+"/bestaetigen", verbundOK(freshCode(t, "v_it"), e)); c != http.StatusForbidden {
		t.Errorf("Alarmziel ohne Betreiber: %d", c)
	}
	setOperator(t, "v_it", true)
	if _, b := h.do(http.MethodGet, vWeg, nil); !strings.Contains(b, `"netz_fehlt":true`) {
		t.Error("fehlendes Alarmziel nicht gemeldet")
	}
	if c, b := h.do(http.MethodPost, vWeg+"/bestaetigen", verbundOK(freshCode(t, "v_it"), e)); c != http.StatusOK {
		t.Fatalf("%d %s", c, b)
	}
	if _, b := h.do(http.MethodGet, vWeg, nil); strings.Contains(b, `"netz_fehlt":true`) {
		t.Error("Alarmziel und Wurzel gelten nicht sofort")
	}
	// Ein Eingang auf fremder Adresse oder ein kaputter Schlüssel: kein Kanal.
	for name, g := range map[string]verbund.Secret{
		"fremde Adresse": {Value: verbundWhsec, Data: map[string]string{"eingang": "https://boese.example/x"}},
		"kein Schlüssel": {Value: "abc", Data: map[string]string{"eingang": ziel.URL + "/x"}},
	} {
		a, _ := r.Seal(von, g)
		if out, err := f.verbundCLI(t, a, "zustellen"); err == nil {
			t.Errorf("%s: %s", name, out)
		}
		f.exec(ctx, `UPDATE openwacht.verbund SET answer = NULL WHERE id = $1`, r.ID)
	}
	a, _ := r.Seal(von, verbund.Secret{Value: verbundWhsec, Data: map[string]string{"eingang": ziel.URL + "/api/ext/v1/eingang/" + newID()}})
	if out, err := f.verbundCLI(t, a, "zustellen"); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	if out, err := f.verbundCLI(t, nil, "pruefen", "-id", r.ID); err != nil || !strings.Contains(string(out), `"ok": true`) || !gueltig {
		t.Errorf("prüfen: %v %s, Signatur gültig: %v", err, out, gueltig)
	}
	ziel.Close()
	if out, err := f.verbundCLI(t, nil, "pruefen", "-id", r.ID); err != nil || !strings.Contains(string(out), `"ok": false`) {
		t.Errorf("Ausfall nicht gemeldet: %v %s", err, out)
	}
	// Von Hand gelöscht: Trennen geht trotzdem.
	f.exec(ctx, `DELETE FROM openwacht.alert_channels WHERE name LIKE '%(Verbund)'`)
	if c, b := h.do(http.MethodPost, vWeg+"/"+r.ID+"/trennen", nil); c != http.StatusNoContent {
		t.Errorf("trennen: %d %s", c, b)
	}
}

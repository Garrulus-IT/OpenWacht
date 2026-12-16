// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

// Netz durchsuchen (1.0.22, Wunsch des Betreibers): Ein Admin gibt einen
// Bereich an (z. B. 10.64.0.0/24). Die Zentrale pingt jede Adresse, fragt
// Antwortende nach ihrem DNS-Namen und, mit einem Zugangsprofil, per SNMP
// nach den Systemdaten. Die Liste zeigt nur Adressen, die noch kein Gerät
// haben; „Zum Monitoring hinzufügen“ legt das Gerät über die gewohnten Wege
// an (Gerät, SNMP-Abfrage mit dem Profil oder Ping).
//
// Grenzen (Leitprinzip 1 und Schutz des Netzes):
//   - nur Admins des Mandanten, Eintrag im Audit-Log
//   - nur Bereiche, die ganz in den freigegebenen Netzen des Mandanten liegen
//     (-check-netze bzw. Einstellungen und Netze des Mandanten)
//   - höchstens /16 (65 536 Adressen), nur IPv4; 64 Adressen gleichzeitig
//   - eine Suche je Person; Ergebnisse nur im Speicher, eine Stunde lang
//   - die Zentrale selbst, nicht der Sammler (Netze hinter einem Sammler
//     bleiben außen vor; ungeprüft, ob das für den Betreiber reicht)

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/garrulus-it/openwacht/internal/checks"
	"github.com/garrulus-it/openwacht/internal/snmp"
)

const (
	sucheHalten      = time.Hour
	sucheGleichzeit  = 64
	sucheMinPraefix  = 16
	suchePingTimeout = time.Second
	sucheSNMPBudget  = 3 * time.Second
	sucheDNSTimeout  = time.Second
)

// sucheSNMPPort: Port für SNMP (Variable für Tests mit einer Gegenstelle).
var sucheSNMPPort = 161

// sucheFund: eine Adresse, die geantwortet hat.
type sucheFund struct {
	Adresse      string   `json:"adresse"`
	Name         string   `json:"name"`          // Vorschlag: SNMP-Name, sonst DNS-Name, sonst die Adresse
	DNS          string   `json:"dns,omitempty"` // Name laut DNS (PTR)
	Ping         bool     `json:"ping"`
	PingMS       *float64 `json:"ping_ms,omitempty"`
	SNMP         bool     `json:"snmp"`
	Beschreibung string   `json:"beschreibung,omitempty"` // sysDescr
	SNMPName     string   `json:"snmp_name,omitempty"`    // sysName
	Standort     string   `json:"standort,omitempty"`     // sysLocation
	ObjektID     string   `json:"objekt_id,omitempty"`    // sysObjectID
	SNMPFehler   string   `json:"snmp_fehler,omitempty"`
}

type sucheAuftrag struct {
	id, tenant, user, bereich, profil string
	start                             time.Time
	gesamt                            int
	geprueft                          atomic.Int64
	cancel                            context.CancelFunc
	mu                                sync.Mutex
	fertig                            bool
	abgebrochen                       bool
	fehler                            string
	funde                             []sucheFund
}

type sucheSpeicher struct {
	mu   sync.Mutex
	list map[string]*sucheAuftrag
}

func (a *sucheSpeicher) neu(x *sucheAuftrag, now time.Time) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.list == nil {
		a.list = map[string]*sucheAuftrag{}
	}
	for id, y := range a.list {
		if now.Sub(y.start) > sucheHalten {
			if y.cancel != nil {
				y.cancel()
			}
			delete(a.list, id)
		}
	}
	for _, y := range a.list {
		y.mu.Lock()
		laeuft := !y.fertig
		y.mu.Unlock()
		if y.user == x.user && laeuft {
			return &apiError{http.StatusTooManyRequests, "Es läuft schon eine Suche. Bitte warten, bis sie fertig ist, oder sie abbrechen."}
		}
	}
	a.list[x.id] = x
	return nil
}

func (a *sucheSpeicher) holen(id, user string) *sucheAuftrag {
	a.mu.Lock()
	defer a.mu.Unlock()
	x := a.list[id]
	if x == nil || x.user != user {
		return nil // fremde Aufträge gibt es nicht
	}
	return x
}

// sucheBereich prüft den Bereich: IPv4, höchstens /16, ganz in den
// freigegebenen Netzen.
func sucheBereich(text string, guard *checks.Guard) (netip.Prefix, error) {
	text = strings.TrimSpace(text)
	if a, err := netip.ParseAddr(text); err == nil {
		text = a.String() + "/32"
	}
	p, err := netip.ParsePrefix(text)
	if err != nil || !p.Addr().Is4() {
		return p, badRequest("Bereich: IPv4-Netz wie 10.64.0.0/24 oder eine einzelne Adresse angeben.")
	}
	p = p.Masked()
	if p.Bits() < sucheMinPraefix {
		return p, badRequest(fmt.Sprintf("Bereich: höchstens /%d (65 536 Adressen). Größere Netze bitte in Teilen durchsuchen.", sucheMinPraefix))
	}
	if !prefixAllowed(p, guard) {
		return p, badRequest(fmt.Sprintf("Der Bereich %s liegt nicht ganz in den freigegebenen Netzen (%s).", p, netzText(guard)))
	}
	return p, nil
}

// prefixAllowed: Jede Adresse des Bereichs ist erlaubt (erste und letzte
// genügen nicht bei Ausnahmen, darum gegen die Netze selbst).
func prefixAllowed(p netip.Prefix, g *checks.Guard) bool {
	for _, n := range g.Networks() {
		if n.Bits() <= p.Bits() && n.Contains(p.Addr()) {
			// in einem freigegebenen Netz; Einschränkungen des Mandanten
			// prüft Allowed für Anfang und Ende (Ketten sind Präfixe)
			last := lastAddr(p)
			return g.Allowed(p.Addr()) && g.Allowed(last)
		}
	}
	return false
}

func netzText(g *checks.Guard) string {
	var out []string
	for _, n := range g.Networks() {
		out = append(out, n.String())
	}
	if len(out) == 0 {
		return "keine"
	}
	return strings.Join(out, ", ")
}

func lastAddr(p netip.Prefix) netip.Addr {
	b := p.Addr().As4()
	v := binary.BigEndian.Uint32(b[:]) | (uint32(1)<<(32-p.Bits()) - 1)
	binary.BigEndian.PutUint32(b[:], v)
	return netip.AddrFrom4(b)
}

// sucheAdressen: alle Adressen, ohne Netz- und Broadcastadresse (ab /30).
func sucheAdressen(p netip.Prefix) []netip.Addr {
	b := p.Addr().As4()
	first := binary.BigEndian.Uint32(b[:])
	n := uint32(1) << (32 - p.Bits())
	var out []netip.Addr
	for i := uint32(0); i < n; i++ {
		if n >= 4 && (i == 0 || i == n-1) {
			continue
		}
		var x [4]byte
		binary.BigEndian.PutUint32(x[:], first+i)
		out = append(out, netip.AddrFrom4(x))
	}
	return out
}

// handleSucheStart: POST /api/v1/mandanten/{id}/netzsuche
func (s *Server) handleSucheStart(w http.ResponseWriter, r *http.Request) {
	tid, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var in struct {
		Bereich string `json:"bereich"`
		Profil  string `json:"profil"` // SNMP-Zugangsprofil, leer = nur Ping und DNS
	}
	if !readJSON(w, r, &in) {
		return
	}
	if in.Profil != "" && !uuidPattern.MatchString(in.Profil) {
		writeError(w, http.StatusBadRequest, "Profil: ungültige ID.")
		return
	}
	user := sessionFrom(r.Context()).UserID
	s.handle(w, r, "netzsuche", func(ctx context.Context, tx pgx.Tx) (int, any, error) {
		var admin bool
		if err := tx.QueryRow(ctx, `SELECT $1::uuid IN (SELECT openwacht.admin_tenants())`, tid).Scan(&admin); err != nil {
			return 0, nil, err
		}
		if !admin {
			return 0, nil, &apiError{http.StatusForbidden, "Netze durchsuchen dürfen nur Admins des Mandanten."}
		}
		guard := s.guardFor(tid)
		p, err := sucheBereich(in.Bereich, guard)
		if err != nil {
			return 0, nil, err
		}
		var cfg *snmp.Config
		if in.Profil != "" {
			var id, ptenant, version string
			var a, pr *string
			var enc []byte
			err := tx.QueryRow(ctx, `SELECT id::text, tenant_id::text, version, v3_auth, v3_priv, secret_enc
				FROM openwacht.snmp_profile_secret_for_tenant($1, $2)`, in.Profil, tid).Scan(&id, &ptenant, &version, &a, &pr, &enc)
			if errors.Is(err, pgx.ErrNoRows) {
				return 0, nil, badRequest("Profil nicht verfügbar: Es muss zu diesem Mandanten oder einem darüber gehören.")
			}
			if err != nil {
				return 0, nil, err
			}
			sec, err := s.openProfile(id, ptenant, version, enc)
			if err != nil {
				return 0, nil, badRequest(err.Error() + ".")
			}
			c := snmpConfig(version, "", sucheSNMPPort, sec)
			cfg = &c
		}
		id, err := newUUID()
		if err != nil {
			return 0, nil, err
		}
		adressen := sucheAdressen(p)
		job := &sucheAuftrag{id: id, tenant: tid, user: user, bereich: p.String(), profil: in.Profil, start: s.now(),
			gesamt: len(adressen)}
		if err := s.suche.neu(job, s.now()); err != nil {
			return 0, nil, err
		}
		if err := audit(ctx, tx, &tid, "netz.durchsucht", map[string]any{"bereich": p.String(), "adressen": len(adressen),
			"snmp": in.Profil != "", "profil": in.Profil}); err != nil {
			s.suche.mu.Lock()
			delete(s.suche.list, id)
			s.suche.mu.Unlock()
			return 0, nil, err
		}
		jctx, cancel := context.WithTimeout(context.Background(), sucheHalten)
		job.cancel = cancel
		go s.runSuche(jctx, job, adressen, guard, cfg)
		return http.StatusAccepted, map[string]any{"auftrag": id, "bereich": p.String(), "gesamt": len(adressen)}, nil
	})
}

// runSuche arbeitet die Adressen ab (höchstens sucheGleichzeit zugleich).
func (s *Server) runSuche(ctx context.Context, job *sucheAuftrag, adressen []netip.Addr, guard *checks.Guard, cfg *snmp.Config) {
	defer job.cancel()
	runner := *s.checker
	runner.Guard = guard
	var client *snmp.Client
	if cfg != nil {
		c := *s.snmpFor(job.tenant)
		c.Guard = guard
		c.Budget = sucheSNMPBudget
		client = &c
	}
	resolver := &net.Resolver{}
	work := make(chan netip.Addr)
	var wg sync.WaitGroup
	for range min(sucheGleichzeit, len(adressen)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for a := range work {
				if f, ok := s.sucheAdresse(ctx, a, &runner, client, cfg, resolver); ok {
					job.mu.Lock()
					job.funde = append(job.funde, f)
					job.mu.Unlock()
				}
				job.geprueft.Add(1)
			}
		}()
	}
	for _, a := range adressen {
		if ctx.Err() != nil {
			break
		}
		work <- a
	}
	close(work)
	wg.Wait()
	job.mu.Lock()
	job.fertig = true
	if ctx.Err() != nil && !job.abgebrochen {
		job.fehler = "Zeitlimit erreicht; die Liste ist unvollständig."
	}
	slices.SortFunc(job.funde, func(a, b sucheFund) int {
		return netip.MustParseAddr(a.Adresse).Compare(netip.MustParseAddr(b.Adresse))
	})
	n := len(job.funde)
	job.mu.Unlock()
	slog.Info("Netzsuche fertig", "bereich", job.bereich, "adressen", len(adressen), "funde", n)
}

// sucheAdresse: Ping, bei Antwort DNS und (mit Profil) SNMP. Ohne Ping-Antwort
// versucht sie SNMP trotzdem, wenn ein Profil gewählt ist (viele Geräte
// beantworten keinen Ping), aber nur mit kurzem Budget.
func (s *Server) sucheAdresse(ctx context.Context, a netip.Addr, runner *checks.Runner, client *snmp.Client, cfg *snmp.Config,
	resolver *net.Resolver) (sucheFund, bool) {
	f := sucheFund{Adresse: a.String()}
	res := runner.Run(ctx, "ping", checks.Spec{Host: a.String(), Count: 1, TimeoutSec: int(suchePingTimeout / time.Second)})
	if res.Status == checks.OK || res.Status == checks.Warn {
		f.Ping = true
		if res.Latency > 0 {
			v := float64(res.Latency.Microseconds()) / 1000
			f.PingMS = &v
		}
	}
	if client != nil {
		c := *cfg
		c.Host = a.String()
		sys, err := client.Probe(ctx, c)
		if err == nil {
			f.SNMP = true
			f.SNMPName = snmp.CleanText([]byte(sys.Name), 100)
			f.Beschreibung = snmp.CleanText([]byte(sys.Descr), 200)
			f.Standort = snmp.CleanText([]byte(sys.Location), 100)
			f.ObjektID = sys.ObjectID
		} else if f.Ping {
			f.SNMPFehler = clipRunes(err.Error(), 120)
		}
	}
	if !f.Ping && !f.SNMP {
		return f, false
	}
	dctx, cancel := context.WithTimeout(ctx, sucheDNSTimeout)
	if names, err := resolver.LookupAddr(dctx, a.String()); err == nil && len(names) > 0 {
		f.DNS = strings.TrimSuffix(snmp.CleanText([]byte(names[0]), 200), ".")
	}
	cancel()
	switch {
	case f.SNMPName != "":
		f.Name = f.SNMPName
	case f.DNS != "":
		f.Name, _, _ = strings.Cut(f.DNS, ".")
	default:
		f.Name = f.Adresse
	}
	return f, true
}

// handleSucheStand: GET /api/v1/netzsuche/{auftrag}. Adressen, die schon zu
// einem sichtbaren Gerät gehören, fallen heraus (auch solche, die während
// der Suche hinzugefügt wurden).
func (s *Server) handleSucheStand(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "auftrag")
	if !ok {
		return
	}
	job := s.suche.holen(id, sessionFrom(r.Context()).UserID)
	if job == nil {
		writeError(w, http.StatusNotFound, "Suche nicht gefunden (Ergebnisse gibt es eine Stunde lang).")
		return
	}
	job.mu.Lock()
	funde := slices.Clone(job.funde)
	fertig, fehler, abgebrochen := job.fertig, job.fehler, job.abgebrochen
	job.mu.Unlock()
	s.handle(w, r, "netzsuche stand", func(ctx context.Context, tx pgx.Tx) (int, any, error) {
		rows, err := tx.Query(ctx, `SELECT address FROM openwacht.devices WHERE address IS NOT NULL
			UNION SELECT host FROM openwacht.snmp_sources`)
		if err != nil {
			return 0, nil, err
		}
		known, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return 0, nil, err
		}
		have := map[string]bool{}
		for _, k := range known {
			have[strings.ToLower(k)] = true
		}
		out := make([]sucheFund, 0, len(funde))
		bekannt := 0
		for _, f := range funde {
			if have[f.Adresse] || f.DNS != "" && have[strings.ToLower(f.DNS)] {
				bekannt++
				continue
			}
			out = append(out, f)
		}
		return http.StatusOK, map[string]any{"auftrag": job.id, "mandant_id": job.tenant, "bereich": job.bereich,
			"profil": job.profil, "gesamt": job.gesamt, "geprueft": job.geprueft.Load(), "fertig": fertig,
			"abgebrochen": abgebrochen, "fehler": fehler, "funde": out, "bekannt": bekannt}, nil
	})
}

// handleSucheAbbrechen: DELETE /api/v1/netzsuche/{auftrag}
func (s *Server) handleSucheAbbrechen(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "auftrag")
	if !ok {
		return
	}
	job := s.suche.holen(id, sessionFrom(r.Context()).UserID)
	if job == nil {
		writeError(w, http.StatusNotFound, "Suche nicht gefunden.")
		return
	}
	job.mu.Lock()
	job.abgebrochen = true
	job.mu.Unlock()
	job.cancel()
	w.WriteHeader(http.StatusNoContent)
}

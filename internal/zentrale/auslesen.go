// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

// OIDs auslesen (1.0.16): Ein Admin liest einen Teilbaum eines SNMP-Geräts
// (Standard: private OIDs der Hersteller) und bekommt ihn als Textdatei.
// Fragt die Zentrale das Gerät selbst ab, liest sie sofort; fragt ein
// Sammler ab, holt dieser den Auftrag mit der Geräteliste ab und schickt das
// Ergebnis zurück. Aufträge und Ergebnisse liegen nur im Speicher der
// Zentrale (eine Stunde), nie in der Datenbank: Die Datei kann vertrauliche
// Werte des Geräts enthalten.

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/garrulus-it/openwacht/internal/agentproto"
	"github.com/garrulus-it/openwacht/internal/snmp"
)

const (
	auslesenHalten    = time.Hour
	auslesenWarten    = 10 * time.Minute // so lange wartet ein Auftrag auf den Sammler
	auslesenProPerson = 3                // gleichzeitig offene Aufträge je Person
)

type auslesenAuftrag struct {
	id, quelle, geraet, name, tenant, user, basis string
	sammler                                       string // Agent-ID, leer = Zentrale
	start, ende                                   time.Time
	fertig, abgeholt                              bool
	fehler                                        string
	datei                                         []byte
}

type auslesenSpeicher struct {
	mu   sync.Mutex
	list map[string]*auslesenAuftrag
}

func (a *auslesenSpeicher) aufraeumen(now time.Time) {
	for id, x := range a.list {
		if now.Sub(x.start) > auslesenHalten {
			delete(a.list, id)
		}
	}
}

func (a *auslesenSpeicher) neu(x *auslesenAuftrag, now time.Time) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.list == nil {
		a.list = map[string]*auslesenAuftrag{}
	}
	a.aufraeumen(now)
	offen := 0
	for _, y := range a.list {
		if y.user == x.user && !y.fertig {
			offen++
		}
	}
	if offen >= auslesenProPerson {
		return &apiError{http.StatusTooManyRequests, "Es laufen schon drei Auslesungen. Bitte warten, bis eine fertig ist."}
	}
	a.list[x.id] = x
	return nil
}

func (a *auslesenSpeicher) holen(id string) (auslesenAuftrag, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	x, ok := a.list[id]
	if !ok {
		return auslesenAuftrag{}, false
	}
	return *x, true
}

func (a *auslesenSpeicher) fertig(id string, datei []byte, fehler string, now time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if x, ok := a.list[id]; ok && !x.fertig {
		x.fertig, x.datei, x.fehler, x.ende = true, datei, fehler, now
	}
}

// fuerSammler: offene Aufträge für die Quellen eines Sammlers; abgeholte
// werden markiert (sie kommen trotzdem weiter mit, bis ein Ergebnis da ist,
// falls der Sammler neu startet).
func (a *auslesenSpeicher) fuerSammler(agent string, now time.Time) []agentproto.CollectorAuslesen {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []agentproto.CollectorAuslesen
	for _, x := range a.list {
		if x.sammler == agent && !x.fertig {
			if now.Sub(x.start) > auslesenWarten {
				x.fertig, x.fehler, x.ende = true, "Der Sammler hat den Auftrag nicht rechtzeitig erledigt (läuft er, und ist er ab 1.0.16?).", now
				continue
			}
			x.abgeholt = true
			out = append(out, agentproto.CollectorAuslesen{ID: x.id, Quelle: x.quelle, Basis: x.basis})
		}
	}
	return out
}

func auslesenKopf(x *auslesenAuftrag, sys *snmp.System, now time.Time) []string {
	k := []string{
		"OpenWacht: OIDs ausgelesen",
		"Gerät: " + x.name,
		"Teilbaum: " + x.basis,
		"Zeit: " + now.UTC().Format(time.RFC3339),
	}
	if x.sammler != "" {
		k = append(k, "Gelesen vom Sammler")
	}
	if sys != nil {
		k = append(k, "sysDescr: "+sys.Descr, "sysObjectID: "+sys.ObjectID)
	}
	return append(k, "Achtung: Die Datei kann vertrauliche Werte des Geräts enthalten.")
}

// POST /api/v1/geraete/{id}/snmp/auslesen {"basis": "1.3.6.1.4.1.2356"}
func (s *Server) handleSNMPAuslesen(w http.ResponseWriter, r *http.Request) {
	deviceID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var in struct {
		Basis string `json:"basis"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	in.Basis = strings.TrimPrefix(strings.TrimSpace(in.Basis), ".")
	if in.Basis == "" {
		in.Basis = snmp.AuslesenStandard
	}
	if err := snmp.GueltigeBasis(in.Basis); err != nil {
		writeError(w, http.StatusBadRequest, err.Error()+".")
		return
	}
	sess := sessionFrom(r.Context())
	ctx := r.Context()
	x := &auslesenAuftrag{geraet: deviceID, user: sess.UserID, basis: in.Basis, start: s.now()}
	var cfg snmp.Config
	err := s.withUser(ctx, sess.UserID, func(tx pgx.Tx) error {
		var admin bool
		var host string
		var port int
		var collector *string
		err := tx.QueryRow(ctx, `SELECT s.id::text, d.tenant_id::text, d.name, d.tenant_id IN (SELECT openwacht.admin_tenants()),
				s.host, s.port, s.collector_id::text
			FROM openwacht.devices d JOIN openwacht.snmp_sources s ON s.device_id = d.id WHERE d.id = $1`, deviceID).
			Scan(&x.quelle, &x.tenant, &x.name, &admin, &host, &port, &collector)
		if errors.Is(err, pgx.ErrNoRows) {
			return &apiError{http.StatusNotFound, "Das Gerät hat keine SNMP-Abfrage."}
		}
		if err != nil {
			return err
		}
		if !admin {
			return &apiError{http.StatusForbidden, "OIDs auslesen dürfen nur Admins."}
		}
		if collector != nil {
			x.sammler = *collector
		} else {
			var id, version string
			var enc []byte
			if err := tx.QueryRow(ctx, `SELECT id::text, version, secret_enc FROM openwacht.snmp_secret_for_admin($1, $2, $3)`,
				deviceID, host, port).Scan(&id, &version, &enc); err != nil {
				return err
			}
			sec, err := s.openSNMP(id, x.tenant, host, port, version, enc)
			if err != nil {
				return badRequest(err.Error() + ".")
			}
			cfg = snmpConfig(version, host, port, sec)
		}
		return audit(ctx, tx, &x.tenant, "snmp.ausgelesen", map[string]any{"geraet": deviceID, "teilbaum": in.Basis,
			"sammler": x.sammler != ""})
	})
	if err != nil {
		writeDBError(w, "snmp auslesen", err)
		return
	}
	if x.id, err = newUUID(); err != nil {
		internalError(w, "uuid", err)
		return
	}
	if err := s.auslesen.neu(x, s.now()); err != nil {
		writeDBError(w, "snmp auslesen", err)
		return
	}
	// Antwort vor dem Start bauen: Danach ändert der Hintergrund den Auftrag.
	out := auslesenOut(x)
	if x.sammler == "" {
		// Von der Zentrale aus: im Hintergrund, die Oberfläche fragt nach.
		go s.auslesenDirekt(*x, cfg)
	}
	writeJSON(w, http.StatusAccepted, out)
}

func (s *Server) auslesenDirekt(x auslesenAuftrag, cfg snmp.Config) {
	ctx := context.Background()
	c := s.snmpFor(x.tenant)
	var sys *snmp.System
	if v, err := c.Probe(ctx, cfg); err == nil {
		sys = &v
	}
	zeilen, gekuerzt, err := c.Auslesen(ctx, cfg, x.basis)
	if err != nil {
		s.auslesen.fertig(x.id, nil, clipRunes(err.Error(), 300), s.now())
		return
	}
	s.auslesen.fertig(x.id, snmp.AuslesenText(auslesenKopf(&x, sys, s.now()), zeilen, gekuerzt), "", s.now())
}

func auslesenOut(x *auslesenAuftrag) map[string]any {
	out := map[string]any{"id": x.id, "teilbaum": x.basis, "fertig": x.fertig, "sammler": x.sammler != ""}
	if x.fehler != "" {
		out["fehler"] = x.fehler
	}
	if x.fertig && x.fehler == "" {
		out["zeilen"] = strings.Count(string(x.datei), "\n.")
		if strings.HasPrefix(string(x.datei), ".") {
			out["zeilen"] = out["zeilen"].(int) + 1
		}
	}
	return out
}

// auslesenFuer: den Auftrag nur seiner Person zeigen (Admins des Mandanten
// prüft die Zentrale beim Anlegen; das Ergebnis gehört der Person).
func (s *Server) auslesenFuer(w http.ResponseWriter, r *http.Request) (auslesenAuftrag, bool) {
	deviceID, ok := pathID(w, r, "id")
	if !ok {
		return auslesenAuftrag{}, false
	}
	x, ok := s.auslesen.holen(r.PathValue("auftrag"))
	if !ok || x.geraet != deviceID || x.user != sessionFrom(r.Context()).UserID {
		writeError(w, http.StatusNotFound, "Auftrag nicht gefunden (Ergebnisse bleiben eine Stunde).")
		return auslesenAuftrag{}, false
	}
	return x, true
}

// GET /api/v1/geraete/{id}/snmp/auslesen/{auftrag}
func (s *Server) handleSNMPAuslesenStand(w http.ResponseWriter, r *http.Request) {
	if x, ok := s.auslesenFuer(w, r); ok {
		writeJSON(w, http.StatusOK, auslesenOut(&x))
	}
}

var dateiNameZeichen = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// GET /api/v1/geraete/{id}/snmp/auslesen/{auftrag}/datei
func (s *Server) handleSNMPAuslesenDatei(w http.ResponseWriter, r *http.Request) {
	x, ok := s.auslesenFuer(w, r)
	if !ok {
		return
	}
	if !x.fertig || x.fehler != "" {
		writeError(w, http.StatusConflict, "Noch kein Ergebnis.")
		return
	}
	name := strings.Trim(dateiNameZeichen.ReplaceAllString(x.name, "-"), "-")
	if name == "" {
		name = "geraet"
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="oids_%s_%s.txt"`, clipRunes(name, 60), x.basis))
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(x.datei)
}

// POST /agent/v1/sammler/auslesen: Ergebnis eines Sammlers.
func (s *Server) handleCollectorAuslesen(w http.ResponseWriter, r *http.Request) {
	ident := r.Context().Value(agentKey).(agentIdentity)
	var in agentproto.CollectorAuslesenErgebnis
	if !readAgentJSON(w, r, agentproto.MaxCollectorAuslesenBytes, &in) {
		return
	}
	x, ok := s.auslesen.holen(in.ID)
	if !ok || x.sammler != ident.ID || x.quelle != in.Quelle || x.fertig {
		writeError(w, http.StatusNotFound, "Auftrag unbekannt.")
		return
	}
	// Der Sammler muss die Quelle noch abfragen (Zertifikat und Zuordnung).
	var tenant string
	var revision int
	var prev []byte
	err := s.pool.QueryRow(r.Context(), `SELECT tenant_id::text, revision, snapshot FROM openwacht.collector_source($1, $2, $3)`,
		ident.ID, ident.Serial, in.Quelle).Scan(&tenant, &revision, &prev)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Das Gerät ist diesem Sammler nicht zugewiesen.")
		return
	}
	if err != nil {
		internalError(w, "collector_source", err)
		return
	}
	if in.Fehler != "" {
		s.auslesen.fertig(x.id, nil, "Sammler: "+clipRunes(in.Fehler, 300), s.now())
		w.WriteHeader(http.StatusNoContent)
		return
	}
	zeilen := make([]snmp.AuslesenZeile, 0, len(in.Zeilen))
	for _, z := range in.Zeilen {
		if len(zeilen) >= snmp.MaxAuslesenZeilen || !strings.HasPrefix(z.OID, x.basis+".") || len(z.OID) > 400 ||
			len(z.Typ) > 20 || len(z.Wert) > 4200 {
			in.Gekuerzt = true
			continue
		}
		zeilen = append(zeilen, snmp.AuslesenZeile{OID: z.OID, Typ: z.Typ, Wert: z.Wert})
	}
	var sys *snmp.System
	if in.System != nil {
		sys = &snmp.System{Descr: clipRunes(in.System.Descr, 300), ObjectID: clipRunes(in.System.ObjectID, 200)}
	}
	s.auslesen.fertig(x.id, snmp.AuslesenText(auslesenKopf(&x, sys, s.now()), zeilen, in.Gekuerzt), "", s.now())
	slog.Info("Sammler: OIDs ausgelesen", "agent", ident.ID, "quelle", in.Quelle, "zeilen", len(zeilen))
	w.WriteHeader(http.StatusNoContent)
}

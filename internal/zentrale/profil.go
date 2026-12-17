// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

// Eigenes Profil (1.0.23): Telefon, Mobil, Funktion, Abteilung, Zeitzone und
// Layout der Alarm-Mails pflegt jeder Benutzer selbst (Migration 0089).
// Telefon, Funktion und Abteilung sehen alle, die den Benutzer sehen; die
// Mobilnummer nur er selbst und der SMS-Versand.

import (
	"context"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/garrulus-it/openwacht/internal/alarm"
)

var phonePattern = regexp.MustCompile(`^\+?[0-9][0-9 /()-]{2,29}$`)

type profilOut struct {
	Anzeigename       string  `json:"anzeigename"`
	Email             string  `json:"email"`
	Quelle            string  `json:"quelle"`
	NameAenderbar     bool    `json:"anzeigename_aenderbar"`
	Telefon           *string `json:"telefon"`
	Mobil             *string `json:"mobil"`
	Funktion          *string `json:"funktion"`
	Abteilung         *string `json:"abteilung"`
	Zeitzone          *string `json:"zeitzone"`
	MailLayout        *string `json:"mail_layout"`
	MailLayoutVorgabe string  `json:"mail_layout_vorgabe"`
	ZeitzoneVorgabe   string  `json:"zeitzone_vorgabe"`
}

func (s *Server) readProfile(ctx context.Context, tx pgx.Tx) (profilOut, error) {
	var p profilOut
	err := tx.QueryRow(ctx, `SELECT display_name, email, auth_source, phone, mobile, job_title, department, time_zone, mail_layout,
		openwacht.tenant_mail_layout((SELECT tenant_id FROM openwacht.users WHERE id = openwacht.current_user_id()))
		FROM openwacht.my_profile()`).
		Scan(&p.Anzeigename, &p.Email, &p.Quelle, &p.Telefon, &p.Mobil, &p.Funktion, &p.Abteilung, &p.Zeitzone, &p.MailLayout,
			&p.MailLayoutVorgabe)
	p.NameAenderbar = p.Quelle == "lokal"
	p.ZeitzoneVorgabe = s.mailZone().String()
	return p, err
}

func (s *Server) handleProfileGet(w http.ResponseWriter, r *http.Request) {
	if sessionFrom(r.Context()).APIToken {
		writeError(w, http.StatusForbidden, "Mit einem API-Token nicht möglich.")
		return
	}
	s.handle(w, r, "profil", func(ctx context.Context, tx pgx.Tx) (int, any, error) {
		p, err := s.readProfile(ctx, tx)
		if err == pgx.ErrNoRows {
			return 0, nil, &apiError{http.StatusForbidden, "Dieses Konto hat kein Profil."}
		}
		return http.StatusOK, p, err
	})
}

// optText: leer heißt entfernen; sonst eine Zeile ohne Steuerzeichen.
func optText(v string, max int, feld string) (*string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(v) > max || strings.ContainsFunc(v, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
		return nil, badRequest(feld + ": höchstens " + strconv.Itoa(max) + " Zeichen, ohne Zeilenumbrüche.")
	}
	return &v, nil
}

func (s *Server) handleProfilePut(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Anzeigename string `json:"anzeigename"`
		Telefon     string `json:"telefon"`
		Mobil       string `json:"mobil"`
		Funktion    string `json:"funktion"`
		Abteilung   string `json:"abteilung"`
		Zeitzone    string `json:"zeitzone"`
		MailLayout  string `json:"mail_layout"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if sessionFrom(r.Context()).APIToken {
		writeError(w, http.StatusForbidden, "Mit einem API-Token nicht möglich.")
		return
	}
	fail := func(err error) {
		if e, ok := err.(*apiError); ok {
			writeError(w, e.status, e.msg)
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
	}
	var name *string
	if strings.TrimSpace(in.Anzeigename) != "" {
		n, err := cleanName(in.Anzeigename)
		if err != nil {
			fail(err)
			return
		}
		name = &n
	}
	var phone *string
	if t := strings.TrimSpace(in.Telefon); t != "" {
		if !phonePattern.MatchString(t) {
			writeError(w, http.StatusBadRequest, "Telefon bitte nur mit Ziffern, Leerzeichen und + / ( ) -, z. B. +49 30 1234-567.")
			return
		}
		phone = &t
	}
	var mobile *string
	if strings.TrimSpace(in.Mobil) != "" {
		n, ok := alarm.NormalizeMobile(in.Mobil)
		if !ok {
			writeError(w, http.StatusBadRequest, "Mobilnummer bitte international (z. B. +49 170 1234567) oder als 0170 1234567.")
			return
		}
		mobile = &n
	}
	job, err := optText(in.Funktion, 100, "Funktion")
	if err != nil {
		fail(err)
		return
	}
	dep, err := optText(in.Abteilung, 100, "Abteilung")
	if err != nil {
		fail(err)
		return
	}
	var zone *string
	if z := strings.TrimSpace(in.Zeitzone); z != "" {
		if _, err := time.LoadLocation(z); err != nil || z == "Local" || len(z) > 64 {
			writeError(w, http.StatusBadRequest, "Unbekannte Zeitzone.")
			return
		}
		zone = &z
	}
	var layout *string
	if l := strings.TrimSpace(in.MailLayout); l != "" {
		if !alarm.ValidLayout(l) {
			writeError(w, http.StatusBadRequest, "Unbekanntes Layout der Alarm-Mails.")
			return
		}
		layout = &l
	}
	s.handle(w, r, "profil", func(ctx context.Context, tx pgx.Tx) (int, any, error) {
		before, err := s.readProfile(ctx, tx)
		if err != nil {
			return 0, nil, err
		}
		if _, err := tx.Exec(ctx, `SELECT openwacht.set_my_profile($1, $2, $3, $4, $5, $6)`,
			name, phone, job, dep, zone, layout); err != nil {
			return 0, nil, err
		}
		if !strPtrEqual(before.Mobil, mobile) {
			if _, err := tx.Exec(ctx, `SELECT openwacht.set_alert_mobile($1)`, mobile); err != nil {
				return 0, nil, err
			}
		}
		var home string
		if err := tx.QueryRow(ctx, `SELECT tenant_id::text FROM openwacht.users WHERE id = openwacht.current_user_id()`).Scan(&home); err != nil {
			return 0, nil, err
		}
		// Im Audit nur, welche Felder sich geändert haben, keine Werte.
		var changed []string
		for _, c := range []struct {
			name string
			a, b *string
		}{{"telefon", before.Telefon, phone}, {"mobil", before.Mobil, mobile}, {"funktion", before.Funktion, job},
			{"abteilung", before.Abteilung, dep}, {"zeitzone", before.Zeitzone, zone}, {"mail_layout", before.MailLayout, layout}} {
			if !strPtrEqual(c.a, c.b) {
				changed = append(changed, c.name)
			}
		}
		if name != nil && before.NameAenderbar && *name != before.Anzeigename {
			changed = append(changed, "anzeigename")
		}
		if len(changed) > 0 {
			if err := audit(ctx, tx, &home, "konto.profil", map[string]any{"felder": changed}); err != nil {
				return 0, nil, err
			}
		}
		p, err := s.readProfile(ctx, tx)
		return http.StatusOK, p, err
	})
}

func strPtrEqual(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

// handleTenantMailLayout: Vorgabe des Mandanten setzen (Admins; "" = erben).
func (s *Server) handleTenantMailLayoutPut(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var in struct {
		Layout string `json:"layout"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	var layout *string
	if in.Layout != "" {
		if !alarm.ValidLayout(in.Layout) {
			writeError(w, http.StatusBadRequest, "Unbekanntes Layout der Alarm-Mails.")
			return
		}
		layout = &in.Layout
	}
	s.handle(w, r, "mail-layout", func(ctx context.Context, tx pgx.Tx) (int, any, error) {
		if _, err := tx.Exec(ctx, `SELECT openwacht.set_tenant_mail_layout($1, $2)`, id, layout); err != nil {
			return 0, nil, err
		}
		if err := audit(ctx, tx, &id, "mandant.mail_layout", map[string]any{"layout": in.Layout}); err != nil {
			return 0, nil, err
		}
		return s.tenantMailLayout(ctx, tx, id)
	})
}

func (s *Server) handleTenantMailLayoutGet(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	s.handle(w, r, "mail-layout", func(ctx context.Context, tx pgx.Tx) (int, any, error) {
		return s.tenantMailLayout(ctx, tx, id)
	})
}

func (s *Server) tenantMailLayout(ctx context.Context, tx pgx.Tx, id string) (int, any, error) {
	var own *string
	var eff string
	err := tx.QueryRow(ctx, `SELECT mail_layout, openwacht.tenant_mail_layout(id) FROM openwacht.tenants WHERE id = $1`, id).
		Scan(&own, &eff)
	if err == pgx.ErrNoRows {
		return 0, nil, &apiError{http.StatusNotFound, "Mandant nicht gefunden."}
	}
	return http.StatusOK, map[string]any{"layout": own, "wirksam": eff, "layouts": alarm.Layouts()}, err
}

// handleMailPreview: Beispiel-Mail in einem Layout, für die Vorschau in der
// Oberfläche (HTML, ohne Anhänge; der Graph ist ein Platzhalter).
func (s *Server) handleMailPreview(w http.ResponseWriter, r *http.Request) {
	l := r.URL.Query().Get("layout")
	if !alarm.ValidLayout(l) {
		writeError(w, http.StatusBadRequest, "Unbekanntes Layout der Alarm-Mails.")
		return
	}
	m := alarm.PreviewMail(l, s.now(), s.mailZone())
	writeJSON(w, http.StatusOK, map[string]any{"betreff": m.Subject, "html": m.HTML, "text": m.Text})
}

// handleMailPreviewHTML: dieselbe Vorschau als Seite für ein iframe in der
// Oberfläche. Eigene CSP: nur Inline-Stile, nichts nachladen, nur von der
// eigenen Oberfläche einzubetten, abgeschottet (sandbox).
func (s *Server) handleMailPreviewHTML(w http.ResponseWriter, r *http.Request) {
	l := r.URL.Query().Get("layout")
	if !alarm.ValidLayout(l) || l == "text" {
		writeError(w, http.StatusBadRequest, "Unbekanntes Layout der Alarm-Mails.")
		return
	}
	m := alarm.PreviewMail(l, s.now(), s.mailZone())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'self'; sandbox")
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Write([]byte(m.HTML))
}

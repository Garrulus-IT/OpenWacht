// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

// Betriebsart und eigene Wurzeln im Browser (1.0.18, Einstellungen ›
// Installation), wie in OpenPforte 0.20.0.
//
// Betriebsart: HTTPS durch die Zentrale (Vorgabe seit Etappe 21a) oder
// hinter einem Reverse Proxy mit öffentlicher Adresse, Adresse zum Lauschen
// und den Netzen der vertrauten Proxies. Bisher ging das nur über die
// Startoptionen (-basis-url, -adresse auf Loopback, -proxy); die gehen
// weiterhin vor. Der Agent-Port (8444, TLS mit Client-Zertifikaten) und der
// Trap-Dienst (162/udp) bleiben in beiden Betriebsarten direkt erreichbar:
// Ein Reverse Proxy kann die Client-Zertifikate der Agents nicht prüfen.

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/garrulus-it/openwacht/internal/wurzeln"
)

// Betrieb ist die gespeicherte Betriebsart; leere ProxyURL = HTTPS durch die
// Zentrale.
type Betrieb struct {
	ProxyURL         string   `json:"proxy_url"`
	ProxyAdresse     string   `json:"proxy_adresse"`
	VertrauteProxies []string `json:"vertraute_proxies"`
}

// ReadBetrieb liest die Betriebsart (App-Rolle, beim Start).
func ReadBetrieb(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}) (Betrieb, error) {
	var b Betrieb
	var u, a *string
	err := q.QueryRow(ctx, `SELECT proxy_url, proxy_adresse, vertraute_proxies FROM openwacht.runtime_betrieb()`).Scan(&u, &a, &b.VertrauteProxies)
	if u != nil {
		b.ProxyURL = *u
	}
	if a != nil {
		b.ProxyAdresse = *a
	}
	return b, err
}

// ProxyNetze: vertraute Proxies als Netze (ungültige Einträge fallen weg,
// die Datenbank nimmt nur cidr an).
func (b Betrieb) ProxyNetze() []netip.Prefix {
	var out []netip.Prefix
	for _, n := range b.VertrauteProxies {
		if p, err := netip.ParsePrefix(n); err == nil {
			out = append(out, p.Masked())
		} else if a, err := netip.ParseAddr(n); err == nil {
			out = append(out, netip.PrefixFrom(a, a.BitLen()))
		}
	}
	return out
}

// LoadTrustRoots übernimmt die eigenen Wurzeln aus der Datenbank (beim Start
// und nach dem Speichern).
func LoadTrustRoots(ctx context.Context, pool *pgxpool.Pool) error {
	var pem *string
	if err := pool.QueryRow(ctx, `SELECT openwacht.trust_roots()`).Scan(&pem); err != nil {
		return err
	}
	if pem == nil {
		return wurzeln.Set("")
	}
	return wurzeln.Set(*pem)
}

func (s *Server) handleBetriebGet(w http.ResponseWriter, r *http.Request) {
	s.handle(w, r, "einstellungen betriebsart", func(ctx context.Context, tx pgx.Tx) (int, any, error) {
		if err := requireOperator(ctx, tx); err != nil {
			return 0, nil, err
		}
		var b Betrieb
		var u, a *string
		if err := tx.QueryRow(ctx, `SELECT proxy_url, proxy_adresse, vertraute_proxies FROM openwacht.runtime_betrieb()`).
			Scan(&u, &a, &b.VertrauteProxies); err != nil {
			return 0, nil, err
		}
		if u != nil {
			b.ProxyURL = *u
		}
		if a != nil {
			b.ProxyAdresse = *a
		}
		art := "proxy"
		if s.https != nil {
			art = "eigenes-https"
		}
		return http.StatusOK, map[string]any{"art": art, "aus_startoptionen": s.cfg.ModeFromStartOptions, "gespeichert": b,
			"adresse": s.cfg.BaseURL.String(), "neustart_moeglich": s.cfg.Restart != nil, "container": s.cfg.Container}, nil
	})
}

// handleBetriebPut ändert die Betriebsart, nur mit frischem Code. Leere
// proxy_url heißt HTTPS durch die Zentrale. Die Zentrale startet danach neu
// (unter systemd und im Container).
func (s *Server) handleBetriebPut(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Betrieb
		Code string `json:"code"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	fail := func(err error) { writeDBError(w, "einstellungen betriebsart", err) }
	if err := s.withUser(r.Context(), sessionFrom(r.Context()).UserID, func(tx pgx.Tx) error {
		return requireOperator(r.Context(), tx)
	}); err != nil {
		fail(err)
		return
	}
	in.ProxyURL = strings.TrimRight(strings.TrimSpace(in.ProxyURL), "/")
	in.ProxyAdresse = strings.TrimSpace(in.ProxyAdresse)
	if in.ProxyURL != "" {
		if err := CheckProxyURL(in.ProxyURL); err != nil {
			fail(badRequest(err.Error()))
			return
		}
		if in.ProxyAdresse == "" {
			in.ProxyAdresse = "127.0.0.1:8080"
			if s.cfg.Container {
				in.ProxyAdresse = ":8080"
			}
		}
		if err := CheckProxyListen(in.ProxyURL, in.ProxyAdresse, s.cfg.Container); err != nil {
			fail(badRequest(err.Error()))
			return
		}
	} else {
		in.ProxyAdresse = ""
	}
	nets, err := ParseTrustedProxies(in.VertrauteProxies)
	if err != nil {
		fail(badRequest(err.Error()))
		return
	}
	if err := s.confirmCode(r, in.Code); err != nil {
		fail(err)
		return
	}
	txt := make([]string, len(nets))
	for i, n := range nets {
		txt[i] = n.String()
	}
	restart := s.cfg.Restart != nil && !s.cfg.ModeFromStartOptions
	saved := false
	s.handle(w, r, "einstellungen betriebsart", func(ctx context.Context, tx pgx.Tx) (int, any, error) {
		if _, err := tx.Exec(ctx, `SELECT openwacht.install_set_betrieb($1, $2, $3::cidr[])`, in.ProxyURL, in.ProxyAdresse, txt); err != nil {
			return 0, nil, err
		}
		saved = true
		return http.StatusOK, map[string]any{"neustart": restart}, nil
	})
	if saved && restart {
		slog.Info("Betriebsart geändert, Zentrale startet neu")
		time.AfterFunc(time.Second, s.cfg.Restart)
	}
}

// CheckProxyURL: öffentliche Adresse des Reverse Proxys, https:// (http://
// nur für localhost, zum Testen), ohne Parameter.
func CheckProxyURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" ||
		(u.Scheme != "https" && !(u.Scheme == "http" && u.Hostname() == "localhost")) {
		return fmt.Errorf("Öffentliche Adresse bitte als https://name (auch mit Pfad wie https://firma.example/wacht).")
	}
	return nil
}

// CheckProxyListen: Adresse zum Lauschen als IP:Port ab 1024. Unter systemd
// und Docker hat die Zentrale keine Sonderrechte für Ports darunter; sonst
// startet sie in einer Schleife neu. Im Container lauscht sie auf allen
// Adressen des Containers (nach außen legt compose.yaml den Port fest).
func CheckProxyListen(proxyURL, adresse string, container bool) error {
	host, port, err := net.SplitHostPort(adresse)
	p, perr := strconv.Atoi(port)
	ip := net.ParseIP(host)
	if err != nil || perr != nil || p < 1 || p > 65535 || (host != "" && ip == nil && host != "localhost") || (host == "" && !container) {
		return fmt.Errorf("Adresse zum Lauschen bitte als IP:Port, z. B. 127.0.0.1:8080.")
	}
	if p < 1024 {
		return fmt.Errorf("Bitte einen Port ab 1024 zum Lauschen, z. B. 127.0.0.1:8080; der Reverse Proxy nimmt 443 an.")
	}
	if p == 8444 {
		return fmt.Errorf("Port 8444 gehört dem Agent-Port; bitte einen anderen, z. B. 8080.")
	}
	if container && adresse != ":8080" {
		return fmt.Errorf("Im Container lauscht die Zentrale für den Reverse Proxy immer auf :8080; den Port nach außen legt compose.yaml fest (OPENWACHT_PROXY_PORT).")
	}
	u, _ := url.Parse(proxyURL)
	if u != nil && u.Scheme == "http" && !container && host != "localhost" && !ip.IsLoopback() {
		return fmt.Errorf("Mit http:// bitte nur auf 127.0.0.1 lauschen.")
	}
	return nil
}

// ParseTrustedProxies: Netze oder einzelne Adressen, höchstens 32, nicht zu
// weit. Wer X-Forwarded-For aus einem vertrauten Netz schicken darf, bestimmt
// die Adresse für Drosselung, Sperren und Audit-Log.
func ParseTrustedProxies(in []string) ([]netip.Prefix, error) {
	nets := make([]netip.Prefix, 0, len(in))
	for _, n := range in {
		if n = strings.TrimSpace(n); n == "" {
			continue
		}
		p, err := netip.ParsePrefix(n)
		if err != nil {
			a, aerr := netip.ParseAddr(n)
			if aerr != nil {
				return nil, fmt.Errorf("Vertraute Proxies bitte als Netz wie 10.0.0.0/24 oder einzelne Adresse.")
			}
			p = netip.PrefixFrom(a, a.BitLen())
		}
		p = p.Masked()
		if min := map[bool]int{true: 8, false: 32}[p.Addr().Is4()]; p.Bits() < min {
			return nil, fmt.Errorf("Das Netz %s ist zu weit für vertraute Proxies (IPv4 höchstens /8, IPv6 höchstens /32); bitte die Adressen der Proxies angeben.", p)
		}
		nets = append(nets, p)
	}
	if len(nets) > 32 {
		return nil, fmt.Errorf("Höchstens 32 vertraute Proxies.")
	}
	return nets, nil
}

// --- Eigene Wurzeln für ausgehende Verbindungen --------------------------------

func (s *Server) handleWurzelnGet(w http.ResponseWriter, r *http.Request) {
	s.handle(w, r, "einstellungen wurzeln", func(ctx context.Context, tx pgx.Tx) (int, any, error) {
		if err := requireOperator(ctx, tx); err != nil {
			return 0, nil, err
		}
		var pem *string
		if err := tx.QueryRow(ctx, `SELECT openwacht.trust_roots()`).Scan(&pem); err != nil {
			return 0, nil, err
		}
		list := []wurzeln.Info{}
		text := ""
		if pem != nil {
			text = *pem
			list = append(list, wurzeln.Describe(text)...)
		}
		return http.StatusOK, map[string]any{"wurzeln": list, "pem": text, "max": wurzeln.Max}, nil
	})
}

// handleWurzelnPut ersetzt die eigenen Wurzeln (leer = keine), mit frischem
// Code. Gilt sofort, ohne Neustart.
func (s *Server) handleWurzelnPut(w http.ResponseWriter, r *http.Request) {
	var in struct {
		PEM  string `json:"pem"`
		Code string `json:"code"`
	}
	if !readJSONMax(w, r, &in, 160<<10) {
		return
	}
	fail := func(err error) { writeDBError(w, "einstellungen wurzeln", err) }
	if err := s.withUser(r.Context(), sessionFrom(r.Context()).UserID, func(tx pgx.Tx) error {
		return requireOperator(r.Context(), tx)
	}); err != nil {
		fail(err)
		return
	}
	clean, fps, err := wurzeln.Parse(in.PEM, s.now())
	if err != nil {
		fail(badRequest(err.Error()))
		return
	}
	if err := s.confirmCode(r, in.Code); err != nil {
		fail(err)
		return
	}
	saved := false
	s.handle(w, r, "einstellungen wurzeln", func(ctx context.Context, tx pgx.Tx) (int, any, error) {
		if _, err := tx.Exec(ctx, `SELECT openwacht.install_set_roots($1, $2)`, clean, fps); err != nil {
			return 0, nil, err
		}
		saved = true
		return http.StatusOK, map[string]any{"anzahl": len(fps)}, nil
	})
	if saved {
		if err := wurzeln.Set(clean); err != nil {
			slog.Warn("Eigene Wurzeln nicht übernommen", "fehler", err)
		}
	}
}

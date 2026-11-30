// SPDX-License-Identifier: AGPL-3.0-only

package main

// Oberfläche im Browser: ein kleiner Webserver nur auf 127.0.0.1. Jede Anfrage
// an /api braucht das Zufalls-Token aus der Adresse, die das Programm öffnet;
// andere Webseiten im Browser kommen so nicht an das Werkzeug, auch nicht über
// DNS-Rebinding (Host wird geprüft). Passwörter bleiben im Speicher, nur für
// die laufende Anfrage.

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

//go:embed seite
var seiteDateien embed.FS

type oberflaeche struct {
	token string
	host  string // 127.0.0.1:Port
	namen *Namen
	ende  chan struct{}
	zu    sync.Once

	mu   sync.Mutex
	lauf *lauf
	nr   int
}

type lauf struct {
	id       int
	art      string // lesen, probieren
	cancel   context.CancelFunc
	laeuft   bool
	stand    string
	anzahl   int
	zeilen   []Zeile
	geraet   *Geraet
	fehler   []string
	schritte []Schritt
	gefunden *Zugang
	adresse  string
	start    time.Time
}

func neueOberflaeche(n *Namen) *oberflaeche {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return &oberflaeche{token: hex.EncodeToString(b), namen: n, ende: make(chan struct{})}
}

func (o *oberflaeche) beenden() { o.zu.Do(func() { close(o.ende) }) }

func (o *oberflaeche) handler() http.Handler {
	mux := http.NewServeMux()
	inhalt, _ := fs.Sub(seiteDateien, "seite")
	statisch := http.FileServer(http.FS(inhalt))
	mux.HandleFunc("GET /{$}", o.startseite)
	mux.Handle("GET /schrift/", statisch)
	mux.Handle("GET /zeichen.svg", statisch)
	mux.HandleFunc("POST /api/pruefen", o.api(o.pruefen))
	mux.HandleFunc("POST /api/lesen", o.api(o.lesen))
	mux.HandleFunc("POST /api/probieren", o.api(o.probieren))
	mux.HandleFunc("GET /api/stand", o.api(o.stand))
	mux.HandleFunc("POST /api/abbrechen", o.api(o.abbrechen))
	mux.HandleFunc("GET /api/datei", o.api(o.datei))
	mux.HandleFunc("GET /api/mib", o.api(o.mibListe))
	mux.HandleFunc("POST /api/mib", o.api(o.mibLaden))
	mux.HandleFunc("POST /api/beenden", o.api(func(w http.ResponseWriter, r *http.Request) {
		antwort(w, http.StatusOK, map[string]bool{"ok": true})
		go func() { time.Sleep(200 * time.Millisecond); o.beenden() }()
	}))
	return o.sicher(mux)
}

// sicher: nur über die eigene Adresse (gegen DNS-Rebinding), keine Einbettung
// in fremde Seiten, nichts zwischenspeichern.
func (o *oberflaeche) sicher(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != o.host && r.Host != strings.Replace(o.host, "127.0.0.1", "localhost", 1) {
			http.Error(w, "falsche Adresse", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'; form-action 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		h.ServeHTTP(w, r)
	})
}

func (o *oberflaeche) tokenOK(s string) bool {
	return subtle.ConstantTimeCompare([]byte(s), []byte(o.token)) == 1
}

func (o *oberflaeche) api(f http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		t := r.Header.Get("X-Token")
		if t == "" && r.Method == http.MethodGet {
			t = r.URL.Query().Get("t") // Download über einen Link
		}
		if !o.tokenOK(t) {
			antwort(w, http.StatusForbidden, map[string]string{"fehler": "Sitzung ungültig: Seite über das Programmfenster neu öffnen"})
			return
		}
		f(w, r)
	}
}

func antwort(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func fehler(w http.ResponseWriter, code int, msg string) {
	antwort(w, code, map[string]string{"fehler": msg})
}

func jsonLesen(r *http.Request, v any) error {
	d := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	if err := d.Decode(v); err != nil {
		return errors.New("Anfrage unlesbar")
	}
	return nil
}

func (o *oberflaeche) startseite(w http.ResponseWriter, r *http.Request) {
	if !o.tokenOK(r.URL.Query().Get("t")) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, "Bitte die Adresse aus dem Programmfenster öffnen (sie enthält einen Schlüssel).")
		return
	}
	b, err := seiteDateien.ReadFile("seite/index.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	b = bytes.ReplaceAll(b, []byte("{{TOKEN}}"), []byte(o.token))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(b)
}

func (o *oberflaeche) pruefen(w http.ResponseWriter, r *http.Request) {
	var z Zugang
	if err := jsonLesen(r, &z); err != nil {
		fehler(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	s, g := Pruefen(ctx, z, o.namen)
	antwort(w, http.StatusOK, map[string]any{"schritte": s, "geraet": g})
}

// starten beginnt einen Lauf im Hintergrund; es läuft immer nur einer.
func (o *oberflaeche) starten(art, adresse string, f func(ctx context.Context, l *lauf)) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.lauf != nil && o.lauf.laeuft {
		return 0, errors.New("Es läuft schon ein Vorgang (erst abbrechen)")
	}
	ctx, cancel := context.WithCancel(context.Background())
	o.nr++
	l := &lauf{id: o.nr, art: art, cancel: cancel, laeuft: true, adresse: adresse, start: time.Now()}
	o.lauf = l
	go func() {
		defer cancel()
		f(ctx, l)
		o.mu.Lock()
		l.laeuft = false
		o.mu.Unlock()
	}()
	return l.id, nil
}

func (o *oberflaeche) lesen(w http.ResponseWriter, r *http.Request) {
	var a struct {
		Zugang
		Teile []string `json:"teilbaeume"`
	}
	if err := jsonLesen(r, &a); err != nil {
		fehler(w, http.StatusBadRequest, err.Error())
		return
	}
	z := a.Zugang
	if err := z.pruefen(); err != nil {
		fehler(w, http.StatusBadRequest, err.Error())
		return
	}
	if len(a.Teile) == 0 {
		fehler(w, http.StatusBadRequest, "Mindestens einen Teilbaum wählen")
		return
	}
	id, err := o.starten("lesen", z.Adresse, func(ctx context.Context, l *lauf) {
		g, f, err := Lesen(ctx, z, a.Teile, o.namen, func(zl Zeile) {
			o.mu.Lock()
			l.zeilen = append(l.zeilen, zl)
			l.anzahl = len(l.zeilen)
			o.mu.Unlock()
		}, func(t string, n int) {
			o.mu.Lock()
			if t == "" {
				l.stand = "fertig"
			} else {
				l.stand = "lese " + t + " (" + o.namen.Name(t).Name + ")"
			}
			o.mu.Unlock()
		})
		o.mu.Lock()
		defer o.mu.Unlock()
		l.geraet, l.fehler = g, f
		if err != nil {
			l.fehler = append(l.fehler, err.Error())
		}
	})
	if err != nil {
		fehler(w, http.StatusConflict, err.Error())
		return
	}
	antwort(w, http.StatusAccepted, map[string]int{"id": id})
}

func (o *oberflaeche) probieren(w http.ResponseWriter, r *http.Request) {
	var z Zugang
	if err := jsonLesen(r, &z); err != nil {
		fehler(w, http.StatusBadRequest, err.Error())
		return
	}
	id, err := o.starten("probieren", z.Adresse, func(ctx context.Context, l *lauf) {
		s, g := Durchprobieren(ctx, z, func(t string) {
			o.mu.Lock()
			l.stand = "versuche " + t
			l.anzahl++
			o.mu.Unlock()
		})
		o.mu.Lock()
		defer o.mu.Unlock()
		l.schritte, l.stand = s, "fertig"
		if g != nil {
			l.gefunden = &Zugang{Stufe: g.Stufe, Auth: g.Auth, Priv: g.Priv} // ohne Passwörter
		}
	})
	if err != nil {
		fehler(w, http.StatusConflict, err.Error())
		return
	}
	antwort(w, http.StatusAccepted, map[string]int{"id": id})
}

func (o *oberflaeche) stand(w http.ResponseWriter, r *http.Request) {
	ab, _ := strconv.Atoi(r.URL.Query().Get("ab"))
	o.mu.Lock()
	defer o.mu.Unlock()
	l := o.lauf
	if l == nil {
		antwort(w, http.StatusOK, map[string]any{"id": 0})
		return
	}
	if ab < 0 || ab > len(l.zeilen) {
		ab = len(l.zeilen)
	}
	neu := l.zeilen[ab:]
	if len(neu) > 5000 {
		neu = neu[:5000]
	}
	antwort(w, http.StatusOK, map[string]any{
		"id": l.id, "art": l.art, "laeuft": l.laeuft, "stand": l.stand, "anzahl": l.anzahl,
		"geraet": l.geraet, "fehler": l.fehler, "schritte": l.schritte, "gefunden": l.gefunden,
		"ab": ab, "zeilen": neu, "sekunden": int(time.Since(l.start).Seconds()),
	})
}

func (o *oberflaeche) abbrechen(w http.ResponseWriter, r *http.Request) {
	o.mu.Lock()
	if o.lauf != nil && o.lauf.laeuft {
		o.lauf.cancel()
	}
	o.mu.Unlock()
	antwort(w, http.StatusOK, map[string]bool{"ok": true})
}

var dateiZeichen = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

func (o *oberflaeche) datei(w http.ResponseWriter, r *http.Request) {
	o.mu.Lock()
	l := o.lauf
	if l == nil || l.art != "lesen" || l.laeuft {
		o.mu.Unlock()
		fehler(w, http.StatusConflict, "Noch nichts gelesen")
		return
	}
	zeilen, g, adresse, f := l.zeilen, l.geraet, l.adresse, l.fehler
	o.mu.Unlock()
	kopf := dateiKopf(adresse, g, f)
	name := "oids_" + dateiZeichen.ReplaceAllString(adresse, "-") + "_" + time.Now().Format("2006-01-02_1504")
	var b []byte
	switch r.URL.Query().Get("format") {
	case "csv":
		b, name = csvDatei(zeilen), name+".csv"
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	default:
		b, name = textDatei(kopf, zeilen), name+".txt"
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	}
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	_, _ = w.Write(b)
}

func dateiKopf(adresse string, g *Geraet, f []string) []string {
	k := []string{"OpenWacht: OIDs ausgelesen", "Adresse: " + adresse, "Zeit: " + time.Now().Format(time.RFC3339)}
	if g != nil {
		k = append(k, "IP: "+g.IP, "sysName: "+g.Name, "sysDescr: "+g.Descr, "sysObjectID: "+g.ObjectID+" ("+g.ObjName+")")
		if g.EngineID != "" {
			k = append(k, "Engine-ID: "+g.EngineID)
		}
	}
	for _, x := range f {
		k = append(k, "Hinweis: "+x)
	}
	return append(k, "Achtung: Die Datei kann vertrauliche Werte des Geräts enthalten.")
}

func einzeilig(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
}

// textDatei: wie snmpwalk -On, dahinter Name und Bedeutung als Kommentar.
func textDatei(kopf []string, zeilen []Zeile) []byte {
	var b strings.Builder
	for _, k := range kopf {
		b.WriteString("# " + einzeilig(k) + "\n")
	}
	b.WriteString("\n")
	for _, z := range zeilen {
		fmt.Fprintf(&b, ".%s = %s: %s", z.OID, z.Typ, einzeilig(z.Wert))
		b.WriteString("   # " + z.Name)
		if z.Bedeutung != "" {
			b.WriteString(" = " + einzeilig(z.Bedeutung))
		}
		if z.Einheit != "" {
			b.WriteString(" [" + einzeilig(z.Einheit) + "]")
		}
		b.WriteString("\n")
	}
	return []byte(b.String())
}

// csvZelle schützt vor Formeln, wenn die Datei in einer Tabelle geöffnet wird:
// Werte kommen vom Gerät und sind nicht vertrauenswürdig.
func csvZelle(s string) string {
	s = einzeilig(s)
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

func csvDatei(zeilen []Zeile) []byte {
	var b bytes.Buffer
	b.WriteString("\uFEFF") // Excel erkennt so UTF-8
	c := csv.NewWriter(&b)
	c.Comma = ';'
	_ = c.Write([]string{"OID", "Name", "Typ", "Wert", "Bedeutung", "Einheit", "Modul", "Beschreibung"})
	for _, z := range zeilen {
		_ = c.Write([]string{z.OID, csvZelle(z.Name), z.Typ, csvZelle(z.Wert), csvZelle(z.Bedeutung), csvZelle(z.Einheit), csvZelle(z.Modul), csvZelle(z.Text)})
	}
	c.Flush()
	return b.Bytes()
}

func (o *oberflaeche) mibListe(w http.ResponseWriter, r *http.Request) {
	antwort(w, http.StatusOK, map[string]any{"module": modulListe(o.namen.Module())})
}

type modulZahl struct {
	Modul  string `json:"modul"`
	Anzahl int    `json:"anzahl"`
}

func modulListe(m map[string]int) []modulZahl {
	l := make([]modulZahl, 0, len(m))
	for k, v := range m {
		l = append(l, modulZahl{k, v})
	}
	sort.Slice(l, func(i, j int) bool { return l[i].Modul < l[j].Modul })
	return l
}

func (o *oberflaeche) mibLaden(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 128<<20)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		fehler(w, http.StatusBadRequest, "Dateien zu groß oder unlesbar")
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	var inhalte []*MIBInhalt
	var probleme []string
	for _, fh := range r.MultipartForm.File["dateien"] {
		f, err := fh.Open()
		if err != nil {
			probleme = append(probleme, fh.Filename+": "+err.Error())
			continue
		}
		b, err := io.ReadAll(io.LimitReader(f, MaxMIBDatei+1))
		_ = f.Close()
		if err != nil {
			probleme = append(probleme, fh.Filename+": "+err.Error())
			continue
		}
		m, err := MIBLesen(string(b))
		if err != nil {
			probleme = append(probleme, filepath.Base(fh.Filename)+": "+err.Error())
			continue
		}
		inhalte = append(inhalte, m)
	}
	neu, fehlend := o.namen.Laden(inhalte)
	antwort(w, http.StatusOK, map[string]any{"neu": neu, "fehlend": fehlend, "probleme": probleme,
		"module": modulListe(o.namen.Module())})
}

// mibOrdnerLaden lädt alle Dateien aus dem Ordner „mibs“ neben dem Programm.
func mibOrdnerLaden(n *Namen, ordner string) (int, []string) {
	eintraege, err := os.ReadDir(ordner)
	if err != nil {
		return 0, nil
	}
	var inhalte []*MIBInhalt
	var probleme []string
	for _, e := range eintraege {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil || info.Size() > MaxMIBDatei {
			continue
		}
		b, err := os.ReadFile(filepath.Join(ordner, e.Name()))
		if err != nil {
			continue
		}
		m, err := MIBLesen(string(b))
		if err != nil {
			probleme = append(probleme, e.Name()+": "+err.Error())
			continue
		}
		inhalte = append(inhalte, m)
	}
	neu, _ := n.Laden(inhalte)
	return neu, probleme
}

// oberflaecheStarten: lauscht auf 127.0.0.1 (fester Port, damit der Browser
// die Eingaben ohne Passwörter behält; sonst ein freier) und öffnet den Browser.
func oberflaecheStarten(n *Namen, browser bool) error {
	o := neueOberflaeche(n)
	ln, err := net.Listen("tcp", "127.0.0.1:47161")
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return err
		}
	}
	o.host = ln.Addr().String()
	srv := &http.Server{Handler: o.handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = srv.Serve(ln) }()
	adresse := "http://" + o.host + "/?t=" + o.token
	fmt.Println("OpenWacht OIDs auslesen")
	fmt.Println()
	fmt.Println("Die Oberfläche öffnet sich im Browser. Falls nicht, diese Adresse öffnen:")
	fmt.Println("  " + adresse)
	fmt.Println()
	fmt.Println("Dieses Fenster offen lassen; Schließen beendet das Programm.")
	if browser {
		_ = browserOeffnen(adresse)
	}
	<-o.ende
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return srv.Shutdown(ctx)
}

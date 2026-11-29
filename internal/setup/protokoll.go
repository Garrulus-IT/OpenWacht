// SPDX-License-Identifier: AGPL-3.0-only

package setup

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Protokoll: Zeilen mit Uhrzeit, im Fenster sichtbar und in einer Datei im
// geschützten Ordner (nur SYSTEM und Administratoren). Nach Erfolg wird die
// Datei gelöscht, nach einem Fehler bleibt sie. Geheimnisse (Token) gehören
// nie hinein; Zeile entfernt zur Sicherheit alles, was wie ein Token aussieht.
type Protokoll struct {
	mu     sync.Mutex
	zeilen []string
	datei  *os.File
	ordner string
	melden func(string)
}

// NeuesProtokoll legt den geschützten Ordner an (Fehler dabei: nur im
// Speicher) und ruft melden für jede neue Zeile.
func NeuesProtokoll(praefix string, melden func(string)) *Protokoll {
	p := &Protokoll{melden: melden}
	if dir, err := geschuetzterProtokollOrdner(praefix); err == nil {
		if f, err := os.OpenFile(filepath.Join(dir, "protokoll.txt"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600); err == nil {
			p.datei, p.ordner = f, dir
		}
	}
	return p
}

// Zeile schreibt eine Zeile (wie fmt.Sprintf).
func (p *Protokoll) Zeile(format string, args ...any) {
	z := time.Now().Format("15:04:05") + " " + OhneGeheimnis(fmt.Sprintf(format, args...))
	p.mu.Lock()
	p.zeilen = append(p.zeilen, z)
	if p.datei != nil {
		p.datei.WriteString(z + "\r\n")
	}
	melden := p.melden
	p.mu.Unlock()
	if melden != nil {
		melden(z)
	}
}

// Text: alle Zeilen (für die Fehlerseite, kopierbar).
func (p *Protokoll) Text() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return strings.Join(p.zeilen, "\r\n")
}

// Ordner: wo die Datei liegt (leer, wenn nur im Speicher).
func (p *Protokoll) Ordner() string { return p.ordner }

// Ende schließt die Datei; nach Erfolg wird sie samt Ordner gelöscht.
func (p *Protokoll) Ende(erfolg bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.datei != nil {
		p.datei.Close()
		p.datei = nil
		if erfolg {
			os.RemoveAll(p.ordner)
		}
	}
}

// OhneGeheimnis ersetzt alles, was wie ein Agent-Token (owa1.…) oder API-
// Token (owt1.…) aussieht, durch „owa1.…“ ohne Inhalt.
func OhneGeheimnis(s string) string {
	for _, pr := range []string{"owa1.", "owt1."} {
		for {
			i := strings.Index(s, pr)
			if i < 0 {
				break
			}
			j := i + len(pr)
			for j < len(s) && s[j] != ' ' && s[j] != '"' && s[j] != '\'' && s[j] != '\r' && s[j] != '\n' && s[j] != ',' {
				j++
			}
			s = s[:i] + strings.ToUpper(pr[:3]) + "-TOKEN" + s[j:]
		}
	}
	return s
}

// Melden setzt, wer über neue Zeilen benachrichtigt wird.
func (p *Protokoll) Melden(fn func(string)) {
	p.mu.Lock()
	p.melden = fn
	p.mu.Unlock()
}

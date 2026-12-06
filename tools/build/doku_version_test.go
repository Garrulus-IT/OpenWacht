// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Dateinamen mit Version in Handbuch und Anleitungen (Befehle zum Kopieren)
// müssen zur Version im Repository passen, sonst laufen sie ins Leere.
var dokuDateiVersion = regexp.MustCompile(`openwacht-[a-z-]+[_-]([0-9]+\.[0-9]+\.[0-9]+)[_-](?:1\.)?(?:amd64|arm64|x86_64|aarch64|windows|debian)`)

func TestDokuNenntAktuelleVersion(t *testing.T) {
	v, err := os.ReadFile(filepath.Join("..", "..", "VERSION"))
	if err != nil {
		t.Fatal(err)
	}
	want := strings.TrimSpace(string(v))
	var dateien []string
	for _, muster := range []string{"docs/handbuch/*.md", "docs/handbook/*.md", "deploy/*/README.md", "README.md"} {
		m, err := filepath.Glob(filepath.Join("..", "..", muster))
		if err != nil {
			t.Fatal(err)
		}
		dateien = append(dateien, m...)
	}
	if len(dateien) < 40 {
		t.Fatalf("nur %d Dateien gefunden", len(dateien))
	}
	for _, f := range dateien {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, zeile := range strings.Split(string(b), "\n") {
			for _, m := range dokuDateiVersion.FindAllStringSubmatch(zeile, -1) {
				if m[1] != want {
					t.Errorf("%s:%d: %s nennt %s, VERSION ist %s", f, i+1, m[0], m[1], want)
				}
			}
		}
	}
}

// Die Einleitung beider Handbücher nennt die Version, die sie beschreiben.
var dokuBeschreibtVersion = regexp.MustCompile(`(?:beschreibt Version|describes version) (\d+\.\d+\.\d+)`)

func TestHandbuchEinleitungNenntAktuelleVersion(t *testing.T) {
	v, err := os.ReadFile(filepath.Join("..", "..", "VERSION"))
	if err != nil {
		t.Fatal(err)
	}
	want := strings.TrimSpace(string(v))
	for _, f := range []string{"docs/handbuch/README.md", "docs/handbook/README.md"} {
		b, err := os.ReadFile(filepath.Join("..", "..", f))
		if err != nil {
			t.Fatal(err)
		}
		m := dokuBeschreibtVersion.FindStringSubmatch(string(b))
		if m == nil {
			t.Errorf("%s: keine Angabe der beschriebenen Version gefunden", f)
			continue
		}
		if m[1] != want {
			t.Errorf("%s: beschreibt Version %s, VERSION ist %s", f, m[1], want)
		}
	}
}

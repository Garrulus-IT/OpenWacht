// SPDX-License-Identifier: AGPL-3.0-only

package main

// Container-Abbild der Zentrale im OCI-Format (ab 1.0.18), nur mit der
// Standardbibliothek: kein Docker, kein Dockerfile und kein Basis-Abbild beim
// Bauen. Das Abbild hat eine einzige Schicht ohne Betriebssystem: das
// statische Programm (mit eingebauten Zeitzonen und Wurzeln), die Downloads
// wie im Debian-Paket (Agents, MSI, Desktop-App, Agent-Pakete), die Lizenz,
// /etc/passwd und /etc/group mit den Konten openwacht (65532) und
// openwacht-traps (65533, Trap-Dienst) und leere Ordner. Alle Zeiten sind die
// Commit-Zeit, die Reihenfolge ist fest, gzip ohne Zeitstempel: Das Abbild
// ist reproduzierbar.
//
// Ergebnis ist ein OCI-Image-Layout als tar-Datei
// openwacht-zentrale_<version>_<arch>.oci.tar neben dem Debian-Paket. Laden
// mit "docker load -i <datei>" (Docker ab 25) oder "podman load -i <datei>";
// danach heißt es localhost/openwacht-zentrale:<version>.

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"time"
)

const (
	ociUID      = 65532 // Zentrale
	ociTrapsUID = 65533 // Trap-Dienst (eigener Container, eigenes Konto)
)

type ociDescriptor struct {
	MediaType   string            `json:"mediaType"`
	Digest      string            `json:"digest"`
	Size        int64             `json:"size"`
	Annotations map[string]string `json:"annotations,omitempty"`
	Platform    *ociPlatform      `json:"platform,omitempty"`
}

type ociPlatform struct {
	Architecture string `json:"architecture"`
	OS           string `json:"os"`
}

func ociDigest(b []byte) string {
	h := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(h[:])
}

func ociName(ver, arch string) string { return "openwacht-zentrale_" + ver + "_" + arch + ".oci.tar" }

// ociRef: Name des Abbilds nach dem Laden (compose.yaml nennt ihn).
func ociRef(ver string) string { return "localhost/openwacht-zentrale:" + ver }

// ociLayer baut die Schicht (tar) und gibt sie unkomprimiert und mit gzip zurück.
func ociLayer(bin []byte, extra []debFile, mtime time.Time) (raw, gz []byte, err error) {
	var tb bytes.Buffer
	tw := tar.NewWriter(&tb)
	type eintrag struct {
		name string
		dir  bool
		data []byte
		mode int64
		uid  int
	}
	passwd := fmt.Sprintf("root:x:0:0:root:/root:/sbin/nologin\nopenwacht:x:%d:%d:OpenWacht:/var/lib/openwacht:/sbin/nologin\n"+
		"openwacht-traps:x:%d:%d:OpenWacht-Trap-Dienst:/var/lib/openwacht:/sbin/nologin\n", ociUID, ociUID, ociTrapsUID, ociTrapsUID)
	group := fmt.Sprintf("root:x:0:\nopenwacht:x:%d:\nopenwacht-traps:x:%d:\n", ociUID, ociTrapsUID)
	list := []eintrag{
		{name: "etc", dir: true, mode: 0o755},
		{name: "etc/group", data: []byte(group), mode: 0o644},
		{name: "etc/passwd", data: []byte(passwd), mode: 0o644},
		{name: "tmp", dir: true, mode: 0o1777},
		{name: "usr/bin/openwacht-zentrale", data: bin, mode: 0o755},
		{name: "usr/share/doc/openwacht-zentrale/copyright", data: copyrightFile("openwacht-zentrale"), mode: 0o644},
		// Arbeits- und Heimatordner; im Container schreibt die Zentrale nichts
		// auf die Platte (Daten und Sicherung liegen in der Datenbank bzw.
		// in deren Container).
		{name: "var/lib/openwacht", dir: true, mode: 0o750, uid: ociUID},
	}
	for _, f := range extra {
		list = append(list, eintrag{name: f.path, data: f.data, mode: f.mode})
	}
	// Elternordner ergänzen, Reihenfolge fest.
	have := map[string]bool{}
	for _, e := range list {
		if e.dir {
			have[e.name] = true
		}
	}
	for _, e := range append([]eintrag(nil), list...) {
		for d := path.Dir(e.name); d != "." && !have[d]; d = path.Dir(d) {
			have[d] = true
			list = append(list, eintrag{name: d, dir: true, mode: 0o755})
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].name < list[j].name })
	for _, e := range list {
		h := &tar.Header{Name: e.name, Mode: e.mode, Uid: e.uid, Gid: e.uid, ModTime: mtime, Format: tar.FormatPAX}
		if e.dir {
			h.Typeflag, h.Name = tar.TypeDir, e.name+"/"
		} else {
			h.Typeflag, h.Size = tar.TypeReg, int64(len(e.data))
		}
		if err := tw.WriteHeader(h); err != nil {
			return nil, nil, err
		}
		if !e.dir {
			if _, err := tw.Write(e.data); err != nil {
				return nil, nil, err
			}
		}
	}
	if err := tw.Close(); err != nil {
		return nil, nil, err
	}
	var gb bytes.Buffer
	// Standardstufe: Die Downloads sind schon gepackt (MSI, Pakete); die
	// höchste Stufe kostet viel Zeit und spart kaum.
	zw, err := gzip.NewWriterLevel(&gb, gzip.DefaultCompression)
	if err != nil {
		return nil, nil, err
	}
	if _, err := zw.Write(tb.Bytes()); err != nil {
		return nil, nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, nil, err
	}
	return tb.Bytes(), gb.Bytes(), nil
}

// buildOCI schreibt das Abbild für eine Architektur aus der gebauten Zentrale
// und den Downloads (root: Ausgabeordner mit linux/, windows/ …).
func buildOCI(out, binName, arch, ver string, mtime time.Time, root string) (string, error) {
	bin, err := os.ReadFile(filepath.Join(out, binName))
	if err != nil {
		return "", err
	}
	dl, err := downloadFiles(root, DownloadsPfad)
	if err != nil {
		return "", err
	}
	raw, gz, err := ociLayer(bin, dl, mtime)
	if err != nil {
		return "", err
	}
	created := mtime.UTC().Format(time.RFC3339)
	labels := map[string]string{
		"org.opencontainers.image.title":    "OpenWacht-Zentrale",
		"org.opencontainers.image.version":  ver,
		"org.opencontainers.image.vendor":   "Garrulus IT",
		"org.opencontainers.image.licenses": "AGPL-3.0-only",
		"org.opencontainers.image.created":  created,
	}
	config, err := json.Marshal(map[string]any{
		"architecture": arch,
		"os":           "linux",
		"created":      created,
		"config": map[string]any{
			"User":       fmt.Sprintf("%d:%d", ociUID, ociUID),
			"Entrypoint": []string{"/usr/bin/openwacht-zentrale"},
			"Cmd":        []string{"container"},
			"WorkingDir": "/var/lib/openwacht",
			"Env":        []string{"HOME=/var/lib/openwacht", "OPENWACHT_DOWNLOADS=/" + DownloadsPfad},
			"ExposedPorts": map[string]any{"8443/tcp": map[string]any{}, "8444/tcp": map[string]any{}, "8080/tcp": map[string]any{},
				"162/udp": map[string]any{}},
			"Labels": labels,
		},
		"rootfs":  map[string]any{"type": "layers", "diff_ids": []string{ociDigest(raw)}},
		"history": []map[string]any{{"created": created, "created_by": "go run ./tools/build"}},
	})
	if err != nil {
		return "", err
	}
	manifest, err := json.Marshal(map[string]any{
		"schemaVersion": 2,
		"mediaType":     "application/vnd.oci.image.manifest.v1+json",
		"config":        ociDescriptor{MediaType: "application/vnd.oci.image.config.v1+json", Digest: ociDigest(config), Size: int64(len(config))},
		"layers":        []ociDescriptor{{MediaType: "application/vnd.oci.image.layer.v1.tar+gzip", Digest: ociDigest(gz), Size: int64(len(gz))}},
		"annotations":   map[string]string{"org.opencontainers.image.version": ver, "org.opencontainers.image.created": created},
	})
	if err != nil {
		return "", err
	}
	ref := ociRef(ver)
	index, err := json.Marshal(map[string]any{
		"schemaVersion": 2,
		"mediaType":     "application/vnd.oci.image.index.v1+json",
		"manifests": []ociDescriptor{{
			MediaType: "application/vnd.oci.image.manifest.v1+json",
			Digest:    ociDigest(manifest), Size: int64(len(manifest)),
			Platform: &ociPlatform{Architecture: arch, OS: "linux"},
			Annotations: map[string]string{
				"org.opencontainers.image.ref.name": ref,
				"io.containerd.image.name":          ref,
			},
		}},
	})
	if err != nil {
		return "", err
	}

	name := ociName(ver, arch)
	f, err := os.Create(filepath.Join(out, name))
	if err != nil {
		return "", err
	}
	defer f.Close()
	tw := tar.NewWriter(f)
	put := func(name string, data []byte) error {
		if err := tw.WriteHeader(&tar.Header{Typeflag: tar.TypeReg, Name: name, Mode: 0o644, Size: int64(len(data)), ModTime: mtime, Format: tar.FormatPAX}); err != nil {
			return err
		}
		_, err := tw.Write(data)
		return err
	}
	blob := func(b []byte) string { return "blobs/sha256/" + ociDigest(b)[len("sha256:"):] }
	for _, e := range []struct {
		name string
		data []byte
	}{
		{"oci-layout", []byte(`{"imageLayoutVersion":"1.0.0"}`)},
		{"index.json", index},
		{blob(config), config},
		{blob(manifest), manifest},
		{blob(gz), gz},
	} {
		if err := put(e.name, e.data); err != nil {
			return "", err
		}
	}
	if err := tw.Close(); err != nil {
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	fmt.Println("Abbild:", filepath.Join(out, name))
	return name, nil
}

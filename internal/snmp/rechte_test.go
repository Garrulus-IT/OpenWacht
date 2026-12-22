// SPDX-License-Identifier: AGPL-3.0-only

package snmp

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/gosnmp/gosnmp"

	"github.com/garrulus-it/openwacht/internal/snmp/snmptest"
)

// TestRechteGegenSnmpd: drei Benutzer an einem echten Net-SNMP: ohne Gruppe,
// mit einer Ansicht nur auf den Herstellerzweig und mit allen Rechten.
func TestRechteGegenSnmpd(t *testing.T) {
	bin, err := exec.LookPath("snmpd")
	if err != nil {
		bin = "/usr/sbin/snmpd"
	}
	if _, err := os.Stat(bin); err != nil {
		if os.Getenv("OPENWACHT_REQUIRE_SNMPD") == "1" {
			t.Fatal("snmpd fehlt")
		}
		t.Skip("snmpd nicht installiert")
	}
	l, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.LocalAddr().(*net.UDPAddr).Port
	l.Close()
	dir := t.TempDir()
	conf := fmt.Sprintf(`agentAddress udp:127.0.0.1:%d
createUser ohnerecht SHA-512 "auth-pass-123" AES-256 "priv-pass-123"
createUser nurzweig SHA-512 "auth-pass-123" AES-256 "priv-pass-123"
createUser alles SHA-512 "auth-pass-123" AES-256 "priv-pass-123"
view zweig included .1.3.6.1.4.1
view ganz included .1
group gzweig usm nurzweig
group galles usm alles
access gzweig "" usm priv exact zweig none none
access galles "" usm priv exact ganz none none
`, port)
	file := filepath.Join(dir, "snmpd.conf")
	if err := os.WriteFile(file, []byte(conf), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "-f", "-C", "-c", file, "-Lf", filepath.Join(dir, "log"), "-p", filepath.Join(dir, "pid"), "-I", "-smux")
	cmd.Env = append(os.Environ(), "SNMP_PERSISTENT_DIR="+dir)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })

	cfg := func(user string) Config {
		return Config{Version: V3, Host: "127.0.0.1", Port: uint16(port),
			V3: &V3Auth{User: user, Auth: AuthSHA512, AuthPass: "auth-pass-123", Priv: PrivAES256, PrivPass: "priv-pass-123"}}
	}
	c := loopbackClient()
	var sys System
	for i := 0; i < 50; i++ {
		if sys, err = c.Probe(context.Background(), cfg("alles")); err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err != nil || sys.Restricted || sys.Descr == "" {
		t.Fatalf("alle Rechte: %+v %v", sys, err)
	}
	if _, err := c.Probe(context.Background(), cfg("ohnerecht")); !errors.Is(err, ErrDenied) {
		t.Errorf("ohne Gruppe: %v", err)
	}
	if _, err := c.Poll(context.Background(), cfg("ohnerecht"), nil); !errors.Is(err, ErrDenied) {
		t.Errorf("ohne Gruppe, Abfrage: %v", err)
	}
	snap, err := c.Poll(context.Background(), cfg("nurzweig"), nil)
	if err != nil {
		t.Fatalf("nur Herstellerzweig: %v", err)
	}
	if !snap.System.Restricted || snap.System.Descr != "" || snap.System.Name != "" || snap.Memory == nil {
		t.Errorf("nur Herstellerzweig: %+v, Speicher %v", snap.System, snap.Memory)
	}
	if err := snap.ValidateCollected(time.Now()); err != nil {
		t.Errorf("vom Sammler: %v", err)
	}
	wrong := cfg("alles")
	wrong.V3.AuthPass = "falsches-passwort"
	if _, err := c.Probe(context.Background(), wrong); err == nil || errors.Is(err, ErrDenied) {
		t.Errorf("falsches Passwort: %v", err)
	}
}

// TestEingeschraenkteAnsicht: gar nichts freigegeben bleibt ein Fehler; eine
// verschwundene Laufzeit ist kein Neustart; der Sammler kann „eingeschränkt“
// nicht beliebig behaupten.
func TestEingeschraenkteAnsicht(t *testing.T) {
	leer := snmptest.NewLeer(t, "c")
	if _, err := loopbackClient().Probe(context.Background(), Config{Version: V2c, Host: "127.0.0.1", Port: leer.Port(), Community: "c"}); err == nil {
		t.Error("Gerät ohne Werte gilt als erreichbar")
	}
	for _, v := range []string{V1, V2c} {
		g := snmptest.NewLeer(t, "c", snmptest.Num("1.3.6.1.4.1.2356.11.1.1.0", 7))
		snap, err := loopbackClient().Poll(context.Background(), Config{Version: v, Host: "127.0.0.1", Port: g.Port(), Community: "c"}, nil)
		if err != nil || !snap.System.Restricted {
			t.Errorf("v%s nur Herstellerzweig: %v", v, err)
			continue
		}
		at := snap.CollectedAt.Add(-time.Minute)
		prev := &Snapshot{CollectedAt: at, Counters: &CounterInfo{At: at, UptimeTicks: 1 << 30}, System: System{Name: "r", UptimeTicks: 1 << 30}}
		if HostRebooted(prev, snap) {
			t.Error("verschwundene Laufzeit gilt als Neustart")
		}
		snap.System.Restricted = false
		if snap.ValidateCollected(time.Now()) == nil {
			t.Error("Sammler ohne Beschreibung, Namen und Hinweis angenommen")
		}
		snap.System.Restricted, snap.System.Name = true, "x"
		if snap.ValidateCollected(time.Now()) == nil {
			t.Error("Sammler: eingeschränkt trotz Namen angenommen")
		}
	}
	// Unter v2c bleibt der Fehlercode, die Community kennt keine Gruppen.
	if err := (&session{version: V2c}).deviceError(gosnmp.AuthorizationError); errors.Is(err, ErrDenied) {
		t.Error("v2c meldet Benutzerrechte")
	}
}

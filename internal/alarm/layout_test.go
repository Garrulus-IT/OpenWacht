// SPDX-License-Identifier: AGPL-3.0-only

package alarm

import (
	"strings"
	"testing"
	"time"
)

func TestLayouts(t *testing.T) {
	now := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	since := now.Add(-time.Hour)
	r := Report{Item: Item{Event: Problem, Status: Crit, Tenant: "T", Check: "srv · <b>Platte</b>", Message: "voll & mehr"},
		Device: "srv", Sensor: "<b>Platte</b>", Since: &since, Link: "https://ow.example/x",
		Chart: &Chart{From: now.Add(-24 * time.Hour), To: now, Percent: true, Unit: "%", Crit: 90}}
	for i := 0; i < 24; i++ {
		r.Chart.Points = append(r.Chart.Points, ChartPoint{T: now.Add(time.Duration(i-24) * time.Hour), V: float64(50 + i*2)})
	}
	base := BuildMail("T", "K", r, now, time.UTC)
	if len(base.Images) != 1 {
		t.Fatal("Testmail ohne Graph")
	}
	if len(Layouts()) != 5 || !ValidLayout("tabelle") || ValidLayout("bunt") || ValidLayout("") {
		t.Fatal("Liste der Layouts")
	}
	for _, l := range Layouts() {
		m := base.InLayout(l.ID).MitMarke("Firma", "#aa0000")
		if m.Subject != base.Subject || m.Text != base.Text {
			t.Errorf("%s: Betreff oder Text verändert", l.ID)
		}
		if l.ID == "text" {
			if m.HTML != "" || len(m.Images) != 0 {
				t.Errorf("text: HTML oder Bilder")
			}
			mime, err := BuildMIME("a@b.example", m, now)
			if err != nil || strings.Contains(string(mime), "text/html") {
				t.Errorf("text: MIME mit HTML (%v)", err)
			}
			continue
		}
		if strings.Contains(m.HTML, "<b>Platte</b>") || !strings.Contains(m.HTML, "&lt;b&gt;Platte&lt;/b&gt;") {
			t.Errorf("%s: nicht maskiert", l.ID)
		}
		if !strings.Contains(m.HTML, "color:#aa0000") || strings.Contains(m.HTML, linkFarbe) {
			t.Errorf("%s: Linkfarbe des Mandanten fehlt", l.ID)
		}
		if (l.ID == "kompakt" || l.ID == "tabelle") && (len(m.Images) != 0 || strings.Contains(m.HTML, "cid:")) {
			t.Errorf("%s: Graph trotz Layout ohne Graph", l.ID)
		}
		if (l.ID == "standard" || l.ID == "status") && (len(m.Images) != 1 || !strings.Contains(m.HTML, "cid:")) {
			t.Errorf("%s: Graph fehlt", l.ID)
		}
		if l.ID == "status" && !strings.Contains(m.HTML, "Kritisch") {
			t.Errorf("status: Zustand fehlt")
		}
	}
	// Ohne Inhalt (Hinweise) und bei Unbekanntem bleibt die Mail.
	n := Mail{Subject: "x", HTML: "<p>x</p>"}
	if n.InLayout("status").HTML != "<p>x</p>" || base.InLayout("bunt").HTML != base.HTML {
		t.Error("InLayout ohne Inhalt oder mit unbekanntem Layout")
	}
	// Sammelmail und Test haben ebenfalls Inhalt.
	sum := BuildSummary("T", "K", []Report{r}, "")
	if sum.InLayout("tabelle").HTML == sum.HTML || TestMail("T", "K").InLayout("kompakt").HTML == TestMail("T", "K").HTML {
		t.Error("Sammel- oder Testmail ohne Layout")
	}
}

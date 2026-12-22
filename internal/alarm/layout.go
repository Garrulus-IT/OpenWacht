// SPDX-License-Identifier: AGPL-3.0-only

package alarm

// Layouts der Alarm-Mails (1.0.23). Alle Mails entstehen zuerst ohne
// Gestaltung (mailParts); InLayout setzt sie in eins von fünf Layouts.
// Vorgabe je Mandant, jeder Benutzer kann ein anderes wählen.
//
//   standard: wie bisher, Kopfzeile in Zustandsfarbe, Angaben, Graph
//   kompakt:  wenig Platz, ohne Graph, Angaben in einer Zeile
//   status:   großes Zustandsfeld oben, gut lesbar auf dem Handy
//   tabelle:  alle Angaben als Tabelle mit Rahmen, ohne Graph
//   text:     nur Text, kein HTML

import (
	"bytes"
	"html/template"
	"time"
)

// Layout beschreibt eins der Layouts für die Auswahl in der Oberfläche.
type Layout struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Beschreibung string `json:"beschreibung"`
}

var layouts = []Layout{
	{"standard", "Standard", "Farbige Kopfzeile, alle Angaben, Graph des Verlaufs"},
	{"kompakt", "Kompakt", "Wenig Platz, ohne Graph, Angaben in einer Zeile"},
	{"status", "Großer Zustand", "Zustand groß oben, gut lesbar auf dem Handy"},
	{"tabelle", "Tabelle", "Alle Angaben als Tabelle mit Rahmen, ohne Graph"},
	{"text", "Nur Text", "Reiner Text ohne HTML, für einfache Mailprogramme"},
}

// Layouts: alle Layouts in fester Reihenfolge.
func Layouts() []Layout { return append([]Layout(nil), layouts...) }

// ValidLayout: bekanntes Layout?
func ValidLayout(id string) bool {
	for _, l := range layouts {
		if l.ID == id {
			return true
		}
	}
	return false
}

type mailParts struct {
	Subject, Color, State, Head string
	Blocks                      []mailBlock
	Foot                        string
}

// stateWord: Zustand für das große Feld im Layout „status“.
func stateWord(status string, ev Event) string {
	if ev == Recovered {
		return "Wieder OK"
	}
	switch status {
	case Crit:
		return "Kritisch"
	case Warn:
		return "Warnung"
	case Unknown:
		return "Unbekannt"
	}
	return "OK"
}

// InLayout setzt die Mail in ein anderes Layout. Ohne Inhalt (z. B. eine
// Mail von außerhalb dieses Pakets) oder bei „standard“ bleibt sie, wie sie ist.
func (m Mail) InLayout(id string) Mail {
	if m.parts == nil || id == "" || id == "standard" || !ValidLayout(id) {
		return m
	}
	p := *m.parts
	switch id {
	case "text":
		m.HTML = ""
		m.Images = nil
		return m
	case "kompakt", "tabelle":
		// ohne Graph: Bilder fallen weg
		blocks := make([]mailBlock, len(p.Blocks))
		for i, b := range p.Blocks {
			b.Image, b.Caption, b.AxisFrom = "", "", ""
			blocks[i] = b
		}
		p.Blocks = blocks
		m.Images = nil
	}
	tmpl := layoutTmpl[id]
	var buf bytes.Buffer
	_ = tmpl.Execute(&buf, map[string]any{"Subject": p.Subject, "Color": template.CSS(p.Color), "Head": p.Head,
		"State": p.State, "Blocks": p.Blocks, "Foot": p.Foot})
	m.HTML = buf.String()
	return m
}

// Gemeinsamer Anfang und Ende; Link immer in linkFarbe, damit MitMarke ihn
// in der Farbe des Mandanten zeigen kann.
const layoutHead = `<!DOCTYPE html>
<html lang="de"><head><meta charset="utf-8"><title>{{.Subject}}</title></head>
<body style="margin:0;padding:16px;background:#eef2f6;font-family:D-DIN,Segoe UI,Helvetica,Arial,sans-serif;color:#14202e">`

var layoutTmpl = map[string]*template.Template{
	"kompakt": template.Must(template.New("kompakt").Parse(layoutHead + `
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="max-width:560px;margin:0 auto;background:#ffffff;border:1px solid #c9d3de;border-left:6px solid {{.Color}}">
<tr><td style="padding:8px 12px;font-size:14px;font-weight:bold">{{.Head}}</td></tr>
{{range .Blocks}}<tr><td style="padding:6px 12px;border-top:1px solid #e3e8ee;font-size:13px;line-height:1.4">
<strong>{{.Title}}</strong>{{if .Lead}} – {{.Lead}}{{end}}
{{if .Facts}}<div style="color:#526172;margin-top:2px">{{range $i, $f := .Facts}}{{if $i}} · {{end}}{{$f.Label}}: {{$f.Value}}{{end}}</div>{{end}}
{{if .Others}}<div style="color:#526172;margin-top:2px">Weitere offene Probleme: {{len .Others}}</div>{{end}}
{{if .Guide}}<div style="margin-top:4px;word-break:break-all">Anleitung: <a href="{{.Guide}}" style="color:#0b6a8a;font-weight:bold">{{.Guide}}</a></div>{{end}}
{{if .Link}}<div style="margin-top:4px"><a href="{{.Link}}" style="color:#0b6a8a;font-weight:bold">In OpenWacht öffnen</a></div>{{end}}
</td></tr>{{end}}
<tr><td style="padding:6px 12px;border-top:1px solid #e3e8ee;font-size:11px;color:#526172">{{.Foot}}</td></tr>
</table></body></html>`)),

	"status": template.Must(template.New("status").Parse(layoutHead + `
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="max-width:640px;margin:0 auto;background:#ffffff;border:1px solid #c9d3de">
<tr><td align="center" style="background:{{.Color}};color:#ffffff;padding:22px 16px">
<div style="font-size:30px;font-weight:bold;letter-spacing:1px;text-transform:uppercase">{{.State}}</div>
<div style="font-size:15px;margin-top:6px">{{.Head}}</div></td></tr>
{{range .Blocks}}<tr><td style="padding:16px;border-top:1px solid #c9d3de">
<div style="font-size:20px;font-weight:bold;line-height:1.3">{{.Title}}</div>
{{if .Lead}}<div style="font-size:18px;line-height:1.4;margin:8px 0 12px">{{.Lead}}</div>{{end}}
<table role="presentation" cellpadding="0" cellspacing="0" style="font-size:15px;line-height:1.5">
{{range .Facts}}<tr><td style="padding:2px 12px 2px 0;color:#526172;vertical-align:top;white-space:nowrap">{{.Label}}</td><td style="padding:2px 0">{{.Value}}</td></tr>
{{end}}</table>
{{if .Image}}<div style="margin-top:12px"><img src="cid:{{.Image}}" width="600" alt="{{.Caption}}" style="display:block;width:100%;max-width:600px;height:auto;border:1px solid #c9d3de"></div>
<div style="font-size:12px;color:#526172;margin-top:4px">{{.Caption}}</div>{{end}}
{{if .Others}}<div style="font-size:15px;font-weight:bold;margin-top:12px">Weitere offene Probleme am Gerät</div>
<ul style="margin:4px 0 0 18px;padding:0;font-size:15px">{{range .Others}}<li>{{.}}</li>{{end}}</ul>{{end}}
{{if .Guide}}<div style="margin-top:12px;font-size:15px;word-break:break-all">Anleitung: <a href="{{.Guide}}" style="color:#0b6a8a;font-weight:bold">{{.Guide}}</a></div>{{end}}
{{if .Link}}<div style="margin-top:16px"><a href="{{.Link}}" style="color:#0b6a8a;font-weight:bold;font-size:17px">In OpenWacht öffnen</a></div>{{end}}
</td></tr>{{end}}
<tr><td style="padding:10px 16px;border-top:1px solid #c9d3de;font-size:12px;color:#526172">{{.Foot}}</td></tr>
</table></body></html>`)),

	"tabelle": template.Must(template.New("tabelle").Parse(layoutHead + `
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="max-width:720px;margin:0 auto;background:#ffffff;border:1px solid #c9d3de">
<tr><td style="padding:10px 14px;border-bottom:3px solid {{.Color}};font-size:15px;font-weight:bold">{{.Head}}</td></tr>
{{range .Blocks}}<tr><td style="padding:12px 14px">
<table width="100%" cellpadding="0" cellspacing="0" style="border-collapse:collapse;font-size:13px;line-height:1.4">
<tr><th colspan="2" align="left" style="background:#eef2f6;border:1px solid #c9d3de;padding:6px 8px">{{.Title}}</th></tr>
{{if .Lead}}<tr><td style="border:1px solid #c9d3de;padding:4px 8px;color:#526172;width:30%">Meldung</td><td style="border:1px solid #c9d3de;padding:4px 8px">{{.Lead}}</td></tr>{{end}}
{{range .Facts}}<tr><td style="border:1px solid #c9d3de;padding:4px 8px;color:#526172;width:30%;vertical-align:top">{{.Label}}</td><td style="border:1px solid #c9d3de;padding:4px 8px;font-family:Consolas,Menlo,monospace">{{.Value}}</td></tr>
{{end}}{{range .Others}}<tr><td style="border:1px solid #c9d3de;padding:4px 8px;color:#526172">auch offen</td><td style="border:1px solid #c9d3de;padding:4px 8px">{{.}}</td></tr>
{{end}}</table>
{{if .Guide}}<div style="margin-top:8px;font-size:13px;word-break:break-all">Anleitung: <a href="{{.Guide}}" style="color:#0b6a8a;font-weight:bold">{{.Guide}}</a></div>{{end}}
{{if .Link}}<div style="margin-top:8px;font-size:13px"><a href="{{.Link}}" style="color:#0b6a8a;font-weight:bold">In OpenWacht öffnen</a></div>{{end}}
</td></tr>{{end}}
<tr><td style="padding:8px 14px;border-top:1px solid #c9d3de;font-size:11px;color:#526172">{{.Foot}}</td></tr>
</table></body></html>`)),
}

// PreviewMail: Beispiel-Mail für die Vorschau der Layouts.
func PreviewMail(layout string, now time.Time, loc *time.Location) Mail {
	since := now.Add(-14 * time.Minute)
	r := Report{Item: Item{Event: Problem, Status: Crit, Tenant: "Beispiel GmbH", Check: "srv-app01 · Festplatte C:",
		Message: "93 % belegt (Schwelle 90 %)"}, Device: "srv-app01", Sensor: "Festplatte C:", Since: &since,
		Others: []Other{{Name: "Dienst Spooler", Status: Warn, Since: now.Add(-2 * time.Hour)}}, Link: "https://openwacht.beispiel.example/hosts", Guide: "https://wiki.beispiel.example/platte-voll"}
	m := BuildMail("Beispiel GmbH", "Bereitschaft IT", r, now, loc)
	m.Images = nil
	if layout == "standard" {
		layout = ""
	}
	m = m.InLayout(layout)
	return m
}

// SPDX-License-Identifier: GPL-3.0-only

package intelligence

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"nacht/internal/display"
	"nacht/internal/localfile"
)

func Overview(r Report) []string {
	var found, security, candidates, warnings, learning int
	for _, x := range r.Results {
		switch x.Status {
		case "FINDING":
			found++
		case "CANDIDATE":
			candidates++
		case "WARNING":
			warnings++
		}
		if x.Category == "security" && x.Status == "OBSERVATION" {
			security++
		}
	}
	for _, b := range r.Baselines {
		if b.State == "insufficient_history" || b.State == "incompatible_regime" {
			learning++
		}
	}
	c := r.Coverage
	return []string{r.Health,
		fmt.Sprintf("%d warnings · %d findings · %d security observations · %d cause candidates", warnings, found, security, candidates),
		fmt.Sprintf("%d baseline metrics · %d learning or unavailable · %s", len(r.Baselines), learning, strings.ReplaceAll(r.Learning, "_", " ")),
		fmt.Sprintf("%d observations · %d missing · %d denied · %d stale · %d omitted", c.Observed, c.Missing, c.Denied, c.Stale, c.Omitted)}
}

type EvidenceIndex map[string]Observation

func Index(g *Graph) EvidenceIndex {
	out := EvidenceIndex{}
	if g != nil {
		for _, o := range g.Observations {
			out[o.ID] = o
		}
	}
	return out
}

func observationText(o Observation) string {
	value := string(o.State)
	if o.Value != nil {
		switch o.Value.Kind {
		case "text":
			value = o.Value.Text
		case "number":
			if o.Value.Number != nil {
				value = fmt.Sprintf("%.4g", *o.Value.Number)
			}
		case "unsigned":
			if o.Value.Unsigned != nil {
				value = fmt.Sprint(*o.Value.Unsigned)
			}
		case "boolean":
			if o.Value.Bool != nil {
				value = fmt.Sprint(*o.Value.Bool)
			}
		}
	} else if o.Reason != "" {
		value = string(o.Reason)
	}
	return display.Clean(fmt.Sprintf("%s · %s %s · %s · %s", o.Field, value, o.Unit, o.Source, o.At.Format(time.RFC3339)))
}

func Detail(x Result, evidence EvidenceIndex) []string {
	rows := []string{x.Summary, x.Explanation, "",
		x.Entity.Kind + " · " + x.Entity.ID, x.Status + " · " + x.Confidence.Level + " confidence · " + x.Algorithm + fmt.Sprintf(" v%d", x.Version),
		x.Window.Start.Format(time.RFC3339) + " to " + x.Window.End.Format(time.RFC3339)}
	rows = append(rows, x.Confidence.Reasons...)
	if x.Next != "" {
		rows = append(rows, "", "NEXT DIAGNOSTIC STEP", x.Next)
	}
	for _, group := range []struct {
		name string
		ids  []string
	}{
		{"Supports", x.Witnesses.Supporting}, {"Contradicts", x.Witnesses.Contradicting}, {"Context", x.Witnesses.Neutral},
		{"Missing", x.Witnesses.Missing}, {"Stale", x.Witnesses.Stale}, {"Denied", x.Witnesses.Denied},
	} {
		if len(group.ids) == 0 {
			continue
		}
		rows = append(rows, "", strings.ToUpper(group.name))
		for _, id := range group.ids {
			detail := id
			if o, ok := evidence[id]; ok {
				detail = observationText(o) + " · " + id
			}
			rows = append(rows, detail)
		}
	}
	for _, entry := range x.Historical {
		rows = append(rows, "Prior exact observation · "+entry.At.Format(time.RFC3339)+" · "+entry.Digest+" · "+entry.Snapshot+"/"+entry.Provenance)
	}
	for _, a := range x.Alternatives {
		rows = append(rows, "Possible explanation · "+a)
	}
	for i := range rows {
		rows[i] = display.Clean(rows[i])
	}
	return rows
}

func ExecutableDetails(rep Reputation) []string {
	id := rep.Entity.ID
	if id == "" {
		id = rep.Owner.Kind + " " + rep.Owner.ID
	}
	row := fmt.Sprintf("Executable · %s · %s · catalog match %t · previously observed %t · verified publisher metadata %t · %s · %s %s",
		id, rep.Signature, rep.ExactMatch, rep.PreviouslyObserved, rep.KnownPublisher, rep.Change, rep.Inspection, rep.HashIssue)
	rows := []string{display.Clean(row)}
	if pkg := rep.Package; pkg != nil {
		status := "Package · " + pkg.State
		if pkg.Reason.Valid() {
			status += " · " + string(pkg.Reason)
		}
		rows = append(rows, display.Clean(status))
		for _, match := range pkg.Candidates {
			label := match.Technology + " · " + match.Package + " · " + match.Context + " · " + match.Entry
			if match.Family != "" {
				label += " · " + match.Family
			}
			rows = append(rows, display.Clean(label), display.Clean(match.Source))
		}
	}
	return rows
}

func Print(out io.Writer, r Report, details bool) error {
	var text strings.Builder
	fmt.Fprintf(&text, "NACHT Intelligence · %s · %s\n", r.ScanID, r.ScanStatus)
	for _, row := range Overview(r) {
		fmt.Fprintln(&text, display.Clean(row))
	}
	for _, note := range r.Notes {
		fmt.Fprintln(&text, display.Clean(note))
	}
	if !details {
		for _, x := range r.Results {
			if resultOrder(x.Status) > 2 {
				continue
			}
			fmt.Fprintf(&text, "%s · %s · %s\n", display.Clean(x.Status), display.Clean(x.Title), x.ID)
		}
	} else {
		index := Index(r.Evidence)
		for _, b := range r.Baselines {
			fmt.Fprintf(&text, "%s · %s · %d learning windows · %s\n", b.Field, b.State, b.Samples, b.Detail)
		}
		for _, x := range r.Results {
			fmt.Fprintf(&text, "\n%s · %s\n", display.Clean(x.Title), x.ID)
			fmt.Fprintln(&text, strings.Join(Detail(x, index), "\n"))
		}
		for _, rep := range r.Reputation {
			fmt.Fprintln(&text, strings.Join(ExecutableDetails(rep), "\n"))
		}
	}
	_, err := io.WriteString(out, text.String())
	return err
}

var htmlReport = template.Must(template.New("intelligence").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><title>NACHT Intelligence</title><style>body{background:#121518;color:#eee;font:16px system-ui;margin:2rem}pre{white-space:pre-wrap;overflow-wrap:anywhere;line-height:1.55}</style><main><h1>NACHT Intelligence</h1><pre>{{.}}</pre></main></html>`))

func (s Store) Export(r Report, format string, details bool) (string, error) {
	var data bytes.Buffer
	suffix := format
	switch format {
	case "json":
		if !details {
			r.Evidence = nil
		}
		encoder := json.NewEncoder(&data)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(r); err != nil {
			return "", err
		}
	case "html":
		var text bytes.Buffer
		if err := Print(&text, r, details); err != nil {
			return "", err
		}
		if err := htmlReport.Execute(&data, text.String()); err != nil {
			return "", err
		}
	case "txt", "markdown", "md":
		if format != "txt" {
			suffix = "md"
			data.WriteString("# NACHT Intelligence\n\n~~~text\n")
		}
		if err := Print(&data, r, details); err != nil {
			return "", err
		}
		if suffix == "md" {
			data.WriteString("~~~\n")
		}
	default:
		return "", fmt.Errorf("unknown export format %q", format)
	}
	if !isHex(r.ScanID, 32) || !filepath.IsAbs(s.State) {
		return "", fmt.Errorf("invalid intelligence export destination or scan ID")
	}
	dir := filepath.Join(s.State, "exports")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, "intelligence-"+r.ScanID+"-"+time.Now().UTC().Format("20060102T150405.000000000")+"."+suffix)
	return path, localfile.Write(path, data.Bytes(), false)
}

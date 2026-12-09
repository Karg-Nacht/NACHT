// SPDX-License-Identifier: GPL-3.0-only

// Package report stores and renders bounded local scan records.
package report

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"text/tabwriter"

	"nacht/internal/display"
	"nacht/internal/evidence"
	"nacht/internal/scan"
)

const MaxRecord = 16 << 20

type Summary struct {
	Checks     int                 `json:"checks"`
	Findings   int                 `json:"findings"`
	Statuses   map[scan.Status]int `json:"check_statuses"`
	Severities map[string]int      `json:"finding_severities"`
}

func Summarize(record scan.Record) Summary {
	result := Summary{Checks: len(record.Checks), Findings: len(record.Findings), Statuses: map[scan.Status]int{}, Severities: map[string]int{}}
	for _, c := range record.Checks {
		result.Statuses[c.Status]++
	}
	for _, f := range record.Findings {
		result.Severities[f.Severity]++
	}
	return result
}

var authorizationHeader = regexp.MustCompile(`(?i)(\bauthorization[ \t]*[:=][ \t]*)[^\r\n]+`)
var credentials = regexp.MustCompile(`(?i)(bearer[ \t]+|(?:password|passwd|secret|token|api[_-]?key)[ \t]*[:=][ \t]*)(?:"[^"]*"|'[^']*'|[^\s,;"']+)`)
var homeLocation = regexp.MustCompile(`(?i)\b[A-Z]:[\\/]Users[\\/][^\\/\r\n"<>]+`)
var urlCredentials = regexp.MustCompile(`(?i)([a-z][a-z0-9+.-]*://)[^/@\s]+@([a-z0-9])`)
var accountSID = regexp.MustCompile(`(?i)\bS-1-5-21(?:-\d+){4}\b`)

func scrubWithUser(text string, userRE *regexp.Regexp) string {
	text = authorizationHeader.ReplaceAllString(text, "${1}[redacted]")
	text = credentials.ReplaceAllString(text, "${1}[redacted]")
	text = urlCredentials.ReplaceAllString(text, "${1}[redacted]@${2}")
	text = homeLocation.ReplaceAllString(text, "[user-profile]")
	text = accountSID.ReplaceAllString(text, "[user-sid]")
	if userRE != nil {
		text = userRE.ReplaceAllString(text, "[user]")
	}
	return text
}

func reportUserPattern() *regexp.Regexp {
	if user := os.Getenv("USERNAME"); len(user) > 1 {
		return regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(user) + `\b`)
	}
	return nil
}

func Clean(record scan.Record, redact bool) (scan.Record, error) {
	var userRE *regexp.Regexp
	if redact {
		userRE = reportUserPattern()
	}
	scrub := func(s string) string { return scrubWithUser(s, userRE) }
	record.Checks = append([]scan.Result(nil), record.Checks...)
	record.Findings = append([]scan.Finding(nil), record.Findings...)
	if record.Findings == nil {
		record.Findings = []scan.Finding{}
	}
	cleanEvidence := func(items []scan.Evidence) []scan.Evidence {
		items = append([]scan.Evidence(nil), items...)
		for i := range items {
			e := &items[i]
			if redact {
				e.Source, e.Object = scrub(e.Source), scrub(e.Object)
				if e.Sensitive {
					e.Value = "[redacted]"
					continue
				}
				e.Value = scrub(e.Value)
			}
		}
		return items
	}
	for i := range record.Checks {
		c := &record.Checks[i]
		c.Evidence = cleanEvidence(c.Evidence)
		if !redact {
			continue
		}
		c.Summary, c.Error, c.Recommendation = scrub(c.Summary), scrub(c.Error), scrub(c.Recommendation)
		c.Data, c.Findings = redactData(c.Data, userRE), nil
	}
	for i := range record.Findings {
		f := &record.Findings[i]
		f.Evidence = cleanEvidence(f.Evidence)
		if redact {
			f.Entity = scrub(f.Entity)
		}
	}
	if redact && record.Extended != nil && record.Extended.Windows != nil && len(record.Extended.Windows.Diagnostics) > 0 {
		copySnapshot := *record.Extended
		copyWindows := *copySnapshot.Windows
		copySnapshot.Windows = &copyWindows
		copyWindows.Diagnostics = redactDiagnostics(copyWindows.Diagnostics, userRE)
		record.Extended = &copySnapshot
	}
	raw, err := json.Marshal(record)
	if err != nil {
		return scan.Record{}, err
	}
	if len(raw) > MaxRecord {
		return scan.Record{}, errors.New("scan record exceeded 16 MiB")
	}
	return record, nil
}

func redactDiagnostics(original []evidence.DiagnosticDataset, userRE *regexp.Regexp) []evidence.DiagnosticDataset {
	datasets := slices.Clone(original)
	for i := range datasets {
		datasets[i].Rows = slices.Clone(datasets[i].Rows)
		for j := range datasets[i].Rows {
			row := &datasets[i].Rows[j]
			row.Values = maps.Clone(row.Values)
			for key, value := range row.Values {
				switch key {
				case "name", "display_name", "label", "title", "product_name", "publisher", "description", "manufacturer":
					clean := scrubWithUser(value, userRE)
					if len(clean) > 512 {
						clean = "[redacted]"
					}
					row.Values[key] = clean
				}
			}
		}
	}
	return datasets
}

func redactData(value any, userRE *regexp.Regexp) any {
	if value == nil {
		return nil
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return map[string]string{"data_status": "serialization unavailable"}
	}
	var data any
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if err := d.Decode(&data); err != nil {
		return nil
	}
	return redactFields(data, userRE)
}

func redactFields(value any, userRE *regexp.Regexp) any {
	switch v := value.(type) {
	case map[string]any:
		for key, child := range v {
			switch strings.ToLower(key) {
			case "arguments", "owner", "user", "username", "deviceid", "command_line", "environment_values", "password", "token", "authorization", "api_key", "secret":
				v[key] = "[redacted]"
			default:
				v[key] = redactFields(child, userRE)
			}
		}
	case []any:
		for i := range v {
			v[i] = redactFields(v[i], userRE)
		}
	case string:
		return scrubWithUser(v, userRE)
	}
	return value
}

func Decode(reader io.Reader) (scan.Record, error) {
	var record scan.Record
	data, err := io.ReadAll(io.LimitReader(reader, MaxRecord+1))
	if err != nil {
		return record, err
	}
	if len(data) > MaxRecord {
		return record, errors.New("scan record exceeded 16 MiB")
	}
	return decodeRecord(data)
}

func decodeRecord(data []byte) (scan.Record, error) {
	var record scan.Record
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&record); err != nil {
		return record, err
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return record, errors.New("unexpected data after scan record")
	}
	return record, nil
}

func Print(w io.Writer, r scan.Record, details bool) error {
	if details {
		return Render(w, r, "txt")
	}
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintf(tw, "NACHT %s · %s · %s\nScan %s · %d checks · %d findings\n\n",
		display.Clean(r.Version), display.Clean(string(r.Profile)), display.Clean(r.Status), display.Clean(r.ID), len(r.Checks), len(r.Findings))
	for _, c := range r.Checks {
		fmt.Fprintf(tw, "%s\t%s\t%s\n", display.Clean(string(c.Status)), display.Clean(c.Name), display.Clean(c.Summary))
	}
	return tw.Flush()
}

func Render(w io.Writer, record scan.Record, format string) error {
	switch format {
	case "json":
		encoder := json.NewEncoder(w)
		encoder.SetIndent("", "  ")
		return encoder.Encode(record)
	case "html":
		return htmlReport.Execute(w, struct {
			scan.Record
			Coverage string
		}{record, coverageText(record.Extended)})
	case "markdown", "md", "txt":
		return renderText(w, record, format != "txt")
	default:
		return fmt.Errorf("unknown report format %q", format)
	}
}

func coverageText(snapshot *evidence.Snapshot) string {
	if snapshot == nil {
		return ""
	}
	var text strings.Builder
	if snapshot.Issue.Valid() {
		fmt.Fprintf(&text, "Evidence availability: %s\n", snapshot.Issue)
	}
	for _, observation := range snapshot.Observations {
		fmt.Fprintf(&text, "%s / %s", observation.CheckID, observation.Field.ID)
		if observation.Provider != "" {
			fmt.Fprintf(&text, " [%s]", observation.Provider)
		}
		fmt.Fprintf(&text, " · %s", observation.State)
		if observation.Reason.Valid() {
			fmt.Fprintf(&text, " · %s", observation.Reason)
		}
		text.WriteByte('\n')
	}
	return text.String()
}

func terminalText(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' || r >= 32 && r != 127 && (r < 128 || r >= 160) {
			return r
		}
		return ' '
	}, s)
}

func textData(data any) string {
	raw, _ := json.MarshalIndent(data, "", "  ")
	return string(raw)
}

func renderText(w io.Writer, r scan.Record, markdown bool) error {
	var b strings.Builder
	title := func(depth int, text string) {
		if markdown {
			text = strings.NewReplacer("<", "&lt;", ">", "&gt;", "\r", " ", "\n", " ").Replace(text)
			text = strings.Repeat("#", depth) + " " + text
		}
		fmt.Fprintln(&b, terminalText(text))
	}
	code := func(s string) {
		for _, line := range strings.Split(terminalText(s), "\n") {
			fmt.Fprintln(&b, "    "+line)
		}
	}
	title(1, fmt.Sprintf("NACHT %s · %s · %s", r.Version, r.Profile, r.Status))
	fmt.Fprintf(&b, "\nScan %s\nStarted %s\nCompleted %s\n%d checks · %d findings\n\n", r.ID, r.Started, r.Completed, len(r.Checks), len(r.Findings))
	for _, c := range r.Checks {
		title(2, c.Name+" · "+string(c.Status))
		fmt.Fprintln(&b)
		code(c.Summary + "\n" + c.Description)
		code(fmt.Sprintf("Check %s · %s to %s · %d ms", c.CheckID, c.Started, c.Completed, c.DurationMS))
		if c.Error != "" {
			code(c.Error)
		}
		if c.Recommendation != "" {
			code(c.Recommendation)
		}
		for _, e := range c.Evidence {
			code(fmt.Sprintf("%s · %s · %s · %s", e.Source, e.Object, e.Value, e.ObservedAt))
		}
		if c.Data != nil {
			code(textData(c.Data))
		}
		fmt.Fprintln(&b)
	}
	for _, f := range r.Findings {
		title(2, f.Title+" · "+f.ID)
		fmt.Fprintln(&b)
		code(f.Entity + " · " + f.Category + " · " + f.Severity + " severity · " + f.Confidence + " confidence")
		code(f.Description + "\n" + f.Recommendation)
		code(fmt.Sprintf("%s · first seen %s · last seen %s", f.Lifecycle, f.FirstSeen, f.LastSeen))
		for _, e := range f.Evidence {
			code(fmt.Sprintf("%s · %s · %s · %s", e.Source, e.Object, e.Value, e.ObservedAt))
		}
		fmt.Fprintln(&b)
	}
	if coverage := coverageText(r.Extended); coverage != "" {
		title(2, "Evidence coverage")
		fmt.Fprintln(&b)
		code(strings.TrimSuffix(coverage, "\n"))
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func PrintFinding(out io.Writer, f scan.Finding, reviewed string) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%s · %s\n%s · %s severity · %s confidence\n%s\n%s\n", f.Title, f.ID, f.Entity, f.Severity, f.Confidence, f.Description, f.Recommendation)
	fmt.Fprintf(&b, "First seen %s\nLast seen %s\n", f.FirstSeen, f.LastSeen)
	if reviewed != "" {
		fmt.Fprintf(&b, "Reviewed %s\n", reviewed)
	}
	for _, e := range f.Evidence {
		fmt.Fprintf(&b, "%s · %s · %s · %s\n", e.Source, e.Object, e.Value, e.ObservedAt)
	}
	_, err := io.WriteString(out, terminalText(b.String()))
	return err
}

var htmlReport = template.Must(template.New("report").Funcs(template.FuncMap{"data": textData}).Parse(`<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'">
<title>NACHT · {{.Profile}} · {{.ID}}</title>
<style>
:root{color-scheme:dark;background:#111713;color:#dce7df;font:16px/1.55 system-ui}
body{max-width:76rem;margin:auto;padding:clamp(1rem,4vw,3rem)}
h1,h2{color:#a7d6b1;margin:0 0 .45rem} section{margin:2rem 0}
code,pre,td:first-child{font-family:ui-monospace,Consolas,monospace}
pre{white-space:pre-wrap;overflow-wrap:anywhere;max-height:28rem;overflow:auto;background:#182019;padding:1rem}
table{width:100%;border-collapse:collapse;overflow-wrap:anywhere} td,th{text-align:left;padding:.6rem;border-bottom:1px solid #354238;vertical-align:top}
summary{cursor:pointer;color:#a7d6b1}.WARNING,.medium{color:#ebc27b}.ERROR,.TIMEOUT,.high,.critical{color:#f3a09b}.UNAVAILABLE,.SKIPPED,.meta{color:#a7b3ab}
</style>
<main><header><h1>NACHT · {{.Profile}}</h1><p class="meta">{{.Version}} · {{.Status}} · <code>{{.ID}}</code><br>{{.Started}} to {{.Completed}}</p></header>
<section><h2>Checks</h2><table><thead><tr><th>Status</th><th>Check and evidence</th></tr></thead><tbody>
{{range .Checks}}<tr><td class="{{.Status}}">{{.Status}}</td><td><strong>{{.Name}}</strong><br>{{.Summary}}
<details><summary>Check details</summary><p>{{.Description}}<br><span class="meta">{{.Started}} to {{.Completed}} · {{.DurationMS}} ms</span></p>
{{if .Error}}<p>{{.Error}}</p>{{end}}{{if .Recommendation}}<p>{{.Recommendation}}</p>{{end}}
{{range .Evidence}}<p>{{.Source}} · {{.Object}} · {{.Value}}<br><span class="meta">{{.ObservedAt}}</span></p>{{end}}
{{if .Data}}<pre>{{data .Data}}</pre>{{end}}</details></td></tr>{{end}}</tbody></table></section>
<section><h2>Findings</h2>{{range .Findings}}<details><summary><span class="{{.Severity}}">{{.Severity}}</span> · {{.Title}} · {{.Entity}}</summary>
<p>{{.Category}} · {{.Confidence}} confidence · {{.Lifecycle}} · <code>{{.ID}}</code></p><p>{{.Description}}</p><p>{{.Recommendation}}</p>
<p class="meta">First seen {{.FirstSeen}} · Last seen {{.LastSeen}}</p>
<ul>{{range .Evidence}}<li>{{.Source}} · {{.Object}} · {{.Value}} · {{.ObservedAt}}</li>{{end}}</ul></details>
{{else}}<p>No findings recorded. Check the collection statuses above for available coverage.</p>{{end}}</section>
{{if .Coverage}}<section><h2>Evidence coverage</h2><pre>{{.Coverage}}</pre></section>{{end}}</main>
</html>`))

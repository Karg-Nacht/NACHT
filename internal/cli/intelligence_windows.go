// SPDX-License-Identifier: GPL-3.0-only

package cli

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"nacht/internal/display"
	"nacht/internal/report"
	"nacht/internal/scan"
	"nacht/internal/security"
)

func (o *options) addIntelligence(root *cobra.Command) {
	root.AddCommand(o.scanCommand(), o.securityCommand(), o.reportsCommand(), o.analysisCommand())
}

type scanOptions struct {
	json, details, plan, progress bool
	schema, eventWindow           string
	groups, include               []string
	duration                      time.Duration
}

func (o *options) scanCommand() *cobra.Command {
	options := scanOptions{}
	validate := func(cmd *cobra.Command, args []string) error {
		if err := cobra.NoArgs(cmd, args); err != nil {
			return err
		}
		if cmd.Flags().Changed("schema") && (options.schema != "evidence-v1" || !options.json || options.plan) {
			return errors.New("--schema requires evidence-v1, --json and a scan without --plan")
		}
		if cmd.Flags().Changed("event-window") &&
			(options.schema != "evidence-v1" || !slices.Contains([]string{"quick", "standard", "extended"}, options.eventWindow)) {
			return errors.New("--event-window requires quick, standard or extended with --json --schema evidence-v1")
		}
		return nil
	}
	cmd := &cobra.Command{Use: "scan", Short: "Run a system inspection profile", Args: validate,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return o.scanWith(cmd, scan.Profile(o.app.Settings.Scans.DefaultProfile), options)
		}}
	f := cmd.PersistentFlags()
	f.BoolVar(&options.json, "json", false, "write only structured JSON to stdout")
	f.StringVar(&options.schema, "schema", "", "optional evidence-v1 schema for scan JSON")
	f.StringVar(&options.eventWindow, "event-window", "", "native event lookback: quick, standard or extended")
	f.BoolVar(&options.details, "details", false, "include evidence and collected values in text output")
	f.BoolVar(&options.plan, "plan", false, "show the exact scope without collecting")
	f.BoolVar(&options.progress, "progress", false, "show check progress on stderr")
	f.StringSliceVar(&options.groups, "checks", nil, "custom scan categories or check IDs")
	f.StringSliceVar(&options.include, "include", nil, "include individually selected check IDs")
	f.DurationVar(&options.duration, "duration", 0, "performance observation period, from 1s to 10m")
	for _, profile := range scan.Profiles() {
		cmd.AddCommand(&cobra.Command{Use: string(profile), Short: "Run the " + string(profile) + " profile", Args: validate,
			RunE: func(cmd *cobra.Command, _ []string) error { return o.scanWith(cmd, profile, options) }})
	}
	var extendedChecks bool
	list := &cobra.Command{Use: "checks", Short: "List registered check IDs, groups and profiles",
		Args: func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("schema") || cmd.Flags().Changed("event-window") {
				return errors.New("--schema and --event-window are only available when running a scan")
			}
			return cobra.NoArgs(cmd, args)
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			engine, err := o.app.Scans()
			if err != nil {
				return err
			}
			checks := engine.Checks()
			if extendedChecks {
				checks = engine.ExtendedChecks()
			}
			if options.json {
				return output(cmd, checks)
			}
			for _, c := range checks {
				fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s\t%v\t%s\n", c.ID, c.Category, c.Timeout, c.Profiles, c.Description)
			}
			return nil
		}}
	list.Flags().BoolVar(&extendedChecks, "extended", false, "include evidence-v1 checks")
	cmd.AddCommand(list)
	return cmd
}

func (o *options) scanWith(cmd *cobra.Command, profile scan.Profile, options scanOptions) error {
	extended := cmd.Flags().Changed("schema")
	engine, err := o.app.Scans()
	if err != nil {
		return err
	}
	req := scan.Request{Profile: profile, Scope: options.groups, Include: options.include, Input: scan.Input{Duration: options.duration, Extended: extended, EventWindow: options.eventWindow}}
	scope, err := engine.Scope(req)
	if err != nil {
		return err
	}
	if cmd.Flags().Changed("event-window") {

		if !slices.ContainsFunc(scope, func(check scan.Check) bool { return check.ID == "system.events" }) {
			return errors.New("--event-window requires the system.events check")
		}
	}
	if options.plan && options.json {
		return output(cmd, scope)
	}
	if options.plan || profile == scan.Custom {
		writer := cmd.ErrOrStderr()
		if options.plan {
			writer = cmd.OutOrStdout()
		}
		for _, c := range scope {
			fmt.Fprintf(writer, "%s\t%s\n", c.ID, c.Name)
		}
		if options.plan {
			return nil
		}
	}
	var progress func(scan.Progress)
	if options.progress {
		progress = func(p scan.Progress) {
			fmt.Fprintf(cmd.ErrOrStderr(), "%s %s %d/%d %s %s · %s\n", p.Profile, p.Phase, p.Completed,
				p.Total, p.CheckID, p.Status, p.Elapsed.Round(time.Millisecond))
		}
	}
	record, err := o.app.ScanAndStore(cmd.Context(), req, progress)
	if record.ID == "" {
		return err
	}
	var writeErr error
	if extended {
		writeErr = output(cmd, report.Extended(record))
	} else if options.json {
		writeErr = output(cmd, record)
	} else {
		writeErr = report.Print(cmd.OutOrStdout(), record, options.details)
	}
	if writeErr != nil {
		return errors.Join(writeErr, err)
	}
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			fmt.Fprintln(cmd.ErrOrStderr(), display.Clean(err.Error()))
			return resultExit(6)
		}
		return err
	}
	switch record.Status {
	case "PARTIAL":
		return resultExit(6)
	case "FAILED":
		return resultExit(7)
	default:
		return nil
	}
}

func (o *options) securityCommand() *cobra.Command {
	var jsonOut bool
	var severity, category, confidence string
	var status *cobra.Command
	parent := &cobra.Command{Use: "security", Short: "Inspect security findings and rule evidence", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error { return status.RunE(cmd, args) }}
	parent.PersistentFlags().BoolVar(&jsonOut, "json", false, "write structured JSON")
	status = &cobra.Command{Use: "status", Short: "Show security coverage and finding count", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		record, err := o.app.Reports().LatestSecurity()
		if err != nil {
			return err
		}
		if jsonOut {
			return output(cmd, map[string]any{"enabled": o.app.Settings.Security.Enabled, "rules_version": security.RuleVersion, "findings": len(record.Findings),
				"latest_scan_id": record.ID, "latest_scan_status": record.Status})
		}
		status := "No security review recorded"
		if record.ID != "" {
			status = fmt.Sprintf("%s · %d findings · scan %s", record.Status, len(record.Findings), record.ID)
		}
		_, err = fmt.Fprintf(cmd.OutOrStdout(), "Local security review · enabled %t · rule version %d\n%s\n", o.app.Settings.Security.Enabled, security.RuleVersion, status)
		return err
	}}
	findings := &cobra.Command{Use: "findings", Short: "List findings from the latest security review", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		values, err := o.app.Reports().SecurityFindings()
		if err != nil {
			return err
		}
		filtered, err := filterFindings(values, severity, confidence, category)
		if err != nil {
			return err
		}
		if jsonOut {
			return output(cmd, filtered)
		}
		for _, f := range filtered {
			fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s\t%s\t%s\n", f.ID, f.Severity, f.Confidence, f.Category, display.Clean(f.Title))
		}
		if len(filtered) == 0 {
			fmt.Fprintln(cmd.OutOrStdout(), "No matching findings in the latest recorded security review.")
		}
		return nil
	}}
	findings.Flags().StringVar(&severity, "severity", "", "severity from info to critical")
	findings.Flags().StringVar(&confidence, "confidence", "", "low, medium or high confidence")
	findings.Flags().StringVar(&category, "category", "", "rule category")
	inspect := &cobra.Command{Use: "inspect FINDING_ID", Short: "Show finding evidence and review state", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		f, err := o.finding(args[0])
		if err != nil {
			return err
		}
		reviewed, err := o.app.Reports().Reviewed(f.ID)
		if err != nil {
			return err
		}
		if jsonOut {
			return output(cmd, struct {
				scan.Finding
				Reviewed *time.Time `json:"reviewed_at,omitempty"`
			}{f, nonzeroTime(reviewed)})
		}
		reviewTime := ""
		if !reviewed.IsZero() {
			reviewTime = reviewed.Local().Format(time.RFC3339)
		}
		return report.PrintFinding(cmd.OutOrStdout(), f, reviewTime)
	}}
	review := &cobra.Command{Use: "review FINDING_ID", Short: "Record a review in NACHT local state", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		if _, err := o.finding(args[0]); err != nil {
			return err
		}
		if err := o.app.Reports().Review(cmd.Context(), args[0]); err != nil {
			return err
		}
		if jsonOut {
			return output(cmd, map[string]string{"reviewed": args[0]})
		}
		_, err := fmt.Fprintln(cmd.OutOrStdout(), "Reviewed", args[0])
		return err
	}}
	rules := &cobra.Command{Use: "rules", Short: "List the deterministic security rules", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		values := security.Rules()
		if jsonOut {
			return output(cmd, map[string]any{"version": security.RuleVersion, "rules": values})
		}
		for _, rule := range values {
			fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s\t%s\t%s\n", rule.ID, rule.Severity, rule.Confidence, rule.Name, rule.Required)
		}
		return nil
	}}
	parent.AddCommand(status, findings, inspect, review, rules)
	return parent
}

func nonzeroTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func filterFindings(values []scan.Finding, severity, confidence, category string) ([]scan.Finding, error) {
	severity, confidence, category = strings.ToLower(severity), strings.ToLower(confidence), strings.ToLower(category)
	if severity != "" && !slices.Contains([]string{"info", "low", "medium", "high", "critical"}, severity) {
		return nil, errors.New("unknown severity")
	}
	if confidence != "" && !slices.Contains([]string{"low", "medium", "high"}, confidence) {
		return nil, errors.New("unknown confidence")
	}
	filtered := []scan.Finding{}
	for _, f := range values {
		if (severity == "" || f.Severity == severity) && (confidence == "" || f.Confidence == confidence) &&
			(category == "" || f.Category == category) {
			filtered = append(filtered, f)
		}
	}
	return filtered, nil
}

func (o *options) finding(id string) (scan.Finding, error) {
	values, err := o.app.Reports().SecurityFindings()
	if err != nil {
		return scan.Finding{}, err
	}
	for _, f := range values {
		if f.ID == id {
			return f, nil
		}
	}
	return scan.Finding{}, errors.New("finding ID not present in the latest security review")
}

func (o *options) reportsCommand() *cobra.Command {
	var jsonOut bool
	var format, schema string
	root := &cobra.Command{Use: "reports", Short: "Inspect and export local scan history"}
	root.PersistentFlags().BoolVar(&jsonOut, "json", false, "write structured JSON")
	list := &cobra.Command{Use: "list", Short: "List stored scan records", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		entries, err := o.app.Reports().List()
		if jsonOut {
			return errors.Join(output(cmd, entries), err)
		}
		for _, e := range entries {
			fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s\t%s\t%d findings\n", e.ID, e.Profile, e.Status, e.Started.Format(time.RFC3339), e.Summary.Findings)
		}
		return err
	}}
	show := &cobra.Command{Use: "show SCAN_ID", Short: "Read a stored detailed report", Args: func(cmd *cobra.Command, args []string) error {
		if cmd.Flags().Changed("schema") && (schema != "evidence-v1" || !jsonOut) {
			return errors.New("--schema requires evidence-v1 and --json")
		}
		return cobra.ExactArgs(1)(cmd, args)
	}, RunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Flags().Changed("schema") || cmd.Flags().Changed("event-window") {
			envelope, err := o.app.Reports().LoadEvidence(args[0])
			if err != nil {
				return err
			}
			return output(cmd, envelope)
		}
		if jsonOut {
			r, err := o.app.Reports().Load(args[0])
			if err != nil {
				return err
			}
			return output(cmd, r)
		}
		envelope, err := o.app.Reports().LoadEvidence(args[0])
		if err != nil {
			return err
		}
		envelope.Record.Extended = &envelope.Snapshot
		return report.Render(cmd.OutOrStdout(), envelope.Record, "txt")
	}}
	show.Flags().StringVar(&schema, "schema", "", "optional evidence-v1 schema for stored JSON")
	export := &cobra.Command{Use: "export SCAN_ID", Short: "Save a local report file", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		store := o.app.Reports()
		r, err := store.Load(args[0])
		if err != nil {
			return err
		}
		if format == "" {
			format = o.app.Settings.Reports.Format
		}
		filename, err := store.Export(r, format)
		if err != nil {
			return err
		}
		if jsonOut {
			return output(cmd, map[string]string{"report_path": filename})
		}
		_, err = fmt.Fprintln(cmd.OutOrStdout(), filename)
		return err
	}}
	export.Flags().StringVar(&format, "format", "", "html, json, markdown or txt")
	compare := &cobra.Command{Use: "compare SCAN_ID_A SCAN_ID_B", Short: "Compare check status and finding changes", Args: cobra.ExactArgs(2), RunE: func(cmd *cobra.Command, args []string) error {
		store := o.app.Reports()
		a, errA := store.Load(args[0])
		b, errB := store.Load(args[1])
		if err := errors.Join(errA, errB); err != nil {
			return err
		}
		c := report.Compare(a, b)
		if jsonOut {
			return output(cmd, c)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "%d changed check statuses · %d findings compared\n", len(c.Checks), len(c.Findings))
		for _, v := range c.Checks {
			fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s → %s\n", v.ID, v.Before, v.After)
		}
		for _, f := range c.Findings {
			fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s\n", f.ID, f.Lifecycle, display.Clean(f.Title))
		}
		return nil
	}}
	root.AddCommand(list, show, export, compare)
	root.RunE = list.RunE
	return root
}

// SPDX-License-Identifier: GPL-3.0-only

package cli

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"nacht/internal/intelligence"
	"nacht/internal/scan"
)

func (o *options) analysisCommand() *cobra.Command {
	var jsonOutput, details bool
	parent := &cobra.Command{Use: "intelligence", Short: "Run and inspect local intelligence analysis"}
	parent.PersistentFlags().BoolVar(&jsonOutput, "json", false, "write structured JSON")
	parent.PersistentFlags().BoolVar(&details, "details", false, "include evidence references and retained detail")
	write := func(cmd *cobra.Command, r intelligence.Report) error {
		if jsonOutput {
			if !details {
				r.Evidence = nil
			}
			return output(cmd, r)
		}
		return intelligence.Print(cmd.OutOrStdout(), r, details)
	}
	read := func(args []string) (intelligence.Report, error) {
		store := o.app.Intelligence()
		if len(args) == 0 {
			return store.Latest(details)
		}
		return store.Load(args[0], details)
	}
	var duration time.Duration
	var learn, progress bool
	run := &cobra.Command{Use: "run", Short: "Collect a bounded snapshot and evaluate local evidence", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		var reportProgress func(scan.Progress)
		if progress {
			reportProgress = func(p scan.Progress) {
				fmt.Fprintf(cmd.ErrOrStderr(), "%s %d/%d %s %s\n", p.Phase, p.Completed, p.Total, p.CheckID, p.Status)
			}
		}
		r, err := o.app.Analyze(cmd.Context(), duration, learn, reportProgress)
		if r.ScanID != "" {
			if outputErr := write(cmd, r); outputErr != nil {
				return errors.Join(err, outputErr)
			}
		}
		if errors.Is(err, context.DeadlineExceeded) && r.ScanID != "" {
			return resultExit(6)
		}
		return err
	}}
	run.Flags().DurationVar(&duration, "duration", 0, "resource observation period from 1s to 10m")
	run.Flags().BoolVar(&learn, "learn", false, "update local baseline and exact-digest history")
	run.Flags().BoolVar(&progress, "progress", false, "show collection progress on stderr")
	show := &cobra.Command{Use: "show [SCAN_ID]", Short: "Read the latest or a selected intelligence result", Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := read(args)
			if err != nil {
				return err
			}
			return write(cmd, r)
		}}
	list := &cobra.Command{Use: "list", Short: "List stored intelligence report IDs", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		items, err := o.app.Intelligence().List()
		if err != nil {
			return err
		}
		if jsonOutput {
			return output(cmd, items)
		}
		for _, id := range items {
			fmt.Fprintln(cmd.OutOrStdout(), id)
		}
		return nil
	}}
	var format string
	export := &cobra.Command{Use: "export [SCAN_ID]", Short: "Save a local intelligence report file", Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := read(args)
			if err != nil {
				return err
			}
			if format == "" {
				format = o.app.Settings.Reports.Format
			}
			filename, err := o.app.Intelligence().Export(r, format, details)
			if err != nil {
				return err
			}
			if jsonOutput {
				return output(cmd, map[string]string{"report_path": filename})
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), filename)
			return err
		}}
	export.Flags().StringVar(&format, "format", "", "html, json, markdown or txt")
	reset := &cobra.Command{Use: "reset-baseline", Short: "Clear the local learned baseline", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if err := o.app.Intelligence().ResetBaseline(cmd.Context()); err != nil {
			return err
		}
		if jsonOutput {
			return output(cmd, map[string]bool{"baseline_reset": true})
		}
		_, err := fmt.Fprintln(cmd.OutOrStdout(), "Local baseline reset.")
		return err
	}}
	rules := &cobra.Command{Use: "rules", Short: "List versioned behavioral evidence rules", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		values := intelligence.Rules()
		if err := intelligence.ValidateRules(values); err != nil {
			return err
		}
		if jsonOutput {
			return output(cmd, values)
		}
		for _, r := range values {
			fmt.Fprintf(cmd.OutOrStdout(), "%s v%d\t%s\t%s\n", r.ID, r.Version, r.Severity, r.Title)
		}
		return nil
	}}
	parent.AddCommand(run, show, list, export, reset, rules)
	return parent
}

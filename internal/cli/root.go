// SPDX-License-Identifier: GPL-3.0-only

package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"nacht/internal/app"
	"nacht/internal/audit"
	"nacht/internal/config"
	"nacht/internal/control"
	"nacht/internal/display"
	"nacht/internal/tui"
)

type options struct {
	app         *app.App
	warning     string
	diagnostics *audit.Diagnostics
}

type resultExit int

func (e resultExit) Error() string { return fmt.Sprintf("scan exited with status %d", e) }

func Run(ctx context.Context, args []string, out, stderr io.Writer, version string) int {
	o := &options{}
	cmd := root(version, out, stderr, o)
	defer func() {
		if o.diagnostics != nil {
			o.diagnostics.Close()
		}
	}()
	cmd.SetArgs(args)
	if err := cmd.ExecuteContext(ctx); err != nil {
		var scanExit resultExit
		if errors.As(err, &scanExit) {
			return int(scanExit)
		}
		fmt.Fprintln(stderr, err)
		switch {
		case errors.Is(err, control.ErrReadOnly):
			return 5
		case errors.Is(err, control.ErrConfirmation):
			return 2
		case errors.Is(err, control.ErrPermission):
			return 3
		case errors.Is(err, control.ErrUnsupported):
			return 4
		case errors.Is(err, context.Canceled):
			return 130
		default:
			return 1
		}
	}
	return 0
}

func root(version string, out, stderr io.Writer, o *options) *cobra.Command {
	var configPath string
	var verbose bool
	root := &cobra.Command{
		Use: "nacht", Short: "Monitor and manage the local computer",
		Version: version, SilenceUsage: true, SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			if control.ReadOnly && cmd.Annotations["host_mutation"] == "true" {
				return control.ErrReadOnly
			}
			if cmd.Name() == "version" {
				return nil
			}
			result := config.Bootstrap(cmd.Context(), configPath)
			if err := cmd.Context().Err(); err != nil {
				return err
			}
			auditLog := audit.Log{Path: result.Paths.Audit}
			if err := auditLog.Initialize(); err != nil {
				auditLog.Err = err
				result.Warnings = append(result.Warnings, fmt.Errorf("audit: %w", err))
			}
			var logWriter io.Writer = io.Discard
			sink, sinkErr := audit.OpenDiagnostics(result.Paths.Logs)
			if sinkErr == nil {
				logWriter = sink
				o.diagnostics = sink
			} else {
				result.Warnings = append(result.Warnings, fmt.Errorf("diagnostic log: %w", sinkErr))
			}
			level := slog.LevelInfo
			if verbose {
				level = slog.LevelDebug
				logWriter = io.MultiWriter(stderr, logWriter)
			}
			logger := slog.New(slog.NewJSONHandler(logWriter, &slog.HandlerOptions{Level: level}))
			var warnings []string
			for _, err := range result.Warnings {
				warnings = append(warnings, display.Clean(err.Error()))
			}
			if len(warnings) > 0 {
				o.warning = strings.Join(warnings, "; ")
				fmt.Fprintln(stderr, "Startup warning:", o.warning)
			}
			o.app = app.New(result.Settings, version, logger)
			o.app.Paths = result.Paths
			o.app.Control.Audit = auditLog

			return nil
		},
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			file, ok := out.(*os.File)
			if !ok || !term.IsTerminal(int(file.Fd())) || !term.IsTerminal(int(os.Stdin.Fd())) {
				return errors.New("interactive mode requires a terminal; use nacht status or nacht --help")
			}
			return tui.Run(cmd.Context(), o.app, o.warning)
		},
	}
	if control.ReadOnly {
		root.Short = "Inspect the local Windows computer"
	}
	root.SetOut(out)
	root.SetErr(stderr)
	root.PersistentFlags().StringVar(&configPath, "config", "", "load settings from this TOML file")
	root.PersistentFlags().BoolVar(&verbose, "verbose", false, "log collector details to stderr")
	root.CompletionOptions.DisableDefaultCmd = true
	root.AddCommand(o.status(), o.processList(), o.storage(), o.doctor(), o.serviceList(), o.processCommand(), o.serviceCommand(), o.capabilities(), o.providers(), o.system(),
		&cobra.Command{
			Use: "version", Short: "Print the NACHT version", Args: cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				_, err := fmt.Fprintf(cmd.OutOrStdout(), "NACHT %s\n", version)
				return err
			},
		})
	o.addIntelligence(root)
	return root
}

func output(cmd *cobra.Command, value any) error {
	encoder := json.NewEncoder(cmd.OutOrStdout())
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func jsonFlag(cmd *cobra.Command, value *bool) {
	cmd.Flags().BoolVar(value, "json", false, "write structured JSON to stdout")
}

func withCollection(cmd *cobra.Command) (context.Context, context.CancelFunc) {
	return context.WithTimeout(cmd.Context(), app.CollectionTimeout+time.Second)
}

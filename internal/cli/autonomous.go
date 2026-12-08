// SPDX-License-Identifier: GPL-3.0-only

package cli

import (
	"errors"
	"fmt"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"
	"nacht/internal/config"
	"nacht/internal/core"
	"nacht/internal/display"
)

func (o *options) capabilities() *cobra.Command {
	list := func(cmd *cobra.Command, id string, force, json bool) error {
		capabilities := o.app.Discover(cmd.Context(), force)
		if err := cmd.Context().Err(); err != nil {
			return err
		}
		if id != "" {
			for _, capability := range capabilities {
				if capability.ID != id {
					continue
				}
				if json {
					return output(cmd, capability)
				}
				w := cmd.OutOrStdout()
				fmt.Fprintf(w, "%s (%s)\n%s\nStatus: %s\nProvider: %s\nLast update: %s\n",
					capability.Name, capability.ID, capability.Description, capability.Status, display.Text(capability.Selected), stamp(capability.Updated))
				if capability.Preferred != "" {
					fmt.Fprintf(w, "Preferred: %s\n", display.Clean(capability.Preferred))
				}
				if len(capability.Alternatives) > 0 {
					fmt.Fprintln(w, "Alternatives:", capability.Alternatives)
				}
				if len(capability.Permissions) > 0 {
					fmt.Fprintln(w, "Required access:", capability.Permissions)
				}
				if capability.Reason != "" {
					fmt.Fprintln(w, display.Clean(capability.Reason))
				}
				return nil
			}
			return fmt.Errorf("unknown capability %q", id)
		}
		if json {
			return output(cmd, capabilities)
		}
		return printCapabilities(cmd, capabilities)
	}
	var listJSON, inspectJSON, rescanJSON bool
	parent := &cobra.Command{Use: "capabilities", Short: "List detected local capabilities", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error { return list(cmd, "", false, listJSON) }}
	inspect := &cobra.Command{Use: "inspect CAPABILITY", Short: "Inspect a capability and its sources", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error { return list(cmd, args[0], false, inspectJSON) }}
	rescan := &cobra.Command{Use: "rescan", Short: "Force local discovery in this NACHT session", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error { return list(cmd, "", true, rescanJSON) }}
	jsonFlag(parent, &listJSON)
	jsonFlag(inspect, &inspectJSON)
	jsonFlag(rescan, &rescanJSON)
	parent.AddCommand(inspect, rescan)
	return parent
}

func printCapabilities(cmd *cobra.Command, capabilities []core.Assessment) error {
	tw := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "CAPABILITY\tSTATUS\tPROVIDER\tREASON")
	for _, capability := range capabilities {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", capability.ID, capability.Status, display.Text(capability.Selected), display.Clean(capability.Reason))
	}
	return tw.Flush()
}

func (o *options) providers() *cobra.Command {
	show := func(cmd *cobra.Command, id string, json, details bool) error {
		o.app.Discover(cmd.Context(), false)
		if err := cmd.Context().Err(); err != nil {
			return err
		}
		providers := o.app.Registry().Providers()
		if id != "" {
			for _, p := range providers {
				if p.ID != id {
					continue
				}
				if json {
					return output(cmd, p)
				}
				w := cmd.OutOrStdout()
				fmt.Fprintf(w, "%s (%s)\nDiscovery: %s\nHealth: %s\nLast probe: %s\nLast collection: %s\nTimeout: %s\n",
					p.Name, p.ID, p.Discovery, p.Health, stamp(p.LastProbe), stamp(p.LastSuccess), p.Timeout)
				fmt.Fprintln(w, "Capabilities:", p.Capabilities)
				fmt.Fprintln(w, "Selected for:", p.Selected)
				if p.LastError != "" {
					fmt.Fprintln(w, display.Clean(p.LastError))
				}
				return nil
			}
			return fmt.Errorf("unknown provider %q", id)
		}
		if json {
			return output(cmd, providers)
		}
		return printProviders(cmd, providers, details)
	}
	list := func(name, label string, details bool) *cobra.Command {
		var json bool
		cmd := &cobra.Command{Use: name, Short: label, Args: cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error { return show(cmd, "", json, details) }}
		jsonFlag(cmd, &json)
		return cmd
	}
	parent := list("providers", "Show local provider status", true)
	var inspectJSON bool
	inspect := &cobra.Command{Use: "inspect PROVIDER", Short: "Inspect a provider and its health", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error { return show(cmd, args[0], inspectJSON, true) }}
	jsonFlag(inspect, &inspectJSON)
	update := func(cmd *cobra.Command, id, provider string) error {
		if err := o.app.Registry().ValidatePreference(id, provider); err != nil {
			return err
		}
		if o.app.Paths.Config == "" {
			return errors.New("user configuration path is unavailable")
		}
		if err := config.SavePreference(cmd.Context(), o.app.Paths.Config, id, provider); err != nil {
			return err
		}
		if provider == "" {
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "Reset preference for %s\n", id)
			return err
		}
		_, err := fmt.Fprintf(cmd.OutOrStdout(), "Preferred provider for %s is %s\n", id, provider)
		return err
	}
	parent.AddCommand(list("list", "List registered providers", false), list("status", "Show provider health", true), inspect,
		&cobra.Command{Use: "prefer CAPABILITY PROVIDER", Short: "Save a preferred provider for a capability", Args: cobra.ExactArgs(2),
			RunE: func(cmd *cobra.Command, args []string) error {
				if args[1] == "" {
					return errors.New("provider ID is required")
				}
				return update(cmd, args[0], args[1])
			}},
		&cobra.Command{Use: "reset CAPABILITY", Short: "Remove a saved provider preference", Args: cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error { return update(cmd, args[0], "") }})
	return parent
}

func stamp(t *time.Time) string {
	if t == nil {
		return display.NA
	}
	return t.Local().Format(time.RFC3339)
}

func printProviders(cmd *cobra.Command, providers []core.Health, details bool) error {
	tw := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 4, 2, ' ', 0)
	if details {
		fmt.Fprintln(tw, "PROVIDER\tHEALTH\tFAILURES\tTIMEOUTS\tLAST COLLECTION\tREASON")
	} else {
		fmt.Fprintln(tw, "PROVIDER\tNAME\tDISCOVERY")
	}
	for _, p := range providers {
		if details {
			fmt.Fprintf(tw, "%s\t%s\t%d\t%d\t%s\t%s\n", p.ID, p.Health, p.Failures, p.Timeouts, stamp(p.LastSuccess), display.Clean(p.LastError))
		} else {
			fmt.Fprintf(tw, "%s\t%s\t%s\n", p.ID, p.Name, p.Discovery)
		}
	}
	return tw.Flush()
}

func (o *options) system() *cobra.Command {
	var json bool
	cmd := &cobra.Command{Use: "system", Short: "Show the local system and capability overview", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			report := o.app.Overview(cmd.Context())
			if err := cmd.Context().Err(); err != nil {
				return err
			}
			if json {
				return output(cmd, report)
			}
			out := cmd.OutOrStdout()
			host := report.System.Host
			fmt.Fprintf(out, "%s  |  %s %s  |  %s\n", display.Text(host.Hostname), display.Text(host.OS), display.Text(host.Version), report.Platform)
			fmt.Fprintf(out, "Kernel: %s\nSession: %s  |  %s\n", display.Text(host.Kernel), display.Clean(report.Permissions), display.Clean(report.Terminal))
			fmt.Fprintf(out, "CPU: %s  |  RAM: %s\n", display.Text(report.System.CPU.Model), display.Bytes(report.System.Memory.Total))
			fmt.Fprintf(out, "Mounted volumes: %d  |  Network interfaces: %d\n", len(report.System.Volumes), len(report.Network))
			return printCapabilities(cmd, report.Capabilities)
		}}
	jsonFlag(cmd, &json)
	return cmd
}

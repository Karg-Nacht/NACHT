// SPDX-License-Identifier: GPL-3.0-only

package cli

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"nacht/internal/app"
	"nacht/internal/core"
	"nacht/internal/display"
	"nacht/internal/telemetry"
)

func (o *options) status() *cobra.Command {
	var json bool
	cmd := &cobra.Command{
		Use: "status", Short: "Read live hardware and operating system status", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s := o.app.Snapshot(cmd.Context())
			if json {
				return output(cmd, s)
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "NACHT %s  |  %s  |  %s %s\n", o.app.Version, display.Text(s.Host.Hostname),
				display.Text(s.Host.OS), display.Text(s.Host.Version))
			fmt.Fprintf(out, "CPU      %s  |  %s  |  %d logical CPUs\n", display.Text(s.CPU.Model), display.Number(s.CPU.Usage), s.CPU.Logical)
			fmt.Fprintf(out, "MEMORY   %s used / %s  |  %s available\n", display.Bytes(s.Memory.Used), display.Bytes(s.Memory.Total), display.Bytes(s.Memory.Available))
			if len(s.GPUs) == 0 {
				fmt.Fprintln(out, "GPU      N/A")
			}
			for _, g := range s.GPUs {
				fmt.Fprintf(out, "GPU      %s  |  %s  |  %s  |  %s VRAM used\n",
					display.Text(g.Model), display.Number(g.Usage), display.Number(g.Temperature), display.Bytes(g.VRAMUsed))
			}
			fmt.Fprintf(out, "STORAGE  %d mounted volumes\n", len(s.Volumes))
			keys := make([]string, 0, len(s.Issues))
			for key := range s.Issues {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			for _, key := range keys {
				fmt.Fprintf(out, "  %s: %s\n", key, display.Clean(s.Issues[key]))
			}
			return cmd.Context().Err()
		},
	}
	jsonFlag(cmd, &json)
	return cmd
}

func (o *options) storage() *cobra.Command {
	var json bool
	var order string
	cmd := &cobra.Command{
		Use: "storage", Short: "List mounted volumes and capacity", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if order != "usage" && order != "mount" {
				return errors.New("storage sort must be usage or mount")
			}
			ctx, cancel := withCollection(cmd)
			defer cancel()
			values, err := o.app.Volumes(ctx)
			if order == "usage" {
				values = app.SortVolumes(values)
			}
			if json {
				return errors.Join(output(cmd, values), err)
			}
			if len(values) == 0 {
				return err
			}
			tw := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 4, 2, ' ', 0)
			fmt.Fprintln(tw, "MOUNT\tVOLUME\tPHYSICAL\tFS\tTOTAL\tUSED\tAVAILABLE\tUSAGE\tSTATE")
			for _, v := range values {
				flag := volumeState(v, o.app.Settings.Diagnostics.LowDiskWarningPercent)
				fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", display.Text(v.Mount), display.Text(v.Device),
					display.Text(v.Physical), display.Text(v.Type), display.Bytes(v.Total), display.Bytes(v.Used), display.Bytes(v.Available),
					display.Number(v.Usage), flag)
			}
			return errors.Join(tw.Flush(), err)
		},
	}
	jsonFlag(cmd, &json)
	cmd.Flags().StringVar(&order, "sort", "usage", "sort by usage or mount")
	return cmd
}

func volumeState(v telemetry.Volume, threshold float64) string {
	if v.Available.Value == nil || v.Total.Value == nil || *v.Total.Value == 0 {
		return display.NA
	}
	if 100*float64(*v.Available.Value)/float64(*v.Total.Value) < threshold {
		return "LOW SPACE"
	}
	return "OK"
}

func (o *options) doctor() *cobra.Command {
	var json, details, refresh bool
	cmd := &cobra.Command{
		Use: "doctor", Short: "Run non-destructive local system checks", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			var detail app.DetailedChecks
			var capabilities []core.Assessment
			if refresh || details {
				capabilities = o.app.Discover(ctx, refresh)
			}
			snapshot := o.app.Snapshot(ctx)
			if err := ctx.Err(); err != nil {
				return err
			}
			var checks []app.Check
			if details {
				detail = o.app.Details(ctx, snapshot, capabilities)
				checks = detail.Checks
			} else {
				checks = o.app.Checks(ctx, snapshot)
			}
			var checkErr error
			for _, check := range checks {
				if check.Status == app.Error {
					checkErr = errors.New("one or more checks returned ERROR")
					break
				}
			}
			if json {
				if details {
					return errors.Join(output(cmd, detail), checkErr)
				}
				return errors.Join(output(cmd, checks), checkErr)
			}
			out := cmd.OutOrStdout()
			for _, check := range checks {
				fmt.Fprintf(out, "%-11s %s\n  %s: %s\n", check.Status, display.Clean(check.Name),
					display.Clean(check.Description), display.Text(check.Evidence))
				if strings.TrimSpace(check.Next) != "" {
					fmt.Fprintf(out, "  Next: %s\n", display.Clean(check.Next))
				}
			}
			if details {
				return errors.Join(printCapabilities(cmd, capabilities), checkErr)
			}
			return checkErr
		},
	}
	jsonFlag(cmd, &json)
	cmd.Flags().BoolVar(&details, "details", false, "include capabilities and provider health")
	cmd.Flags().BoolVar(&refresh, "refresh", false, "force a fresh discovery pass")
	return cmd
}

// SPDX-License-Identifier: GPL-3.0-only

package cli

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"
	"nacht/internal/app"
	"nacht/internal/control"
	"nacht/internal/display"
	"nacht/internal/processes"
)

func (o *options) processList() *cobra.Command {
	var json, running bool
	var search, order string
	cmd := &cobra.Command{
		Use: "processes", Short: "List, search and sort running processes", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			sort := processes.Sort(order)
			if sort != processes.ByCPU && sort != processes.ByMemory && sort != processes.ByPID {
				return errors.New("process sort must be cpu, memory, or pid")
			}
			entries, err := o.app.Processes(cmd.Context(), true)
			values := processes.Filter(entries, search, sort, running)
			if json {
				return errors.Join(output(cmd, values), err)
			}
			tw := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 4, 2, ' ', 0)
			fmt.Fprintln(tw, "PID\tNAME\tCPU\tMEMORY\tSTATUS\tOWNER\tSTART")
			for _, p := range values {
				start := display.NA
				if p.Started != nil {
					start = p.Started.Local().Format(time.RFC3339)
				}
				fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\t%s\t%s\n", p.PID, display.Text(p.Name),
					display.Number(p.CPU), display.Bytes(p.Memory), display.Text(p.Status), display.Text(p.Owner), start)
			}
			return errors.Join(tw.Flush(), err)
		},
	}
	jsonFlag(cmd, &json)
	cmd.Flags().StringVar(&order, "sort", "cpu", "sort by cpu, memory, or pid")
	cmd.Flags().StringVar(&search, "search", "", "match process names, ignoring case")
	cmd.Flags().BoolVar(&running, "running", false, "restrict to processes reporting a running or active state")
	return cmd
}

func (o *options) processCommand() *cobra.Command {
	parent := &cobra.Command{Use: "process", Short: "Inspect or terminate an individual process"}
	var json bool
	inspect := &cobra.Command{Use: "inspect PID", Short: "Show process identity and details", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := o.processDetail(cmd, args[0])
			if err != nil {
				return err
			}
			if json {
				return output(cmd, d)
			}
			start := display.NA
			if d.Started != nil {
				start = d.Started.Local().Format(time.RFC3339)
			}
			parent, threads := display.NA, display.NA
			if d.ParentPID != nil {
				parent = fmt.Sprint(*d.ParentPID)
			}
			if d.Threads != nil {
				threads = fmt.Sprint(*d.Threads)
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s (PID %d)\nOwner: %s\nStatus: %s\nCPU: %s\nMemory: %s\nStart: %s\nParent PID: %s\nThreads: %s\nExecutable: %s\n",
				display.Text(d.Name), d.PID, display.Text(d.Owner), display.Text(d.Status), display.Number(d.CPU),
				display.Bytes(d.Memory), start, parent, threads, display.Text(d.Executable))
			return err
		},
	}
	jsonFlag(inspect, &json)
	var confirmed, force bool
	terminate := &cobra.Command{Use: "terminate PID", Short: "Request process exit, or force termination with --force", Args: cobra.ExactArgs(1),
		Annotations: map[string]string{"host_mutation": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if !confirmed {
				return fmt.Errorf("%w: pass --yes to terminate a process", control.ErrConfirmation)
			}
			d, err := o.processDetail(cmd, args[0])
			if err != nil {
				return err
			}
			kind := control.Terminate
			if force {
				kind = control.Force
			}
			return o.execute(cmd, control.Request{Kind: kind, Process: d.Entry})
		},
	}
	terminate.Flags().BoolVar(&confirmed, "yes", false, "confirm the process operation")
	terminate.Flags().BoolVar(&force, "force", false, "force exit instead of requesting a graceful exit")
	if control.ReadOnly {
		parent.Short, terminate.Hidden = "Inspect an individual process", true
	}
	parent.AddCommand(inspect, terminate)
	return parent
}

func (o *options) processDetail(cmd *cobra.Command, rawPID string) (processes.Detail, error) {
	pid, err := strconv.ParseInt(rawPID, 10, 32)
	if err != nil || pid <= 0 {
		return processes.Detail{}, errors.New("PID must be a positive 32-bit integer")
	}
	ctx, cancel := withCollection(cmd)
	defer cancel()
	d, err := processes.Inspect(ctx, int32(pid))
	if err == nil {
		d.CPU = processes.MeasureCPU(ctx, d.Entry)
	}
	return d, err
}

func (o *options) serviceList() *cobra.Command {
	var json bool
	cmd := &cobra.Command{
		Use: "services", Short: "List services from the local service manager", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, cancel := withCollection(cmd)
			defer cancel()
			values, err := o.app.Services(ctx)
			if values == nil {
				values = []control.Service{}
			}
			if json {
				return errors.Join(output(cmd, values), err)
			}
			if len(values) == 0 && err != nil {
				return err
			}
			tw := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 4, 2, ' ', 0)
			fmt.Fprintln(tw, "SERVICE\tSTATUS\tDESCRIPTION")
			for _, s := range values {
				fmt.Fprintf(tw, "%s\t%s\t%s\n", display.Text(s.Name), display.Text(s.Status), display.Text(s.DisplayName))
			}
			return errors.Join(tw.Flush(), err)
		},
	}
	jsonFlag(cmd, &json)
	return cmd
}

func (o *options) serviceCommand() *cobra.Command {
	parent := &cobra.Command{Use: "service", Short: "Inspect or control a local service"}
	var json bool
	status := &cobra.Command{Use: "status SERVICE", Aliases: []string{"inspect"}, Short: "Read the status of an exact service", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := withCollection(cmd)
			defer cancel()
			s, err := o.app.Control.Platform.Service(ctx, args[0])
			if err != nil {
				return err
			}
			if json {
				return output(cmd, s)
			}
			pid := display.NA
			if s.PID != 0 {
				pid = fmt.Sprint(s.PID)
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s\nName: %s\nState: %s\nStartup type: %s\nPID: %s\n", display.Text(s.Name),
				display.Text(s.DisplayName), display.Text(s.Status), display.Text(s.StartType), pid)
			return err
		},
	}
	jsonFlag(status, &json)
	parent.AddCommand(status)
	for _, kind := range []control.Kind{control.Start, control.Stop, control.Restart} {
		operation := strings.TrimPrefix(string(kind), "service.")
		var confirmed bool
		child := &cobra.Command{Use: operation + " SERVICE", Short: operation + " an exact service", Args: cobra.ExactArgs(1),
			Annotations: map[string]string{"host_mutation": "true"},
			RunE: func(cmd *cobra.Command, args []string) error {
				if !confirmed {
					return fmt.Errorf("%w: pass --yes to %s a service", control.ErrConfirmation, operation)
				}
				return o.execute(cmd, control.Request{Kind: kind, Service: args[0]})
			},
		}
		child.Flags().BoolVar(&confirmed, "yes", false, "confirm this service operation")
		if control.ReadOnly {
			parent.Short, child.Hidden = "Inspect a local service", true
		}
		parent.AddCommand(child)
	}
	return parent
}

func (o *options) execute(cmd *cobra.Command, request control.Request) error {
	ctx, cancel := withCollection(cmd)
	plan, err := o.app.Control.Preview(ctx, request)
	cancel()
	if err != nil {
		return err
	}
	stderr := cmd.ErrOrStderr()
	fmt.Fprintf(stderr, "%s · %s · %s\n%s\n", plan.Operation, display.Text(plan.Target), plan.Permission, plan.Impact)
	if p := plan.Process; p != nil {
		fmt.Fprintf(stderr, "%s · PID %d · CPU %s · Memory %s · Owner %s\n", display.Text(p.Name), p.PID,
			display.Number(p.CPU), display.Bytes(p.Memory), display.Text(p.Owner))
	}
	ctx, cancel = context.WithTimeout(cmd.Context(), app.OperationTimeout)
	defer cancel()
	if err := o.app.Control.Execute(ctx, plan, true); err != nil {
		return err
	}
	fmt.Fprintln(stderr, "Operation submitted successfully.")
	return nil
}

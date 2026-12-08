// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"encoding/xml"
	"errors"
	"strings"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"nacht/internal/evidence"
)

const taskDepthLimit, taskFolderLimit, taskObjectLimit = 32, 96, 512

type taskTraversal struct {
	folders, complete, denied, failed, unavailable, tasks, actions, depth int
	truncated                                                             bool
	rows                                                                  []evidence.DiagnosticRow
}

func collectTaskDiagnostics(ctx context.Context, _ *App) ([]evidence.DiagnosticRow, error) {
	stats := &taskTraversal{}
	values, err := collectTaskInventory(ctx, stats)
	taskActions(ctx, values)
	return stats.snapshot(), err
}

func (s *taskTraversal) snapshot() []evidence.DiagnosticRow {
	row := factRow("task-scheduler-traversal")
	fact(row, "folders_visited", s.folders)
	fact(row, "folders_complete", s.complete)
	fact(row, "folders_denied", s.denied)
	fact(row, "folders_failed", s.failed)
	fact(row, "unavailable_subtrees", s.unavailable)
	fact(row, "tasks_seen", s.tasks)
	fact(row, "actions_read", s.actions)
	fact(row, "maximum_depth_reached", s.depth)
	fact(row, "folder_depth_limit", taskDepthLimit)
	fact(row, "folder_limit", taskFolderLimit)
	fact(row, "task_limit", taskObjectLimit)
	fact(row, "action_limit", inventoryLimit)
	fact(row, "truncated", s.truncated)
	return append([]evidence.DiagnosticRow{row}, s.rows...)
}

func (s *taskTraversal) recordFolder(folder *ole.IDispatch, taskErr, childErr error) {
	row := factRow(privateIdentity("folder", shortcutProperty(folder, "Path")))
	fact(row, "kind", "task_folder")
	fact(row, "task_enumeration_complete", taskErr == nil)
	fact(row, "descendant_enumeration_complete", childErr == nil)
	switch {
	case taskErr == nil && childErr == nil:
		s.complete++
	case diagnosticMissing(taskErr) == evidence.Restricted || diagnosticMissing(childErr) == evidence.Restricted:
		s.denied++
	default:
		s.failed++
	}
	if childErr != nil {
		s.unavailable++
		row.Missing["descendant_coverage"] = diagnosticMissing(childErr)
	}
	if taskErr != nil {
		row.Missing["task_coverage"] = diagnosticMissing(taskErr)
	}
	if errors.Is(taskErr, evidence.Budget) || errors.Is(childErr, evidence.Budget) {
		s.truncated = true
	}
	s.rows = append(s.rows, row)
}

var taskState = map[int64]string{1: "disabled", 2: "queued", 3: "ready", 4: "running"}

func (s *taskTraversal) recordTask(task *ole.IDispatch, raw string) string {
	path := shortcutProperty(task, "Path")
	identity := privateIdentity("task", path)
	var def taskXML
	decoder := xml.NewDecoder(strings.NewReader(raw))
	decoder.CharsetReader = decodedXMLCharset
	row := factRow(identity)
	fact(row, "kind", "registered_task")
	if path != "" {
		leaf := path[strings.LastIndex(path, "\\")+1:]
		fact(row, "name", leaf)
	}
	state, err := oleutil.GetProperty(task, "State")
	if err == nil {
		textFact(row, "state", taskState[state.Val], evidence.Unknown)
		state.Clear()
	} else {
		row.Missing["state"] = diagnosticMissing(err)
	}
	if err := decoder.Decode(&def); err != nil {
		row.Reason = evidence.Malformed
		s.rows = append(s.rows, row)
		return path
	}
	fact(row, "enabled", def.Settings.Enabled == nil || *def.Settings.Enabled)
	fact(row, "hidden", def.Settings.Hidden)
	if def.Registration.Date != "" {
		fact(row, "registration_date", def.Registration.Date)
	}
	var principals, actions, triggers []string
	for _, p := range def.Principals {
		if def.Actions.Context == "" || def.Actions.Context == p.ID {
			principals = append(principals, p.Logon+"/"+p.RunLevel)
		}
	}
	for _, action := range def.Actions.Entries {
		actions = append(actions, action.XMLName.Local)
	}
	for _, trigger := range def.Triggers.Entries {
		label := trigger.XMLName.Local
		if trigger.Enabled != nil && !*trigger.Enabled {
			label += " disabled"
		}
		if trigger.Start != "" {
			label += " " + trigger.Start
		}
		if trigger.End != "" {
			label += " to " + trigger.End
		}
		triggers = append(triggers, label)
	}
	fact(row, "principal_modes", principals)
	fact(row, "action_count", len(actions))
	fact(row, "action_types", actions)
	fact(row, "triggers", triggers)
	s.rows = append(s.rows, row)
	return path
}

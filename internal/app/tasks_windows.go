// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"runtime"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"golang.org/x/sys/windows"
	"nacht/internal/core"
	"nacht/internal/evidence"
	"nacht/internal/scan"
	"nacht/internal/security"
)

type taskXML struct {
	Registration struct {
		URI  string `xml:"URI"`
		Date string `xml:"Date"`
	} `xml:"RegistrationInfo"`
	Settings struct {
		Enabled *bool `xml:"Enabled"`
		Hidden  bool  `xml:"Hidden"`
	} `xml:"Settings"`
	Principals []struct {
		ID       string `xml:"id,attr"`
		User     string `xml:"UserId"`
		Group    string `xml:"GroupId"`
		Logon    string `xml:"LogonType"`
		RunLevel string `xml:"RunLevel"`
	} `xml:"Principals>Principal"`
	Actions struct {
		Context string `xml:"Context,attr"`
		Entries []struct {
			XMLName   xml.Name
			Command   string `xml:"Command"`
			Arguments string `xml:"Arguments"`
		} `xml:",any"`
	} `xml:"Actions"`
	Triggers struct {
		Entries []struct {
			XMLName xml.Name
			Enabled *bool  `xml:"Enabled"`
			Start   string `xml:"StartBoundary"`
			End     string `xml:"EndBoundary"`
		} `xml:",any"`
	} `xml:"Triggers"`
}

func decodeWindowsOutput(raw []byte) []byte {
	little := len(raw) >= 2 && (bytes.HasPrefix(raw, []byte{0xff, 0xfe}) ||
		len(raw) >= 4 && raw[1] == 0 && raw[3] == 0)
	if !little {
		return bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf})
	}
	raw = bytes.TrimPrefix(raw, []byte{0xff, 0xfe})
	words := make([]uint16, len(raw)/2)
	for i := range words {
		words[i] = binary.LittleEndian.Uint16(raw[i*2:])
	}
	return []byte(string(utf16.Decode(words)))
}

func (a *App) scanTasks(ctx context.Context, input scan.Input) scan.Result {
	if input.Extended {
		var diagnostics scan.Result
		var sources []diagnosticSource
		for _, source := range diagnosticSources {
			if source.check == "startup.tasks" {
				sources = append(sources, source)
			}
		}
		values, err := a.collectDiagnostics(ctx, &diagnostics, sources)
		result := a.securityInventory(ctx, values, "scheduled task actions", err, core.NativeTrust)
		result.Intelligence, result.Observations, result.Attempts = diagnostics.Intelligence, diagnostics.Observations, diagnostics.Attempts
		return result
	}
	values, err := core.RunNative(ctx, a.Registry(), core.NativeAutomation, 4*time.Second, collectTaskScheduler)
	return a.securityInventory(ctx, values, "scheduled task actions", err, core.NativeTrust)
}

func collectTaskScheduler(ctx context.Context) ([]security.Object, error) {
	return collectTaskInventory(ctx, nil)
}

func collectTaskInventory(ctx context.Context, stats *taskTraversal) ([]security.Object, error) {
	var values []security.Object
	err := automation("Schedule.Service", func(scheduler *ole.IDispatch) error {
		connection, err := oleutil.CallMethod(scheduler, "Connect")
		if err != nil {
			return err
		}
		connection.Clear()
		return withDispatch(oleutil.CallMethod(scheduler, "GetFolder", `\`))(func(root *ole.IDispatch) error {
			return visitTaskFolder(ctx, root, 0, &values, stats)
		})
	})
	return values, err
}

func visitTaskFolder(ctx context.Context, folder *ole.IDispatch, depth int, values *[]security.Object, stats *taskTraversal) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if depth >= taskDepthLimit {
		if stats != nil {
			stats.unavailable++
			stats.truncated = true
		}
		return evidence.Budget
	}
	if stats != nil {
		if stats.folders >= taskFolderLimit {
			stats.truncated = true
			stats.unavailable++
			return evidence.Budget
		}
		stats.folders++
		stats.depth = max(stats.depth, depth)
	}
	taskErr := withDispatch(oleutil.CallMethod(folder, "GetTasks", 1))(func(tasks *ole.IDispatch) error {
		return walkDispatch(tasks, func(task *ole.IDispatch) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			if len(*values) >= inventoryLimit || stats != nil && stats.tasks >= taskObjectLimit {
				if stats != nil {
					stats.truncated = true
				}
				return evidence.Budget
			}
			if stats != nil {
				stats.tasks++
			}
			xmlText, err := oleutil.GetProperty(task, "Xml")
			if err != nil {
				if stats != nil {
					row := factRow(privateIdentity("task", shortcutProperty(task, "Path")))
					fact(row, "kind", "registered_task")
					row.Reason, row.Native = diagnosticMissing(err), windowsErrorCode(err)
					stats.rows = append(stats.rows, row)
				}
				return err
			}
			raw := xmlText.ToString()
			xmlText.Clear()
			if len(raw) > 1<<20 {
				return errors.New("scheduled task definition exceeded collection limit")
			}
			var taskPath string
			if stats != nil {
				taskPath = stats.recordTask(task, raw)
			}
			rows, err := parseTasks(ctx, []byte(raw))
			for i := range rows {
				rows[i].TaskPath = taskPath
				if len(*values) >= inventoryLimit {
					if stats != nil {
						stats.truncated = true
					}
					return evidence.Budget
				}
				if rows[i].Name == "" {
					if stats == nil {
						taskPath = shortcutProperty(task, "Path")
					}
					rows[i].Name = taskPath
					rows[i].ID = fmt.Sprintf("%s:%d", rows[i].Name, i)
				}
				*values = append(*values, rows[i])
			}
			if stats != nil && stats.tasks%32 == 0 {
				stats.actions = len(*values)
				taskActions(ctx, *values)
				publishDiagnostic(ctx, stats.snapshot())
			}
			return err
		})
	})
	folderErr := withDispatch(oleutil.CallMethod(folder, "GetFolders", 0))(func(folders *ole.IDispatch) error {
		return walkDispatch(folders, func(child *ole.IDispatch) error {
			return visitTaskFolder(ctx, child, depth+1, values, stats)
		})
	})
	if stats != nil {
		stats.recordFolder(folder, taskErr, folderErr)
		stats.actions = len(*values)
	}
	return errors.Join(taskErr, folderErr)
}

func walkDispatch(collection *ole.IDispatch, visit func(*ole.IDispatch) error) error {
	count, err := oleutil.GetProperty(collection, "Count")
	if err != nil {
		return err
	}
	n := count.Val
	count.Clear()
	var failure error
	for index := int64(1); index <= n && index <= inventoryLimit; index++ {
		err := withDispatch(oleutil.GetProperty(collection, "Item", int32(index)))(visit)
		if err != nil && failure == nil {
			failure = err
		}
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, evidence.Budget) {
			return err
		}
	}
	if n > inventoryLimit {
		return errors.Join(failure, evidence.Budget)
	}
	return failure
}

func withDispatch(value *ole.VARIANT, err error) func(func(*ole.IDispatch) error) error {
	return func(use func(*ole.IDispatch) error) error {
		if err != nil {
			return err
		}
		defer value.Clear()
		dispatch := value.ToIDispatch()
		if dispatch == nil {
			return errors.New("Windows automation object unavailable")
		}
		return use(dispatch)
	}
}

func decodedXMLCharset(label string, in io.Reader) (io.Reader, error) {
	if strings.EqualFold(label, "utf-16") {
		return in, nil
	}
	return nil, fmt.Errorf("unsupported Windows XML encoding %q", label)
}

func parseTasks(ctx context.Context, xmlData []byte) ([]security.Object, error) {
	decoder := xml.NewDecoder(bytes.NewReader(xmlData))
	decoder.CharsetReader = decodedXMLCharset
	var result []security.Object
	for {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return result, nil
		}
		if err != nil {
			return result, err
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "Task" {
			continue
		}
		var task taskXML
		if err := decoder.DecodeElement(&task, &start); err != nil {
			return result, err
		}
		enabled := true
		if task.Settings.Enabled != nil {
			enabled = *task.Settings.Enabled
		}
		user := ""
		for _, principal := range task.Principals {
			if task.Actions.Context == "" || principal.ID == task.Actions.Context {
				user = principal.User
				if user == "" {
					user = principal.Group
				}
				break
			}
		}
		var triggers []string
		for _, t := range task.Triggers.Entries {
			triggers = append(triggers, t.XMLName.Local)
		}
		for i, action := range task.Actions.Entries {
			if len(result) == inventoryLimit {
				return result, errors.New("scheduled task action collection limit reached")
			}
			target := ""
			if action.XMLName.Local == "Exec" {
				target = normalizeTarget(action.Command)
			}
			result = append(result, security.Object{ID: fmt.Sprintf("%s:%d", task.Registration.URI, i), Name: task.Registration.URI,
				Source: "Task Scheduler", Category: "startup", Path: target, Arguments: action.Arguments,
				Owner: user, Enabled: &enabled, State: action.XMLName.Local, Trigger: strings.Join(triggers, ", "),
				ActionIndex: i, ExplicitTarget: action.XMLName.Local == "Exec" && target != ""})
		}
	}
}

func (a *App) readShortcut(ctx context.Context, path string) (string, string) {
	flags, err := windows.GetFileAttributes(windows.StringToUTF16Ptr(path))
	if err != nil || flags&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		return "", ""
	}
	type shortcutTarget struct{ target, arguments string }
	value, _ := core.RunNative(ctx, a.Registry(), core.NativeAutomation, 4*time.Second, func(_ context.Context) (shortcutTarget, error) {
		var value shortcutTarget
		err := automation("WScript.Shell", func(shell *ole.IDispatch) error {
			// Load an in-memory shortcut without saving or resolving it.
			return withDispatch(oleutil.CallMethod(shell, "CreateShortcut", path))(func(shortcut *ole.IDispatch) error {
				value.target = normalizeTarget(shortcutProperty(shortcut, "TargetPath"))
				value.arguments = shortcutProperty(shortcut, "Arguments")
				return nil
			})
		})
		return value, err
	})
	return value.target, value.arguments
}

func automation(program string, use func(*ole.IDispatch) error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED)
	var status *ole.OleError
	if err != nil && (!errors.As(err, &status) || status.Code() != 1) {
		return windowsInventoryError(err)
	}
	defer ole.CoUninitialize()
	var shell *ole.IUnknown
	if strings.HasPrefix(program, "{") {
		class, classErr := ole.CLSIDFromString(program)
		if classErr != nil {
			return classErr
		}
		shell, err = ole.CreateInstance(class, ole.IID_IUnknown)
	} else {
		shell, err = oleutil.CreateObject(program)
	}
	if err != nil {
		return windowsInventoryError(err)
	}
	defer shell.Release()
	dispatch, err := shell.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return windowsInventoryError(err)
	}
	defer dispatch.Release()
	return windowsInventoryError(use(dispatch))
}

func shortcutProperty(dispatch *ole.IDispatch, name string) string {
	property, err := oleutil.GetProperty(dispatch, name)
	if err != nil {
		return ""
	}
	defer property.Clear()
	return property.ToString()
}

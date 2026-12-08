// SPDX-License-Identifier: GPL-3.0-only

package app

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"nacht/internal/evidence"
)

func automationProperty(o *ole.IDispatch, name string, args ...any) (any, error) {
	value, err := oleutil.GetProperty(o, name, args...)
	if err != nil {
		return nil, err
	}
	defer value.Clear()
	return value.Value(), nil
}

func collectUpdateHistory(ctx context.Context, _ *App) ([]evidence.DiagnosticRow, error) {
	type update struct {
		row evidence.DiagnosticRow
		at  time.Time
	}
	items := []update{}
	output := func() []evidence.DiagnosticRow {
		out := make([]evidence.DiagnosticRow, 0, len(items))
		for _, item := range items {
			out = append(out, item.row)
		}
		return out
	}
	err := automation("Microsoft.Update.Session", func(session *ole.IDispatch) error {
		return withDispatch(oleutil.CallMethod(session, "CreateUpdateSearcher"))(func(searcher *ole.IDispatch) error {
			value, err := oleutil.CallMethod(searcher, "GetTotalHistoryCount")
			if err != nil {
				return err
			}
			total := int(value.Val)
			value.Clear()
			if total < 0 {
				return evidence.Malformed
			}
			const limit = 128
			const page = 32
			start := time.Now().Add(-30 * 24 * time.Hour)
			for offset := 0; offset < min(total, limit); offset += page {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				old := false
				size := min(page, total-offset)
				err := withDispatch(oleutil.CallMethod(searcher, "QueryHistory", offset, size))(func(list *ole.IDispatch) error {
					for i := 0; i < size; i++ {
						if ctx.Err() != nil {
							return ctx.Err()
						}
						err := withDispatch(oleutil.GetProperty(list, "Item", i))(func(entry *ole.IDispatch) error {
							row := factRow(fmt.Sprintf("history-position-%d", offset+i))
							raw, err := automationProperty(entry, "Date")
							at, known := raw.(time.Time)
							if err != nil || !known || at.IsZero() {
								row.Missing["occurred_at"] = evidence.Unknown
							} else if at.Before(start) {
								old = true
								return nil
							} else {
								fact(row, "occurred_at", at.UTC().Format(time.RFC3339))
							}
							if err := withDispatch(oleutil.GetProperty(entry, "UpdateIdentity"))(func(identity *ole.IDispatch) error {
								textFact(row, "update_id", updateGUID(shortcutProperty(identity, "UpdateID")), evidence.Unknown)
								revision, err := automationProperty(identity, "RevisionNumber")
								if err != nil || revision == nil {
									row.Missing["revision"] = evidence.Unknown
								} else {
									fact(row, "revision", revision)
								}
								return nil
							}); err != nil {
								row.Missing["update_identity"] = diagnosticMissing(err)
							}
							textFact(row, "title", shortcutProperty(entry, "Title"), evidence.Unknown)
							for field, prop := range map[string]string{"operation": "Operation", "result_code": "ResultCode", "hresult": "HResult"} {
								value, err := automationProperty(entry, prop)
								if err != nil || value == nil {
									row.Missing[field] = evidence.Unknown
								} else {
									fact(row, field, value)
								}
							}
							if link, err := url.Parse(shortcutProperty(entry, "SupportUrl")); err == nil && link.Scheme == "https" && link.User == nil &&
								(link.Hostname() == "support.microsoft.com" || strings.HasSuffix(link.Hostname(), ".support.microsoft.com")) {
								link.RawQuery, link.Fragment = "", ""
								fact(row, "support_url", link.String())
							}
							row.Missing["reboot_required_for_this_operation"] = evidence.Unsupported
							items = append(items, update{row, at})
							return nil
						})
						if err != nil {
							return err
						}
						if old {
							return nil
						}
					}
					return nil
				})
				publishDiagnostic(ctx, output())
				if err != nil {
					return err
				}
				if old {
					return nil
				}
			}
			if total > limit {
				return evidence.Budget
			}
			return nil
		})
	})
	slices.SortStableFunc(items, func(a, b update) int { return a.at.Compare(b.at) })
	rows := output()
	linkUpdateHistory(rows)
	return rows, err
}

func updateGUID(raw string) string {
	if len(raw) == 36 {
		raw = "{" + raw + "}"
	}
	return safeGUID(raw)
}

func linkUpdateHistory(rows []evidence.DiagnosticRow) {
	last := map[string]evidence.DiagnosticRow{}
	for _, row := range rows {
		v := row.Values
		if v["update_id"] == "" || v["revision"] == "" || v["operation"] == "" || v["occurred_at"] == "" {
			continue
		}
		key := v["update_id"] + "/" + v["revision"] + "/" + v["operation"]
		if previous, ok := last[key]; ok {
			fact(row, "previous_operation", previous.Entity)
			textFact(row, "previous_result_code", previous.Values["result_code"], evidence.Unknown)
		}
		last[key] = row
	}
}

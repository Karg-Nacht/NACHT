// SPDX-License-Identifier: GPL-3.0-only

package intelligence

import (
	"cmp"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"nacht/internal/localfile"
	"nacht/internal/scan"
)

const (
	reportSuffix   = ".result-v1.json"
	graphSuffix    = ".graph-v1.json"
	maxReportBytes = 2 << 20
	maxGraphBytes  = 8 << 20
	reportCount    = 32
	graphCount     = 8
	reportBytes    = 16 << 20
	graphBytes     = 32 << 20
)

func (s Store) Analyze(ctx context.Context, r scan.Record, capture Capture) (Report, error) {
	var out Report
	if !isHex(r.ID, 32) || !(Window{r.Started, r.Completed}).valid() {
		return out, errors.New("invalid source scan")
	}
	// Preserve analysis and history of completed checks on cancellation.
	writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	err := s.update(writeCtx, func(dir string) error {
		loaded, err := loadReport(dir, r.ID, true)
		if err == nil {
			out = loaded
			return nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		key, err := projectionKey(dir)
		if err != nil {
			return err
		}
		baseline, baselineCorrupt, baselineErr := readBaseline(dir)
		catalog, catalogCorrupt, catalogErr := readCatalog(dir)
		if capture.Learn && !r.Canceled && ctx.Err() == nil {
			capture.storageHistory = priorStorageHistory(dir, r)
		}
		out = analyze(ctx, r, capture, key, &baseline, &catalog)
		for _, state := range []struct {
			name    string
			corrupt bool
			err     error
		}{
			{"Baseline", baselineCorrupt, baselineErr}, {"Catalog", catalogCorrupt, catalogErr},
		} {
			if state.corrupt {
				out.Notes = append(out.Notes, state.name+" state was malformed. Analysis used an empty local store.")
			}
			if state.err != nil {
				out.Notes = append(out.Notes, state.name+" state could not be loaded. Analysis used an empty local store.")
			}
		}
		var saveErr error
		if ctx.Err() != nil {
			out.Canceled = true
			if capture.Learn {
				out.Learning = "interrupted"
			}
		}
		if capture.Learn && !out.Canceled {
			if baselineErr == nil {
				saveErr = errors.Join(saveErr, writeJSON(filepath.Join(dir, "baseline.json"), baseline, maxBaselineBytes))
			}
			if catalogErr == nil {
				saveErr = errors.Join(saveErr, writeJSON(filepath.Join(dir, "catalog.json"), catalog, maxCatalogBytes))
			}
		}
		if out.Learning == "eligible" {
			out.Learning = "saved"
			if baselineErr != nil || catalogErr != nil || saveErr != nil {
				out.Learning = "partial"
			}
		}
		if saveErr != nil {
			out.Notes = append(out.Notes, "Learning state could not be fully saved.")
		}
		if err := saveReport(dir, &out); err != nil {
			return errors.Join(err, saveErr)
		}
		prune(dir, out.ScanID, reportSuffix, reportCount, reportBytes, 30*24*time.Hour)
		prune(dir, out.ScanID, graphSuffix, graphCount, graphBytes, 7*24*time.Hour)
		return saveErr
	})
	// Storage failures still leave read-only analysis available to the caller
	// when the collector completed and an in-memory report could be produced.
	if out.Schema == "" && err != nil {
		var baseline Baseline
		var catalog Catalog
		capture.Learn = false
		var ephemeral [32]byte
		if _, keyErr := rand.Read(ephemeral[:]); keyErr != nil {
			return out, errors.Join(err, keyErr)
		}
		out = analyze(ctx, r, capture, ephemeral[:], &baseline, &catalog)
		out.Notes = append(out.Notes, "Local state could not be opened. Learned history is unavailable.")
	}
	return out, err
}

func priorStorageHistory(dir string, current scan.Record) []Observation {
	files, err := historyFiles(dir, graphSuffix)
	if err != nil {
		return nil
	}
	for _, file := range files[:min(3, len(files))] {
		past, err := loadReport(dir, file.id, true)
		if err != nil || past.Learning != "saved" || past.Evidence == nil ||
			!past.Window.End.Before(current.Started) || current.Started.Sub(past.Window.End) > 7*24*time.Hour {
			continue
		}
		return past.Evidence.Observations
	}
	return nil
}

func graphDigest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func saveReport(dir string, r *Report) error {
	graph, err := json.Marshal(r.Evidence)
	if err != nil {
		return err
	}
	if len(graph) > maxGraphBytes {
		r.Notes = append(r.Notes, "Evidence history exceeded its storage budget.")
	} else if err = localfile.Write(filepath.Join(dir, r.ScanID+graphSuffix), graph, true); err != nil {
		return err
	} else {
		r.EvidenceDigest = graphDigest(graph)
	}
	record := *r
	record.Evidence = nil
	return writeJSON(filepath.Join(dir, r.ScanID+reportSuffix), record, maxReportBytes)
}

func (s Store) Load(id string, detail bool) (Report, error) {
	dir, err := s.directory()
	if err != nil {
		return Report{}, err
	}
	if !isHex(id, 32) {
		return Report{}, errors.New("invalid intelligence report ID")
	}
	return loadReport(dir, id, detail)
}

func loadReport(dir, id string, detail bool) (Report, error) {
	var r Report
	data, err := readBounded(filepath.Join(dir, id+reportSuffix), maxReportBytes)
	if err != nil {
		return r, err
	}
	if json.Unmarshal(data, &r) != nil || r.Schema != Schema || r.ScanID != id || !r.Window.valid() || len(r.Results) > MaxResults ||
		len(r.Conflicts) > MaxResults || len(r.Baselines) > MaxResults || len(r.Reputation) > 512 || r.Evidence != nil {
		return Report{}, errors.New("malformed or unsupported intelligence report")
	}
	if detail && isHex(r.EvidenceDigest, 64) {
		data, err = readBounded(filepath.Join(dir, id+graphSuffix), maxGraphBytes)
		var g Graph
		if err != nil || graphDigest(data) != r.EvidenceDigest || json.Unmarshal(data, &g) != nil ||
			g.Snapshot != id || g.Schema != EvidenceSchema || !g.Window.valid() || len(g.Observations) > MaxObservations ||
			len(g.Nodes) > MaxObservations+2*MaxEdges || len(g.Edges) > MaxEdges {
			r.Notes = append(r.Notes, "The detailed evidence is unavailable or outside its retention window.")
		} else {
			r.Evidence = &g
		}
	}
	return r, nil
}

type historyFile struct {
	id   string
	size int64
	at   time.Time
}

func historyFiles(dir, suffix string) ([]historyFile, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []historyFile
	for _, entry := range entries {
		id, ok := strings.CutSuffix(entry.Name(), suffix)
		if !ok || !isHex(id, 32) || !entry.Type().IsRegular() {
			continue
		}
		info, err := entry.Info()
		if err == nil {
			files = append(files, historyFile{id, info.Size(), info.ModTime()})
		}
	}
	slices.SortFunc(files, func(a, b historyFile) int { return cmp.Or(b.at.Compare(a.at), cmp.Compare(b.id, a.id)) })
	return files, nil
}

func (s Store) Latest(detail bool) (Report, error) {
	dir, err := s.directory()
	if err != nil {
		return Report{}, err
	}
	files, err := historyFiles(dir, reportSuffix)
	if err != nil {
		return Report{}, err
	}
	for _, f := range files[:min(reportCount, len(files))] {
		r, err := loadReport(dir, f.id, detail)
		if err == nil {
			return r, nil
		}
	}
	if len(files) == 0 {
		return Report{}, os.ErrNotExist
	}
	return Report{}, fmt.Errorf("no readable intelligence reports")
}

func prune(dir, current, suffix string, count int, bytes int64, age time.Duration) {
	files, err := historyFiles(dir, suffix)
	if err != nil {
		return
	}
	slices.SortStableFunc(files, func(a, b historyFile) int {
		if a.id == current {
			return -1
		}
		if b.id == current {
			return 1
		}
		return 0
	})
	now := time.Now()
	for _, f := range files {
		if f.id == current || count > 0 && f.size <= bytes && now.Sub(f.at) <= age {
			count--
			bytes -= f.size
		} else {
			_ = os.Remove(filepath.Join(dir, f.id+suffix))
		}
	}
}

func (s Store) List() ([]string, error) {
	dir, err := s.directory()
	if err != nil {
		return nil, err
	}
	files, err := historyFiles(dir, reportSuffix)
	if errors.Is(err, os.ErrNotExist) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	ids := []string{}
	for _, f := range files[:min(reportCount, len(files))] {
		ids = append(ids, f.id)
	}
	return ids, nil
}

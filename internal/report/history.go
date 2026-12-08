// SPDX-License-Identifier: GPL-3.0-only

package report

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"nacht/internal/evidence"
	"nacht/internal/localfile"
	"nacht/internal/scan"
)

var scanID = regexp.MustCompile(`^[a-f0-9]{32}$`)
var findingID = regexp.MustCompile(`^[a-f0-9]{20}$`)

type Store struct {
	State string
	Limit int
}

type Entry struct {
	ID        string       `json:"id"`
	Version   string       `json:"version"`
	Profile   scan.Profile `json:"profile"`
	Status    string       `json:"status"`
	Started   time.Time    `json:"started_at"`
	Completed time.Time    `json:"completed_at"`
	Path      string       `json:"report_path"`
	Summary   Summary      `json:"summary"`
}

func (s Store) directory() (string, error) {
	if !filepath.IsAbs(s.State) {
		return "", errors.New("NACHT user state directory unavailable")
	}
	return filepath.Join(s.State, "scans"), nil
}

func (s Store) records() ([]os.FileInfo, error) {
	dir, err := s.directory()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var result []os.FileInfo
	for _, entry := range entries {
		id, ok := strings.CutSuffix(entry.Name(), ".json")
		if !ok || !scanID.MatchString(id) || entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
			continue
		}
		info, err := entry.Info()
		if err == nil && info.Mode().IsRegular() {
			result = append(result, info)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		a, b := result[i], result[j]
		if a.ModTime().Equal(b.ModTime()) {
			return a.Name() > b.Name()
		}
		return a.ModTime().After(b.ModTime())
	})
	return result, nil
}

func (s Store) Load(id string) (scan.Record, error) {
	r, _, err := s.loadRecord(id)
	return r, err
}

func (s Store) loadRecord(id string) (scan.Record, []byte, error) {
	if !scanID.MatchString(id) {
		return scan.Record{}, nil, errors.New("invalid scan ID")
	}
	dir, err := s.directory()
	if err != nil {
		return scan.Record{}, nil, err
	}
	raw, err := readRegular(filepath.Join(dir, id+".json"), MaxRecord)
	if err != nil {
		return scan.Record{}, nil, err
	}
	r, err := decodeRecord(raw)
	if err == nil && r.ID != id {
		err = errors.New("scan record ID does not match its filename")
	}
	return r, raw, err
}

func (s Store) List() ([]Entry, error) {
	files, err := s.records()
	if err != nil {
		return nil, err
	}
	dir, _ := s.directory()
	entries := []Entry{}
	var issues error
	for _, file := range files[:min(len(files), 250)] {
		r, err := s.Load(strings.TrimSuffix(file.Name(), ".json"))
		if err != nil {
			issues = errors.Join(issues, fmt.Errorf("%s: %w", file.Name(), err))
			continue
		}
		entries = append(entries, Entry{r.ID, r.Version, r.Profile, r.Status, r.Started, r.Completed, filepath.Join(dir, file.Name()), Summarize(r)})
	}
	return entries, issues
}

func (s Store) Save(ctx context.Context, r scan.Record) (scan.Record, error) {
	if !scanID.MatchString(r.ID) {
		return r, errors.New("invalid scan ID")
	}
	dir, err := s.directory()
	if err != nil {
		return r, err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return r, err
	}
	err = localfile.Locked(ctx, filepath.Join(dir, ".lock"), func() error {
		files, err := s.records()
		if err != nil {
			return err
		}
		unmatched := len(r.Findings)
		seen := map[string]bool{}
		for i := range r.Findings {
			r.Findings[i].Lifecycle = "new"
		}
		for _, file := range files[:min(len(files), 250)] {
			if unmatched == 0 {
				break
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			if file.Name() == r.ID+".json" {
				continue
			}
			older, err := s.Load(strings.TrimSuffix(file.Name(), ".json"))
			if err != nil {
				continue
			}
			prior := byFingerprint(older.Findings)
			for i := range r.Findings {
				f := &r.Findings[i]
				prev, ok := prior[f.Fingerprint]
				if !ok || seen[f.Fingerprint] {
					continue
				}
				seen[f.Fingerprint] = true
				unmatched--
				f.FirstSeen, f.Lifecycle = prev.FirstSeen, "existing"
				if changed(prev, *f) {
					f.Lifecycle = "updated"
				}
			}
		}
		data, err := json.Marshal(r)
		if err != nil {
			return err
		}
		if len(data) > MaxRecord {
			return errors.New("scan record exceeded 16 MiB")
		}
		if err := localfile.Write(filepath.Join(dir, r.ID+".json"), data, false); err != nil {
			if r.Extended == nil || !errors.Is(err, os.ErrExist) {
				return err
			}
			_, existing, loadErr := s.loadRecord(r.ID)
			if loadErr != nil || !bytes.Equal(existing, data) {
				return errors.Join(err, loadErr)
			}
		}
		var evidenceErr error
		if r.Extended != nil {
			if err := writeEvidence(dir, r, data); err != nil {
				evidenceErr = fmt.Errorf("scan record saved, could not save extended evidence: %w", err)
				if errors.Is(err, evidence.Malformed) {
					unavailable := evidence.Empty(evidence.Malformed)
					r.Extended = &unavailable
				}
			}
		}
		limit := min(max(s.Limit, 1), 250)
		bytes := int64(len(data))
		kept := 1
		var rotationErr error
		rotated := false
		for _, old := range files {
			if old.Name() == r.ID+".json" {
				continue
			}
			bytes += old.Size()
			if kept < limit && bytes <= 128<<20 {
				kept++
				continue
			}
			id := strings.TrimSuffix(old.Name(), ".json")
			if _, err := s.Load(id); err != nil {
				continue
			}
			if err := os.Remove(filepath.Join(dir, old.Name())); err != nil {
				rotationErr = errors.Join(rotationErr, err)
			} else {
				rotated = true
			}
		}
		if rotated || r.Extended != nil {
			pruneEvidence(dir, r.ID)
		}
		return errors.Join(evidenceErr, rotationErr)
	})
	return r, err
}

func byFingerprint(values []scan.Finding) map[string]scan.Finding {
	m := make(map[string]scan.Finding, len(values))
	for _, f := range values {
		m[f.Fingerprint] = f
	}
	return m
}

func changed(a, b scan.Finding) bool {
	if a.Severity != b.Severity || a.Confidence != b.Confidence || a.Description != b.Description ||
		a.Recommendation != b.Recommendation || len(a.Evidence) != len(b.Evidence) {
		return true
	}
	for i, item := range a.Evidence {
		other := b.Evidence[i]
		if item.Source != other.Source || item.Object != other.Object || item.Value != other.Value {
			return true
		}
	}
	return false
}

type Comparison struct {
	Before   string         `json:"before"`
	After    string         `json:"after"`
	Checks   []CheckChange  `json:"changed_checks"`
	Findings []scan.Finding `json:"findings"`
}

type CheckChange struct {
	ID     string      `json:"id"`
	Before scan.Status `json:"before,omitempty"`
	After  scan.Status `json:"after,omitempty"`
}

func Compare(a, b scan.Record) Comparison {
	result := Comparison{Before: a.ID, After: b.ID, Checks: []CheckChange{}, Findings: []scan.Finding{}}
	old := map[string]scan.Status{}
	current := map[string]scan.Status{}
	for _, c := range a.Checks {
		old[c.CheckID] = c.Status
	}
	for _, c := range b.Checks {
		current[c.CheckID] = c.Status
	}
	for _, c := range b.Checks {
		if old[c.CheckID] != c.Status {
			result.Checks = append(result.Checks, CheckChange{c.CheckID, old[c.CheckID], c.Status})
		}
	}
	for _, c := range a.Checks {
		if _, ok := current[c.CheckID]; !ok {
			result.Checks = append(result.Checks, CheckChange{c.CheckID, c.Status, ""})
		}
	}
	before, after := byFingerprint(a.Findings), byFingerprint(b.Findings)
	for _, f := range b.Findings {
		prior, ok := before[f.Fingerprint]
		f.Lifecycle = "new"
		if ok {
			f.Lifecycle = "existing"
			if changed(prior, f) {
				f.Lifecycle = "updated"
			}
		}
		result.Findings = append(result.Findings, f)
	}
	for _, f := range a.Findings {
		if _, ok := after[f.Fingerprint]; ok {
			continue
		}
		f.Lifecycle = "coverage unavailable"
		for _, c := range a.Checks {
			if !containsID(c.FindingIDs, f.ID) {
				continue
			}
			if status := current[c.CheckID]; status == scan.Pass || status == scan.Info || status == scan.Warning {
				f.Lifecycle = "no longer observed"
				break
			}
		}
		result.Findings = append(result.Findings, f)
	}
	return result
}

func containsID(ids []string, id string) bool {
	for _, item := range ids {
		if item == id {
			return true
		}
	}
	return false
}

func (s Store) Export(record scan.Record, format string) (string, error) {
	if !scanID.MatchString(record.ID) || !filepath.IsAbs(s.State) {
		return "", errors.New("invalid export destination or scan ID")
	}
	var extension string
	switch format {
	case "json", "html", "txt":
		extension = format
	case "markdown", "md":
		extension = "md"
	default:
		return "", fmt.Errorf("unknown report format %q", format)
	}
	dir := filepath.Join(s.State, "exports")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, record.ID+"-"+time.Now().UTC().Format("20060102T150405.000000000")+"."+extension)
	if format != "json" && record.Extended == nil {
		if envelope, err := s.LoadEvidence(record.ID); err == nil {
			record.Extended = &envelope.Snapshot
		}
	}
	var buffer bytes.Buffer
	if err := Render(&buffer, record, format); err != nil {
		return "", err
	}
	return path, localfile.Write(path, buffer.Bytes(), false)
}

func (s Store) marks() (map[string]time.Time, error) {
	dir, err := s.directory()
	result := map[string]time.Time{}
	if err != nil {
		return nil, err
	}
	file, err := os.Open(filepath.Join(dir, "reviewed.json"))
	if errors.Is(err, os.ErrNotExist) {
		return result, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	err = json.NewDecoder(io.LimitReader(file, 1<<20)).Decode(&result)
	if result == nil && err == nil {
		err = errors.New("invalid reviewed findings file")
	}
	return result, err
}

func (s Store) Reviewed(id string) (time.Time, error) {
	marks, err := s.marks()
	return marks[id], err
}

func (s Store) Review(ctx context.Context, id string) error {
	if !findingID.MatchString(id) {
		return errors.New("invalid finding ID")
	}
	dir, err := s.directory()
	if err != nil {
		return err
	}
	return localfile.Locked(ctx, filepath.Join(dir, ".lock"), func() error {
		marks, err := s.marks()
		if err != nil {
			return err
		}
		if marks[id].IsZero() && len(marks) >= 5000 {
			return errors.New("reviewed finding limit reached")
		}
		marks[id] = time.Now().UTC()
		data, err := json.Marshal(marks)
		if err != nil {
			return err
		}
		return localfile.Write(filepath.Join(dir, "reviewed.json"), data, true)
	})
}

func (s Store) SecurityFindings() ([]scan.Finding, error) {
	record, err := s.LatestSecurity()
	if record.Findings == nil {
		return []scan.Finding{}, err
	}
	return record.Findings, err
}

func (s Store) LatestSecurity() (scan.Record, error) {
	files, err := s.records()
	if err != nil {
		return scan.Record{}, err
	}
	for _, file := range files[:min(len(files), 250)] {
		r, err := s.Load(strings.TrimSuffix(file.Name(), ".json"))
		if err != nil {
			return scan.Record{}, err
		}
		if r.Profile == scan.Security {
			return r, nil
		}
	}
	return scan.Record{}, nil
}

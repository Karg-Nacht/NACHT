// SPDX-License-Identifier: GPL-3.0-only

package report

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"nacht/internal/evidence"
	"nacht/internal/localfile"
	"nacht/internal/scan"
)

const evidenceSuffix = ".evidence-v1.json"
const maxEvidence = 4 << 20

type EvidenceEnvelope struct {
	Schema string      `json:"schema"`
	ID     string      `json:"scan_id"`
	Record scan.Record `json:"record"`
	evidence.Snapshot
}

type evidenceSidecar struct {
	Schema string `json:"schema"`
	ID     string `json:"scan_id"`
	Digest string `json:"record_sha256"`
	evidence.Snapshot
}

func Extended(record scan.Record) EvidenceEnvelope {
	envelope := EvidenceEnvelope{Schema: evidence.Schema, ID: record.ID, Record: record, Snapshot: evidence.Empty(evidence.SourceAbsent)}
	if record.Extended != nil {
		envelope.Snapshot = *record.Extended
	}
	return envelope
}

func readRegular(filename string, limit int) ([]byte, error) {
	info, err := os.Lstat(filename)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("invalid scan record file")
	}
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, int64(limit)+1))
	if len(raw) > limit {
		if limit == MaxRecord {
			return nil, errors.New("scan record exceeded 16 MiB")
		}
		return nil, errors.New("scan evidence exceeded size limit")
	}
	return raw, err
}

func writeEvidence(dir string, r scan.Record, record []byte) error {
	if !validEvidence(r, *r.Extended) {
		return fmt.Errorf("invalid scan evidence: %w", evidence.Malformed)
	}
	data, err := json.Marshal(evidenceSidecar{
		Schema: evidence.Schema, ID: r.ID, Digest: fmt.Sprintf("%x", sha256.Sum256(record)), Snapshot: *r.Extended,
	})
	if err != nil {
		return err
	}
	if len(data) > maxEvidence {
		return errors.New("scan evidence exceeded size limit")
	}
	return localfile.Write(filepath.Join(dir, r.ID+evidenceSuffix), data, true)
}

func (s Store) LoadEvidence(id string) (EvidenceEnvelope, error) {
	r, recordBytes, err := s.loadRecord(id)
	if err != nil {
		return EvidenceEnvelope{}, err
	}
	dir, _ := s.directory()
	out := Extended(r)
	filename := filepath.Join(dir, id+evidenceSuffix)
	for retry := 0; retry < 2; retry++ {
		data, err := readRegular(filename, maxEvidence)
		if errors.Is(err, os.ErrNotExist) {
			return out, nil
		}
		if errors.Is(err, os.ErrPermission) {
			out.Issue = evidence.Restricted
			return out, nil
		}
		var side evidenceSidecar
		if err != nil || json.Unmarshal(data, &side) != nil || side.Schema != evidence.Schema || side.ID != id {
			break
		}
		if side.Digest == fmt.Sprintf("%x", sha256.Sum256(recordBytes)) {
			if validEvidence(r, side.Snapshot) {
				out.Snapshot = side.Snapshot
				return out, nil
			}
			break
		}
		r, recordBytes, err = s.loadRecord(id)
		if err != nil {
			return EvidenceEnvelope{}, err
		}
		out = Extended(r)
	}
	out.Issue = evidence.Malformed
	return out, nil
}

var evidenceKey = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,95}$`)

func validEvidence(r scan.Record, v evidence.Snapshot) bool {
	m := v.Manifest
	if !validWindowsIntelligence(v.Windows) || v.State != "complete" || m == nil || m.Version != 1 || m.Profile != string(r.Profile) || v.Coverage == nil ||
		len(m.Fields) != len(v.Observations) || len(m.Fields) > 8192 || len(v.Attempts) > 256 ||
		v.Attempts == nil || v.Entities == nil || v.Explanations == nil || len(v.Entities)+len(v.Explanations) != 0 {
		return false
	}
	checks := map[string]bool{}
	for _, c := range r.Checks {
		checks[c.CheckID] = true
	}
	var execution, fields []evidence.Observation
	seen := map[evidence.Field]bool{}
	executed := map[string]bool{}
	for i, o := range v.Observations {
		if o.Field != m.Fields[i] || seen[o.Field] || !checks[o.CheckID] || !evidenceKey.MatchString(o.ID) ||
			!evidenceKey.MatchString(o.Field.ID) || !evidenceKey.MatchString(o.Scope) ||
			o.Entity != "" || !validProvider(o.Provider) || !validCode(o.Native) {
			return false
		}
		switch o.State {
		case evidence.Observed:
			if o.Reason != "" {
				return false
			}
		case evidence.Missing, evidence.Outdated, evidence.Incomplete:
			if !o.Reason.Valid() || o.State == evidence.Missing && o.Value != nil {
				return false
			}
		default:
			return false
		}
		seen[o.Field] = true
		if o.Field.ID == "check.execution" {
			if executed[o.CheckID] {
				return false
			}
			executed[o.CheckID] = true
			execution = append(execution, o)
		} else {
			fields = append(fields, o)
		}
	}
	if len(executed) != len(checks) {
		return false
	}
	for _, attempt := range v.Attempts {
		if attempt.Provider == "" || !validProvider(attempt.Provider) || !validCode(attempt.Native) ||
			attempt.Reason != "" && !attempt.Reason.Valid() {
			return false
		}
	}
	want := evidence.Coverage{Checks: evidence.Count(execution), Fields: evidence.Count(fields)}
	got, _ := json.Marshal(v.Coverage)
	expected, _ := json.Marshal(want)
	return string(got) == string(expected)
}

func validProvider(id string) bool { return id == "" || evidenceKey.MatchString(id) }
func validCode(code *evidence.NativeCode) bool {
	if code == nil {
		return true
	}
	switch code.Domain {
	case "win32", "hresult", "pdh", "tbs", "config_manager", "msi", "fve":
		return true
	}
	return false
}

// Pruning the sidecar budget never changes the legacy record budget.
func pruneEvidence(dir, current string) {
	store := Store{State: filepath.Dir(dir)}
	records, err := store.records()
	if err != nil {
		return
	}
	var used int64
	keep := map[string]bool{}
	for _, r := range records {
		id := strings.TrimSuffix(r.Name(), ".json")
		filename := id + evidenceSuffix
		info, err := os.Lstat(filepath.Join(dir, filename))
		if err == nil && info.Mode().IsRegular() && info.Size() <= maxEvidence && (id == current || used+info.Size() <= 32<<20) {
			used += info.Size()
			keep[filename] = true
		}
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, file := range files {
		id, ok := strings.CutSuffix(file.Name(), evidenceSuffix)
		if ok && scanID.MatchString(id) && file.Type().IsRegular() && !keep[file.Name()] {
			_ = os.Remove(filepath.Join(dir, file.Name()))
		}
	}
}

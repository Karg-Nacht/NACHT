// SPDX-License-Identifier: GPL-3.0-only

package intelligence

import (
	"cmp"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"nacht/internal/evidence"
	"nacht/internal/scan"
	"nacht/internal/security"
)

const (
	CatalogVersion  = 1
	maxCatalog      = 2048
	maxCatalogBytes = 3 << 20
	catalogAge      = 30 * 24 * time.Hour
)

type CatalogEntry struct {
	Digest         string    `json:"sha256"`
	File           Entity    `json:"file"`
	Slot           string    `json:"slot"`
	Source         string    `json:"source"`
	Provenance     string    `json:"provenance"`
	Snapshot       string    `json:"snapshot_id"`
	At             time.Time `json:"observed_at"`
	Expires        time.Time `json:"expires_at"`
	Classification string    `json:"classification"`
}

type Catalog struct {
	Version int            `json:"version"`
	Entries []CatalogEntry `json:"entries"`
	Digests []CatalogEntry `json:"digests,omitempty"`
}

type PackageFile struct {
	Path, Identity string
	Changed        int64
}

func PackageFileKey(path string, file *security.File) PackageFile {
	k := PackageFile{Path: strings.ToLower(filepath.Clean(path))}
	if file != nil {
		k.Identity, k.Changed = file.LocalIdentity, file.LocalChanged
	}
	return k
}

type PackageProvenance struct {
	Technology string `json:"technology"`
	Package    string `json:"package_id"`
	Context    string `json:"context,omitempty"`
	Family     string `json:"package_family,omitempty"`
	Entry      string `json:"declared_entry"`
	Source     string `json:"source"`
}

type PackageMatch struct {
	State      string              `json:"state"`
	Reason     evidence.Reason     `json:"reason,omitempty"`
	Candidates []PackageProvenance `json:"verified_declarations,omitempty"`
}

type Reputation struct {
	Entity             Entity          `json:"entity"`
	Owner              Entity          `json:"observed_in"`
	Observed           time.Time       `json:"observed_at"`
	Digest             string          `json:"sha256,omitempty"`
	Signature          string          `json:"signature_status"`
	KnownPublisher     bool            `json:"publisher_metadata_verified"`
	ExactMatch         bool            `json:"exact_catalog_match"`
	PreviouslyObserved bool            `json:"previously_observed"`
	Change             string          `json:"change,omitempty"`
	Inspection         evidence.Reason `json:"inspection_issue,omitempty"`
	HashIssue          evidence.Reason `json:"sha256_issue,omitempty"`
	Current            string          `json:"digest_observation,omitempty"`
	Previous           *CatalogEntry   `json:"previous,omitempty"`
	Package            *PackageMatch   `json:"package_match,omitempty"`
}

type fileInput struct {
	file, owner               Entity
	slot                      string
	at                        time.Time
	digest, signature, source string
	publisher                 bool
	issue, hashIssue          evidence.Reason
	hashTime                  time.Duration
	pkg                       *PackageMatch
}

func (p *projection) files(record scan.Record, packages map[PackageFile]PackageMatch, packageIssue evidence.Reason) []fileInput {
	out := []fileInput{}
	for _, check := range record.Checks {
		var source string
		switch check.CheckID {
		case "startup.tasks":
			source = "windows-task-scheduler"
		case "startup.services":
			source = "windows-service-configuration"
		case "startup.registry":
			source = "windows-startup-registration"
		case "security.processes":
			source = "win32-process-instance"
		default:
			continue
		}
		list, ok := check.Data.([]security.Object)
		if !ok {
			continue
		}
		var kept int
		// Preserve collector order and keep a separate allowance per check.
		for _, o := range list {
			if kept >= 128 {
				p.omitted++
				continue
			}
			owner := p.fileOwner(o, check.CheckID)
			if owner.ID == "" || o.Path == "" && o.State != "Exec" {
				continue
			}
			kept++
			at := o.InspectionAt
			if at.IsZero() {
				at = check.Completed
			}
			win := Window{at, at}
			input := fileInput{owner: owner, at: at, source: source, issue: evidence.Unknown, hashIssue: evidence.Unknown, signature: "unavailable"}
			if match, ok := packages[PackageFileKey(o.Path, o.File)]; ok {
				input.pkg = &match
			} else if packages != nil {
				reason := evidence.Unknown
				if o.Path != "" {
					reason = evidence.Budget
				}
				if packageIssue.Valid() {
					reason = packageIssue
				}
				input.pkg = &PackageMatch{State: "UNAVAILABLE", Reason: reason}
			}
			pathID := PrivateID(p.key, "path", filepath.Clean(o.Path))
			input.slot = token(owner.key(), pathID)
			if o.File != nil {
				input.issue, input.hashIssue, input.hashTime = o.File.Issue, o.File.HashIssue, o.File.HashTime
				if o.File.LocalIdentity != "" && o.File.Issue == "" {
					input.file = p.private("file", o.File.LocalIdentity, "exact")
					input.digest, input.signature = o.File.SHA256, o.File.Signature
					input.publisher = o.File.Signature == "valid" && o.File.Publisher != ""
					p.observation(input.file, "file.size", "win32-file-handle", "file", "GetFileInformationByHandle", at, win, Unsigned(uint64(o.File.Size)), "")
					if o.File.Modified != nil {
						p.observation(input.file, "file.modified", "win32-file-handle", "file", "FILE_BASIC_INFO", at, win, Text(o.File.Modified.Format(time.RFC3339Nano)), "")
					}
					for _, v := range []struct{ field, value string }{{"file.file_version", o.File.FileVersion}, {"file.product_version", o.File.ProductVersion}} {
						if v.value != "" {
							p.observation(input.file, v.field, "windows-file-version-resource", "file", "Fixed version resource", at, win, Text(v.value), "")
						}
					}
					switch input.signature {
					case "valid", "unsigned", "digest_mismatch", "untrusted":
						provenance := o.File.SignatureSource
						if provenance == "" {
							provenance = "embedded and local catalog checks"
						}
						p.observation(input.file, "file.signature", "windows-authenticode", "file", provenance, at, win, Text(input.signature), "")
						if input.publisher {
							p.observation(input.file, "file.publisher_id", "windows-authenticode", "file", "signer certificate", at, win,
								Text(PrivateID(p.key, "publisher", o.File.Publisher)), "")
						}
					default:
						p.observation(input.file, "file.signature", "windows-authenticode", "file", "WinVerifyTrust", at, win, Value{}, evidence.Unknown)
					}
					if isHex(input.digest, 64) {
						p.observation(input.file, "file.sha256", "win32-file-handle", "file", "SHA-256 of bounded handle read", at, win, Text(input.digest), "")
					} else {
						reason := input.hashIssue
						if !reason.Valid() {
							reason = evidence.Unknown
						}
						p.observation(input.file, "file.sha256", "win32-file-handle", "file", "SHA-256 of bounded handle read", at, win, Value{}, reason)
					}
				}
			}
			state, reason := evidence.Unresolved, input.issue
			if o.ExplicitTarget && input.file.ID != "" && owner.Quality == "exact" && owner.Kind != "process" {
				state, reason = evidence.Linked, ""
			} else if !reason.Valid() {
				reason = evidence.WindowInsufficient
			}
			p.edge(owner, input.file, "configured_executable", source, state, reason, win)
			enable := evidence.Unknown
			value := Value{}
			if o.Enabled != nil {
				enable = ""
				value = Boolean(*o.Enabled)
			}
			p.observation(owner, "security.enabled", source, "configuration", "read-only inventory", at, win, value, enable)
			p.observation(owner, "security.target", source, "configuration", "normalized local configured path", at, win, Text(pathID), reason)
			out = append(out, input)
		}
	}
	return out
}

func (p *projection) fileOwner(o security.Object, check string) Entity {
	switch check {
	case "security.processes":
		return processEntity(o.Identity)
	case "startup.services":
		if o.Category != "service" && o.Category != "driver" {
			return Entity{}
		}
		return p.private(o.Category, o.ID, "exact")
	case "startup.tasks":
		if !strings.HasPrefix(o.TaskPath, `\`) || o.State != "Exec" {
			return Entity{}
		}
		task := p.private("task", o.TaskPath, "exact")
		action := p.private("task-action", o.TaskPath+"/"+strconv.Itoa(o.ActionIndex), "exact")
		p.edge(task, action, "task_action", "windows-task-scheduler", evidence.Linked, "", p.window)
		return action
	case "startup.registry":
		if o.Source == "" || o.ID == "" {
			return Entity{}
		}
		return p.private("startup", o.Source+"/"+o.ID, "exact")
	default:
		return Entity{}
	}
}

func readCatalog(dir string) (Catalog, bool, error) {
	out := Catalog{Version: CatalogVersion}
	data, err := readBounded(filepath.Join(dir, "catalog.json"), maxCatalogBytes)
	if errors.Is(err, os.ErrNotExist) {
		return out, false, nil
	}
	if err != nil {
		return out, false, err
	}
	var c Catalog
	if json.Unmarshal(data, &c) != nil || c.Version < 1 {
		return out, true, nil
	}
	if c.Version > CatalogVersion {
		return out, false, errors.New("catalog was written by a newer NACHT version")
	}
	for index, entries := range [][]CatalogEntry{c.Entries, c.Digests} {
		if len(entries) > maxCatalog {
			return out, true, nil
		}
		seen := map[string]bool{}
		for _, e := range entries {
			key := e.Slot
			if index == 1 {
				key = e.Digest
			}
			if !isHex(e.Digest, 64) || !isHex(e.Slot, 32) || !isHex(e.Snapshot, 32) || !isHex(e.Provenance, 32) ||
				e.Source != "win32-file-handle" || e.Classification != "previously_observed" || e.File.Kind != "file" ||
				e.File.Quality != "exact" || !isHex(strings.TrimPrefix(e.File.ID, "file-"), 32) || !strings.HasPrefix(e.File.ID, "file-") ||
				!e.Expires.Equal(e.At.Add(catalogAge)) || e.At.IsZero() || seen[key] {
				return out, true, nil
			}
			seen[key] = true
		}
	}
	return c, false, nil
}

func retainedCatalog(entries map[string]CatalogEntry) []CatalogEntry {
	out := make([]CatalogEntry, 0, len(entries))
	for _, entry := range entries {
		out = append(out, entry)
	}
	slices.SortFunc(out, func(a, b CatalogEntry) int {
		return cmp.Or(b.At.Compare(a.At), cmp.Compare(a.Slot, b.Slot), cmp.Compare(a.Digest, b.Digest))
	})
	return out[:min(len(out), maxCatalog)]
}

type fileKey struct {
	entity, digest string
	at             time.Time
}

func (c *Catalog) assess(g Graph, files []fileInput, learn bool) []Reputation {
	observations := map[fileKey]Observation{}
	for _, o := range g.Observations {
		if o.Field == "file.sha256" && usable(o) {
			observations[fileKey{o.Entity.key(), o.Value.Text, o.At}] = o
		}
	}
	bySlot := map[string]CatalogEntry{}
	digests := map[string]CatalogEntry{}
	remember := func(entry CatalogEntry) {
		if g.Window.End.Before(entry.Expires) {
			prior := digests[entry.Digest]
			if entry.At.After(prior.At) || entry.At.Equal(prior.At) && entry.Slot < prior.Slot {
				digests[entry.Digest] = entry
			}
		}
	}
	for _, entry := range c.Digests {
		remember(entry)
	}
	for _, entry := range c.Entries {
		if g.Window.End.Before(entry.Expires) {
			bySlot[entry.Slot] = entry
			remember(entry)
		}
	}
	next := map[string]CatalogEntry{}
	ambiguous := map[string]bool{}
	for _, input := range files {
		o, ok := observations[fileKey{input.file.key(), input.digest, input.at}]
		if !ok || input.slot == "" || !isHex(input.digest, 64) {
			continue
		}
		entry := CatalogEntry{Digest: input.digest, File: input.file, Slot: input.slot, Source: o.Source,
			Provenance: o.ID, Snapshot: g.Snapshot, At: o.At, Expires: o.At.Add(catalogAge), Classification: "previously_observed"}
		if prior, ok := next[input.slot]; ok && (prior.Digest != entry.Digest || prior.File != entry.File) {
			ambiguous[input.slot] = true
		}
		next[input.slot] = entry
	}
	out := []Reputation{}
	for _, input := range files {
		rep := Reputation{Entity: input.file, Owner: input.owner, Observed: input.at, Signature: input.signature, KnownPublisher: input.publisher, Inspection: input.issue, HashIssue: input.hashIssue, Package: input.pkg}
		if o, ok := observations[fileKey{input.file.key(), input.digest, input.at}]; ok && !ambiguous[input.slot] {
			rep.Digest, rep.Current = input.digest, o.ID
			if match, ok := digests[input.digest]; ok {
				rep.ExactMatch = match.At.Before(g.Window.Start) && match.Snapshot != g.Snapshot
			}
			if prior, ok := bySlot[input.slot]; ok && prior.At.Before(g.Window.Start) && prior.Snapshot != g.Snapshot {
				rep.Previous = &prior
				rep.PreviouslyObserved = prior.Digest == input.digest && prior.File == input.file
				if prior.File != input.file {
					rep.Change = "file_replaced"
				} else if prior.Digest != input.digest {
					rep.Change = "content_changed"
				}
			}
		} else if ambiguous[input.slot] {
			rep.Inspection = evidence.Partial
		} else if rep.HashIssue == "" {
			rep.HashIssue = evidence.WindowInsufficient
		}
		out = append(out, rep)
	}
	if learn {
		for slot, entry := range next {
			if !ambiguous[slot] && entry.At.After(bySlot[slot].At) {
				bySlot[slot] = entry
				remember(entry)
			}
		}
		c.Version = CatalogVersion
		c.Entries = retainedCatalog(bySlot)
		c.Digests = retainedCatalog(digests)
	}
	return out
}

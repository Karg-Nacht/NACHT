// SPDX-License-Identifier: GPL-3.0-only

// Package security evaluates local inventory using versioned, deterministic rules.
package security

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
	"time"

	"nacht/internal/evidence"
	"nacht/internal/scan"
)

const RuleVersion = 1

type Object struct {
	Identity       *evidence.ProcessIdentity `json:"-"`
	TaskPath       string                    `json:"-"`
	ActionIndex    int                       `json:"-"`
	InspectionAt   time.Time                 `json:"-"`
	ServiceConfig  string                    `json:"-"`
	ExplicitTarget bool                      `json:"-"`
	ID             string                    `json:"id"`
	Name           string                    `json:"name"`
	Category       string                    `json:"category"`
	Source         string                    `json:"source"`
	Path           string                    `json:"executable,omitempty"`
	PID            int32                     `json:"pid,omitempty"`
	ParentPID      *int32                    `json:"parent_pid,omitempty"`
	Started        *time.Time                `json:"started_at,omitempty"`
	Enabled        *bool                     `json:"enabled,omitempty"`
	Owner          string                    `json:"owner,omitempty"`
	State          string                    `json:"state,omitempty"`
	Arguments      string                    `json:"arguments,omitempty"`
	Trigger        string                    `json:"trigger,omitempty"`
	Listener       bool                      `json:"listening,omitempty"`
	Connections    int                       `json:"connection_count,omitempty"`
	ConfigValue    *uint64                   `json:"config_value,omitempty"`
	File           *File                     `json:"file,omitempty"`
}

type File struct {
	FileVersion     string          `json:"-"`
	ProductVersion  string          `json:"-"`
	LocalIdentity   string          `json:"-"`
	LocalChanged    int64           `json:"-"`
	Issue           evidence.Reason `json:"-"`
	HashIssue       evidence.Reason `json:"-"`
	HashTime        time.Duration   `json:"-"`
	Exists          *bool           `json:"exists,omitempty"`
	Size            int64           `json:"size_bytes,omitempty"`
	Created         *time.Time      `json:"created_at,omitempty"`
	Modified        *time.Time      `json:"modified_at,omitempty"`
	SHA256          string          `json:"sha256,omitempty"`
	PEMachine       string          `json:"pe_machine,omitempty"`
	Signature       string          `json:"signature"`
	SignatureSource string          `json:"signature_source,omitempty"`
	SignatureCode   string          `json:"signature_code,omitempty"`
	Publisher       string          `json:"publisher,omitempty"`
	CertNotBefore   *time.Time      `json:"certificate_not_before,omitempty"`
	CertNotAfter    *time.Time      `json:"certificate_not_after,omitempty"`
	Temporary       bool            `json:"temporary,omitempty"`
	UserLocation    bool            `json:"user_profile_location,omitempty"`
	Restriction     string          `json:"restriction,omitempty"`
}

type Rule struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Category       string `json:"category"`
	Severity       string `json:"severity"`
	Confidence     string `json:"confidence"`
	Required       string `json:"required_evidence"`
	Explanation    string `json:"explanation"`
	Recommendation string `json:"recommendation"`
	FalsePositives string `json:"false_positive_considerations"`
	match          func(Object) string
}

var rules = []Rule{
	{"SEC-STARTUP-001", "Enabled startup target missing", "startup", "medium", "high",
		"Enabled startup entry and confirmed missing executable", "Windows references a local executable that could not be found.",
		"Verify the target and its installation history.", "Uninstallers and incomplete upgrades may leave entries.",
		func(o Object) string {
			if persistent(o) && o.File.Exists != nil && !*o.File.Exists {
				return "Enabled entry; executable missing"
			}
			return ""
		}},
	{"SEC-STARTUP-002", "Unsigned startup target in temporary storage", "startup", "high", "medium",
		"Enabled startup entry, temporary directory and unsigned executable", "The entry automatically launches an executable from a temporary directory, and Windows found no trusted signature.",
		"Confirm the publisher, install location and purpose of the entry.", "Some legitimate setup or update tools may leave temporary entries.",
		func(o Object) string {
			if persistent(o) && o.File.Temporary && o.File.Signature == "unsigned" {
				return "Enabled entry; temporary location; unsigned target"
			}
			return ""
		}},
	{"SEC-FILE-001", "Executable signature digest mismatch", "file", "medium", "high",
		"Authenticode bad digest result", "Windows reported that the executable no longer matches the digest in its signature.",
		"Compare with a known-good copy from the original publisher.", "In-place changes or corruption can also cause this result.",
		func(o Object) string {
			if o.File != nil && o.File.Signature == "digest_mismatch" {
				return "Authenticode reported a digest mismatch"
			}
			return ""
		}},
	{"SEC-PROC-001", "Unsigned process running from temporary storage", "process", "medium", "medium",
		"Running process, local temporary location and unsigned executable", "Two independent observations warrant inspection of the running executable.",
		"Confirm which application launched this process and whether the path is expected.", "Installers and development tools can legitimately run unsigned temporary executables.",
		func(o Object) string {
			if o.Category == "process" && o.File != nil && o.File.Temporary && o.File.Signature == "unsigned" {
				return "Running process; temporary location; unsigned target"
			}
			return ""
		}},
	{"SEC-NET-001", "Temporary unsigned executable listening locally", "network", "medium", "medium",
		"PID mapped to a listener and unsigned executable in temporary storage", "The process owns a listening endpoint and has two executable indicators.",
		"Verify which application owns the listener and whether the listener is expected.", "Development servers and installers can match this combination.",
		func(o Object) string {
			if o.Category == "process" && o.Listener && o.File != nil && o.File.Temporary && o.File.Signature == "unsigned" {
				return "Mapped listener; temporary location; unsigned target"
			}
			return ""
		}},
	{"SEC-DRIVER-001", "Driver signature digest mismatch", "driver", "high", "high",
		"Driver inventory and Authenticode bad digest result", "Windows reported a signature digest mismatch for the configured driver executable.",
		"Verify the driver package against the device vendor’s original distribution.", "Disk corruption or post-install modifications can cause a mismatch.",
		func(o Object) string {
			if o.Category == "driver" && o.File != nil && o.File.Signature == "digest_mismatch" {
				return "Configured driver; Authenticode digest mismatch"
			}
			return ""
		}},
	{"SEC-CONFIG-001", "User Account Control disabled", "configuration", "medium", "high",
		"Explicit EnableLUA value of zero", "Windows reports that User Account Control is disabled in local policy.",
		"Confirm whether this configuration is required by your administrator.", "Managed test machines can deliberately apply this setting.",
		func(o Object) string {
			if o.ID == "EnableLUA" && o.ConfigValue != nil && *o.ConfigValue == 0 {
				return "EnableLUA is explicitly set to 0"
			}
			return ""
		}},
}

func persistent(o Object) bool {
	return o.Category == "startup" && o.Enabled != nil && *o.Enabled && o.File != nil
}

func Rules() []Rule { return append([]Rule(nil), rules...) }

func Evaluate(objects []Object, at time.Time) []scan.Finding {
	var found []scan.Finding
	seen := map[string]bool{}
	for _, o := range objects {
		if o.ID == "" {
			continue
		}
		for _, rule := range rules {
			value := rule.match(o)
			if value == "" {
				continue
			}
			sum := sha256.Sum256([]byte(strings.ToLower(rule.ID + "\x00" + o.Source + "\x00" + o.ID)))
			fingerprint := fmt.Sprintf("%x", sum)
			if seen[fingerprint] {
				continue
			}
			seen[fingerprint] = true
			found = append(found, scan.Finding{ID: fingerprint[:20], Fingerprint: fingerprint, RuleID: rule.ID,
				Category: rule.Category, Severity: rule.Severity, Confidence: rule.Confidence,
				Title: rule.Name, Description: rule.Explanation, Entity: o.Name, FirstSeen: at, LastSeen: at,
				Recommendation: rule.Recommendation, Evidence: []scan.Evidence{{Source: o.Source, Object: o.Name, Value: value, ObservedAt: at}}})
		}
	}
	sort.Slice(found, func(i, j int) bool { return found[i].ID < found[j].ID })
	return found
}

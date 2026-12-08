# NACHT 0.3.0 Wave 01

## Status

| Milestone | State | Evidence |
| --- | --- | --- |
| R006 baseline and compatibility | IMPLEMENTED · TESTED · VERIFIED on Windows 11 build 26200, standard token | Reproducible 0.2.0 binary, scope fixtures, legacy formats and history, isolated timings, ConPTY. Other environments are listed in the test matrix. |
| R001 missing reasons and coverage | IMPLEMENTED · TESTED · PARTIAL against the full architecture | Windows evidence projection for every planned check, registered capabilities, current-process path presence and four endpoint families. Broader identity, windows and enumeration semantics are outstanding. |
| R004 bounded execution | IMPLEMENTED · TESTED · PARTIAL against the full architecture | Existing Registry and Engine enforce the limits below. Native runtime smoke, ConPTY and synthetic storms passed on the available host. Race instrumentation, induced native hangs and the Security timing increase remain open. |

[Baseline report](BASELINE_REPORT.md) · [Test matrix](TEST_MATRIX.md) · [Known limitations](KNOWN_LIMITATIONS.md)

## Phase-zero audit

The original Registry retained global worker tokens and per-provider ownership until blocked providers actually returned. A second polling caller joined a shared completion channel. The original caller's context still controlled the shared operation, and each eligible queued provider started its own supervisor. Registry health included discovery, last success, timeouts, consecutive failures and retry scheduling. Availability and free-form reasons were exposed independently from check severity.

The Scan Engine registered 23 read-only checks, resolved scope in stable registration order and limited both concurrency and duplicate active check IDs. Whole-scan timeouts applied to Full and Security. A completed check stayed in the final ordered record, including data accompanying an error. When a running check failed to return at cutoff, there was no interface to preserve the check's earlier work. WMI calls were synchronous and the WMI library serialized its own entries. Task Scheduler and shortcut automation already initialized and released COM on their owner thread. Event Log used the existing Windows utility with bounded local output. Endpoint collection joined four Win32 family errors into one result.

Windows configuration is schema 2 with schema 1 migration and backup. Cobra owns command and exit mapping. Report Store owns redaction, record loading, rotation and finding lifecycle. Bubble Tea owns navigation, progress, details and graph rendering. The source matched the documented profile and check inventory. The architectural evidence manifest, independently canceled Registry subscriptions and shared native admission did not yet exist.

## Implementation

- **R006** captures source and binary fingerprints, deterministic plan JSON, legacy text budgets, synthetic history and provider records, and legacy configuration migration. The tests cover bad arguments, corrupt configuration fallback, success, empty results, partial and failed scans, persisted cancellation, history comparison and the ConPTY flow.
- **R001** freezes profile and explicit scope before checks run. Every planned check keeps an execution slot. Provider discovery freezes registered capability fields and current-process path presence. The endpoint check freezes TCPv4, TCPv6, UDPv4 and UDPv6 independently. Restricted, disabled, stale, unsupported, partial and timed-out fields stay visible. Missing values serialize as null. An observed empty endpoint table has count zero. Typed native codes contain a domain and number. Registry observations describe the selected field provider and usable sample count. Endpoint observations contain family and row count. The current-process field stores path presence only.
- **R001** uses separate check-execution and registered-field counts. For each dimension, expected slots partition into applicable, unknown applicability and confirmed inapplicable. Fresh observed slots count toward coverage. Incomplete slots stay in the denominator. The bounds are observed divided by applicable plus unknown and observed divided by applicable. A zero denominator yields null. Where the source provides insufficient evidence, the result stays unknown. The check-execution dimension follows successful legacy execution status and does not measure unseen objects or individual legacy payload fields.
- **R004** keeps provider admission in Registry. Windows admits at most 24 provider attempts total, with at most 16 calls executing across Registry providers and the native lanes. One active call is allowed per provider ID. Repeated failures enter existing exponential backoff. Forced discovery respects cooldown after two failures. Live waiters share an attempt and cancellation only stops its work context after the last live subscription leaves. Probe and collection share the provider budget.
- **R004** uses one WMI, one COM automation and one file-and-trust worker at a time, each with up to eight queued callers. WMI and COM operations get up to four seconds, and file-and-trust work gets up to two, including admission time and the remaining check budget. The lane stays occupied after a caller cutoff until the native call returns and runs its own cleanup. An unrelated lane can continue when capacity remains. The legacy Event Log command remains under its existing command context. Engine checkpoints preserve already collected performance samples and event batches when the enclosing check stops before returning. Registry arbitration remains capability-based and existing alternate providers retain their priority, preference and compatibility rules.
- Full and Security retain the configured overall budgets. The opt-in Quick, Network and Startup paths use the configured default overall budget for the default scope. Custom and explicit includes use a conservative sum of resolved budgets. Performance uses sampling duration plus 20 seconds, with a larger total when the plan includes additional checks. Legacy plans and metadata still report the 0.2.0 per-check budgets.

## Output and persistence

- `nacht scan quick --json --schema evidence-v1` writes a v1 envelope. `nacht reports show SCAN_ID --json --schema evidence-v1` reads it. Plain text, omitted schema, exports and comparisons keep their legacy projections. Unknown schemas and schema without JSON or with a plan are rejected before collection.
- Report Store commits the redacted v0 record first. The same lock protects the optional v1 sidecar and its SHA-256 association with the exact v0 bytes. A sidecar failure leaves the base loadable. Evidence-v1 readers return typed unavailable evidence for legacy, malformed or incompatible sidecars. Pruning keeps sidecars associated with retained reports within a separate size budget. The v1 extension carries only numeric observations, canonical status, built-in scope/provider labels and timestamps.
- Existing Windows TUI result rows show coverage counts. Check details show scope, state and provider, and display native codes in context. History can load the same evidence sidecar. The existing controls and graph code retain their established structure.

## Next milestones

- **R002** requires channel and window descriptors, stable read-only channel fixtures for denied, empty, truncated and timed-out reads, owner-thread handle lifecycle tests, and an equivalent legacy fallback for the same channel, filter, window and limit.
- **R003** requires process creation-time and boot-epoch identities, incident-safe endpoint binding between matching process snapshots, PID-reuse and process-exit fixtures, and separate family coverage. The family counts in Wave 01 can anchor the comparison. They do not establish endpoint-to-process identity.

## Files

| Change | Files |
| --- | --- |
| Application | `internal/app/inventory_windows.go`, `network_windows.go`, `providers.go`, `scans_windows.go`, `security_windows.go`, `tasks_windows.go` |
| Execution and evidence | `internal/core/registry.go` modified, `internal/core/evidence.go` and `native.go` added, `internal/evidence/evidence.go` added, `internal/processes/processes.go` modified, `internal/scan/scan.go` modified and `internal/scan/evidence.go` added |
| CLI, history and TUI | `internal/cli/intelligence_windows.go`, `internal/report/history.go`, `internal/report/report.go`, `internal/tui/intelligence.go`, `internal/tui/intelligence_view.go` modified, `internal/report/evidence.go` added |
| Tests | `cmd/nacht/wave01_conpty_windows_test.go`, `internal/cli/wave01_baseline_windows_test.go`, `internal/cli/wave01_evidence_windows_test.go`, `internal/core/baseline_test.go`, `internal/core/windows_execution_test.go`, `internal/report/baseline_test.go`, `internal/report/evidence_test.go`, `internal/scan/cutoff_test.go`, `internal/scan/evidence_test.go` added, `internal/config/schema_windows_test.go` modified |
| Fixtures | `internal/cli/testdata/windows-020/{checks.txt,quick.json,full.json,security.json,performance.json,network.json,startup.json,custom.json}`, `internal/config/testdata/windows-020-schema1.toml`, `internal/core/testdata/windows-020-synthetic-missing.json`, `internal/report/testdata/windows-020-synthetic-partial.json` added |
| Tooling and documentation | `scripts/benchmark-wave01.ps1` and the four Wave 01 implementation documents added, `13_IMPLEMENTATION_BACKLOG.md` updated |

The existing configuration defaults, telemetry graph, dependency declarations, release packaging and Linux-specific files were outside the change scope. The workspace has no Git metadata. No source or distribution artifact was deleted.

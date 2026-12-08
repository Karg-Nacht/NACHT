# NACHT 0.3.0 Wave 02

## Implementation

- **R002 IMPLEMENTED · TESTED.** The Windows Event Log collector reads fixed System, Application and optional Security scopes under the current token. The default `system.events` check retains its seven-day error and critical projection. The opt-in evidence contract carries bounded windows, per-channel outcomes, event identities and source metadata. [Event Log validation](EVENT_LOG_VALIDATION.md)
- **R003 IMPLEMENTED · TESTED.** Windows process identities combine the system-provided boot GUID, PID and exact process creation FILETIME. The four endpoint families use bind timestamps and matching live process observations before and after the table call. Incompatible, missing and restricted observations remain visible. [Process and endpoint validation](PROCESS_IDENTITY_VALIDATION.md)
- **Event/process correlation IMPLEMENTED · TESTED with fixtures.** Security 4688 records can support a process creation relationship. The presence of a PID in event execution metadata does not create a relationship. Live 4688 correlation requires a token that can read Security and an applicable audit policy.
- **Security performance TESTED.** The implementation bounds service inspection separately within the Registry worker pool, caches only matching opened file versions under the same policy within a scan, and collects only the process metadata the check consumes. [Measured comparison](PERFORMANCE_REGRESSION_ANALYSIS.md)

The 23 check IDs, seven profiles, default report envelope and package version boundaries use their existing entry points. The existing Registry owns provider attempts and the existing Scan Engine owns checks, deadlines and partial results. The fixed event scopes use independent capability IDs to prevent a quick attempt or cached result from satisfying a different lookback. No equivalent secondary provider is configured for the enriched Event Log scope, stable process identity or verified endpoint attribution. IP Helper PID tables supply the legacy endpoint observations when the owner-module table cannot be read. They provide no ownership verification. The registered capability/provider pairs are `eventlog.records.quick` / `windows-event-log-quick`, `eventlog.records.standard` / `windows-event-log-standard`, `eventlog.records.extended` / `windows-event-log-extended`, `process.identity` / `win32-process-instance` and `network.endpoint_attribution` / `ip-helper-attributed`. Scoped polls honor the existing preferred-provider and fallback settings. These provider IDs are registered on demand, so the existing standalone preference command and provider inventory keep their prior scope. Set scoped preferences through `[providers.preferred]` in TOML when needed.

## Compatibility and persistence

The optional `windows_intelligence` object extends `nacht.evidence.v1`. Its version is independent of the legacy report. Existing Wave 01 evidence sidecars omit this object and remain readable. Windows wave checks publish typed R001 observations with the established missing reasons and use the same local digest-linked Store. The sidecar ceiling is 4 MiB to accommodate the bounded endpoint tables. The Store's existing aggregate sidecar budget continues to apply. Full and Security keep their existing overall time budgets.

The standard-token runtime gate applies to Windows 11 x64 build 26200 on the current host. The original source checkout had no Git metadata. The baseline source manifest at `.tools/nacht-wave02-before.sha256` hashes to `34752485e88da6237e24c0205fd2fdde541e86d509ad6a2c49e14724bb337987`. Windows timing binaries set `main.version=0.3.0-wave02` at build time. The frozen Linux 0.1.1 release files are preserved. [Test matrix](TEST_MATRIX.md)

## Handoff for a subsequent wave

R007–R019 each need a defined capability scope, compatible provider semantics, a frozen R001 manifest, and R004 cutoff and handle ownership tests. Before release, complete elevated and alternate-build tests for the active Windows adapters. R008 and R015 should reuse the event collector after their channel and family schemas have been reviewed. R017 needs a frozen local finding contract and fixture-backed permission coverage. Future security changes involving file identity should build on the scoped file validation and establish the separate R005 acceptance gates. Existing proposals, priorities and deferred work are recorded in the [implementation backlog](../13_IMPLEMENTATION_BACKLOG.md).


| Proposed work | Prerequisite |
| --- | --- |
| R007–R008 | Pair standard/elevated SCM configuration and Task Scheduler fixtures. Preserve restricted service actions and folder coverage. Establish a Task Scheduler event scope through R002. |
| R009–R011 | Establish topology and commit units, DXGI adapter and engine identity, and stable PnP and driver associations. Use capability-specific native ABI tests on supported Windows builds. |
| R012–R013 | Verify volume-to-disk extents and storage health semantics with ordinary, multi-extent and Storage Spaces fixtures. |
| R014–R015 | Verify servicing history identifiers and query windows. Add WER, WHEA and driver-event schemas only after native channel coverage and timing gates. |
| R016 | Specify installation context and equivalence for per-user and machine MSI/MSIX sources. Test inaccessible inventories and duplicates. |
| R017–R018 | Verify ACL and availability for local security posture fields, including Defender, firewall, Secure Boot, TPM and BitLocker. Keep policy access and action capability distinct. |
| R019 | Validate battery and power measurement units, averaging windows, applicability and ready/absent cases across hosts. |

## Changed files

The source inventory compares the workspace to the Wave 02 starting SHA-256 manifest. Local benchmark binaries and evidence fixtures produced during verification are recorded separately under `.tools`.

### Added

- `docs/architecture/nacht-0.3.0/implementation/EVENT_LOG_VALIDATION.md`
- `docs/architecture/nacht-0.3.0/implementation/IMPLEMENTATION_WAVE_02.md`
- `docs/architecture/nacht-0.3.0/implementation/PERFORMANCE_REGRESSION_ANALYSIS.md`
- `docs/architecture/nacht-0.3.0/implementation/PROCESS_IDENTITY_VALIDATION.md`
- `internal/app/eventlog_windows.go`
- `internal/app/wave02_windows_test.go`
- `internal/app/wave02_windows.go`
- `internal/cli/wave02_windows_test.go`
- `internal/core/wave02_windows_test.go`
- `internal/evidence/windows_intelligence_test.go`
- `internal/evidence/windows_intelligence.go`
- `internal/processes/identity_windows.go`
- `internal/report/windows_intelligence.go`
- `internal/security/file_cache_windows_test.go`

### Modified

- `docs/architecture/nacht-0.3.0/13_IMPLEMENTATION_BACKLOG.md`
- `docs/architecture/nacht-0.3.0/IMPLEMENTATION_HANDOFF.md`
- `docs/architecture/nacht-0.3.0/implementation/KNOWN_LIMITATIONS.md`
- `docs/architecture/nacht-0.3.0/implementation/TEST_MATRIX.md`
- `docs/SYSTEM_INTELLIGENCE.md`
- `internal/app/app.go`
- `internal/app/inventory_windows.go`
- `internal/app/network_windows.go`
- `internal/app/scans_windows.go`
- `internal/app/security_windows.go`
- `internal/app/tasks_windows.go`
- `internal/cli/intelligence_windows.go`
- `internal/core/native.go`
- `internal/core/registry.go`
- `internal/evidence/evidence.go`
- `internal/report/evidence.go`
- `internal/scan/evidence.go`
- `internal/scan/scan.go`
- `internal/security/file_windows.go`
- `internal/tui/intelligence_view.go`
- `scripts/benchmark-wave01.ps1`

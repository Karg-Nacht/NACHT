# Wave 04 implementation

## Initial audit and plan

The local workspace contains Wave 01–03 source, reports and Wave 03 paired measurements. Git metadata is absent. The Wave 03 Performance report records Quick legacy cold wall p50/p95 of 188.33/190.42 ms and evidence-v1 cold wall p50/p95 of 191.92/196.01 ms. Full and Security each have five comparison pairs. This evidence describes the tested machine and token.

The Autonomous Core already handles capability health, provider selection, deadlines and partial checkpoints. The Scan Engine owns profiles and scheduling. Reuse its opt-in evidence manifest, Windows diagnostic datasets, exact process instances, bracketed IP Helper attribution, Event Log windows and collected volume extents. Reuse FileCache and offline Authenticode inspection. Legacy JSON and evidence-v1 have separate validation and retention and provide compatibility fixtures. The existing security inventory has wire-visible heuristic findings and private executable context. The new engine needs a separate conservative decision contract, stable observation references, a typed bounded graph, and local history with its own retention.

1. Gate R020 with normalized observation, identity, freshness, source-family deduplication, conflict and confidence fixtures.
2. Gate R021 with robust bounded learning, regime separation, persistence, reset and poisoning fixtures.
3. Gate R022 with exact digest and file-version provenance, offline catalog and replacement fixtures.
4. Gate R023 with exact attribution or explicit abstention, temporal limits and competing explanations.
5. Gate R024 with validated typed rules, then connect the result to the CLI, TUI and local report history.
6. Replay compatibility checks and compare ordinary profile costs against the paired Wave 03 reference.

## A. Executive summary

Windows adds a read-only Intelligence module and CLI that turn selected scan observations into explainable resource, reputation, root-cause and security results. Learning is opt-in. The preview executable is under `dist/0.3.0-wave04`. Its SHA-256 is `106e0f3c0d9bd774adde48adfcd34bb041700caf8c2a337e8e44dea2bc9fafd9`.

## B. Delivery status

| Item | Implementation status | Verification status |
|---|---|---|
| R020 Evidence | IMPLEMENTED | TESTED with wrapper, freshness, reuse, scope, denied and conflict fixtures. VERIFIED on the Windows preview and history round-trip. |
| R021 Baselines | IMPLEMENTED | TESTED with deterministic longitudinal fixtures. VERIFIED on live resource observations. A long-running, multi-host holdout is UNVERIFIED. |
| R022 Reputation | IMPLEMENTED for local exact file history. PARTIAL for package-to-file association. | TESTED with exact digests, replacement, signature states and budgets. VERIFIED on the Windows preview. |
| R023 Root cause | PARTIAL for live device and boot attribution. | TESTED for same-record bugcheck, competing explanations, conflicts, temporal gaps and wrong entities. Native verified cross-device incidents are UNVERIFIED. |
| R024 Behavioral | IMPLEMENTED for the initial three rules. | TESTED with positive, benign, weak, stale, denied and conflicting fixtures. Live positive findings and a multi-host precision measurement are UNVERIFIED. |

## C. Architecture and data flow

The existing Scan Engine selects the opt-in Custom scope, and the Autonomous Core mediates collection. The inference package receives typed scalars and scoped relationships. Results flow to local history, text or structured JSON, and the Intelligence terminal module. [Architecture](INTELLIGENCE_ENGINE_ARCHITECTURE.md)

## D. Evidence schema and compatibility

The separate `nacht.intelligence-evidence.v1` and `nacht.intelligence.v1` contracts retain observation IDs, status, scope, provenance, counters and conflicts. The legacy wire and `evidence-v1` contracts use their existing paths. [Evidence specification](EVIDENCE_MODEL_SPECIFICATION.md)

## E. Baselines

Median, MAD and EWMA evaluate resource observations in a boot, power and sampling regime. Warm-up takes eight eligible windows. Strong deviations stay outside training, and three consecutive same-direction outliers make a sustained warning. [Baseline specification](BASELINE_ENGINE_SPECIFICATION.md)

## F. Software reputation

Handle-based local inspection binds file identity and SHA-256 to a checked path. Exact matches, file replacement, changes in place, publisher evidence and signature validity are distinct claims. The catalog records local history. [Reputation specification](SOFTWARE_REPUTATION_SPECIFICATION.md)

## G. Root-cause examples

Kernel-Power 41 leaves power interruption, hardware, thermal protection, and operating system or driver failure as competing explanations. A same-record nonzero BugcheckCode supports a ranked crash candidate while the trigger remains unresolved. Native WHEA or TDR entries with an unresolved device remain observations. [Cause specification](ROOT_CAUSE_ANALYSIS_SPECIFICATION.md)

## H. Defensive rule catalog

NACHT-BEH-001 covers services, NACHT-BEH-002 covers task actions, and NACHT-BEH-003 covers startup registrations. A finding requires an enabled verified target, a changed exact digest and an Authenticode digest mismatch. [Rule specification](DEFENSIVE_RULE_ENGINE_SPECIFICATION.md)

## I. False-positive validation

The fixtures cover benign unsigned files, ordinary valid signatures, disabled actions, missing or denied inputs, stale rows, unchanged digest, and conflicts. A live result is bounded to the observed collection scope. [Validation matrix](INTELLIGENCE_VALIDATION.md)

## J. Performance

The paired comparison uses the verified Wave 03 release executable. Legacy and evidence-v1 are measured separately. Opt-in analysis reports its graph size, phases and summed stream hashing time. [Measurements](INTELLIGENCE_PERFORMANCE.md)

## K. Storage and privacy

Separate caps apply to baseline, local catalog, historical results and detailed evidence. Evidence is associated with its result by scan ID and digest. Redaction uses allowlisted scalars and local keyed identities. The baseline reset is independent of scan history. [Storage and privacy](INTELLIGENCE_ENGINE_ARCHITECTURE.md#local-state)

## L. Test results

The Windows, Linux cross-target, CLI, ConPTY, profile, history, data and remaining environment checks are listed in the [validation matrix](INTELLIGENCE_VALIDATION.md).

## M. File change list

- Added `internal/app/analysis_windows.go` and updated `internal/app/app.go`, `internal/app/diagnostic_tasks_windows.go`, `internal/app/scans_windows.go`, `internal/app/security_windows.go`, and `internal/app/tasks_windows.go`.
- Added `internal/intelligence/baseline.go`, `engine.go`, `evidence.go`, `history.go`, `normalize.go`, `render.go`, `reputation.go`, `rootcause.go`, `rules.go`, and `store.go`, with `baseline_test.go`, `evidence_test.go`, `history_test.go`, `reputation_test.go`, `rootcause_test.go`, and `rules_test.go` in the same directory.
- Updated `internal/evidence/diagnostics.go`, `internal/processes/identity_windows.go`, `internal/scan/scan.go`, `internal/security/file_windows.go`, and `internal/security/rules.go`. Added `internal/processes/handles_windows_test.go` and `internal/security/identified_file_windows_test.go`.
- Added `internal/cli/analysis_windows.go` and `internal/cli/analysis_windows_test.go`. Updated `internal/cli/intelligence_windows.go`.
- Added `internal/tui/analysis.go`, `internal/tui/analysis_linux.go`, and `internal/tui/analysis_view_windows_test.go`. Updated `internal/tui/detail.go`, `internal/tui/intelligence.go`, `internal/tui/intelligence_view.go`, `internal/tui/model.go`, and `cmd/nacht/conpty_windows_test.go`.
- Added all linked Wave 04 specifications, validation and performance reports in this implementation directory. Updated `KNOWN_LIMITATIONS.md`, `README.md`, `docs/SYSTEM_INTELLIGENCE.md`, `docs/PROVIDERS.md`, `00_MASTER_ARCHITECTURE.md`, `13_IMPLEMENTATION_BACKLOG.md`, `IMPLEMENTATION_HANDOFF.md`, `research/01_AGENT_HANDOFF.md`, and `research/03_IMPLEMENTATION_BACKLOG.md`.
- Built `dist/0.3.0-wave04/nacht-windows-amd64.exe` and the Linux cross-target verification binary under `.tools/wave04-linux`. Local checks used `.tools/verify-wave04.ps1`, `.tools/benchmark-wave04.ps1` and `.tools/summarize-wave04.ps1`. The scripts generated isolated app-data directories, replay JSON and benchmark records under `.tools`.

## N. Known limitations

Native device and boot attribution, package-to-executable membership and field precision remain limited. Record the observed scope before extending any rule. [Known limitations](KNOWN_LIMITATIONS.md#wave-04-known-limitations)

## O. Next stage

Validate on a second Windows build and an authorized elevated fixture. Capture scrubbed WHEA, TDR, boot and device relationships, and run a time-separated benign holdout. Require verified adapter identity before broadening the live root-cause path. Evaluate R025 separately after those gates.

# Wave 04.1 refinement

## Executive summary

The Windows x64 preview stabilizes the native Event Log path, adds verified PCI component and executable package relationships within available evidence, and refines the Intelligence terminal workflow. The full Windows suite, vet, ConPTY and all seven profile replays passed. The standard-token host verified MSI and MSIX metadata acquisition and seven distinct live MSIX file identities. Hardware incident coverage remains partial.

## Pre-change audit and execution plan

Git reported that the workspace has no repository metadata. The existing source and release artifacts are the starting point. The Wave 03 and Wave 04 Windows previews and measurement records are available for comparison.

| Priority | Audit | Execution and checkpoint |
|---|---|---|
| P0 Event Log | The Wave 03 release and its legacy Wave 02 query overlay reproduced the same process handle-count failure as Wave 04. Native query and event ownership needs independent checks. | Reproduce and isolate handle growth. Verify cleanup, cancellation, typed failure and partial publication through deterministic and native stress tests. |
| P1 device attribution | WHEA records carry a partial PCI tuple. Display 4101 ordinarily carries a driver label. DXGI exposes adapter LUIDs and SetupAPI supplies PnP identity. | Require verified identifiers and applicable observation timing. Retain explicit unresolved attribution when a device link remains unproved. |
| P1 package matching | MSI and MSIX inventory identifies products but lacks authoritative executable membership. Reputation already inspects the exact file on a bounded handle. | Use bounded, product-declared executable candidates and verify canonical file identity. Preserve ambiguity and unavailable metadata. |
| P1 Intelligence | Baseline, reputation, root cause and three rules already have fixtures. Baseline trend and native publication need review alongside the missing identity joins. | Reuse existing inference and storage. Validate time, evidence strength, learning and false-positive gates. |
| P2 terminal | The Intelligence tab has a result table and evidence details. Overview hierarchy and narrow/detail navigation need verification. | Refine the existing tab and exercise layout, keyboard interaction, ConPTY and square graphs. |
| P2 release | Prior comparisons separate legacy and evidence-v1, alternate binary order and distinguish fresh NACHT folders from warm folders. | Pair released binaries with the candidate, replay seven profiles and compatibility checks, and produce a separate Windows x64 artifact. |

Each phase records its test results and outstanding limits before work on the next phase. The release gate includes the full Windows suite and vet, with Windows race coverage conditional on the installed toolchain.

## Event Log reliability

**IMPLEMENTED · TESTED · VERIFIED** on the current Windows x64 host. The failing test predates Wave 04. Wave 03 recorded the failure with the candidate and an overlay restoring the Wave 02 query logic. Before this change, the direct stress probe rose from 117 to 189 handles as the process went from seven to thirteen threads during initialization. In subsequent repeated epochs on one pinned owner thread, the handle count stabilized at 205. The Go runtime acquires Windows handles for its threads and processes can open unrelated handles while a package suite runs. The broad process count therefore cannot identify an Event Log leak by itself.

The collector pins each native handle lifetime to its owner thread. The cancellation callback drains before query close. Event handles are closed before XML parsing, including malformed and over-limit results. Render and close failures carry native status when available. Scoped history publishes intermediate records during long queries. Registry deadlines and provider admission remain in effect. [EvtQuery thread ownership](https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtquery) · [EvtCancel](https://learn.microsoft.com/en-us/windows/win32/api/winevt/nf-winevt-evtcancel)

The full Windows suite passed. The native handle check ran in 20 separate test processes, each with a 32-scan warm-up and 96 measured scans. The deterministic tests assert the closure order and cover normal, empty, large, malformed, denied, failed, canceled and partial results. The native test also ran four concurrent callers with repeated empty and populated queries. Successful empty Application and restricted Security with Win32 5 were observed on this host.

Changed `internal/app/eventlog_windows.go`, `internal/app/eventlog_windows_test.go`, `internal/app/wave02_windows.go`, `internal/app/wave02_windows_test.go` and `internal/app/diagnostic_history_windows.go`. A genuinely stuck RPC and elevated Security remain **UNVERIFIED**. [Full suite](../../../../.tools/wave04_1-phase1-suite.txt) · [Isolated handle measurements](../../../../.tools/wave04_1-event-isolated.txt)

## Device attribution

**IMPLEMENTED · TESTED** for the PCI component reported by WHEA 17 versions 0 and 1. The join requires the DeviceId validity bit, exact PCI segment/bus/device/function and vendor/product IDs, one present SetupAPI device and an arrival timestamp that covers the event. Numeric SetupAPI bus and address values corroborate localized location text. The latest retained Windows boot marker must agree with local uptime and precede the event in time and record order. The Intelligence graph uses a keyed PnP identity with boot scope and retains the original event time. The underlying fault remains unresolved until independently supported. [WHEA DeviceId validity](https://learn.microsoft.com/en-us/windows-hardware/drivers/ddi/ntddk/ns-ntddk-_whea_pciexpress_error_section_validbits) · [PCI segment location](https://learn.microsoft.com/en-us/windows-hardware/drivers/pci/obtaining-pci-segment-values)

**VERIFIED** for acquisition on this host. SetupAPI supplied 42 PCI location/arrival pairs and the System log supplied seven boot markers. **PARTIAL** overall. The replay contained no qualifying WHEA specimen. Display 4101 driver labels and unrelated or incomplete WHEA schemas yield explicit unresolved edges. The fixtures cover one adapter, multiple adapters with the same label, missing and stale devices, duplicate candidates, another boot, unrelated WHEA and driver-label-only TDR. [Focused test run](../../../../.tools/wave04_1-phase2-tests.txt)

Changed `internal/app/analysis_windows.go`, `internal/app/diagnostic_history_windows.go`, `internal/app/diagnostic_pnp_windows.go`, `internal/app/diagnostics_windows_test.go`, `internal/evidence/diagnostics.go`, `internal/intelligence/engine.go`, `internal/intelligence/normalize.go`, `internal/intelligence/rootcause.go` and `internal/intelligence/device_attribution_test.go`.

## Installed package membership

**IMPLEMENTED · TESTED** in the opt-in Intelligence software reputation results. MSIX uses the current user's WinRT registration, manifest identity and declared application executable. MSI uses the registered product context, cached installer database in read-only mode and the installed executable component key path. The collector opens both the inspected and declared paths against the same file identity and change time before returning a verified declaration. Result states are `MATCHED`, `UNMATCHED`, `AMBIGUOUS` and `UNAVAILABLE`, with package, context, entry and source for each verified declaration. `UNMATCHED` is scoped to the examined registrations with usable roots. Native package work uses the Registry worker budget and preserves completed matches at cutoff. The collector caps files, metadata reads, declarations and database rows. MSI closes its database, view and row handles on the creating thread. [MSIX application identity](https://learn.microsoft.com/en-us/powershell/module/appx/get-appxpackagemanifest) · [MSI component path](https://learn.microsoft.com/en-us/windows/win32/api/msi/nf-msi-msigetcomponentpathexw) · [MSI handle ownership](https://learn.microsoft.com/en-us/windows/win32/api/msi/nf-msi-msiclosehandle)

**VERIFIED** for acquisition on this host. Five of 175 MSI rows had both a cache and a usable install location. The cache and component query returned executable declarations for four of those products. All 84 MSIX registrations had a root and a sample of eight manifests opened. A final warm analysis matched 17 reputation entries across seven distinct file identities through MSIX. **PARTIAL** overall. The supported MSI set requires an install root and executable component key path. MSIX covers manifest application executables. A broader live match corpus across managed and denied registrations remains unverified. [Focused suite](../../../../.tools/wave04_1-phase3-tests.txt) · [Native package probe](../../../../.tools/wave04_1-package-live.txt) · [Live Intelligence summary](../../../../.tools/wave04_1-final-intelligence-summary.json)

Changed `internal/app/analysis_windows.go`, `internal/app/diagnostic_software_windows.go`, `internal/app/package_match_windows.go`, `internal/app/package_match_windows_test.go`, `internal/core/native.go`, `internal/evidence/diagnostics.go`, `internal/intelligence/engine.go`, `internal/intelligence/reputation.go`, `internal/intelligence/reputation_test.go`, `internal/security/file_windows.go` and `internal/security/rules.go`. [Worker-cutoff tests](../../../../.tools/wave04_1-package-cutoff-tests.txt)

## Intelligence validation

**IMPLEMENTED · TESTED.** The baseline trend is reconstructed from accepted training samples, including when opening an older baseline. Outliers, overlapping windows and contradictory measurements stay outside training. Existing tests replay opt-in persistence, eight-window warm-up, sampling gaps, sustained changes, drift, retention, reset isolation and corruption recovery. The root-cause engine requires the edge's exact event, target type and boot. It preserves independent-evidence requirements for an attributed WHEA component.

The three existing rules require a file-bound current digest and a prior exact digest from before the scan. Positive, benign unsigned, valid, disabled, stale, denied, conflicting, missing history, unchanged digest, same-scan prior and misbound digest fixtures passed for each rule. A single event supplies an observation or a bounded candidate. The tests exercise SHA-256, replacement, signature states, publisher evidence and exact history. Offline trust uses cached local Authenticode sources. Physically disconnected and real-world rule precision measurements are **UNVERIFIED**. [Focused suite](../../../../.tools/wave04_1-phase4-tests.txt)

Changed `internal/intelligence/baseline.go`, `internal/intelligence/baseline_test.go`, `internal/intelligence/engine.go`, `internal/intelligence/rootcause.go`, `internal/intelligence/rules.go` and `internal/intelligence/rules_test.go`.

## Terminal refinement

**IMPLEMENTED · TESTED.** The Intelligence view shows health, findings, warnings, observations, insufficient evidence, latest activity and baseline learning above the selectable results. The table reserves space for the actual overview height. The detail view groups evidence by its role and puts the next diagnostic step before the evidence inventory. Software reputation and package provenance are accessible with `s`. Existing theme and square graphs remain in the native console path.

**VERIFIED** through ConPTY and model tests at 80×24, 100×30, 120×40, 160×50 and 200×60, including a resize back to 80×24, entry and exit from details and help, module navigation, refresh and cancellation. The desktop Windows Terminal full-screen toggle is **UNVERIFIED**. [ConPTY checkpoint](../../../../.tools/wave04_1-phase5-conpty.txt)

Changed `internal/tui/analysis.go`, `internal/tui/analysis_view_windows_test.go`, `internal/tui/detail.go`, `internal/tui/intelligence_view.go`, `internal/tui/model.go`, `internal/tui/tables.go`, `internal/intelligence/render.go` and `cmd/nacht/wave01_conpty_windows_test.go`.

## Performance and release verification

**VERIFIED** on Windows 11 Pro x64 build 26200.6713 with a standard token. Fresh Quick evidence wall p50/p95 measured 197.62/201.01 ms, versus 197.87/201.83 ms in Wave 04. Its CPU median increased in the final series and shifted in the opposite direction in preflight. Warm Intelligence measured 3.970 s median versus 3.938 s in Wave 04. The largest observed candidate cancellation p95 across the paired series was 12.63 ms. All figures are same-host results. [Performance comparison and reproduction](PERFORMANCE_WAVE_04_1.md)

The full suite, Windows vet and portable ConPTY passed. All seven profiles matched the reference check plans and restored their reports. Intelligence history, four exports and baseline reset passed on fresh local state. TOML migration, recovery and legacy wire fixtures passed. Windows race was **BLOCKED** by the missing GCC executable. Linux built and passed vet as a cross-target. Published Linux 0.1.1 binary and package checksums all matched. [Full test matrix](TEST_MATRIX.md#wave-041-validation) · [Known limitations](KNOWN_LIMITATIONS.md#wave-041-known-limitations)

Changed `cmd/nacht/version_windows.go` and added `scripts/benchmark-wave04_1.ps1`. The user guide and existing validation documents reflect the new behavior and its scope.

### Windows x64 preview

[nacht-windows-amd64.exe](../../../../dist/0.3.0-wave04.1/nacht-windows-amd64.exe) · [SHA256SUMS.txt](../../../../dist/0.3.0-wave04.1/SHA256SUMS.txt)

`2e68d416d26673bbe1a02b7aded8367771798b1c83bc7c3767bb957a3d42cbb9`

### Next validation stage

Replay scrubbed WHEA and TDR incident captures on a second Windows 11 build with multiple adapters. Add controlled managed MSI, denied MSIX and legitimately replaced signed-file fixtures. Run the existing race and full-screen terminal gates in that lab and repeat the Quick CPU comparison.

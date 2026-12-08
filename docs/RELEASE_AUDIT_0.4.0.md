# NACHT 0.4.0 release audit

## Initial audit · 7 December 2026

The workspace is a Wave 05 source snapshot. Git status reported that there is no Git repository. The master architecture, Autonomous Core audit and integration, Intelligence and Hardware architecture, Wave 01–05 reports, 04.1 refinement, hardware performance, provider and coverage matrices, limitations, test matrix, README, changelog, and the System Intelligence, Configuration and Build guides describe the baseline.

The source uses the existing Registry, native execution lanes, seven-profile check scheduler, Windows Event Log and boot-bound process identity, evidence-v1, deterministic Intelligence rules and hypotheses, local baselines/catalog, report history and Windows hardware providers. CLI and TUI share the collectors. The Linux entry point reports 0.1.1.

| Area | Initial evidence |
|---|---|
| Hardware | NVML and CUDA resolve from System32 and are present. Windows 11 Pro build 26200, standard token, one RTX 5050. Windows fallback exists for other adapters. There is no ADLX or IGCL collector in the source. |
| Performance | Archived Wave 04.1 and Wave 05 executables are present. Wave 05 introduced ATA/SATA failure prediction and NVML/CUDA discovery. Stored timings group these together with other work. |
| TUI | Hardware has resize and adapter fixtures. Overview's layout fixture stopped short of the required 200×60 case. Actual Windows Terminal presentation needs separate qualification. |
| Packaging | Go and WiX are available in the workspace. Windows runtime version was 0.3.0-wave05 and script defaults were 0.2.0. WiX authors x64 per-machine install, major upgrade, and removable PATH entry. |
| GitHub | The source snapshot has no project LICENSE. License terms require the project owner's decision. |
| Compatibility | Preserve legacy JSON, evidence-v1, TOML migration, local history and exports, and archived Linux 0.1.1 distribution. |

The recoverable baseline copy is under `.tools/release-0.4.0/source-before`. Historical binary hashes were recorded separately before rebuilding.

## Final gate · RELEASE CANDIDATE

| Gate | Decision | Evidence |
|---|---|---|
| P0 | TESTED | Portable launch, read-only policy, clean exit, bounded provider execution, cancellation, existing history recovery and all seven profiles passed on Windows 11 x64. No critical crash or compatibility regression surfaced in these runs. |
| P1 | PARTIAL | Live profile and Intelligence runs, storage, exports, migration, Hardware/Intelligence resize and resource measurements passed. Maximized and full-screen Windows Terminal presentation remains unverified. Race detector is toolchain-blocked. Hardware results cover one host plus fixtures. |
| P2 | VERIFIED for local artifacts | Portable, MSI, checksums, user guide, release notes, known limitations and test matrix are under `dist/0.4.0`. MSI content and installation metadata were checked statically. Live install, upgrade and uninstall require a suitable elevated test session. |

A public source release requires a Git checkout and an owner-approved project license. The 0.4.0 binaries remain unsigned. No publishing action was taken. The Linux 0.1.1 distribution was verified against its prior hashes.

## Architecture, safety and privacy

Autonomous Core remains the only provider registry and fallback mechanism. The scan engine still owns profile plans, budget, cancellation and partial evidence. The Intelligence Engine still receives bounded local observations through that path and keeps its existing rules and hypotheses. The hardware view overlays independently scoped sources only when their identity and freshness support the join. Scan history continues to persist legacy JSON plus a versioned evidence sidecar validated against the original record digest.

`nvml.dll` and `nvcuda.dll` use absolute System32 paths and System32 dependency search. Windows inbox libraries use system-only resolution. The NVIDIA utility resolves through Windows' System or Program Files directories and receives fixed query arguments. Opt-in integrity commands resolve from the Windows system directory and use verification flags. Windows mutation entry points return the read-only policy error. Local config, cache, history retention and export writes operate on NACHT-owned paths.

Executable trust uses Windows' local embedded signatures and catalogs with network retrieval disabled. Report fixtures verified masking and HTML escaping. Evidence coverage added to text and HTML uses check, field, provider, state and reason. Machine and network context may still appear in ordinary exports, so the guide explains what to review. The examined paths have no cloud dependencies or telemetry uploads.

## Changed project files

| Area | Files |
|---|---|
| Version and packaging defaults | `cmd/nacht/version_windows.go`, `scripts/build.ps1`, `scripts/package-windows.ps1`, `internal/control/control.go` |
| NVIDIA native calls | `internal/app/diagnostic_nvml_windows.go` |
| TUI and layout fixtures | `internal/tui/hardware.go`, `internal/tui/view.go`, `internal/tui/hardware_windows_test.go`, `internal/tui/layout_test.go` |
| History coverage and exports | `internal/cli/intelligence_windows.go`, `internal/report/evidence_test.go`, `internal/report/history.go`, `internal/report/report.go` |
| Existing documentation | `README.md`, `CHANGELOG.md`, `docs/BUILD.md`, `docs/SYSTEM_INTELLIGENCE.md` |
| Release documentation | `docs/RELEASE_AUDIT_0.4.0.md`, `docs/HARDWARE_QUALIFICATION_0.4.0.md`, `docs/PERFORMANCE_0.4.0.md`, `docs/TEST_MATRIX_0.4.0.md`, `docs/KNOWN_LIMITATIONS.md`, `docs/USER_GUIDE.md`, `docs/RELEASE_NOTES_0.4.0.md` |
| Local distribution | `dist/0.4.0/nacht-windows-amd64.exe`, `dist/0.4.0/nacht-0.4.0-windows-amd64.msi`, `dist/0.4.0/SHA256SUMS.txt` and copies of the release documentation |
| Workspace evidence | `.tools/release-0.4.0` contains the source checkpoint, temporary probes and scripts, raw timings, MSI extraction, build/test logs and isolated smoke state |

[Hardware qualification](HARDWARE_QUALIFICATION_0.4.0.md) · [Performance](PERFORMANCE_0.4.0.md) · [Test matrix](TEST_MATRIX_0.4.0.md) · [Known limitations](KNOWN_LIMITATIONS.md)

## Public release candidate preflight · 8 December 2026

**Release classification** · Release candidate `v0.4.0-rc.1`. The portable
application, compatibility checks, and MSI package integrity passed. Keep the
stable tag pending a live installer lifecycle in a disposable Windows
environment. Windows Terminal fullscreen and physical AMD/Intel qualification
are also open.

| Gate | Status | Evidence |
| --- | --- | --- |
| Core application and release safety | PASSED | Candidate startup, seven profiles, Windows mutation policy, bounded native execution, cancellation, partial evidence and report replay verified. |
| Installer integrity | PASSED | Native MSI table inspection, standard-user cabinet extraction and equality with the portable EXE and release license bundle. |
| Installer lifecycle | UNVERIFIED | Approved only in an isolated Windows environment with independently verified cleanup. None was available locally. |
| Regression | PASSED | Windows tests and vet, live contract smoke, packaged ConPTY, and Linux cross-build and cross-vet. |
| Local Windows race | BLOCKED | CGO requires a compatible C compiler. GCC is absent on the test host. |
| Source distribution rights | PASSED | Confirmed copyright holder Karg Nacht. Original code is GPL-3.0-only. First-party notices, upstream dependency notices, Unicode terms and the full GNU text are included. |
| Public-tree privacy | PASSED | Reviewed source, fixtures, document and archive inventory, and credential and identifier patterns by path. Synthetic and masked fixture values are retained. The source snapshot had no Git metadata or older commits to scan. |

The initial public history starts from the reviewed snapshot. Local toolchains,
benchmark state, old build outputs, private diagnostic records and the older
research ZIP are outside the public tree. The current research summaries,
citations and implementation reports remain in the repository. No existing Git
history was available in the workspace or under the verified repository name
before publication.

The Windows platform blocks the legacy mutation commands. User-initiated
exports and NACHT's own configuration, retention and logging are local writes.
The separate historical Linux behavior includes confirmed process and service
control and is outside the Windows read-only guarantee.

[License](../LICENSE) · [Third-party notices](../THIRD_PARTY_NOTICES.md) ·
[Test matrix](TEST_MATRIX_0.4.0.md) · [MSI validation](MSI_VALIDATION_0.4.0.md)

## Hosted verification

GitHub Actions passed the suite, vet, build, and race detector on Windows and
Ubuntu. The Windows runner uses its dedicated temporary directory for
exact-path identity fixtures. This adjustment is limited to the workflow.
Local Windows race remains toolchain-blocked. The public-tag checkout rebuilt
the portable executable to the same SHA-256 as the release, with module
network access disabled.
[Hosted CI](https://github.com/Karg-Nacht/NACHT/actions/runs/48047731829)

# Wave 01 test matrix

The Windows host used Go 1.26.6 from `.tools/go/bin`. Commands shown as `go` used that executable. The default Go environment used the workspace dependency and build caches and `GOPROXY=off`.

| Check | Command or fixture | Result |
| --- | --- | --- |
| Windows baseline before changes | `go test ./...` | PASS, Windows runtime. |
| R006, R001 and R004 milestone suites | `go test ./...` | PASS after each milestone's implementation. |
| Windows complete suite | `go test ./... -count=1` | PASS, including configuration migration, legacy JSON, v1, history, ConPTY and concurrency fixtures. |
| Repeated execution stress | `go test ./internal/core ./internal/scan -count=20` | PASS. Shared subscriptions, bounded admission, worker drain, quarantine, cooldown and immutable checkpoints. |
| Original portable terminal smoke | `NACHT_CONPTY_BINARY=<candidate> go test ./cmd/nacht -run '^TestPortableConPTY$' -count=1 -v` | PASS. Portable executable, square graph, resize, Quick scan and clean exit. |
| Console navigation, resize, details and cancellation | `go test ./cmd/nacht -run '^TestConPTY' -count=1 -v` | PASS. Interactive mode was verified through a real pseudoconsole. The signal path returned exit 130 and the legacy JSON recorded cancellation. |
| Windows vet | `go vet ./...` | PASS. |
| Windows/amd64 build | `GOOS=windows GOARCH=amd64 go build ./...` | PASS. Builds Windows code. Separate Windows runtime evidence is listed above. |
| Windows race detector | `go test -race ./...`, then `CGO_ENABLED=1 go test -race ./...` | BLOCKED. Default CGO is off. With CGO on, the runtime build requires a Windows GCC executable that is absent. |
| Linux/amd64 build | `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ./...` | PASS, cross-compilation. |
| Linux/amd64 vet | `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go vet ./...` | PASS, cross-analysis. |
| Linux runtime | `wsl --list --quiet` | BLOCKED. Windows hosts no installed WSL distribution. Cross-compilation does not execute Linux tests. |
| Windows real collectors | `scripts/benchmark-wave01.ps1` and opt-in CLI tests using isolated settings and state | Quick, Full, Security, Network and targeted provider scans ran on a standard token. Partial exit 6 is an observed scan outcome where some data was unavailable. |
| Elevated verification, installer and another Windows build | No matching lab environment | UNVERIFIED. |

During implementation the deadline-provenance regression and a same-ID sidecar retry failure were detected by uncached tests. Registry now retains the observer cutoff cause, and Report Store accepts a retry when the v0 bytes already committed match. Evidence bytes can be replaced atomically. The legacy immutable write contract still rejects a different record with that ID.

The first ConPTY harness inherited redirected standard handles. The test child now opens the pseudoconsole input and output explicitly. One Windows-specific Right key selects Diagnostics from Overview, consistent with the production navigation order. The original portable test was restored to its pre-wave SHA-256 after a filename collision, and the added ConPTY tests live in a separate file.

## Wave 02 validation

The Windows host uses the existing workspace Go 1.26.6 toolchain in `.tools/go/bin`. In the commands below, `go` refers to that binary. Windows runtime tests were run with the current standard token on build 26200. All fixed-scope, fast live integration fixtures use read-only inspection. The socket fixtures bind temporary loopback ports owned by the test process and send no traffic.
| Gate | Command or observation | Result |
| --- | --- | --- |
| Starting Wave 01 suite | `go test ./... -count=1` | PASS before source changes. The checkout has no Git metadata. |
| Windows tests and static analysis | `go test ./... -count=1`, `go vet ./...` | PASS. Includes legacy schema, history, check IDs, profile plans, configuration and Wave 01 evidence. |
| Windows/amd64 build | `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./...` | PASS. The separately linked Windows test binary ran the real commands below. |
| Registry and Scan Engine repetitions | `go test ./internal/core ./internal/scan -count=20` | PASS. Covers check cutoffs, collected batches, bounded admission, worker drain and cancellation. |
| Wave 02 targeted repetitions | `go test ./internal/app ./internal/core ./internal/evidence ./internal/cli ./internal/security -run 'Wave02\|Synthetic\|ScopedObservation\|ScopedRegistry\|FileInspectionCache' -count=10 -v` | PASS. Includes malformed and conflicting evidence, Win32 5, all four owner tables and report history. |
| Process churn and endpoint disappearance | `go test ./internal/app -run '^TestWave02NativeProcessExitAndEndpointDisappearance$' -v -count=10` | PASS. 80 temporary child processes exited naturally after a synchronized handshake. A closed UDP endpoint remained in its prior capture and was absent in the following capture. |
| Event query equivalence | `go test ./internal/app -run '^TestWave02LegacyEventTransportEquivalence$' -v` as part of the Wave 02 targeted suite | PASS. Native and utility projections matched within an identical fixed seven-day query. The first repeated run had 47 distinct matching errors. |
| Portable terminal and interactions | `NACHT_CONPTY_BINARY=.tools/nacht-wave02-gated.exe go test ./cmd/nacht -run '^Test(PortableConPTY\|ConPTY)' -count=1 -v` | PASS. Portable TUI launch, square graph, resize, navigation, an interactive scan and Ctrl+C. |
| Race detector | `go test -race ./...`, then `CGO_ENABLED=1 go test -race ./...` | BLOCKED. The default race build requires cgo. With cgo on, Windows GCC was missing. |
| Linux/amd64 cross-check | `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ./...` and `go vet ./...` with the same environment | PASS. A Linux compatibility binary was also built outside `dist`. Shipped 0.1.1 portable SHA-256 remained `dc4a6cda59d00e3d7119cd088bf4ba3c7d680b3fe854ae325f9e9be2078537a4`. |
| Linux runtime | `wsl.exe --list --quiet` | BLOCKED. WSL is not installed on this host. |
| Paired benchmarks | `scripts/benchmark-wave01.ps1` with `-ProcessMetrics`, and the opt-in `TestWave02MeasureTrustLanes` | PASS for collection. Security improved in both comparisons. [Performance results](PERFORMANCE_REGRESSION_ANALYSIS.md) |
| Elevation and alternate Windows builds | No matching lab run | UNVERIFIED. Windows runtime results apply to the build 26200 standard token. |

The opt-in CLI smoke produced results for Quick with explicit `system.events` (5 checks, exit 6), Full (18, exit 6), Security (8, exit 6), Network (2, exit 0), Startup (4, exit 6), Performance with `--duration 1s` (3, exit 0) and Custom (3, exit 0). The Custom scan included events, processes and endpoints. The saved Custom evidence loaded through `reports show SCAN_ID --json --schema evidence-v1` and the CLI fixture compared the full extended payload with the stored version. Output files from the exact commands are under `.tools/wave02-validation-*.txt`.

## Wave 03 validation

The Windows run used Go 1.26.6 on Windows 11 build 26200 x64 with the current standard token. The existing suite passed before Wave 03 and following each subwave. Runtime comparisons used fresh local state directories. The build entry point was `scripts/build.ps1 -Target windows -Version 0.3.0-wave03`.

| Gate | Result |
|---|---|
| `go test ./... -count=1` | PARTIAL. The suite passed at the subwave gates and after the final source build. Subsequent runs intermittently failed the Wave 02 Event Log handle-count assertion. |
| `go vet ./...` | PASS on Windows/amd64. |
| `go test ./internal/core ./internal/scan ./internal/app -run 'Test.*(Cutoff\|Bound\|Timeout\|Diagnostic\|Topology\|Storage)' -count=20` | PASS, including bounded Registry/Engine waits and immutable checkpoints. |
| `go test ./cmd/nacht -run '^Test(PortableConPTY\|ConPTY)' -count=1 -v` | PASS, including interactive cancellation, terminal resize and square graph navigation. |
| Windows/amd64 executable | PASS. The packaged preview launches and reports the Wave 03 version. |
| Linux/amd64 build and vet | PASS. Frozen `dist/0.1.1/nacht-linux-amd64` retained SHA-256 `dc4a6cda59d00e3d7119cd088bf4ba3c7d680b3fe854ae325f9e9be2078537a4`. Runtime unavailable because WSL is absent. |
| `go test -race ./...` | BLOCKED. Go requires cgo and a compatible GCC for this Windows build. The cgo retry reported missing `gcc`. |
| Elevated or alternate-hardware validation | UNVERIFIED. See the separate domain validation reports. |

### Evidence runs and report replays

| Profile | Checks | Source datasets | Exit | Reload |
|---|---:|---:|---:|---|
| Quick | 4 | 3 | 6 | Matched |
| Full | 26 | 23 | 6 | Matched |
| Security | 10 | 8 | 6 | Matched |
| Performance, 1 second | 5 | 4 | 0 | Matched |
| Network | 2 | 0 | 0 | Matched |
| Startup | 4 | 3 | 6 | Matched |
| Custom, storage / platform protection / update history | 3 | 5 | 0 | Matched |

Exit 6 indicates a partial check set. Several completed informational checks still had source-level limitations. Each persisted `windows_intelligence` payload matched a subsequent evidence-v1 read. Full returned 272 SCM rows, 215 Task Scheduler rows including traversal metadata, 330 PnP rows including installed packages, 175 MSI rows, 85 MSIX packages, two DXGI adapters and 325 WDDM process-engine rows in the selected sample. These counts are per source and vary with the live system.

### Event Log handle-count reproduction

The archived test asserts a tolerance of four for the total process handle count across eight short Event Log collection and cancellation sequences. The final candidate exceeded that tolerance in 4 of 50 isolated repetitions. A temporary Go overlay restored the Wave 02 query control flow for that test while keeping the same Windows host, Go runtime and test harness. It exceeded the tolerance in 5 of 100 repetitions. The aggregate inspection cannot identify the type or owner of the additional handles. The handle gate remains partial. The cancellation and partial evidence conditions inside the fixture passed before the handle-count assertion.

The final preview executable was replayed across all seven profiles. Its Full report contained six PnP declared catalog names, live NVMe Identify and SMART observations for one device, and a typed permission restriction for each of the three NTFS dirty-flag queries.
The final full suite passed with serial package execution. The targeted Wave 03 deterministic fixtures passed 20 repetitions.

## Wave 04.1 validation

The final preview ran on Windows 11 Pro x64 build 26200.6713 under a standard token. The shipped executable reports `0.3.0-wave04.1`.

| Gate | Status | Result |
|---|---|---|
| Windows Go suite | TESTED | `go test ./... -count=1` passed with the preview bound to ConPTY. [Log](../../../../.tools/wave04_1-final-go-test.txt) |
| Windows vet | TESTED | `go vet ./...` passed. [Log](../../../../.tools/wave04_1-final-vet.txt) |
| Windows x64 artifact | VERIFIED | PE machine `0x8664`, preview version, SHA-256, portable launch and clean exit verified. [Executable](../../../../dist/0.3.0-wave04.1/nacht-windows-amd64.exe) |
| Native Event Log | VERIFIED | System and Application read. Security returned Win32 5. Repeated and concurrent native queries, empty results, partial cancellation, malformed records and provider error fixtures passed. The isolated suite recorded 60 stable 32-scan epochs after warm-up. |
| WHEA and TDR | TESTED · PARTIAL | Multiple adapters, similar labels, stale and missing identities, unrelated WHEA and incomplete TDR fixtures passed. The host supplied native PCI data and boot markers. A qualifying WHEA incident remains unverified. |
| Installed package membership | VERIFIED · PARTIAL | Deterministic fixtures exercise all four states, exact paths, replacement and restrictions. The native scan matched 17 reputation entries across seven distinct executable identities, all from MSIX declarations. MSI component declarations were verified separately. |
| Intelligence and false positives | TESTED | Baseline warm-up, exclusion, drift, retention and recovery passed. The three defensive rules passed positive, benign, denied, stale, contradictory and weak-signal cases. The native pass produced observations and abstentions. |
| TUI and ConPTY | VERIFIED | 80×24, 100×30, 120×40, 160×50 and 200×60. Navigation, refresh, result detail, Escape, help, resize, cancellation and square graphs passed. [Log](../../../../.tools/wave04_1-final-conpty.txt) |
| Desktop full-screen | UNVERIFIED | Windows Terminal was unavailable for the desktop toggle. The 200×60 view was exercised in ConPTY. |
| Profiles and JSON | VERIFIED | All seven evidence-v1 profiles matched the two reference builds' check IDs. Legacy JSON shape and evidence-v1 validation fixtures passed in the full suite. |
| History and exports | VERIFIED | All seven scans and the detailed Intelligence graph round-tripped. JSON, HTML, Markdown and text exports generated. The baseline reset preserved scan history and the separate executable catalog. [Live replay](../../../../.tools/wave04_1-final-verification.json) |
| TOML migration and recovery | TESTED | User settings survive schema migration. Malformed and unwritable configuration paths recover through the tested bootstrap behavior. |
| Performance and cancellation | VERIFIED | Paired scans, resource measurements, Intelligence and 30 cancellation samples per build and state against each control. [Performance report](PERFORMANCE_WAVE_04_1.md) |
| Windows race detector | BLOCKED | The default command requires CGO. With CGO enabled the toolchain reported missing GCC. [CGO attempt](../../../../.tools/wave04_1-race-cgo.txt) |
| Linux x64 | TESTED · PARTIAL | Cross-build and cross-vet passed. The published Linux 0.1.1 portable binary, DEB and RPM passed their stored SHA-256 checks. Native Linux runtime was unverified. |
| Alternate or elevated Windows | UNVERIFIED | Current runtime results cover one Windows build and one standard-token host. |

### Wave 04.1 live profile replay

| Profile | Checks | Result | Exit | Restored |
|---|---:|---|---:|---|
| Quick | 4 | PARTIAL | 6 | Yes |
| Full | 26 | PARTIAL | 6 | Yes |
| Performance, one second | 5 | COMPLETED | 0 | Yes |
| Security | 10 | PARTIAL | 6 | Yes |
| Network | 2 | COMPLETED | 0 | Yes |
| Startup | 4 | PARTIAL | 6 | Yes |
| Custom, host and volumes | 2 | COMPLETED | 0 | Yes |

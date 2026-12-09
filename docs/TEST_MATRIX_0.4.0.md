# NACHT 0.4.0 test matrix

Qualification on 9 December 2026 used the Go 1.26.12 toolchain, vendored sources, a standard-user Windows 11 Pro x64 desktop and disposable Windows CI workers.

| Area | Result and coverage |
| --- | --- |
| Build, analysis and unit tests | Formatting, `go vet ./...`, `go test -count=1 ./...`, and the Windows x64 release build passed. The CGO-disabled executable reports `NACHT 0.4.0`. Windows race tests passed locally with CGO and LLVM-MinGW. The hosted CI also exercises Ubuntu compatibility. |
| Windows providers | Native Event Log collection, cancellation, timeout, absent and disabled channels, capped partial rows and query-handle ownership passed. Boot-bound process identity, PID reuse and network attribution have regression fixtures. Restricted or missing observations retain a reason. |
| Diagnostic contracts | All seven profiles ran against the legacy JSON and evidence-v1 contracts on Windows. Replay preserved report IDs. Incomplete sources returned partial evidence and the documented exit code 6. |
| Persistence | First-run configuration, schema 1→2 migration with backup, report replay, eight scan and Intelligence export combinations, local learning and baseline reset passed. New tests cover failed sidecar writes and retention cleanup. |
| Rules and privacy | Security and behavior rule fixtures, resource time-window boundaries, redaction of authorization headers, terminal-control escaping, and HTML escaping passed. A Windows mutation command returned read-only exit code 5. |
| Terminal | Packaged ConPTY exercises launch, key handling, scan cancellation, resize and exit. Size coverage includes a compact 46×13 terminal and layouts from 80×24 to 200×60. Hardware fixtures cover incomplete CPU topology, long labels and multiple cards. Windows Terminal launched maximized and full-screen. Desktop screenshot inspection remains open because the capture helper failed to initialize. |
| Physical hardware | Windows CPU topology, one RTX 5050, one NVMe drive and two SATA driver flags were exercised on Windows 11. Physical AMD/Intel GPUs, hybrid GPUs, hotplug and other driver versions need additional machines. |
| Load and runtime | Paired RC1 and 0.4.0 timings, first-frame startup, idle CPU, an extended Hardware dashboard run and bounded intelligence benchmarks are documented separately. |
| Installer | Hosted fresh install, rollback, RC1 upgrade, downgrade rejection, hash comparison, history replay and uninstall passed. The raw machine PATH string and type were checked. Interactive desktop UAC and 0.2.0 upgrade remain open. |
| Security tooling | Go module verification and govulncheck on the source and x64 executable passed after dependency updates. Gitleaks also checked Git history. |
| Credentials and privilege | The ordinary host runs used a standard account. A disposable runner exercised per-machine installation. Physical hardware and privileged Security-channel coverage remain limited to the cases available on those hosts. |

[Release audit](RELEASE_AUDIT_0.4.0.md) · [Hardware qualification](HARDWARE_QUALIFICATION_0.4.0.md) · [Performance](PERFORMANCE_0.4.0.md) · [MSI validation](MSI_VALIDATION_0.4.0.md) · [Desktop procedure and remaining limits](KNOWN_LIMITATIONS.md) · [CI runs](https://github.com/Karg-Nacht/NACHT/actions/workflows/ci.yml)

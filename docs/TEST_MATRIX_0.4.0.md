# NACHT 0.4.0 test matrix

| Verification | Status | Result |
| --- | --- | --- |
| Windows `go test ./... -count=1` | PASSED | Go 1.26.6 with vendored dependencies. Fixtures exercised Autonomous Core discovery and fallback, cancellation, partial results, Event Log ownership, process identity, network attribution, security rules, baselines, software reputation and root-cause analysis. |
| Windows `go vet ./...` | PASSED | Completed with the same Go toolchain. |
| Windows `go test -race ./...` | BLOCKED | Local CGO build could not find `gcc`. GitHub Actions has a Windows race job. See the run for its result. |
| Windows amd64 build and CLI version | PASSED | CGO-disabled build launched as `NACHT 0.4.0-rc.1`. |
| Packaged ConPTY and layout fixtures | PASSED | Launch, navigation, scan, cancellation, resize and clean exit. Hardware and Intelligence exercised 80×24, 100×30, 120×40, 160×50 and 200×60. Layout fixtures covered missing fields, multiple cards and long device names. |
| Windows Terminal desktop | UNVERIFIED | No installed Windows Terminal was detected in the test session. Read the manual procedure for normal, maximized and full-screen desktop checks. |
| Seven profiles and both JSON contracts | PASSED | All 14 candidate invocations produced usable results. Exit 6 returned structured partial evidence where expected. Evidence-v1 replay retained identity, state and observations. |
| History, exports and configuration | PASSED | First-run configuration, schema 1→2 migration and backup, saved report reopen, eight scan/Intelligence exports, local learning and baseline reset. |
| Hardware | PASSED | One RTX 5050, Windows CPU topology, one NVMe drive, and two SATA driver flags were verified in the Windows 11 hardware qualification. Unavailable sensor and adapter cases also have fixtures. |
| AMD, Intel, physical multi-GPU and hotplug | UNVERIFIED | Windows fallback and mixed-vendor fixture coverage passed. Physical systems were unavailable. |
| Hardware soak | PASSED | Ten minutes on the instrumented RC baseline in ConPTY, with bounded observed working set and clean exit. The handle trend and observation limits are in the performance report. |
| Windows read-only and privacy | PASSED | Candidate mutation guard returned exit 5. Windows command and native paths were reviewed. Sanitization and HTML escaping fixtures passed. |
| MSI metadata and extracted payload | PASSED | x64, per-machine installation, embedded cabinet, upgrade and PATH metadata, no custom actions. Extracted executable and notices matched the portable release files. |
| Live MSI lifecycle | UNVERIFIED | No eligible disposable Windows environment on the test host. The installer was never launched for a machine installation against this host. |
| Linux amd64 cross-build and cross-vet | PASSED | CGO-disabled from vendored dependencies. Six archived 0.1.1 release files retained their original hashes. |

[Release audit](RELEASE_AUDIT_0.4.0.md) · [Hardware qualification](HARDWARE_QUALIFICATION_0.4.0.md) · [Performance](PERFORMANCE_0.4.0.md) · [MSI validation](MSI_VALIDATION_0.4.0.md) · [Manual desktop procedure](KNOWN_LIMITATIONS.md)

## Hosted verification

GitHub Actions passed the suite, vet, build, and race detector on Windows and
Ubuntu. The Windows runner uses its dedicated temporary directory for
exact-path identity fixtures. This adjustment is limited to the workflow.
Local Windows race remains toolchain-blocked. The public-tag checkout rebuilt
the portable executable to the same SHA-256 as the release, with module
network access disabled.
[Hosted CI](https://github.com/Karg-Nacht/NACHT/actions/runs/48047731829)

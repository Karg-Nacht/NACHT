# NACHT 0.1.0 baseline audit

Cobra owns command routing. Bubble Tea owns the TUI and its asynchronous messages. The application composes existing typed adapters. The TUI owns its bounded graph history, responsive layout, focus, shortcuts and confirmation screens.

| Area | Existing implementation | Compatibility constraint |
|---|---|---|
| Host, CPU and memory | gopsutil, native Windows frequency and pagefile, Linux package power | Keep typed metrics, timestamps, exact byte counters and nulls |
| GPU | Fixed-location NVIDIA SMI adapter with a short cache | Keep independent field availability and typed GPU output |
| Sensors | Linux hwmon and gopsutil fallback. Windows accepts a local sensor file | Keep relative sensor paths and distinguish missing readings from zero |
| Storage | Windows volume APIs and Linux mount/sysfs adapters | Keep mounted-volume ordering, quota semantics and low-disk thresholds |
| Processes | Windows Toolhelp and Linux procfs enumeration, gopsutil metadata | Keep search, filters, interval CPU samples and individual inspection |
| System operations | SCM and systemd services, Windows process rights and Linux pidfds | Keep confirmation, immediate target revalidation and audit-before-execution |
| Configuration | TOML overlay on defaults in the user config directory | Keep all settings, including legacy compact mode |
| Diagnostics | Existing read-only checks based on snapshot data and the service adapter | Preserve the doctor array and error exit behavior |
| Packaging | PowerShell and Bash builds, WiX, GoReleaser, native CI matrix | Preserve target names, CGO-free builds and installation layout |

The original snapshot waits for its concurrent groups. The TUI already prevents repeated in-flight snapshot commands and limits table refresh. GPU executable lookup is cached for the process lifetime. Provider health is not centralized. Configuration is loaded without first-run creation, and audit records are opened only when recording an action.

## Checks before edits

- `git status --short --branch` reported that this directory has no Git metadata. Existing files are the baseline.
- The system PATH lacks Go. Using the existing `.tools/go/bin/go.exe` and local module cache, all baseline tests passed on Windows using Go 1.26.6.
- Baseline `go vet ./...`, Windows amd64 build and Linux amd64 cross-build passed.
- WSL is not installed on this host. The baseline Linux check was a cross-build.


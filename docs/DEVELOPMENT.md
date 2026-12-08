# Development

## Verify changes

```bash
go test ./...
go vet ./...
go build ./...
go test -race ./...
```

The race detector needs a supported CGO toolchain. The CI configuration runs Windows and Linux test jobs. The Windows policy tests use a fake operation adapter to verify that requests cannot reach mutation handlers. Linux 0.1.1 uses fake operation adapters and audit logs for its legacy confirmation tests.

The TUI tests run the Bubble Tea model at several terminal sizes, including short and narrow terminals. To exercise the Windows portable executable in a real pseudoconsole, run:

```powershell
./scripts/build.ps1
$env:NACHT_CONPTY_BINARY = (Resolve-Path ./dist/0.2.0/nacht-windows-amd64.exe).Path
go test ./cmd/nacht -run '^TestPortableConPTY$' -v -count=1
```

Set `NACHT_PROFILE_MONITOR=1` for the same test to also sample CPU and working set during five seconds of idle dashboard monitoring.

## Add a provider or module

Wrap a typed collector in an application adapter, declare its stable provider and capability IDs, and register it with the core scheduler. The adapter returns typed data for the legacy interfaces and normalized samples for the capability registry. Keep entity identity, timestamp, unit and availability on each sample. Use the same entity ID only when two sources can identify the same device reliably. Probe with the access already granted to the process.

Use fake providers for arbitration and failure tests. The Linux NVIDIA query test uses a local executable fixture. For a terminal smoke test, open Diagnostics, press `c` to show capabilities, inspect an entry with Enter, return with Esc and quit with `q`. Test with a temporary user profile to exercise first run without modifying an existing configuration.

Register a diagnostic check with a stable ID, category, platform, deadline and read-only classification. Wire its consumers through the shared application scan API. Keep OS calls in collectors or native adapters.

## Platform notes

- Sensor availability depends on firmware, kernel drivers, NVIDIA driver support, and the optional Windows sensor file.
- CPU package power on Linux needs readable powercap energy counters and two samples.
- Windows provides an active-process filter. Linux provides the process run state reported by procfs.
- Linux service enumeration depends on a running systemd system manager. Windows service enumeration is limited to entries visible to the current account.
- The Windows adapter exposes SCM inspection. Linux 0.1.1 retains its separate systemd control path.

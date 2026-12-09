# Architecture

`cmd/nacht` owns the executable lifecycle and version. Cobra registers commands in `internal/cli`. Bubble Tea owns the interactive state in `internal/tui`, with Bubbles for the search input and Lip Gloss for terminal styling. Both interfaces use the same application services.

| Package | Responsibility |
|---|---|
| `internal/app` | Composition, discovery lifecycle, typed provider adapters and diagnostics |
| `internal/core` | Capability registry, selection, timeouts, scheduling and health |
| `internal/telemetry` | Typed metrics, provider interfaces, gopsutil and native collectors |
| `internal/processes` | Process listing, interval CPU measurements, filtering and details |
| `internal/control` | Read-only policy, service inspection and platform permission checks |
| `internal/scan` | Scan profile registry, bounded execution, progress and partial results |
| `internal/security` | Executable metadata and versioned, deterministic findings |
| `internal/report` | Redaction, history, local exports and finding comparisons |
| `internal/config` | User paths, TOML defaults, validation, atomic bootstrap and migration |
| `internal/audit` | Rotating local operation audit and asynchronous diagnostic logging |
| `internal/display` | Shared text and unit formatting |

## Collection

R001, R002, R003, R004 and R006 are engineering work items. They cover evidence coverage, Windows Event Log, process and endpoint identity, provider budgets, and compatibility fixtures respectively. Runtime findings carry separate identifiers. Windows security inventory uses `SEC-*` rules, Intelligence uses `NACHT-BEH-*`, and Doctor uses named resource, storage and provider rules. See the [implementation handoff](architecture/nacht-0.3.0/IMPLEMENTATION_HANDOFF.md).

Cobra bootstraps configuration and storage before invoking application commands. The application registers existing adapters, probes environment, inventory and permissions in independent jobs, assesses capabilities and selects providers. The TUI starts monitoring while discovery completes. Capability and provider commands perform a discovery pass in the command's own session.

A background scheduler checks collection due times independently of the TUI redraw cadence. Each provider has its own interval and timeout and can have one collection in flight. The TUI waits for current host, CPU and memory readings and consumes completed GPU, storage and sensor snapshots asynchronously. It preserves rows during refresh and tracks a bounded history. A synchronous OS call can outlive its context. NACHT publishes a timeout and retains that provider's slot until the call returns. Other providers continue independently.

CPU utilization uses deltas of per-logical-CPU counters. Process CPU is a percentage of one logical CPU and can exceed 100% on multithreaded workloads. Missing counters or a first process sample yield unavailable readings until a usable interval exists. CPU identification is cached for up to ten minutes. The provider scheduler controls the NVIDIA SMI sampling interval. The native sensor adapter shares a short cache across temperature and fan requests.

Native graphics inventory and NVIDIA telemetry are separate sources. NVIDIA metrics are read in a single CSV request. Fields the driver marks unavailable retain their own status. Linux sensors use hwmon and a gopsutil temperature fallback. Linux can report package power when readable package-level powercap counters supply consecutive samples. Windows processor frequency, pagefile measurements and mounted-volume enumeration use read-only Win32 APIs. For a quota-limited Windows volume, capacity and free space reflect the current account's quota. Physical storage backing is best effort through Linux sysfs or Windows volume disk extents. Capacity queries for existing network mounts use OS filesystem calls and may contact the server that hosts the mount.

## Windows inspection and scan lifecycle

Cobra rejects legacy Windows control commands before configuration bootstrap or native lookup. The Windows control adapter exposes service enumeration and inspection through SCM read rights. The Windows policy is enforced at both the control manager and the native operation entry point. The Linux 0.1.1 control flow remains in the Linux adapter.

The scan engine runs registered checks on a bounded worker pool and emits progress as they start and finish. A Windows collector that outlives its deadline retains its execution slot until it exits. This prevents duplicating a call or exceeding the concurrency limit. The record retains every completed result, including available evidence from partially successful checks. Report generation applies privacy filtering before writing to the local history. Bubble Tea subscribes to progress while its monitoring loop continues independently.

## JSON contract

`status --json` emits an object with `collected_at`, `host`, `cpu`, `memory`, `gpus`, `sensors`, `volumes` and `issues`. `processes`, `storage`, `doctor` and `services` emit arrays. `process inspect` and `service status` emit a single object with `--json`.

Numeric telemetry objects have `name`, `value`, `unit`, `source`, `collected_at`, `status`, and an optional `error`. Status is `available`, `unavailable` or `disabled`. Unavailable numeric values are JSON `null`. Byte counters are integers. Timestamps use RFC 3339 with fractional seconds when present. Optional process start time, thread count and parent PID may be `null`. Unavailable string metadata is empty. Failed list collection may return partial items with a nonzero exit code. Argument and single-target lookup failures report an error on stderr. Inspect the exit code before consuming output.

`capabilities --json` and `capabilities rescan --json` emit arrays. `capabilities inspect ID --json` emits one capability object. Each object includes an ID, category, status, selected and preferred provider where applicable, alternatives, required permissions, last update and samples. A sample includes `capability_id`, optional entity, `value`, `unit`, `timestamp`, `provider_id`, `status` and optional reason. A missing or stale sample has a null value. A sample with an empty provider ID describes the capability before a source reports.

`providers [list|status] --json` emits an array of metadata and health objects. `providers inspect ID --json` emits one object. Health timestamps are nullable. Collection interval and timeout use duration strings. `system --json` includes the legacy status object under `system`, plus platform, permissions, terminal context, capabilities and network interfaces. `doctor --details --json` emits `checks`, `findings`, `capabilities` and `providers`. Findings carry stable rule IDs, severity, evidence and recommended next steps. Plain `doctor --json`, with or without `--refresh`, retains the check array.

Operation audit and diagnostic logs rotate into one previous file at 4 MiB and 1 MiB respectively. The diagnostic sink buffers writes with a fixed queue.

| Exit code | Meaning |
|---|---|
| 0 | Completed |
| 1 | Invalid arguments, operation failure or diagnostic `ERROR` |
| 2 | Explicit confirmation is missing |
| 3 | Operation denied by permissions |
| 4 | Platform operation unsupported |
| 5 | Windows read-only policy rejection |
| 6 | Partial scan record available |
| 7 | Scan produced no usable checks |
| 130 | Interrupted context |

## Windows sensor snapshots

An optional local producer can provide temperatures and fan RPM in a JSON file referenced by `monitoring.windows_sensor_file`. Relative paths are resolved beside the TOML file. Write a new complete file and atomically replace the previous snapshot when publishing. NACHT reads up to 64 KiB, accepts readings up to 30 seconds old and tolerates five seconds of clock skew.

```json
{
  "collected_at": "2026-01-01T12:00:00Z",
  "sensors": [
    {"id": "cpu.package", "label": "CPU package", "unit": "°C", "value": 42.5},
    {"id": "cpu.fan", "label": "CPU fan", "unit": "RPM", "value": null}
  ]
}
```

Replace the example timestamp and values with readings from the producer. IDs are stable and deduplicated. `°C` and `RPM` are the accepted units for this interface. The NVIDIA provider works independently of the sensor file.

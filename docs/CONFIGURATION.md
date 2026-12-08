# User configuration

The first command that uses the application creates a default TOML file and user storage. Use `--config PATH` to select an existing TOML file. Relative `windows_sensor_file` values resolve beside that file.

| Purpose | Windows | Linux |
|---|---|---|
| Configuration | `%APPDATA%/nacht/config.toml` | `${XDG_CONFIG_HOME:-$HOME/.config}/nacht/config.toml` |
| State | `%LOCALAPPDATA%/nacht/state` | `${XDG_STATE_HOME:-$HOME/.local/state}/nacht` |
| Cache directory | `%LOCALAPPDATA%/nacht/cache` | `${XDG_CACHE_HOME:-$HOME/.cache}/nacht` |
| Operation audit | `state/audit.jsonl` | `$XDG_STATE_HOME/nacht/audit.jsonl` or the state fallback |
| Collector diagnostics | `state/logs/diagnostics.jsonl` | `$XDG_STATE_HOME/nacht/logs/diagnostics.jsonl` or the state fallback |

Windows uses a roaming-data fallback for state and cache when local app data is unavailable. Linux accepts absolute XDG paths. An existing `audit.jsonl` beside the default config remains the active audit file. New Linux directories use mode 0700 and files use mode 0600. Windows files inherit the user-directory ACL.

Windows 0.2.0 migrates schema 1 to 2 after saving the original as `config.toml.v1.bak`. Unversioned files use `config.toml.v0.bak` and keep their original comments and formatting below the new schema marker. Explicit migrations and provider preference edits retain unknown TOML settings and may reformat comments. A malformed file or an unsupported schema stays in place, and NACHT reports the issue on stderr while using defaults. Linux 0.1.1 continues to use schema 1.

## Monitoring and discovery

| Setting | Default | Effect |
|---|---|---|
| `general.refresh_interval` | 1 | Dashboard, CPU and RAM cadence in seconds |
| `monitoring.storage_interval_seconds` | 10 | Mounted-volume collection cadence |
| `monitoring.process_interval_seconds` | 3 | Process-table minimum cadence, subject to the dashboard refresh period |
| `monitoring.provider_health_interval_seconds` | 45 | Read-only process permission recheck cadence |
| `monitoring.gpu.interval_seconds` | 3 | GPU cadence. Sensor adapters use this cadence with a 2-second minimum |
| `discovery.mode` | `"auto"` | Select a compatible provider for each capability |
| `discovery.rescan_interval` | `"15m"` | Repeat discovery while the TUI is running. Accepted range 1 minute to 24 hours |
| `providers.fallback_enabled` | `true` | Use a compatible source when a preferred source is unavailable |

The [0.1.1 example TOML](../configs/default.toml) lists the original monitoring settings. Windows first-run configuration includes the scan, security and report settings below. Existing layout, density, Unicode, glyph, history, compact-mode and hardware-enable settings retain their meanings.

## Diagnostic thresholds

The disk warning uses `low_disk_warning_percent` and is independent for each mounted volume. Resource warnings use `high_cpu_percent`, `high_memory_percent`, `low_available_memory_mib` and `sustained_seconds`. The available-memory check accepts zero to disable it. CPU and memory utilization recover five percentage points below their warning thresholds. Available memory recovers ten percent above its threshold. Missing or stale samples clear the sustained interval. Sustained findings reflect samples collected during the current NACHT session.

## Scan and report settings

| Setting | Default | Effect |
|---|---|---|
| `scans.max_concurrency` | 4 | Maximum concurrent checks, 1–16 |
| `scans.history_limit` | 100 | Retained scan records, 1–250, subject to a 128 MiB cache budget |
| `scans.default_profile` | `"quick"` | Profile used for `nacht scan` |
| `scans.timeouts.default_seconds` | 30 | Default individual check deadline |
| `scans.timeouts.full_audit_seconds` | 180 | Full audit and optional integrity deadline |
| `scans.timeouts.security_seconds` | 90 | Security review and executable inventory deadline |
| `scans.performance.sampling_seconds` | 30 | Performance observation window, 1–600 seconds |
| `security.enabled` | `true` | Enable Security Review and finding evaluation |
| `security.hash_relevant_executables` | `true` | Collect SHA-256 for eligible executable objects |
| `security.max_hash_file_size_mib` | 256 | Per-file hash limit, subject to the check’s remaining hash budget |
| `security.inspect_temporary_paths` | `true` | Evaluate temporary path evidence |
| `security.include_network_context` | `true` | Associate visible endpoint owners with process inventory |
| `reports.default_format` | `"html"` | Default export format |
| `reports.redact_sensitive_data` | `true` | Sanitize fields before saving scan history and automatic report data |


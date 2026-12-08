# Discovery and providers

Discovery checks local environment, hardware inventory, optional utilities and permissions. NACHT probes independent sources concurrently, assesses each capability and selects a source for the data it actually received. A display adapter can be identified while its temperature and power remain unavailable.

| Provider ID | Source |
|---|---|
| `os-host` | OS identity, version, kernel, architecture and hostname |
| `os-cpu`, `os-memory` | OS CPU and memory counters. Linux package power uses readable powercap files |
| `os-volumes` | Mounted volumes, capacity, physical backing where exposed and filesystem metadata |
| `os-graphics` | PCI display adapters via Windows display enumeration or Linux PCI sysfs |
| `nvidia-smi` | NVIDIA identity and per-device utilization, VRAM, temperature, fan, clocks and power |
| `os-temperature`, `os-fans` | Linux hwmon and native temperature fallback, or a configured Windows sensor file |
| `os-network` | Local interfaces and their configured addresses |
| `os-processes`, `os-access` | Process listing, current-process metadata probe and read-only access checks |
| `os-services` | Windows Service Control Manager or Linux systemd |

NVIDIA SMI and systemctl are used when present in standard installation locations. The adapters use fixed arguments, explicit paths, timeouts and bounded output. The Windows sensor file is optional. Its schema and freshness rules are in [Architecture](ARCHITECTURE.md).

```text
nacht capabilities
nacht capabilities inspect gpu.temperature --json
nacht capabilities rescan
nacht providers status
nacht providers inspect nvidia-smi
nacht providers prefer gpu.identification nvidia-smi
nacht providers reset gpu.identification
```

Preferences are saved for individual capabilities. NACHT validates that the provider declares the capability on the current platform. A valid preference can be saved before the source becomes available. A compatible source can take over when fallback is enabled. GPU identification can switch between native inventory and NVIDIA SMI. NVIDIA-specific measurements require telemetry for the actual device. Selection maintains the current provider among equally suitable sources. The preferred source resumes after it reports usable data.

Provider health includes the last probe, last successful collection, timeout count, consecutive failures and next scheduled attempt. Total failures use bounded backoff. A provider with working metrics continues collecting even when a sibling metric is unavailable. A rescan bypasses the normal cadence and backoff for compatible providers. CLI commands run in their own session. The TUI rescan updates the running dashboard session.

In Windows evidence scans, the additional sources use the same Registry with separate diagnostic capabilities. Each capability has a deliberately scoped source and budget. The provider ID, collection time, scope, missing reason and native code appear in the evidence where available. [Wave 03 provider inventory](architecture/nacht-0.3.0/implementation/IMPLEMENTATION_WAVE_03.md#provider-inventory)

The Windows `intelligence run` scope reuses those registrations and checks. It adds opt-in power and commit observations from PV19 and PV09 at the performance boundaries, process-instance handle counts, and stricter executable inspection through the existing Security Inspector. Missing source data stays visible. See the [Wave 04 evidence projection](architecture/nacht-0.3.0/implementation/EVIDENCE_MODEL_SPECIFICATION.md).

Capability states are `available`, `partial`, `unavailable`, `unsupported`, `permission_restricted`, `disabled` and `stale`. The process and service lists refresh on demand in the TUI. A cached assessment can become stale while that view is inactive. Operation permissions depend on the target and are revalidated before the user-approved operation.


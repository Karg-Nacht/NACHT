# NACHT 0.3.0 Wave 03

Wave 03 adds local, read-only Windows observations to `evidence-v1` and the existing Bubble Tea views. The Wave 02 source was built before edits and used for matched comparisons on the same host. The standard CLI check plans, JSON field shapes, configuration schema and seven scan profiles retain the Wave 02 contract. The Windows preview binary reports `0.3.0-wave03`.

## Research task status

| ID | Status | Implementation and verification | Open gate |
|---|---|---|---|
| R007 | IMPLEMENTED · PARTIAL | Native SCM configuration, trigger/delayed state, shared host and ServiceDll context. Standard-token enumeration and partial service rows verified. | Controlled WMI failure and native success, denied individual services and kernel driver configurations. |
| R008 | IMPLEMENTED · PARTIAL | Task metadata and bounded folder coverage extend the same COM collector. Event history uses the existing native Event Log adapter. Task registration fixture passed. | Operational log disabled and Security history restricted on the test host. Live execution/audit correlation remains unverified. |
| R009 | IMPLEMENTED · VERIFIED | Topology, processor groups, affinity, NUMA, cache, commit and RSMB. Standard-token sources returned data. Multi-group and malformed-buffer fixtures passed. | Physical multi-group host, high commit, and missing pagefile. |
| R010 | IMPLEMENTED · VERIFIED | DXGI LUID and dedicated/shared memory. English PDH engine data retain their sample interval. Two DXGI adapters and WDDM values observed. | Alternate locales, hardware churn and a controlled workload on both adapters. |
| R011 | IMPLEMENTED · PARTIAL | SetupAPI enumerates present and registered inventory, ConfigMgr status, service, installed package metadata and declared catalog context. Device IDs are pseudonymized across the same process capture. | Catalog trust for the native package graph, loaded driver state and physical unplug/stale-device validation. |
| R012 | IMPLEMENTED · VERIFIED | Native GUID/extents to disk numbers and present PnP interfaces. Windows returned NVMe Identify and health data and SATA descriptors. Multi-extent and unsigned 128-bit counter fixtures passed. | RAID and USB bridges, plus a live multi-extent volume. |
| R013 | IMPLEMENTED · PARTIAL | Native NTFS dirty flag and Storage Spaces topology via Storage CIM references. Standard-token raw NTFS reading was denied and the visible Storage Spaces scope had no concrete pools. | Populated and shared pools, ReFS, dirty NTFS and locked volume specimens. |
| R014 | IMPLEMENTED · LIVE HISTORY BLOCKED | Bounded local WUA pages, identity/revision chronology and separate servicing events. Windows service disabled persisted with HRESULT. | Successful live history and controlled failure/retry/success. No per-operation reboot flag is exposed by this history interface. |
| R015 | IMPLEMENTED · PARTIAL | WER/WHEA/display filters, repeated same-entity observations, record deduplication and restart context. Bounded query and deterministic grouping passed. | Actual WHEA/TDR specimens, channel rollover and direct PCI-to-PnP join beyond the event-reported PCI tuple. |
| R016 | IMPLEMENTED · VERIFIED | Native MSI by product/context and WinRT current-user MSIX. Windows returned both technologies. Fixture verifies product/scope matching without conflating managed and unmanaged contexts. | Managed deployment, alternate user-token permissions and advertised-product gaps. |
| R017 | IMPLEMENTED · PARTIAL | WSC aggregate/product provider, Defender WMI and separate firewall profiles. All three profiles returned data. | WSC is disabled and Defender class absent here. Active/passive Defender and third-party registration need another host. |
| R018 | IMPLEMENTED · PARTIAL | UEFI/Secure Boot, TBS TPM and read-only BitLocker volume queries. Standard token returned UEFI, Secure Boot disabled and TPM 2.0. | FVE timed out in NACHT and a separate standard-token query returned access denied. Legacy BIOS, vTPM and encrypted/suspended/converting/locked volumes remain unverified. |
| R019 | IMPLEMENTED · PARTIAL | Native system power and individual battery capacity/status IOCTLs. Desktop no-battery state verified, charging and unknown percentage tested with fixtures. | Laptop, multiple batteries, discharging and sleep/resume. |

## Provider inventory

All sources use the existing Registry for scheduling, deadlines, checkpoints, preference filtering, cache reuse, timeout health and cutoff. Cached diagnostic results are admitted from the preceding two-second collection interval. Software sources use the caller’s identity. Other permissions apply independently to the particular local object, channel, namespace or device handle.

| Registry provider | Capability suffix under `diagnostic.` | Source and access | Budget |
|---|---|---|---:|
| PV02 | scm | SCM visible service list + query-config rights per target, registry ServiceDll where permitted. Equivalent SCM configuration can fill the same service when WMI fails. | 1 s |
| PV03 | task_scheduler | Local scheduler COM and folder/task ACLs. | 2 s |
| PV05-tasks | task_history | Event Log Operational and Security channel ACLs plus retained audit window. | 3 s total |
| PV09 | memory_commit | GetPerformanceInfo process token. | 0.2 s |
| PV12 | cpu_topology | GetLogicalProcessorInformationEx, Windows x64. | 0.5 s |
| PV13 | smbios | GetSystemFirmwareTable RSMB with firmware availability. | 1 s |
| PV14 | dxgi | Local DXGI adapter enumeration. | 1 s |
| PV07 | wddm | English PDH GPU engine counter availability and sample pairs. | 1 s including 250 ms warm-up |
| PV10 | pnp | SetupAPI, Configuration Manager, device and driver properties. | 1.5 s |
| PV17 | storage_properties | Volume and disk handle ACLs, filesystem and controller support. | 6 s overall, 2 s per device or volume |
| PV25 | storage_spaces | Storage CIM namespace, concrete pools and associations. | 4 s overall |
| PV11 | wua_history | Local WUA history database and COM access. | 2 s |
| PV05-servicing | servicing_events | Local System/Setup channel ACLs, fixed servicing filters. | 3 s total |
| PV05-failures | failure_events | Local System/Application channel ACLs, fixed WER/WHEA/display/restart filters. | 3 s total |
| PV21-msi | msi | MSI machine and current-user managed/unmanaged contexts. | 2 s |
| PV21-msix | msix | Current-user WinRT package inventory through the optional inbox PowerShell host. | 2 s |
| PV23-wsc | wsc | Windows Security Center aggregate and registered products. | 1.5 s |
| PV23-defender | defender | Local Defender status class and namespace ACL. | 1.5 s |
| PV23-firewall | firewall | INetFwPolicy2 domain/private/public profiles. | 1.5 s |
| PV24 | platform_protection | Firmware type, boot-state registry and TBS device info. | 0.5 s |
| PV24-fve | bitlocker | FVE volume status methods and namespace ACL. | 2 s |
| PV19 | system_power | GetSystemPowerStatus. | 0.3 s |
| PV19-battery | battery_devices | Present battery IOCTL handles and device read ACL. | 1 s |

The inputs within these datasets stay distinct. Event timestamps never replace live state. Registry registration does not replace product status. GPU process-engine percentages retain their sampling scope. Storage metadata cannot satisfy a health measurement. For sources with no equivalent fallback, missing evidence remains visible.

## Scan inventory

| New check | Default evidence profiles |
|---|---|
| `hardware.graphics` | Full, Performance |
| `storage.device_health` | Full |
| `storage.spaces` | Full |
| `system.update_history` | Full |
| `system.failure_episodes` | Full |
| `security.protection` | Full, Security |
| `security.platform` | Full, Security |
| `system.power` | Full, Performance |

All eight checks also support explicit Custom selection in `evidence-v1`. Existing checks extended include `hardware.telemetry`, `hardware.devices`, `system.software`, `startup.services`, `startup.tasks` and `integrity.filesystem`. The latter uses PV17’s same volume collection in an extended scan and keeps its traditional result shape. Quick has four checks and gains only the bounded CPU topology, commit and firmware datasets.

## Matched coverage

The denominator for this comparison is the same `check_id / field_id / scope` tuple in both matched evidence manifests. Registered source fields and check execution are shown separately. Partial observations stay separate from fully observed slots. These counts describe the selected standard-token captures, including ACLs and host inventory at collection time.

| Profile and scope | Wave 02 observed | Wave 03 observed | Added in Wave 03 |
|---|---:|---:|---|
| Full common checks | 13 / 18 | 12 / 18 | 8 of 8 observed |
| Full common registered fields | 31 / 45 | 31 / 45 | 11 of 23 observed, 8 partial |
| Security common checks | 4 / 8 | 4 / 8 | 2 of 2 observed |
| Security common registered fields | 4 / 8 | 4 / 8 | 1 of 8 observed, 5 partial |

The Full scan added observations even where a legacy check continued to report restrictions. Host counts for individual sources and all profile replays are in the test matrix.

## Performance

Quick, Full and Security were measured cold and warm against the Wave 02 source. Legacy and evidence-v1 are independent paired series. Full and Security evidence includes the new selected checks and report sidecar bytes. [Timing, CPU and peak working set](PERFORMANCE_WAVE_03.md)

## Read-only and privacy audit

The new sources call local enumeration, metadata, history and status APIs. Native configuration queries request read access for the target. No new path sends data to the network, starts a task or executes collected action text, invokes bulk Installer consistency checks, starts an update search, repairs a filesystem or accesses any BitLocker protector. The MSIX helper runs fixed WinRT inventory code.

Versioned diagnostics keep allowlisted scalars and bounded identifiers. Serial-bearing device IDs are pseudonymized with a process-local key. NVMe and SMBIOS serial fields are excluded. Current-user MSI SIDs are transient API inputs, and the FVE collector retains only volume state. Report cleaning applies existing credential and account redaction to diagnostic labels. The default redacted legacy PnP payload now masks its raw device instance ID field.

## Compatibility and status

Windows/amd64 vet, ConPTY, all seven evidence profiles, history round-trip, the legacy profile golden files, and configuration migration passed. The full test suite passed at the subwave gates and later reproduced an intermittent Wave 02 Event Log process handle-count failure with both the current and legacy query control flow. Linux/amd64 cross-build and cross-vet passed and the distributed Linux 0.1.1 SHA-256 matched its Wave 02 reference. A compatible GCC runtime was unavailable for Windows race tests. The Linux runtime and elevated fixtures require other environments. [Test matrix](TEST_MATRIX.md)

## Files

Added implementation files in `internal/app`: `diagnostics_windows.go`, `diagnostics_windows_test.go`, `diagnostic_cpu_windows.go`, `diagnostic_graphics_windows.go`, `diagnostic_history_windows.go`, `diagnostic_pnp_windows.go`, `diagnostic_power_windows.go`, `diagnostic_security_windows.go`, `diagnostic_services_windows.go`, `diagnostic_software_windows.go`, `diagnostic_spaces_windows.go`, `diagnostic_storage_windows.go`, `diagnostic_tasks_windows.go`, `diagnostic_update_windows.go`, and `diagnostic_update_windows_test.go`. Added `internal/evidence/diagnostics.go`.

Updated source files:

- `internal/app/eventlog_windows.go`, `internal/app/inventory_windows.go`, `internal/app/scans_windows.go`, `internal/app/security_windows.go`, `internal/app/tasks_windows.go`, `internal/app/wave02_windows.go`
- `internal/cli/intelligence_windows.go`
- `internal/evidence/windows_intelligence.go`
- `internal/report/evidence.go`, `internal/report/report.go`, `internal/report/windows_intelligence.go`
- `internal/scan/evidence.go`, `internal/scan/scan.go`
- `internal/tui/detail.go`, `internal/tui/intelligence.go`, `internal/tui/intelligence_view.go`, `internal/tui/model.go`

Added this report and [System inventory](SYSTEM_INVENTORY_VALIDATION.md), [Hardware](HARDWARE_DIAGNOSTICS_VALIDATION.md), [Storage](STORAGE_VALIDATION.md), [System health](SYSTEM_HEALTH_VALIDATION.md), [Security posture](SECURITY_POSTURE_VALIDATION.md), [Software inventory](SOFTWARE_INVENTORY_VALIDATION.md) and [Performance](PERFORMANCE_WAVE_03.md) reports. Updated `TEST_MATRIX.md`, `KNOWN_LIMITATIONS.md`, the architectural backlog and decisions, `docs/PROVIDERS.md`, `docs/SYSTEM_INTELLIGENCE.md`, and `README.md`. The Windows preview executable is under `dist/0.3.0-wave03`. Its SHA-256 is `fdf50d974e2b4bf3268474c22a614d897eae5021e862e318801ccf60049aa605`. Working binaries and raw verification outputs are under `.tools`.

## Wave 04 prerequisites

Validate successful, denied and capped captures on a second Windows build with standard and authorized elevated tokens. Collect scrubbed fixture sets for enabled Task Scheduler history, a known BitLocker volume, a physical NVMe device, Storage Spaces and a multi-battery system. Establish known-device PnP/event association and separate false-positive gates before using R020–R025 analysis. Wave 03 retains source context and omissions needed for that work. [Known limitations](KNOWN_LIMITATIONS.md)

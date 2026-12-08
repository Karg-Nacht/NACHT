# System Intelligence

NACHT 0.4.0 provides local evidence analysis on Windows 11 x64. Monitoring and scans share the Autonomous Core’s capability registry, provider selection, deadlines, and metric samples.

| Profile | Coverage |
|---|---|
| `quick` | Windows identity, CPU, memory, GPUs and sensors, storage capacity, provider health |
| `full` | Quick Check plus environment and PATH, application registrations, devices and driver associations, event errors, process resources, network, startup, UAC, and volume dirty status |
| `security` | Running processes and executable metadata, startup entries, services, tasks, drivers, WMI bindings, local endpoints, and UAC policy |
| `performance` | CPU, memory and GPU samples, disk activity and queue counters, top processes and repeated high CPU usage |
| `network` | Adapter status, addresses, DNS, gateways, routes, counters, TCP connections, listeners, and UDP endpoints |
| `startup` | Run, RunOnce, both startup folders, services, drivers, scheduled tasks, and WMI permanent bindings |
| `custom` | Individual check IDs or categories selected by the operator |

Use `nacht scan checks` to list IDs, groups and deadlines. Preview the selected scope with `nacht scan custom --checks hardware,storage --plan`. In the TUI, toggle checks with Enter, press `r` to review the selected scope, and press Enter to run it. Security filters are `s` for severity, `c` for confidence, and `g` for category.

## Windows evidence CLI

Use `nacht scan checks --extended` to list the evidence-only checks alongside the legacy check IDs. Request versioned evidence with `nacht scan full --json --schema evidence-v1` or select a smaller scope with `nacht scan custom --checks storage.device_health,security.platform --json --schema evidence-v1`. Reopen a saved report with `nacht reports show SCAN_ID --json --schema evidence-v1`. The expanded sources appear under `windows_intelligence.diagnostics`.

| Evidence-only check | Profiles | Source scope |
|---|---|---|
| `hardware.graphics` | Full, Performance | Local DXGI adapter LUIDs and WDDM process-engine samples |
| `storage.device_health` | Full | Volume GUIDs, extents, disk descriptors, native NTFS dirty flags and supported NVMe data |
| `storage.spaces` | Full | Storage pools and virtual/physical relationships |
| `system.update_history` | Full | Local WUA history and historical servicing events |
| `system.failure_episodes` | Full | WER, WHEA, display recovery and restart evidence |
| `security.protection` | Full, Security | Security Center, Defender and per-profile firewall facts |
| `security.platform` | Full, Security | Secure Boot, TPM and volume protection |
| `system.power` | Full, Performance | System AC/DC state and battery device measurements |

The existing extended hardware, device, software, service and task checks also gain individual datasets. The extended Quick profile adds CPU, commit and memory device details within its existing hardware check. The standard CLI and JSON use the original check scopes.

In the TUI, open a result with Enter to see source, timestamp, collected rows and missing reasons. Hardware lists the latest recorded diagnostic sections. Storage associates the selected drive-letter mount with volume extents from a saved scan. Press `p` in Security to see the last recorded protection observations.

## Intelligence commands

| Command | Result |
|---|---|
| `nacht intelligence run --duration 5s` | Collect and evaluate one bounded Windows snapshot. |
| `nacht intelligence run --duration 5s --learn` | Analyze and update eligible local baseline and digest history. |
| `nacht intelligence list --json` | List stored intelligence scan IDs. |
| `nacht intelligence show [SCAN_ID] --json --details` | Read the latest or a selected report and its retained evidence graph. |
| `nacht intelligence export [SCAN_ID] --format html --details` | Export a report locally. Other formats are JSON, Markdown and text. |
| `nacht intelligence rules` | List the current behavioral rule versions. |
| `nacht intelligence reset-baseline` | Reset learned resource baselines. |

The default observation duration is the configured performance sampling duration. Use `--progress` to see checks on stderr. The Intelligence overview shows the latest analysis, result counts and baseline status. Use Up and Down to select a result, Enter to inspect its evidence and Esc to return. Press `r` to analyze, `l` to analyze and learn, `b` for baselines, `c` for evidence coverage, `s` for software reputation and `?` for help. Ctrl+C cancels active collection and completed observations remain available. Resetting baselines preserves scan and executable history.

Confidence expresses the strength of the collected evidence for a specific claim. A restart observation can carry candidate explanations or insufficient evidence. A behavioral finding reports a verified configuration and digest inconsistency. Intelligence results and their evidence graph have their own bounded retention under the same NACHT user state directory. See the [storage and privacy contract](architecture/nacht-0.3.0/implementation/INTELLIGENCE_ENGINE_ARCHITECTURE.md).

Software reputation shows package declarations for the inspected executable identity. MSIX uses declared application executables, and MSI uses registered executable component key paths where a product has a usable installation root and cache.

| Package state | Meaning |
|---|---|
| `MATCHED` | One installed package registration has a verified declaration for the file. |
| `UNMATCHED` | The examined package scope produced no declaration for the file. |
| `AMBIGUOUS` | Multiple package registrations have verified declarations for the file. |
| `UNAVAILABLE` | A file version, registration, permission or collection limit prevented a decision. |

A supported WHEA 17 event can identify the reporting PCI component if its identity, current boot and device arrival checks agree. The event keeps its original timestamp. Display-recovery records with a driver label alone have unresolved adapter attribution.

## Integrity and coverage

Select integrity tools individually with `--include integrity.component`, `--include integrity.deep`, or `--include integrity.sfc`. These run the built-in DISM CheckHealth, DISM ScanHealth, or SFC verify-only checks from the Windows system directory. The caller needs an elevated session. Windows may record servicing diagnostics when these tools run. [SFC options](https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/sfc)

Endpoint collection is passive. Executable verification uses embedded signatures and local Windows catalogs with network retrieval disabled. The signature result reflects local trust data and excludes online revocation checks. Executable inspection skips paths that are remote, redirected, or outside supported executable types. Protected processes, restricted tasks or services, unknown startup approval state, unsupported signature formats, and missing sensor data can reduce coverage. Inventory, file size, runtime, and report limits apply even with elevated access. [Windows trust data](https://learn.microsoft.com/en-us/windows/win32/api/wintrust/ns-wintrust-wintrust_data)

| Check status | Meaning |
|---|---|
| PASS | A check established a positive result |
| INFO | Evidence was collected |
| WARNING | Evidence warrants review |
| ERROR | A collector reported an error |
| UNAVAILABLE | Some or all data is inaccessible or unsupported |
| SKIPPED | Work stopped before the check completed |
| TIMEOUT | A collection deadline expired |

Security rules evaluate observed metadata. Unsigned files require additional evidence before the executable raises a finding. Review marks record the operator’s review date and findings remain visible. Comparison shows findings that were new, existing, updated, or no longer observed. When the relevant check had incomplete coverage, the comparison shows that coverage was unavailable.

## Local report storage

NACHT saves scan records under `%LOCALAPPDATA%/nacht/state/scans` and explicit exports under `%LOCALAPPDATA%/nacht/state/exports`. The scan cache rotates using the configured count and a byte budget. Exports remain available as separate files. The HTML export is self-contained.

By default, NACHT removes command arguments and account fields from persisted scan data, masks profile paths and credential-like values, and omits marked sensitive evidence. Environment inventory includes names and PATH entries. Review any report before sharing. Setting `reports.redact_sensitive_data = false` keeps more raw evidence in future records.

For machine-readable output, pass `--json`. Pass `--progress` to send scan events to stderr. Exit code 0 means the scan completed, 6 means some checks were partial or unavailable, 7 means no usable checks, and 130 means the scan was interrupted. A legacy Windows mutation returns code 5 and `READ_ONLY_MODE`.

## Windows Event Log and process ownership

Windows Wave 02 adds native event collection and process attribution to evidence-v1. The default scan JSON retains its existing check and report fields. The evidence schema supports a 15-minute quick window, a 24-hour standard window and a seven-day extended window. The opt-in Full scan uses the extended window. Quick keeps its existing check plan, so use an explicit include to read events during a Quick scan.

```powershell
nacht scan quick --include system.events --json --schema evidence-v1
nacht scan custom --checks system.events --event-window standard --json --schema evidence-v1
nacht scan custom --checks processes.resources,network.endpoints --json --schema evidence-v1
nacht reports show SCAN_ID --json --schema evidence-v1
```

System and Application are the primary channels. Security 4688 is optional and may be restricted by your current token. Check `windows_intelligence.event_log.channels` for completeness and the query limit. In `windows_intelligence.network.rows`, `legacy_row_index` points to the corresponding address and port in the original endpoint list. For process and network details in the TUI, open the relevant completed check from the scan results or Reports. [Wave 02 details](architecture/nacht-0.3.0/implementation/IMPLEMENTATION_WAVE_02.md)

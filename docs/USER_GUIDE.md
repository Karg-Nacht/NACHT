# NACHT 0.4.0 user guide

## Start on Windows 11 x64

Download the portable executable and compare its SHA-256 with the provided manifest. In PowerShell, run `Get-FileHash .\nacht-windows-amd64.exe -Algorithm SHA256`. Launch it from Explorer or run it in Windows Terminal. A standard Windows account can use the dashboard, collect ordinary diagnostics and save reports. An optional per-machine MSI installs `nacht.exe` under Program Files and adds its directory to PATH. It requires administrator approval. Open a new terminal afterward. Uninstall it through **Settings → Apps → Installed apps → NACHT**. Uninstall leaves the per-user configuration and reports in place.

Examples use the installed `nacht` command. For portable use, substitute `.\nacht-windows-amd64.exe`.

## Read the dashboard

Left and Right switch modules. Up and Down select rows, Enter opens details, Esc returns, and `?` lists the active shortcuts. In Overview, Tab switches panels. F5 runs Quick Check and F6 runs Full Audit. Hardware lists CPU, memory, GPUs and physical disks. Select a device for its sources, available readings and history. Press `r` to refresh it. Square glyphs mark measured history. Gaps indicate missing samples or a source change.

`N/A` means a reading was unavailable. Check the provider and reason, including unsupported, provider unavailable, access denied or stale. A supported zero reading can represent real inactivity. The busiest WDDM engine is a sampled Windows metric. NVML utilization is the NVIDIA device's measurement. GPU fan percentages from NVML describe the intended fan speed.

## Run scans

| Profile | Scope |
|---|---|
| `quick` | Host, resource counters, storage capacity and provider health |
| `full` | Broad system, inventory, process, startup, network, storage and event diagnostics |
| `security` | Local executable metadata, signatures and persistence surfaces |
| `performance` | Bounded CPU, memory, GPU, disk and process samples |
| `network` | Passive adapter, route and endpoint inventory |
| `startup` | Registered startup entries, services, tasks and other persistence surfaces |
| `custom` | The checks or groups you select |

```powershell
nacht scan checks --extended
nacht scan quick --json
nacht scan full --json --schema evidence-v1
nacht scan performance --duration 5s
nacht scan custom --checks hardware.telemetry,hardware.graphics,storage.device_health --plan
nacht scan custom --checks hardware.telemetry,hardware.graphics,storage.device_health --json --schema evidence-v1
nacht capabilities inspect gpu.temperature
nacht providers status
```

Open **Diagnostics** to select a profile interactively. Ctrl+C cancels a running scan and retains completed evidence where available. Exit code 0 means the scan completed, 6 means partial output, 7 means no usable checks, and 130 means interrupted. Permission-limited areas may include protected processes, logs, volume data and platform-security details. Built-in integrity verification is opt-in and requires an administrator.

## Interpret Intelligence

Open **Intelligence** and press `r` to analyze, or `l` to analyze and learn. Use `b` for baseline status, `c` for evidence coverage, and `s` for software reputation. A baseline needs multiple eligible windows to warm up. Missing or unstable samples can postpone learning. An observation records context. A warning identifies evidence that merits review. A finding cites the inputs that satisfied a rule. An abstention explains why the available evidence cannot establish the claim. Root-cause candidates are hypotheses with supporting evidence, alternatives and limitations. Local signature and package evidence describe the inspected file and machine trust state.

```powershell
nacht intelligence run --duration 5s
nacht intelligence show --json --details
nacht intelligence export --format markdown
```

## History and reports

```powershell
nacht reports list
nacht reports show SCAN_ID --json --schema evidence-v1
nacht reports export SCAN_ID --format html
```

The supported formats are HTML, JSON, Markdown and TXT. Text and HTML reports show stored evidence coverage when available. Export the versioned JSON with `nacht reports show SCAN_ID --json --schema evidence-v1` and redirect stdout to a file. Standard JSON exports retain the original schema. Configuration is created per user on first use. Reports and related state are under `%LOCALAPPDATA%\nacht\state`. Use `nacht doctor --details` to see active paths and warnings. Default redaction masks known sensitive patterns. Review exports before sharing because device names, network details and other environmental context can remain visible.

## Compatibility

Windows supplies the native CPU, graphics and storage sources. NVIDIA NVML requires a compatible installed NVIDIA driver. AMD and Intel adapters use Windows fallback sources where available. NVMe and ATA/SATA health fields depend on the disk, storage stack and permissions. Linux uses the archived 0.1.1 distribution.

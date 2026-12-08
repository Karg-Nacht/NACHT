# NACHT

NACHT is an upstream system monitoring and diagnostics project maintained by Karg Nacht and contributors. NACHT 0.4.0 is a local, read-only system inspection tool for Windows 11 x64. The terminal dashboard and CLI share the same collectors. Each diagnostic can show its source, when it was collected, and where evidence was unavailable, so you can trace a finding back to its observations. NACHT uses no cloud services or mandatory vendor software. Linux remains on NACHT 0.1.1.

## Run

On Windows, double-click `nacht-windows-amd64.exe` to open the dashboard, or run `./nacht-windows-amd64.exe` from PowerShell. On Linux, run `chmod +x nacht-linux-amd64` once, then `./nacht-linux-amd64`. Installed packages provide the `nacht` command.

Download the Windows x64 executable or MSI, the license bundle, and the checksum manifest from GitHub Releases. [Release downloads](https://github.com/Karg-Nacht/NACHT/releases) Run the portable executable as a standard user. The optional per-machine MSI requires an administrator and adds `nacht` to PATH for new terminals. [User guide](docs/USER_GUIDE.md) · [Release notes](docs/RELEASE_NOTES_0.4.0.md) · [Release audit](docs/RELEASE_AUDIT_0.4.0.md)

```text
nacht
nacht status --json
nacht processes --sort memory --search editor
nacht process inspect 1234
nacht storage --sort usage
nacht doctor --details
nacht capabilities
nacht providers status
nacht system --json
nacht services
nacht service status SERVICE_NAME
nacht version
```

In the dashboard, use Left and Right to switch modules, Up and Down to move, Enter to inspect, and `?` for shortcuts. In Overview, Tab changes panel focus. F5 runs Quick Check, F6 runs Full System Audit, F7 opens Security, and F8 opens Providers. In Diagnostics, select a profile and press Enter. Press Ctrl+C to cancel the scan and keep available results. Use `/` to search processes or security findings. Reports supports Enter to open, `e` to export, `f` to select the format, and `v` to compare two scans.

## Hardware

Open Hardware with the Left or Right keys. Use Up and Down to select a CPU, GPU or physical disk, Enter for readings and evidence, and `r` to refresh. CPU and supported GPU histories use the square chart renderer. Individual fields show their provider and missing sensor information. Use the Intelligence tab's `l` action or `nacht intelligence run --learn` to save eligible adaptive samples.

The following command collects the hardware checks from the terminal.

```text
nacht scan custom --checks hardware.telemetry,hardware.graphics,storage.device_health --json --schema evidence-v1
```

| Hardware | Source and limits |
|---|---|
| CPU | Windows topology, utilization and reported clocks. Package temperature depends on attribution. Package power and reliable throttling state are unavailable. |
| NVIDIA | DXGI/WDDM and optional driver NVML. Available fields depend on the adapter and driver. One RTX 5050 was qualified locally. |
| AMD and Intel | Windows DXGI/WDDM fallback. ADLX and IGCL are outside the 0.4.0 implementation, and live AMD/Intel coverage is unverified. |
| Storage | NVMe Identify and SMART where the driver exposes them. ATA/SATA exposes the failure-prediction flag where supported. RAID, USB bridges and virtual disks can omit health fields. |

[Hardware qualification](docs/HARDWARE_QUALIFICATION_0.4.0.md) · [Known limitations](docs/KNOWN_LIMITATIONS.md)

## Scans and reports

```text
nacht scan quick --json
nacht scan full --details
nacht scan checks --extended
nacht scan full --json --schema evidence-v1
nacht scan security
nacht scan performance --duration 30s
nacht scan network
nacht scan startup
nacht scan custom --checks hardware,storage --plan
nacht scan custom --checks hardware,storage
nacht security findings --severity high
nacht reports list
nacht reports show SCAN_ID --json --schema evidence-v1
nacht reports export SCAN_ID --format html
nacht reports compare SCAN_ID_A SCAN_ID_B
```

Scan evidence, results and recommendations are available in JSON, Markdown, TXT, and self-contained HTML. Security findings include the rule, severity, confidence, and supporting evidence. Review marks are stored in NACHT’s local state. Findings are based on local metadata and deterministic rules.

Legacy Windows process and service mutation commands return `READ_ONLY_MODE` with exit code 5. Scan exit code 6 means the output contains partial results, 7 means the scan produced no usable checks, and 130 means it was interrupted. Read [System Intelligence](docs/SYSTEM_INTELLIGENCE.md) for coverage, check status meanings, and report privacy.

The evidence schema adds Windows diagnostic datasets with source, time, coverage and missing reasons. The TUI collects the same datasets through the existing profiles. Press `p` in Security to open recorded posture. See [Wave 03 validation](docs/architecture/nacht-0.3.0/implementation/IMPLEMENTATION_WAVE_03.md).

## System Intelligence

```powershell
nacht intelligence run --duration 5s
nacht intelligence run --duration 5s --learn
nacht intelligence show --json --details
nacht intelligence export --format markdown --details
```

Open **Intelligence** in the terminal for the latest health and evidence review. Press `r` to analyze, `l` to analyze and learn, Enter for result details, `b` for baselines, `c` for coverage and `s` for software reputation. Learning is local and opt-in. An observation records context, a warning identifies a condition that merits review, and a finding cites the evidence that satisfied a rule. The engine can abstain when data is missing or contradictory. Unsigned or unknown software alone does not establish a finding of malicious behavior.

[Commands and report interpretation](docs/SYSTEM_INTELLIGENCE.md) · [Wave 04 implementation](docs/architecture/nacht-0.3.0/implementation/IMPLEMENTATION_WAVE_04.md)

## Configuration and logs

NACHT creates its default configuration and user storage on first use. Use `--config PATH` to load an existing file. The [configuration guide](docs/CONFIGURATION.md) lists the Windows and Linux paths, defaults and migration behavior. Refresh defaults to one second. NACHT selects Unicode or ASCII for the interface according to the terminal. Set `[general] use_unicode = false` to force ASCII interface line art. Activity graphs default to Unicode squares independently of that setting and terminal detection. Set `glyph_mode = "ascii"` under `[interface.graphs]` only when your terminal requires ASCII graph glyphs. Under `[interface]`, set `history_window_seconds` to change the activity chart window (60 seconds by default, range 1–600).

The dashboard adapts to terminal rows and columns. Under `[interface]`, set `layout` to `auto`, `compact`, `standard`, or `expanded`, and `density` to `comfortable` or `compact`. NACHT uses the largest mode that fits within a requested layout and preserves the legacy `compact_mode` option.

NACHT selects providers per capability. Use `nacht capabilities inspect gpu.temperature` to see the source or the reason a reading is unavailable. Use `nacht providers prefer CAPABILITY PROVIDER` or `nacht providers reset CAPABILITY` to set or clear a preference. Missing readings appear as `N/A` in text and as `null` with a status in JSON.

Use `--verbose` for structured collector logs on stderr. Scan history and report exports are stored in the NACHT user state directory.

## Privacy and permissions

Windows inspections run locally and work under a standard account wherever
Windows exposes the requested evidence. Protected process and system details
can be partial. Explicit integrity checks such as SFC verification and DISM
health checks require elevation. The optional installer also requires
administrator approval. NACHT does not upload telemetry, remediate findings, or
make security policy changes. It provides scoped observations and is intended
to complement Microsoft Defender or another antivirus.

Configuration, diagnostic history, and reports are written to local per-user
storage. Review reports before sharing because they can contain process names,
file paths, device information, and network addresses.
[Configuration](docs/CONFIGURATION.md) · [System Intelligence](docs/SYSTEM_INTELLIGENCE.md)

## Screenshots

Genuine screenshots are pending. Useful captures are Overview at 120×40,
Hardware with an available device and a missing sensor, Intelligence with
its evidence panel open, and Diagnostics showing a completed check. Sanitize
host details and report contents before sharing captures.

## License

Copyright (C) 2026 Karg Nacht and respective contributors. NACHT's original
first-party code is distributed under GPL-3.0-only.
[License](LICENSE) · [Copyright](COPYRIGHT) · [Third-party notices](THIRD_PARTY_NOTICES.md) · [Project name and visual identity](TRADEMARKS.md)

## Project documentation

- [Build, packaging and uninstall](docs/BUILD.md)
- [Architecture and control guarantees](docs/ARCHITECTURE.md)
- [User configuration](docs/CONFIGURATION.md)
- [Providers and capabilities](docs/PROVIDERS.md)
- [Autonomous Core baseline audit](docs/AUTONOMOUS_CORE_AUDIT.md)
- [0.2.0 implementation audit](docs/NACHT_020_IMPLEMENTATION_AUDIT.md)
- [System Intelligence](docs/SYSTEM_INTELLIGENCE.md)
- [Development and testing](docs/DEVELOPMENT.md)
- [Technical specification](docs/TECHNICAL_SPEC.md)
- [Changelog](CHANGELOG.md)

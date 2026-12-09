# NACHT 0.4.0 — System Intelligence

**Windows 11 x64**

NACHT combines a live terminal dashboard, seven read-only diagnostic profiles,
hardware evidence, and local Intelligence reports. Autonomous Core discovers
providers and selects fallbacks. The CLI and dashboard share the same collectors.

- **Diagnostics and evidence** cover Windows inventory, Event Log, process and
  network identity, startup, security posture, and hardware health. Reports keep
  the original JSON contract and the optional `evidence-v1` schema. Export to
  HTML, JSON, Markdown, or TXT.
- **Intelligence** presents supporting observations, evidence gaps, local software
  reputation, and competing root-cause explanations. Baseline learning is opt-in.
- **Hardware** includes CPU topology, NVIDIA DXGI/WDDM and NVML readings, NVMe
  Identify and health, and the SATA driver's failure-prediction flag. One RTX
  5050, one NVMe drive, and two SATA drives were verified on Windows 11. AMD and
  Intel rely on Windows fallbacks. Physical AMD, Intel, and multi-GPU coverage
  remains unverified.
- **Changes since RC1** include full authorization-header redaction, visible
  evidence-save errors, partial-source reporting, and independently displayed
  core and thread counts. Report readers can still open existing scan history.
- **Windows Installer** preserves the type of the machine PATH registry value
  during installation, removal and rollback. Upgrade testing used the public RC1.
- **Build security** updates the Go runtime and the vendored Windows API and
  text libraries. Go vulnerability scans passed against the source and x64 executable.

Use `nacht-windows-amd64.exe` under a standard account. The unsigned
`nacht-0.4.0-windows-amd64.msi` installs per machine and requires administrator
approval. New terminals can run `nacht version` to confirm 0.4.0. The installer
supports upgrade from the published RC1. Uninstall retains per-user reports
and configuration. Terminal resize and keyboard navigation were exercised with
ConPTY. Visual inspection of maximized and full-screen Windows Terminal remains open.
Linux 0.1.1 is a separate historical distribution.
[Known limitations](KNOWN_LIMITATIONS.md) · [MSI validation](MSI_VALIDATION_0.4.0.md)

Compare the downloads with `SHA256SUMS.txt` from the same GitHub release.
The tag's source archive includes the vendored dependencies and build recipe.
NACHT first-party code is GPL-3.0-only. Keep `NACHT-LICENSES.txt` with the
portable executable when redistributing it.
[License](../LICENSE) · [Third-party notices](../THIRD_PARTY_NOTICES.md)

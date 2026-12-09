# Changelog

## 0.4.0

- Fixed incomplete Windows diagnostic sources being reported as a successful collection. Reports keep usable rows, warnings and per-source reasons. A missing host sample and a future-dated resource sample no longer produce misleading results.
- Report history now surfaces evidence write failures and cleans up sidecars when a legacy scan rotates older records. Text summaries keep untrusted metadata inside its own table cell. Default redaction masks full authorization headers.
- Hardware details retain a known logical CPU count when the physical count is unavailable. Canceled scans show any accompanying persistence error.
- Updated the Windows build to Go 1.26.12, `x/sys` v0.44.0 and `x/text` v0.41.0. The portable and MSI distributions include the updated license notices.
- Fixed Windows Installer changing the registry type of machine PATH. The release workflow checks install, upgrade from RC1, downgrade rejection, removal and retained user data on disposable Windows.

## 0.4.0-rc.1

- Stabilized Windows NVIDIA sensor calls and matched vendor readings to fresh Windows adapter identities regardless of collector order.
- Showed unsupported and stale GPU fields explicitly, and showed unavailable CPU topology without placeholder counts.
- Added a Windows x64 portable build and MSI with consistent 0.4.0 version reporting.
- Preserved the seven profiles, local reporting formats, evidence-v1, and the Linux 0.1.1 distribution.

## 0.3.0 previews

- Added bounded native Windows evidence collection, event and process identity, and typed missing reasons.
- Added optional adaptive baselines, local software provenance, root-cause candidates and evidence-gated defensive rules.
- Added the hardware dashboard, NVIDIA NVML sensors, Windows GPU and CPU observations, and NVMe and ATA/SATA health evidence.
- See the [implementation reports](docs/architecture/nacht-0.3.0/implementation) for Wave 01 through Wave 05.

## 0.2.0

- Made Windows operation read-only and added a dedicated policy error for legacy process and service commands.
- Added seven profiles with bounded collection, cancellation, progress, and structured partial results.
- Added passive network inspection, startup inventory, Windows event and device inventory, and opt-in integrity verification.
- Added local executable metadata, embedded and catalog Authenticode verification, bounded hashing, and deterministic security findings.
- Added local history, review marks, scan comparisons, and HTML, JSON, Markdown, and TXT exports.
- Extended the existing Bubble Tea dashboard with scan, security, network, startup, hardware, provider, report and settings views.
- Added schema version 2 migration on Windows. The Linux release remains 0.1.1.

## 0.1.1

- Added user-level first-run configuration, state and logs. Existing settings migrate with a backup.
- Added capability discovery, per-capability provider preferences, fallback, health reporting and bounded collection.
- Added native GPU inventory and local network interface discovery. GPU telemetry remains field-specific.
- Added `capabilities`, `providers`, `system`, `doctor --details` and `doctor --refresh`.
- Added capability inspection inside Diagnostics and sustained CPU and memory findings.
- Bounded optional utility output and rotated local diagnostics and operation audit logs.

## 0.1.0

- Added the live system dashboard, CPU activity history and capability-aware hardware readings.
- Added process search, sorting, inspection and confirmed termination.
- Added mounted-volume monitoring, threshold-based disk warnings and read-only diagnostics.
- Added Windows SCM and Linux systemd service management through a shared confirmation and local audit layer.
- Added Cobra commands, structured JSON output, TOML settings and platform packaging recipes.

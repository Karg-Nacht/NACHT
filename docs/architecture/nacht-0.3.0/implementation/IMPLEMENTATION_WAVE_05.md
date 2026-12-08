# NACHT 0.3.0 Wave 05 implementation report

## Executive summary

The Windows x64 Wave 05 preview extends the existing Autonomous Core with native and optional NVIDIA GPU sensors, NVMe and SATA health, firmware and DIMM details, and a live Hardware dashboard. Native hardware results were verified on one Windows 11 machine. Wave 05 remains PARTIAL. The AMD ADLX and Intel IGCL integrations and cross-device live qualification remain open.

## Stage gates

| Stage | Status | Result |
|---|---|---|
| 05A Audit | IMPLEMENTED | Current coverage, R025 prerequisites and the integration plan documented before source changes. |
| 05B Native hardware | IMPLEMENTED · VERIFIED · PARTIAL | CPU clock sizing, DXGI scopes and WDDM driver telemetry exercised locally. Other Windows builds and multiple CPU groups remain open. |
| 05C Vendor GPU | IMPLEMENTED · VERIFIED · PARTIAL | NVIDIA NVML and CUDA identity mapping on RTX 5050. AMD/Intel WDDM support is fixture-tested. Direct ADLX/IGCL still need implementation and live qualification. |
| 05D Storage and device health | IMPLEMENTED · VERIFIED · PARTIAL | Existing NVMe collectors extended, Windows SMART prediction for ATA/SATA, SMBIOS BIOS date and advertised empty DIMM slots. Other transports and firmware remain open. |
| 05E Sensor intelligence | IMPLEMENTED · TESTED · PARTIAL | Typed sensor projection, source disagreement, conservative health checks, bounded GPU/CPU baselines and exact NVMe media-count comparison. Retained storage temperature lacks a per-drive workload model. |
| 05F Dashboard and validation | IMPLEMENTED · TESTED · PARTIAL | Per-device details, square charts, all five sizes and ConPTY. Desktop Windows Terminal full-screen and Windows race checking remain open. |

## Hardware provider architecture

The Windows source adapters share the existing Registry, in-flight work, permissions, deadlines and partial checkpoints. The Scan Engine owns hardware checks and profile scheduling. The Hardware view reads the same providers. The additive evidence-v1 fields include source, scope, timestamp, collection duration, scalar values and missing reasons. [Architecture](HARDWARE_INTELLIGENCE_ARCHITECTURE.md) · [Provider coverage](HARDWARE_PROVIDER_MATRIX.md)

## CPU telemetry

Existing load and topology remain available. The PowrProf buffer uses the active count across processor groups and reported clock values can enter the opt-in baseline. Specifically attributed optional CPU temperature can enter the same model. Package Watts, effective frequency and direct thermal throttle state are unavailable in the generic path. [CPU specification](CPU_TELEMETRY_SPECIFICATION.md)

## NVIDIA telemetry

The local RTX 5050 returned native WDDM and NVML readings. System32-only initialization and exact UUID plus LUID mapping were verified. The dashboard renders separate readings from overlapping sources and uses the existing NVIDIA utility for remaining fields when available. [GPU specification](GPU_TELEMETRY_SPECIFICATION.md)

## AMD telemetry

A supported WDDM driver can supply native AMD adapter readings. The multi-adapter fixtures exercise AMD identity and missing measurements. No live AMD graphics adapter or compatible ADLX deployment was available for acceptance. [GPU specification](GPU_TELEMETRY_SPECIFICATION.md)

## Intel telemetry

A supported WDDM driver can supply native Intel adapter readings. The fixtures include an Intel adapter alongside NVIDIA and AMD. Intel IGCL binding and live integrated/discrete testing remain open. [GPU specification](GPU_TELEMETRY_SPECIFICATION.md)

## Storage health and diagnostics

The live sample covered one NVMe drive and two SATA drives. NVMe returned warning bits `0x00`, reported thresholds and exact counters. Both SATA drives returned an inactive SMART prediction. The scan attaches evidence for warning bits, spare, thermal limits or active failure prediction. Increasing media errors require exact identity and a previous comparable opt-in report. [Storage specification](STORAGE_HEALTH_SPECIFICATION.md)

## Motherboard, DIMMs, devices and events

Existing SMBIOS and PnP inventory remains in the Hardware view and extended reports. BIOS date and advertised empty slots are included. Present device problem codes, WHEA and display recovery are observations. Existing event attribution requires verified device and time relationships. No qualifying hardware event incident was replayed on the host. [Validation](HARDWARE_VALIDATION.md)

## Sensor history and adaptive baselines

The view uses bounded session graphs. Opt-in learning uses the existing versioned, atomic Intelligence store with per-series, byte and age limits. CPU and matched GPU samples use verified regimes and workload scope. A bounded comparison of retained learned reports handles exact NVMe media error changes. [Sensor and history specification](SENSOR_MODEL_SPECIFICATION.md)

## Hardware dashboard

The existing Hardware module shows a coverage and health summary, CPU, physical memory, GPU cards, physical drive cards, firmware and device/event rows. Up and Down select a row. Enter opens readable detail. Missing values retain their reason and sparse graph data preserve gaps.

## Performance comparison

Quick evidence fresh p95 measured 200.74 ms against 200.43 ms in Wave 04.1. Fresh legacy Quick p95 rose from 196.28 ms to 200.57 ms. The isolated physical-health scan grew from a 30.77 ms to 118.29 ms wall median after adding SATA prediction. GPU-enabled paths used 38–46 MiB more peak working set. [Measurements and method](HARDWARE_PERFORMANCE.md)

## Full test matrix

Windows tests, vet, ConPTY, cancellation, all seven profiles, evidence-v1 reload, legacy JSON, TOML migration, Intelligence export/round-trip and reset passed. Linux cross-build and cross-vet passed. Windows race checking requires a compatible external C toolchain and remains blocked in this environment. [Test results and limits](HARDWARE_VALIDATION.md)

## Changed files

- Windows hardware collection in `internal/app/diagnostic_cpu_windows.go`, `diagnostic_graphics_windows.go`, `diagnostic_gpu_perf_windows.go`, `diagnostic_nvml_windows.go`, `diagnostic_storage_windows.go`, `diagnostics_windows.go`, `hardware_windows.go`, `analysis_windows.go`, `scans_windows.go`, and `internal/telemetry/native_windows.go`.
- Evidence and learning in `internal/evidence/{diagnostics,hardware}.go` and `internal/intelligence/{baseline,engine,history,normalize}.go`.
- Existing dashboard and graph framework in `internal/tui/{detail,graph,hardware,intelligence,intelligence_view,model,view}.go`. The platform dispatch includes a Linux no-op. The existing Linux 0.1.1 release files were preserved.
- Hardware fixtures in `internal/app/hardware_windows_test.go`, `internal/evidence/hardware_test.go`, `internal/intelligence/hardware_test.go`, `internal/tui/hardware_windows_test.go` and `cmd/nacht/wave01_conpty_windows_test.go`.
- Preview version in `cmd/nacht/version_windows.go`. Documentation includes this implementation set, the user guide, master architecture and handoffs, and living research matrices.

## Known limitations

Open coverage includes AMD/Intel vendor interfaces, CPU package power and thermal indicators, linked GPU nodes, hot-unplug and multi-host verification. Build and comparison measurements are available locally. [Known limitations](KNOWN_LIMITATIONS.md)

## Windows x64 build

[Executable](../../../../dist/0.3.0-wave05/nacht-windows-amd64.exe) · [SHA-256](../../../../dist/0.3.0-wave05/SHA256SUMS.txt)

## Next stage

Validate a second Windows 11 host with AMD and Intel GPUs. Establish a controlled loader, documented ABI and exact adapter identity for each direct vendor provider before enabling it. Extend the hardware fixture matrix to hybrid systems, device removal, inaccessible storage and a qualifying event incident. Profile the graphics path's extra working set before expanding background sensor collection.

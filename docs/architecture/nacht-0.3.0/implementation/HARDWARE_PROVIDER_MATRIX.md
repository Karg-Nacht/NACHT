# Wave 05A hardware provider audit

The Wave 04.1 source, Wave 03–04.1 reports, research database and R025 were used to identify existing coverage. Prior reports describe a single Windows host. Source inspection does not establish support across devices or driver versions.

| Metric or evidence | Existing Wave 04.1 source | Wave 05 candidate | Audit |
|---|---|---|---|
| CPU load and per-logical CPU | gopsutil time deltas, native CPU snapshot | Reuse existing samples | IMPLEMENTED in baseline |
| CPU model and topology | gopsutil inventory, PV12 GetLogicalProcessorInformationEx | Reuse topology and report limits | IMPLEMENTED in baseline |
| CPU current and max frequency | PowrProf ProcessorInformation | Correct buffer sizing across processor groups and expose source semantics | PARTIAL in baseline |
| CPU effective frequency | No measured value | Future validated PMU or supported Windows counters | UNVERIFIED |
| CPU temperature | Recognized input from existing optional sensor export | Reuse only specifically attributed sensors | PARTIAL in baseline |
| CPU power and throttling | No Windows package power measurement | No general inbox package sensor | BLOCKED for generic collection |
| GPU identity and capacity | PV14 DXGI LUID and PCI IDs, PV10 PnP, legacy Windows display inventory | Share PV14 with Hardware, add PCI subsystem and revision | IMPLEMENTED in baseline |
| GPU utilization | PV07 WDDM process-engine intervals, optional NVIDIA CSV device busy time | Keep the two scopes distinct | PARTIAL in baseline |
| GPU temperature, power, clocks, fan | Optional NVIDIA CSV, fan in percent | NVML queries and exact vendor UUID; ADLX and IGCL compatibility review | PARTIAL in baseline |
| GPU shared/dedicated memory | DXGI adapter capacities and NVIDIA CSV framebuffer usage | Native scoped WDDM usage, process-scoped DXGI budgets | PARTIAL in baseline |
| GPU power limit and P-state | No current field | Documented optional NVIDIA read queries | UNVERIFIED |
| NVMe health | PV17 Windows protocol properties and Identify | Add missing standard health fields and evaluate explicit conditions | PARTIAL in baseline |
| SATA SMART | PV17 SATA descriptor only | Windows storage-class prediction bit | UNVERIFIED |
| Board, BIOS and DIMMs | PV13 RSMB types 0, 2 and 17 | BIOS date and empty slot facts | PARTIAL in baseline |
| Device status and driver metadata | PV10 SetupAPI / ConfigMgr | Reuse present-device states and private identities | IMPLEMENTED in baseline |
| Hardware events | PV05-failures bounded WHEA/TDR, existing intelligence attribution | Reuse exact relations and leave unknown otherwise | PARTIAL in baseline |
| Hardware history | Existing TUI graph ring and opt-in Wave 04 adaptive baselines | Feed fresh, comparable sensor scopes into existing contracts | PARTIAL in baseline |

Key implementation points are `internal/app/providers.go`, `internal/core/registry.go`, `internal/app/diagnostics_windows.go`, `internal/app/diagnostic_{cpu,graphics,pnp,storage,history}_windows.go`, `internal/telemetry/native_windows.go`, `internal/intelligence/baseline.go`, and the Hardware tab in `internal/tui/intelligence_view.go`. R025 resides in [the research backlog](../../../../research/03_IMPLEMENTATION_BACKLOG.md#nacht-r-025). [Research provider families](../../../../research/05_PROVIDER_MATRIX.md) · [Wave 03 implementation](IMPLEMENTATION_WAVE_03.md) · [Wave 04 implementation](IMPLEMENTATION_WAVE_04.md) · [Wave 04.1 refinement](WAVE_04_1_REFINEMENT.md)


## Wave 05 outcomes

| View | Preferred provider | Availability and collection | Status |
|---|---|---|---|
| CPU load/clock | Native CPU via existing Registry | CPU snapshot cadence and typed source issues | VERIFIED |
| CPU temperatures/power | Existing recognized opt-in input for CPU temperature | Attribution required per sensor. Package power, effective MHz and throttle flags unavailable. | PARTIAL |
| GPU inventory/budget/temperature/clock/fan | PV14 DXGI and WDDM performance queries | 1 s source budget. Host-specific D3DKMT fields, automatic discovery and optional NVML fill. | VERIFIED on RTX 5050, PARTIAL across vendors |
| GPU engines/dedicated/shared usage | PV07 PDH | 1 s budget including interval warm-up. Node 0 memory and separately identified engines. | VERIFIED |
| GPU Watts/limit/P-state | PV15-nvml, existing NVIDIA CSV for applicable fields | 1.5 s registry budget, System32 runtime, current token. Runtime version and original failure reason retained. | VERIFIED on RTX 5050, PARTIAL across vendors |
| Disk health | PV17 Windows protocol properties and SMART prediction | 6 s provider budget, 2 s per disk or volume. Access controlled by each IOCTL. | VERIFIED for local NVMe and two SATA drives |
| Board, BIOS and DIMMs | PV13 firmware table | 1 s budget, firmware-reported inventory. Empty slots are included when advertised. | VERIFIED |
| Device status and driver metadata | PV10 SetupAPI and ConfigMgr | 1.5 s budget, current token and inventory cap. | VERIFIED in the existing capture scope |
| WHEA and TDR | PV05-failures | 3 s budget and seven-day event window. Verified identities are required for attribution. | PARTIAL |

The focused dashboard requests graphics at four seconds and inventory at 45 seconds. The Registry's existing two-second diagnostic retry/cache interval and provider timeouts still govern attempts. See [CPU coverage](CPU_TELEMETRY_SPECIFICATION.md) and [GPU coverage](GPU_TELEMETRY_SPECIFICATION.md).

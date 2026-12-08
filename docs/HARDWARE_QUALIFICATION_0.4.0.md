# NACHT 0.4.0 hardware qualification

Test host on 7 December 2026 was Windows 11 Pro x64 build 26200 with a standard, medium-integrity token, an AMD Ryzen 5 7500F, one NVIDIA GeForce RTX 5050 on driver 32.0.16.1062, one NVMe drive and two SATA drives. The custom hardware scan ran through Autonomous Core and saved an evidence-v1 record. The scan was partial because some optional sources were unavailable.

| Area | Status | Evidence |
|---|---|---|
| NVIDIA identity | VERIFIED locally | PV14 returned the RTX 5050 and the Microsoft software adapter. The NVML GPU's CUDA-derived LUID matched the RTX 5050 DXGI adapter. The software adapter was excluded from the hardware display. |
| NVIDIA device sensors | VERIFIED locally | One saved snapshot recorded 2% device busy, 49 °C, 1,465,802,752 B used of 8,546,942,976 B, 1,995 MHz graphics clock, 10,001 MHz memory clock, 46.603 W and 0% intended fan speed. All 19 emitted NVML fields were available in the probe. |
| WDDM | VERIFIED locally | DXGI adapter identity, D3DKMT temperature on the NVIDIA device, and a complete PV07 sample with 407 engine/memory rows. Engine utilization, adapter memory and process budgets carry different scopes. |
| NVIDIA failure and identity changes | TESTED in fixtures | Provider reason mapping, runtime-missing and unsupported error semantics, unlinked vendor devices, stale vendor data and out-of-order results. Multiple physical adapters, actual removal/reappearance and real driver failures remain UNVERIFIED. |
| AMD graphics | PARTIAL | DXGI/WDDM is the existing fallback. The mixed-vendor fixture retains the Radeon card with missing vendor sensors. No AMD graphics device or ADLX DLL appeared on this host. NACHT has no ADLX collector. |
| Intel graphics | PARTIAL | DXGI/WDDM is the existing fallback. The mixed-vendor fixture retains the Intel card with missing vendor sensors. No Intel graphics device or IGCL DLL appeared on this host. NACHT has no IGCL collector. |
| CPU | VERIFIED locally, PARTIAL sensor coverage | 6 physical cores, 12 logical processors, and 12 logical utilization samples. Windows reported 3,701 MHz at capture. This source reports an OS clock value. Package power was unavailable, no CPU package temperature was attributed, and reliable effective frequency and throttle state remain unavailable. |
| NVMe | VERIFIED locally | Identify showed NVMe 2.0.0. Health returned 316 K, 100% spare, 3% used, 2,007 power-on hours, zero media errors, zero error log entries and warning flags 0x00. |
| SATA | VERIFIED locally, PARTIAL attributes | Both drives returned the Windows failure-prediction flag as false. The flag describes what the storage driver reported. Generic parsing of vendor-defined SMART attributes is outside this path. |
| Storage limits | TESTED in fixtures | Buffer bounds, multiple extents, exact counters, unknown and unsupported states, threshold handling and failed/short SMART responses. Physical RAID, USB bridge, defective drives and elevated comparisons remain UNVERIFIED. |
| History and freshness | TESTED | Hardware tests exercise stale samples, missing values, multiple cards and resize. Bounded TUI history and graph logic preserve gaps and source changes. The live resource test is recorded in the performance report. |

ADLX and IGCL compatibility review used the public vendor interfaces. AMD limits ADLX to supported AMD GPUs, and Intel provides IGCL through its graphics driver. Neither vendor initialization is applicable to the current source. Cross-vendor qualification requires supported physical adapters and their installed drivers. [AMD ADLX compatibility](https://gpuopen.com/manuals/adlx/programming-with-adlx/adlx-programming-guide/specifications/compatibility/) · [Intel Graphics Control Library](https://github.com/intel/drivers.gpu.control-library)

NVIDIA Windows adapter association uses the CUDA LUID and requires a fresh NVIDIA Windows adapter row. The fan field uses the NVML intended percentage. Windows inventories, vendor sources, and driver libraries resolve locally. The package carries no proprietary driver DLLs. [CUDA Device Management](https://docs.nvidia.com/cuda/archive/12.8.1/cuda-driver-api/group__CUDA__DEVICE.html) · [NVIDIA NVML Device Queries](https://docs.nvidia.com/deploy/nvml-api/620/api/group__nvmlDeviceQueries.html)

Raw release-host diagnostics are retained in the workspace qualification scratch directory. The report records hardware fields without publishing a host inventory.

## Public candidate revalidation

Packaged ConPTY and deterministic Hardware tests passed at the five required
sizes. The live custom scan used an isolated workspace profile and the
candidate emitted hardware evidence as a usable partial result. The driver
and device matrix above describes the same physical host. It does not extend
qualification to physical AMD or Intel graphics, multi-GPU or hotplug.

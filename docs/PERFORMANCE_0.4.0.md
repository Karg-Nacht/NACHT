# NACHT 0.4.0 performance qualification

## Stable Windows qualification · 9 December 2026

The RC1 and 0.4.0 candidate ran on the same standard-user Windows 11 host, a Ryzen 5 7500F and RTX 5050. Each fresh invocation used isolated state. Warm Quick reused its state. Times include process creation, collection and persistence. Concurrent host activity and device latency were uncontrolled. The paired measurements preceded the final display escaping and missing-host-sample fixes.

| Scenario | Runs per build | RC1 p50 / p95 ms | 0.4.0 p50 / p95 ms |
| --- | ---: | ---: | ---: |
| Quick, fresh | 20 | 200.50 / 204.85 | 197.19 / 199.65 |
| Quick, warm | 20 | 197.30 / 201.77 | 193.92 / 197.57 |
| Graphics | 12 | 431.03 / 459.10 | 429.93 / 449.08 |
| Storage | 12 | 122.85 / 292.80 | 125.76 / 130.74 |

Median peak working set increased from 23.4 to 25.03 MiB for fresh Quick and from 62.56 to 66.28 MiB for Graphics. Median fresh Quick process CPU was 117.19 ms. Twelve independent ConPTY starts of the final application code reached the first NACHT frame in 51.78 ms p50 and 57.87 ms p95, including console setup. A five-second idle sample used about 0.31% of one logical CPU. Storage tails varied between series on this host.

The Hardware dashboard ran for 600 seconds with a sample every 15 seconds and exited normally. Working set went from 72.40 to 77.29 MiB with a 77.46 MiB peak. Private memory went from 96.81 to 101.58 MiB. Process CPU advanced by 4.66 seconds, about 0.78% of one logical CPU. Handle counts started at 379, reached 416 at three minutes and ended at 424. The last minute ranged from 423 to 424. The test does not establish a multi-day trend.

The 4,096-observation graph construction and conflict benchmark averaged 21.04 ms with 20.15 MB allocated per operation. The rule and root-cause benchmarks averaged 1.06 ms and 0.75 ms, respectively. These fixtures measure in-memory analysis separately from Windows event collection. The 100-disk Hardware view took about 0.50 ms and allocated about 291 kB per render.

## Paired scans

Executed Wave 04.1, Wave 05 and the 0.4.0 performance build on the same Windows 11 host and standard token. The Windows builds were rotated across all six orderings. Fresh scenarios used separate app state for each run. Quick also ran against the resulting warm state. Caches and other host workload were uncontrolled. Quick, Storage and Graphics were repeated against the packaged executable. The Full, Performance and Intelligence rows use the performance build with the same collectors and hardware changes. The packaged build also includes the subsequent text/HTML coverage rendering and Overview empty-state adjustment.

Timing values are in milliseconds. Collection uses timestamps in the scan or Intelligence report. CPU is median process user plus kernel time. Working set columns summarize per-run peak working set in MiB. Percentiles use linear interpolation and the small-sample tail is descriptive. Raw data and reproduction scripts are under `.tools/release-0.4.0`.

| Scenario | State | Build | n | Wall p50/p95 | Collection p50/p95 | CPU p50 | Peak WS p50/p95 MiB | Check p50 |
|---|---|---|---:|---:|---:|---:|---:|---:|
| Full | fresh | 0.4.0 | 8 | 3416.72/3543.37 | 3226.16/3366.10 | 4085.94 | 111.29/112.69 | - |
| Full | fresh | Wave 04.1 | 8 | 3367.52/4579.06 | 3197.69/4411.06 | 4132.81 | 70.70/72.77 | - |
| Full | fresh | Wave 05 | 8 | 3403.98/3558.81 | 3234.66/3367.68 | 4093.75 | 110.14/111.74 | - |
| Graphics | fresh | 0.4.0 | 12 | 422.77/430.79 | 386.00/393.51 | 187.50 | 63.69/65.30 | 385.50 |
| Graphics | fresh | Wave 04.1 | 12 | 420.40/430.03 | 387.43/396.87 | 164.06 | 21.81/23.72 | 386.50 |
| Graphics | fresh | Wave 05 | 12 | 425.56/434.84 | 387.23/395.79 | 203.12 | 63.05/65.85 | 387.00 |
| Intelligence | fresh | 0.4.0 | 6 | 3994.97/4009.63 | 3879.74/3905.95 | 5476.56 | 152.54/153.22 | - |
| Intelligence | fresh | Wave 04.1 | 6 | 3981.04/4027.39 | 3875.29/3922.12 | 5210.94 | 113.62/118.53 | - |
| Intelligence | fresh | Wave 05 | 6 | 3980.32/4064.13 | 3873.73/3911.73 | 5312.50 | 153.46/155.32 | - |
| Performance | fresh | 0.4.0 | 10 | 1326.82/1331.95 | 1277.52/1285.30 | 335.94 | 76.36/77.48 | - |
| Performance | fresh | Wave 04.1 | 10 | 1323.57/1331.82 | 1278.93/1287.12 | 312.50 | 36.66/38.40 | - |
| Performance | fresh | Wave 05 | 10 | 1331.10/1341.01 | 1283.35/1286.66 | 382.81 | 76.05/77.33 | - |
| Quick | fresh | 0.4.0 | 20 | 198.46/200.34 | 161.74/162.87 | 93.75 | 23.59/24.35 | - |
| Quick | fresh | Wave 04.1 | 20 | 197.97/200.76 | 162.12/163.23 | 93.75 | 23.44/23.81 | - |
| Quick | fresh | Wave 05 | 20 | 199.37/201.39 | 162.08/163.89 | 109.38 | 23.42/23.83 | - |
| Quick | warm | 0.4.0 | 20 | 195.00/197.35 | 161.81/162.74 | 101.56 | 23.49/24.48 | - |
| Quick | warm | Wave 04.1 | 20 | 195.51/196.59 | 162.00/162.97 | 93.75 | 23.41/24.85 | - |
| Quick | warm | Wave 05 | 20 | 194.78/197.57 | 162.19/163.10 | 93.75 | 23.50/24.10 | - |
| Storage | fresh | 0.4.0 | 12 | 128.59/131.89 | 98.37/102.03 | 15.62 | 12.70/14.26 | 97.50 |
| Storage | fresh | Wave 04.1 | 12 | 35.86/39.93 | 6.74/7.26 | 15.62 | 12.98/14.09 | 6.00 |
| Storage | fresh | Wave 05 | 12 | 123.33/128.61 | 93.96/98.18 | 7.81 | 12.66/13.91 | 93.50 |

Packaged fresh Quick p95 was 200.34 ms, versus 200.76 ms for 04.1 and 201.39 ms for Wave 05. Median process memory stayed around 23–24 MiB. Warm Quick CPU varied in increments of about 15.6 ms. Full, Performance and Graphics retained the Wave 05 vendor memory cost on this driver.

## Storage

Twelve executions in an instrumented local build timed the actual native calls and separate normalization, evidence serialization and local report writes. The two SATA drives returned the same type of read-only IOCTL. The slower operation drives the median change from Wave 04.1.

| Stage | Observed time |
|---|---|
| App/provider initialization | 0.51 ms in one initialization |
| Volume enumeration bookkeeping | Below the recorded resolution in 12 runs |
| Disk interface enumeration and path resolution | 0–1.60 ms per pass outside per-disk work |
| Descriptor, disk number and volume extents | Usually below the recorded resolution, with individual calls up to about 0.55 ms |
| NVMe Identify controller | Mostly ≤0.54 ms, highest observed 2.56 ms |
| NVMe SMART log | Usually about 3.1–4.6 ms. Slower requests in the instrumented series included 28.12 ms and 374.15 ms. |
| ATA/SATA SMART failure prediction | Fast disk 3.05–3.65 ms, slow disk 78.08–91.67 ms in the validated sidecar probe. Other series on the host spanned 76.65–94.73 ms for the slow disk. |
| Result normalization and evidence JSON | Usually below the recorded resolution, highest serialized observation 0.53 ms |
| Local persistence and digest sidecar | 7.73–9.63 ms after the first write, which took 26.16 ms. Digest-checked sidecar acceptance was asserted. |

Packaged storage check p50 was 97.5 ms, versus 6 ms in Wave 04.1 and 93.5 ms in the paired Wave 05 build. Packaged wall p50 was 128.59 ms, about 5.26 ms slower than Wave 05 in this series. The other same-host series had the reverse ordering. The storage collector is unchanged. The new native request accounts for the increase. The slowest single disk dominates the serial path and the second SATA call contributes only about 3 ms locally. The check still reads both disks, retains partial rows and uses the existing cancellation and time budgets. The observed NVMe tail is represented in the raw data. The sample is too small to infer an improved storage p95.

## GPU memory

A fresh instrumented process moved from 9.15 MiB working set before collection to 12.84 MiB after DXGI. NVML library load changed it to 13.05 MiB, NVML initialization to 34.19 MiB, CUDA library load to 34.72 MiB and CUDA initialization to 54.13 MiB. The UUID-to-LUID query itself added about 0.02 MiB at sampled precision. NVML and CUDA initialization explain most of the paired memory increase. The native calls release library references after collection and maintain the exact adapter association.

Sixty NVML/CUDA polls took 43.03 ms on the first attempt and typically about 10–13 ms afterward. With forced GC at samples 1, 10, 30 and 60, live Go heap stayed at 0.447–0.450 MiB while cumulative allocations grew to 1.028 MiB. Working set changed from 55.15 to 56.06 MiB after first initialization. Separate 20-call probes covered DXGI, PDH, NVML, PnP and the NVIDIA utility. WDDM and NVML retain distinct scope. Hardware history limits each adapter to the latest 128 points and removes inactive adapter histories. The release Hardware view benchmark ran at 0.47–0.50 ms and about 284 KiB allocated per render across three samples with 100 synthetic disks. The historical Wave 05 benchmark used about 278 KB at 0.46–0.47 ms. These are transient render allocations.

## Packaged dashboard soak

The packaged executable ran inside ConPTY on the Hardware tab for 180 seconds and exited cleanly. The screen performed normal refreshes for graphics and inventory. Across 13 samples, working set started at 73.31 MiB, ended at 76.25 MiB and peaked at 77.38 MiB. Estimated process CPU use was about 1.45% of one logical CPU during the recorded window. Private memory moved from 97.70 to 100.55 MiB. Handles rose from 387 during warm-up to 410–414 in the final 90 seconds. This test establishes the observed three-minute behavior. Longer stress, physical hotplug and other drivers remain unverified.

## Public candidate follow-up

A standard-user host ran 12 isolated Security scans per build with alternating
build order. Wall p95 includes process startup and local persistence.
Collection p95 uses the report timestamps. Host load was uncontrolled.

| Build | Wall p50 ms | Wall p95 ms | Collection p95 ms | Peak WS p95 MiB |
| --- | ---: | ---: | ---: | ---: |
| Wave 04.1 | 3320.69 | 4572.60 | 4383.84 | 107.62 |
| Wave 05 | 3322.82 | 3474.82 | 3306.27 | 104.76 |
| 0.4.0 RC baseline | 3323.08 | 3493.70 | 3268.30 | 109.97 |

The 97.5 ms median applies to the Storage Health check. The scan's historical
and RC collection p95 values were 7.26 and 102.03 ms. Packaged wall p95 rose from
39.93 to 131.89 ms. Windows documents the SATA flag as a driver-returned IOCTL
result and gives no fixed latency. The slow disk's 76.65–94.73 ms on this host
explains most of the increase. The request runs once per matching physical disk
per native storage collection. Storage facts remain scoped to that collection,
so a forced scan can refresh evidence. The dashboard refreshes its inventory
about every 45 seconds. Reusing an old prediction would change freshness
semantics. Parallel per-disk I/O would trim about 3 ms locally from the second
SATA request and introduce additional scheduling, cancellation, and device
contention cases.

The overlapped I/O loop checks its context every 25 ms and requests cancellation
with `CancelIoEx`. It waits for the overlapped completion before freeing memory or
handles. When a driver takes longer to acknowledge cancellation, the native lane
can finish later while the capture retains already published evidence.
[Windows failure prediction IOCTL](https://learn.microsoft.com/en-us/windows-hardware/drivers/ddi/ntddstor/ni-ntddstor-ioctl_storage_predict_failure) ·
[Windows cancellation semantics](https://learn.microsoft.com/en-us/windows/win32/fileio/cancelioex-func)

NVML gathers sensors. CUDA provides the UUID-to-LUID join for correct Windows
adapter attribution. It initializes only when NVML has eligible rows, creates
no compute context, and releases its library reference before returning. The
NVML call ends with `nvmlShutdown` and also releases its reference. The measured
55.15 MiB at poll 1 and 56.06 MiB at poll 60 were taken after those return-path
cleanups. The retained working set is observable even after each shutdown.
Keeping the current path preserves verified RTX 5050 attribution and refreshes
identity with each capture.
[NVIDIA device management](https://docs.nvidia.com/cuda/cuda-driver-api/cuda_driver_api/group__CUDA__DEVICE.html)

The extended Hardware Dashboard soak ran 600 seconds with 15-second snapshots.
The default dashboard tick is one second, with Hardware sensor requests about
every four seconds and inventory requests about every 45 seconds. The
measurements below include the driver overhead and ordinary dashboard work.

| Elapsed | Working set MiB | Peak working set MiB | Private MiB | Handles |
| --- | ---: | ---: | ---: | ---: |
| Start | 72.63 | 75.28 | 97.70 | 385 |
| 180 s | 74.63 | 75.50 | 99.42 | 408 |
| 600 s | 76.58 | 77.68 | 101.38 | 422 |

The process exited cleanly. The final minute fluctuated between 419 and 422
handles. The observations show a small rise in retained memory and handles
after initial warm-up. No unbounded growth was observed during ten minutes.
Longer durations and other driver versions remain unverified.

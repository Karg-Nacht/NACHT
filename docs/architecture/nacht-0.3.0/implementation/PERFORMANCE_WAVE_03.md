# Wave 03 performance

## Measurement protocol

The Wave 02 and Wave 03 Windows executables were paired on the same host and the launch order alternated per sample. Cold starts used fresh NACHT app-data directories. A warm start reused the populated directory in a new NACHT process. Windows caches remained in their natural state. Wall time includes process launch, collection, report persistence and JSON output. CPU is user plus kernel CPU for the NACHT process. Peak working set comes from Windows process counters. An optional child process is outside those counters.

The Quick series used 30 pairs. The Full and Security series used five pairs. P95 is nearest rank, so P95 equals the maximum for a five-pair series. The legacy and evidence-v1 runs used separate paired series. Both evidence binaries received `--json --schema evidence-v1`; their selected scopes differ by the eight new check registrations. The original Wave 02 comparisons remain in their own report.

The detailed timings below use milliseconds for wall and CPU and MiB for peak working set. Raw samples are under `.tools/wave03-release-*-metrics.json`. [Wave 02 methodology and original measurements](PERFORMANCE_REGRESSION_ANALYSIS.md)
## Profile timings

Legacy Security wall p95 increased by 39 ms cold and 56 ms warm in five matched pairs. Evidence-v1 Security, including the two new protection checks, increased by 434 ms cold and 380 ms warm. Quick wall p95 changed by at most 3 ms in evidence-v1.

| Mode | Profile | State | Metric | n | Wave 02 p50 / p95 | Wave 03 p50 / p95 |
|---|---|---|---|---:|---:|---:|
| legacy | quick | cold | wall | 30 | 188.14 / 198.04 | 188.33 / 190.42 |
| legacy | quick | cold | cpu_ms | 30 | 93.75 / 156.25 | 93.75 / 140.62 |
| legacy | quick | cold | peak_working_set_mib | 30 | 22.77 / 24.43 | 22.88 / 24.14 |
| legacy | quick | warm | wall | 30 | 184.36 / 186.16 | 184.18 / 185.73 |
| legacy | quick | warm | cpu_ms | 30 | 93.75 / 156.25 | 93.75 / 125.00 |
| legacy | quick | warm | peak_working_set_mib | 30 | 22.69 / 23.97 | 22.84 / 24.07 |
| legacy | full | cold | wall | 5 | 2830.49 / 3131.81 | 2826.15 / 2895.61 |
| legacy | full | cold | cpu_ms | 5 | 3500.00 / 3796.88 | 3390.62 / 3500.00 |
| legacy | full | cold | peak_working_set_mib | 5 | 48.04 / 48.32 | 48.30 / 48.43 |
| legacy | full | warm | wall | 5 | 2841.12 / 2969.47 | 2848.30 / 2888.02 |
| legacy | full | warm | cpu_ms | 5 | 3468.75 / 3546.88 | 3515.62 / 3546.88 |
| legacy | full | warm | peak_working_set_mib | 5 | 47.96 / 48.16 | 48.35 / 48.54 |
| legacy | security | cold | wall | 5 | 2957.20 / 2978.67 | 2966.71 / 3017.44 |
| legacy | security | cold | cpu_ms | 5 | 4937.50 / 5031.25 | 4968.75 / 5171.88 |
| legacy | security | cold | peak_working_set_mib | 5 | 86.22 / 87.56 | 89.02 / 94.06 |
| legacy | security | warm | wall | 5 | 2943.73 / 2959.84 | 2953.92 / 3016.08 |
| legacy | security | warm | cpu_ms | 5 | 4921.88 / 5078.12 | 4984.38 / 5078.12 |
| legacy | security | warm | peak_working_set_mib | 5 | 84.55 / 86.46 | 86.15 / 88.13 |
| evidence | quick | cold | wall | 30 | 191.50 / 193.97 | 191.92 / 196.01 |
| evidence | quick | cold | cpu_ms | 30 | 85.94 / 140.62 | 93.75 / 187.50 |
| evidence | quick | cold | peak_working_set_mib | 30 | 23.16 / 24.16 | 23.19 / 24.78 |
| evidence | quick | warm | wall | 30 | 187.45 / 189.99 | 188.05 / 191.73 |
| evidence | quick | warm | cpu_ms | 30 | 109.38 / 171.88 | 85.94 / 125.00 |
| evidence | quick | warm | peak_working_set_mib | 30 | 22.79 / 23.82 | 22.92 / 24.75 |
| evidence | full | cold | wall | 5 | 2901.99 / 2944.17 | 3250.33 / 3315.95 |
| evidence | full | cold | cpu_ms | 5 | 3468.75 / 3484.38 | 3671.88 / 3812.50 |
| evidence | full | cold | peak_working_set_mib | 5 | 51.79 / 54.20 | 69.44 / 73.74 |
| evidence | full | warm | wall | 5 | 2860.96 / 2891.80 | 3249.96 / 3470.45 |
| evidence | full | warm | cpu_ms | 5 | 3468.75 / 3765.62 | 3890.62 / 4015.62 |
| evidence | full | warm | peak_working_set_mib | 5 | 51.20 / 54.38 | 66.99 / 72.68 |
| evidence | security | cold | wall | 5 | 2902.21 / 2907.67 | 3304.44 / 3341.47 |
| evidence | security | cold | cpu_ms | 5 | 4937.50 / 5062.50 | 4984.38 / 5140.62 |
| evidence | security | cold | peak_working_set_mib | 5 | 87.63 / 88.54 | 94.95 / 100.43 |
| evidence | security | warm | wall | 5 | 2898.39 / 2945.86 | 3312.43 / 3326.24 |
| evidence | security | warm | cpu_ms | 5 | 4906.25 / 5046.88 | 4937.50 / 4984.38 |
| evidence | security | warm | peak_working_set_mib | 5 | 87.61 / 87.71 | 94.61 / 96.84 |

## New check timings

Elapsed check milliseconds after dispatch, p50 / p95. Storage health reused the PV17 observation from the filesystem check within the same Full run. The two-second platform check was bounded by FVE. GPU time includes the WDDM sample interval.

| Check | Full cold | Full warm | Security cold | Security warm |
|---|---:|---:|---:|---:|
| hardware.graphics | 392.00 / 394.00 | 390.00 / 402.00 | - | - |
| storage.device_health | 0.00 / 0.00 | 0.00 / 0.00 | - | - |
| storage.spaces | 361.00 / 377.00 | 359.00 / 364.00 | - | - |
| system.update_history | 51.00 / 54.00 | 50.00 / 53.00 | - | - |
| system.failure_episodes | 75.00 / 78.00 | 73.00 / 80.00 | - | - |
| security.protection | 164.00 / 346.00 | 179.00 / 342.00 | 177.00 / 211.00 | 181.00 / 211.00 |
| security.platform | 2000.00 / 2000.00 | 2000.00 / 2000.00 | 2000.00 / 2000.00 | 2000.00 / 2000.00 |
| system.power | 0.00 / 0.00 | 0.00 / 0.00 | - | - |

### Isolated storage and power checks

Five independent Custom samples per state using the same preview executable. Storage was collected directly through PV17 in each run.

| Check | Cold p50 / p95 (ms) | Warm p50 / p95 (ms) |
|---|---:|---:|
| storage.device_health | 6 / 7 | 6 / 300 |
| system.power | 1 / 1 | 1 / 2 |

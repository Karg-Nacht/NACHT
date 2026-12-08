# Wave 05 paired performance

The checked Wave 04.1 Windows x64 release and the final Wave 05 preview ran on the same Windows 11 build 26200 host. Every paired run used the same command and isolated NACHT app data, with normal Windows caches. Quick had 20 samples per build and state, other profiles had three fresh samples per build, and the Intelligence comparison had four warm samples after warm-up. CPU is NACHT process user plus kernel time. Working set is the recorded process peak. These measurements do not isolate Windows service or vendor library contributions.

| Scenario | Wave 04.1 wall p50/p95 ms | Wave 05 wall p50/p95 ms | Wave 04.1 CPU ms / MiB | Wave 05 CPU ms / MiB |
|---|---:|---:|---:|---:|
| Quick evidence fresh | 197.33 / 200.43 | 198.45 / 200.74 | 93.75 / 23.51 | 85.94 / 23.41 |
| Quick evidence warm | 194.19 / 199.19 | 194.02 / 197.53 | 93.75 / 23.11 | 85.94 / 23.68 |
| Quick legacy fresh | 194.31 / 196.28 | 194.76 / 200.57 | 78.12 / 23.26 | 101.56 / 23.02 |
| Quick legacy warm | 190.14 / 193.78 | 190.07 / 191.54 | 93.75 / 23.00 | 101.56 / 23.19 |
| Full evidence | 3223.47 | 3236.77 | 4000.00 / 66.37 | 3796.88 / 112.27 |
| Performance evidence | 1318.88 | 1328.92 | 312.50 / 36.50 | 296.88 / 75.66 |
| Security evidence | 3332.73 | 3347.22 | 4859.38 / 101.68 | 4843.75 / 101.19 |
| Network evidence | 42.58 | 42.16 | 46.88 / 18.13 | 31.25 / 18.33 |
| Startup evidence | 2112.91 | 2099.41 | 3046.88 / 56.70 | 2968.75 / 56.57 |
| Custom evidence | 43.46 | 44.67 | 15.62 / 12.88 | 31.25 / 12.80 |
| Intelligence 3 s, warm learn | 3932.59 | 3962.71 | 4734.38 / 113.06 | 4921.88 / 151.28 |

Quick evidence fresh p95 rose by 0.31 ms and Quick legacy fresh p95 rose by 4.29 ms. Process CPU counters advanced in roughly 15.6 ms increments. Full, Performance and Intelligence used 38–46 MiB more median peak working set. NVIDIA driver discovery and telemetry were active on this host. The extra working set is a remaining optimization target.

## Isolated hardware latency

Five fresh pairs, with rotating release order. Wall time includes startup, JSON and local report persistence. Check time comes from each result.

| Evidence check | Wave 04.1 wall / check p50 ms | Wave 05 wall / check p50 ms |
|---|---:|---:|
| CPU, topology and firmware `hardware.telemetry` | 204.03 / 178 | 205.49 / 178 |
| Graphics `hardware.graphics` | 415.03 / 386 | 418.04 / 384 |
| Physical health `storage.device_health` | 30.77 / 6 | 118.29 / 94 |

In a separate fresh combined scan, DXGI plus WDDM adapter queries took 9 ms, WDDM engines and memory took 406 ms including warm-up, NVML and CUDA discovery plus collection took 49 ms, and physical storage took 100 ms. Topology and firmware each completed in under 1 ms at stored duration precision. These are single cold observations of combined discovery and collection. Discovery-only CPU and GPU subphases remain unmeasured.

## Cancellation

Thirty paired ConPTY runs per build and state interrupted a running Performance scan. Cold exit p50/p95 was 9.97/11.06 ms in Wave 04.1 and 9.92/11.64 ms in Wave 05. Warm exit p50/p95 was 9.88/10.93 ms and 9.88/10.60 ms respectively. All runs exited 130 and returned a canceled record. Raw timings are in `.tools/wave05-cancel.txt`.

## Microbenchmarks

Three 300-ms samples each on the same host. Normalizing nine NVML fields cost 0.79–0.82 µs per update. A 160×50 Hardware dashboard with 100 synthetic disks cost 0.46–0.47 ms and about 278 KB allocated per render. Atomic baseline persistence with 96 series and 64 samples per series took 4.86–5.00 ms per write. The persistence result includes lock acquisition, JSON marshal and atomic replacement.

Raw output is under `.tools/wave05-final-paired.json`, `.tools/wave05-isolated-metrics.json` and `.tools/wave05-native-hardware.json`. The paired script's `wave04` slot holds the Wave 04.1 reference. Its third slot also ran Wave 04.1 as a control and is excluded from the table. [Paired measurement script](../../../../scripts/benchmark-wave04_1.ps1)

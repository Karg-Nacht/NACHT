# Wave 04.1 performance

The comparison uses the published Windows/amd64 Wave 03 and Wave 04 executables and the Wave 04.1 preview on the same host. Their SHA-256 values were checked before the run. Each comparison group executes the same command with the same profile and option values and rotates release order.

Quick uses 30 paired samples in both legacy JSON and evidence-v1. The other six profiles use five evidence-v1 comparison groups each. A fresh run uses a new NACHT state directory. A warm run starts another process with the same NACHT state. Windows caches remain at their normal operating state. Intelligence uses six warm pairs at a three-second sampling duration with local learning enabled. Wave 03 predates the Intelligence command.

Wall time includes process startup, diagnostics, JSON and local report persistence. CPU is user plus kernel time for NACHT. Peak working set comes from Windows. Handle peaks are sampled every 20 ms while the process is running. Child collectors have separate working sets and handles. The wall-clock table uses the sample median and nearest-rank p95 for groups of at least 20 measurements. Small groups show medians, with individual timings available in the raw results.

The existing ConPTY cancellation harness measures the interval from Ctrl+C in an active Performance scan to process exit with code 130. The retained report must carry a canceled state. Its measurement excludes startup and time to the first progress message. [Reproduction script](../../../../scripts/benchmark-wave04_1.ps1)


## Seven scan profiles

Wall time in milliseconds. Quick shows p50 / p95. The other profile entries show p50.

| Mode | Profile | State | Samples per build | Wave 03 | Wave 04 | Wave 04.1 |
|---|---|---|---:|---:|---:|---:|
| evidence | custom | fresh | 5 | 46.33 | 45.54 | 44.39 |
| evidence | full | fresh | 5 | 3256.80 | 3287.89 | 3267.00 |
| evidence | network | fresh | 5 | 44.63 | 44.55 | 45.04 |
| evidence | performance | fresh | 5 | 1322.48 | 1326.45 | 1318.85 |
| evidence | quick | fresh | 30 | 197.79 / 201.71 | 197.87 / 201.83 | 197.62 / 201.01 |
| evidence | quick | warm | 30 | 193.98 / 198.49 | 194.98 / 198.56 | 193.83 / 198.13 |
| evidence | security | fresh | 5 | 3318.29 | 3331.92 | 3325.27 |
| evidence | startup | fresh | 5 | 2160.45 | 2161.05 | 2162.92 |
| legacy | quick | fresh | 30 | 194.04 / 199.88 | 194.45 / 198.58 | 194.26 / 197.85 |
| legacy | quick | warm | 30 | 190.43 / 193.35 | 190.88 / 194.60 | 190.49 / 194.06 |

For fresh runs, each cell lists the median CPU milliseconds, peak working set in MiB and sampled peak handle count.

| Mode | Profile | Wave 03 CPU / MiB / handles | Wave 04 CPU / MiB / handles | Wave 04.1 CPU / MiB / handles |
|---|---|---:|---:|---:|
| evidence | custom | 31.25 / 13.42 / 154.00 | 31.25 / 13.24 / 156.00 | 31.25 / 12.94 / 155.00 |
| evidence | full | 3859.38 / 70.03 / 674.00 | 3890.63 / 72.68 / 673.00 | 3859.38 / 72.84 / 667.00 |
| evidence | network | 31.25 / 18.31 / 205.00 | 46.88 / 18.03 / 207.00 | 46.88 / 16.82 / 197.00 |
| evidence | performance | 296.88 / 38.24 / 416.00 | 312.50 / 37.07 / 417.00 | 312.50 / 36.98 / 425.00 |
| evidence | quick | 85.94 / 23.27 / 312.00 | 85.94 / 23.57 / 315.00 | 109.38 / 23.48 / 310.00 |
| evidence | security | 4828.13 / 99.31 / 596.00 | 4859.38 / 101.82 / 598.00 | 4843.75 / 100.38 / 593.00 |
| evidence | startup | 3078.13 / 56.55 / 527.00 | 3093.75 / 56.44 / 527.00 | 3078.13 / 56.73 / 527.00 |
| legacy | quick | 93.75 / 22.85 / 312.00 | 93.75 / 23.06 / 313.00 | 93.75 / 23.03 / 310.00 |

Fresh Quick evidence wall p50 and p95 stayed within 1 ms of Wave 04. Fresh Quick evidence CPU p50 rose from 85.94 to 109.38 ms in the final series. The preflight measured 101.56 ms for Wave 04 and 85.94 ms for the earlier candidate. The process CPU samples advanced in roughly 15.6 ms increments. The final CPU difference remains a measurement to watch on a second Windows host. Legacy Quick CPU p50 held at 93.75 ms.

## Intelligence

Six warm pairs. The analysis timer excludes package metadata inspection, which has a separate timer. Hashing values are summed time spent reading bounded file streams.

| Median | Wave 04 | Wave 04.1 |
|---|---:|---:|
| End-to-end wall time (ms) | 3938.25 | 3969.68 |
| Process CPU (ms) | 4953.13 | 4906.25 |
| Peak working set (MiB) | 116.82 | 113.97 |
| Sampled peak handles | 620.00 | 622.00 |
| Analysis (µs) | 32673.00 | 33044.50 |
| Graph generation and conflict indexing (µs) | 29107.00 | 29441.50 |
| Adaptive baseline evaluation (µs) | — | 0.00 |
| Catalog reputation evaluation (µs) | — | 0.00 |
| Package declarations and file revalidation (µs) | — | 11120.50 |
| File hashing (µs) | 173742.50 | 173401.00 |
| Root-cause evaluation (µs) | 0.00 | 0.00 |
| Defensive rules (µs) | 2258.00 | 2754.00 |
| Graph nodes | 2586.00 | 2585.50 |
| Graph edges | 1024.00 | 1024.00 |
| Graph observations | 4096.00 | 4096.00 |

Wave 04 exposed no separate baseline, package or catalog reputation timers. A recorded zero means the phase fell below the timing resolution of the sampled run. Learning windows remained constrained by the minimum sampling interval. Samples commonly reached the 4,096-observation and 1,024-edge caps.

## Cancellation and repeated handles

The table shows p50 / p95 in milliseconds from Ctrl+C to exit. There were 30 runs per build and state in each comparison.

| Control | State | Control | Wave 04.1 |
|---|---|---:|---:|
| wave03 | cold | 10.48 / 13.47 | 10.40 / 12.63 |
| wave03 | warm | 9.97 / 14.18 | 10.06 / 11.72 |
| wave04 | cold | 9.89 / 11.61 | 10.30 / 12.19 |
| wave04 | warm | 9.98 / 13.62 | 10.00 / 11.71 |

The native Event Log gate recorded 60 32-scan epochs after warm-up. Maximum growth over the starting count within an isolated process was 0 handles.

[Paired measurements](../../../../.tools/wave04_1-final-paired.json) · [Wave 03 cancellation](../../../../.tools/wave04_1-cancel-wave03.txt) · [Wave 04 cancellation](../../../../.tools/wave04_1-cancel-wave04.txt) · [Event Log handle stress](../../../../.tools/wave04_1-event-isolated.txt)

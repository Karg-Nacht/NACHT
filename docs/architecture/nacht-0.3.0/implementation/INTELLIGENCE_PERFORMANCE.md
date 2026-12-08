# Intelligence performance

## Measurement protocol

The published Wave 03 Windows binary is the paired control. Its SHA-256 matches the Wave 03 report. Cold runs use fresh app-data directories. A warm run reuses that scenario's directory in a new NACHT process. Windows caches remain natural. Launch order alternates. Wall time includes launch, collection, report persistence and JSON serialization. CPU is user plus kernel time for the NACHT process. Peak working set comes from Windows counters and excludes optional collectors in child processes. [Wave 03 reference](PERFORMANCE_WAVE_03.md)

The Quick comparison uses 30 pairs in each mode. Full and Security use five pairs. For those five-pair series the nearest-rank p95 is the observed maximum. All seven evidence profiles also ran a matched scope replay. [Profile validation](INTELLIGENCE_VALIDATION.md#windows-live-replay)

Intelligence is opt-in. The opt-in series runs a three-second collection in one local state directory, with learning enabled. Each phase timer is local to the engine. Stream hashing time is the sum of attempts across inventory checks and can overlap other work. A live benchmark with no relevant attributed events can have sub-millisecond root-cause time. Synthetic timing provides a heavier root-cause input.

## Additional profile replay

These are the collection intervals from one matched evidence-v1 run per profile. They exclude launch and report persistence.

| Profile | Wave 03 | Wave 04 |
|---|---:|---:|
| Performance, one-second sampling | 1,280.52 ms | 1,284.73 ms |
| Network | 7.78 ms | 9.52 ms |
| Startup | 1,988.37 ms | 2,005.26 ms |
| Custom, host and volumes | 19.27 ms | 19.03 ms |

## Synthetic Go benchmarks

Windows/amd64, AMD Ryzen 5 7500F, three runs per benchmark with `-benchtime=300ms`. Allocation counts are cumulative allocated bytes per benchmark operation.

| Benchmark | Input | Recorded time range | Allocated per operation |
|---|---|---:|---:|
| Evidence and conflict sweep | 4,096 observations | 19.04–23.44 ms | 19.22 MiB |
| Root cause | 256 events and 256 associated bugcheck fields | 0.79–0.93 ms | 1.34 MiB |
| Behavioral index and evaluation | 4,096 observations | 1.99–2.51 ms | 2.44 MiB |

## Bounds

The graph retains 4,096 observations and 1,024 edges and counts omissions. Evidence retention caps each graph at 8 MiB with a 32 MiB independent budget. Baselines retain up to 96 series with 64 samples each, capped at 1 MiB. Additional stream hashing uses up to 64 MiB per file and the existing 256 MiB budget per contributing check. Timed-out work is charged to its check. Collection and native execution use the existing bounded workers.

The first paired run showed a higher median warm Full evidence time. The Wave 04 task bridge was repeating an existing COM task-path read. The final implementation reuses that read. The final matched run used Windows 11 build 26200.6713 under a standard token.

## Final paired profile comparison

Wall and CPU values are milliseconds. Peak working set values are MiB. Entries are p50 / nearest-rank p95.

| Mode | Profile | State | Pairs | Wave 03 wall | Wave 04 wall | Wave 03 CPU | Wave 04 CPU | Wave 03 peak | Wave 04 peak |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| Legacy | Quick | cold | 30 | 188.67 / 193.40 | 188.04 / 190.28 | 109.38 / 156.25 | 109.38 / 234.38 | 22.91 / 24.02 | 22.81 / 24.18 |
| Legacy | Quick | warm | 30 | 184.27 / 191.56 | 184.35 / 187.91 | 109.38 / 156.25 | 101.56 / 171.88 | 22.81 / 24.41 | 22.89 / 23.24 |
| Legacy | Full | cold | 5 | 2875.51 / 2893.64 | 2841.67 / 2900.78 | 3468.75 / 3687.50 | 3500.00 / 3656.25 | 48.11 / 48.31 | 48.66 / 48.89 |
| Legacy | Full | warm | 5 | 2816.82 / 2880.05 | 2825.35 / 2835.06 | 3500.00 / 3593.75 | 3406.25 / 3609.38 | 48.18 / 48.68 | 48.65 / 48.72 |
| Legacy | Security | cold | 5 | 2885.93 / 2898.08 | 2896.97 / 2906.91 | 4765.63 / 4906.25 | 4828.13 / 4953.13 | 92.53 / 96.81 | 96.38 / 97.10 |
| Legacy | Security | warm | 5 | 2879.25 / 2892.22 | 2890.42 / 2913.03 | 4875.00 / 4921.88 | 4765.63 / 5125.00 | 95.99 / 96.94 | 95.91 / 97.00 |
| Evidence-v1 | Quick | cold | 30 | 192.21 / 194.70 | 192.20 / 195.16 | 109.38 / 156.25 | 109.38 / 187.50 | 23.30 / 24.61 | 23.35 / 24.37 |
| Evidence-v1 | Quick | warm | 30 | 187.99 / 190.85 | 188.90 / 191.24 | 101.56 / 171.88 | 101.56 / 140.63 | 22.98 / 24.04 | 23.14 / 24.82 |
| Evidence-v1 | Full | cold | 5 | 3248.76 / 3503.26 | 3255.68 / 3263.82 | 3890.63 / 4140.63 | 3828.13 / 4140.63 | 70.58 / 72.43 | 69.04 / 71.77 |
| Evidence-v1 | Full | warm | 5 | 3235.60 / 3493.31 | 3265.08 / 3494.26 | 3796.88 / 3906.25 | 3843.75 / 3968.75 | 68.01 / 69.20 | 72.99 / 73.28 |
| Evidence-v1 | Security | cold | 5 | 3311.59 / 3331.97 | 3317.79 / 3327.10 | 4968.75 / 5171.88 | 4968.75 / 5125.00 | 100.45 / 101.48 | 101.61 / 102.76 |
| Evidence-v1 | Security | warm | 5 | 3311.50 / 3314.94 | 3314.37 / 3327.40 | 4937.50 / 5171.88 | 4781.25 / 5234.38 | 101.00 / 102.39 | 98.41 / 102.47 |

Quick wall p95 increased by 0.46 ms cold and 0.39 ms warm in evidence-v1. Legacy Quick wall p95 decreased in both series. Legacy Quick cold CPU p95 increased from 156.25 to 234.38 ms with unchanged median CPU. Warm Full evidence median wall time increased by 29.48 ms, and its peak working set p95 increased by 4.08 MiB. The Full and Security comparisons have five pairs per mode and state.

## Opt-in analysis

The 12 three-second warm runs had median / maximum wall time of 3.933 / 4.629 s, CPU of 4.961 / 5.141 s, and peak working set of 114.54 / 115.88 MiB. This includes the selected collection scope, report serialization and persistence.

| Measurement | Median / maximum |
|---|---:|
| Total inference time | 31.189 / 36.375 ms |
| Evidence projection and conflicts | 27.992 / 33.375 ms |
| Root-cause candidates | 0.000 / 0.519 ms |
| Behavioral rules | 2.091 / 4.508 ms |
| Summed SHA-256 attempts during collection | 160.651 / 168.271 ms |
| Nodes | 2512 / 2521 |
| Edges | 1024 / 1024 |
| Observations | 4096 / 4096 |
| Eligible baseline samples across series | 53 / 106 |

After 12 runs the baseline occupied 16,701 bytes and the catalog occupied 229,228 bytes. Eight retained graphs used 29,356,223 bytes, and 12 result records used 4,957,482 bytes. The graph hit its configured observation and edge counts. The report exposes cap omissions.

[Paired raw measurements](../../../../.tools/wave04-paired-final.json) · [Aggregated measurements](../../../../.tools/wave04-paired-final-summary.json) · [Go benchmarks](../../../../.tools/wave04-microbench.txt)

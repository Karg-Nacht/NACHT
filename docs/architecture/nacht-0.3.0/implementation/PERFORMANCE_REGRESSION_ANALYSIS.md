# Security scan performance

## Reproduction and isolation

Wave 01 recorded 2.94 s for the 0.2.0 cold Security wall p95 and 4.19 s for Wave 01. A fresh five-pair reproduction on this host measured 3.68 s and 4.81 s. Cold services check p95 rose from 2.82 s to 4.67 s. The absolute figures vary with host load and the software, process and endpoint inventory.

In a five-pair isolation build with only the service-lane split, cold services check p95 fell from 4.54 s to 2.65 s. Cold Security wall p95 fell from 4.67 s to 3.75 s. Service file inspection had been serialized with independent startup and running executable inspection. The isolation build kept the existing timeout and the Registry's shared global worker ceiling. It assigned one worker and eight admission waiters to each inspection lane. A caller that times out does not release a still-running native operation.

The larger Wave 02 integration first exposed a different bottleneck. A shared file cache with one check's entry allowance could let the service inventory crowd out later process reuse. That intermediate build reported about 5.2 s of completed execution across other file inspections and about 1.3 s of cumulative queue wait. The service lane had about 1.4 s of completed execution and under 5 ms cumulative queue wait. These are sums across operations and may exceed the scan wall duration. The final implementation budgets for four bounded contributors, validates the opened file version before reuse, and eliminates redundant legacy process queries by reading the required executable metadata on the handle that establishes creation time. Signing and hashing policy remain explicit inputs to reuse. [Process identity validation](PROCESS_IDENTITY_VALIDATION.md)

## Measurement method

The paired script was run in PowerShell 7 and keeps the same Quick, Full and Security command scopes. It alternates binary order, measures cold with fresh local NACHT directories and measures warm in the same populated directories with a new NACHT process. Windows caches remain at their natural state. Process CPU is total user plus kernel CPU. Working set uses the highest process peak returned through the Windows process API during polling. Wall starts before process construction and includes launch, collection and report persistence. Full and Security use five pairs per reference. Quick uses 30 pairs. The p95 is nearest rank, so p95 equals maximum for the five-pair series. Operation timing is a separate Security run through the same Engine and Registry and includes dispatch in queue wait.

```powershell
./scripts/benchmark-wave01.ps1 -Baseline BASELINE -Candidate CANDIDATE -Samples 30 -Scenarios quick -ProcessMetrics
./scripts/benchmark-wave01.ps1 -Baseline BASELINE -Candidate CANDIDATE -Samples 5 -Scenarios full,security -ProcessMetrics
$env:NACHT_MEASURE_TRUST = '1'
go test ./internal/app -run '^TestWave02MeasureTrustLanes$' -v -count=1
```


## Final paired results

Security wall p95 fell from 5.41 s to 3.39 s cold and 5.14 s to 3.36 s warm against Wave 01. The 0.2.0 pairing measured 4.40 s to 3.27 s cold and 4.53 s to 3.23 s warm. The Wave 01 Security wall-time regression is resolved on this host. Cold Security peak working-set p95 increased from 87.87 to 97.90 MiB versus Wave 01 and from 81.59 to 97.00 MiB versus 0.2.0.

Each timing cell shows p50 / p95 / max. Wall, check duration and CPU use milliseconds. Working-set figures use MiB.

### Wave 01 versus Wave 02

Windows build 26200 x64, 12 logical CPUs, 17873 MiB available when the Full/Security series began, standard token.

| Profile | State | Metric | n per build | Reference | Wave 02 |
| --- | --- | --- | ---: | ---: | ---: |
| quick | cold | Wall | 30 | 190.08 / 198.29 / 198.54 | 189.43 / 195.73 / 212.63 |
| quick | cold | CPU | 30 | 93.75 / 140.62 / 187.50 | 93.75 / 171.88 / 203.12 |
| quick | cold | Peak working set | 30 | 22.95 / 23.64 / 23.66 | 22.81 / 23.94 / 24.39 |
| quick | warm | Wall | 30 | 184.82 / 189.53 / 192.90 | 185.06 / 189.54 / 194.86 |
| quick | warm | CPU | 30 | 109.38 / 140.62 / 250.00 | 93.75 / 203.12 / 218.75 |
| quick | warm | Peak working set | 30 | 23.30 / 24.45 / 24.53 | 22.77 / 23.80 / 24.05 |
| full | cold | Wall | 5 | 2900.73 / 3051.84 / 3051.84 | 2880.47 / 2939.74 / 2939.74 |
| full | cold | CPU | 5 | 3468.75 / 3640.62 / 3640.62 | 3500.00 / 3578.12 / 3578.12 |
| full | cold | Peak working set | 5 | 47.39 / 47.50 / 47.50 | 48.15 / 48.28 / 48.28 |
| full | cold | Services check | 5 | 2553.00 / 2667.00 / 2667.00 | 2558.00 / 2615.00 / 2615.00 |
| full | warm | Wall | 5 | 2886.35 / 2916.65 / 2916.65 | 2901.12 / 2920.67 / 2920.67 |
| full | warm | CPU | 5 | 3531.25 / 3625.00 / 3625.00 | 3609.38 / 3750.00 / 3750.00 |
| full | warm | Peak working set | 5 | 47.53 / 47.74 / 47.74 | 48.30 / 48.44 / 48.44 |
| full | warm | Services check | 5 | 2536.00 / 2572.00 / 2572.00 | 2574.00 / 2595.00 / 2595.00 |
| security | cold | Wall | 5 | 4848.13 / 5409.14 / 5409.14 | 3235.56 / 3388.55 / 3388.55 |
| security | cold | CPU | 5 | 6656.25 / 7687.50 / 7687.50 | 5312.50 / 5656.25 / 5656.25 |
| security | cold | Peak working set | 5 | 83.11 / 87.87 / 87.87 | 94.11 / 97.90 / 97.90 |
| security | cold | Services check | 5 | 4716.00 / 5277.00 / 5277.00 | 2730.00 / 2985.00 / 2985.00 |
| security | cold | Process check | 5 | 3295.00 / 4005.00 / 4005.00 | 2189.00 / 2202.00 / 2202.00 |
| security | warm | Wall | 5 | 4974.52 / 5143.62 / 5143.62 | 3275.61 / 3362.38 / 3362.38 |
| security | warm | CPU | 5 | 6671.88 / 7046.88 / 7046.88 | 5437.50 / 5484.38 / 5484.38 |
| security | warm | Peak working set | 5 | 83.05 / 86.35 / 86.35 | 90.00 / 95.87 / 95.87 |
| security | warm | Services check | 5 | 4842.00 / 4988.00 / 4988.00 | 2811.00 / 2831.00 / 2831.00 |
| security | warm | Process check | 5 | 3317.00 / 3754.00 / 3754.00 | 2181.00 / 2243.00 / 2243.00 |

### 0.2.0 versus Wave 02

Windows build 26200 x64, 12 logical CPUs, 17175 MiB available when the Full/Security series began, standard token.

| Profile | State | Metric | n per build | Reference | Wave 02 |
| --- | --- | --- | ---: | ---: | ---: |
| quick | cold | Wall | 30 | 188.02 / 191.36 / 191.52 | 188.10 / 191.82 / 195.36 |
| quick | cold | CPU | 30 | 93.75 / 140.62 / 140.62 | 109.38 / 171.88 / 250.00 |
| quick | cold | Peak working set | 30 | 22.62 / 23.65 / 23.80 | 22.76 / 23.66 / 23.76 |
| quick | warm | Wall | 30 | 184.05 / 187.69 / 201.96 | 184.33 / 187.40 / 191.59 |
| quick | warm | CPU | 30 | 93.75 / 156.25 / 156.25 | 101.56 / 125.00 / 156.25 |
| quick | warm | Peak working set | 30 | 22.60 / 23.64 / 23.67 | 22.70 / 23.94 / 24.53 |
| full | cold | Wall | 5 | 2963.88 / 2997.76 / 2997.76 | 3011.47 / 3114.21 / 3114.21 |
| full | cold | CPU | 5 | 3593.75 / 3687.50 / 3687.50 | 3500.00 / 4109.38 / 4109.38 |
| full | cold | Peak working set | 5 | 58.43 / 58.65 / 58.65 | 48.02 / 48.13 / 48.13 |
| full | cold | Services check | 5 | 2613.00 / 2634.00 / 2634.00 | 2688.00 / 2778.00 / 2778.00 |
| full | warm | Wall | 5 | 2943.99 / 3143.36 / 3143.36 | 3084.41 / 3098.38 / 3098.38 |
| full | warm | CPU | 5 | 3593.75 / 3750.00 / 3750.00 | 3640.62 / 3671.88 / 3671.88 |
| full | warm | Peak working set | 5 | 58.57 / 58.71 / 58.71 | 48.06 / 48.17 / 48.17 |
| full | warm | Services check | 5 | 2581.00 / 2786.00 / 2786.00 | 2756.00 / 2766.00 / 2766.00 |
| security | cold | Wall | 5 | 3957.36 / 4401.87 / 4401.87 | 3211.67 / 3269.41 / 3269.41 |
| security | cold | CPU | 5 | 6640.62 / 7421.88 / 7421.88 | 5281.25 / 5625.00 / 5625.00 |
| security | cold | Peak working set | 5 | 81.14 / 81.59 / 81.59 | 90.81 / 97.00 / 97.00 |
| security | cold | Services check | 5 | 2801.00 / 2939.00 / 2939.00 | 2702.00 / 2777.00 / 2777.00 |
| security | cold | Process check | 5 | 3192.00 / 3653.00 / 3653.00 | 2177.00 / 2234.00 / 2234.00 |
| security | warm | Wall | 5 | 4075.30 / 4525.19 / 4525.19 | 3208.74 / 3232.84 / 3232.84 |
| security | warm | CPU | 5 | 6718.75 / 7234.38 / 7234.38 | 5328.12 / 5703.12 / 5703.12 |
| security | warm | Peak working set | 5 | 80.81 / 81.44 / 81.44 | 93.17 / 97.73 / 97.73 |
| security | warm | Services check | 5 | 2829.00 / 3028.00 / 3028.00 | 2695.00 / 2753.00 / 2753.00 |
| security | warm | Process check | 5 | 3334.00 / 3730.00 / 3730.00 | 2195.00 / 2221.00 / 2221.00 |

The raw paired metrics are in `.tools/wave02-gated-{020,wave01}-{quick,full-security}.json`. The binaries are the shipped 0.2.0 rebuild, the archived Wave 01 candidate and the Wave 02 verification build. The Wave 02 executable SHA-256 is `f9eae0cc0b720ee7ad4a7a83ebdae0213c4706836822d389d62cf4480256c5fe`.


## Final file-inspection lane measurements

| Lane | Runs | Completed operations per run | Total queue wait range (ms) | Total execution range (ms) |
| --- | ---: | ---: | ---: | ---: |
| other file inspection | 5 | 237–238 | 1219.40–1406.41 | 2951.28–3009.76 |
| service file inspection | 5 | 608 | 1.01–2.58 | 1368.40–1447.42 |

The lane timers are cumulative per completed native call. The service lane had low queue wait in this series. The other lane continues to share bounded capacity between running executables, startup entries and scheduled task actions. Raw sample timings are in `.tools/wave02-gated-trust-operations.txt`.


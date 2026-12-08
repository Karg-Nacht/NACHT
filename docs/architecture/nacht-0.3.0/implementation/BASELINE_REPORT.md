# NACHT 0.2.0 Windows baseline

## Reference and environment

The pre-change Windows test suite passed. Go 1.26.6 rebuilt the Windows 0.2.0 portable binary byte for byte from the initial workspace. There was no Git repository.

| Reference | SHA-256 |
| --- | --- |
| Rebuilt and shipped Windows 0.2.0 portable | `0d696ba4330b28f9ace295ab4b8295a173fa39fe662f8be68471e4c8407bed09` |
| Shipped Linux 0.1.1 portable | `dc4a6cda59d00e3d7119cd088bf4ba3c7d680b3fe854ae325f9e9be2078537a4` |
| Sorted pre-change source manifest | `9ad1724b57ee6a59cedb8a71ebcbf6d08671d2d46432c0d6a5d071662aeb7dfd` |

The source digest covers files under `cmd`, `internal`, `configs` and `scripts` with Go, TOML or shell/script extensions, plus `go.mod` and `go.sum`. Its input consists of each lowercase SHA-256, two spaces, and a forward-slash relative path, sorted by path with LF endings and UTF-8 encoding. The pre-change list is kept in local scratch at `.tools/nacht-wave01-baseline-source.sha256`.

Paired verification ran on Windows 11 build 26200 x64 with 12 logical processors and about 20.8 GiB available memory at sample start, under a standard token. The shipped Linux checksum records the executable preserved in the workspace. Linux runtime evidence is unavailable.

## Profile inventory

Definitions are from `Engine.Scope` and the Windows check registration. All profiles allow explicit check IDs through `--include`. Scope is returned in registration order. Custom requires at least one valid check or category with `--checks`. The golden Custom plan exercises categories `startup,storage` and explicit check `integrity.component`.

| Profile | Default scope | Checks |
| --- | --- | ---: |
| Quick | Host, hardware telemetry, mounted storage and provider health | 4 |
| Full | All checks marked Full below | 18 |
| Security | Drivers, endpoints, four startup checks, running executables and policy | 8 |
| Performance | Mounted storage, provider health and resource sampling | 3 |
| Network | Adapters and endpoints | 2 |
| Startup | Run keys and folders, services, tasks and WMI subscriptions | 4 |
| Custom | Explicit scopes resolved by ID or category. Golden plan adds component health. | Variable |

There are exactly **23 checks**. Windows defaults are four check slots, 30 seconds ordinary check timeout, 180 seconds Full scan, 90 seconds Security scan and 30 seconds sampling. Observations sample for 1 second to 10 minutes, with a 620-second per-check outer budget. Report persistence has a separate five-second budget. `Capabilities` in check metadata are declarations, and the engine does not schedule dependencies or skip a planned check because a capability is unavailable.

| ID and name | Profiles | Budget and cost | Collector or dependency | Data or result |
| --- | --- | --- | --- | --- |
| `system.host` Windows and host | Quick, Full | 30 s low | `os-host` via `system.identity` | Host summary |
| `hardware.telemetry` Hardware and telemetry | Quick, Full | 30 s low | Registry CPU, memory, graphics and configured GPU/sensor providers. Metadata declares `cpu.utilization`, `memory.total`, `gpu.identification`. | CPU, memory, adapters and sensors |
| `storage.volumes` Mounted storage | Quick, Full, Performance | 30 s low | `os-volumes` via `storage.volumes` | Capacity rows and threshold warnings |
| `system.providers` Provider health | Quick, Full, Performance | 30 s low | Discovery and Registry arbitration | Capabilities, provider health and issues |
| `system.environment` Environment and PATH | Full | 30 s low | Windows directories and current environment | Environment names and PATH entries |
| `system.software` Installed applications | Full | 30 s low | Windows uninstall registry views | Visible registrations |
| `hardware.devices` Device inventory | Full | 30 s low | WMI PnP entity query | Device rows |
| `hardware.drivers` Device driver inventory | Full, Security | 30 s low | WMI PnP signed driver query | Driver associations |
| `system.events` Windows event errors | Full | 30 s low | Existing Windows Event Log utility | Bounded event metadata |
| `processes.resources` Process resources | Full | 30 s low | `os-processes` via `process.list` | Top CPU and memory process rows |
| `performance.observe` Resource observation | Performance | 620 s moderate | `cpu.utilization`, `process.list`, snapshots and WMI disk counters | Sample series, counters and process summaries |
| `network.adapters` Network adapters | Full, Network | 30 s low | IP Helper, interface counters and `network.interfaces` metadata | Adapters, routes and counters |
| `network.endpoints` TCP and UDP endpoints | Full, Network, Security | 30 s low | Four Win32 IP Helper tables | Visible endpoints |
| `startup.registry` Startup folders and Run keys | Full, Startup, Security | 90 s moderate | Registry, startup folders, shortcut COM and local file inspection | Startup actions and findings |
| `startup.services` Services and drivers | Full, Startup, Security | 90 s moderate | Registry service provider, SCM, WMI and file inspection | Services, drivers and findings |
| `startup.tasks` Scheduled tasks | Full, Startup, Security | 90 s moderate | Task Scheduler COM and local file inspection | Task actions and findings |
| `startup.wmi` WMI event subscriptions | Full, Startup, Security | 30 s low | WMI subscription namespace | Permanent bindings |
| `security.processes` Running executable metadata | Security | 90 s moderate | Process registry, optional endpoint context and local file inspection | Process objects and findings |
| `security.policy` Local security policy | Full, Security | 30 s low | Local Windows policy registry | Policy settings and findings |
| `integrity.filesystem` Filesystem status | Full | 30 s low | WMI logical disk status | Dirty bits and warnings |
| `integrity.component` Component store CheckHealth | Explicit only | 180 s low | Elevated DISM CheckHealth | Health status and command evidence |
| `integrity.deep` Component store ScanHealth | Explicit only | 180 s high | Elevated DISM ScanHealth | Health status and command evidence |
| `integrity.sfc` Protected system files | Explicit only | 180 s high | Elevated SFC verify-only | Verification status and command evidence |

Legacy check statuses are PASS, INFO, WARNING, ERROR, UNAVAILABLE, SKIPPED and TIMEOUT. Record statuses are COMPLETED, PARTIAL and FAILED. Fixtures cover success, failed and partial record status, cancellation, argument validation and empty output. Exit codes tested directly in the Windows scan gates include 0, 1, 6, 7 and 130. Existing control and root tests cover action and permission mappings. JSON progress uses stderr and plan mode avoids executing checks.

## Coverage and fixtures

The 0.2.0 record has legacy check statuses and provider health, but no typed field-level coverage. Scope goldens include the optional integrity IDs in registration and keep all default checks. A standard-token paired baseline sample recorded 4 of 4 Quick, 18 of 18 Full and 8 of 8 Security result slots. The three records were PARTIAL with exit 6. The status distribution for each paired scenario is recorded below. A slot in the output does not imply its check collected all requested data.

Quick provider discovery reported 12 registered providers. The expected capability scope includes missing sensor fields, disabled read-only control capabilities and platform-unsupported CPU power. The benchmark filters its own coverage snapshot to provider IDs, capabilities, statuses, and presence of check data. The check and profile goldens are actual static metadata from the rebuilt binary. The historical scan and provider restriction fixtures are labeled synthetic inputs and contain no collected Windows data. The old-schema TOML fixture retains its extension section through migration and tests exact backup bytes. Report tests cover legacy wire shape, load, write, render, comparison, rotation and review. The [test matrix](TEST_MATRIX.md) records the TUI and CLI verification.

## Timing method

`scripts/benchmark-wave01.ps1 -Baseline .tools/nacht-wave01-baseline.exe -Candidate .tools/nacht-wave01-final.exe` uses disposable APPDATA and LOCALAPPDATA, launches a new process for each sample and alternates baseline-first and candidate-first pairs. Cold uses fresh NACHT folders. Warm repeats with the same populated folders. Windows filesystem, event and driver caches are left in their natural state. Startup measures `reports list --json`, including bootstrap. Wall covers process launch through exit and reporting. Internal scan time comes from record timestamps. Each check's `duration_ms` is sampled separately, including the host and provider-discovery checks. The nearest-rank p95 is reported with sample count, minimum, median and maximum. To measure evidence separately, use `-Scenarios quick -Evidence`.

The ConPTY cancellation series sets `NACHT_CANCEL_BASELINE` and `NACHT_CANCEL_CANDIDATE` to the absolute paths of the two executables, then runs `go test ./cmd/nacht -run '^TestConPTYInterruptAndOptionalTimings$' -count=1 -v`. It waits for the Performance scan to begin, sends Ctrl+C and records time until the wrapper observes exit 130. The emitted record must show cancellation. This measures cancellation delivery and reporting. A blocked native worker can return after that interval.

The first exploratory run used isolated LOCALAPPDATA with the environment's APPDATA. Isolated paired results below use both redirected roots and are the comparison reference.

## Measured timings

The final timing binary was built as 0.3.0-wave01. SHA-256: d12f44242381248b25334821559939b0b8551275dec7e898a2f38bb1f2f773bd. Each timing cell lists minimum, median, p95 and maximum in milliseconds.

| Scenario | Profile state | Boundary | n per build | 0.2.0 ms | Wave 01 ms | p95 change |
| --- | --- | --- | ---: | --- | --- | ---: |
| Startup | cold | wall | 30 | 11.46 / 13.28 / 15.67 / 15.70 | 12.35 / 13.42 / 15.18 / 15.40 | -3.1% |
| Quick | cold | wall | 30 | 187.01 / 188.80 / 192.46 / 194.43 | 186.91 / 188.44 / 192.79 / 193.08 | +0.2% |
| Quick | cold | scan | 30 | 160.56 / 161.42 / 162.68 / 163.40 | 160.61 / 161.84 / 162.96 / 163.90 | +0.2% |
| Host | cold | check | 30 | 16.00 / 17.00 / 19.00 / 29.00 | 16.00 / 17.00 / 18.00 / 19.00 | -5.3% |
| Provider discovery | cold | check | 30 | 177.00 / 178.00 / 179.00 / 180.00 | 177.00 / 178.00 / 179.00 / 183.00 | 0.0% |
| Full | cold | wall | 5 | 2718.54 / 2741.59 / 2756.23 / 2756.23 | 2766.08 / 2774.33 / 2793.52 / 2793.52 | +1.4% |
| Full | cold | scan | 5 | 2572.65 / 2594.79 / 2609.99 / 2609.99 | 2615.79 / 2629.01 / 2646.81 / 2646.81 | +1.4% |
| Security | cold | wall | 5 | 2902.21 / 2929.62 / 2939.95 / 2939.95 | 4155.76 / 4172.03 / 4187.13 / 4187.13 | +42.4% |
| Security | cold | scan | 5 | 2766.79 / 2790.47 / 2806.29 / 2806.29 | 4022.03 / 4041.84 / 4060.25 / 4060.25 | +44.7% |
| Security services | cold | check | 5 | 2502.00 / 2544.00 / 2552.00 / 2552.00 | 4021.00 / 4041.00 / 4060.00 / 4060.00 | +59.1% |
| Quick evidence | cold | wall | 5 | 186.09 / 188.65 / 190.17 / 190.17 | 190.94 / 191.97 / 194.71 / 194.71 | +2.4% |
| Startup | warm | wall | 30 | 8.85 / 9.50 / 11.45 / 11.55 | 9.04 / 9.60 / 11.28 / 11.68 | -1.5% |
| Quick | warm | wall | 30 | 183.35 / 184.73 / 187.64 / 187.94 | 183.44 / 184.70 / 187.06 / 188.42 | -0.3% |
| Quick | warm | scan | 30 | 160.66 / 161.41 / 162.55 / 163.37 | 160.83 / 161.61 / 162.47 / 162.49 | 0.0% |
| Host | warm | check | 30 | 16.00 / 17.00 / 18.00 / 18.00 | 16.00 / 17.00 / 18.00 / 19.00 | 0.0% |
| Provider discovery | warm | check | 30 | 177.00 / 178.00 / 179.00 / 180.00 | 177.00 / 178.00 / 179.00 / 180.00 | 0.0% |
| Full | warm | wall | 5 | 2723.98 / 2733.00 / 2783.13 / 2783.13 | 2749.40 / 2753.62 / 2780.97 / 2780.97 | -0.1% |
| Full | warm | scan | 5 | 2568.59 / 2589.38 / 2621.02 / 2621.02 | 2603.10 / 2609.49 / 2628.63 / 2628.63 | +0.3% |
| Security | warm | wall | 5 | 2905.21 / 2909.19 / 2924.01 / 2924.01 | 4147.86 / 4193.35 / 4202.39 / 4202.39 | +43.7% |
| Security | warm | scan | 5 | 2761.28 / 2770.73 / 2791.04 / 2791.04 | 4015.51 / 4053.96 / 4068.18 / 4068.18 | +45.8% |
| Security services | warm | check | 5 | 2508.00 / 2519.00 / 2529.00 / 2529.00 | 4014.00 / 4053.00 / 4067.00 / 4067.00 | +60.8% |
| Quick evidence | warm | wall | 5 | 182.79 / 184.76 / 187.98 / 187.98 | 187.56 / 187.99 / 189.87 / 189.87 | +1.0% |

The Quick evidence series compares the opt-in Wave 01 path with the default 0.2.0 path, because the baseline has no evidence schema. A prior 30-pair series used the candidate build before deadline classification and evidence retry fixes. It captured the same native lane settings and confirmed the Security slowdown.

| Earlier 30-pair series | Profile state | Boundary | n per build | 0.2.0 ms | Earlier candidate ms | p95 change |
| --- | --- | --- | ---: | --- | --- | ---: |
| full | cold | wall | 30 | 2717.67 / 2740.87 / 3206.75 / 3275.93 | 2717.28 / 2753.93 / 3054.66 / 3215.57 | -4.7% |
| full | cold | scan | 30 | 2573.07 / 2592.06 / 3033.23 / 3058.50 | 2574.33 / 2607.93 / 2897.97 / 3073.26 | -4.5% |
| security | cold | wall | 30 | 2900.33 / 2941.50 / 3068.49 / 3103.38 | 4131.50 / 4181.72 / 4321.28 / 4462.25 | +40.8% |
| security | cold | scan | 30 | 2759.58 / 2802.37 / 2928.08 / 2962.87 | 3995.06 / 4044.78 / 4181.34 / 4321.87 | +42.8% |
| full | warm | wall | 30 | 2694.81 / 2734.32 / 3327.14 / 3359.27 | 2719.73 / 2745.72 / 2803.41 / 3069.39 | -15.7% |
| full | warm | scan | 30 | 2550.40 / 2581.74 / 3140.11 / 3202.22 | 2572.84 / 2595.99 / 2660.17 / 2923.22 | -15.3% |
| security | warm | wall | 30 | 2890.79 / 2928.59 / 3307.86 / 3641.83 | 4144.43 / 4169.92 / 4362.74 / 4488.42 | +31.9% |
| security | warm | scan | 30 | 2753.76 / 2788.84 / 3167.53 / 3481.73 | 4001.43 / 4033.63 / 4225.56 / 4349.32 | +33.4% |

### ConPTY cancellation

| Build | Profile state | n | Minimum ms | Median ms | p95 ms | Maximum ms |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| baseline | cold | 30 | 7.96 | 8.94 | 9.97 | 10.40 |
| baseline | warm | 30 | 6.82 | 8.40 | 11.31 | 22.44 |
| candidate | cold | 30 | 7.37 | 8.91 | 9.93 | 9.96 |
| candidate | warm | 30 | 8.29 | 8.92 | 9.46 | 23.25 |

### Standard-token coverage snapshots

| Profile | Build | Legacy result | Exit | Checks | Check status counts |
| --- | --- | --- | ---: | ---: | --- |
| quick | baseline | PARTIAL | 6 | 4 | INFO 2, UNAVAILABLE 1, WARNING 1 |
| quick | candidate | PARTIAL | 6 | 4 | INFO 2, UNAVAILABLE 1, WARNING 1 |
| full | baseline | PARTIAL | 6 | 18 | INFO 12, UNAVAILABLE 4, WARNING 2 |
| full | candidate | PARTIAL | 6 | 18 | INFO 12, UNAVAILABLE 4, WARNING 2 |
| security | baseline | PARTIAL | 6 | 8 | INFO 4, UNAVAILABLE 4 |
| security | candidate | PARTIAL | 6 | 8 | INFO 4, UNAVAILABLE 4 |
| network | baseline | COMPLETED | 0 | 2 | INFO 2 |
| network | candidate | COMPLETED | 0 | 2 | INFO 2 |
| startup-scan | baseline | PARTIAL | 6 | 4 | INFO 1, UNAVAILABLE 3 |
| startup-scan | candidate | PARTIAL | 6 | 4 | INFO 1, UNAVAILABLE 3 |
| performance | baseline | COMPLETED | 0 | 3 | INFO 2, WARNING 1 |
| performance | candidate | COMPLETED | 0 | 3 | INFO 2, WARNING 1 |
| custom | baseline | COMPLETED | 0 | 2 | INFO 2 |
| custom | candidate | COMPLETED | 0 | 2 | INFO 2 |

The Quick baseline registered 12 providers and 31 capabilities. Provider health in that sample is listed below.

| Providers by health | IDs |
| --- | --- |
| available | nvidia-smi, os-access, os-cpu, os-graphics, os-host, os-memory, os-network, os-processes, os-services, os-volumes |
| unavailable | os-fans, os-temperature |

Other capability outcomes were cpu.power (unsupported), cpu.temperature (unavailable), process.terminate (disabled), sensors.fan (unavailable), sensors.temperature (unavailable), services.control (disabled).


### Evidence-v1 runtime sample

The final candidate produced complete, readable sidecars for Quick and Network under the standard token. The Quick sample observed 3 of 4 check execution slots and reported one partial check. Of 32 registered fields, 26 were observed, 29 were applicable, and three had unknown applicability. Two disabled fields and one unsupported field stayed in scope. This yields an 81.25% to 89.66% coverage interval for the registered-field dimension. All 12 Registry provider attempt rows were retained. Network observed all four IP Helper families and both check execution slots in this sample.

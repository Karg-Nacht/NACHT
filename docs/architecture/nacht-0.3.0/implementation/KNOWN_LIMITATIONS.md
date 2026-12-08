# Wave 01 known limitations

| Area | State | Limitation and follow-up |
| --- | --- | --- |
| Scope depth | PARTIAL | The manifest covers check execution, the registered capability projection, current-process executable-path presence and four fixed endpoint families. Many legacy checks provide aggregate or open inventory with incomplete field and entity provenance. Counts do not estimate the number of hidden objects. |
| Full evidence architecture | PARTIAL | The first manifest carries fixed local scopes. Full entity identity, observation windows with a freshness policy, exact links to individual native attempts, token-class metadata and per-object field snapshots require later work. Registry evidence shows the latest attempt by provider, including a running flag, rather than a full attempt history. The Wave 01 v1 envelope reserves empty entities and explanations for subsequent milestones. |
| Native calls | TESTED · PARTIAL | Cancellation stops the caller's wait. A native call can occupy its lane indefinitely. A blocked source gets no replacement worker. Only already returned data and explicit checkpoints are available, so an in-progress WMI or COM call can lose unpublished data. A stalled lane was simulated deterministically. An actual stuck Windows API was not induced. |
| Backoff and fallback | TESTED | Native family admission recovers when the original call returns. Registry uses exponential backoff for ordinary failures. Provider equivalence is the existing capability contract. The legacy service context path supplies visible SCM status when the WMI service list fails and cannot claim equivalent configuration fields. |
| Cost of file-and-trust limit | PARTIAL | The single file-and-trust lane serializes work that used to overlap between checks. Security was slower in paired host timings. Services had the largest measured change. Quick has a separate proposed threshold and met it on this host. |
| Elevated and alternate Windows | UNVERIFIED | Only Windows 11 x64 build 26200 with a standard token was exercised. DISM and SFC elevated paths, MSI and a second OS build remain to be checked. Current-token permission failures and typed codes are also covered by fixtures. |
| Race detector | BLOCKED | The bundled Go toolchain works. The Windows C compiler needed by the race build is absent. Worker-limit, concurrent cancellation, repeat and drain tests ran without instrumentation. |
| Linux runtime | BLOCKED | Linux/amd64 build and vet ran from Windows. WSL reports no installed distribution. The frozen shipped Linux executable is unchanged. |
| Detailed release benchmarking | UNVERIFIED | Local wall-clock data and cancellation latency are available. Cold means a fresh NACHT profile, not a reboot or cleared Windows cache. CPU time, working set, handles, and additional lab profiles are outside this run. |

No new Event Log API, process-identity collector, hardware collector, findings rules or host remediation is part of this wave.

## Wave 02 known limitations

| Area | State | Limitation |
| --- | --- | --- |
| Event Log access | PARTIAL | The test token reads System and Application. Security returned Win32 5. Elevated 4688 collection and correlation remain UNVERIFIED. Audit policy may leave the Security scope empty even on an allowed token. |
| Event window completeness | PARTIAL | A complete query exhausts retained matching records. Clearing, rollover and earlier retention gaps cannot be reconstructed. Native execution can retain a worker after logical cutoff until the OS call returns. |
| Identity availability | PARTIAL | Protected, exited and inaccessible processes retain reasons. The boot GUID information class has been verified on build 26200. Other builds and unsupported responses need a native replay gate. |
| Endpoint ownership | PARTIAL | PID-only rows and rows without a valid bind time stay unresolved. Verification says which instance issued the context bind, within the available clock and API evidence. IPv6 scope and UDP local-only semantics remain in the legacy row. |
| Event/process relationship | TESTED · PARTIAL | The 4688 rule is verified with synthetic fixture data. Historic processes, unknown XML schemas, emitter PID and foreign-host observations do not produce a claimed identity match. Clock discontinuities before the scan are unverified. |
| Compatibility lab | UNVERIFIED | Elevated, another Windows build, Linux runtime, and release installer verification remain release gates. |
| Benchmarks | TESTED · PARTIAL | Same-host cold means fresh NACHT folders. Working set and CPU are host observations. See the [performance report](PERFORMANCE_REGRESSION_ANALYSIS.md) for the resolved Security wall-time regression, the higher peak working set and sample limits. |

The default event summary has a same-filter utility fallback. Evidence-v1 uses only the native event route. The Windows TUI exposes the extended data in the existing result and history details.
## Wave 03 known limitations

- Standard-token UEFI, TPM, firewall, CPU, commit, SMBIOS, GPU, PnP, package, volume/disk and NVMe observations ran on Windows build 26200. There are no elevated fixture runs or alternate Windows builds in this wave.
- Task traversal reached its configured folder budget. The inactive Operational log and restricted Security channel limited registration/execution history. WUA history was blocked by the disabled Windows Update service. Defender status class and usable WSC product data were absent on this host.
- NTFS GUID/file-system and extent metadata were visible. The standard token was denied the raw NTFS read handle for the dirty-flag IOCTL. FVE returned a bounded timeout in NACHT, and a separate standard-token query confirmed access denied. Secure Boot enabled and known BitLocker volume scenarios require a second host.
- Storage Spaces exposed no concrete pools in the run. RAID and USB translations, virtual/adapted storage and actual multi-extent volumes remain lab cases. Queries that cannot reach the necessary hardware surface preserve a typed reason.
- PnP separates installed packages from loaded drivers. Declared catalog names provide packaging context. Independent package signature validation and direct WHEA-to-PnP joins remain open. No-battery behavior is verified on the test host. Live per-battery capacity, vTPM identification beyond the fields TBS supplies, and alternate GPU or multi-group hardware still need physical validation.
- Device and task pseudonyms are stable within the process that collected them. Cross-process reports can compare the declared source scope and aggregates. They cannot pair a pseudonymous device or task with an older capture.
- Windows race testing was blocked by the missing compatible GCC compiler. Linux built and passed vet as a cross-target. Linux runtime testing was blocked by the absence of WSL.

[Wave 03 implementation and validation](IMPLEMENTATION_WAVE_03.md)

The Wave 02 Event Log aggregate handle-count test failed intermittently in the final candidate and in a comparison with the restored legacy query flow. Windows handle ownership still needs targeted validation. [Reproduction](TEST_MATRIX.md#event-log-handle-count-reproduction)

## Wave 04 known limitations

| Area | Status | Boundary |
|---|---|---|
| Device and boot attribution | PARTIAL | The native WHEA PCI tuple and display driver label do not establish an exact verified adapter link or historical boot identity. Same-adapter and same-boot cause candidates pass synthetic gates. |
| Software membership | PARTIAL | Native MSI product and MSIX family relationships are represented. Inventory supplies no general proof that a configured executable belongs to an installed product. Process executable paths establish a pathname association only. |
| Device identity across Windows processes | PARTIAL | A Wave 03 PnP pseudonym may change when the NACHT process exits. Wave 04 retains stable file, service and configured task identities where the collector can obtain the exact scope. |
| Baselines | TESTED · PARTIAL | Synthetic longitudinal tests exercise normal windows, spikes, gaps, persistence, boot/power separation and poisoning. A long-running labeled host corpus with maintenance and multiple power regimes remains UNVERIFIED. AC and battery saver checks bracket the observation window. Short unobserved transitions can occur between them. The performance inputs carry no maintenance label, so eligible opt-in runs can include maintenance activity. |
| Behavioral detection | TESTED · PARTIAL | The initial three rules cover enabled service, task and startup executable changes with exact local digests and Authenticode digest mismatch. They do not generalize to other behavioral categories or classify malware. |
| Local state | TESTED · PARTIAL | Files are published atomically under one local lock. A storage failure can interrupt a multi-file update. Historical explanations can remain available after detailed evidence expires. |
| Environment | UNVERIFIED | Elevated coverage, different Windows builds, physically disconnected operation, live signed-file mutation coverage, native Linux execution and Windows race execution need dedicated fixtures or infrastructure. |

[Wave 04 validation](INTELLIGENCE_VALIDATION.md)

## Wave 04.1 known limitations

| Area | Status | Boundary |
|---|---|---|
| Event Log | VERIFIED · PARTIAL | Isolated repeated queries and handle ownership tests passed. Elevated Security, log rollover and a genuinely blocked Event Log RPC remain unverified. |
| Device attribution | TESTED · PARTIAL | WHEA 17 PCI attribution requires a verified current-boot marker, local topology, unique present device and an arrival timestamp. Driver-label-only Display recovery and other WHEA schemas remain unresolved. The host supplied native metadata without a qualifying incident. |
| Software membership | TESTED · PARTIAL | MSI requires usable installation metadata and an executable component key path. MSIX requires an accessible manifest with an exact application declaration. Managed scope, unusual layouts and additional live matches need another host. |
| Intelligence | TESTED · PARTIAL | Real-world precision, physically disconnected operation, labeled long-running baseline drift and real signed-file replacement remain unverified. |
| Terminal | VERIFIED · PARTIAL | Model and ConPTY checks cover the five requested sizes and live resizing. A desktop terminal full-screen toggle remains unverified. |
| Windows race detector | BLOCKED | The bundled Go toolchain requires CGO. With CGO enabled, the race build stops because GCC is absent from PATH. |
| Compatibility lab | UNVERIFIED | Elevated checks, another Windows build, native Linux execution and installer verification require a separate environment. |

[Wave 04.1 refinement and test evidence](WAVE_04_1_REFINEMENT.md)


## Wave 05 known limitations

| Area | Status | Boundary |
|---|---|---|
| AMD and Intel vendor APIs | PARTIAL · BLOCKED live | Native WDDM paths cover supported vendor drivers. ADLX and IGCL compatibility, exact identity and source behavior still need tested implementations and matching hardware. |
| CPU power and throttling | BLOCKED for generic collection | Windows reports clocks and utilization. Direct package Watts, effective MHz, thermal throttle flags and temperature require supported sensors or separate validated providers. |
| Multi-adapter and linked GPUs | TESTED · UNVERIFIED live | Synthetic adapters use identities independent of labels. Linked physical nodes other than zero, compute-only GPU links and physical hot unplug need lab runs. |
| Storage | VERIFIED · PARTIAL | NVMe and SATA prediction were observed locally. OEM SATA attributes, USB bridges, RAID and elevated ACL cases remain open. |
| History | TESTED · PARTIAL | GPU/CPU baselines and exact NVMe counters use existing opt-in stores. Storage temperature has retained observations and no workload-normalized model. Persistent chart browse and long-running labeled drift/poisoning are open. |
| Events | PARTIAL | Existing WHEA/TDR evidence and attribution are preserved. A native qualifying WHEA or TDR incident was unavailable for this wave. |
| Performance | VERIFIED · PARTIAL | GPU-enabled paths used more peak working set. Per-document timing does not isolate a DLL's contribution. |
| Environment | BLOCKED or UNVERIFIED | Windows race checking lacks GCC. Desktop Windows Terminal full-screen, a second build, elevated hardware captures and native Linux are unverified. |

[Wave 05 validation](HARDWARE_VALIDATION.md) · [Measurement limits](HARDWARE_PERFORMANCE.md)

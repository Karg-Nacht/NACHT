# Wave 05 validation

## Windows build, tests and vet

VERIFIED on Windows 11 build 26200 x64 under a standard Windows token with the bundled Go toolchain. Windows/amd64 build, `go test ./... -count=1` and `go vet ./...` passed. The Windows race run is BLOCKED. Go requires CGO and the enabled-CGO run could not find a compatible GCC compiler.

## Native hardware

| Area | Verification |
|---|---|
| CPU | VERIFIED on AMD Ryzen 5 7500F. The scan returned processor topology and the Intelligence run accepted a reported-frequency series. Existing tests exercise additional processor group layouts. Other live group layouts remain UNVERIFIED. |
| NVIDIA | VERIFIED on RTX 5050. Native main temperature, memory clock, fan and power percentage were observed. NVML returned utilization, die temperature, power, clocks, framebuffer counters, P-state, intended fan percent and enforced power limit. CUDA UUID/LUID matched the DXGI adapter. |
| AMD/Intel graphics | TESTED with separate AMD and Intel adapter fixtures and an unlinked NVIDIA source. Live AMD/Intel, physical hybrid systems, hot unplug, ADLX and IGCL remain UNVERIFIED. |
| Storage | VERIFIED with one NVMe and two SATA drives. NVMe page and Identify thresholds were usable. SATA queries returned inactive failure predictions for both drives. Fixtures cover warning/critical flags, missing thresholds, unsupported and denied reads, malformed data, exact 128-bit counters, reset, another drive and growth. |
| Board, DIMMs and PnP | VERIFIED on the test host with native firmware, DIMM and device evidence through the existing sources. Elevated coverage and diverse firmware are UNVERIFIED. |
| Sensors and inference | TESTED with normalization, exact counters, null/stale/invalid samples, source disagreement, identity boundaries, backend failure codes, optional sensors and existing poisoning/recovery fixtures. A live growing-error incident and long-running baseline holdout are UNVERIFIED. |

The custom capture is in the workspace under `.tools/wave05-native-hardware.json`. Build and driver verification are local to the test host.

## Terminal

TESTED at 80×24, 100×30, 120×40, 160×50 and 200×60. Model fixtures cover long labels, sparse history, multiple GPUs and 100 disks. ConPTY exercised the built preview, real pseudo-console resizing, keyboard navigation, CPU detail, graphed Overview where supported and the existing cancellation tests. A desktop Windows Terminal full-screen session remains UNVERIFIED. The current user had neither the Windows Terminal package nor a `wt.exe` alias.

## CLI, seven profiles, report history and TOML

VERIFIED. Quick, Full, Performance, Security, Network, Startup and Custom all returned expected JSON and preserved Wave 04.1 check order and count. Each reloaded through evidence-v1 history. Full, Quick, Security and Startup returned partial coverage on this host. Performance, Network and Custom completed. Legacy output and TOML migration passed existing tests. The Intelligence round-trip preserved its evidence digest and export formats. An isolated baseline reset preserved other reports. Cancellation and shared Registry subscriber tests passed.

## Linux

Linux/amd64 cross-build and cross-vet passed. Linux native execution remains UNVERIFIED. The existing distribution was preserved. The cross-build check includes shared source changes and has a different hash from the previously distributed Linux binary.

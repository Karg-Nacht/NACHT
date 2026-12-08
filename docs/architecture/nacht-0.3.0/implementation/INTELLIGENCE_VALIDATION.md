# Intelligence validation

## Deterministic fixtures

| Area | Tested behavior |
|---|---|
| R020 evidence | Source-family duplicates, missing timestamps, stale data and snapshots, denied access, different identities with equal names, PID reuse, bounded graph and conflicting equal-scope observations. |
| R021 baseline | Warm-up, normal holdout windows, isolated spike, sustained deviation, poisoning resistance, gradual drift, duplicate time, gap handling, power and boot regime changes, retention, corrupt-state recovery and future schema preservation. |
| R022 reputation | Exact SHA-256 independently calculated from a benign fixture, same-size replaced file with a different identity, per-file cap, known and unknown digest cases, unsigned, valid and mismatched signature states, and opaque file context. |
| R023 root cause | Restart-only abstention, same-record bugcheck attribution, contradictory code, multiple alternatives, verified synthetic adapter link, different device or boot, and a temporal gap. |
| R024 behavior | Positive synthetic cases for the three rule IDs, benign unsigned and valid cases, disabled targets, missing prior observations, denied, stale and conflicting evidence, explanations and strict rule validation. |
| Storage and compatibility | Separate result and graph round-trip, damaged graph recovery, baseline reset isolation, interrupted collection and retained evidence, old scan and evidence-v1 fixtures, and TOML migration. |
| Terminal and CLI | Versioned rule listing, concise and detailed views, narrow terminal, ConPTY navigation into Intelligence, interrupted CLI report, and all four export formats. |

Signature outcome and benign holdout fixtures exercise the rule inputs. They do not measure real-world precision. The native replacement test exercises fixed-drive, handle-bound SHA-256 and file version change on the tested host.

## Windows live replay

The Wave 04 and Wave 03 evidence-v1 scans selected the same check IDs in all seven profiles. Wave 04 history restored every profile. Standard-token coverage produced the same profile-level statuses in this paired replay.

| Profile | Checks | Status |
|---|---:|---|
| Quick | 4 | PARTIAL |
| Full | 26 | PARTIAL |
| Performance | 5 | COMPLETED |
| Security | 10 | PARTIAL |
| Network | 2 | COMPLETED |
| Startup | 4 | PARTIAL |
| Custom | 2 | COMPLETED |

A separate three-second Intelligence run returned PARTIAL with 3,767 observed, 324 missing, five denied, no stale and 1,299 omitted graph inputs. It stored one fresh window each for CPU, memory, commit, disk reads and disk writes, plus counts for 48 exact process instances. All were in warm-up. It restored the detailed report, exported JSON, Markdown, HTML and text, and verified that resetting the baseline preserved catalog and legacy scan history.

## Build and environment

- Windows/amd64 build and Windows vet passed. The ConPTY suite passed against the preview with Intelligence navigation enabled.
- Linux/amd64 cross-build and cross-vet passed. The Linux CLI dependency graph excludes the Windows intelligence engine. The distributed 0.1.1 Linux binary still matches its published SHA-256 `dc4a6cda59d00e3d7119cd088bf4ba3c7d680b3fe854ae325f9e9be2078537a4`. Linux was not run natively in this environment.
- Windows race testing was BLOCKED. The toolchain requires CGO and no compatible GCC was available on the command path.
- One earlier preview passed the full Windows test command. On the final preview, the standard and serial suites both reproduced the existing `TestWave02NativeEventPartialAndHandles` failure, with process handles rising from 177 to 183 in the final checks. All remaining tests passed in a separate run with only that test excluded. [Previous Wave 03 reproduction](TEST_MATRIX.md#event-log-handle-count-reproduction) · [Final full-suite log](../../../../.tools/wave04-isolated-final-test.txt)
- Elevated token, an alternate Windows build, a physically disconnected machine, a live signed-file mutation corpus and verified WHEA-to-adapter incidents remain UNVERIFIED. [Known limitations](KNOWN_LIMITATIONS.md#wave-04-known-limitations)

## Wave 04.1 additions

| Area | Status | Verification |
|---|---|---|
| Event evidence | VERIFIED | An isolated process ran 96 measured native collections in each of 20 repetitions. Separate concurrent, cancellation, ownership, empty, malformed and error fixtures passed. |
| Baselines | TESTED | Excluded observations leave the learned trend and samples unchanged. Duplicate, overlapping and conflicting windows are rejected. Existing opt-in, recovery and retention fixtures passed. |
| Package reputation | TESTED · PARTIAL | Fixtures cover MSI and MSIX agreement, multiple executables, duplicate basenames, incomplete and denied metadata, changed files and ambiguous registrations. The native probe verified installed metadata acquisition. |
| Root cause | TESTED · PARTIAL | Exact event and target attribution is boot-scoped. The fixtures cover PCI location, identical labels, stale devices and missing TDR identity. A native qualifying WHEA incident remains unverified. |
| Behavioral false positives | TESTED | All three existing rules passed positive, benign unsigned, valid, disabled, missing, denied, stale and conflicting fixtures. An unchanged, misbound or same-scan digest cannot satisfy the finding prerequisites. |
| Presentation | VERIFIED | Intelligence status, scrollable evidence, help and module navigation pass the model and ConPTY tests. |

The final saved warm analysis had 323 executable reputation entries. Of these, 17 matched MSIX declarations across seven file identities, 25 were unavailable and 281 had no match in the examined scope. The same analysis returned 55 observations and 13 abstentions. Positive evidence for each defensive rule comes from the controlled fixtures. The isolated live replay restored the graph, produced all four export formats and reset baselines while preserving scan history. [Saved analysis summary](../../../../.tools/wave04_1-final-intelligence-summary.json) · [Live replay](../../../../.tools/wave04_1-final-verification.json)

[Wave 04.1 implementation report](WAVE_04_1_REFINEMENT.md)

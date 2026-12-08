# System Intelligence Engine

## Entry points and data flow

Windows adds the Intelligence terminal module and the `nacht intelligence` command. The existing `scan` and `reports` commands keep their current contracts. Intelligence dispatches an explicit Custom scope through `App.RunScan`. The Autonomous Core still owns provider choice, health, timeouts and native capacity. The Scan Engine still owns check scheduling and partial checkpoints. The selected scope includes event history, exact process instances, endpoints, performance, graphics, device and storage identity, software inventory and protection posture. Behavioral inventory respects the security setting.

```text
Autonomous Core and existing collectors
  → Scan Engine results and private bounded collector facts
  → Typed evidence projection and verified relationship graph
  → Baselines, exact-digest history, cause candidates and behavioral rules
  → Versioned local results, independent evidence retention, CLI and TUI
```

The inference package receives observations and never calls Windows APIs. The application adds optional bracketing to the existing performance check and requests stricter inspection through the existing file cache. The engine can analyze completed checks after an interrupted collection. Learning requires `--learn` in the CLI or `l` in the TUI and skips interrupted runs.

## Local state

The report store's user state root contains a separate `intelligence` directory. A local file lock serializes updates. Publication uses a temporary file in the same directory and an atomic replacement per file. Result and evidence files share a scan ID and a SHA-256 association. JSON and export rendering use the existing report formats. Intelligence exports share the local export directory and use an `intelligence-` prefix.

| Data | Retention | Storage ceiling |
|---|---|---|
| Baseline | Seven days, 96 series, 64 samples per series | 1 MiB |
| Digest catalog | 30 days, 2,048 digests and 2,048 last-seen slots | 3 MiB |
| Result history | 30 days, 32 results | 16 MiB total, 2 MiB per result |
| Evidence graph history | Seven days, eight graphs | 32 MiB total, 8 MiB per graph |

Retention is enforced when a new report is saved. An expired or damaged graph can leave its historical result readable. A malformed learned file is treated as empty and repaired by an eligible learning write. An unsupported future baseline or catalog version is preserved. Atomicity is per file. An I/O failure during a learning run can commit one local data file before another write fails. If the local store cannot open, the engine can return a report with an ephemeral identity key. That result cannot use the learned history.

The intelligence projection keeps an allowlist of scalars and keyed identities. The store key is local, and opaque paths, publishers, package and persistence identities remain comparable on the same local store. Exported graphs contain local SHA-256 values, source scopes and timestamps. The projection excludes raw arguments, owners, usernames, SIDs, machine serials, recovery keys, addresses, memory dumps and raw event text. Signature inspection uses local validation and cached trust material.

See [evidence](EVIDENCE_MODEL_SPECIFICATION.md), [baseline](BASELINE_ENGINE_SPECIFICATION.md), [reputation](SOFTWARE_REPUTATION_SPECIFICATION.md), [cause analysis](ROOT_CAUSE_ANALYSIS_SPECIFICATION.md) and [rules](DEFENSIVE_RULE_ENGINE_SPECIFICATION.md).

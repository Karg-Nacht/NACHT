# Defensive behavioral rules

The typed Go catalog uses `nacht.intelligence-rule.v1`. Its validator accepts only known version, IDs, scopes, fields, allowlisted preconditions, severity, duration and confidence semantics. Each rule is evaluated through indexed scoped observations and file relationships. The engine produces `OBSERVATION`, `FINDING` or `ABSTAIN`. A historical result retains its rule ID, rule version, scan time, evidence schema and source references.

| Rule | Required scope |
|---|---|
| NACHT-BEH-001 | Enabled service and verified configured executable |
| NACHT-BEH-002 | Enabled scheduled task action and verified executable target |
| NACHT-BEH-003 | Enabled startup registration and verified executable target |

A medium-severity finding requires a previous exact digest at the same target, a different current digest, a local Authenticode digest mismatch, a verified configuration binding and high confidence in those observations. A current and a historical observation come from distinct windows. A same-byte replacement, an unsigned file, an unfamiliar publisher or a valid signature alone cannot create a finding. Evidence conflicts, missing prerequisites, denials, stale inspection or unsupported target binding prevent a finding. A finding describes an inspection inconsistency and can also reflect an incomplete update, corruption or legitimate modification. Findings give a read-only verification step.

ATT&CK reference IDs label the configuration surface. Rules run without external policy files, scripts, YARA, Sigma or remediation. The existing Security Inspector remains available through its legacy routes.
